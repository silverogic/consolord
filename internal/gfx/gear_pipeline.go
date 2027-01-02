package gfx

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/ui"
)

// GearPipelineOptions selects the body types, directions and variants to render.
// Empty slices mean the default full matrix (all 4 body types, right/down/up,
// every canonical recipe plus every explicitly declared variant).
type GearPipelineOptions struct {
	BodyTypes []string
	Dirs      []string
	Variants  []string // all (default), canonical/base/none, or comma list of variant recipe IDs
}

// DefaultGearPipelineOptions returns the canonical P2 render matrix.
func DefaultGearPipelineOptions() GearPipelineOptions {
	return GearPipelineOptions{
		BodyTypes: append([]string(nil), AllBodyTypes...),
		Dirs:      []string{"right", "down", "up"},
		Variants:  []string{"all"},
	}
}

func parseGearVariantSelection(spec []string, expanded []data.GearRecipe) ([]data.GearRecipe, error) {
	canonicalOnly := false
	want := map[string]bool{}
	for _, raw := range spec {
		for _, tok := range strings.Split(raw, ",") {
			t := strings.ToLower(strings.TrimSpace(tok))
			if t == "" {
				continue
			}
			switch t {
			case "all":
				// default: keep everything
			case "canonical", "base", "none":
				canonicalOnly = true
			default:
				want[t] = true
			}
		}
	}
	if canonicalOnly && len(want) > 0 {
		return nil, fmt.Errorf("variants: cannot combine canonical with explicit variant IDs")
	}
	out := make([]data.GearRecipe, 0, len(expanded))
	if canonicalOnly {
		for _, r := range expanded {
			if r.BaseID == "" {
				out = append(out, r)
			}
		}
		return out, nil
	}
	if len(want) == 0 {
		return append(out, expanded...), nil
	}
	matched := map[string]bool{}
	for _, r := range expanded {
		match := false
		if want[strings.ToLower(r.ID)] {
			match = true
		}
		if r.VariantID != "" && want[strings.ToLower(r.VariantID)] {
			match = true
		}
		if match {
			out = append(out, r)
			matched[strings.ToLower(r.ID)] = true
			if r.VariantID != "" {
				matched[strings.ToLower(r.VariantID)] = true
			}
		}
	}
	for tok := range want {
		if !matched[tok] {
			return nil, fmt.Errorf("unknown variant %q", tok)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("variant selection matched no recipes")
	}
	return out, nil
}

func parseGearBodyTypes(spec []string) ([]string, error) {
	if len(spec) == 0 {
		return append([]string(nil), AllBodyTypes...), nil
	}
	want := map[string]bool{}
	all := false
	for _, raw := range spec {
		for _, tok := range strings.Split(raw, ",") {
			t := strings.ToLower(strings.TrimSpace(tok))
			if t == "" {
				continue
			}
			if t == "all" {
				all = true
				continue
			}
			valid := false
			for _, b := range AllBodyTypes {
				if t == b {
					valid = true
					break
				}
			}
			if !valid {
				return nil, fmt.Errorf("unknown bodytype %q (want all or %s)", t, strings.Join(AllBodyTypes, ","))
			}
			want[t] = true
		}
	}
	if all || len(want) == 0 {
		return append([]string(nil), AllBodyTypes...), nil
	}
	out := make([]string, 0, len(want))
	for _, b := range AllBodyTypes {
		if want[b] {
			out = append(out, b)
		}
	}
	return out, nil
}

func gearDirByName(name string) (FacingDir, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "right", "side":
		return DirRight, true
	case "down", "front":
		return DirDown, true
	case "up", "back":
		return DirUp, true
	case "left":
		return DirLeft, true
	default:
		return DirRight, false
	}
}

func gearDirName(d FacingDir) string {
	switch d {
	case DirDown:
		return "down"
	case DirUp:
		return "up"
	case DirLeft:
		return "left"
	default:
		return "right"
	}
}

func gearDirSuffix(d FacingDir) string {
	switch d {
	case DirDown:
		return "_down"
	case DirUp:
		return "_up"
	case DirLeft:
		return "_left"
	default:
		return ""
	}
}

func parseGearDirs(spec []string) ([]string, error) {
	canonical := []string{"right", "down", "up", "left"}
	if len(spec) == 0 {
		return []string{"right", "down", "up"}, nil
	}
	want := map[string]bool{}
	all := false
	for _, raw := range spec {
		for _, tok := range strings.Split(raw, ",") {
			t := strings.ToLower(strings.TrimSpace(tok))
			if t == "" {
				continue
			}
			if t == "all" {
				all = true
				continue
			}
			d, ok := gearDirByName(t)
			if !ok {
				return nil, fmt.Errorf("unknown dir %q (want all or right,down,up[,left])", t)
			}
			want[gearDirName(d)] = true
		}
	}
	if all || len(want) == 0 {
		return []string{"right", "down", "up"}, nil
	}
	out := make([]string, 0, len(want))
	for _, name := range canonical {
		if want[name] {
			out = append(out, name)
		}
	}
	return out, nil
}

// GearQAIssue reports one automated gear QA finding.
type GearQAIssue struct {
	Code      string `json:"code"`
	Severity  string `json:"severity"` // warn | fail
	Recipe    string `json:"recipe"`
	Slot      string `json:"slot"`
	BodyType  string `json:"body_type"`
	Direction string `json:"direction"`
	Message   string `json:"message"`
}

// GearQASummary aggregates QA results across the rendered matrix.
type GearQASummary struct {
	Layers         int            `json:"layers"`
	PassedLayers   int            `json:"passed_layers"`
	WarnLayers     int            `json:"warn_layers"`
	FailedLayers   int            `json:"failed_layers"`
	Warnings       int            `json:"warnings"`
	Failures       int            `json:"failures"`
	IssueCodeCount map[string]int `json:"issue_code_counts,omitempty"`
	Issues         []GearQAIssue  `json:"issues,omitempty"`
}

// GearLayerMetric captures deterministic per-layer pixel measurements.
type GearLayerMetric struct {
	Width           int `json:"width"`
	Height          int `json:"height"`
	OpaquePixels    int `json:"opaque_pixels"`
	SemiAlphaPixels int `json:"semi_alpha_pixels"`
	UniqueColors    int `json:"unique_colors"`
	BBoxMinX        int `json:"bbox_min_x"`
	BBoxMinY        int `json:"bbox_min_y"`
	BBoxMaxX        int `json:"bbox_max_x"`
	BBoxMaxY        int `json:"bbox_max_y"`
	BBoxWidth       int `json:"bbox_width"`
	BBoxHeight      int `json:"bbox_height"`
	FootY           int `json:"foot_y"`
}

// GearLayerOutput is one rendered recipe layer and its PNG bytes.
type GearLayerOutput struct {
	RecipeID  string          `json:"recipe_id"`
	Slot      string          `json:"slot"`
	BodyType  string          `json:"body_type"`
	Direction string          `json:"direction"`
	RelPath   string          `json:"rel_path"`
	Metric    GearLayerMetric `json:"metric"`
	Issues    []GearQAIssue   `json:"issues,omitempty"`
	Image     *image.NRGBA    `json:"-"`
	PNG       []byte          `json:"-"`
}

// GearTokenCatalogEntry is a serializable token palette row.
type GearTokenCatalogEntry struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Outline   string `json:"outline"`
	Shadow    string `json:"shadow"`
	Mid       string `json:"mid"`
	Highlight string `json:"highlight"`
	Specular  string `json:"specular,omitempty"`
	Deep      string `json:"deep,omitempty"`
}

