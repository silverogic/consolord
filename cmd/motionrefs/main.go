// Command motionrefs regenerates the Blood-port motion/animation reference
// strips, manifest, and size summary under
// docs/BLOOD_PORT_SPECS/export/motion.
//
// Everything is rendered on CPU through the shipped gfx CPU paths
// (gfx.RenderAvatarCPU, gfx.BaseMotionImageForBody, gfx.HumanoidMotion.Pose,
// gfx.MonsterMotion.Pose, gfx.RenderHDDoorRGBA) so the reference sheets
// cannot drift from runtime animation behaviour.
//
// Usage (from the repository root):
//
//	go run ./cmd/motionrefs
//	go run ./cmd/motionrefs -check   # verify committed outputs match regeneration
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

const (
	exportDir = "docs/BLOOD_PORT_SPECS/export/motion"
	fps       = 60
)

var (
	dirDefs = []struct {
		name string
		dir  gfx.FacingDir
		dx   float64
		dy   float64
	}{
		{"south", gfx.DirDown, 0, 1},
		{"east", gfx.DirRight, 1, 0},
		{"north", gfx.DirUp, 0, -1},
		{"west", gfx.DirLeft, -1, 0},
	}

	classIDs = []string{"knight", "merchant", "archer", "mage"}

	monsterIDs = []string{
		"bandit", "dark_knight", "goblin", "pirate", "rock_golem",
		"sea_serpent", "skeleton", "slime", "wolf",
	}
)

// ---------- manifest schema ----------

type FrameMeta struct {
	Index         int     `json:"index"`
	FrameIndex    int     `json:"frame_index"`
	Row           int     `json:"row"`
	Direction     string  `json:"direction,omitempty"`
	Frame         string  `json:"frame"`
	Label         string  `json:"label,omitempty"`
	Tick          int     `json:"tick"`
	TickExact     float64 `json:"tick_exact,omitempty"`
	Phase         int     `json:"phase,omitempty"`
	DurationTicks int     `json:"duration_ticks"`
	HoldTicks     float64 `json:"hold_ticks,omitempty"`
	KeyIndex      int     `json:"key_index,omitempty"`
	OpenProgress  float64 `json:"open_progress,omitempty"`
	OffsetX       float64 `json:"offset_x,omitempty"`
	OffsetY       float64 `json:"offset_y,omitempty"`
	Bob           float64 `json:"bob,omitempty"`
	Sit           float64 `json:"sit,omitempty"`
}

type StripMeta struct {
	ID                string      `json:"id"`
	File              string      `json:"file"`
	Action            string      `json:"action"`
	Class             string      `json:"class"`
	Variant           string      `json:"variant"`
	Direction         string      `json:"direction"`
	Directions        []string    `json:"directions,omitempty"`
	Rows              int         `json:"rows"`
	Columns           int         `json:"columns"`
	FrameCount        int         `json:"frame_count"`
	ClipDurationTicks int         `json:"clip_duration_ticks"`
	ClipDurationMs    float64     `json:"clip_duration_ms"`
	Loop              bool        `json:"loop"`
	Scaling           string      `json:"scaling"`
	NativeCanvas      string      `json:"native_canvas,omitempty"`
	CellWidth         int         `json:"cell_width"`
	CellHeight        int         `json:"cell_height"`
	CanvasWidth       int         `json:"canvas_width"`
	CanvasHeight      int         `json:"canvas_height"`
	FileBytes         int         `json:"file_bytes"`
	SHA256            string      `json:"sha256"`
	SourceFunctions   []string    `json:"source_functions"`
	Notes             []string    `json:"notes,omitempty"`
	Frames            []FrameMeta `json:"frames"`
}

type Timings struct {
	TickRateHz               int               `json:"tick_rate_hz"`
	WalkTicks                int               `json:"walk_ticks"`
	WalkStrideFrames         int               `json:"walk_stride_frames"`
	WalkFullCycleTicks       int               `json:"walk_full_cycle_ticks"`
	RunTicks                 int               `json:"run_ticks"`
	RunFullCycleTicks        int               `json:"run_full_cycle_ticks"`
	AttackTicks              int               `json:"attack_ticks"`
	AttackKeyPhases          []int             `json:"attack_key_phases_per_mille"`
	AttackKeyTicks           []float64         `json:"attack_key_ticks"`
	AttackKeyBands           []int             `json:"attack_key_bands_per_mille"`
	AttackLungeCurve         map[string]any    `json:"attack_lunge_curve"`
	CombatFXTicks            map[string]int    `json:"combat_fx_ticks"`
	IdleLoopTicks            int               `json:"idle_loop_ticks"`
	IdleInhaleTicks          [2]int            `json:"idle_inhale_tick_range"`
	IdleBlinkPeriodTicks     int               `json:"idle_blink_period_ticks"`
	IdleBlinkWindowTicks     [2]int            `json:"idle_blink_window_ticks"`
	SitDownTicks             int               `json:"sit_down_ticks"`
	StandTicks               int               `json:"stand_ticks"`
	SitLoopTicks             int               `json:"sit_loop_ticks"`
	SitBlinkPeriodTicks      int               `json:"sit_blink_period_ticks"`
	TalkTicks                int               `json:"talk_ticks"`
	HurtTicks                int               `json:"hurt_ticks"`
	PullTicks                int               `json:"pull_ticks"`
	SupineBowPullTicks       int               `json:"supine_bow_pull_ticks"`
	DoorTransitionTicks      int               `json:"door_transition_ticks"`
	DoorSwitchTick           int               `json:"door_switch_tick"`
	DoorFullOpenTick         float64           `json:"door_full_open_tick"`
	DoorFrames               int               `json:"door_frames"`
	DoorNativeCanvas         string            `json:"door_native_canvas"`
	DoorStyles               []string          `json:"door_styles"`
	DoorGlowColours          map[string]string `json:"door_glow_colours"`
	NpcPatrolStepTicks       int               `json:"npc_patrol_step_ticks"`
	NpcWalkTicks             int               `json:"npc_walk_ticks"`
	NpcIdlePeriodTicks       map[string]int    `json:"npc_idle_period_ticks"`
	NpcInteractRadiusTiles   int               `json:"npc_interact_radius_tiles"`
	MonsterStepTicks         int               `json:"monster_step_ticks"`
	MonsterWalkTicks         int               `json:"monster_walk_ticks"`
	MonsterIdleAltTicks      int               `json:"monster_idle_alt_ticks"`
	MonsterTargetHeightPx    int               `json:"monster_target_height_px"`
	MonsterStepChance        float64           `json:"monster_step_chance"`
	ExploreTargetHeightPx    int               `json:"explore_target_height_px"`
	DetailTargetHeightPx     int               `json:"detail_target_height_px"`
	CharacterNativeCanvas    string            `json:"character_native_canvas"`
	AnimationFrameTickPeriod int               `json:"animation_frame_tick_period"`
}

type Totals struct {
	StripCount    int `json:"strip_count"`
	PNGCount      int `json:"png_count"`
	TotalFrames   int `json:"total_frames"`
	TotalPNGBytes int `json:"total_png_bytes"`
}

type Manifest struct {
	Schema      string            `json:"schema"`
	Generator   string            `json:"generator"`
	Spec        string            `json:"spec"`
	Conventions map[string]string `json:"conventions"`
	Timings     Timings           `json:"timings"`
	Totals      Totals            `json:"totals"`
	Strips      []StripMeta       `json:"strips"`
}

func buildTimings() Timings {
	return Timings{
		TickRateHz:               fps,
		WalkTicks:                14,
		WalkStrideFrames:         8,
		WalkFullCycleTicks:       28,
		RunTicks:                 9,
		RunFullCycleTicks:        18,
		AttackTicks:              20,
		AttackKeyPhases:          []int{240, 470, 600, 820},
		AttackKeyTicks:           []float64{4.8, 9.4, 12.0, 16.4},
		AttackKeyBands:           []int{355, 535, 710},
		AttackLungeCurve:         map[string]any{"p<0.3": "-12*p/0.3", "0.3<=p<0.5": "-12+162*(p-0.3)/0.2", "0.5<=p<0.6": "150", "p>=0.6": "150*(1-p)/0.4", "combat_scale": 1.52, "dagger_multiplier": 1.15},
		CombatFXTicks:            map[string]int{"melee": 20, "skill": 22, "shield": 14, "heal": 16},
		IdleLoopTicks:            96,
		IdleInhaleTicks:          [2]int{34, 74},
		IdleBlinkPeriodTicks:     191,
		IdleBlinkWindowTicks:     [2]int{185, 190},
		SitDownTicks:             6,
		StandTicks:               6,
		SitLoopTicks:             120,
		SitBlinkPeriodTicks:      191,
		TalkTicks:                18,
		HurtTicks:                14,
		PullTicks:                20,
		SupineBowPullTicks:       64,
		DoorTransitionTicks:      36,
		DoorSwitchTick:           18,
		DoorFullOpenTick:         12.96,
		DoorFrames:               12,
		DoorNativeCanvas:         "40x52",
		DoorStyles:               []string{"tavern", "chapel", "arch"},
		DoorGlowColours:          map[string]string{"tavern": "#F5B852", "chapel": "#9CD8F5", "arch": "#E8DCC0"},
		NpcPatrolStepTicks:       70,
		NpcWalkTicks:             14,
		NpcIdlePeriodTicks:       map[string]int{"default": 150, "work_hammer_forge_trade_read_fish_beg": 180, "preach": 240},
		NpcInteractRadiusTiles:   2,
		MonsterStepTicks:         54,
		MonsterWalkTicks:         14,
		MonsterIdleAltTicks:      36,
		MonsterTargetHeightPx:    54,
		MonsterStepChance:        0.55,
		ExploreTargetHeightPx:    72,
		DetailTargetHeightPx:     240,
		CharacterNativeCanvas:    "128x160",
		AnimationFrameTickPeriod: 30,
	}
}

// ---------- generator ----------

type generator struct {
	assetsRoot string
	outputs    map[string][]byte
	strips     []StripMeta
}

func newGenerator(assetsRoot string) *generator {
	return &generator{
		assetsRoot: assetsRoot,
		outputs:    make(map[string][]byte),
	}
}

func (g *generator) assetPath(rel string) string {
	return filepath.Join(g.assetsRoot, filepath.FromSlash(rel))
}

func (g *generator) loadPNG(rel string) (*image.NRGBA, error) {
	f, err := os.Open(g.assetPath(rel))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	b := im.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), im, b.Min, draw.Src)
	return out, nil
}

func (g *generator) addStrip(sm StripMeta, ss sheetSpec) error {
	if ss.cellBG.A == 0 {
		ss.cellBG = cellBG
	}
	sheet := buildSheet(ss)
	raw, err := encodePNG(sheet)
	if err != nil {
		return err
	}
	if sm.File == "" {
		sm.File = sm.ID + ".png"
	}
	if _, dup := g.outputs[sm.File]; dup {
		return fmt.Errorf("duplicate strip file %s", sm.File)
	}
	sum := sha256.Sum256(raw)
	sm.SHA256 = hex.EncodeToString(sum[:])
	sm.FileBytes = len(raw)
	sm.CanvasWidth = sheet.Bounds().Dx()
	sm.CanvasHeight = sheet.Bounds().Dy()
	sm.Rows = len(ss.rows)
	sm.Columns = len(ss.colLabels)
	if sm.FrameCount == 0 {
		sm.FrameCount = sm.Rows * sm.Columns
	}
	sm.CellWidth = ss.cellW
	sm.CellHeight = ss.cellH
	sm.ClipDurationMs = math.Round(float64(sm.ClipDurationTicks)/float64(fps)*1000000) / 1000

	// Fill row/column/direction metadata deterministically.
	for i := range sm.Frames {
		row := i / sm.Columns
		col := i % sm.Columns
		sm.Frames[i].Index = i
		sm.Frames[i].FrameIndex = col
		sm.Frames[i].Row = row
		if sm.Frames[i].Direction == "" && row < len(ss.rowDirections) {
			sm.Frames[i].Direction = ss.rowDirections[row]
		}
	}
	g.outputs[sm.File] = raw
	g.strips = append(g.strips, sm)
	return nil
}

