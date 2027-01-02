package main

// WP-7 motion proof suite.
//
// Generates the four-direction x four-key attack matrices (bald base body,
// equipped knight, four body types), per-key PNGs, timeline strips and
// animated GIFs, plus a review sheet/GIFs for the other motions
// (walk/run/hurt/talk/bow/pull/sit/lie). Everything is rendered on CPU via
// gfx.RenderAvatarCPU / gfx.BaseMotionImageForBody, the same code path the
// shipped game uses, so the proof cannot drift from runtime rendering.

import (
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

const (
	proofCellW = 128
	proofCellH = 160
)

type proofDir struct {
	key string
	dir gfx.FacingDir
}

var proofDirs = []proofDir{
	{"south", gfx.DirDown},
	{"east", gfx.DirRight},
	{"north", gfx.DirUp},
	{"west", gfx.DirLeft},
}

var proofBodyTypes = []string{"balanced", "compact", "broad", "tall"}

func proofKnightSpec() data.AvatarSpec {
	s := gfx.DefaultClassAvatar("knight", "warm", "determined", "", "brown")
	s.BodyType = "balanced"
	return s
}

// proofAvatarFrame renders an equipped avatar at a thousandths phase.
func proofAvatarFrame(spec data.AvatarSpec, dir gfx.FacingDir, phase int) *image.NRGBA {
	im, err := gfx.RenderAvatarCPU(spec, gfx.AttackPoseAt(dir, phase), 2)
	if err != nil {
		panic(err)
	}
	return im
}

// proofBaldFrame renders the bald mannequin; west is the mirrored east render
// because the engine mirrors left-facing sprites at draw time.
func proofBaldFrame(dir gfx.FacingDir, phase int, bodyType string) *image.NRGBA {
	p := gfx.AttackPoseAt(dir, phase)
	im := gfx.BaseMotionImageForBody(p, bodyType)
	if dir == gfx.DirLeft {
		im = flipProofImage(im)
	}
	return im
}

func flipProofImage(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.SetNRGBA(b.Max.X-1-(x-b.Min.X), y, src.NRGBAAt(x, y))
		}
	}
	return dst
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

type proofSheet struct {
	title     string
	subtitle  string
	colLabels []string
	rowLabels []string
	rows      [][]*image.NRGBA
	cellScale int
	rowLabelW int
	colLabelH int
}

func renderProofSheet(s proofSheet) *image.NRGBA {
	pad := 20
	headerH := 64
	if s.cellScale < 1 {
		s.cellScale = 2
	}
	cw, ch := proofCellW*s.cellScale, proofCellH*s.cellScale
	gap := 12
	rowLabelW := s.rowLabelW
	if rowLabelW == 0 {
		rowLabelW = 118
	}
	colLabelH := s.colLabelH
	if colLabelH == 0 {
		colLabelH = 26
	}
	cols := len(s.colLabels)
	if cols == 0 && len(s.rows) > 0 {
		cols = len(s.rows[0])
	}
	rowsN := len(s.rows)

	W := pad*2 + rowLabelW + cols*cw + max(0, cols-1)*gap
	H := headerH + colLabelH + pad + rowsN*ch + max(0, rowsN-1)*gap + pad
	out := image.NewNRGBA(image.Rect(0, 0, W, H))
	fillRect(out, out.Bounds(), sheetBG)
	fillRect(out, image.Rect(0, 0, W, headerH), sheetHeader)
	drawHLine(out, 0, W-1, headerH-1, sheetBorder)
	drawText(out, s.title, pad, 14, 2, labelGold)
	drawText(out, s.subtitle, pad, 42, 1, labelMuted)

	gridX := pad + rowLabelW
	// Column labels.
	for c := 0; c < cols; c++ {
		lx := gridX + c*(cw+gap)
		tw := measureTextWidth(s.colLabels[c], 1)
		drawText(out, s.colLabels[c], lx+(cw-tw)/2, headerH+8, 1, labelLight)
	}

	// Rows.
	y := headerH + colLabelH + pad
	for r := 0; r < rowsN; r++ {
		ry := y + r*(ch+gap)
		// Row label, vertically centered over two lines when it contains a space marker.
		label := s.rowLabels[r]
		drawText(out, label, pad+6, ry+ch/2-7, 1, labelGold)
		for c := 0; c < cols; c++ {
			cx := gridX + c*(cw+gap)
			fillRect(out, image.Rect(cx, ry, cx+cw, ry+ch), cellBG)
			drawScaledFrame(out, s.rows[r][c], cx, ry, cw, ch)
			drawRectBorder(out, image.Rect(cx, ry, cx+cw-1, ry+ch-1), sheetBorder)
		}
	}
	return out
}