// GearSilhouetteCatalog documents the legacy silhouette fields of a recipe.
type GearSilhouetteCatalog struct {
	Thickness float64 `json:"thickness"`
	Collar    string  `json:"collar"`
	Sleeve    string  `json:"sleeve"`
	Hem       string  `json:"hem"`
	Belt      bool    `json:"belt"`
	Pauldrons bool    `json:"pauldrons"`
	Bib       bool    `json:"bib,omitempty"`
	Straps    bool    `json:"straps,omitempty"`
	Stole     bool    `json:"stole,omitempty"`
}

// GearMaterialCatalog documents the v2 material/pattern/fold/wear metadata.
type GearMaterialCatalog struct {
	Kind       string  `json:"kind,omitempty"`
	Weave      string  `json:"weave,omitempty"`
	Grain      float64 `json:"grain,omitempty"`
	Sheen      float64 `json:"sheen,omitempty"`
	Links      int     `json:"links,omitempty"`
	Weathering bool    `json:"weathering,omitempty"`
}

type GearPatternCatalog struct {
	Kind   string    `json:"kind,omitempty"`
	Token  string    `json:"token,omitempty"`
	Scale  int       `json:"scale,omitempty"`
	Bands  []float64 `json:"bands,omitempty"`
	Repeat int       `json:"repeat,omitempty"`
	Width  int       `json:"width,omitempty"`
	Offset float64   `json:"offset,omitempty"`
}

type GearFoldCatalog struct {
	Kind     string  `json:"kind,omitempty"`
	Count    int     `json:"count,omitempty"`
	Strength float64 `json:"strength,omitempty"`
	Anchor   string  `json:"anchor,omitempty"`
}

type GearWearCatalog struct {
	Kind   string  `json:"kind,omitempty"`
	Amount float64 `json:"amount,omitempty"`
	Seed   int     `json:"seed,omitempty"`
}

type GearTrimCatalog struct {
	Collar  bool `json:"collar,omitempty"`
	Cuffs   bool `json:"cuffs,omitempty"`
	Hem     bool `json:"hem,omitempty"`
	Belt    bool `json:"belt,omitempty"`
	Buckle  bool `json:"buckle,omitempty"`
	Rivets  bool `json:"rivets,omitempty"`
	Buttons bool `json:"buttons,omitempty"`
	Lacing  bool `json:"lacing,omitempty"`
	Bib     bool `json:"bib,omitempty"`
	Straps  bool `json:"straps,omitempty"`
	Stole   bool `json:"stole,omitempty"`
	Pockets bool `json:"pockets,omitempty"`
}

type GearDirectionMetric struct {
	Direction    string `json:"direction"`
	OpaquePixels int    `json:"opaque_pixels"`
	UniqueColors int    `json:"unique_colors"`
	BBoxWidth    int    `json:"bbox_width"`
	BBoxHeight   int    `json:"bbox_height"`
	FootY        int    `json:"foot_y"`
}

type GearBodyMetric struct {
	BodyType     string `json:"body_type"`
	Direction    string `json:"direction"`
	OpaquePixels int    `json:"opaque_pixels"`
	BBoxWidth    int    `json:"bbox_width"`
	BBoxHeight   int    `json:"bbox_height"`
	FootY        int    `json:"foot_y"`
}

type GearRecipeCatalogEntry struct {
	ID             string                `json:"id"`
	BaseID         string                `json:"base_id,omitempty"`
	VariantID      string                `json:"variant_id,omitempty"`
	VariantTags    []string              `json:"variant_tags,omitempty"`
	Slot           string                `json:"slot"`
	Version        int                   `json:"version"`
	Silhouette     GearSilhouetteCatalog `json:"silhouette"`
	PrimaryToken   string                `json:"primary_token"`
	TrimToken      string                `json:"trim_token,omitempty"`
	AccentToken    string                `json:"accent_token,omitempty"`
	PrimaryRamp    [3]string             `json:"primary_ramp"`
	TrimRamp       [3]string             `json:"trim_ramp"`
	AccentRamp     [3]string             `json:"accent_ramp,omitempty"`
	Material       GearMaterialCatalog   `json:"material"`
	AccentMaterial GearMaterialCatalog   `json:"accent_material,omitempty"`
	Pattern        GearPatternCatalog    `json:"pattern,omitempty"`
	Folds          GearFoldCatalog       `json:"folds,omitempty"`
	Wear           GearWearCatalog       `json:"wear,omitempty"`
	Trims          GearTrimCatalog       `json:"trims,omitempty"`
	Emblem         string                `json:"emblem,omitempty"`
	BackDetail     string                `json:"back_detail,omitempty"`
	Variants       []string              `json:"variants,omitempty"`
	Tags           []string              `json:"tags,omitempty"`
	Directions     []GearDirectionMetric `json:"directions"`
	Bodies         []GearBodyMetric      `json:"bodies"`
	DownUpDiffPct  float64               `json:"down_up_diff_pct,omitempty"`
	HasDownUpDiff  bool                  `json:"has_down_up_diff,omitempty"`
}

type GearMeasurementCatalog struct {
	Canvas     string   `json:"canvas"`
	Motion     string   `json:"motion"`
	BodyTypes  []string `json:"body_types"`
	Directions []string `json:"directions"`
	Spec       string   `json:"spec"`
}

// GearCatalog is the deterministic catalog.json document.
type GearCatalog struct {
	SchemaVersion   int                      `json:"schema_version"`
	Tool            string                   `json:"tool"`
	Measurement     GearMeasurementCatalog   `json:"measurement"`
	BaseRecipeCount int                      `json:"base_recipe_count"`
	VariantCount    int                      `json:"variant_count"`
	RecipeCount     int                      `json:"recipe_count"` // base + variants (rendered recipe instances)
	TokenCount      int                      `json:"token_count"`
	Tokens          []GearTokenCatalogEntry  `json:"tokens"`
	Recipes         []GearRecipeCatalogEntry `json:"recipes"`
	Variants        []GearRecipeCatalogEntry `json:"variants,omitempty"`
	QAChecklist     []string                 `json:"qa_checklist"`
	QA              GearQASummary            `json:"qa"`
	IconCount       int                      `json:"icon_count"`
	Icons           []GearIconCatalogEntry   `json:"icons,omitempty"`
	Sheets          []string                 `json:"sheets"`
	Tests           []string                 `json:"tests"`
}

// GearQAChecklist documents the automated QA gates (existing + P2 additions).
func GearQAChecklist() []string {
	return []string{
		"resolution_mismatch",
		"coverage_empty",
		"coverage_low",
		"pure_black_or_alpha",
		"palette_violation",
		"fringe_detected",
		"material_missing",
		"direction_too_similar",
		"socket_misaligned",
		"body_fit_gap",
		"orphan_pixels",
		"determinism_mismatch",
	}
}

// GearPipelineResult contains the full deterministic pipeline output.
type GearPipelineResult struct {
	Options     GearPipelineOptions
	Layers      []GearLayerOutput
	Icons       map[string]*image.NRGBA
	Sheets      map[string]*image.NRGBA
	Catalog     GearCatalog
	CatalogJSON []byte
	CatalogMD   []byte
	Manifest    string
	QA          GearQASummary
}

func hex3String(r [3]uint32) [3]string {
	return [3]string{
		fmt.Sprintf("#%06X", r[0]),
		fmt.Sprintf("#%06X", r[1]),
		fmt.Sprintf("#%06X", r[2]),
	}
}