func (g *generator) manifest() Manifest {
	totalBytes := 0
	totalFrames := 0
	for _, s := range g.strips {
		totalBytes += s.FileBytes
		totalFrames += len(s.Frames)
	}
	return Manifest{
		Schema:      "consolord.blood_motion_refs.v1",
		Generator:   "go run ./cmd/motionrefs -out " + exportDir,
		Spec:        "docs/BLOOD_PORT_SPECS/07_camera_lighting_animation.md",
		Conventions: buildConventions(),
		Timings:     buildTimings(),
		Totals: Totals{
			StripCount:    len(g.strips),
			PNGCount:      len(g.strips),
			TotalFrames:   totalFrames,
			TotalPNGBytes: totalBytes,
		},
		Strips: g.strips,
	}
}

func buildConventions() map[string]string {
	return map[string]string{
		"tick_unit":               "1 tick = 1/60 s (60 fps); no separate frame unit exists (07 doc §3.1)",
		"character_native_canvas": "128x160 px; bottom-centre anchor at the foot baseline",
		"explore_72":              "128x160 -> 58x72 nearest (0.45 scale / targetH 72; 02_render_pipeline.md §3)",
		"detail_240":              "128x160 -> 192x240 nearest (targetH 240 card/inventory/combat detail stage; asset_manifest viewport_stages)",
		"monster_in_game":         "112x112 -> 54x54 nearest (targetH 54, app.go:1540); sprite is 2-frame idle/move",
		"door_native":             "40x52 px (HDDoorW/HDDoorH, wall_door.go:39-40); sheets are 4x nearest (160x208)",
		"sheet_background":        "reference backdrop only; transparent sprite pixels are composited over the sheet cell colour",
		"determinism":             "CPU-only rendering, fixed sample ticks, sorted JSON keys/entries, PNG BestCompression, no timestamps",
		"frame_phase":             "MotionPose.Phase is action progress in thousandths (0..1000); attack key phases are ALSO thousandths, not ticks",
		"loop_rule":               "flag 'loop' = action repeats naturally: Idle/Sit loops true, Walk/Run/Attack/Talk one-shot clips false (held input or each step re-triggers), NPC patrol and monster idle cycles repeat; see motion_spec.md",
	}
}

// ---------- sheet composition ----------

var (
	sheetBG     = color.NRGBA{0x14, 0x16, 0x1C, 0xFF}
	sheetHeader = color.NRGBA{0x1E, 0x22, 0x2D, 0xFF}
	cellBG      = color.NRGBA{0xE8, 0xDF, 0xD0, 0xFF}
	sheetBorder = color.NRGBA{0x47, 0x52, 0x66, 0xFF}
	labelGold   = color.NRGBA{0xE8, 0xC1, 0x70, 0xFF}
	labelLight  = color.NRGBA{0xEC, 0xF0, 0xF6, 0xFF}
	labelMuted  = color.NRGBA{0x9E, 0xAA, 0xBE, 0xFF}
)

type sheetSpec struct {
	title         string
	lines         []string
	footer        string
	colLabels     []string
	rowLabels     []string
	rowDirections []string
	rows          [][]*image.NRGBA
	cellW         int
	cellH         int
	cellBG        color.NRGBA
}

func buildSheet(s sheetSpec) *image.NRGBA {
	const pad = 16
	const gap = 8
	const titleScale = 2
	const lineH = 13
	const colLabelH = 28

	headerH := 12 + 14 + 10
	if len(s.lines) > 0 {
		headerH += len(s.lines) * lineH
	}
	footerH := 0
	if s.footer != "" {
		footerH = 28
	}
	cols := len(s.colLabels)
	if cols == 0 && len(s.rows) > 0 {
		cols = len(s.rows[0])
	}
	rowsN := len(s.rows)
	if rowsN == 0 || cols == 0 {
		panic("empty sheet")
	}
	rowLabelW := 48
	for _, l := range s.rowLabels {
		if w := measureTextWidth(l, 1) + 18; w > rowLabelW {
			rowLabelW = w
		}
	}
	if rowLabelW > 220 {
		rowLabelW = 220
	}
	gridW := cols*s.cellW + (cols-1)*gap
	gridH := rowsN*s.cellH + (rowsN-1)*gap
	W := pad*2 + rowLabelW + gridW
	H := headerH + colLabelH + gridH + pad + footerH

	out := image.NewNRGBA(image.Rect(0, 0, W, H))
	fillRect(out, out.Bounds(), sheetBG)
	fillRect(out, image.Rect(0, 0, W, headerH), sheetHeader)
	drawHLine(out, 0, W-1, headerH-1, sheetBorder)
	drawText(out, s.title, pad, 12, titleScale, labelGold)
	for i, line := range s.lines {
		drawText(out, line, pad, 12+14+8+i*lineH, 1, labelMuted)
	}

	gridX := pad + rowLabelW
	for c := 0; c < cols; c++ {
		label := ""
		if c < len(s.colLabels) {
			label = s.colLabels[c]
		}
		tw := measureTextWidth(label, 1)
		lx := gridX + c*(s.cellW+gap) + (s.cellW-tw)/2
		if lx < gridX+c*(s.cellW+gap)+2 {
			lx = gridX + c*(s.cellW+gap) + 2
		}
		drawText(out, label, lx, headerH+8, 1, labelLight)
	}

	gridY := headerH + colLabelH
	for r := 0; r < rowsN; r++ {
		ry := gridY + r*(s.cellH+gap)
		rowLabel := ""
		if r < len(s.rowLabels) {
			rowLabel = s.rowLabels[r]
		}
		drawText(out, rowLabel, pad+4, ry+s.cellH/2-3, 1, labelGold)
		for c := 0; c < cols; c++ {
			cx := gridX + c*(s.cellW+gap)
			fillRect(out, image.Rect(cx, ry, cx+s.cellW, ry+s.cellH), s.cellBG)
			var frame *image.NRGBA
			if r < len(s.rows) && c < len(s.rows[r]) {
				frame = s.rows[r][c]
			}
			if frame != nil {
				if frame.Bounds().Dx() != s.cellW || frame.Bounds().Dy() != s.cellH {
					frame = scaleNearest(frame, s.cellW, s.cellH)
				}
				blitOver(out, frame, cx, ry)
			}
			drawRectBorder(out, image.Rect(cx, ry, cx+s.cellW-1, ry+s.cellH-1), sheetBorder)
		}
	}
	if s.footer != "" {
		drawText(out, s.footer, pad, H-20, 1, labelMuted)
	}
	return out
}

func encodePNG(im image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, im); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func fillRect(dst *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if image.Pt(x, y).In(dst.Bounds()) {
				dst.SetNRGBA(x, y, c)
			}
		}
	}
}

func drawRectBorder(dst *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	for x := r.Min.X; x <= r.Max.X; x++ {
		if image.Pt(x, r.Min.Y).In(dst.Bounds()) {
			dst.SetNRGBA(x, r.Min.Y, c)
		}
		if image.Pt(x, r.Max.Y).In(dst.Bounds()) {
			dst.SetNRGBA(x, r.Max.Y, c)
		}
	}
	for y := r.Min.Y; y <= r.Max.Y; y++ {
		if image.Pt(r.Min.X, y).In(dst.Bounds()) {
			dst.SetNRGBA(r.Min.X, y, c)
		}
		if image.Pt(r.Max.X, y).In(dst.Bounds()) {
			dst.SetNRGBA(r.Max.X, y, c)
		}
	}
}

func drawHLine(dst *image.NRGBA, x0, x1, y int, c color.NRGBA) {
	for x := x0; x <= x1; x++ {
		if image.Pt(x, y).In(dst.Bounds()) {
			dst.SetNRGBA(x, y, c)
		}
	}
}

func drawVLine(dst *image.NRGBA, x, y0, y1 int, c color.NRGBA) {
	for y := y0; y <= y1; y++ {
		if image.Pt(x, y).In(dst.Bounds()) {
			dst.SetNRGBA(x, y, c)
		}
	}
}

func blitOver(dst *image.NRGBA, src *image.NRGBA, x0, y0 int) {
	if src == nil {
		return
	}
	sb := src.Bounds()
	db := dst.Bounds()
	for y := sb.Min.Y; y < sb.Max.Y; y++ {
		dy := y0 + (y - sb.Min.Y)
		if dy < db.Min.Y || dy >= db.Max.Y {
			continue
		}
		for x := sb.Min.X; x < sb.Max.X; x++ {
			dx := x0 + (x - sb.Min.X)
			if dx < db.Min.X || dx >= db.Max.X {
				continue
			}
			c := src.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			if c.A == 255 {
				dst.SetNRGBA(dx, dy, c)
				continue
			}
			d := dst.NRGBAAt(dx, dy)
			a := int(c.A)
			inv := 255 - a
			dst.SetNRGBA(dx, dy, color.NRGBA{
				R: uint8((int(c.R)*a + int(d.R)*inv) / 255),
				G: uint8((int(c.G)*a + int(d.G)*inv) / 255),
				B: uint8((int(c.B)*a + int(d.B)*inv) / 255),
				A: uint8(min(255, a+int(d.A)*inv/255)),
			})
		}
	}
}

func scaleNearest(src *image.NRGBA, w, h int) *image.NRGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	if sw <= 0 || sh <= 0 || w <= 0 || h <= 0 {
		return dst
	}
	for y := 0; y < h; y++ {
		sy := b.Min.Y + y*sh/h
		for x := 0; x < w; x++ {
			sx := b.Min.X + x*sw/w
			dst.SetNRGBA(x, y, src.NRGBAAt(sx, sy))
		}
	}
	return dst
}

func flipHoriz(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.SetNRGBA(w-1-x, y, src.NRGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

// ---------- sprites & poses ----------

func baldSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType:   "balanced",
		Skin:       "warm",
		Face:       "calm",
		Expression: "calm",
		Eyewear:    "none",
		HairStyle:  "bald",
		HairColor:  "brown",
		Head:       "bald",
		Headgear:   "none",
		Beard:      "none",
	}
}

func equippedSpec(classID string) data.AvatarSpec {
	if classID == "base" || classID == "bald" {
		return baldSpec()
	}
	s := gfx.DefaultClassAvatar(classID, "warm", "determined", "", "brown")
	s.BodyType = "balanced"
	return s
}

func renderCharacter(spec data.AvatarSpec, pose gfx.MotionPose, target int) *image.NRGBA {
	im, err := gfx.RenderAvatarCPU(spec, pose, 1)
	if err != nil {
		panic(err)
	}
	switch target {
	case 240:
		return scaleNearest(im, 192, 240)
	case 72:
		return scaleNearest(im, 58, 72)
	default:
		return im
	}
}

type motionSample struct {
	frame string
	tick  int
	pose  gfx.MotionPose
}

func dirVector(dir gfx.FacingDir) (float64, float64) {
	switch dir {
	case gfx.DirUp:
		return 0, -1
	case gfx.DirRight:
		return 1, 0
	case gfx.DirLeft:
		return -1, 0
	default:
		return 0, 1
	}
}

func walkCycleSamples(dir gfx.FacingDir) []motionSample {
	dx, dy := dirVector(dir)
	hm := gfx.NewHumanoidMotion(0)
	hm.SetFacing(dir)
	// Warm-up step finishes with steps=1 so the next two triggers yield the
	// canonical even/odd stride pairs stride0..3 then stride4..7.
	hm.Trigger(gfx.MotionWalk, dx, dy)
	for i := 0; i < 14; i++ {
		hm.Update()
	}
	var out []motionSample
	for step := 0; step < 2; step++ {
		hm.Trigger(gfx.MotionWalk, dx, dy)
		last := ""
		for hm.Timer > 0 {
			elapsed := hm.MaxTime - hm.Timer
			pose := hm.Pose(elapsed)
			if pose.Frame != last {
				out = append(out, motionSample{frame: pose.Frame, tick: step*14 + (elapsed - 1), pose: pose})
				last = pose.Frame
			}
			hm.Update()
		}
	}
	return out
}