func drawScaledFrame(dst *image.NRGBA, src *image.NRGBA, x, y, w, h int) {
	if src == nil {
		return
	}
	scaled := scaleProofNearest(src, w, h)
	for yy := 0; yy < h; yy++ {
		for xx := 0; xx < w; xx++ {
			c := scaled.NRGBAAt(xx, yy)
			if c.A == 0 {
				continue
			}
			if c.A == 255 {
				dst.SetNRGBA(x+xx, y+yy, c)
				continue
			}
			d := dst.NRGBAAt(x+xx, y+yy)
			a := int(c.A)
			inv := 255 - a
			dst.SetNRGBA(x+xx, y+yy, color.NRGBA{
				R: uint8((int(c.R)*a + int(d.R)*inv) / 255),
				G: uint8((int(c.G)*a + int(d.G)*inv) / 255),
				B: uint8((int(c.B)*a + int(d.B)*inv) / 255),
				A: 255,
			})
		}
	}
}

func scaleProofNearest(src *image.NRGBA, w, h int) *image.NRGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sy := b.Min.Y + y*sh/h
		for x := 0; x < w; x++ {
			sx := b.Min.X + x*sw/w
			dst.SetNRGBA(x, y, src.NRGBAAt(sx, sy))
		}
	}
	return dst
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
		dst.SetNRGBA(x, r.Min.Y, c)
		dst.SetNRGBA(x, r.Max.Y, c)
	}
	for y := r.Min.Y; y <= r.Max.Y; y++ {
		dst.SetNRGBA(r.Min.X, y, c)
		dst.SetNRGBA(r.Max.X, y, c)
	}
}

func drawHLine(dst *image.NRGBA, x0, x1, y int, c color.NRGBA) {
	for x := x0; x <= x1; x++ {
		dst.SetNRGBA(x, y, c)
	}
}

func savePNG(path string, im image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, im)
}

// ---------- GIF ----------

// compositeOpaque scales a frame onto the warm proof backdrop.
func compositeOpaque(src *image.NRGBA, scale int) *image.NRGBA {
	w, h := proofCellW*scale, proofCellH*scale
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	fillRect(out, out.Bounds(), cellBG)
	drawScaledFrame(out, src, 0, 0, w, h)
	return out
}