func rgbaHex(c color.RGBA) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func warmGearLayer(im *image.NRGBA) {
	for i := 0; i < len(im.Pix); i += 4 {
		if im.Pix[i+3] == 255 && im.Pix[i] < 26 && im.Pix[i+1] < 26 && im.Pix[i+2] < 26 {
			im.Pix[i], im.Pix[i+1], im.Pix[i+2] = ui.ColInk.R, ui.ColInk.G, ui.ColInk.B
		}
	}
}

func encodeNRGBA(im *image.NRGBA) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func measureGearImage(im *image.NRGBA) GearLayerMetric {
	b := im.Bounds()
	m := GearLayerMetric{
		Width: b.Dx(), Height: b.Dy(),
		BBoxMinX: b.Dx(), BBoxMinY: b.Dy(),
		BBoxMaxX: -1, BBoxMaxY: -1,
	}
	colors := map[color.NRGBA]bool{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := im.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			if c.A < 255 {
				m.SemiAlphaPixels++
			}
			m.OpaquePixels++
			colors[c] = true
			if x < m.BBoxMinX {
				m.BBoxMinX = x
			}
			if x > m.BBoxMaxX {
				m.BBoxMaxX = x
			}
			if y < m.BBoxMinY {
				m.BBoxMinY = y
			}
			if y > m.BBoxMaxY {
				m.BBoxMaxY = y
			}
		}
	}
	m.UniqueColors = len(colors)
	if m.OpaquePixels > 0 {
		m.BBoxWidth = m.BBoxMaxX - m.BBoxMinX + 1
		m.BBoxHeight = m.BBoxMaxY - m.BBoxMinY + 1
		m.FootY = m.BBoxMaxY
	}
	return m
}

func allowedGearColors(r data.GearRecipe) map[color.NRGBA]bool {
	allowed := map[color.NRGBA]bool{}
	addRamp := func(gr gearRamp) {
		for _, c := range gr.stops() {
			if c.A != 0 {
				allowed[c] = true
			}
		}
	}
	materialKind := r.Material.Kind
	if materialKind == "none" {
		materialKind = ""
	}
	addRamp(gearRampForRecipe(r.PrimaryToken, r.PrimaryRamp, materialKind))
	addRamp(gearRampForRecipe(r.TrimToken, r.TrimRamp, ""))
	if r.AccentToken != "" || r.AccentRamp[0] != 0 || r.AccentRamp[1] != 0 || r.AccentRamp[2] != 0 {
		kind := r.AccentMat.Kind
		if kind == "" {
			kind = "cloth"
		}
		addRamp(gearRampForRecipe(r.AccentToken, r.AccentRamp, kind))
	}
	if r.Pattern.Token != "" {
		if pr, ok := gearRampFromToken(r.Pattern.Token); ok {
			addRamp(pr)
		}
	}
	allowed[ui.ToNRGBA(ui.ColInk)] = true
	allowed[ui.ToNRGBA(ui.ColSpriteInk)] = true
	return allowed
}

func isOuterPaleFringe(im *image.NRGBA, x, y int) bool {
	c := im.NRGBAAt(x, y)
	if c.A != 255 {
		return false
	}
	mx := max(int(c.R), max(int(c.G), int(c.B)))
	mn := min(int(c.R), min(int(c.G), int(c.B)))
	if int(c.R) < 185 || int(c.G) < 185 || int(c.B) < 185 || mx-mn > 28 {
		return false
	}
	b := im.Bounds()
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < b.Min.X || nx >= b.Max.X || ny < b.Min.Y || ny >= b.Max.Y {
			continue
		}
		if im.NRGBAAt(nx, ny).A == 0 {
			return true
		}
	}
	return false
}

func checkGearLayerQA(recipe data.GearRecipe, im *image.NRGBA, m GearLayerMetric) []GearQAIssue {
	allowed := allowedGearColors(recipe)
	var issues []GearQAIssue
	add := func(code, severity, msg string) {
		issues = append(issues, GearQAIssue{
			Code: code, Severity: severity, Recipe: recipe.ID, Slot: recipe.Slot, Message: msg,
		})
	}
	outlineBad, alphaBad, paletteBad, fringeBad := 0, 0, 0, 0
	used := map[color.NRGBA]bool{}
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := im.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			used[c] = true
			if c.A < 255 {
				alphaBad++
			}
			if c.R < 26 && c.G < 26 && c.B < 26 {
				outlineBad++
			}
			if !allowed[c] {
				paletteBad++
				if isOuterPaleFringe(im, x, y) {
					fringeBad++
				}
			}
		}
	}
	if m.Width != 128 || m.Height != 160 {
		add("resolution_mismatch", "fail", fmt.Sprintf("got %dx%d, want 128x160", m.Width, m.Height))
	}
	if outlineBad > 0 || alphaBad > 0 {
		add("pure_black_or_alpha", "fail", fmt.Sprintf("pure/near-black pixels=%d, semi-alpha pixels=%d (must use opaque warm palette ink)", outlineBad, alphaBad))
	}
	if paletteBad > 0 {
		add("palette_violation", "fail", fmt.Sprintf("%d pixels outside recipe token ramps/ink", paletteBad))
	}
	if fringeBad > 0 {
		add("fringe_detected", "fail", fmt.Sprintf("%d outer pale fringe pixels", fringeBad))
	}
	if m.OpaquePixels == 0 {
		add("coverage_empty", "fail", "rendered layer has zero opaque pixels")
	} else if m.OpaquePixels < 20 {
		add("coverage_low", "warn", fmt.Sprintf("only %d opaque pixels", m.OpaquePixels))
	}
	// P1 material identity: a recipe that opts into a material must actually
	// render layered tones from that material ramp (cloth 3+ tones, metal
	// includes its specular glint stop).
	if recipe.Material.Kind != "" && recipe.Material.Kind != "none" {
		matKind := recipe.Material.Kind
		primary := gearRampForRecipe(recipe.PrimaryToken, recipe.PrimaryRamp, matKind)
		rampHits := 0
		for _, c := range []color.NRGBA{primary.deep, primary.shadow, primary.mid, primary.highlight} {
			if used[c] {
				rampHits++
			}
		}
		needSpec := primary.hasSpec && (matKind == "steel" || matKind == "iron" || matKind == "brass" || matKind == "gold" || matKind == "chain")
		specHit := !needSpec || used[primary.specular]
		minHits := 2
		if rampHits < minHits || !specHit {
			add("material_missing", "fail", fmt.Sprintf("material %s tones=%d/%d specular=%v (want >=%d tones and specular for metals)", matKind, rampHits, 4, specHit, minHits))
		}
	}
	if n := countTinyGearComponents(im, 6); n > 0 {
		add("orphan_pixels", "fail", fmt.Sprintf("%d detached component(s) <=6 pixels remain", n))
	}
	return issues
}

// countTinyGearComponents counts detached opaque components at or below maxPixels.
// dropOrphans clears <=6px islands during render, so QA verifies that contract.
func countTinyGearComponents(im *image.NRGBA, maxPixels int) int {
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return 0
	}
	seen := make([]bool, w*h)
	stack := make([]int, 0, 64)
	count := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if seen[idx] || im.NRGBAAt(b.Min.X+x, b.Min.Y+y).A == 0 {
				continue
			}
			seen[idx] = true
			stack = append(stack[:0], idx)
			size := 0
			for len(stack) > 0 {
				n := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				size++
				cx, cy := n%w, n/w
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := cx+d[0], cy+d[1]
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					j := ny*w + nx
					if seen[j] || im.NRGBAAt(b.Min.X+nx, b.Min.Y+ny).A == 0 {
						continue
					}
					seen[j] = true
					stack = append(stack, j)
				}
			}
			if size <= maxPixels {
				count++
			}
		}
	}
	return count
}

