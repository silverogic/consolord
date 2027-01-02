package main

// hairproof renders hair/beard/headgear proof sheets for visual QA.
// Output is written to -out (default proof/hair-beard-polish) and is not committed.
// Usage: go run ./cmd/hairproof -out proof/hair-beard-polish -tag before

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

var (
	colBg      = color.NRGBA{0x18, 0x1B, 0x23, 0xFF}
	colHeader  = color.NRGBA{0x22, 0x27, 0x33, 0xFF}
	colCellA   = color.NRGBA{0x2B, 0x30, 0x3D, 0xFF}
	colCellB   = color.NRGBA{0x33, 0x39, 0x48, 0xFF}
	colBorder  = color.NRGBA{0x4C, 0x58, 0x6E, 0xFF}
	colGold    = color.NRGBA{0xE8, 0xC1, 0x70, 0xFF}
	colLight   = color.NRGBA{0xEC, 0xF0, 0xF6, 0xFF}
	colMuted   = color.NRGBA{0xA2, 0xAE, 0xC2, 0xFF}
	colGuide   = color.NRGBA{0x4D, 0xD0, 0xE1, 0x99}
	colCharBgA = color.NRGBA{0x5B, 0x66, 0x78, 0xFF}
	colCharBgB = color.NRGBA{0x4E, 0x58, 0x69, 0xFF}
)

var proofStyles = []string{
	"bald", "short_spiky", "short", "long_wavy", "curly_messy", "slicked_back", "parted", "ponytail",
}

var proofDirs = []struct {
	name string
	dir  gfx.FacingDir
}{
	{"DOWN", gfx.DirDown},
	{"RIGHT", gfx.DirRight},
	{"UP", gfx.DirUp},
	{"LEFT", gfx.DirLeft},
}

var proofBeards = []string{
	"none", "mustache", "short", "full", "long", "white_beard", "sideburns",
}

var proofHats = []string{
	"wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap", "bishop_mitre", "ranger_hood", "iron_helm",
}

func fillRect(dst *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dst.SetNRGBA(x, y, c)
		}
	}
}

func drawBorder(dst *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	for x := r.Min.X; x < r.Max.X; x++ {
		if image.Pt(x, r.Min.Y).In(dst.Bounds()) {
			dst.SetNRGBA(x, r.Min.Y, c)
		}
		if image.Pt(x, r.Max.Y-1).In(dst.Bounds()) {
			dst.SetNRGBA(x, r.Max.Y-1, c)
		}
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		if image.Pt(r.Min.X, y).In(dst.Bounds()) {
			dst.SetNRGBA(r.Min.X, y, c)
		}
		if image.Pt(r.Max.X-1, y).In(dst.Bounds()) {
			dst.SetNRGBA(r.Max.X-1, y, c)
		}
	}
}

func scaleNearest(src *image.NRGBA, w, h int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	for y := 0; y < h; y++ {
		sy := sb.Min.Y + y*sh/h
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sw/w
			dst.SetNRGBA(x, y, src.NRGBAAt(sx, sy))
		}
	}
	return dst
}

// blitChecker draws src at (dx,dy) at scale s over a checkerboard so alpha edges are visible.
func blitChecker(dst *image.NRGBA, src *image.NRGBA, dx, dy, s int) {
	b := src.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := src.NRGBAAt(x, y)
			if c.A > 0 {
				for j := 0; j < s; j++ {
					for i := 0; i < s; i++ {
						px, py := dx+x*s+i, dy+y*s+j
						if !image.Pt(px, py).In(dst.Bounds()) {
							continue
						}
						if c.A == 255 {
							dst.SetNRGBA(px, py, c)
						} else {
							bg := dst.NRGBAAt(px, py)
							a := int(c.A)
							inv := 255 - a
							dst.SetNRGBA(px, py, color.NRGBA{
								R: uint8((int(c.R)*a + int(bg.R)*inv) / 255),
								G: uint8((int(c.G)*a + int(bg.G)*inv) / 255),
								B: uint8((int(c.B)*a + int(bg.B)*inv) / 255),
								A: 255,
							})
						}
					}
				}
			}
		}
	}
}

func render(spec data.AvatarSpec, facing gfx.FacingDir, action gfx.MotionState, phase int) *image.NRGBA {
	pose := gfx.MotionPose{Action: action, Frame: "idle", Phase: phase, ScaleY: 1, Facing: facing}
	if action == gfx.MotionWalk {
		pose.Frame = "stride0"
	}
	if action == gfx.MotionRun {
		pose.Frame = "run1"
	}
	if spec.Head == "" && spec.HairStyle != "" && spec.HairStyle != "bald" {
		spec.Head = spec.HairStyle
	}
	im, err := gfx.RenderAvatarCPU(spec, pose, 2)
	if err != nil {
		panic(err)
	}
	return im
}

