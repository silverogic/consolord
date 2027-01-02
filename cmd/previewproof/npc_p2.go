package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

var npcP2Roles = []string{
	"blacksmith", "merchant", "priest", "town_guard", "villager",
	"farmer", "noble", "fisher", "beggar",
}

var npcP2BodyTypes = []string{"balanced", "compact", "broad", "tall"}

func isNpcP2Preset(preset string) bool {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "npc", "npc-p2", "npc_p2", "p2":
		return true
	}
	return false
}

func baldNpcAvatar(av data.AvatarSpec) data.AvatarSpec {
	av.HairStyle = "bald"
	av.Head = "bald"
	av.Headgear = "none"
	av.Beard = "none"
	av.BeardColor = ""
	return av
}

// buildNpcP2Cases builds 9 roles x 4 body types, each in normal and bald cuts
// (72 cases), ordered role-major so the roster sheet displays 8 columns per
// role: 4 body types normal + 4 body types BALD.
func buildNpcP2Cases() []PreviewCase {
	var cases []PreviewCase
	for _, role := range npcP2Roles {
		spec := data.NpcSpec{ID: "p2_" + role, CityID: "alderbury", RoleKey: role}
		resolved, err := data.ResolveNpcSpec(spec)
		if err != nil {
			continue
		}
		for _, body := range npcP2BodyTypes {
			av := resolved.Avatar
			av.BodyType = body
			cases = append(cases, PreviewCase{
				ID:       fmt.Sprintf("%s_%s", role, body),
				Label:    strings.ToUpper(role + " " + body),
				Category: "npc_p2",
				Spec:     av,
				Pose:     gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: gfx.DirDown},
			})
		}
	}
	for _, role := range npcP2Roles {
		spec := data.NpcSpec{ID: "p2_" + role, CityID: "alderbury", RoleKey: role}
		resolved, err := data.ResolveNpcSpec(spec)
		if err != nil {
			continue
		}
		for _, body := range npcP2BodyTypes {
			av := baldNpcAvatar(resolved.Avatar)
			av.BodyType = body
			cases = append(cases, PreviewCase{
				ID:       fmt.Sprintf("%s_%s_bald", role, body),
				Label:    strings.ToUpper(role + " " + body + " BALD"),
				Category: "npc_p2",
				Spec:     av,
				Pose:     gfx.MotionPose{Frame: "idle", ScaleY: 1, Facing: gfx.DirDown},
			})
		}
	}
	// Reorder into role-major rows (normal 4 + bald 4) while keeping the two
	// construction loops simple above.
	byID := map[string]PreviewCase{}
	for _, c := range cases {
		byID[c.ID] = c
	}
	ordered := make([]PreviewCase, 0, len(cases))
	for _, role := range npcP2Roles {
		for _, body := range npcP2BodyTypes {
			ordered = append(ordered, byID[fmt.Sprintf("%s_%s", role, body)])
		}
		for _, body := range npcP2BodyTypes {
			ordered = append(ordered, byID[fmt.Sprintf("%s_%s_bald", role, body)])
		}
	}
	return ordered
}

func runNpcP2PreviewProof(cfg RunConfig) (*RunResult, error) {
	if cfg.OutDir == "" {
		cfg.OutDir = "proof/npc-p2"
	}
	if err := mkdirAllOut(cfg.OutDir); err != nil {
		return nil, err
	}
	cases := buildNpcP2Cases()
	rendered := make([]renderedCombo, 0, len(cases))
	qaInputs := make([]ComboQAResult, 0, len(cases))
	for _, tc := range cases {
		spec := tc.Spec.Appearance()
		pose := tc.Pose
		if pose.ScaleY == 0 {
			pose.ScaleY = 1
		}
		canonImg, err := gfx.RenderAvatarCPU(spec, pose, 2)
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", tc.ID, err)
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
		rendered = append(rendered, renderedCombo{Case: tc, Canonical: canonImg, Stages: stageImgs, QA: qaItem})
		qaInputs = append(qaInputs, qaItem)
	}
	pngPath := filepath.Join(cfg.OutDir, "viewport_npc_p2_sheet.png")
	report := evaluateQAReport(cfg.Preset, cfg.OutDir, []string{pngPath}, qaInputs)
	for i := range rendered {
		rendered[i].QA = report.Combinations[i]
	}
	sheet := buildNpcP2RosterSheet("CONSOLORD NPC P2 ROLE ROSTER — 9 ROLES x 4 BODY TYPES + BALD VERIFICATION", rendered)
	if err := savePNG(pngPath, sheet); err != nil {
		return nil, fmt.Errorf("save %s: %w", pngPath, err)
	}
	reportPaths, err := emitQAReports(cfg.OutDir, cfg.QAReport, report)
	if err != nil {
		return nil, err
	}
	return &RunResult{
		PNGPaths:    []string{pngPath},
		ReportPaths: reportPaths,
		Report:      report,
	}, nil
}