// checkGearLayerAnchorsQA verifies socket anchors and body-fit coverage for a
// single rendered layer against its body-type spec.
func checkGearLayerAnchorsQA(recipe data.GearRecipe, spec CharacterSpec, m GearLayerMetric) []GearQAIssue {
	var issues []GearQAIssue
	add := func(code, msg string) {
		issues = append(issues, GearQAIssue{
			Code: code, Severity: "fail", Recipe: recipe.ID, Slot: recipe.Slot, Message: msg,
		})
	}
	switch EquipmentSlot(recipe.Slot) {
	case SlotShoes:
		if absI(m.FootY-spec.Sockets.FootY) > 1 {
			add("socket_misaligned", fmt.Sprintf("shoe sole y=%d drifts from Sockets.FootY=%d (±1)", m.FootY, spec.Sockets.FootY))
		}
	case SlotCape:
		if recipe.ID != "pack" && !strings.HasPrefix(recipe.ID, "pack_") {
			if absI(m.BBoxMinY-spec.Sockets.CapeNeckY) > 6 {
				add("socket_misaligned", fmt.Sprintf("cape collar y=%d drifts from Sockets.CapeNeckY=%d (±6)", m.BBoxMinY, spec.Sockets.CapeNeckY))
			}
		}
	}
	switch EquipmentSlot(recipe.Slot) {
	case SlotTop, SlotFullBody:
		if m.BBoxMaxY < spec.Sockets.HipY-8 {
			add("body_fit_gap", fmt.Sprintf("hem y=%d stops above hip socket y=%d", m.BBoxMaxY, spec.Sockets.HipY))
		}
		if m.BBoxMinY > spec.Sockets.NeckY+12 {
			add("body_fit_gap", fmt.Sprintf("collar y=%d starts below neck socket y=%d", m.BBoxMinY, spec.Sockets.NeckY))
		}
	case SlotBottom:
		if m.BBoxMinY > spec.Sockets.HipY+8 {
			add("body_fit_gap", fmt.Sprintf("waist y=%d starts below hip socket y=%d", m.BBoxMinY, spec.Sockets.HipY))
		}
		if m.BBoxMaxY < spec.Sockets.HipY+12 {
			add("body_fit_gap", fmt.Sprintf("bottom hem y=%d ends above hip+12 (hip=%d)", m.BBoxMaxY, spec.Sockets.HipY))
		}
	case SlotGloves:
		if m.BBoxMaxY < spec.Sockets.HandY-8 || m.BBoxMinY > spec.Sockets.HandY+8 {
			add("body_fit_gap", fmt.Sprintf("glove bbox y=%d..%d misses hand socket y=%d", m.BBoxMinY, m.BBoxMaxY, spec.Sockets.HandY))
		}
	}
	return issues
}

func absI(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func pixelDiffPct(a, b *image.NRGBA) float64 {
	if a == nil || b == nil || a.Bounds() != b.Bounds() {
		return 0
	}
	bounds := a.Bounds()
	union, diff := 0, 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ca, cb := a.NRGBAAt(x, y), b.NRGBAAt(x, y)
			if ca.A == 0 && cb.A == 0 {
				continue
			}
			union++
			if ca != cb {
				diff++
			}
		}
	}
	if union == 0 {
		return 0
	}
	return float64(int(float64(diff)/float64(union)*10000+0.5)) / 100
}

// BuildGearPipeline loads recipes, renders the selected deterministic matrix,
// evaluates QA, builds contact sheets/catalog/manifest entirely in memory.
func BuildGearPipeline(opts GearPipelineOptions) (*GearPipelineResult, error) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		return nil, err
	}
	bodyTypes, err := parseGearBodyTypes(opts.BodyTypes)
	if err != nil {
		return nil, err
	}
	dirNames, err := parseGearDirs(opts.Dirs)
	if err != nil {
		return nil, err
	}
	selected, err := parseGearVariantSelection(opts.Variants, book.ExpandedRecipes)
	if err != nil {
		return nil, err
	}
	variantSpec := append([]string(nil), opts.Variants...)
	if len(variantSpec) == 0 {
		variantSpec = []string{"all"}
	}
	opts = GearPipelineOptions{BodyTypes: bodyTypes, Dirs: dirNames, Variants: variantSpec}

	baseRecipes := append([]data.GearRecipe(nil), book.Recipes...)
	sort.SliceStable(baseRecipes, func(i, j int) bool { return baseRecipes[i].ID < baseRecipes[j].ID })
	recipes := append([]data.GearRecipe(nil), selected...)
	sort.SliceStable(recipes, func(i, j int) bool { return recipes[i].ID < recipes[j].ID })

	res := &GearPipelineResult{
		Options: opts,
		Sheets:  map[string]*image.NRGBA{},
	}
	layerByKey := map[string]*GearLayerOutput{}
	qa := GearQASummary{IssueCodeCount: map[string]int{}}
	layerFailed := map[string]bool{}
	layerWarned := map[string]bool{}

	for _, recipe := range recipes {
		for _, body := range bodyTypes {
			spec := GetSpecForBodyType(body)
			for _, dirName := range dirNames {
				dir, _ := gearDirByName(dirName)
				im := RenderGearLayerCPU(recipe, MotionPose{Action: MotionIdle, Facing: dir, ScaleY: 1}, spec)
				warmGearLayer(im)
				metric := measureGearImage(im)
				issues := checkGearLayerQA(recipe, im, metric)
				for _, aissue := range checkGearLayerAnchorsQA(recipe, spec, metric) {
					issues = append(issues, aissue)
				}
				for i := range issues {
					issues[i].BodyType = body
					issues[i].Direction = dirName
					qa.IssueCodeCount[issues[i].Code]++
					if issues[i].Severity == "fail" {
						qa.Failures++
						layerFailed[recipe.ID+"|"+body+"|"+dirName] = true
					} else {
						qa.Warnings++
						layerWarned[recipe.ID+"|"+body+"|"+dirName] = true
					}
					qa.Issues = append(qa.Issues, issues[i])
				}
				raw, err := encodeNRGBA(im)
				if err != nil {
					return nil, err
				}
				out := GearLayerOutput{
					RecipeID:  recipe.ID,
					Slot:      recipe.Slot,
					BodyType:  body,
					Direction: dirName,
					RelPath:   filepath.ToSlash(filepath.Join(body, recipe.Slot, recipe.ID+gearDirSuffix(dir)+".png")),
					Metric:    metric,
					Issues:    issues,
					Image:     im,
					PNG:       raw,
				}
				res.Layers = append(res.Layers, out)
			}
		}
	}
	qa.Layers = len(res.Layers)
	for i := range res.Layers {
		layerByKey[res.Layers[i].RecipeID+"|"+res.Layers[i].BodyType+"|"+res.Layers[i].Direction] = &res.Layers[i]
	}

	// P1 direction similarity QA: torso garments need a distinct back design
	// (>=20% down/up pixel diff or an explicit back_detail element).
	refBody := bodyTypes[0]
	for _, b := range bodyTypes {
		if b == "balanced" {
			refBody = b
			break
		}
	}
	for _, recipe := range recipes {
		if recipe.Slot != "top" && recipe.Slot != "full_body" {
			continue
		}
		down := layerByKey[recipe.ID+"|"+refBody+"|down"]
		up := layerByKey[recipe.ID+"|"+refBody+"|up"]
		if down == nil || up == nil {
			continue
		}
		diff := pixelDiffPct(down.Image, up.Image)
		if diff < 20.0 && (recipe.BackDetail == "" || recipe.BackDetail == "none") {
			msg := fmt.Sprintf("down/up pixel diff %.1f%% < 20%% and no back_detail", diff)
			issue := GearQAIssue{
				Code: "direction_too_similar", Severity: "fail", Recipe: recipe.ID,
				Slot: recipe.Slot, BodyType: refBody, Direction: "down/up", Message: msg,
			}
			qa.IssueCodeCount[issue.Code]++
			qa.Failures++
			qa.Issues = append(qa.Issues, issue)
		}
	}

	for _, l := range res.Layers {
		key := l.RecipeID + "|" + l.BodyType + "|" + l.Direction
		if layerFailed[key] {
			qa.FailedLayers++
		} else if layerWarned[key] {
			qa.WarnLayers++
		} else {
			qa.PassedLayers++
		}
	}
	if len(qa.Issues) == 0 {
		qa.Issues = nil
		qa.IssueCodeCount = nil
	}
	res.QA = qa

	// Contact sheets are built from the already-rendered deterministic layers.
	sheets, err := buildGearContactSheets(baseRecipes, recipes, res.Options, layerByKey)
	if err != nil {
		return nil, err
	}
	// P2-5 inventory icon prototype: bbox-cropped gear layers + embedded parts.
	icons, iconEntries, err := buildGearIcons()
	if err != nil {
		return nil, err
	}
	res.Icons = icons
	if len(icons) > 0 {
		sheets["sheets/gear_icons.png"] = buildGearIconSheet(icons)
	}
	res.Sheets = sheets

	catalog := buildGearCatalog(recipes, res.Options, layerByKey, res.QA, sheets)
	catalog.Icons = iconEntries
	catalog.IconCount = len(iconEntries)
	res.Catalog = catalog
	catalogJSON, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return nil, err
	}
	catalogJSON = append(catalogJSON, '\n')
	res.CatalogJSON = catalogJSON
	res.CatalogMD = []byte(buildGearCatalogMarkdown(catalog))

	files := map[string][]byte{}
	for _, l := range res.Layers {
		files[l.RelPath] = l.PNG
	}
	for rel, im := range res.Icons {
		raw, err := encodeNRGBA(im)
		if err != nil {
			return nil, err
		}
		files[rel] = raw
	}
	for name, im := range res.Sheets {
		raw, err := encodeNRGBA(im)
		if err != nil {
			return nil, err
		}
		files[name] = raw
	}
	files["catalog.json"] = res.CatalogJSON
	files["catalog.md"] = res.CatalogMD
	res.Manifest = buildGearManifest(files)
	return res, nil
}