func writeProofGIF(path string, frames []*image.NRGBA, delays []int) error {
	if len(frames) == 0 {
		return nil
	}
	opaque := make([]*image.NRGBA, len(frames))
	var samples []color.NRGBA
	for i, f := range frames {
		opaque[i] = compositeOpaque(f, 2)
		if i%2 == 0 {
			b := opaque[i].Bounds()
			for y := b.Min.Y; y < b.Max.Y; y += 3 {
				for x := b.Min.X; x < b.Max.X; x += 3 {
					samples = append(samples, opaque[i].NRGBAAt(x, y))
				}
			}
		}
	}
	pal := medianCutPalette(samples, 256)
	palFrames := make([]*image.Paletted, len(opaque))
	cache := map[color.NRGBA]uint8{}
	for i, im := range opaque {
		pm := image.NewPaletted(im.Bounds(), pal)
		for y := im.Rect.Min.Y; y < im.Rect.Max.Y; y++ {
			for x := im.Rect.Min.X; x < im.Rect.Max.X; x++ {
				c := im.NRGBAAt(x, y)
				idx, ok := cache[c]
				if !ok {
					idx = uint8(pal.Index(c))
					cache[c] = idx
				}
				pm.SetColorIndex(x, y, idx)
			}
		}
		palFrames[i] = pm
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return gif.EncodeAll(f, &gif.GIF{
		Image:     palFrames,
		Delay:     delays,
		LoopCount: 0,
		Config:    image.Config{ColorModel: pal, Width: palFrames[0].Bounds().Dx(), Height: palFrames[0].Bounds().Dy()},
	})
}

// medianCutPalette is a small deterministic median-cut quantizer so the proof
// GIFs keep the character's material colors without external dependencies.
func medianCutPalette(samples []color.NRGBA, n int) color.Palette {
	if len(samples) == 0 {
		return color.Palette{cellBG}
	}
	boxes := [][]color.NRGBA{samples}
	for len(boxes) < n {
		bi, ch, rng := -1, 0, -1
		for i, b := range boxes {
			if len(b) < 2 {
				continue
			}
			r, c := boxChannelRange(b)
			if r > rng {
				rng, bi, ch = r, i, c
			}
		}
		if bi < 0 {
			break
		}
		b := boxes[bi]
		sort.Slice(b, func(i, j int) bool { return chanAt(b[i], ch) < chanAt(b[j], ch) })
		mid := len(b) / 2
		boxes[bi] = b[:mid]
		boxes = append(boxes, b[mid:])
	}
	pal := make(color.Palette, 0, len(boxes))
	for _, b := range boxes {
		if len(b) == 0 {
			continue
		}
		var r, g, bl, a int
		for _, c := range b {
			r += int(c.R)
			g += int(c.G)
			bl += int(c.B)
			a += int(c.A)
		}
		m := len(b)
		pal = append(pal, color.NRGBA{uint8(r / m), uint8(g / m), uint8(bl / m), uint8(a / m)})
	}
	return pal
}

func boxChannelRange(b []color.NRGBA) (int, int) {
	minR, maxR := 255, 0
	minG, maxG := 255, 0
	minB, maxB := 255, 0
	for _, c := range b {
		if int(c.R) < minR {
			minR = int(c.R)
		}
		if int(c.R) > maxR {
			maxR = int(c.R)
		}
		if int(c.G) < minG {
			minG = int(c.G)
		}
		if int(c.G) > maxG {
			maxG = int(c.G)
		}
		if int(c.B) < minB {
			minB = int(c.B)
		}
		if int(c.B) > maxB {
			maxB = int(c.B)
		}
	}
	rR, rG, rB := maxR-minR, maxG-minG, maxB-minB
	switch {
	case rR >= rG && rR >= rB:
		return rR, 0
	case rG >= rB:
		return rG, 1
	default:
		return rB, 2
	}
}

func chanAt(c color.NRGBA, ch int) int {
	switch ch {
	case 0:
		return int(c.R)
	case 1:
		return int(c.G)
	default:
		return int(c.B)
	}
}

// ---------- suite ----------

// GenerateMotionSuite writes the full WP-7 proof tree under root and returns
// every file path written.
func GenerateMotionSuite(root string) ([]string, error) {
	var files []string
	add := func(p string, err error) error {
		if err != nil {
			return err
		}
		files = append(files, p)
		return nil
	}

	keyLabels := make([]string, gfx.AttackKeyCount)
	for k := 0; k < gfx.AttackKeyCount; k++ {
		keyLabels[k] = gfx.AttackKeyName(k) + " T=" + itoa(gfx.AttackKeyPhase(k))
	}

	// 1. Knight 4-dir x 4-key matrix.
	knight := proofKnightSpec()
	knightRows := make([][]*image.NRGBA, 4)
	for r, d := range proofDirs {
		row := make([]*image.NRGBA, 4)
		for k := 0; k < 4; k++ {
			row[k] = proofAvatarFrame(knight, d.dir, gfx.AttackKeyPhase(k))
		}
		knightRows[r] = row
	}
	if err := add(filepath.Join(root, "attack_matrix_knight.png"), savePNG(
		filepath.Join(root, "attack_matrix_knight.png"),
		renderProofSheet(proofSheet{
			title:     "WP-7 KNIGHT ATTACK 4-KEY MATRIX (4 DIRECTIONS)",
			subtitle:  "WINDUP / STRIKE / FOLLOW / RECOVER - SHARED PHASE TABLE - 128X160 NATIVE",
			colLabels: keyLabels,
			rowLabels: dirRowLabels(),
			rows:      knightRows,
			cellScale: 2,
			rowLabelW: 92,
		}))); err != nil {
		return nil, err
	}

	// 2. Bald 4-dir x 4-key matrix.
	baldRows := make([][]*image.NRGBA, 4)
	for r, d := range proofDirs {
		row := make([]*image.NRGBA, 4)
		for k := 0; k < 4; k++ {
			row[k] = proofBaldFrame(d.dir, gfx.AttackKeyPhase(k), "balanced")
		}
		baldRows[r] = row
	}
	if err := add(filepath.Join(root, "attack_matrix_bald.png"), savePNG(
		filepath.Join(root, "attack_matrix_bald.png"),
		renderProofSheet(proofSheet{
			title:     "WP-7 BALD BASE ATTACK 4-KEY MATRIX (4 DIRECTIONS)",
			subtitle:  "PROCEDURAL BODY SOLVER - SAME TIMELINE AS EQUIPPED AVATARS",
			colLabels: keyLabels,
			rowLabels: dirRowLabels(),
			rows:      baldRows,
			cellScale: 2,
			rowLabelW: 92,
		}))); err != nil {
		return nil, err
	}

	// 3. Four body types x 4 keys (side/east combat view, knight gear).
	bodyRows := make([][]*image.NRGBA, 4)
	for r, bt := range proofBodyTypes {
		sp := knight
		sp.BodyType = bt
		row := make([]*image.NRGBA, 4)
		for k := 0; k < 4; k++ {
			row[k] = proofAvatarFrame(sp, gfx.DirRight, gfx.AttackKeyPhase(k))
		}
		bodyRows[r] = row
	}
	if err := add(filepath.Join(root, "attack_matrix_body_types.png"), savePNG(
		filepath.Join(root, "attack_matrix_body_types.png"),
		renderProofSheet(proofSheet{
			title:     "WP-7 ATTACK 4-KEY x 4 BODY TYPES (EAST / COMBAT VIEW)",
			subtitle:  "BALANCED / COMPACT / BROAD / TALL - KNIGHT KIT",
			colLabels: keyLabels,
			rowLabels: []string{"BALANCED", "COMPACT", "BROAD", "TALL"},
			rows:      bodyRows,
			cellScale: 2,
			rowLabelW: 118,
		}))); err != nil {
		return nil, err
	}

	// 3b. Four playable classes x east/south keys (weapon-kind coherence:
	// sword/dagger swing, bow/staff keep their authored orientation).
	classRows := [][]*image.NRGBA{}
	classRowLabels := []string{}
	for _, cls := range []string{"knight", "archer", "merchant", "mage"} {
		sp := gfx.DefaultClassAvatar(cls, "warm", "determined", "", "brown")
		for _, dd := range []struct {
			tag string
			d   gfx.FacingDir
		}{{"E", gfx.DirRight}, {"S", gfx.DirDown}} {
			row := make([]*image.NRGBA, 4)
			for k := 0; k < 4; k++ {
				im, err := gfx.RenderAvatarCPU(sp, gfx.AttackPoseAt(dd.d, gfx.AttackKeyPhase(k)), 2)
				if err != nil {
					return nil, err
				}
				row[k] = im
			}
			classRows = append(classRows, row)
			classRowLabels = append(classRowLabels, strings.ToUpper(cls)+" "+dd.tag)
		}
	}
	if err := add(filepath.Join(root, "attack_matrix_classes.png"), savePNG(
		filepath.Join(root, "attack_matrix_classes.png"),
		renderProofSheet(proofSheet{
			title:     "WP-7 ATTACK 4-KEY x 4 CLASSES (EAST/SOUTH)",
			subtitle:  "SWORD/DAGGER SWING RIG - BOW/STAFF KEEP AUTHORED AIM ORIENTATION",
			colLabels: keyLabels,
			rowLabels: classRowLabels,
			rows:      classRows,
			cellScale: 2,
			rowLabelW: 128,
		}))); err != nil {
		return nil, err
	}

	// 4. Individual key PNGs (4x zoom) + timeline strips + GIFs.
	for _, d := range proofDirs {
		for k := 0; k < 4; k++ {
			ph := gfx.AttackKeyPhase(k)
			name := gfx.AttackKeyName(k)
			kb := proofBaldFrame(d.dir, ph, "balanced")
			if err := add(filepath.Join(root, "keys", "bald_"+d.key+"_"+itoa(k+1)+"_"+name+".png"),
				savePNG(filepath.Join(root, "keys", "bald_"+d.key+"_"+itoa(k+1)+"_"+name+".png"), scaleProofNearest(kb, proofCellW*4, proofCellH*4))); err != nil {
				return nil, err
			}
			kk := proofAvatarFrame(knight, d.dir, ph)
			if err := add(filepath.Join(root, "keys", "knight_"+d.key+"_"+itoa(k+1)+"_"+name+".png"),
				savePNG(filepath.Join(root, "keys", "knight_"+d.key+"_"+itoa(k+1)+"_"+name+".png"), scaleProofNearest(kk, proofCellW*4, proofCellH*4))); err != nil {
				return nil, err
			}
		}

		// Timeline strip (13 samples across the clip).
		tPhases := []int{0, 80, 160, 240, 330, 420, 470, 540, 600, 680, 760, 820, 920}
		tl := make([]*image.NRGBA, len(tPhases))
		tlLabels := make([]string, len(tPhases))
		for i, ph := range tPhases {
			tl[i] = proofAvatarFrame(knight, d.dir, ph)
			tlLabels[i] = "T=" + itoa(ph)
		}
		if err := add(filepath.Join(root, "attack_timeline_"+d.key+".png"), savePNG(
			filepath.Join(root, "attack_timeline_"+d.key+".png"),
			renderProofSheet(proofSheet{
				title:     "WP-7 ATTACK TIMELINE " + d.keyUpper() + " (KNIGHT, THOUSANDTHS)",
				subtitle:  "20-TICK CLIP @60TPS - 13 SAMPLES - KEY WINDOWS SHADE THE RHYTHM",
				colLabels: tlLabels,
				rowLabels: []string{d.key},
				rows:      [][]*image.NRGBA{tl},
				cellScale: 1,
				rowLabelW: 70,
			}))); err != nil {
			return nil, err
		}

		// GIFs: knight + bald.
		kf, kd := attackGIFFrames(knight, d.dir, false, "")
		if err := add(filepath.Join(root, "gif", "attack_knight_"+d.key+".gif"),
			writeProofGIF(filepath.Join(root, "gif", "attack_knight_"+d.key+".gif"), kf, kd)); err != nil {
			return nil, err
		}
		bf, bd := attackGIFFrames(data.AvatarSpec{}, d.dir, true, "balanced")
		if err := add(filepath.Join(root, "gif", "attack_bald_"+d.key+".gif"),
			writeProofGIF(filepath.Join(root, "gif", "attack_bald_"+d.key+".gif"), bf, bd)); err != nil {
			return nil, err
		}
	}

	// 5. Other motions review sheet + GIFs.
	if err := buildMotionReview(root, &files); err != nil {
		return nil, err
	}

	return files, nil
}

func dirRowLabels() []string {
	return []string{"SOUTH", "EAST", "NORTH", "WEST"}
}

func (d proofDir) keyUpper() string {
	switch d.key {
	case "south":
		return "SOUTH"
	case "east":
		return "EAST"
	case "north":
		return "NORTH"
	default:
		return "WEST"
	}
}

// attackGIFFrames builds the hold -> clip -> hold frame list and delays.
func attackGIFFrames(spec data.AvatarSpec, dir gfx.FacingDir, bald bool, body string) ([]*image.NRGBA, []int) {
	var frames []*image.NRGBA
	var delays []int
	// Opening hold on the ready pose.
	ready := attackFrame(spec, dir, 0, bald, body)
	for i := 0; i < 5; i++ {
		frames = append(frames, ready)
		delays = append(delays, 6)
	}
	// Clip: one frame per tick (20 ticks -> phases 0..950).
	for tick := 0; tick < gfx.AttackDurationTicks; tick++ {
		ph := tick * 1000 / gfx.AttackDurationTicks
		frames = append(frames, attackFrame(spec, dir, ph, bald, body))
		delays = append(delays, 2)
	}
	// Closing hold on the recovered pose.
	end := attackFrame(spec, dir, 960, bald, body)
	for i := 0; i < 7; i++ {
		frames = append(frames, end)
		delays = append(delays, 6)
	}
	return frames, delays
}

func attackFrame(spec data.AvatarSpec, dir gfx.FacingDir, phase int, bald bool, body string) *image.NRGBA {
	if bald {
		return proofBaldFrame(dir, phase, body)
	}
	return proofAvatarFrame(spec, dir, phase)
}

// ---------- other motions ----------

type motionReviewDef struct {
	name     string
	action   gfx.MotionState
	phases   []int
	gifStep  int // thousandths step between GIF frames
	gifDelay int
}

func motionReviewDefs() []motionReviewDef {
	six := func(a, b, c, d, e, f int) []int { return []int{a, b, c, d, e, f} }
	return []motionReviewDef{
		{"walk", gfx.MotionWalk, six(0, 166, 333, 500, 666, 833), 125, 6},
		{"run", gfx.MotionRun, six(0, 166, 333, 500, 666, 833), 125, 5},
		{"hurt", gfx.MotionHurt, six(0, 150, 300, 500, 650, 850), 125, 4},
		{"talk", gfx.MotionTalk, six(0, 170, 330, 500, 670, 830), 125, 5},
		{"bow", gfx.MotionBow, six(0, 200, 350, 500, 650, 820), 125, 6},
		{"pull", gfx.MotionPull, six(0, 200, 350, 500, 650, 820), 125, 5},
		{"sit", gfx.MotionSit, six(0, 180, 350, 500, 680, 850), 125, 6},
		{"lie", gfx.MotionSupine, six(0, 180, 350, 500, 680, 850), 125, 7},
	}
}

func buildMotionReview(root string, files *[]string) error {
	defs := motionReviewDefs()
	colLabels := []string{"P1", "P2", "P3", "P4", "P5", "P6"}
	rows := make([][]*image.NRGBA, len(defs))
	rowLabels := make([]string, len(defs))
	for r, md := range defs {
		rowLabels[r] = md.name
		row := make([]*image.NRGBA, len(md.phases))
		for c, ph := range md.phases {
			p := gfx.MotionPose{Action: md.action, Phase: ph, Frame: md.name, Facing: gfx.DirDown, ScaleY: 1}
			row[c] = gfx.BaseMotionImageForBody(p, "balanced")
		}
		rows[r] = row

		// GIF across the phase range.
		var frames []*image.NRGBA
		var delays []int
		for ph := 0; ph <= 1000; ph += md.gifStep {
			p := gfx.MotionPose{Action: md.action, Phase: ph, Frame: md.name, Facing: gfx.DirDown, ScaleY: 1}
			frames = append(frames, gfx.BaseMotionImageForBody(p, "balanced"))
			delays = append(delays, md.gifDelay)
		}
		gifPath := filepath.Join(root, "motions", "gif", md.name+".gif")
		if err := writeProofGIF(gifPath, frames, delays); err != nil {
			return err
		}
		*files = append(*files, gifPath)
	}
	sheetPath := filepath.Join(root, "motions", "motion_review_bald.png")
	if err := savePNG(sheetPath, renderProofSheet(proofSheet{
		title:     "WP-7 ADDITIONAL MOTION REVIEW (BALD BASE, SOUTH)",
		subtitle:  "WALK / RUN / HURT / TALK / BOW / PULL / SIT / LIE - PHASE SAMPLES P1..P6",
		colLabels: colLabels,
		rowLabels: rowLabels,
		rows:      rows,
		cellScale: 2,
		rowLabelW: 92,
	})); err != nil {
		return err
	}
	*files = append(*files, sheetPath)
	return nil
}

// itoa is a tiny local int->string to avoid importing strconv across the
// proof template call sites.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