func runCycleSamples(dir gfx.FacingDir) []motionSample {
	dx, dy := dirVector(dir)
	hm := gfx.NewHumanoidMotion(0)
	hm.SetFacing(dir)
	hm.Trigger(gfx.MotionRun, dx, dy)
	var out []motionSample
	for t := 0; t < 18; t++ {
		if t > 0 && t%9 == 0 {
			hm.Trigger(gfx.MotionRun, dx, dy)
		}
		if t%9 == 0 || t%9 == 2 || t%9 == 4 || t%9 == 6 {
			pose := hm.Pose(t)
			out = append(out, motionSample{frame: pose.Frame, tick: t, pose: pose})
		}
		hm.Update()
	}
	return out
}

// ---------- character strips ----------

func (g *generator) addIdleStrips() error {
	ticks := []int{0, 12, 30, 36, 48, 60, 72, 78, 95, 186}
	for _, target := range []int{240, 72} {
		cellW, cellH := 192, 240
		scaleDesc := "nearest 128x160 -> 192x240 (240px detail stage)"
		if target == 72 {
			cellW, cellH = 58, 72
			scaleDesc = "nearest 128x160 -> 58x72 (72px explore targetH)"
		}
		rowDefs := []struct {
			label   string
			class   string
			variant string
			spec    data.AvatarSpec
		}{
			{"KNIGHT", "knight", "equipped", equippedSpec("knight")},
			{"BALD", "base", "bald", baldSpec()},
		}
		rows := make([][]*image.NRGBA, 0, len(rowDefs))
		rowLabels := make([]string, 0, len(rowDefs))
		frames := make([]FrameMeta, 0, len(rowDefs)*len(ticks))
		for _, rd := range rowDefs {
			hm := gfx.NewHumanoidMotion(0)
			hm.SetFacing(gfx.DirDown)
			row := make([]*image.NRGBA, 0, len(ticks))
			for _, tick := range ticks {
				pose := hm.Pose(tick)
				row = append(row, renderCharacter(rd.spec, pose, target))
				fm := FrameMeta{
					Direction:     "south",
					Frame:         "idle",
					Label:         fmt.Sprintf("T%d", tick),
					Tick:          tick,
					DurationTicks: 96,
					OffsetX:       pose.OffsetX,
					OffsetY:       pose.OffsetY,
					Bob:           pose.Bob,
				}
				if tick == 186 {
					fm.Label = "T186 BLINK"
				}
				frames = append(frames, fm)
			}
			rows = append(rows, row)
			rowLabels = append(rowLabels, rd.label)
		}
		sm := StripMeta{
			ID:                fmt.Sprintf("idle_knight_bald_%d", target),
			Action:            "idle",
			Class:             "knight+base",
			Variant:           "equipped+bald",
			Direction:         "south",
			ClipDurationTicks: 96,
			Loop:              true,
			Scaling:           scaleDesc,
			NativeCanvas:      "128x160",
			SourceFunctions:   []string{"gfx.NewHumanoidMotion(0)", "gfx.HumanoidMotion.Pose(tick)", "gfx.IdleClip.Evaluate", "gfx.RenderAvatarCPU", "gfx.BaseMotionImageForBody"},
			Notes: []string{
				"IdleClip.Duration = 96 ticks breathing loop (motion.go:104); Loop() = true (motion.go:105).",
				"Inhale pixel-step when progress in [0.35,0.78) => ticks 34..74 (motion.go:109-112).",
				"Runtime blink override: (tick + phaseShift*31) % 191 >= 185 (motion.go:471), i.e. ticks 185..190 every 191 ticks; T186 samples the blink.",
				"PhaseShift = 0 for the reference; runtime NPCs derive PhaseShift from seed (npc_render.go:96-98).",
				"Bald row is the bare base body (no hair/headgear/beard/outfit/weapon).",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:     fmt.Sprintf("IDLE BREATHING + BLINK - %dPX", target),
			lines:     []string{"96T BREATHING LOOP | INHALE STEP T34..74 | BLINK T185..190 EVERY 191T", "ROWS: KNIGHT (EQUIPPED) / BALD BASE BODY (NO HAIR OR HEADGEAR)"},
			footer:    "Runtime: looping idle; blink period independent of the 96-tick breathing loop.",
			colLabels: labelsForTicks(ticks),
			rowLabels: rowLabels,
			rows:      rows,
			cellW:     cellW,
			cellH:     cellH,
		}); err != nil {
			return err
		}
	}
	return nil
}

func labelsForTicks(ticks []int) []string {
	out := make([]string, len(ticks))
	for i, t := range ticks {
		out[i] = fmt.Sprintf("T%d", t)
	}
	return out
}