func buildGearManifest(files map[string][]byte) string {
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var sb strings.Builder
	for _, p := range paths {
		sum := sha256.Sum256(files[p])
		sb.WriteString(hex.EncodeToString(sum[:]))
		sb.WriteString("  ")
		sb.WriteString(filepath.ToSlash(p))
		sb.WriteString("\n")
	}
	return sb.String()
}

func materialCatalog(m data.MaterialSpec) GearMaterialCatalog {
	return GearMaterialCatalog{Kind: m.Kind, Weave: m.Weave, Grain: m.Grain, Sheen: m.Sheen, Links: m.Links, Weathering: m.Weathering}
}

func patternCatalog(p data.PatternSpec) GearPatternCatalog {
	return GearPatternCatalog{Kind: p.Kind, Token: p.Token, Scale: p.Scale, Bands: p.Bands, Repeat: p.Repeat, Width: p.Width, Offset: p.Offset}
}

func foldCatalog(f data.FoldSpec) GearFoldCatalog {
	return GearFoldCatalog{Kind: f.Kind, Count: f.Count, Strength: f.Strength, Anchor: f.Anchor}
}

func wearCatalog(w data.WearSpec) GearWearCatalog {
	return GearWearCatalog{Kind: w.Kind, Amount: w.Amount, Seed: w.Seed}
}

func trimCatalog(t data.TrimSpec) GearTrimCatalog {
	return GearTrimCatalog{
		Collar: t.Collar, Cuffs: t.Cuffs, Hem: t.Hem, Belt: t.Belt, Buckle: t.Buckle,
		Rivets: t.Rivets, Buttons: t.Buttons, Lacing: t.Lacing, Bib: t.Bib, Straps: t.Straps,
		Stole: t.Stole, Pockets: t.Pockets,
	}
}

func buildGearCatalog(recipes []data.GearRecipe, opts GearPipelineOptions, layers map[string]*GearLayerOutput, qa GearQASummary, sheets map[string]*image.NRGBA) GearCatalog {
	baseCount, variantCount := 0, 0
	for _, r := range recipes {
		if r.BaseID == "" {
			baseCount++
		} else {
			variantCount++
		}
	}
	cat := GearCatalog{
		SchemaVersion: 3,
		Tool:          "cmd/generate-gear",
		Measurement: GearMeasurementCatalog{
			Canvas: "128x160", Motion: "idle",
			BodyTypes:  append([]string(nil), opts.BodyTypes...),
			Directions: append([]string(nil), opts.Dirs...),
			Spec:       "GetSpecForBodyType + solveBodyForSpec",
		},
		BaseRecipeCount: baseCount,
		VariantCount:    variantCount,
		RecipeCount:     len(recipes),
		QAChecklist:     GearQAChecklist(),
		QA:              qa,
	}
	cat.Tests = []string{
		"TestEquipmentRecipesYAMLAndSixBodySlots",
		"TestGearBindingsComplete",
		"TestAvatarItemSyncBootsAndBack",
		"TestEquippedCapeNotDropped",
		"TestGearRecipesV2TokensAndBackCompat",
		"TestParseGearRecipesLegacyAndValidation",
		"TestGearVariantResolution",
		"TestGearVariantBudget",
		"TestGearVariantsQA",
		"TestGearRecipeTokensResolveToPaletteRamps",
		"TestGearMaterialTokensValid",
		"TestGearMatrixDeterministic",
		"TestGearGoldenManifest",
		"TestGearPipelineQA",
		"TestGearCatalogIncludesBaselineSections",
		"TestGearPresetCasesAndQAPass",
		"TestGearMaterialTextureSignatures",
		"TestGearDirectionsDistinct",
		"TestGearFitsAllBodyTypes",
		"TestGearSocketAnchors",
		"TestGearProceduralPaletteAndFringe",
		"TestGearSilhouetteReadability72px",
		"TestGearLegacyPNGMigrationPolicy",
		"TestGearItemIconsPrototype",
		"TestGearPipelineEmitsIconsAndSheet",
	}

	for _, name := range ui.GearTokenNames() {
		tok, ok := ui.GearToken(name)
		if !ok {
			continue
		}
		e := GearTokenCatalogEntry{
			Name: name, Kind: tok.Kind,
			Outline: rgbaHex(tok.Outline), Shadow: rgbaHex(tok.Shadow),
			Mid: rgbaHex(tok.Mid), Highlight: rgbaHex(tok.Highlight),
		}
		if tok.Specular.A != 0 {
			e.Specular = rgbaHex(tok.Specular)
		}
		if tok.Deep.A != 0 {
			e.Deep = rgbaHex(tok.Deep)
		}
		cat.Tokens = append(cat.Tokens, e)
	}
	cat.TokenCount = len(cat.Tokens)

	for _, r := range recipes {
		entry := GearRecipeCatalogEntry{
			ID: r.ID, BaseID: r.BaseID, VariantID: r.VariantID,
			VariantTags: append([]string(nil), r.VariantTags...),
			Slot:        r.Slot, Version: r.Version,
			Silhouette: GearSilhouetteCatalog{
				Thickness: r.Thickness, Collar: r.Collar, Sleeve: r.Sleeve, Hem: r.Hem,
				Belt: r.Belt, Pauldrons: r.Pauldrons, Bib: r.Bib, Straps: r.Straps, Stole: r.Stole,
			},
			PrimaryToken: r.PrimaryToken, TrimToken: r.TrimToken, AccentToken: r.AccentToken,
			PrimaryRamp: hex3String(r.PrimaryRamp), TrimRamp: hex3String(r.TrimRamp),
			Material: materialCatalog(r.Material), AccentMaterial: materialCatalog(r.AccentMat),
			Pattern: patternCatalog(r.Pattern), Folds: foldCatalog(r.Folds), Wear: wearCatalog(r.Wear),
			Trims: trimCatalog(r.Trims), Emblem: r.Emblem, BackDetail: r.BackDetail,
			Tags: append([]string(nil), r.Tags...),
		}
		if r.AccentRamp != [3]uint32{} {
			entry.AccentRamp = hex3String(r.AccentRamp)
		}
		for _, v := range r.Variants {
			entry.Variants = append(entry.Variants, v.ID)
		}
		for _, dirName := range opts.Dirs {
			if l := layers[r.ID+"|balanced|"+dirName]; l != nil {
				entry.Directions = append(entry.Directions, GearDirectionMetric{
					Direction: dirName, OpaquePixels: l.Metric.OpaquePixels, UniqueColors: l.Metric.UniqueColors,
					BBoxWidth: l.Metric.BBoxWidth, BBoxHeight: l.Metric.BBoxHeight, FootY: l.Metric.FootY,
				})
			}
		}
		if down := layers[r.ID+"|balanced|down"]; down != nil {
			if up := layers[r.ID+"|balanced|up"]; up != nil {
				entry.DownUpDiffPct = pixelDiffPct(down.Image, up.Image)
				entry.HasDownUpDiff = true
			}
		}
		preferredDir := "down"
		if _, ok := layers[r.ID+"|balanced|down"]; !ok {
			if len(opts.Dirs) > 0 {
				preferredDir = opts.Dirs[0]
			}
		}
		for _, body := range opts.BodyTypes {
			if l := layers[r.ID+"|"+body+"|"+preferredDir]; l != nil {
				entry.Bodies = append(entry.Bodies, GearBodyMetric{
					BodyType: body, Direction: preferredDir, OpaquePixels: l.Metric.OpaquePixels,
					BBoxWidth: l.Metric.BBoxWidth, BBoxHeight: l.Metric.BBoxHeight, FootY: l.Metric.FootY,
				})
			}
		}
		cat.Recipes = append(cat.Recipes, entry)
		if entry.VariantID != "" {
			cat.Variants = append(cat.Variants, entry)
		}
	}

	sheetNames := make([]string, 0, len(sheets))
	for name := range sheets {
		sheetNames = append(sheetNames, name)
	}
	sort.Strings(sheetNames)
	cat.Sheets = sheetNames
	return cat
}

