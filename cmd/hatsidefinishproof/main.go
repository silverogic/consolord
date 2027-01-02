// Command hatsidefinishproof renders before/after visual proof for the
// hat-side-finish task: 240px head sheets, 8x/12x zoom sheets (with a BALD NO
// HAT reference row), a 72px in-game-scale strip, and transparent side-only
// old-vs-new sprite comparisons.
//
// Usage:
//
//	go run ./cmd/hatsidefinishproof -out proof/hat-side-finish/before -phase before
//	go run ./cmd/hatsidefinishproof -out proof/hat-side-finish/after  -phase after -before-sprites proof/hat-side-finish/before/sprites
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

var hatCases = []struct {
	id    string
	label string
}{
	{"iron_helm", "IRON HELM"},
	{"ranger_hood", "RANGER HOOD"},
	{"wizard_hat", "WIZARD HAT"},
	{"straw_hat", "STRAW HAT"},
	{"tricorn_hat", "TRICORN HAT"},
	{"scholar_cap", "SCHOLAR CAP"},
}

var (
	crop240 = image.Rect(16, 2, 112, 100) // 96x98 -> 288x294 at 3x
	crop8x  = image.Rect(16, 2, 112, 100) // 96x98 -> 768x784 at 8x
	crop12x = image.Rect(26, 2, 106, 98)  // 80x96 -> 960x1152 at 12x
	sprCrop = image.Rect(6, 0, 118, 88)   // 112x88 side sprite crop
)

func specFor(hat, hair string) data.AvatarSpec {
	return data.AvatarSpec{
		BodyType:   "balanced",
		Skin:       "warm",
		Face:       "calm",
		Expression: "calm",
		HairStyle:  hair,
		HairColor:  "brown",
		Head:       hat,
		Headgear:   hat,
	}
}

func idlePose(dir gfx.FacingDir) gfx.MotionPose {
	return gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
}
func walkPose(dir gfx.FacingDir) gfx.MotionPose {
	return gfx.MotionPose{Action: gfx.MotionWalk, Frame: "walk1", Phase: 250, Facing: dir, ScaleY: 1}
}
func runPose(dir gfx.FacingDir) gfx.MotionPose {
	return gfx.MotionPose{Action: gfx.MotionRun, Frame: "run1", Phase: 250, Facing: dir, ScaleY: 1}
}

func render(spec data.AvatarSpec, pose gfx.MotionPose) *image.NRGBA {
	im, err := gfx.RenderAvatarCPU(spec, pose, 2)
	if err != nil {
		log.Fatalf("render: %v", err)
	}
	return im
}

func rowLabels() []string {
	rows := make([]string, 0, len(hatCases)+1)
	for _, h := range hatCases {
		rows = append(rows, h.label)
	}
	return append(rows, "BALD NO HAT")
}

func cellFor(row int, hair string, poseFunc func(gfx.FacingDir) gfx.MotionPose) *image.NRGBA {
	if row == len(hatCases) {
		return render(specFor("", "bald"), poseFunc(gfx.DirRight))
	}
	return render(specFor(hatCases[row].id, hair), poseFunc(gfx.DirRight))
}