type sheet struct {
	title   string
	cols    []string
	rowLbl  []string
	cells   [][]*image.NRGBA
	cellW   int
	cellH   int
	scale   int
	rowHead int
}

func writeSheet(path string, s sheet) error {
	const (
		pad    = 14
		hdrH   = 54
		colH   = 24
		lblW   = 118
		rowHdr = 20
		guideY = 156 * 2 // foot baseline candidate
		frameW = 64 * 2 * 2
		frameH = 80 * 2 * 2
	)
	_ = guideY
	if s.scale == 0 {
		s.scale = 1
	}
	cellW := s.cellW
	cellH := s.cellH
	if cellW == 0 {
		cellW = 128 * s.scale
	}
	if cellH == 0 {
		cellH = 160 * s.scale
	}
	cellPad := 6
	totalW := pad*2 + lblW + len(s.cols)*(cellW+cellPad)
	totalH := hdrH + colH + 8 + len(s.rowLbl)*(cellH+rowHdr+cellPad) + pad
	dst := image.NewNRGBA(image.Rect(0, 0, totalW, totalH))
	fillRect(dst, dst.Bounds(), colBg)
	fillRect(dst, image.Rect(0, 0, totalW, hdrH), colHeader)
	drawBorder(dst, image.Rect(0, hdrH-1, totalW, hdrH+1), colBorder)
	drawText(dst, s.title, pad, 10, 2, colGold)
	drawText(dst, fmt.Sprintf("%d STYLES/DIRS  SCALE X%d  NEAREST", len(s.rowLbl), s.scale), pad, 34, 1, colMuted)

	cx := pad + lblW
	for i, c := range s.cols {
		x := cx + i*(cellW+cellPad)
		tw := measureTextWidth(c, 1)
		drawText(dst, c, x+(cellW-tw)/2, hdrH+6, 1, colLight)
	}
	ry := hdrH + colH + 8
	for r, rl := range s.rowLbl {
		drawText(dst, rl, pad, ry+8, 1, colGold)
		for c := range s.cols {
			x := cx + c*(cellW+cellPad)
			y := ry + rowHdr
			fillRect(dst, image.Rect(x, y, x+cellW, y+cellH), colCellA)
			if (r+c)%2 == 1 {
				fillRect(dst, image.Rect(x, y, x+cellW, y+cellH), colCellB)
			}
			// checkerboard on lower half? use subtle checker for alpha check
			for by := 0; by < cellH; by += 16 {
				for bx := 0; bx < cellW; bx += 16 {
					if ((bx/16)+(by/16))%2 == 0 {
						fillRect(dst, image.Rect(x+bx, y+by, x+bx+16, y+by+16).Intersect(image.Rect(x, y, x+cellW, y+cellH)), colCharBgA)
					} else {
						fillRect(dst, image.Rect(x+bx, y+by, x+bx+16, y+by+16).Intersect(image.Rect(x, y, x+cellW, y+cellH)), colCharBgB)
					}
				}
			}
			if r < len(s.cells) && c < len(s.cells[r]) && s.cells[r][c] != nil {
				im := s.cells[r][c]
				if s.scale != 1 && im.Bounds().Dx() == 128*s.scale && im.Bounds().Dy() == 160*s.scale {
					blitChecker(dst, im, x, y, 1)
				} else {
					im2 := scaleNearest(im, cellW, cellH)
					blitChecker(dst, im2, x, y, 1)
				}
			}
			drawBorder(dst, image.Rect(x, y, x+cellW, y+cellH), colBorder)
		}
		ry += cellH + rowHdr + cellPad
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, dst)
}

func specFor(body, hair, color, beard, beardColor string) data.AvatarSpec {
	s := data.AvatarSpec{
		BodyType:  body,
		Skin:      "warm",
		HairStyle: hair,
		HairColor: color,
		Beard:     beard,
		Face:      "calm",
	}
	if hair != "" && hair != "bald" {
		s.Head = hair
	}
	if hair == "bald" {
		s.Head = "bald"
	}
	if beardColor != "" {
		s.BeardColor = beardColor
	}
	return s
}