func markdownBool(v bool) string {
	if v {
		return "Y"
	}
	return "-"
}

func buildGearCatalogMarkdown(cat GearCatalog) string {
	var sb strings.Builder
	sb.WriteString("# Consolord Gear Asset Catalog (P2 Variants)\n\n")
	sb.WriteString("- **Generated by**: `go run ./cmd/generate-gear -all -out proof/gear-p2 -bodytypes all -dirs all`\n")
	sb.WriteString("- **Deterministic manifest**: `testdata/gear_manifest.sha256` (`-update-golden` to refresh intentionally)\n")
	sb.WriteString(fmt.Sprintf("- **Canvas / motion**: %s, `%s`, `%s`\n", cat.Measurement.Canvas, cat.Measurement.Motion, cat.Measurement.Spec))
	sb.WriteString(fmt.Sprintf("- **Body types**: %s\n", strings.Join(cat.Measurement.BodyTypes, ", ")))
	sb.WriteString(fmt.Sprintf("- **Directions**: %s\n", strings.Join(cat.Measurement.Directions, ", ")))
	sb.WriteString(fmt.Sprintf("- **Base recipes**: %d / **Variants**: %d / **Recipe instances**: %d / **Tokens**: %d / **Rendered layers**: %d\n\n",
		cat.BaseRecipeCount, cat.VariantCount, cat.RecipeCount, cat.TokenCount, cat.QA.Layers))

	sb.WriteString("## QA Summary\n\n")
	sb.WriteString("| Metric | Value |\n|---|---|\n")
	sb.WriteString(fmt.Sprintf("| Rendered Layers | %d |\n", cat.QA.Layers))
	sb.WriteString(fmt.Sprintf("| Passed Layers | %d |\n", cat.QA.PassedLayers))
	sb.WriteString(fmt.Sprintf("| Warn Layers | %d |\n", cat.QA.WarnLayers))
	sb.WriteString(fmt.Sprintf("| Failed Layers | %d |\n", cat.QA.FailedLayers))
	sb.WriteString(fmt.Sprintf("| Warnings | %d |\n", cat.QA.Warnings))
	sb.WriteString(fmt.Sprintf("| Failures | %d |\n\n", cat.QA.Failures))
	if len(cat.QA.Issues) > 0 {
		sb.WriteString("### QA Issues\n\n")
		sb.WriteString("| Code | Severity | Recipe | Body | Dir | Message |\n|---|---|---|---|---|---|\n")
		for _, is := range cat.QA.Issues {
			sb.WriteString(fmt.Sprintf("| `%s` | %s | `%s` | %s | %s | %s |\n",
				is.Code, is.Severity, is.Recipe, is.BodyType, is.Direction, is.Message))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## QA Checklist\n\n")
	sb.WriteString("Code | Status\n|---|---|\n")
	for _, code := range cat.QAChecklist {
		count := 0
		if cat.QA.IssueCodeCount != nil {
			count = cat.QA.IssueCodeCount[code]
		}
		status := "PASS (0 issues)"
		if count > 0 {
			status = fmt.Sprintf("ISSUES (%d)", count)
		}
		if code == "determinism_mismatch" {
			status = "PASS (verified by `-check` double-render and TestGearMatrixDeterministic)"
		}
		sb.WriteString(fmt.Sprintf("| `%s` | %s |\n", code, status))
	}
	sb.WriteString("\n")

	sb.WriteString("## Variants\n\n")
	sb.WriteString("Variants are explicit YAML declarations only (`<base>_<variant>` deterministic ID rule, <=12/recipe, <=300 total recipe instances). Each variant shares the base recipe QA bar (palette/fringe/material/socket/fit/direction).\n\n")
	if len(cat.Variants) == 0 {
		sb.WriteString("_No variants rendered in this selection._\n\n")
	} else {
		sb.WriteString("| Full ID | Base | Variant | Slot | Tags | Primary / Trim / Accent token | Wear / Emblem | QA Notes |\n|---|---|---|---|---|---|---|---|\n")
		for _, v := range cat.Variants {
			tokens := v.PrimaryToken
			if v.TrimToken != "" {
				tokens += " / " + v.TrimToken
			}
			if v.AccentToken != "" {
				tokens += " / " + v.AccentToken
			}
			wear := orDash(v.Wear.Kind)
			if v.Wear.Amount > 0 {
				wear += fmt.Sprintf("(%.2f)", v.Wear.Amount)
			}
			emblem := orDash(v.Emblem)
			notes := "pass"
			if cat.QA.IssueCodeCount != nil {
				var bad []string
				for _, is := range cat.QA.Issues {
					if is.Recipe == v.ID && is.Severity == "fail" {
						bad = append(bad, is.Code)
					}
				}
				if len(bad) > 0 {
					notes = "fail: " + strings.Join(bad, ", ")
				}
			}
			sb.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` | %s | %s | %s | %s / %s | %s |\n",
				v.ID, v.BaseID, v.VariantID, v.Slot, orDash(strings.Join(v.VariantTags, ",")), tokens, wear, emblem, notes))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Layers — Recipe / Tone / Direction / Fit Baseline\n\n")
	sb.WriteString("Measurement: `RenderGearLayerCPU` + `MotionIdle` + `GetSpecForBodyType`; tone columns are unique opaque colors (including `ColSpriteInk` outline) on `balanced`; direction diff is down↔up RGBA difference over union opaque pixels; body columns are opaque/bbox/foot for the preferred direction (down when rendered).\n\n")
	sb.WriteString("| ID | Slot | Ver | Primary / Trim / Accent token | Silhouette | Material / Pattern / Wear | Tones R/D/U | Down↔Up diff | Balanced opaque | L(64x80) foot |\n")
	sb.WriteString("|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range cat.Recipes {
		tokens := r.PrimaryToken
		if r.TrimToken != "" {
			tokens += " / " + r.TrimToken
		}
		if r.AccentToken != "" {
			tokens += " / " + r.AccentToken
		}
		sil := fmt.Sprintf("t%.2f %s %s %s belt=%s pauld=%s", r.Silhouette.Thickness, r.Silhouette.Collar, r.Silhouette.Sleeve, r.Silhouette.Hem, markdownBool(r.Silhouette.Belt), markdownBool(r.Silhouette.Pauldrons))
		if r.Silhouette.Bib || r.Silhouette.Straps || r.Silhouette.Stole {
			sil += fmt.Sprintf(" bib=%s straps=%s stole=%s", markdownBool(r.Silhouette.Bib), markdownBool(r.Silhouette.Straps), markdownBool(r.Silhouette.Stole))
		}
		mat := "legacy"
		if r.Material.Kind != "" || r.Pattern.Kind != "" || r.Wear.Kind != "" || r.Folds.Kind != "" {
			mat = fmt.Sprintf("%s/%s/%s/%s", orDash(r.Material.Kind), orDash(r.Pattern.Kind), orDash(r.Folds.Kind), orDash(r.Wear.Kind))
		}
		tones := map[string]int{}
		for _, d := range r.Directions {
			tones[d.Direction] = d.UniqueColors
		}
		toneStr := fmt.Sprintf("%s/%s/%s", toneOrDash(tones, "right"), toneOrDash(tones, "down"), toneOrDash(tones, "up"))
		diffStr := "-"
		if r.HasDownUpDiff {
			diffStr = fmt.Sprintf("%.1f%%", r.DownUpDiffPct)
		}
		balOpaque, foot := "-", "-"
		for _, b := range r.Bodies {
			if b.BodyType == "balanced" {
				balOpaque = fmt.Sprintf("%d", b.OpaquePixels)
				foot = fmt.Sprintf("%d", b.FootY)
			}
		}
		if balOpaque == "-" && len(r.Bodies) > 0 {
			balOpaque = fmt.Sprintf("%d", r.Bodies[0].OpaquePixels)
			foot = fmt.Sprintf("%d", r.Bodies[0].FootY)
		}
		sb.WriteString(fmt.Sprintf("| `%s` | %s | v%d | %s | %s | %s | %s | %s | %s | %s |\n",
			r.ID, r.Slot, r.Version, tokens, sil, mat, toneStr, diffStr, balOpaque, foot))
	}
	sb.WriteString("\n")

	sb.WriteString("## Body-Type Fit Metrics\n\n")
	sb.WriteString("| ID | " + strings.Join(cat.Measurement.BodyTypes, " | ") + " |\n|---|" + strings.Repeat("---|", len(cat.Measurement.BodyTypes)) + "\n")
	for _, r := range cat.Recipes {
		byBody := map[string]GearBodyMetric{}
		for _, b := range r.Bodies {
			byBody[b.BodyType] = b
		}
		parts := make([]string, 0, len(cat.Measurement.BodyTypes))
		for _, bt := range cat.Measurement.BodyTypes {
			if b, ok := byBody[bt]; ok {
				parts = append(parts, fmt.Sprintf("px=%d bb=%dx%d foot=%d", b.OpaquePixels, b.BBoxWidth, b.BBoxHeight, b.FootY))
			} else {
				parts = append(parts, "-")
			}
		}
		sb.WriteString(fmt.Sprintf("| `%s` | %s |\n", r.ID, strings.Join(parts, " | ")))
	}
	sb.WriteString("\n")

	sb.WriteString("## Item Icons (P2-5 Prototype)\n\n")
	sb.WriteString("Inventory icons are generated at runtime (`gfx.RenderItemIcon`, 32x32) from each item's gear layer bbox crop or embedded head/weapon PNG. Items without a resolvable visual (consumables, accessories, missing mapping such as `chainmail`) return `ok=false` so the inventory keeps its text-tag fallback.\n\n")
	if len(cat.Icons) == 0 {
		sb.WriteString("_No icons generated._\n\n")
	} else {
		sb.WriteString("| Item | Type | Avatar Part | Recipe / Source | Icon | Opaque |\n|---|---|---|---|---|---|\n")
		for _, ic := range cat.Icons {
			recipe := orDash(ic.RecipeID)
			if ic.Source == "embedded_png" {
				recipe = "embedded_png:" + ic.AvatarPart
			}
			sb.WriteString(fmt.Sprintf("| `%s` | %s | `%s` | %s | `%s` | %d |\n",
				ic.ItemID, ic.Type, ic.AvatarPart, recipe, ic.RelPath, ic.OpaquePixels))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Gear Palette Tokens\n\n")
	sb.WriteString("All recipe colors resolve from `internal/ui/material.go` + `internal/data/gear_tokens.go`; token initial ramps equal the legacy raw hex values so P0 migration is visually neutral.\n\n")
	sb.WriteString("| Token | Kind | Outline | Shadow | Mid | Highlight | Specular |\n|---|---|---|---|---|---|---|\n")
	for _, tok := range cat.Tokens {
		spec := tok.Specular
		if spec == "" {
			spec = "-"
		}
		sb.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s | %s | %s | %s |\n",
			tok.Name, tok.Kind, tok.Outline, tok.Shadow, tok.Mid, tok.Highlight, spec))
	}
	sb.WriteString("\n")

	sb.WriteString("## Pipeline Code Map\n\n")
	sb.WriteString("| File | Role |\n|---|---|\n")
	sb.WriteString("| `internal/data/recipes.go` | GearRecipe v2 schema, token ramp resolution, ID/slot/token/material validation |\n")
	sb.WriteString("| `internal/data/gear_tokens.go` | canonical raw gear token ramp table |\n")
	sb.WriteString("| `internal/data/equipment_bindings.yaml` + `bindings.go` | data-driven outfit → bottom/gloves/shoes/wearable and back/weapon alias table |\n")
	sb.WriteString("| `internal/ui/material.go` | `MaterialRamp`, `GearToken`, `GearPaletteEntries` public material library |\n")
	sb.WriteString("| `internal/gfx/gear_generator.go` | 6-slot entry points `RenderGearLayerCPU` / `RenderEquippedBodyCPU` |\n")
	sb.WriteString("| `internal/gfx/gear_mask.go` | region-tagged logical mask + layered render orchestration |\n")
	sb.WriteString("| `internal/gfx/gear_shading.go` | direction-aware multi-tone shading, folds, AO, warm outline |\n")
	sb.WriteString("| `internal/gfx/gear_material.go` | material ramp resolution (deep/specular), weave/grain/chain/sheen/glint textures, wear |\n")
	sb.WriteString("| `internal/gfx/gear_trim.go` | collar/cuffs/hem/belt/buckle/rivets/buttons/bib/straps/lacing/stole/pockets + patterns/emblems |\n")
	sb.WriteString("| `internal/gfx/preview_cpu.go` + `paperdoll.go` + `wearable.go` | hybrid composition, legacy back preservation, binding resolution |\n")
	sb.WriteString("| `internal/gfx/gear_pipeline.go` | deterministic matrix render, variant expansion/selection, full QA, contact sheets, catalog.json/md, sha256 manifest |\n")
	sb.WriteString("| `cmd/generate-gear/main.go` | CLI (`-all`, `-check`, `-out`, `-bodytypes`, `-dirs`, `-variants`, `-update-golden`) |\n")
	sb.WriteString("| `cmd/verify-assets/main.go` | calls `gfx.VerifyGearPipeline()` (QA + golden + asset policy) |\n")
	sb.WriteString("| `cmd/previewproof/gear_cases.go` | `-preset gear` case composition (incl. variants + bald cases) |\n")
	sb.WriteString("| `internal/gfx/gear_icons.go` | P2-5 item icon prototype (`RenderGearIcon`/`RenderItemIcon` bbox-crop runtime icons) |\n\n")

	sb.WriteString("## Automated Tests\n\n")
	for _, name := range cat.Tests {
		sb.WriteString(fmt.Sprintf("- `%s`\n", name))
	}
	sb.WriteString("\n")

	sb.WriteString("## Generated Contact Sheets\n\n")
	sb.WriteString("- `sheets/gear_directions.png` — every recipe layer in right/down/up order (balanced body, rows of 4 recipes).\n")
	sb.WriteString("- `sheets/gear_bodytypes.png` — every bound outfit across balanced/compact/broad/tall.\n")
	sb.WriteString("- `sheets/gear_bald_verify.png` — bald (no hair, no headgear, no beard) character wearing every bound outfit in down/right/up/left order.\n")
	sb.WriteString("- `sheets/gear_npc_p0_bald.png` — P0 NPC presets (tavern keeper, bishop) in preset + balanced body, bald/no-headgear verification cuts.\n")
	sb.WriteString("- `sheets/gear_materials.png` — 2x zoomed material/fold/weave detail rows for representative recipes in down/right/up.\n")
	sb.WriteString("- `sheets/gear_variants.png` — every explicit variant group rendered as a bald (no hair/headgear/beard) character, base then variants, 2x zoom.\n")
	sb.WriteString("- `sheets/gear_icons.png` — P2-5 item icon prototype grid (64px cells = 32x32 icons at 2x); first cell is a bald character reference.\n")
	sb.WriteString("\n")

	sb.WriteString("## Golden / Verification Commands\n\n")
	sb.WriteString("```powershell\n")
	sb.WriteString("go run ./cmd/generate-gear -check\n")
	sb.WriteString("go run ./cmd/generate-gear -all -out proof/gear-p2 -bodytypes all -dirs all -update-golden\n")
	sb.WriteString("go run ./cmd/previewproof -out proof/gear-p2/previewproof -preset gear -fail-on-anomaly\n")
	sb.WriteString("go run ./cmd/verify-assets\n")
	sb.WriteString("go test -count=1 ./...\n")
	sb.WriteString("```\n")
	return sb.String()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func toneOrDash(m map[string]int, key string) string {
	if v, ok := m[key]; ok && v > 0 {
		return fmt.Sprintf("%d", v)
	}
	return "-"
}

// WriteGearPipeline writes every generated file under outDir.
func WriteGearPipeline(outDir string, res *GearPipelineResult) error {
	if outDir == "" {
		outDir = "proof/gear"
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	write := func(rel string, data []byte) error {
		p := filepath.Join(outDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, data, 0o644)
	}
	for _, l := range res.Layers {
		if err := write(l.RelPath, l.PNG); err != nil {
			return err
		}
	}
	iconNames := make([]string, 0, len(res.Icons))
	for name := range res.Icons {
		iconNames = append(iconNames, name)
	}
	sort.Strings(iconNames)
	for _, name := range iconNames {
		raw, err := encodeNRGBA(res.Icons[name])
		if err != nil {
			return err
		}
		if err := write(name, raw); err != nil {
			return err
		}
	}
	sheetNames := make([]string, 0, len(res.Sheets))
	for name := range res.Sheets {
		sheetNames = append(sheetNames, name)
	}
	sort.Strings(sheetNames)
	for _, name := range sheetNames {
		raw, err := encodeNRGBA(res.Sheets[name])
		if err != nil {
			return err
		}
		if err := write(name, raw); err != nil {
			return err
		}
	}
	if err := write("catalog.json", res.CatalogJSON); err != nil {
		return err
	}
	if err := write("catalog.md", res.CatalogMD); err != nil {
		return err
	}
	return write("manifest.sha256", []byte(res.Manifest))
}

func normalizeManifest(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.Join(lines, "\n") + "\n"
}

// CompareGearManifest checks the computed manifest against the golden file.
func CompareGearManifest(current, goldenPath string) error {
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		return fmt.Errorf("read gear golden %s: %w", goldenPath, err)
	}
	want := normalizeManifest(string(raw))
	got := normalizeManifest(current)
	if want == got {
		return nil
	}
	wantLines := strings.Split(want, "\n")
	gotLines := strings.Split(got, "\n")
	maxLines := max(len(wantLines), len(gotLines))
	for i := 0; i < maxLines; i++ {
		var w, g string
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if w != g {
			return fmt.Errorf("gear golden mismatch at line %d:\n  golden: %s\n  actual: %s\nrun `go run ./cmd/generate-gear -update-golden` to refresh after an intentional change", i+1, w, g)
		}
	}
	return fmt.Errorf("gear golden manifest mismatch")
}

// UpdateGearGolden writes the current manifest to goldenPath.
func UpdateGearGolden(res *GearPipelineResult, goldenPath string) error {
	if dir := filepath.Dir(goldenPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(goldenPath, []byte(res.Manifest), 0o644)
}

// locateRepoFile searches cwd and parent directories for a repo-relative path.
func locateRepoFile(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	dir, err := os.Getwd()
	if err != nil {
		return rel
	}
	for i := 0; i < 8; i++ {
		cand := filepath.Join(dir, filepath.FromSlash(rel))
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return rel
}

// VerifyGearPipeline runs the full QA matrix and compares against the golden manifest.
func VerifyGearPipeline() error {
	return VerifyGearPipelineWithGolden(locateRepoFile("testdata/gear_manifest.sha256"))
}

// VerifyGearPipelineWithGolden runs the full QA matrix and compares against goldenPath.
func VerifyGearPipelineWithGolden(goldenPath string) error {
	if err := VerifyGearAssetPolicy(); err != nil {
		return fmt.Errorf("gear asset policy: %w", err)
	}
	res, err := BuildGearPipeline(DefaultGearPipelineOptions())
	if err != nil {
		return err
	}
	if res.QA.Failures > 0 {
		return fmt.Errorf("gear pipeline QA failures=%d warnings=%d; first issue: %+v",
			res.QA.Failures, res.QA.Warnings, res.QA.Issues[0])
	}
	return CompareGearManifest(res.Manifest, goldenPath)
}