func (g *generator) addWalkStrips() error {
	for _, target := range []int{240, 72} {
		for _, rowDef := range []struct {
			suffix  string
			label   string
			class   string
			variant string
			spec    data.AvatarSpec
		}{
			{"knight", "KNIGHT", "knight", "equipped", equippedSpec("knight")},
			{"bald", "BALD", "base", "bald", baldSpec()},
		} {
			cellW, cellH := 192, 240
			scaleDesc := "nearest 128x160 -> 192x240 (240px detail stage)"
			if target == 72 {
				cellW, cellH = 58, 72
				scaleDesc = "nearest 128x160 -> 58x72 (72px explore targetH)"
			}
			rows := make([][]*image.NRGBA, 0, 4)
			rowLabels := make([]string, 0, 4)
			rowDirs := make([]string, 0, 4)
			frames := make([]FrameMeta, 0, 4*8)
			colLabels := make([]string, 0, 8)
			for dIdx, dd := range dirDefs {
				samples := walkCycleSamples(dd.dir)
				if len(samples) != 8 {
					return fmt.Errorf("walk %s: got %d samples, want 8", dd.name, len(samples))
				}
				row := make([]*image.NRGBA, 0, len(samples))
				for _, s := range samples {
					row = append(row, renderCharacter(rowDef.spec, s.pose, target))
					label := fmt.Sprintf("T%d", s.tick)
					if dIdx == 0 {
						colLabels = append(colLabels, label)
					}
					frames = append(frames, FrameMeta{
						Direction:     dd.name,
						Frame:         s.frame,
						Label:         fmt.Sprintf("T%d %s", s.tick, s.frame),
						Tick:          s.tick,
						Phase:         s.pose.Phase,
						DurationTicks: 14,
						OffsetX:       s.pose.OffsetX,
						OffsetY:       s.pose.OffsetY,
						Bob:           s.pose.Bob,
					})
				}
				rows = append(rows, row)
				rowLabels = append(rowLabels, strings.ToUpper(dd.name))
				rowDirs = append(rowDirs, dd.name)
			}
			_ = cellW
			// Full tick labels are too wide for 58px cells; keep short column labels there.
			if target == 72 {
				for i := range colLabels {
					colLabels[i] = strings.TrimPrefix(colLabels[i], "T")
				}
			}
			sm := StripMeta{
				ID:                fmt.Sprintf("walk_%s_4dir_%d", rowDef.suffix, target),
				Action:            "walk",
				Class:             rowDef.class,
				Variant:           rowDef.variant,
				Direction:         "4dir",
				Directions:        dirNames(),
				ClipDurationTicks: 14,
				Loop:              false,
				Scaling:           scaleDesc,
				NativeCanvas:      "128x160",
				SourceFunctions:   []string{"gfx.NewHumanoidMotion", "gfx.HumanoidMotion.Trigger(MotionWalk)", "gfx.HumanoidMotion.Update", "gfx.HumanoidMotion.Pose", "gfx.WalkClip.Evaluate", "gfx.stridePhase", "gfx.footShift", "gfx.RenderAvatarCPU"},
				Notes: []string{
					"One tile step = 14 ticks (~233 ms); Trigger sets MaxTime=14, Timer=13 so the first rendered pose is immediate (motion.go:326-333; app.go:24).",
					"stridePhase = steps%2*4 + clamp(elapsed*4/14, 0..3) -> stride0..stride7; 8 unique frames span two steps = 28 ticks (motion.go:342-354).",
					"Frames are in canonical stride order stride0..stride7; T column labels are ticks from the start of the two-step cycle (0,3,6,10,14,17,20,24).",
					"Gait phase is decoupled from tile travel: gaitPhase = ((steps%2 + prog)*0.5)*1000 -> one full L+R cycle = 2 tile steps (28t walk, motion.go:435-438).",
					"Position glide OffsetX/Y = -dir*(1-progress)*8 logical px; bob = sin(pi*progress)*0.6 px; ScaleY always 1.0 (app.go:2875-2898; 07 doc §3.2).",
					"WalkClip.Loop() = false because the clip is a single step; held movement re-triggers a new step.",
				},
				Frames: frames,
			}
			if err := g.addStrip(sm, sheetSpec{
				title:         fmt.Sprintf("WALK 8-FRAME STRIDE 4-DIR - %s - %dPX", rowDef.label, target),
				lines:         []string{"14T/TILE STEP | STRIDE0..7 = 2 STEPS = 28T | GAIT CYCLE 28T | BOB <= 0.6PX | SCALEY 1.0", "ROWS: SOUTH (FRONT) / EAST (SIDE) / NORTH (BACK) / WEST (MIRRORED LEFT)"},
				footer:        "Trigger(MotionWalk,dx,dy): facing from dx/dy sign; one tile per trigger; Frame names stride0..stride7.",
				colLabels:     colLabels,
				rowLabels:     rowLabels,
				rowDirections: rowDirs,
				rows:          rows,
				cellW:         cellW,
				cellH:         cellH,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func dirNames() []string {
	out := make([]string, len(dirDefs))
	for i, d := range dirDefs {
		out[i] = d.name
	}
	return out
}

func (g *generator) addRunStrips() error {
	for _, target := range []int{240, 72} {
		for _, rowDef := range []struct {
			suffix  string
			label   string
			class   string
			variant string
			spec    data.AvatarSpec
		}{
			{"knight", "KNIGHT", "knight", "equipped", equippedSpec("knight")},
			{"bald", "BALD", "base", "bald", baldSpec()},
		} {
			cellW, cellH := 192, 240
			scaleDesc := "nearest 128x160 -> 192x240 (240px detail stage)"
			if target == 72 {
				cellW, cellH = 58, 72
				scaleDesc = "nearest 128x160 -> 58x72 (72px explore targetH)"
			}
			rows := make([][]*image.NRGBA, 0, 4)
			rowLabels := make([]string, 0, 4)
			rowDirs := make([]string, 0, 4)
			frames := make([]FrameMeta, 0, 4*8)
			colLabels := make([]string, 0, 8)
			for dIdx, dd := range dirDefs {
				samples := runCycleSamples(dd.dir)
				if len(samples) != 8 {
					return fmt.Errorf("run %s: got %d samples, want 8", dd.name, len(samples))
				}
				row := make([]*image.NRGBA, 0, len(samples))
				for _, s := range samples {
					row = append(row, renderCharacter(rowDef.spec, s.pose, target))
					if dIdx == 0 {
						label := fmt.Sprintf("T%d", s.tick)
						if target == 72 {
							label = fmt.Sprintf("%d", s.tick)
						}
						colLabels = append(colLabels, label)
					}
					frames = append(frames, FrameMeta{
						Direction:     dd.name,
						Frame:         s.frame,
						Label:         fmt.Sprintf("T%d %s", s.tick, s.frame),
						Tick:          s.tick,
						Phase:         s.pose.Phase,
						DurationTicks: 9,
						OffsetX:       s.pose.OffsetX,
						OffsetY:       s.pose.OffsetY,
						Bob:           s.pose.Bob,
					})
				}
				rows = append(rows, row)
				rowLabels = append(rowLabels, strings.ToUpper(dd.name))
				rowDirs = append(rowDirs, dd.name)
			}
			sm := StripMeta{
				ID:                fmt.Sprintf("run_%s_4dir_%d", rowDef.suffix, target),
				Action:            "run",
				Class:             rowDef.class,
				Variant:           rowDef.variant,
				Direction:         "4dir",
				Directions:        dirNames(),
				ClipDurationTicks: 9,
				Loop:              false,
				Scaling:           scaleDesc,
				NativeCanvas:      "128x160",
				SourceFunctions:   []string{"gfx.NewHumanoidMotion", "gfx.HumanoidMotion.Trigger(MotionRun)", "gfx.HumanoidMotion.Update", "gfx.HumanoidMotion.Pose", "gfx.RenderAvatarCPU"},
				Notes: []string{
					"MotionRun override: MaxTime=dur=9 ticks, Timer=8 (motion.go:327-333); only outdoors (run_rules.go:17-28).",
					"Full L+R gait cycle = 2 tile steps = 18 ticks (motion.go:435-438).",
					"Reference samples 4 frames per 9-tick step at step offsets 0,2,4,6 (ticks 0,2,4,6 and 9,11,13,15).",
					"Runtime explore pose uses Action=MotionRun with Frame strideN; Frame run0..run3 is only selected when HumanoidMotion.Run=true (base preview, styling.go:118-127; motion.go:421-423).",
					"MotionRun pose overrides Offset to -dx*(1-prog)*8 / -dy*(1-prog)*8 (motion.go:414-417); ScaleY=1.0.",
					"Run speed = 1 tile per 9 ticks (~150 ms) vs walk 14 ticks (~233 ms).",
				},
				Frames: frames,
			}
			if err := g.addStrip(sm, sheetSpec{
				title:         fmt.Sprintf("RUN 4-DIR - %s - %dPX", rowDef.label, target),
				lines:         []string{"9T/TILE STEP | 18T FULL GAIT CYCLE | 4 SAMPLES PER STEP | SCALEY 1.0", "ROWS: SOUTH / EAST / NORTH / WEST | OUTDOORS ONLY (NO RUN IN TAVERN/CHAPEL)"},
				footer:        "Trigger(MotionRun,dx,dy): MaxTime 9 / Timer 8; Action MotionRun drives the body solver lean and limb pump.",
				colLabels:     colLabels,
				rowLabels:     rowLabels,
				rowDirections: rowDirs,
				rows:          rows,
				cellW:         cellW,
				cellH:         cellH,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

// ---------- attack strips ----------

func attackKeyLabel(k int) string {
	return gfx.AttackKeyName(k)
}

func attackKeys4() []int {
	out := make([]int, gfx.AttackKeyCount)
	for k := 0; k < gfx.AttackKeyCount; k++ {
		out[k] = gfx.AttackKeyPhase(k)
	}
	return out
}

func attackFrameMeta(dirName string, k int) FrameMeta {
	ph := gfx.AttackKeyPhase(k)
	exact := float64(ph) * 20.0 / 1000.0
	return FrameMeta{
		Direction:     dirName,
		Frame:         "attack_" + attackKeyLabel(k),
		Label:         fmt.Sprintf("%s T%.1f", attackKeyLabel(k), exact),
		Tick:          int(exact),
		TickExact:     exact,
		Phase:         ph,
		DurationTicks: 20,
		KeyIndex:      k,
	}
}

func attackColumnLabels(short bool) []string {
	out := make([]string, 0, gfx.AttackKeyCount)
	for k := 0; k < gfx.AttackKeyCount; k++ {
		if short {
			out = append(out, fmt.Sprintf("K%d", k+1))
		} else {
			ph := gfx.AttackKeyPhase(k)
			exact := float64(ph) * 20.0 / 1000.0
			out = append(out, fmt.Sprintf("%s %d T%.1f", strings.ToUpper(attackKeyLabel(k)), ph, exact))
		}
	}
	return out
}

func attackHeaderLines() []string {
	return []string{
		"20T CLIP @60TPS | KEY PHASES 240/470/600/820 PER MILLE = TICKS 4.8/9.4/12.0/16.4 (NOT TICKS)",
		"BANDS: <355 WINDUP | 355..534 STRIKE | 535..709 FOLLOW | >=710 RECOVER | LUNGE -12>+150>0 | FX 20T MELEE / 22T SKILL",
	}
}

func (g *generator) addAttackStrips() error {
	// 4-direction knight + bald 240.
	for _, rd := range []struct {
		suffix  string
		title   string
		class   string
		variant string
		spec    data.AvatarSpec
	}{
		{"knight", "KNIGHT", "knight", "equipped", equippedSpec("knight")},
		{"bald", "BALD BASE", "base", "bald", baldSpec()},
	} {
		rows := make([][]*image.NRGBA, 0, 4)
		rowLabels := make([]string, 0, 4)
		rowDirs := make([]string, 0, 4)
		frames := make([]FrameMeta, 0, 16)
		for _, dd := range dirDefs {
			row := make([]*image.NRGBA, 0, gfx.AttackKeyCount)
			for k := 0; k < gfx.AttackKeyCount; k++ {
				pose := gfx.AttackPoseAt(dd.dir, gfx.AttackKeyPhase(k))
				row = append(row, renderCharacter(rd.spec, pose, 240))
				frames = append(frames, attackFrameMeta(dd.name, k))
			}
			rows = append(rows, row)
			rowLabels = append(rowLabels, strings.ToUpper(dd.name))
			rowDirs = append(rowDirs, dd.name)
		}
		sm := StripMeta{
			ID:                fmt.Sprintf("attack_%s_4dir_4key_240", rd.suffix),
			Action:            "attack",
			Class:             rd.class,
			Variant:           rd.variant,
			Direction:         "4dir",
			Directions:        dirNames(),
			ClipDurationTicks: 20,
			Loop:              false,
			Scaling:           "nearest 128x160 -> 192x240 (240px detail stage)",
			NativeCanvas:      "128x160",
			SourceFunctions:   []string{"gfx.AttackPoseAt", "gfx.AttackClip.Evaluate", "gfx.attackMotionAt", "gfx.attackKeyBands", "gfx.RenderAvatarCPU"},
			Notes: []string{
				"AttackClip.Duration = AttackDurationTicks = 20 ticks, non-looping (motion.go:160-183; attack_motion.go:20).",
				"AttackKeyPhases = {240,470,600,820} in per-mille of clip progress, i.e. ticks {4.8,9.4,12.0,16.4} (attack_motion.go:64-66).",
				"attackKeyBands = {355,535,710} map live phase to the nearest key (attack_motion.go:71-89).",
				"Lunge displacement curve: -12*frac -> +150 hold -> 0 (landscape.go:312-323); combat screen multiplies by 1.52 (dagger x1.15) (app.go:2510-2517).",
				"Combat FX windows: melee 20t, skill 22t, shield 14t, heal 16t (app.go:767-802). Enemy flash window <=MaxTime/2 and >MaxTime/2-2 (app.go:2563-2565).",
				"MotionHurt (14t) is never triggered in gameplay (dead code; 07 doc §3.3; docs/WP7_MOTION_REVIEW.md:56,71).",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:         fmt.Sprintf("ATTACK 4-KEY x 4-DIR - %s - 240PX", rd.title),
			lines:         attackHeaderLines(),
			footer:        "AttackPoseAt(dir, phase) matches the live AttackClip rig; 60 fps tick = 1/60 s so clip = 333 ms.",
			colLabels:     attackColumnLabels(false),
			rowLabels:     rowLabels,
			rowDirections: rowDirs,
			rows:          rows,
			cellW:         192,
			cellH:         240,
		}); err != nil {
			return err
		}
	}

	// 72px combined knight + bald 4-dir x 4-key.
	{
		rows := make([][]*image.NRGBA, 0, 8)
		rowLabels := make([]string, 0, 8)
		rowDirs := make([]string, 0, 8)
		frames := make([]FrameMeta, 0, 32)
		for _, rd := range []struct {
			tag  string
			spec data.AvatarSpec
		}{
			{"K", equippedSpec("knight")},
			{"B", baldSpec()},
		} {
			for _, dd := range dirDefs {
				row := make([]*image.NRGBA, 0, 4)
				for k := 0; k < gfx.AttackKeyCount; k++ {
					pose := gfx.AttackPoseAt(dd.dir, gfx.AttackKeyPhase(k))
					row = append(row, renderCharacter(rd.spec, pose, 72))
					frames = append(frames, attackFrameMeta(dd.name, k))
				}
				rows = append(rows, row)
				rowLabels = append(rowLabels, rd.tag+" "+strings.ToUpper(dd.name[:1]))
				rowDirs = append(rowDirs, dd.name)
			}
		}
		sm := StripMeta{
			ID:                "attack_knight_bald_4dir_4key_72",
			Action:            "attack",
			Class:             "knight+base",
			Variant:           "equipped+bald",
			Direction:         "4dir",
			Directions:        dirNames(),
			ClipDurationTicks: 20,
			Loop:              false,
			Scaling:           "nearest 128x160 -> 58x72 (72px explore targetH)",
			NativeCanvas:      "128x160",
			SourceFunctions:   []string{"gfx.AttackPoseAt", "gfx.RenderAvatarCPU"},
			Notes: []string{
				"72px in-game explore scale of the same 4-key attack poses (rows K=knight, B=bald base; S/E/N/W).",
				"Same 20-tick clip, key phases 240/470/600/820 per-mille and bands 355/535/710 as the 240px sheet.",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:         "ATTACK 4-KEY x 4-DIR - KNIGHT + BALD - 72PX",
			lines:         []string{"20T CLIP | KEYS 240/470/600/820 PER MILLE | ROWS K=KNIGHT B=BALD", "COLUMNS K1 WINDUP / K2 STRIKE / K3 FOLLOW / K4 RECOVER"},
			footer:        "Knight and bald rows use the same AttackPoseAt phases; 72px is the explore display size.",
			colLabels:     attackColumnLabels(true),
			rowLabels:     rowLabels,
			rowDirections: rowDirs,
			rows:          rows,
			cellW:         58,
			cellH:         72,
		}); err != nil {
			return err
		}
	}

	// Class matrix: knight/merchant/archer/mage/base (bald) x east & south.
	for _, dirDef := range []struct {
		name string
		dir  gfx.FacingDir
		key  string
	}{
		{"east", gfx.DirRight, "east"},
		{"south", gfx.DirDown, "south"},
	} {
		rows := make([][]*image.NRGBA, 0, 5)
		rowLabels := make([]string, 0, 5)
		rowDirs := make([]string, 0, 5)
		frames := make([]FrameMeta, 0, 20)
		for _, cls := range append(append([]string{}, classIDs...), "base") {
			spec := equippedSpec(cls)
			variant := "equipped"
			label := strings.ToUpper(cls)
			if cls == "base" {
				variant = "bald"
				label = "BASE BALD"
			}
			row := make([]*image.NRGBA, 0, 4)
			for k := 0; k < gfx.AttackKeyCount; k++ {
				pose := gfx.AttackPoseAt(dirDef.dir, gfx.AttackKeyPhase(k))
				row = append(row, renderCharacter(spec, pose, 240))
				fm := attackFrameMeta(dirDef.name, k)
				fm.Direction = dirDef.name
				frames = append(frames, fm)
			}
			rows = append(rows, row)
			rowLabels = append(rowLabels, label)
			rowDirs = append(rowDirs, dirDef.name)
			_ = variant
		}
		sm := StripMeta{
			ID:                "attack_classes_" + dirDef.key + "_4key_240",
			Action:            "attack",
			Class:             "knight+merchant+archer+mage+base",
			Variant:           "equipped+bald",
			Direction:         dirDef.name,
			ClipDurationTicks: 20,
			Loop:              false,
			Scaling:           "nearest 128x160 -> 192x240 (240px detail stage)",
			NativeCanvas:      "128x160",
			SourceFunctions:   []string{"gfx.DefaultClassAvatar", "gfx.AttackPoseAt", "gfx.RenderAvatarCPU"},
			Notes: []string{
				"Rows: knight (sword swing), merchant (dagger swing), archer (bow, authored aim), mage (staff, static socket), base bald (no weapon/outfit).",
				"Only melee weapons knight_sword/merchant_dagger/forge_hammer get the attack arc (attack_motion.go:26-33); side views keep weapon scale 1 (attack_motion.go:39-48).",
				"Columns are the 4 shared key phases 240/470/600/820 per-mille = ticks 4.8/9.4/12.0/16.4 of the 20-tick clip.",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:         fmt.Sprintf("ATTACK 4-KEY x 5 CLASSES - %s - 240PX", strings.ToUpper(dirDef.key)),
			lines:         attackHeaderLines(),
			footer:        "Direction rows are one facing each; every class shares the 20-tick timeline and key phases.",
			colLabels:     attackColumnLabels(false),
			rowLabels:     rowLabels,
			rowDirections: rowDirs,
			rows:          rows,
			cellW:         192,
			cellH:         240,
		}); err != nil {
			return err
		}
	}

	// 20-tick east timeline at 72px for pace/FX cue reading.
	{
		row := make([]*image.NRGBA, 0, gfx.AttackDurationTicks)
		colLabels := make([]string, 0, gfx.AttackDurationTicks)
		frames := make([]FrameMeta, 0, gfx.AttackDurationTicks)
		spec := equippedSpec("knight")
		for tick := 0; tick < gfx.AttackDurationTicks; tick++ {
			phase := tick * 1000 / gfx.AttackDurationTicks
			pose := gfx.AttackPoseAt(gfx.DirRight, phase)
			row = append(row, renderCharacter(spec, pose, 72))
			colLabels = append(colLabels, fmt.Sprintf("%d", tick))
			label := fmt.Sprintf("T%d P%d", tick, phase)
			for k := 0; k < gfx.AttackKeyCount; k++ {
				if phase == gfx.AttackKeyPhase(k) {
					label = fmt.Sprintf("K%d", k+1)
				}
			}
			frames = append(frames, FrameMeta{
				Direction:     "east",
				Frame:         "attack",
				Label:         label,
				Tick:          tick,
				Phase:         phase,
				DurationTicks: 20,
			})
		}
		sm := StripMeta{
			ID:                "attack_knight_east_20t_72",
			Action:            "attack",
			Class:             "knight",
			Variant:           "equipped",
			Direction:         "east",
			ClipDurationTicks: 20,
			Loop:              false,
			Scaling:           "nearest 128x160 -> 58x72 (72px explore targetH)",
			NativeCanvas:      "128x160",
			SourceFunctions:   []string{"gfx.AttackPoseAt(gfx.DirRight, phase)", "gfx.RenderAvatarCPU"},
			Notes: []string{
				"All 20 ticks (phase = tick*50, 0..950) for the east combat view. Key ticks 4.8/9.4/12.0/16.4 fall between integer ticks; columns mark nearest key numbers K1..K4.",
				"Combat lunge uses meleeDisplacement(progress)*1.52; enemy knockback sin((p-0.5)/0.5*pi)*16 for p>0.5 (app.go:2510-2517).",
				"Attack FX timer = 20 ticks (skill 22, shield 14, heal 16), matching clip end (app.go:767-802).",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:     "ATTACK KNIGHT EAST - 20-TICK TIMELINE - 72PX",
			lines:     []string{"T0..T19 = PHASE 0..950 | 20T CLIP @60TPS = 333MS", "KEY TICKS 4.8 WINDUP / 9.4 STRIKE / 12.0 FOLLOW / 16.4 RECOVER"},
			footer:    "Each column is one runtime tick of the non-looping attack clip; phase advances 50 per-mille per tick.",
			colLabels: colLabels,
			rowLabels: []string{"KNIGHT EAST"},
			rows:      [][]*image.NRGBA{row},
			cellW:     58,
			cellH:     72,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ---------- sit/stand strips ----------

type sitTimelineFrame struct {
	label    string
	state    string
	tick     int
	duration int
	pose     gfx.MotionPose
}

func sitStandTimeline(dir gfx.FacingDir) []sitTimelineFrame {
	hm := gfx.NewHumanoidMotion(0)
	hm.SetFacing(dir)
	hm.Trigger(gfx.MotionSit, 0, 0)
	var out []sitTimelineFrame
	for i := 0; i < 6; i++ {
		p := hm.Pose(i)
		out = append(out, sitTimelineFrame{
			label: fmt.Sprintf("SIT%d", i), state: "sit_down", tick: i, duration: 6, pose: p,
		})
		hm.Update()
	}
	// After 6 updates Timer==0; MotionSit persists as seated loop (motion.go:300-304).
	out = append(out,
		sitTimelineFrame{label: "IDLE0", state: "sit_loop", tick: 0, duration: 120, pose: hm.Pose(0)},
		sitTimelineFrame{label: "IDLE30", state: "sit_loop", tick: 30, duration: 120, pose: hm.Pose(30)},
	)
	hm.Trigger(gfx.MotionStand, 0, 0)
	for i := 0; i < 6; i++ {
		p := hm.Pose(i)
		out = append(out, sitTimelineFrame{
			label: fmt.Sprintf("STAND%d", i), state: "stand", tick: i, duration: 6, pose: p,
		})
		hm.Update()
	}
	return out
}

func sitTimelineColLabels(short bool) []string {
	labels := []string{"S0", "S1", "S2", "S3", "S4", "S5", "I0", "I30", "U0", "U1", "U2", "U3", "U4", "U5"}
	if short {
		return labels
	}
	return []string{"SIT0", "SIT1", "SIT2", "SIT3", "SIT4", "SIT5", "IDLE0", "IDLE30", "ST0", "ST1", "ST2", "ST3", "ST4", "ST5"}
}

func chairVariant(dirName string) string {
	if dirName == "left" || dirName == "right" {
		return "side"
	}
	return dirName
}

func targetScale(target int) float64 {
	return float64(target) / 72.0
}

func seatedPlayerSprite(spec data.AvatarSpec, pose gfx.MotionPose, target int) *image.NRGBA {
	raw, err := gfx.RenderAvatarCPU(spec, pose, 1)
	if err != nil {
		panic(err)
	}
	live := scaleNearest(raw, 58, 72)
	if target == 72 {
		return live
	}
	w := int(math.Round(float64(58) * targetScale(target)))
	return scaleNearest(live, w, int(math.Round(float64(72)*targetScale(target))))
}

func (g *generator) chairSprite(id string, target int, cache map[string]*image.NRGBA) *image.NRGBA {
	h := int(math.Round(32 * targetScale(target)))
	key := fmt.Sprintf("%s@%d", id, h)
	if im, ok := cache[key]; ok {
		return im
	}
	src, err := g.loadPNG("sprites/props/" + id + ".png")
	if err != nil {
		panic(err)
	}
	w := int(math.Round(float64(src.Bounds().Dx()) * float64(h) / float64(src.Bounds().Dy())))
	sp := scaleNearest(src, w, h)
	cache[key] = sp
	return sp
}

func (g *generator) pewSprite(id string, target int, cache map[string]*image.NRGBA) *image.NRGBA {
	h := int(math.Round(56 * targetScale(target)))
	key := fmt.Sprintf("%s@%d", id, h)
	if im, ok := cache[key]; ok {
		return im
	}
	src, err := g.loadPNG("sprites/props/" + id + ".png")
	if err != nil {
		panic(err)
	}
	w := int(math.Round(float64(src.Bounds().Dx()) * float64(h) / float64(src.Bounds().Dy())))
	sp := scaleNearest(src, w, h)
	cache[key] = sp
	return sp
}

func floorLineColor() color.NRGBA {
	return color.NRGBA{0xB9, 0xAD, 0x9B, 0xFF}
}

func renderChairFrame(g *generator, cache map[string]*image.NRGBA, spec data.AvatarSpec, pose gfx.MotionPose, dirName string, target int) *image.NRGBA {
	cellW, cellH, baseY := 208, 260, 250
	if target == 72 {
		cellW, cellH, baseY = 64, 84, 78
	}
	out := image.NewNRGBA(image.Rect(0, 0, cellW, cellH))
	drawHLine(out, 0, cellW-1, baseY, floorLineColor())
	variant := chairVariant(dirName)
	back := g.chairSprite("tavern_chair_"+variant+"_back", target, cache)
	front := g.chairSprite("tavern_chair_"+variant+"_front", target, cache)
	if dirName == "left" {
		back = flipHoriz(back)
		front = flipHoriz(front)
	}
	player := seatedPlayerSprite(spec, pose, target)
	chairX := cellW / 2
	playerX := float64(cellW) / 2
	if dirName == "right" {
		playerX -= 2.5 * targetScale(target)
	} else if dirName == "left" {
		playerX += 2.5 * targetScale(target)
	}
	chairY := baseY - back.Bounds().Dy()
	playerY := baseY + int(math.Round(4*targetScale(target))) - player.Bounds().Dy()
	blitOver(out, back, chairX-back.Bounds().Dx()/2, chairY)
	blitOver(out, player, int(math.Round(playerX))-player.Bounds().Dx()/2, playerY)
	blitOver(out, front, chairX-front.Bounds().Dx()/2, chairY)
	return out
}

func renderPewFrame(g *generator, cache map[string]*image.NRGBA, spec data.AvatarSpec, pose gfx.MotionPose, target int) *image.NRGBA {
	cellW, cellH, baseY := 336, 260, 250
	if target == 72 {
		cellW, cellH, baseY = 104, 86, 78
	}
	out := image.NewNRGBA(image.Rect(0, 0, cellW, cellH))
	drawHLine(out, 0, cellW-1, baseY, floorLineColor())
	back := g.pewSprite("chapel_pew_up_back", target, cache)
	front := g.pewSprite("chapel_pew_up_front", target, cache)
	player := seatedPlayerSprite(spec, pose, target)
	px := cellW / 2
	py := baseY - player.Bounds().Dy() // pew cancels the standard -4 bob (app.go:1223-1234)
	blitOver(out, back, px-back.Bounds().Dx()/2, baseY-back.Bounds().Dy())
	blitOver(out, player, px-player.Bounds().Dx()/2, py)
	blitOver(out, front, px-front.Bounds().Dx()/2, baseY-front.Bounds().Dy())
	return out
}

func (g *generator) addSitStrips() error {
	cache := map[string]*image.NRGBA{}
	rowsDefs := []struct {
		kind    string // chair | pew
		dirName string
		label   string
		spec    data.AvatarSpec
	}{
		{"chair", "down", "KNIGHT", equippedSpec("knight")},
		{"chair", "right", "KNIGHT", equippedSpec("knight")},
		{"chair", "down", "BALD", baldSpec()},
		{"pew", "up", "KNIGHT", equippedSpec("knight")},
		{"pew", "up", "BALD", baldSpec()},
	}
	for _, target := range []int{240, 72} {
		// Tavern chair sheets (3 rows).
		{
			cellW, cellH := 208, 260
			scaleDesc := "240px display height (live 58x72 box x3.333 nearest; chair TargetH 32 -> 107px)"
			if target == 72 {
				cellW, cellH = 64, 84
				scaleDesc = "in-game 72px display (character 58x72; chair TargetH 32)"
			}
			rows := make([][]*image.NRGBA, 0, 3)
			rowLabels := make([]string, 0, 3)
			rowDirs := make([]string, 0, 3)
			frames := make([]FrameMeta, 0, 3*14)
			for _, rd := range rowsDefs[:3] {
				timeline := sitStandTimeline(faceDirFromName(rd.dirName))
				row := make([]*image.NRGBA, 0, len(timeline))
				for _, tf := range timeline {
					row = append(row, renderChairFrame(g, cache, rd.spec, tf.pose, rd.dirName, target))
					frames = append(frames, FrameMeta{
						Direction:     rd.dirName,
						Frame:         tf.label,
						Label:         tf.label,
						Tick:          tf.tick,
						Phase:         tf.pose.Phase,
						DurationTicks: tf.duration,
						Sit:           tf.pose.Sit,
					})
				}
				rows = append(rows, row)
				rowLabels = append(rowLabels, strings.ToUpper(rd.dirName)+" "+rd.label)
				rowDirs = append(rowDirs, rd.dirName)
			}
			sm := StripMeta{
				ID:                fmt.Sprintf("sit_tavern_chair_knight_bald_%d", target),
				Action:            "sit_stand",
				Class:             "knight+base",
				Variant:           "equipped+bald",
				Direction:         "down+right",
				Directions:        []string{"down", "right"},
				ClipDurationTicks: 6,
				Loop:              false,
				Scaling:           scaleDesc,
				NativeCanvas:      "128x160 + tavern_chair_<down|side>_<back|front> 56x56 targetH 32",
				SourceFunctions:   []string{"gfx.NewHumanoidMotion", "gfx.HumanoidMotion.Trigger(MotionSit/MotionStand)", "gfx.HumanoidMotion.Pose", "gfx.HumanoidMotion.Update", "gfx.RenderAvatarCPU", "gfx.smoothStep"},
				Notes: []string{
					"Columns: SIT0..5 = 6-tick sit-down blend (smoothStep), IDLE0/30 = persistent 120-tick seated loop, ST0..5 = 6-tick stand (frame sit while prog<0.5 then idle).",
					"MotionSit never auto-idles: Update leaves State=MotionSit at Timer 0; seated loop = 120 ticks with blink (tick+phaseShift*31)%191>=185 (motion.go:300-304, 375-398; motion.go:497).",
					"MotionStand: prog = 1-Timer/6; Frame 'sit' for prog<0.5 else 'idle'; Sit = 1-smoothStep(prog) (motion.go:399-410).",
					"Chair layering: back layer (-1), actor (0), front layer (+1) at shared FootX/FootY; layer order in interior.go:339-360.",
					"Side chairs shift the seated actor toward the backrest by SeatSideSitInsetPx = 2.5 HD px (seat.go:20-22, 112-119).",
					"Chair art targetH 32; player anchor box bottom is 4px below groundY for chairs (standing bob offset; app.go:1223-1234; sit.go blitSeatComposite).",
					"Seated long weapons (mage_staff/archer_bow/walking_cane) are sheathed when Sit>0.25; short blades/daggers follow the lap hand (preview_cpu.go:255-265).",
				},
				Frames: frames,
			}
			if err := g.addStrip(sm, sheetSpec{
				title:         fmt.Sprintf("SIT/STAND TRANSITION - TAVERN CHAIR - %dPX", target),
				lines:         []string{"SIT0..5 (6T) | IDLE LOOP 120T | STAND0..5 (6T) | 60 FPS", "ROWS: KNIGHT FRONT / KNIGHT SIDE / BALD FRONT (NO HAIR/HEADGEAR)"},
				footer:        "Chair: back layer -> seated actor -> front layer, shared baseline; 6-tick smoothStep transitions.",
				colLabels:     sitTimelineColLabels(target == 72),
				rowLabels:     rowLabels,
				rowDirections: rowDirs,
				rows:          rows,
				cellW:         cellW,
				cellH:         cellH,
			}); err != nil {
				return err
			}
		}
		// Chapel pew back-view sheets (2 rows).
		{
			cellW, cellH := 336, 260
			scaleDesc := "240px display height (live 58x72 box x3.333 nearest; pew TargetH 56 -> 187px tall / ~319px wide)"
			if target == 72 {
				cellW, cellH = 104, 86
				scaleDesc = "in-game 72px display (character 58x72; pew TargetH 56, width 96px)"
			}
			rows := make([][]*image.NRGBA, 0, 2)
			rowLabels := make([]string, 0, 2)
			rowDirs := make([]string, 0, 2)
			frames := make([]FrameMeta, 0, 2*14)
			for _, rd := range rowsDefs[3:] {
				timeline := sitStandTimeline(gfx.DirUp)
				row := make([]*image.NRGBA, 0, len(timeline))
				for _, tf := range timeline {
					row = append(row, renderPewFrame(g, cache, rd.spec, tf.pose, target))
					frames = append(frames, FrameMeta{
						Direction:     "up",
						Frame:         tf.label,
						Label:         tf.label,
						Tick:          tf.tick,
						Phase:         tf.pose.Phase,
						DurationTicks: tf.duration,
						Sit:           tf.pose.Sit,
					})
				}
				rows = append(rows, row)
				rowLabels = append(rowLabels, "PEW UP "+rd.label)
				rowDirs = append(rowDirs, "up")
			}
			sm := StripMeta{
				ID:                fmt.Sprintf("sit_chapel_pew_back_knight_bald_%d", target),
				Action:            "sit_stand",
				Class:             "knight+base",
				Variant:           "equipped+bald",
				Direction:         "north",
				Directions:        []string{"north"},
				ClipDurationTicks: 6,
				Loop:              false,
				Scaling:           scaleDesc,
				NativeCanvas:      "128x160 + chapel_pew_up_<back|front> 128x75 targetH 56 (3-tile bench)",
				SourceFunctions:   []string{"gfx.NewHumanoidMotion", "gfx.HumanoidMotion.Trigger(MotionSit/MotionStand)", "gfx.HumanoidMotion.Pose", "gfx.RenderAvatarCPU", "gfx.smoothStep"},
				Notes: []string{
					"Chapel pews face UP toward the altar; camera sees the seated occupant's BACK (DirUp) (seat.go:57-95; interior.go:312-337; chapel_pews_test.go TestSeatedDirUpBackVisibleOnPew).",
					"Layer order at the shared FootY = y0*32+30: pew back (-1) -> seated actor (0) -> pew front (+1) (interior.go:312-337).",
					"Pew seated bob cancels the standard -4 offset so the actor box bottom lands exactly on the bench baseline; chair uses -4 (app.go:1223-1234).",
					"Pew block FootX = (runX0+runX1+1)*32/2, FootY = row*32+30; TargetH 56; each 'p' tile is one seat slot with 3 slots per bench (seat.go; interior.go:312-337).",
					"Same 6-tick sit-down -> 120-tick seated loop -> 6-tick stand timeline as the chair strip.",
				},
				Frames: frames,
			}
			if err := g.addStrip(sm, sheetSpec{
				title:         fmt.Sprintf("SIT/STAND TRANSITION - CHAPEL PEW BACK VIEW - %dPX", target),
				lines:         []string{"SIT0..5 (6T) | IDLE LOOP 120T | STAND0..5 (6T) | FACING NORTH (BACK VIEW)", "ROWS: KNIGHT / BALD | PEW BACK LAYER -> ACTOR -> PEW FRONT LAYER"},
				footer:        "Pew back/front layers share FootX/FootY with the seated actor; actor bottom = bench baseline (no +4 bob).",
				colLabels:     sitTimelineColLabels(target == 72),
				rowLabels:     rowLabels,
				rowDirections: rowDirs,
				rows:          rows,
				cellW:         cellW,
				cellH:         cellH,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func faceDirFromName(name string) gfx.FacingDir {
	switch name {
	case "up", "north":
		return gfx.DirUp
	case "right", "east":
		return gfx.DirRight
	case "left", "west":
		return gfx.DirLeft
	default:
		return gfx.DirDown
	}
}

// ---------- door strips ----------

func convertToNRGBA(src image.Image) *image.NRGBA {
	b := src.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), src, b.Min, draw.Src)
	return out
}

func (g *generator) addDoorStrips() error {
	styles := []struct {
		name  string
		style gfx.DoorStyle
		glow  color.RGBA
		hex   string
	}{
		{"tavern", gfx.DoorStyleTavern, color.RGBA{0xF5, 0xB8, 0x52, 0xFF}, "#F5B852"},
		{"chapel", gfx.DoorStyleChapel, color.RGBA{0x9C, 0xD8, 0xF5, 0xFF}, "#9CD8F5"},
		{"arch", gfx.DoorStyleArch, color.RGBA{0xE8, 0xDC, 0xC0, 0xFF}, "#E8DCC0"},
	}
	const scale = 4
	cellW, cellH := gfx.HDDoorW*scale, gfx.HDDoorH*scale
	for _, st := range styles {
		row := make([]*image.NRGBA, 0, 12)
		colLabels := make([]string, 0, 12)
		frames := make([]FrameMeta, 0, 12)
		for i := 0; i < 12; i++ {
			p := float64(i) / 11.0
			raw := gfx.RenderHDDoorRGBA(st.style, p, st.glow)
			frame := scaleNearest(convertToNRGBA(raw), cellW, cellH)
			row = append(row, frame)
			openTick := p * 12.96
			if i == 11 {
				openTick = 12.96
			}
			colLabels = append(colLabels, fmt.Sprintf("F%02d P%.2f", i, p))
			frames = append(frames, FrameMeta{
				Direction:     "front",
				Frame:         fmt.Sprintf("door_%02d", i),
				Label:         fmt.Sprintf("p=%.3f", p),
				Tick:          i,
				TickExact:     openTick,
				DurationTicks: 36,
				HoldTicks:     math.Round(12.96/11.0*1000) / 1000,
				OpenProgress:  math.Round(p*1000) / 1000,
			})
		}
		sm := StripMeta{
			ID:                "door_" + st.name + "_12f",
			Action:            "door_open",
			Class:             "door",
			Variant:           st.name,
			Direction:         "front",
			ClipDurationTicks: 36,
			Loop:              false,
			Scaling:           "native 40x52 -> 160x208 (4x nearest)",
			NativeCanvas:      "40x52",
			SourceFunctions:   []string{"gfx.RenderHDDoorRGBA", "gfx.WallDoorCache.doorFrame", "gfx.doorFrame"},
			Notes: []string{
				"12-frame cache per (style, glow): frames baked at p=i/11 via RenderHDDoorRGBA (wall_door.go:1156-1209).",
				"Frame selection: idx = round(openP*11); openP = min(1, elapsed/(half*0.72)) with half=MaxTime/2=18 -> fully open at elapsed 12.96 ticks (app.go:1702-1708; 07 doc §3.5).",
				"Door transition total = 36 ticks (0.6 s); map swap at elapsed >= 18 ticks (Timer <= MaxTime/2); fade-out begins when p>0.56, fade-in over second half (app.go:236-252, 1762-1788, 1944-1959).",
				"Glow colour " + st.hex + " for style " + st.name + " (app.go:601-610, 1971-1979).",
				"Opening order is frame 00..11; a closing swing would play the same 12 frames in reverse (11->00) — runtime currently opens before the swap and returns via the Arch exit with HasDoor=false.",
				"Native canvas 40x52 px (HDDoorW/HDDoorH, wall_door.go:39-40); reference sheet shows 4x nearest for pixel review.",
				"Older plan doc says 8-frame swing; code is authoritative at 12 frames (docs/HOUSE_ASSET_PLAN.md:54; 07 doc §3.5).",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:     fmt.Sprintf("DOOR 12-FRAME SWING - %s - 4X", strings.ToUpper(st.name)),
			lines:     []string{"36T TRANSITION | SWAP AT 18T | OPENP FULL AT T12.96 | 12 FRAMES p=i/11", "FRAME IDX = ROUND(OPENP*11) | FADE OUT p>0.56 | GLOW " + st.hex},
			footer:    "Closing = same 12 frames reversed (11->00); style " + st.name + ".",
			colLabels: colLabels,
			rowLabels: []string{strings.ToUpper(st.name)},
			rows:      [][]*image.NRGBA{row},
			cellW:     cellW,
			cellH:     cellH,
			cellBG:    color.NRGBA{0xD8, 0xD0, 0xC2, 0xFF},
		}); err != nil {
			return err
		}
	}
	return nil
}

// ---------- NPC strips ----------

type npcSprite struct {
	id       string
	label    string
	avatar   data.AvatarSpec
	facing   gfx.FacingDir
	dirName  string
	resolved string
}

func (g *generator) loadNPCs() (keeper, guard npcSprite, err error) {
	cat, err := data.LoadCatalog()
	if err != nil {
		return keeper, guard, err
	}
	pick := func(roleKey string) (data.NpcSpec, bool) {
		for _, s := range cat.RosterNPCs {
			if s.RoleKey == roleKey {
				return s, true
			}
		}
		return data.NpcSpec{}, false
	}
	build := func(roleKey, label string) (npcSprite, error) {
		spec, ok := pick(roleKey)
		if !ok {
			return npcSprite{}, fmt.Errorf("no roster NPC with role_key %s", roleKey)
		}
		resolved, err := data.ResolveNpcSpec(spec)
		if err != nil {
			return npcSprite{}, err
		}
		return npcSprite{
			id:       spec.ID,
			label:    label,
			avatar:   resolved.Avatar,
			facing:   gfx.FacingFromString(spec.Facing),
			dirName:  strings.ToLower(spec.Facing),
			resolved: resolved.Digest,
		}, nil
	}
	keeper, err = build("tavern_keeper", "TAVERN KEEPER")
	if err != nil {
		return keeper, guard, err
	}
	guard, err = build("town_guard", "TOWN GUARD")
	if err != nil {
		return keeper, guard, err
	}
	return keeper, guard, nil
}

func (g *generator) addNPCStrips() error {
	keeper, guard, err := g.loadNPCs()
	if err != nil {
		return err
	}

	// Idle + talk strip: keeper facing its default (down).
	idleTicks := []int{0, 24, 48, 72}
	talkOffsets := []int{0, 3, 6, 9, 12, 15}
	for _, target := range []int{240, 72} {
		cellW, cellH := 192, 240
		scaleDesc := "nearest 128x160 -> 192x240 (240px detail stage)"
		if target == 72 {
			cellW, cellH = 58, 72
			scaleDesc = "nearest 128x160 -> 58x72 (72px explore targetH)"
		}
		hm := gfx.NewHumanoidMotion(0)
		hm.SetFacing(keeper.facing)
		row := make([]*image.NRGBA, 0, len(idleTicks)+len(talkOffsets))
		frames := make([]FrameMeta, 0, len(idleTicks)+len(talkOffsets))
		colLabels := make([]string, 0, len(idleTicks)+len(talkOffsets))
		for _, tick := range idleTicks {
			pose := hm.Pose(tick)
			row = append(row, renderCharacter(keeper.avatar, pose, target))
			label := fmt.Sprintf("T%d", tick)
			if target == 72 {
				label = fmt.Sprintf("%d", tick)
			}
			colLabels = append(colLabels, label)
			frames = append(frames, FrameMeta{
				Direction:     keeper.dirName,
				Frame:         "idle",
				Label:         fmt.Sprintf("IDLE T%d", tick),
				Tick:          tick,
				DurationTicks: 96,
			})
		}
		// Talk: re-trigger at the end of idle capture; capture before each Update.
		hm.Trigger(gfx.MotionTalk, 0, 0)
		wantTalk := map[int]bool{}
		for _, t := range talkOffsets {
			wantTalk[t] = true
		}
		for step := 0; step < 18; step++ {
			if wantTalk[step] {
				pose := hm.Pose(step)
				row = append(row, renderCharacter(keeper.avatar, pose, target))
				label := fmt.Sprintf("K%d", step)
				if target == 72 {
					label = fmt.Sprintf("K%d", step)
				} else {
					label = fmt.Sprintf("TALK T%d", step)
				}
				colLabels = append(colLabels, label)
				frames = append(frames, FrameMeta{
					Direction:     keeper.dirName,
					Frame:         "idle",
					Label:         fmt.Sprintf("TALK T%d", step),
					Tick:          step,
					Phase:         pose.Phase,
					DurationTicks: 18,
				})
			}
			hm.Update()
		}
		sm := StripMeta{
			ID:                fmt.Sprintf("npc_idle_talk_%d", target),
			Action:            "npc_idle_talk",
			Class:             "npc:" + keeper.id,
			Variant:           "npc",
			Direction:         keeper.dirName,
			ClipDurationTicks: 18,
			Loop:              false,
			Scaling:           scaleDesc,
			NativeCanvas:      "128x160",
			SourceFunctions:   []string{"data.LoadCatalog", "data.ResolveNpcSpec", "gfx.NewHumanoidMotion", "gfx.HumanoidMotion.Pose", "gfx.HumanoidMotion.Trigger(MotionTalk)", "gfx.RenderAvatarCPU"},
			Notes: []string{
				"NPC: " + keeper.id + " (resolved digest " + keeper.resolved + "), seed-derived PhaseShift=0 in this reference; runtime phaseShift in [0.2,1.2) (npc_render.go:96-98).",
				"Idle columns sample ticks 0/24/48/72 of the 96-tick idle breathing loop; blink 191-tick period as player.",
				"Talk trigger is MotionTalk, 18 ticks, Frame forced to 'idle'; visible motion is the rig head/arm nod sin(prog*2pi) (motion.go:188-200, 454-456).",
				"NPC idle_anim maps to existing clips: idle/guard none; hammer/forge -> MotionAttack; work/trade/read/fish/beg/preach -> MotionTalk at period 180 (preach 240) ticks; sit -> persistent MotionSit (npc_render.go:166-197).",
				"Talk bubbles appear when the player is within Chebyshev 2 tiles (app.go:1720-1744; npc_render.go:248-278).",
				"Hurt (14t) is not triggered by NPCs either; HurtClip remains unused runtime code.",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:     fmt.Sprintf("NPC IDLE + TALK - %s - %dPX", keeper.label, target),
			lines:     []string{"IDLE 96T LOOP (T0/24/48/72) | TALK 18T CLIP (T0/3/6/9/12/15)", "TALK FRAME = IDLE; RIG NOD ONLY | NPC " + keeper.id},
			footer:    "TalkClip.Duration = 18 ticks; NPC talk/idle period 150/180/240 ticks depending on idle_anim.",
			colLabels: colLabels,
			rowLabels: []string{keeper.label},
			rows:      [][]*image.NRGBA{row},
			cellW:     cellW,
			cellH:     cellH,
		}); err != nil {
			return err
		}
	}

	// Patrol strip: 70-tick patrol step with 14-tick walk glide then idle.
	patrolTicks := []int{0, 2, 4, 6, 8, 10, 12, 13, 30, 69}
	for _, target := range []int{240, 72} {
		cellW, cellH := 192, 240
		scaleDesc := "nearest 128x160 -> 192x240 (240px detail stage)"
		if target == 72 {
			cellW, cellH = 58, 72
			scaleDesc = "nearest 128x160 -> 58x72 (72px explore targetH)"
		}
		hm := gfx.NewHumanoidMotion(0)
		hm.SetFacing(guard.facing)
		dx, dy := dirVector(guard.facing)
		hm.Trigger(gfx.MotionWalk, dx, dy)
		want := map[int]bool{}
		for _, t := range patrolTicks {
			want[t] = true
		}
		row := make([]*image.NRGBA, 0, len(patrolTicks))
		frames := make([]FrameMeta, 0, len(patrolTicks))
		colLabels := make([]string, 0, len(patrolTicks))
		for t := 0; t < 70; t++ {
			if want[t] {
				pose := hm.Pose(t)
				row = append(row, renderCharacter(guard.avatar, pose, target))
				label := fmt.Sprintf("T%d", t)
				if target == 72 {
					label = fmt.Sprintf("%d", t)
				}
				colLabels = append(colLabels, label)
				dur := 70
				stateLabel := "IDLE"
				if pose.Frame != "idle" {
					dur = 14
					stateLabel = "WALK"
				}
				frames = append(frames, FrameMeta{
					Direction:     guard.dirName,
					Frame:         pose.Frame,
					Label:         fmt.Sprintf("%s T%d %s", stateLabel, t, pose.Frame),
					Tick:          t,
					Phase:         pose.Phase,
					DurationTicks: dur,
					OffsetX:       pose.OffsetX,
					OffsetY:       pose.OffsetY,
					Bob:           pose.Bob,
				})
			}
			hm.Update()
		}
		sm := StripMeta{
			ID:                fmt.Sprintf("npc_patrol_%d", target),
			Action:            "npc_patrol",
			Class:             "npc:" + guard.id,
			Variant:           "npc",
			Direction:         guard.dirName,
			ClipDurationTicks: 70,
			Loop:              true,
			Scaling:           scaleDesc,
			NativeCanvas:      "128x160",
			SourceFunctions:   []string{"data.LoadCatalog", "data.ResolveNpcSpec", "gfx.NewHumanoidMotion", "gfx.HumanoidMotion.Trigger(MotionWalk)", "gfx.HumanoidMotion.Update", "gfx.HumanoidMotion.Pose", "gfx.RenderAvatarCPU"},
			Notes: []string{
				"NPC: " + guard.id + " (resolved digest " + guard.resolved + "); patrol step cadence = one waypoint per 70 ticks (~1.17 s/tile, app.go:265-272).",
				"Each patrol step triggers MotionWalk once if !IsMoving(); 14-tick glide (same as player walk) smooths the waypoint teleport (npc_render.go:200-217; npc_runtime.go:200-239).",
				"Sampled ticks: T0..T12 walk frames, T13+ idle, T30/T69 idle between steps. Next waypoint advance at tick 70.",
				"Facing is locked during walk; otherwise spec default unless player within Chebyshev 2 tiles (npc_render.go:248-278).",
				"Schedule buckets remap NPC placement/idle_anim at morning 5-9 / noon 9-17 / evening 17-21 / night else; night posts replace day patrol entirely (npc_schedule.go:87-127; npc_runtime.go:58-129).",
				"Guard roster sample patrols 4-way loop {35,12}->{36,12}->{36,11}->{35,11} by day and a static night post (npc_roster.yaml; npc_runtime_test.go:205-258).",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:     fmt.Sprintf("NPC PATROL 70-TICK STEP - %s - %dPX", guard.label, target),
			lines:     []string{"PATROL STEP EVERY 70T | WALK GLIDE 14T AT STEP START | IDLE 56T BETWEEN STEPS", "SAMPLES T0/2/4/6/8/10/12 (WALK) / T13/30/69 (IDLE) | " + guard.id},
			footer:    "One waypoint per 70 ticks; walk trigger only when not already moving; facing locked while walking.",
			colLabels: colLabels,
			rowLabels: []string{guard.label},
			rows:      [][]*image.NRGBA{row},
			cellW:     cellW,
			cellH:     cellH,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ---------- monster strips ----------

func (g *generator) addMonsterStrips() error {
	// 1) All 9 species x idle/move native 112x112 source frames.
	speciesImgs := make(map[string][2]*image.NRGBA, len(monsterIDs))
	for _, id := range monsterIDs {
		idle, err := g.loadPNG("sprites/monsters/" + id + ".png")
		if err != nil {
			return err
		}
		move, err := g.loadPNG("sprites/monsters/" + id + "_move.png")
		if err != nil {
			return err
		}
		speciesImgs[id] = [2]*image.NRGBA{idle, move}
	}
	{
		rows := make([][]*image.NRGBA, 0, 2)
		rowLabels := []string{"IDLE", "MOVE"}
		frames := make([]FrameMeta, 0, 2*len(monsterIDs))
		for rowIdx, frameName := range []string{"idle", "move"} {
			row := make([]*image.NRGBA, 0, len(monsterIDs))
			for _, id := range monsterIDs {
				row = append(row, speciesImgs[id][rowIdx])
				dur := 36
				if frameName == "move" {
					dur = 14
				}
				frames = append(frames, FrameMeta{
					Frame:         frameName,
					Label:         id + " " + frameName,
					Tick:          0,
					DurationTicks: dur,
				})
			}
			rows = append(rows, row)
		}
		sm := StripMeta{
			ID:                "monster_species_idle_move_112",
			Action:            "monster_idle_move_frames",
			Class:             "monster",
			Variant:           "9species",
			Direction:         "none",
			ClipDurationTicks: 14,
			Loop:              true,
			Scaling:           "native 112x112 source frames (1:1)",
			NativeCanvas:      "112x112",
			SourceFunctions:   []string{"assets/sprites/monsters/<id>.png", "assets/sprites/monsters/<id>_move.png", "gfx.MonsterMotion.Pose"},
			Notes: []string{
				"9 species x 2 frames: <id>.png = idle, <id>_move.png = move (assets.go:75-86; 04_assets_inventory.md §3).",
				"In-game draw scales 112x112 uniformly to targetH 54 (54x54) with nearest-neighbor (app.go:1517-1544; mono_targetH=54).",
				"MonsterMotion walk: Timer=14, frame 'move' while prog<0.72 else 'idle', Offset = -dir*(1-prog)*8 logical px (motion.go:568-595).",
				"MonsterMotion idle: 2-frame alternation every 36 ticks offset by phaseShift*17: ((tick+int(phaseShift*17))/36 % 2)==1 -> move (motion.go:597-601).",
				"StepMonsters runs every 54 ticks (app.go:274-285); each monster moves when RNG<=0.55 (~55% step chance per call ≈ 1 tile/~1.6s avg), tilemap.go:465-545.",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:     "MONSTER SPRITE FRAMES - 9 SPECIES - 112PX SOURCE",
			lines:     []string{"2 FRAMES PER SPECIES: IDLE + MOVE | IN-GAME TARGET HEIGHT 54PX (NOT 72)", "STEP CADENCE 54T @ ~55% MOVE CHANCE | IDLE ALTERNATES EVERY 36T"},
			footer:    "Native source sheet 112x112 per cell; the timing strip below renders the same art at in-game 54px height.",
			colLabels: monsterIDs,
			rowLabels: rowLabels,
			rows:      rows,
			cellW:     112,
			cellH:     112,
		}); err != nil {
			return err
		}
	}

	// 2) Slime + wolf walk/idle timing at in-game 54px target height.
	{
		const (
			cellW     = 100
			cellH     = 64
			baseY     = 58
			anchorX   = 68
			spriteH   = 54
			walkTicks = 14
			idleAlt   = 36
		)
		walkSamples := []int{0, 2, 4, 6, 8, 10, 11, 13}
		idleSamples := []int{35, 36, 71, 72}
		rows := make([][]*image.NRGBA, 0, 2)
		rowLabels := make([]string, 0, 2)
		rowDirs := make([]string, 0, 2)
		frames := make([]FrameMeta, 0, 2*(len(walkSamples)+len(idleSamples)))
		colLabels := make([]string, 0, len(walkSamples)+len(idleSamples))
		for _, t := range walkSamples {
			colLabels = append(colLabels, fmt.Sprintf("W%d", t))
		}
		for _, t := range idleSamples {
			colLabels = append(colLabels, fmt.Sprintf("I%d", t))
		}
		for _, id := range []string{"slime", "wolf"} {
			idleSrc := scaleNearest(speciesImgs[id][0], spriteH, spriteH)
			moveSrc := scaleNearest(speciesImgs[id][1], spriteH, spriteH)
			row := make([]*image.NRGBA, 0, len(walkSamples)+len(idleSamples))

			// Walk half: simulate one 14-tick MonsterMotion walk to the right.
			mm := &gfx.MonsterMotion{PhaseShift: 0}
			mm.SetFacing(gfx.DirRight)
			mm.Trigger(gfx.MotionWalk, 1, 0)
			wantWalk := map[int]bool{}
			for _, t := range walkSamples {
				wantWalk[t] = true
			}
			for t := 0; t < walkTicks; t++ {
				if wantWalk[t] {
					pose := mm.Pose(t)
					frame := clipAtCell(cellW, cellH, baseY, anchorX, spriteH, idleSrc, moveSrc, pose)
					row = append(row, frame)
					frames = append(frames, FrameMeta{
						Direction:     "east",
						Frame:         pose.Frame,
						Label:         fmt.Sprintf("WALK T%d %s", t, pose.Frame),
						Tick:          t,
						DurationTicks: walkTicks,
						OffsetX:       pose.OffsetX,
						OffsetY:       pose.OffsetY,
					})
				}
				mm.Update()
			}
			// Idle half: separate untriggered controller, phaseShift=0.
			mmIdle := &gfx.MonsterMotion{PhaseShift: 0}
			mmIdle.SetFacing(gfx.DirRight)
			for _, t := range idleSamples {
				pose := mmIdle.Pose(t)
				frame := clipAtCell(cellW, cellH, baseY, anchorX, spriteH, idleSrc, moveSrc, pose)
				row = append(row, frame)
				frames = append(frames, FrameMeta{
					Direction:     "east",
					Frame:         pose.Frame,
					Label:         fmt.Sprintf("IDLE T%d %s", t, pose.Frame),
					Tick:          t,
					DurationTicks: idleAlt,
				})
			}
			rows = append(rows, row)
			rowLabels = append(rowLabels, strings.ToUpper(id))
			rowDirs = append(rowDirs, "east")
		}
		sm := StripMeta{
			ID:                "monster_slime_wolf_timing_54",
			Action:            "monster_walk_idle",
			Class:             "monster",
			Variant:           "slime+wolf",
			Direction:         "east",
			Directions:        []string{"east"},
			ClipDurationTicks: 14,
			Loop:              true,
			Scaling:           "targetH 54px in-game scale (112x112 -> 54x54 nearest)",
			NativeCanvas:      "112x112",
			SourceFunctions:   []string{"gfx.MonsterMotion.Trigger(MotionWalk)", "gfx.MonsterMotion.Update", "gfx.MonsterMotion.Pose", "assets/sprites/monsters/<id>{,_move}.png"},
			Notes: []string{
				"Rows slime/wolf rendered at the actual explore targetH=54 px (app.go:1540), not the 72 px character height.",
				"Walk columns W0..W13: one 14-tick MonsterMotion gliding right; OffsetX = -1*(1-prog)*8 logical px = up to -32 HD px left of the destination anchor (shown shifted in-cell).",
				"Walk frame is 'move' while prog<0.72 (W0..W10) then 'idle' for W11..W13; sprite art swaps between <id>_move.png and <id>.png (motion.go:580-595).",
				"Idle columns I35/I36/I71/I72: untriggered 2-frame alternation every 36 ticks; phaseShift=0 gives idle<36, move 36..71, idle>=72 (motion.go:597-601).",
				"Monster AI action clock is 54 ticks per roll with ~55% move chance (skip when RNG>0.55) (app.go:274-285; tilemap.go:465-545).",
				"No direction-specific monster art: FacingLeft mirrors horizontally at draw time (app.go:1541-1544).",
			},
			Frames: frames,
		}
		if err := g.addStrip(sm, sheetSpec{
			title:         "MONSTER WALK/IDLE TIMING - SLIME + WOLF - 54PX IN-GAME",
			lines:         []string{"WALK 14T GLIDE (MOVE FRAME p<0.72) | IDLE 2-FRAME ALT EVERY 36T | TARGET H 54PX", "W0..W13 WALK SAMPLES (SHIFTED BY OFFSETX) | I35/36/71/72 IDLE ALT SAMPLES"},
			footer:        "Cell anchor x=68 is the destination foot point; walk samples show the leftward glide offset (up to 32 HD px).",
			colLabels:     colLabels,
			rowLabels:     rowLabels,
			rowDirections: rowDirs,
			rows:          rows,
			cellW:         cellW,
			cellH:         cellH,
		}); err != nil {
			return err
		}
	}
	return nil
}

func clipAtCell(cellW, cellH, baseY, anchorX, spriteH int, idleSrc, moveSrc *image.NRGBA, pose gfx.MotionPose) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, cellW, cellH))
	drawHLine(out, 0, cellW-1, baseY, floorLineColor())
	drawVLine(out, anchorX, baseY-3, baseY, color.NRGBA{0x7A, 0x6E, 0x60, 0xFF})
	src := idleSrc
	if pose.Frame == "move" {
		src = moveSrc
	}
	// OffsetX is in 8px logical world units; x4 -> HD pixels (one HD tile = 32px).
	shiftX := int(math.Round(pose.OffsetX * 4))
	shiftY := int(math.Round(pose.OffsetY * 4))
	x := anchorX - spriteH/2 + shiftX
	y := baseY - spriteH + shiftY
	blitOver(out, src, x, y)
	return out
}

// ---------- run / check ----------

func run(assetsRoot, outDir string, check bool) error {
	g := newGenerator(assetsRoot)
	steps := []struct {
		name string
		fn   func() error
	}{
		{"idle", g.addIdleStrips},
		{"walk", g.addWalkStrips},
		{"run", g.addRunStrips},
		{"attack", g.addAttackStrips},
		{"sit", g.addSitStrips},
		{"door", g.addDoorStrips},
		{"npc", g.addNPCStrips},
		{"monster", g.addMonsterStrips},
	}
	for _, step := range steps {
		if err := step.fn(); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	manifest := g.manifest()
	var mbuf bytes.Buffer
	menc := json.NewEncoder(&mbuf)
	menc.SetEscapeHTML(false)
	menc.SetIndent("", "  ")
	if err := menc.Encode(manifest); err != nil {
		return err
	}
	rawManifest := mbuf.Bytes()

	if check {
		mismatches := 0
		for name, data := range g.outputs {
			p := filepath.Join(outDir, name)
			existing, err := os.ReadFile(p)
			if err != nil {
				fmt.Printf("missing: %s\n", p)
				mismatches++
				continue
			}
			if !bytes.Equal(existing, data) {
				fmt.Printf("differs: %s\n", p)
				mismatches++
			}
		}
		mp := filepath.Join(outDir, "motion_manifest.json")
		existing, err := os.ReadFile(mp)
		if err != nil {
			fmt.Printf("missing: %s\n", mp)
			mismatches++
		} else if !bytes.Equal(existing, rawManifest) {
			fmt.Printf("differs: %s\n", mp)
			mismatches++
		}
		if mismatches > 0 {
			return fmt.Errorf("%d output(s) differ from regeneration", mismatches)
		}
		fmt.Printf("motion refs up to date: %d PNGs + manifest, total PNG bytes %d\n", len(g.strips), manifest.Totals.TotalPNGBytes)
		return nil
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for name, data := range g.outputs {
		if err := os.WriteFile(filepath.Join(outDir, name), data, 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(outDir, "motion_manifest.json"), rawManifest, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %d strips + motion_manifest.json to %s (PNG total %.2f MB, manifest %.1f KB)\n",
		len(g.strips), outDir, float64(manifest.Totals.TotalPNGBytes)/(1024*1024), float64(len(rawManifest))/1024)
	return nil
}

func main() {
	out := flag.String("out", exportDir, "output directory for motion reference PNGs + motion_manifest.json")
	assets := flag.String("assets", "internal/gfx/assets", "path to internal/gfx/assets")
	check := flag.Bool("check", false, "verify committed outputs match deterministic regeneration (no writes)")
	flag.Parse()
	if err := run(*assets, *out, *check); err != nil {
		fmt.Fprintln(os.Stderr, "motionrefs:", err)
		os.Exit(1)
	}
}