func main() {
	outDir := flag.String("out", "proof/hat-side-finish/after", "output directory")
	phase := flag.String("phase", "after", "phase prefix (before/after)")
	beforeSprites := flag.String("before-sprites", "", "old side sprites dir for transparent comparison")
	saveSprites := flag.Bool("save-sprites", true, "copy generated side sprites into <out>/sprites")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	wrote := []string{}
	must := func(p string, err error) {
		if err != nil {
			log.Fatal(err)
		}
		wrote = append(wrote, p)
	}

	// 240px sheets.
	must(writeFrontVsSide(*outDir, *phase))
	must(writeSideStates240(*outDir, *phase))
	// 8x side idle/walk/run.
	must(writeSideStates8x(*outDir, *phase, "short_spiky", "hair"))
	must(writeSideStates8x(*outDir, *phase, "bald", "bald"))
	// 12x per-hat front/side zoom (hair + bald).
	zoomDir := filepath.Join(*outDir, "zoom12x")
	if err := os.MkdirAll(zoomDir, 0o755); err != nil {
		log.Fatal(err)
	}
	for i, hc := range hatCases {
		must(writeZoom12x(filepath.Join(zoomDir, hc.id+".png"), *phase+" 12X "+hc.label, i))
	}
	must(writeZoom12xBald(filepath.Join(zoomDir, "bald_no_hat.png"), *phase+" 12X BALD NO HAT"))
	// 72px in-game-scale strip (actual size + 3x magnified for inspection).
	must(writeStrip72(*outDir, *phase))
	// Side-only sprite comparison.
	newSprites := map[string]*image.NRGBA{}
	if *saveSprites || *beforeSprites != "" {
		spritesDir := filepath.Join(*outDir, "sprites")
		if err := os.MkdirAll(spritesDir, 0o755); err != nil {
			log.Fatal(err)
		}
		tmp := filepath.Join(os.TempDir(), "hatsidefinishproof-sprites")
		if err := os.RemoveAll(tmp); err != nil {
			log.Fatal(err)
		}
		if _, err := gfx.WriteHeadgearSideAssets(tmp); err != nil {
			log.Fatal(err)
		}
		for _, hc := range hatCases {
			im, err := loadPNG(filepath.Join(tmp, hc.id+"_side.png"))
			if err != nil {
				log.Fatal(err)
			}
			newSprites[hc.id] = im
			if *saveSprites {
				raw, err := os.ReadFile(filepath.Join(tmp, hc.id+"_side.png"))
				if err != nil {
					log.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(spritesDir, hc.id+"_side.png"), raw, 0o644); err != nil {
					log.Fatal(err)
				}
			}
		}
	}
	if *beforeSprites != "" {
		must(writeSideCompare(*outDir, *phase, *beforeSprites, newSprites))
	}

	for _, p := range wrote {
		fmt.Println("wrote", p)
	}
}

func writeFrontVsSide(outDir, phase string) (string, error) {
	dirs := []gfx.FacingDir{gfx.DirDown, gfx.DirRight}
	cols := []string{"FRONT HAIR", "SIDE HAIR", "FRONT BALD", "SIDE BALD"}
	return writeSheet(filepath.Join(outDir, phase+"_front_vs_side_240.png"),
		phase+" FRONT VS SIDE PROFILE - 240PX (HAIR + BALD)",
		cols, rowLabels(), crop240, 3,
		func(row, col int) *image.NRGBA {
			hair := "short_spiky"
			if col >= 2 {
				hair = "bald"
			}
			dir := dirs[col%2]
			if row == len(hatCases) {
				return render(specFor("", "bald"), idlePose(dir))
			}
			return render(specFor(hatCases[row].id, hair), idlePose(dir))
		})
}

func writeSideStates240(outDir, phase string) (string, error) {
	cols := []string{"IDLE HAIR", "WALK HAIR", "RUN HAIR", "IDLE BALD", "WALK BALD", "RUN BALD"}
	return writeSheet(filepath.Join(outDir, phase+"_side_states_240.png"),
		phase+" SIDE VIEW IDLE / WALK / RUN - 240PX (HAIR + BALD)",
		cols, rowLabels(), crop240, 3,
		func(row, col int) *image.NRGBA {
			hair := "short_spiky"
			if col >= 3 {
				hair = "bald"
			}
			poseFunc := idlePose
			switch col % 3 {
			case 1:
				poseFunc = walkPose
			case 2:
				poseFunc = runPose
			}
			return cellFor(row, hair, poseFunc)
		})
}

func writeSideStates8x(outDir, phase, hair, suffix string) (string, error) {
	cols := []string{"IDLE", "WALK", "RUN"}
	return writeSheet(filepath.Join(outDir, phase+"_side_8x_"+suffix+".png"),
		phase+" SIDE VIEW IDLE / WALK / RUN - 8X ZOOM ("+strings.ToUpper(suffix)+")",
		cols, rowLabels(), crop8x, 8,
		func(row, col int) *image.NRGBA {
			poseFunc := []func(gfx.FacingDir) gfx.MotionPose{idlePose, walkPose, runPose}[col]
			return cellFor(row, hair, poseFunc)
		})
}