func main() {
	outDir := flag.String("out", "proof/hair-beard-polish", "output directory")
	tag := flag.String("tag", "before", "prefix tag for output files")
	only := flag.String("only", "", "generate only sheets matching comma list: hair4, bodies, colors, beards, beardclose, hats, hatside, game72, closeup")
	diag := flag.Bool("diag", false, "print bald head logical spans and exit")
	flag.Parse()
	if *diag {
		printDiag()
		return
	}
	filter := map[string]bool{}
	if *only != "" {
		cur := ""
		for _, ch := range *only {
			if ch == ',' {
				if cur != "" {
					filter[cur] = true
				}
				cur = ""
			} else {
				cur += string(ch)
			}
		}
		if cur != "" {
			filter[cur] = true
		}
	}
	want := func(k string) bool { return len(filter) == 0 || filter[k] }

	write := func(name string, s sheet) {
		p := filepath.Join(*outDir, *tag+"_"+name+".png")
		if err := writeSheet(p, s); err != nil {
			panic(err)
		}
		fmt.Println("wrote", p)
	}

	if want("hair4") {
		// styles x dirs, full body at 2x
		cols := []string{}
		for _, d := range proofDirs {
			cols = append(cols, d.name)
		}
		rows := [][]*image.NRGBA{}
		for _, st := range proofStyles {
			row := []*image.NRGBA{}
			for _, d := range proofDirs {
				row = append(row, render(specFor("balanced", st, "brown", "", ""), d.dir, gfx.MotionIdle, 0))
			}
			rows = append(rows, row)
		}
		write("01_hair_4dir", sheet{title: "HAIR 4-DIRECTION  BALANCED  BROWN  (BALD INCLUDED)", cols: cols, rowLbl: proofStyles, cells: rows, scale: 2})
	}

	if want("closeup") {
		// head close-up crop (logical x 16..112, y 8..120) at 4x from full body rendered at 2x
		cols := []string{}
		for _, d := range proofDirs {
			cols = append(cols, d.name)
		}
		rows := [][]*image.NRGBA{}
		for _, st := range proofStyles {
			row := []*image.NRGBA{}
			for _, d := range proofDirs {
				full := render(specFor("balanced", st, "brown", "", ""), d.dir, gfx.MotionIdle, 0)
				// full is 128x160 at scale 2? RenderAvatarCPU(spec, pose, 2) returns 64*2=128 x 80*2=160.
				// crop head region: logical x 20..44? Actually 128x160 canvas: head center around (64, ~50px).
				crop := cropAndScale(full, image.Rect(28, 12, 100, 104), 3)
				row = append(row, crop)
			}
			rows = append(rows, row)
		}
		write("07_hair_closeup", sheet{title: "HAIR CLOSEUP  BALANCED  BROWN  (X28-100 Y12-104  X3)", cols: cols, rowLbl: proofStyles, cells: rows, scale: 1, cellW: 72 * 3, cellH: 92 * 3})
	}

	if want("bodies") {
		cols := append([]string{}, proofStyles...)
		rows := [][]*image.NRGBA{}
		rowLabels := []string{}
		for _, body := range gfx.AllBodyTypes {
			row := []*image.NRGBA{}
			for _, st := range proofStyles {
				row = append(row, render(specFor(body, st, "brown", "", ""), gfx.DirDown, gfx.MotionIdle, 0))
			}
			rows = append(rows, row)
			rowLabels = append(rowLabels, body)
		}
		write("02_hair_bodies_down", sheet{title: "HAIR FRONT VIEW  x  4 BODY TYPES  BROWN", cols: cols, rowLbl: rowLabels, cells: rows, scale: 2})
	}

	if want("colors") {
		cols := append([]string{}, proofStyles...)
		rows := [][]*image.NRGBA{}
		colors := []string{"brown", "black", "blonde", "silver", "auburn"}
		for _, c := range colors {
			row := []*image.NRGBA{}
			for _, st := range proofStyles {
				row = append(row, render(specFor("balanced", st, c, "", ""), gfx.DirDown, gfx.MotionIdle, 0))
			}
			rows = append(rows, row)
		}
		write("03_hair_colors", sheet{title: "HAIR COLORS  x  STYLES  FRONT VIEW", cols: cols, rowLbl: colors, cells: rows, scale: 1})
	}

	if want("beards") {
		cols := []string{}
		for _, d := range proofDirs {
			cols = append(cols, d.name)
		}
		rows := [][]*image.NRGBA{}
		for _, b := range proofBeards {
			row := []*image.NRGBA{}
			for _, d := range proofDirs {
				beard := b
				beardCol := "brown"
				if beard == "none" {
					beard = ""
				}
				if b == "white_beard" {
					beardCol = "silver"
				}
				row = append(row, render(specFor("balanced", "bald", "brown", beard, beardCol), d.dir, gfx.MotionIdle, 0))
			}
			rows = append(rows, row)
		}
		write("04_beards_4dir", sheet{title: "BEARDS 4-DIRECTION  BALD HEAD  BROWN  (NONE INCLUDED)", cols: cols, rowLbl: proofBeards, cells: rows, scale: 2})

		// beards with short hair + beard match hair
		rows2 := [][]*image.NRGBA{}
		for _, b := range proofBeards {
			row := []*image.NRGBA{}
			for _, d := range proofDirs {
				beard := b
				bc := "brown"
				if beard == "none" {
					beard = ""
				}
				if b == "white_beard" {
					bc = "silver"
				}
				row = append(row, render(specFor("balanced", "short", "brown", beard, bc), d.dir, gfx.MotionIdle, 0))
			}
			rows2 = append(rows2, row)
		}
		write("04b_beards_with_hair_4dir", sheet{title: "BEARDS 4-DIRECTION  SHORT HAIR  MATCHING COLOR", cols: cols, rowLbl: proofBeards, cells: rows2, scale: 2})
	}

	if want("beardclose") {
		rows := [][]*image.NRGBA{}
		rowLabels := []string{}
		for _, b := range proofBeards {
			row := []*image.NRGBA{}
			for _, d := range proofDirs {
				beard := b
				beardCol := "brown"
				if beard == "none" {
					beard = ""
				}
				if b == "white_beard" {
					beardCol = "silver"
				}
				full := render(specFor("balanced", "bald", "brown", beard, beardCol), d.dir, gfx.MotionIdle, 0)
				row = append(row, cropAndScale(full, image.Rect(28, 12, 100, 104), 3))
			}
			rows = append(rows, row)
			rowLabels = append(rowLabels, b)
		}
		write("09_beard_closeup", sheet{title: "BEARD CLOSEUP  BALD  X28-100 Y12-104 X3", cols: []string{"DOWN", "RIGHT", "UP", "LEFT"}, rowLbl: rowLabels, cells: rows, scale: 1, cellW: 72 * 3, cellH: 92 * 3})
	}

	if want("hats") {
		cols := []string{"DOWN", "RIGHT", "UP", "LEFT", "RIGHT_WALK", "RIGHT_RUN"}
		rows := [][]*image.NRGBA{}
		rowLabels := []string{}
		for _, hat := range proofHats {
			row := []*image.NRGBA{}
			for i, d := range proofDirs {
				s := specFor("balanced", "short_spiky", "auburn", "", "")
				s.Headgear = hat
				s.Head = hat
				_ = i
				row = append(row, render(s, d.dir, gfx.MotionIdle, 0))
			}
			for _, m := range []struct {
				action gfx.MotionState
				phase  int
			}{{gfx.MotionWalk, 250}, {gfx.MotionRun, 250}} {
				s := specFor("balanced", "short_spiky", "auburn", "", "")
				s.Headgear = hat
				s.Head = hat
				row = append(row, render(s, gfx.DirRight, m.action, m.phase))
			}
			rows = append(rows, row)
			rowLabels = append(rowLabels, hat)
		}
		// balding reference under caps (no fringe = compare headgear seat)
		rowBald := []*image.NRGBA{}
		for _, d := range proofDirs {
			s := specFor("balanced", "bald", "auburn", "", "")
			s.Headgear = "wizard_hat"
			s.Head = "wizard_hat"
			rowBald = append(rowBald, render(s, d.dir, gfx.MotionIdle, 0))
		}
		for _, m := range []struct {
			action gfx.MotionState
			phase  int
		}{{gfx.MotionWalk, 250}, {gfx.MotionRun, 250}} {
			s := specFor("balanced", "bald", "auburn", "", "")
			s.Headgear = "wizard_hat"
			s.Head = "wizard_hat"
			rowBald = append(rowBald, render(s, gfx.DirRight, m.action, m.phase))
		}
		rows = append(rows, rowBald)
		rowLabels = append(rowLabels, "wizard+bald")
		write("05_hats_combo", sheet{title: "HEADGEAR + SHORT_SPIKY AUBURN  (6 HEADGEAR + IRON_HELM)", cols: cols, rowLbl: rowLabels, cells: rows, scale: 2})
	}

	if want("hatside") {
		// every hair style under a hat, all dirs (clipping check)
		cols := []string{"DOWN", "RIGHT", "UP", "LEFT", "RIGHT_RUN"}
		rows := [][]*image.NRGBA{}
		rowLabels := []string{}
		for _, hat := range []string{"wizard_hat", "ranger_hood", "scholar_cap"} {
			for _, st := range proofStyles {
				row := []*image.NRGBA{}
				for _, d := range proofDirs {
					s := specFor("balanced", st, "auburn", "", "")
					s.Headgear = hat
					s.Head = hat
					row = append(row, render(s, d.dir, gfx.MotionIdle, 0))
				}
				s := specFor("balanced", st, "auburn", "", "")
				s.Headgear = hat
				s.Head = hat
				row = append(row, render(s, gfx.DirRight, gfx.MotionRun, 250))
				rows = append(rows, row)
				rowLabels = append(rowLabels, hat[:min(5, len(hat))]+" "+st)
			}
		}
		write("06_hat_clip_allstyles", sheet{title: "HAT CLIP x ALL HAIR STYLES (WIZARD / HOOD / SCHOLAR)  BALD INCLUDED", cols: cols, rowLbl: rowLabels, cells: rows, scale: 1})
	}

	if want("game72") {
		// 72px in-game scale strip: 58x72 nearest downscale of 128x160 render
		cols := []string{}
		for _, st := range []string{"bald", "short_spiky", "long_wavy", "curly_messy", "slicked_back", "short", "parted", "ponytail"} {
			cols = append(cols, st)
		}
		rows := [][]*image.NRGBA{}
		rowLabels := []string{}
		dirs2 := []struct {
			name string
			dir  gfx.FacingDir
		}{{"DOWN", gfx.DirDown}, {"RIGHT", gfx.DirRight}, {"UP", gfx.DirUp}}
		for _, d := range dirs2 {
			row := []*image.NRGBA{}
			for _, st := range cols {
				full := render(specFor("balanced", st, "brown", "", ""), d.dir, gfx.MotionIdle, 0)
				// full is 128x160 canonical (64x80 logical *2). 72px display = 58x72.
				row = append(row, scaleNearest(full, 58, 72))
			}
			rows = append(rows, row)
			rowLabels = append(rowLabels, "72PX "+d.name)
		}
		// scale up 2x for inspection but keep native strip too
		write("08_game_72px", sheet{title: "IN-GAME 72PX SCALE STRIP (58X72 NEAREST)  BALD INCLUDED", cols: cols, rowLbl: rowLabels, cells: rows, scale: 2, cellW: 58 * 2, cellH: 72 * 2})
	}
}

