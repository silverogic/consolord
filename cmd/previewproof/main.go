package main

import (
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

// PreviewCase describes a single character combination + direction + pose to render and inspect.
type PreviewCase struct {
	ID       string
	Label    string
	Category string // "class", "body", "edge", "dir4", "motion"
	Spec     data.AvatarSpec
	Pose     gfx.MotionPose
}

// qaReportFlag supports boolean (-qa-report), format (-qa-report=json|md|both|none), or custom file path.
type qaReportFlag struct {
	value string
}

func (f *qaReportFlag) String() string { return f.value }
func (f *qaReportFlag) Set(s string) error {
	f.value = strings.TrimSpace(s)
	return nil
}
func (f *qaReportFlag) IsBoolFlag() bool { return true }

type RunConfig struct {
	OutDir        string
	QAReport      string
	Preset        string
	FailOnAnomaly bool
}

type RunResult struct {
	PNGPaths    []string
	ReportPaths []string
	Report      QAReport
}

func main() {
	var cfg RunConfig
	qaFlag := qaReportFlag{value: "both"}

	flag.StringVar(&cfg.OutDir, "out", "proof/viewport-preview", "output directory for 5-stage viewport preview PNGs and QA reports")
	flag.Var(&qaFlag, "qa-report", "QA report mode or path: both (default), json, md, none/false, or explicit .json/.md path")
	flag.StringVar(&cfg.Preset, "preset", "standard", "combination preset: standard, full, gear, or npc (P2 role roster)")
	flag.BoolVar(&cfg.FailOnAnomaly, "fail-on-anomaly", false, "exit non-zero if any combination has QA status=fail")
	flag.Parse()

	cfg.QAReport = qaFlag.value

	res, err := RunPreviewProof(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "previewproof error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("previewproof: generated %d PNG sheet(s) in %s\n", len(res.PNGPaths), filepath.ToSlash(cfg.OutDir))
	for _, p := range res.PNGPaths {
		fmt.Printf("  PNG: %s\n", filepath.ToSlash(p))
	}
	for _, p := range res.ReportPaths {
		fmt.Printf("  QA : %s\n", filepath.ToSlash(p))
	}
	fmt.Printf("QA summary: total=%d pass=%d warn=%d fail=%d (refFoot160=%.1f, refFoot72=%.1f)\n",
		res.Report.Summary.TotalCombinations,
		res.Report.Summary.PassCount,
		res.Report.Summary.WarnCount,
		res.Report.Summary.FailCount,
		res.Report.Summary.ReferenceFootY160,
		res.Report.Summary.ReferenceFootY72,
	)

	if cfg.FailOnAnomaly && res.Report.Summary.FailCount > 0 {
		os.Exit(2)
	}
}

func RunPreviewProof(cfg RunConfig) (*RunResult, error) {
	if cfg.OutDir == "" {
		cfg.OutDir = "proof/viewport-preview"
	}
	if cfg.Preset == "" {
		cfg.Preset = "standard"
	}
	if isNpcP2Preset(cfg.Preset) {
		return runNpcP2PreviewProof(cfg)
	}
	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}

	cases := buildCases(cfg.Preset)
	rendered := make([]renderedCombo, 0, len(cases))
	qaInputs := make([]ComboQAResult, 0, len(cases))

	for _, tc := range cases {
		spec := tc.Spec.Appearance()
		pose := tc.Pose
		if pose.Frame == "" {
			pose.Frame = "idle"
		}
		if pose.ScaleY == 0 {
			pose.ScaleY = 1.0
		}

		canonImg, err := gfx.RenderAvatarCPU(spec, pose, 2)
		if err != nil {
			return nil, fmt.Errorf("render canonical %s: %w", tc.ID, err)
		}
		detailImg, err := gfx.RenderAvatarCPU(spec, pose, 5)
		if err != nil {
			return nil, fmt.Errorf("render detail %s: %w", tc.ID, err)
		}

		stageImgs := make([]*image.NRGBA, len(InGameViewports))
		stageMetrics := make([]StageMetrics, len(InGameViewports))
		for i, vp := range InGameViewports {
			src := canonImg
			if vp.SourceScale >= 5 {
				src = detailImg
			}
			scaled := scaleNearest(src, vp.Width, vp.Height)
			stageImgs[i] = scaled
			stageMetrics[i] = measureImage(vp.Name, scaled, vp.Width, vp.Height)
		}

		qaItem := ComboQAResult{
			ID:        tc.ID,
			Label:     tc.Label,
			Category:  tc.Category,
			BodyType:  spec.BodyType,
			Direction: dirName(pose.Facing),
			Frame:     frameName(pose.Frame),
			Outfit:    spec.Outfit,
			Headgear:  spec.Headgear,
			Weapon:    spec.Weapon,
			Canonical: measureImage("canonical_128x160", canonImg, gfx.PaperDollW, gfx.PaperDollH),
			Stages:    stageMetrics,
		}

		tc.Spec = spec
		tc.Pose = pose
		rendered = append(rendered, renderedCombo{
			Case:      tc,
			Canonical: canonImg,
			Stages:    stageImgs,
			QA:        qaItem,
		})
		qaInputs = append(qaInputs, qaItem)
	}

	// Evaluate QA first so sheet badges & foot baselines are accurate
	pngPaths := []string{
		filepath.Join(cfg.OutDir, "viewport_5stage_comparison.png"),
		filepath.Join(cfg.OutDir, "viewport_4dir_sheet.png"),
		filepath.Join(cfg.OutDir, "viewport_body_matrix.png"),
		filepath.Join(cfg.OutDir, "viewport_hair_beard_sheet.png"),
	}
	isGearPreset := strings.EqualFold(strings.TrimSpace(cfg.Preset), "gear")
	if isGearPreset {
		pngPaths = append(pngPaths, filepath.Join(cfg.OutDir, "viewport_gear_npc_sheet.png"))
	}
	report := evaluateQAReport(cfg.Preset, cfg.OutDir, pngPaths, qaInputs)

	// Attach evaluated QA back to rendered items
	for i := range rendered {
		rendered[i].QA = report.Combinations[i]
	}

	// Sheet 1: Main 5-Stage Viewport Comparison (class + edge + motion showcase)
	var mainItems []renderedCombo
	var dir4Items []renderedCombo
	var bodyItems []renderedCombo
	var hairItems []renderedCombo
	var npcItems []renderedCombo
	for _, it := range rendered {
		switch it.Case.Category {
		case "class", "edge", "motion", "item", "npc":
			mainItems = append(mainItems, it)
			if it.Case.Category == "npc" {
				npcItems = append(npcItems, it)
			}
		case "dir4":
			dir4Items = append(dir4Items, it)
		case "body":
			bodyItems = append(bodyItems, it)
		case "hair":
			hairItems = append(hairItems, it)
		}
	}
	if len(mainItems) == 0 {
		mainItems = rendered
	}
	if len(dir4Items) == 0 {
		dir4Items = rendered
	}
	if len(bodyItems) == 0 {
		bodyItems = rendered
	}
	if len(hairItems) == 0 {
		hairItems = rendered
	}

	sheet1 := buildFiveStageComparisonSheet("CONSOLORD 5-STAGE VIEWPORT COMPARISON", mainItems, report.Summary.ReferenceFootY160)
	if err := savePNG(pngPaths[0], sheet1); err != nil {
		return nil, fmt.Errorf("save %s: %w", pngPaths[0], err)
	}

	sheet2 := buildCompactGridSheet(
		"4-DIRECTION VIEWPORT SHEET (240PX CARD/INV)",
		"FRONT (DOWN) / RIGHT / BACK (UP) / MIRRORED LEFT - NEAREST-NEIGHBOR",
		4, 2, dir4Items, report.Summary.ReferenceFootY160,
	)
	if err := savePNG(pngPaths[1], sheet2); err != nil {
		return nil, fmt.Errorf("save %s: %w", pngPaths[1], err)
	}

	sheet3 := buildCompactGridSheet(
		"4-BODY-TYPE SILHOUETTE MATRIX (240PX CARD/INV)",
		"BALANCED / COMPACT / BROAD / TALL - BARE & EQUIPPED COMPARISON",
		4, 2, bodyItems, report.Summary.ReferenceFootY160,
	)
	if err := savePNG(pngPaths[2], sheet3); err != nil {
		return nil, fmt.Errorf("save %s: %w", pngPaths[2], err)
	}

	sheet4 := buildCompactGridSheet(
		"HAIR, BEARD, HAT & 4-DIR MATRIX (240PX CARD/INV)",
		"SHORT_SPIKY / LONG_WAVY / CURLY_MESSY / SLICKED_BACK / BEARDS / SPEC / HAT CLIP",
		4, 2, hairItems, report.Summary.ReferenceFootY160,
	)
	if err := savePNG(pngPaths[3], sheet4); err != nil {
		return nil, fmt.Errorf("save %s: %w", pngPaths[3], err)
	}
	if isGearPreset {
		if len(npcItems) == 0 {
			npcItems = rendered
		}
		sheet5 := buildCompactGridSheet(
			"GEAR NPC P0 / BALD VERIFICATION (240PX CARD/INV)",
			"TAVERN_KEEPER / BISHOP - PRESET & BALD (NO HAIR, NO BEARD, NO HEADGEAR) - DOWN/RIGHT/UP/LEFT",
			4, 2, npcItems, report.Summary.ReferenceFootY160,
		)
		if err := savePNG(pngPaths[4], sheet5); err != nil {
			return nil, fmt.Errorf("save %s: %w", pngPaths[4], err)
		}
	}

	// Write QA reports according to -qa-report option
	reportPaths, err := emitQAReports(cfg.OutDir, cfg.QAReport, report)
	if err != nil {
		return nil, err
	}

	return &RunResult{
		PNGPaths:    pngPaths,
		ReportPaths: reportPaths,
		Report:      report,
	}, nil
}

func emitQAReports(outDir, mode string, report QAReport) ([]string, error) {
	m := strings.ToLower(strings.TrimSpace(mode))
	if m == "" || m == "none" || m == "false" || m == "off" {
		return nil, nil
	}

	var paths []string
	switch m {
	case "true", "both", "all":
		jp := filepath.Join(outDir, "qa-report.json")
		mp := filepath.Join(outDir, "qa-report.md")
		if err := writeQAReportJSON(jp, report); err != nil {
			return nil, err
		}
		if err := writeQAReportMarkdown(mp, report); err != nil {
			return nil, err
		}
		paths = append(paths, jp, mp)
	case "json":
		jp := filepath.Join(outDir, "qa-report.json")
		if err := writeQAReportJSON(jp, report); err != nil {
			return nil, err
		}
		paths = append(paths, jp)
	case "md", "markdown":
		mp := filepath.Join(outDir, "qa-report.md")
		if err := writeQAReportMarkdown(mp, report); err != nil {
			return nil, err
		}
		paths = append(paths, mp)
	default:
		// Explicit path specified by user
		ext := strings.ToLower(filepath.Ext(mode))
		switch ext {
		case ".md", ".markdown":
			if err := writeQAReportMarkdown(mode, report); err != nil {
				return nil, err
			}
			paths = append(paths, mode)
		default:
			if err := writeQAReportJSON(mode, report); err != nil {
				return nil, err
			}
			paths = append(paths, mode)
		}
	}
	return paths, nil
}

func buildCases(preset string) []PreviewCase {
	if strings.EqualFold(strings.TrimSpace(preset), "gear") {
		return buildGearCases()
	}
	idleDown := gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: gfx.DirDown}
	idleRight := gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: gfx.DirRight}

	var cases []PreviewCase

	// 1. Bare bald base + 4 Playable classes (front-facing idle, balanced)
	for _, cls := range []string{"base", "knight", "archer", "merchant", "mage"} {
		spec := gfx.DefaultClassAvatar(cls, "warm", "calm", "", "brown")
		spec.BodyType = "balanced"
		cases = append(cases, PreviewCase{
			ID:       fmt.Sprintf("class_%s_down", cls),
			Label:    fmt.Sprintf("DEFAULT %s FRONT", strings.ToUpper(cls)),
			Category: "class",
			Spec:     spec,
			Pose:     idleDown,
		})
	}

	// 2. Complex / boundary combinations from character redesign spec
	broadKnight := gfx.DefaultClassAvatar("knight", "warm", "determined", "iron_helm", "black")
	broadKnight.BodyType = "broad"
	cases = append(cases, PreviewCase{
		ID:       "edge_broad_knight_helm",
		Label:    "BROAD KNIGHT FULL HELM",
		Category: "edge",
		Spec:     broadKnight,
		Pose:     idleRight,
	})

	beardedMerchant := gfx.DefaultClassAvatar("merchant", "light", "cheerful", "tricorn_hat", "silver")
	beardedMerchant.BodyType = "compact"
	beardedMerchant.FaceShape = "round"
	beardedMerchant.Beard = "long"
	beardedMerchant.BeardColor = "silver"
	beardedMerchant.Eyewear = "spectacles"
	cases = append(cases, PreviewCase{
		ID:       "edge_compact_bearded_merch",
		Label:    "COMPACT BEARDED MERCHANT",
		Category: "edge",
		Spec:     beardedMerchant,
		Pose:     idleDown,
	})

	tallMage := gfx.DefaultClassAvatar("mage", "tan", "calm", "wizard_hat", "auburn")
	tallMage.BodyType = "tall"
	tallMage.HairStyle = "long_wavy"
	cases = append(cases, PreviewCase{
		ID:       "edge_tall_mage_hat",
		Label:    "TALL MAGE WIZARD HAT",
		Category: "edge",
		Spec:     tallMage,
		Pose:     idleDown,
	})

	elder := data.AvatarSpec{
		BodyType:   "balanced",
		Skin:       "light",
		Face:       "white_beard",
		Beard:      "long",
		BeardColor: "silver",
		Eyewear:    "spectacles",
		HairStyle:  "bald",
		Headgear:   "none",
		Outfit:     "scholar_robe",
		Weapon:     "walking_cane",
	}
	cases = append(cases, PreviewCase{
		ID:       "edge_elder_cane",
		Label:    "ELDER WHITE BEARD CANE",
		Category: "edge",
		Spec:     elder,
		Pose:     idleRight,
	})

	// 3. Motion pose checks (walk stride + bow attack)
	walkPose := gfx.MotionPose{Frame: "stride0", ScaleY: 1, Facing: gfx.DirRight}
	cases = append(cases, PreviewCase{
		ID:       "motion_knight_stride0",
		Label:    "KNIGHT WALK STRIDE0",
		Category: "motion",
		Spec:     gfx.DefaultClassAvatar("knight", "warm", "calm", "", "brown"),
		Pose:     walkPose,
	})
	atkPose := gfx.MotionPose{Frame: "attack", ScaleY: 1, Facing: gfx.DirRight}
	cases = append(cases, PreviewCase{
		ID:       "motion_archer_attack",
		Label:    "ARCHER BOW ATTACK",
		Category: "motion",
		Spec:     gfx.DefaultClassAvatar("archer", "warm", "determined", "", "brown"),
		Pose:     atkPose,
	})

	// 4. 4-Direction consistency set
	dirClasses := []string{"knight", "merchant"}
	if preset == "full" {
		dirClasses = []string{"knight", "archer", "merchant", "mage"}
	}
	for _, cls := range dirClasses {
		spec := gfx.DefaultClassAvatar(cls, "warm", "calm", "", "brown")
		spec.BodyType = "balanced"
		for _, dir := range []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp, gfx.DirLeft} {
			cases = append(cases, PreviewCase{
				ID:       fmt.Sprintf("dir4_%s_%s", cls, dirName(dir)),
				Label:    fmt.Sprintf("%s %s", strings.ToUpper(cls), strings.ToUpper(dirName(dir))),
				Category: "dir4",
				Spec:     spec,
				Pose:     gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: dir, FacingLeft: dir == gfx.DirLeft},
			})
		}
	}

	// 5. 4-Body-Type silhouette matrix (bare + equipped)
	bodies := []string{"balanced", "compact", "broad", "tall"}
	for _, body := range bodies {
		bare := data.AvatarSpec{BodyType: body, Skin: "warm", HairStyle: "bald", Headgear: "none"}
		cases = append(cases, PreviewCase{
			ID:       fmt.Sprintf("body_%s_bare", body),
			Label:    fmt.Sprintf("BARE %s", strings.ToUpper(body)),
			Category: "body",
			Spec:     bare,
			Pose:     idleDown,
		})
	}
	equipClasses := []string{"knight"}
	if preset == "full" {
		equipClasses = []string{"knight", "archer", "merchant", "mage"}
	}
	for _, cls := range equipClasses {
		for _, body := range bodies {
			spec := gfx.DefaultClassAvatar(cls, "warm", "calm", "", "brown")
			spec.BodyType = body
			cases = append(cases, PreviewCase{
				ID:       fmt.Sprintf("body_%s_%s", body, cls),
				Label:    fmt.Sprintf("%s %s", strings.ToUpper(body), strings.ToUpper(cls)),
				Category: "body",
				Spec:     spec,
				Pose:     idleDown,
			})
		}
	}

	// 6. Hair, Beard, Spectacles & Hat-Clip Showcase (4-dir + styles)
	hairShowcase := []struct {
		id    string
		label string
		spec  data.AvatarSpec
		pose  gfx.MotionPose
	}{
		{"hair_short_spiky_down", "SHORT SPIKY + MUSTACHE", data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "short_spiky", Head: "short_spiky", HairColor: "brown", Beard: "mustache", BeardColor: "brown"}, idleDown},
		{"hair_long_wavy_down", "LONG WAVY + BLONDE", data.AvatarSpec{BodyType: "balanced", Skin: "light", HairStyle: "long_wavy", Head: "long_wavy", HairColor: "blonde", Expression: "cheerful"}, idleDown},
		{"hair_curly_messy_side", "CURLY MESSY SIDE", data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "curly_messy", Head: "curly_messy", HairColor: "auburn", Expression: "determined"}, idleRight},
		{"hair_slicked_back_up", "SLICKED BACK", data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "slicked_back", Head: "slicked_back", HairColor: "auburn"}, gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: gfx.DirUp}},
		{"hair_curly_messy_beard", "CURLY MESSY + FULL BEARD", data.AvatarSpec{BodyType: "broad", Skin: "tan", HairStyle: "curly_messy", Head: "curly_messy", HairColor: "black", Beard: "full", BeardColor: "black"}, idleDown},
		{"hair_white_beard_spec", "LONG WHITE BEARD + SPEC", data.AvatarSpec{BodyType: "balanced", Skin: "light", HairStyle: "short_spiky", Head: "short_spiky", HairColor: "silver", Beard: "long", BeardColor: "silver", Eyewear: "spectacles"}, idleDown},
		{"hair_hat_clip_mage", "HAT CLIP + LONG WAVY", data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "long_wavy", Head: "wizard_hat", Headgear: "wizard_hat", HairColor: "auburn", Outfit: "mage_robe"}, idleDown},
		{"hair_hat_clip_tricorn", "HAT CLIP + TRICORN", data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "short_spiky", Head: "tricorn_hat", Headgear: "tricorn_hat", HairColor: "brown", Beard: "brown_beard", Outfit: "merchant_coat"}, idleDown},
	}
	for _, h := range hairShowcase {
		cases = append(cases, PreviewCase{
			ID:       h.id,
			Label:    h.label,
			Category: "hair",
			Spec:     h.spec,
			Pose:     h.pose,
		})
	}

	return cases
}

func dirName(d gfx.FacingDir) string {
	switch d {
	case gfx.DirDown:
		return "down"
	case gfx.DirUp:
		return "up"
	case gfx.DirLeft:
		return "left"
	default:
		return "right"
	}
}

func frameName(f string) string {
	if f == "" {
		return "idle"
	}
	return f
}