func writeZoom12x(path, title string, row int) (string, error) {
	cols := []string{"FRONT BALD", "SIDE BALD", "FRONT HAIR", "SIDE HAIR"}
	hc := hatCases[row]
	// Compact 2x2 layout: top row bald, bottom row hair.
	cellW, cellH := crop12x.Dx()*12, crop12x.Dy()*12
	const pad, labelH, header, labelW = 8, 20, 34, 130
	W := pad + labelW + 2*(cellW+pad) + pad
	H := pad + header + 2*(cellH+labelH+pad) + pad
	dst := image.NewNRGBA(image.Rect(0, 0, W, H))
	fill(dst, dst.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
	drawText(dst, title, pad, pad, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
	for r := 0; r < 2; r++ {
		y := pad + header + r*(cellH+labelH+pad)
		rowLab := "BALD"
		hair := "bald"
		if r == 1 {
			rowLab = "HAIR"
			hair = "short_spiky"
		}
		fill(dst, image.Rect(pad, y, pad+labelW-8, y+cellH), color.NRGBA{0x25, 0x20, 0x2c, 0xff})
		drawText(dst, rowLab, pad+8, y+cellH/2-10, 2, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
		for c := 0; c < 2; c++ {
			x := pad + labelW + c*(cellW+pad)
			dir := gfx.DirDown
			lab := cols[r*2+c]
			if c == 1 {
				dir = gfx.DirRight
			}
			fill(dst, image.Rect(x, pad+header-16, x+cellW, pad+header-2), color.NRGBA{0x33, 0x2c, 0x3d, 0xff})
			drawText(dst, lab, x+4, pad+header-13, 1, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
			checker(dst, image.Rect(x, y, x+cellW, y+cellH), 16)
			im := render(specFor(hc.id, hair), idlePose(dir))
			blitScaled(dst, im, x, y, 12, crop12x)
			drawBorder(dst, image.Rect(x, y, x+cellW, y+cellH), color.NRGBA{0x55, 0x4a, 0x66, 0xff})
		}
	}
	return savePNG(path, dst)
}

func writeZoom12xBald(path, title string) (string, error) {
	cols := []string{"FRONT BALD", "SIDE BALD"}
	return writeSheet(path, title, cols, []string{"BALD NO HAT"}, crop12x, 12,
		func(row, col int) *image.NRGBA {
			dir := gfx.DirDown
			if col == 1 {
				dir = gfx.DirRight
			}
			return render(specFor("", "bald"), idlePose(dir))
		})
}

func writeStrip72(outDir, phase string) (string, error) {
	// In-game display height is 72px (128x160 source -> 58x72 destination, nearest).
	const dstW, dstH = 58, 72
	cols := []string{"FRONT HAIR", "SIDE HAIR", "FRONT BALD", "SIDE BALD", "SIDE RUN BALD"}
	rows := rowLabels()
	const pad, labelH, header, labelW = 6, 18, 30, 118
	cellW, cellH := dstW, dstH
	W := pad + labelW + len(cols)*(cellW+pad) + pad
	H := pad + header + len(rows)*(cellH+labelH+pad) + pad
	hard := ""
	for _, mag := range []int{1, 3} {
		if mag == 3 {
			cellW, cellH = dstW*3, dstH*3
			W = pad + labelW + len(cols)*(cellW+pad) + pad
			H = pad + header + len(rows)*(cellH+labelH+pad) + pad
		}
		dst := image.NewNRGBA(image.Rect(0, 0, W, H))
		fill(dst, dst.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
		name := "72PX IN-GAME STRIP (58x72 NEAREST, ACTUAL SIZE)"
		if mag == 3 {
			name = "72PX IN-GAME STRIP (58x72 NEAREST, 3X MAGNIFIED)"
		}
		drawText(dst, phase+" "+name, pad, pad, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
		for c, lab := range cols {
			x := pad + labelW + c*(cellW+pad)
			fill(dst, image.Rect(x, pad+header-15, x+cellW, pad+header-2), color.NRGBA{0x33, 0x2c, 0x3d, 0xff})
			drawText(dst, lab, x+3, pad+header-12, 1, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
		}
		for r, lab := range rows {
			y := pad + header + r*(cellH+labelH+pad)
			fill(dst, image.Rect(pad, y, pad+labelW-6, y+cellH), color.NRGBA{0x25, 0x20, 0x2c, 0xff})
			drawText(dst, lab, pad+5, y+cellH/2-6, 1, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
			for c := 0; c < len(cols); c++ {
				x := pad + labelW + c*(cellW+pad)
				checker(dst, image.Rect(x, y, x+cellW, y+cellH), 8*mag)
				var full *image.NRGBA
				if r == len(hatCases) {
					dir := gfx.DirDown
					if c%2 == 1 {
						dir = gfx.DirRight
					}
					full = render(specFor("", "bald"), idlePose(dir))
				} else {
					hair := "short_spiky"
					if c >= 2 {
						hair = "bald"
					}
					dir := gfx.DirDown
					pose := idlePose(gfx.DirDown)
					switch c {
					case 1:
						dir = gfx.DirRight
						pose = idlePose(dir)
					case 2:
						pose = idlePose(gfx.DirDown)
					case 3:
						dir = gfx.DirRight
						pose = idlePose(dir)
					case 4:
						dir = gfx.DirRight
						pose = runPose(dir)
					}
					full = render(specFor(hatCases[r].id, hair), pose)
				}
				small := downscaleNearest(full, dstW, dstH)
				blitScaled(dst, small, x, y, mag, image.Rect(0, 0, dstW, dstH))
				drawBorder(dst, image.Rect(x, y, x+cellW, y+cellH), color.NRGBA{0x55, 0x4a, 0x66, 0xff})
			}
		}
		suffix := "_72px.png"
		if mag == 3 {
			suffix = "_72px_x3.png"
		}
		if _, err := savePNG(filepath.Join(outDir, phase+"_strip"+suffix), dst); err != nil {
			return "", err
		}
		if mag == 1 {
			hard = filepath.Join(outDir, phase+"_strip_72px.png")
		}
	}
	return hard, nil
}

func downscaleNearest(src *image.NRGBA, w, h int) *image.NRGBA {
	sb := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		sy := sb.Min.Y + y*sb.Dy()/h
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sb.Dx()/w
			dst.SetNRGBA(x, y, src.NRGBAAt(sx, sy))
		}
	}
	return dst
}

func writeSideCompare(outDir, phase, beforeDir string, newSprites map[string]*image.NRGBA) (string, error) {
	cmpDir := filepath.Join(outDir, "side_only_compare")
	if err := os.MkdirAll(cmpDir, 0o755); err != nil {
		return "", err
	}
	oldSprites := map[string]*image.NRGBA{}
	for _, hc := range hatCases {
		p := filepath.Join(beforeDir, hc.id+"_side.png")
		im, err := loadPNG(p)
		if err == nil {
			oldSprites[hc.id] = im
		}
	}
	if len(oldSprites) == 0 {
		return "", nil
	}
	crop := sprCrop
	const sc = 5
	for _, hc := range hatCases {
		oldIm := oldSprites[hc.id]
		newIm := newSprites[hc.id]
		if oldIm == nil || newIm == nil {
			continue
		}
		cw, ch := crop.Dx()*sc, crop.Dy()*sc
		gap := 24
		dst := image.NewNRGBA(image.Rect(0, 0, cw*2+gap, ch))
		blitScaledClip(dst, oldIm, 0, 0, sc, crop, false)
		blitScaledClip(dst, newIm, cw+gap, 0, sc, crop, false)
		if err := savePNGFile(filepath.Join(cmpDir, hc.id+"_old_new.png"), dst); err != nil {
			return "", err
		}
	}
	// Labeled checkerboard overview.
	cw, ch := crop.Dx()*sc, crop.Dy()*sc
	const pad, labelH, header, labelW = 8, 20, 34, 150
	W := pad + labelW + 2*(cw+pad) + pad
	H := pad + header + len(hatCases)*(ch+labelH+pad) + pad
	ov := image.NewNRGBA(image.Rect(0, 0, W, H))
	fill(ov, ov.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
	drawText(ov, phase+" SIDE-ONLY SPRITES - OLD (MAIN) VS NEW (5X)", pad, pad, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
	for c, lab := range []string{"OLD (MAIN)", "NEW"} {
		x := pad + labelW + c*(cw+pad)
		fill(ov, image.Rect(x, pad+header-16, x+cw, pad+header-2), color.NRGBA{0x33, 0x2c, 0x3d, 0xff})
		drawText(ov, lab, x+4, pad+header-13, 1, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
	}
	for r, hc := range hatCases {
		y := pad + header + r*(ch+labelH+pad)
		fill(ov, image.Rect(pad, y, pad+labelW-8, y+ch), color.NRGBA{0x25, 0x20, 0x2c, 0xff})
		drawText(ov, hc.label, pad+6, y+ch/2-7, 2, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
		for c, im := range []*image.NRGBA{oldSprites[hc.id], newSprites[hc.id]} {
			x := pad + labelW + c*(cw+pad)
			checker(ov, image.Rect(x, y, x+cw, y+ch), 12)
			blitScaledClip(ov, im, x, y, sc, crop, true)
			drawBorder(ov, image.Rect(x, y, x+cw, y+ch), color.NRGBA{0x55, 0x4a, 0x66, 0xff})
		}
	}
	return savePNG(filepath.Join(outDir, phase+"_side_only_compare.png"), ov)
}

// --- sheet layout helpers ---

func writeSheet(path, title string, colLabels, rowLabels []string, crop image.Rectangle, scale int, renderCell func(row, col int) *image.NRGBA) (string, error) {
	cols, rows := len(colLabels), len(rowLabels)
	cw, ch := crop.Dx()*scale, crop.Dy()*scale
	const labelH = 22
	const pad = 8
	const labelW = 150
	const header = 34
	W := pad + labelW + cols*(cw+pad) + pad
	H := pad + header + rows*(ch+labelH+pad) + pad
	dst := image.NewNRGBA(image.Rect(0, 0, W, H))
	fill(dst, dst.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
	drawText(dst, title, pad, pad, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
	for c, lab := range colLabels {
		x := pad + labelW + c*(cw+pad)
		fill(dst, image.Rect(x, pad+header-16, x+cw, pad+header-2), color.NRGBA{0x33, 0x2c, 0x3d, 0xff})
		drawText(dst, lab, x+4, pad+header-13, 1, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
	}
	for r, lab := range rowLabels {
		y := pad + header + r*(ch+labelH+pad)
		fill(dst, image.Rect(pad, y, pad+labelW-8, y+ch), color.NRGBA{0x25, 0x20, 0x2c, 0xff})
		drawText(dst, lab, pad+6, y+ch/2-7, 2, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
		for c := range colLabels {
			x := pad + labelW + c*(cw+pad)
			checker(dst, image.Rect(x, y, x+cw, y+ch), 16)
			if im := renderCell(r, c); im != nil {
				blitScaled(dst, im, x, y, scale, crop)
			}
			drawBorder(dst, image.Rect(x, y, x+cw, y+ch), color.NRGBA{0x55, 0x4a, 0x66, 0xff})
		}
	}
	return savePNG(path, dst)
}

func blitScaled(dst *image.NRGBA, src *image.NRGBA, dx, dy, scale int, crop image.Rectangle) {
	blitScaledClip(dst, src, dx, dy, scale, crop, true)
}

// blitScaledClip draws crop of src at integer scale. opaqueBg=false preserves
// the destination's alpha for transparent pixels (for transparent comparison sheets).
func blitScaledClip(dst *image.NRGBA, src *image.NRGBA, dx, dy, scale int, crop image.Rectangle, blend bool) {
	b := src.Bounds()
	for y := 0; y < crop.Dy(); y++ {
		for x := 0; x < crop.Dx(); x++ {
			sx, sy := crop.Min.X+x, crop.Min.Y+y
			if sx < b.Min.X || sy < b.Min.Y || sx >= b.Max.X || sy >= b.Max.Y {
				continue
			}
			c := src.NRGBAAt(sx, sy)
			if c.A == 0 {
				continue
			}
			for yy := 0; yy < scale; yy++ {
				for xx := 0; xx < scale; xx++ {
					px, py := dx+x*scale+xx, dy+y*scale+yy
					if !image.Pt(px, py).In(dst.Bounds()) {
						continue
					}
					if c.A == 255 || !blend {
						dst.SetNRGBA(px, py, c)
					} else {
						d := dst.NRGBAAt(px, py)
						a := int(c.A)
						inv := 255 - a
						dst.SetNRGBA(px, py, color.NRGBA{
							R: uint8((int(c.R)*a + int(d.R)*inv) / 255),
							G: uint8((int(c.G)*a + int(d.G)*inv) / 255),
							B: uint8((int(c.B)*a + int(d.B)*inv) / 255),
							A: uint8(min(255, a+int(d.A)*inv/255)),
						})
					}
				}
			}
		}
	}
}

func loadPNG(path string) (*image.NRGBA, error) {
	f, err := os.Open(path)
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
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.Set(x, y, im.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out, nil
}

func mustLoad(path string) *image.NRGBA {
	im, err := loadPNG(path)
	if err != nil {
		log.Fatal(err)
	}
	return im
}

func checker(dst *image.NRGBA, r image.Rectangle, tile int) {
	a := color.NRGBA{0x4a, 0x44, 0x56, 0xff}
	b := color.NRGBA{0x59, 0x52, 0x66, 0xff}
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if ((x-r.Min.X)/tile+(y-r.Min.Y)/tile)%2 == 0 {
				dst.SetNRGBA(x, y, a)
			} else {
				dst.SetNRGBA(x, y, b)
			}
		}
	}
}

func drawBorder(dst *image.NRGBA, r image.Rectangle, col color.NRGBA) {
	for x := r.Min.X; x < r.Max.X; x++ {
		dst.SetNRGBA(x, r.Min.Y, col)
		dst.SetNRGBA(x, r.Max.Y-1, col)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		dst.SetNRGBA(r.Min.X, y, col)
		dst.SetNRGBA(r.Max.X-1, y, col)
	}
}

func fill(dst *image.NRGBA, r image.Rectangle, col color.NRGBA) {
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dst.SetNRGBA(x, y, col)
		}
	}
}

func savePNG(path string, img image.Image) (string, error) {
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		return "", err
	}
	return path, nil
}

func savePNGFile(path string, img image.Image) error {
	_, err := savePNG(path, img)
	return err
}

// --- minimal 5x7 bitmap font ---

var glyphs = map[rune][7]uint8{
	' ': {0, 0, 0, 0, 0, 0, 0},
	'(': {0x02, 0x04, 0x08, 0x08, 0x08, 0x04, 0x02},
	')': {0x08, 0x04, 0x02, 0x02, 0x02, 0x04, 0x08},
	'+': {0x00, 0x04, 0x04, 0x1F, 0x04, 0x04, 0x00},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00},
	'=': {0x00, 0x00, 0x1F, 0x00, 0x1F, 0x00, 0x00},
	':': {0x00, 0x06, 0x06, 0x00, 0x06, 0x06, 0x00},
	',': {0x00, 0x00, 0x00, 0x00, 0x06, 0x06, 0x08},
	'/': {0x01, 0x02, 0x02, 0x04, 0x08, 0x08, 0x10},
	'.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x06, 0x06},
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x06, 0x08, 0x10, 0x1F},
	'3': {0x1F, 0x02, 0x04, 0x06, 0x01, 0x11, 0x0E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'A': {0x0E, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'B': {0x1E, 0x11, 0x11, 0x1E, 0x11, 0x11, 0x1E},
	'C': {0x0E, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0E},
	'D': {0x1C, 0x12, 0x11, 0x11, 0x11, 0x12, 0x1C},
	'E': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x1F},
	'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'G': {0x0E, 0x11, 0x10, 0x17, 0x11, 0x11, 0x0F},
	'H': {0x11, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'I': {0x0E, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'J': {0x07, 0x02, 0x02, 0x02, 0x12, 0x12, 0x0C},
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11},
	'L': {0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x1F},
	'M': {0x11, 0x1B, 0x15, 0x15, 0x11, 0x11, 0x11},
	'N': {0x11, 0x19, 0x15, 0x13, 0x11, 0x11, 0x11},
	'O': {0x0E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'P': {0x1E, 0x11, 0x11, 0x1E, 0x10, 0x10, 0x10},
	'Q': {0x0E, 0x11, 0x11, 0x11, 0x15, 0x12, 0x0D},
	'R': {0x1E, 0x11, 0x11, 0x1E, 0x14, 0x12, 0x11},
	'S': {0x0F, 0x10, 0x10, 0x0E, 0x01, 0x01, 0x1E},
	'T': {0x1F, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'U': {0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0A, 0x04},
	'W': {0x11, 0x11, 0x11, 0x15, 0x15, 0x1B, 0x11},
	'X': {0x11, 0x11, 0x0A, 0x04, 0x0A, 0x11, 0x11},
	'Y': {0x11, 0x11, 0x0A, 0x04, 0x04, 0x04, 0x04},
	'Z': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x10, 0x1F},
}

func drawText(dst *image.NRGBA, text string, x, y, scale int, col color.NRGBA) {
	if scale < 1 {
		scale = 1
	}
	cx := x
	for _, r := range strings.ToUpper(text) {
		g, ok := glyphs[r]
		if !ok {
			g = glyphs[' ']
		}
		for row := 0; row < 7; row++ {
			bits := g[row]
			for bit := 0; bit < 5; bit++ {
				if bits&(1<<(4-bit)) != 0 {
					for dy := 0; dy < scale; dy++ {
						for dx := 0; dx < scale; dx++ {
							px, py := cx+bit*scale+dx, y+row*scale+dy
							if image.Pt(px, py).In(dst.Bounds()) {
								dst.SetNRGBA(px, py, col)
							}
						}
					}
				}
			}
		}
		cx += 6 * scale
	}
}