func printDiag() {
	{
		pose := gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", ScaleY: 1, Facing: gfx.DirDown}
		spec := gfx.GetSpecForBodyType("balanced")
		face := gfx.RenderFaceLayerCPU("determined", "", "brown", pose, spec)
		minX, minY, maxX, maxY := 999, 999, -1, -1
		for y := 0; y < 160; y++ {
			for x := 0; x < 128; x++ {
				if face.NRGBAAt(x, y).A > 0 {
					if x < minX {
						minX = x
					}
					if y < minY {
						minY = y
					}
					if x > maxX {
						maxX = x
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		fmt.Printf("face determined px bbox: x %d..%d y %d..%d (logical %d..%d, %d..%d)\n", minX, maxX, minY, maxY, minX/2, maxX/2, minY/2, maxY/2)
	}
	for _, d := range []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp} {
		pose := gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", ScaleY: 1, Facing: d}
		spec := gfx.GetSpecForBodyType("balanced")
		base := gfx.BaseMotionImageForBody(pose, spec.BodyType)
		_ = spec
		fmt.Println("=== BALD dir", int(d), "===")
		for oy := -13; oy <= 13; oy++ {
			ly := 26 + oy
			minOX, maxOX := 99, -99
			row := ""
			for ox := -15; ox <= 15; ox++ {
				lx := 32 + ox
				c := base.NRGBAAt(lx*2, ly*2)
				if c.A > 0 {
					if ox < minOX {
						minOX = ox
					}
					if ox > maxOX {
						maxOX = ox
					}
					row += "#"
				} else {
					row += "."
				}
			}
			fmt.Printf("%3d %-31s  [%3d..%3d]\n", oy, row, minOX, maxOX)
		}
	}
}

func cropAndScale(src *image.NRGBA, r image.Rectangle, s int) *image.NRGBA {
	r = r.Intersect(src.Bounds())
	crop := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			crop.SetNRGBA(x-r.Min.X, y-r.Min.Y, src.NRGBAAt(x, y))
		}
	}
	return scaleNearest(crop, crop.Bounds().Dx()*s, crop.Bounds().Dy()*s)
}