func mkdirAllOut(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

// buildNpcP2RosterSheet renders a readable 9-row x 8-column roster: one row per
// role, columns 0-3 = balanced/compact/broad/tall normal, columns 4-7 = the
// same four body types in BALD (no hair / no headgear / no beard) for the
// owner verification rule. The 240px card viewport is used in every cell.
func buildNpcP2RosterSheet(title string, items []renderedCombo) *image.NRGBA {
	const (
		headerH = 64
		pad     = 14
		rowHdrW = 136
		cols    = 8
		cellW   = 206
		cellH   = 274
		stage   = 2 // card_inv_240
	)
	vp := InGameViewports[stage]
	totalW := pad + rowHdrW + cols*(cellW+8) + pad
	rows := (len(items) + cols - 1) / cols
	if rows < 1 {
		rows = 1
	}
	totalH := headerH + 28 + pad + rows*(cellH+pad)
	canvas := image.NewNRGBA(image.Rect(0, 0, totalW, totalH))
	fillRect(canvas, canvas.Bounds(), colSheetBg)
	fillRect(canvas, image.Rect(0, 0, totalW, headerH), colHeaderBg)
	drawHLine(canvas, 0, totalW-1, headerH-1, colGridBorder)
	drawText(canvas, title, pad, 14, 2, colAccentGold)
	sub := fmt.Sprintf("ROWS: 9 ROLES  |  COLS 1-4: BALANCED/COMPACT/BROAD/TALL  |  COLS 5-8: SAME 4 BODY TYPES BALD (NO HAIR/HEADGEAR/BEARD)  |  N=%d", len(items))
	drawText(canvas, sub, pad, 42, 1, colTextMuted)

	colHdrY := headerH
	hdr := []string{"BALANCED", "COMPACT", "BROAD", "TALL", "BALANCED BALD", "COMPACT BALD", "BROAD BALD", "TALL BALD"}
	for c, h := range hdr {
		x0 := pad + rowHdrW + c*(cellW+8)
		tw := measureTextWidth(h, 1)
		drawText(canvas, h, x0+(cellW-tw)/2, colHdrY+8, 1, colAccentGold)
	}
	drawHLine(canvas, 0, totalW-1, colHdrY+27, colGridBorder)

	for idx, item := range items {
		row := idx / cols
		col := idx % cols
		x0 := pad + rowHdrW + col*(cellW+8)
		y0 := colHdrY + 28 + pad + row*(cellH+pad)
		if col == 0 {
			role := npcP2Roles[row%len(npcP2Roles)]
			drawText(canvas, strings.ToUpper(role), pad+4, y0+cellH/2-18, 2, colTextLight)
			drawText(canvas, "role", pad+4, y0+cellH/2+6, 1, colTextMuted)
		}
		cellRect := image.Rect(x0, y0, x0+cellW, y0+cellH)
		cellBg := color.NRGBA{0x1A, 0x1E, 0x28, 0xFF}
		if col >= 4 {
			cellBg = color.NRGBA{0x1E, 0x1A, 0x26, 0xFF}
		}
		fillRect(canvas, cellRect, cellBg)
		drawRectBorder(canvas, cellRect, colGridBorder)

		sx := x0 + (cellW-vp.Width)/2
		sy := y0 + 10
		frameRect := image.Rect(sx, sy, sx+vp.Width, sy+vp.Height)
		drawCheckerboard(canvas, frameRect, 8, colCellBgA, colCellBgB)
		blitAlpha(canvas, item.Stages[stage], sx, sy)
		drawRectBorder(canvas, frameRect, colGridBorder)

		// Labels below the 240px card: role/body + QA status; IDs already encode
		// the exact body type and bald flag.
		body := item.Case.Spec.BodyType
		bald := strings.HasSuffix(item.Case.ID, "_bald")
		l1 := strings.ToUpper(body)
		if bald {
			l1 = "BALD · " + l1
		}
		tw1 := measureTextWidth(l1, 1)
		drawText(canvas, l1, x0+(cellW-tw1)/2, sy+vp.Height+7, 1, colTextLight)
		l2 := "QA: " + strings.ToUpper(item.QA.Status)
		tw2 := measureTextWidth(l2, 1)
		statusCol := colBadgePass
		if item.QA.Status == "warn" {
			statusCol = colBadgeWarn
		} else if item.QA.Status == "fail" {
			statusCol = colBadgeFail
		}
		drawText(canvas, l2, x0+(cellW-tw2)/2, sy+vp.Height+21, 1, statusCol)
	}
	return canvas
}
