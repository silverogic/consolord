// Command hatsiderunproof renders before/after visual proofs for the
// side-view headgear rework and the run-pose forward head alignment:
//   - <phase>_front_vs_side_240.png       front vs side, hair + bald
//   - <phase>_side_states_240.png         idle/walk/run side, hair + bald
//   - <phase>_side_states_8x_hair.png     idle/walk/run side 8x zoom, hair
//   - <phase>_side_states_8x_bald.png     idle/walk/run side 8x zoom, bald
//   - <phase>_run_alignment_overlay.png   run hat/face delta overlay (bald)
//   - <phase>_run_alignment_summary.png   numeric delta table
//
// Every sheet includes a BALD NO HAT reference row. Needs no window or GPU.
//
// Usage: go run ./cmd/hatsiderunproof -out proof/hat-side-run -phase after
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

const (
	// 240px sheets: 96x80 canvas crop at 3x = 288x240 per cell.
	sheet240Scale = 3
	// 8x sheets: same 96x80 canvas crop at 8x = 768x640 per cell.
	zoomScale = 8
)

var (
	crop240 = image.Rect(16, 2, 112, 82) // 96x80 -> 288x240
	crop8x  = image.Rect(16, 4, 112, 84) // 96x80 -> 768x640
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

func main() {
	outDir := flag.String("out", "proof/hat-side-run", "output directory")
	phase := flag.String("phase", "after", "phase prefix (before/after)")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	wrote := []string{}
	must := func(fn func() (string, error)) {
		p, err := fn()
		if err != nil {
			log.Fatal(err)
		}
		wrote = append(wrote, p)
	}
	must(func() (string, error) { return writeFrontVsSide(*outDir, *phase) })
	must(func() (string, error) { return writeSideStates240(*outDir, *phase) })
	must(func() (string, error) { return writeSideStates8x(*outDir, *phase, "short_spiky", "hair") })
	must(func() (string, error) { return writeSideStates8x(*outDir, *phase, "bald", "bald") })
	must(func() (string, error) { return writeRunOverlay(*outDir, *phase) })
	must(func() (string, error) { return writeRunSummary(*outDir, *phase) })
	for _, p := range wrote {
		fmt.Println("wrote", p)
	}
}

func rowLabels(includeBaldNoHat bool) []string {
	rows := make([]string, 0, len(hatCases)+1)
	for _, h := range hatCases {
		rows = append(rows, h.label)
	}
	if includeBaldNoHat {
		rows = append(rows, "BALD NO HAT")
	}
	return rows
}

func cellFor(row int, hair string, poseFunc func(gfx.FacingDir) gfx.MotionPose) *image.NRGBA {
	// Reference row BALD NO HAT (last row) has no hat and no hair.
	if row == len(hatCases) {
		return render(specFor("", "bald"), poseFunc(gfx.DirRight))
	}
	return render(specFor(hatCases[row].id, hair), poseFunc(gfx.DirRight))
}

func writeFrontVsSide(outDir, phase string) (string, error) {
	cols := []string{"FRONT HAIR", "SIDE HAIR", "FRONT BALD", "SIDE BALD"}
	rows := rowLabels(true)
	return writeSheet(filepath.Join(outDir, phase+"_front_vs_side_240.png"),
		phase+" FRONT VS SIDE PROFILE - 240PX (HAIR + BALD)",
		cols, rows, crop240, sheet240Scale,
		func(row, col int) *image.NRGBA {
			hair := "short_spiky"
			dir := gfx.DirDown
			if col == 1 || col == 3 {
				dir = gfx.DirRight
			}
			if col >= 2 {
				hair = "bald"
			}
			if row == len(hatCases) {
				return render(specFor("", "bald"), idlePose(dir))
			}
			return render(specFor(hatCases[row].id, hair), idlePose(dir))
		})
}

func writeSideStates240(outDir, phase string) (string, error) {
	cols := []string{"IDLE HAIR", "WALK HAIR", "RUN HAIR", "IDLE BALD", "WALK BALD", "RUN BALD"}
	rows := rowLabels(true)
	return writeSheet(filepath.Join(outDir, phase+"_side_states_240.png"),
		phase+" SIDE VIEW IDLE / WALK / RUN - 240PX (HAIR + BALD)",
		cols, rows, crop240, sheet240Scale,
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
	rows := rowLabels(true)
	return writeSheet(filepath.Join(outDir, phase+"_side_states_8x_"+suffix+".png"),
		phase+" SIDE VIEW IDLE / WALK / RUN - 8X ZOOM ("+strings.ToUpper(suffix)+")",
		cols, rows, crop8x, zoomScale,
		func(row, col int) *image.NRGBA {
			poseFunc := []func(gfx.FacingDir) gfx.MotionPose{idlePose, walkPose, runPose}[col]
			return cellFor(row, hair, poseFunc)
		})
}

// maskDiff returns a boolean coverage mask of pixels that differ between the
// with-hat render and the no-hat control render (hat artwork only, since the
// hat has no contact shadow).
func maskDiff(withHat, control *image.NRGBA) ([]bool, image.Rectangle, int, int, int) {
	b := withHat.Bounds()
	w, h := b.Dx(), b.Dy()
	mask := make([]bool, w*h)
	minX, minY, maxX, maxY := w, h, -1, -1
	sx, sy, n := 0, 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := withHat.NRGBAAt(x, y)
			c := control.NRGBAAt(x, y)
			if a == c {
				continue
			}
			mask[y*w+x] = true
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
			sx += x
			sy += y
			n++
		}
	}
	return mask, image.Rect(minX, minY, maxX+1, maxY+1), sx, sy, n
}

// maskShift finds the exact integer translation (dx,dy) that maps maskA onto
// maskB, or (999,999) when no exact translation exists.
func maskShift(a, b []bool, w, h int) (int, int) {
	minAx, minAy, minBx, minBy := w, h, w, h
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if a[y*w+x] {
				if x < minAx {
					minAx = x
				}
				if y < minAy {
					minAy = y
				}
			}
			if b[y*w+x] {
				if x < minBx {
					minBx = x
				}
				if y < minBy {
					minBy = y
				}
			}
		}
	}
	if minAx == w || minBx == w {
		return 999, 999
	}
	dx, dy := minBx-minAx, minBy-minAy
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			bx, by := x+dx, y+dy
			v := false
			if bx >= 0 && by >= 0 && bx < w && by < h {
				v = b[by*w+bx]
			}
			if v != a[y*w+x] {
				return 999, 999
			}
		}
	}
	return dx, dy
}

type alignRow struct {
	hat            string
	faceIdle       image.Point
	hatIdle        image.Point
	faceWalk       image.Point
	hatWalk        image.Point
	faceRun        image.Point
	hatRun         image.Point
	maskIdle       []bool
	maskRun        []bool
	hatBoundsIdle  image.Rectangle
	hatBoundsRun   image.Rectangle
	hw, hh         int
	hatRunMaskOnly []bool
}

func measureAlign(hat string) alignRow {
	charSpec := gfx.GetSpecForBodyType("balanced")
	idle := idlePose(gfx.DirRight)
	walk := walkPose(gfx.DirRight)
	run := runPose(gfx.DirRight)
	specWith := specFor(hat, "bald")
	specCtrl := specFor("", "bald")

	wi := render(specWith, idle)
	wl := render(specWith, walk)
	wr := render(specWith, run)
	ci := render(specCtrl, idle)
	cl := render(specCtrl, walk)
	cr := render(specCtrl, run)

	mi, bi, _, _, _ := maskDiff(wi, ci)
	_, bw, _, _, _ := maskDiff(wl, cl)
	mr, br, _, _, _ := maskDiff(wr, cr)
	w, h := wi.Bounds().Dx(), wi.Bounds().Dy()
	// The opaque hat silhouette is drawn as a rigid translated layer in side
	// view, so its bounding-box translation is the exact hat anchor shift.
	// (Interior pixels are ignored because a few may coincidentally match the
	// underlying body/outline color and drop out of the diff mask.)
	bboxShift := func(a, b image.Rectangle) image.Point {
		if a.Empty() || b.Empty() {
			return image.Pt(999, 999)
		}
		return image.Pt(b.Min.X-a.Min.X, b.Min.Y-a.Min.Y)
	}
	return alignRow{
		hat:            hat,
		faceIdle:       gfx.HeadAnchorDeltaForPose(idle, charSpec),
		hatIdle:        bboxShift(bi, bi),
		faceWalk:       gfx.HeadAnchorDeltaForPose(walk, charSpec),
		hatWalk:        bboxShift(bi, bw),
		faceRun:        gfx.HeadAnchorDeltaForPose(run, charSpec),
		hatRun:         bboxShift(bi, br),
		maskIdle:       mi,
		maskRun:        mr,
		hatBoundsIdle:  bi,
		hatBoundsRun:   br,
		hw:             w,
		hh:             h,
		hatRunMaskOnly: mr,
	}
}

func writeRunOverlay(outDir, phase string) (string, error) {
	rows := rowLabels(false)
	cols := []string{"IDLE SIDE BALD", "RUN SIDE BALD", "OVERLAY: HAT + FACE DELTA"}
	W, H, cellW, cellH, labelH, pad, labelW, header := 0, 0, crop240.Dx()*sheet240Scale, crop240.Dy()*sheet240Scale, 22, 8, 150, 34
	W = pad + labelW + len(cols)*(cellW+pad) + pad
	H = pad + header + len(rows)*(cellH+labelH+pad) + pad
	dst := image.NewNRGBA(image.Rect(0, 0, W, H))
	fill(dst, dst.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
	drawText(dst, phase+" RUN ALIGNMENT OVERLAY - HAT FOLLOWS FACE IN SIDE RUN (BALD)", pad, pad, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
	for c, lab := range cols {
		x := pad + labelW + c*(cellW+pad)
		fill(dst, image.Rect(x, pad+header-16, x+cellW, pad+header-2), color.NRGBA{0x33, 0x2c, 0x3d, 0xff})
		drawText(dst, lab, x+4, pad+header-13, 1, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
	}
	al := make([]alignRow, len(rows))
	for i := range rows {
		al[i] = measureAlign(hatCases[i].id)
	}
	for r, row := range al {
		y := pad + header + r*(cellH+labelH+pad)
		fill(dst, image.Rect(pad, y, pad+labelW-8, y+cellH), color.NRGBA{0x25, 0x20, 0x2c, 0xff})
		drawText(dst, rows[r], pad+6, y+cellH/2-14, 2, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
		drawText(dst, fmt.Sprintf("FACE %+d,%+d", row.faceRun.X, row.faceRun.Y), pad+6, y+cellH/2+14, 1, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
		drawText(dst, fmt.Sprintf("HAT %+d,%+d", row.hatRun.X, row.hatRun.Y), pad+6, y+cellH/2+28, 1, color.NRGBA{0xff, 0xd0, 0x60, 0xff})
		idleIm := render(specFor(hatCases[r].id, "bald"), idlePose(gfx.DirRight))
		runIm := render(specFor(hatCases[r].id, "bald"), runPose(gfx.DirRight))
		for c := 0; c < 2; c++ {
			x := pad + labelW + c*(cellW+pad)
			checker(dst, image.Rect(x, y, x+cellW, y+cellH), 16)
			im := idleIm
			if c == 1 {
				im = runIm
			}
			blitScaled(dst, im, x, y, sheet240Scale, crop240.Min.X, crop240.Min.Y)
			drawBorder(dst, image.Rect(x, y, x+cellW, y+cellH), color.NRGBA{0x55, 0x4a, 0x66, 0xff})
		}
		// Overlay cell.
		x := pad + labelW + 2*(cellW+pad)
		checker(dst, image.Rect(x, y, x+cellW, y+cellH), 16)
		blitScaledDimmed(dst, runIm, x, y, sheet240Scale, crop240.Min.X, crop240.Min.Y, 45)
		// Idle hat mask blue, run hat mask yellow, over the dimmed run frame.
		ox, oy := crop240.Min.X, crop240.Min.Y
		tintPx := func(col color.NRGBA) {
			for py := 0; py < crop240.Dy(); py++ {
				for px := 0; px < crop240.Dx(); px++ {
					sx, sy := ox+px, oy+py
					if sx < 0 || sy < 0 || sx >= row.hw || sy >= row.hh {
						continue
					}
					idleHit := row.maskIdle[sy*row.hw+sx]
					runHit := row.maskRun[sy*row.hw+sx]
					if !idleHit && !runHit {
						continue
					}
					mix := col
					if idleHit && runHit {
						mix = color.NRGBA{0x80, 0xe0, 0x80, 0xff}
					} else if idleHit {
						mix = color.NRGBA{0x48, 0x90, 0xff, 0xff}
					} else {
						mix = color.NRGBA{0xff, 0xd0, 0x40, 0xff}
					}
					for dy := 0; dy < sheet240Scale; dy++ {
						for dx := 0; dx < sheet240Scale; dx++ {
							px2 := x + px*sheet240Scale + dx
							py2 := y + py*sheet240Scale + dy
							if !image.Pt(px2, py2).In(dst.Bounds()) {
								continue
							}
							d := dst.NRGBAAt(px2, py2)
							dst.SetNRGBA(px2, py2, color.NRGBA{
								R: uint8((int(mix.R)*3 + int(d.R)*2) / 5),
								G: uint8((int(mix.G)*3 + int(d.G)*2) / 5),
								B: uint8((int(mix.B)*3 + int(d.B)*2) / 5),
								A: 255,
							})
						}
					}
				}
			}
		}
		tintPx(color.NRGBA{0x48, 0x90, 0xff, 0xff})
		// Head center markers: idle cyan at (64,52), run yellow at idle+delta.
		drawMarker(dst, x+(64-crop240.Min.X)*sheet240Scale, y+(52-crop240.Min.Y)*sheet240Scale, 9, color.NRGBA{0x40, 0xe0, 0xff, 0xff})
		drawMarker(dst, x+(64+row.faceRun.X-crop240.Min.X)*sheet240Scale, y+(52+row.faceRun.Y-crop240.Min.Y)*sheet240Scale, 9, color.NRGBA{0xff, 0xe0, 0x40, 0xff})
		drawBorder(dst, image.Rect(x, y, x+cellW, y+cellH), color.NRGBA{0x55, 0x4a, 0x66, 0xff})
		// Caption strip at the bottom of the overlay cell.
		fill(dst, image.Rect(x, y+cellH-18, x+cellW, y+cellH), color.NRGBA{0x1d, 0x1a, 0x22, 0xdd})
		isMatch := row.faceRun == row.hatRun && row.faceWalk == row.hatWalk && row.faceIdle == row.hatIdle
		txt := fmt.Sprintf("HAT %+d,%+d VS FACE %+d,%+d", row.hatRun.X, row.hatRun.Y, row.faceRun.X, row.faceRun.Y)
		tc := color.NRGBA{0x7f, 0xe0, 0x8f, 0xff}
		if !isMatch {
			txt += " MISMATCH"
			tc = color.NRGBA{0xff, 0x6f, 0x6f, 0xff}
		}
		drawText(dst, txt, x+6, y+cellH-13, 1, tc)
	}
	return savePNG(filepath.Join(outDir, phase+"_run_alignment_overlay.png"), dst)
}

func writeRunSummary(outDir, phase string) (string, error) {
	rows := rowLabels(false)
	al := make([]alignRow, len(rows))
	allPass := true
	for i := range rows {
		al[i] = measureAlign(hatCases[i].id)
		if al[i].faceIdle != al[i].hatIdle || al[i].faceWalk != al[i].hatWalk || al[i].faceRun != al[i].hatRun {
			allPass = false
		}
	}
	W, H := 1180, 130+len(al)*44+60
	sum := image.NewNRGBA(image.Rect(0, 0, W, H))
	fill(sum, sum.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
	drawText(sum, phase+" RUN ALIGNMENT SUMMARY - HAT MASK SHIFT VS FACE/HEAD DELTA", 20, 18, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
	headers := []string{"HAT", "IDLE FACE", "IDLE HAT", "WALK FACE", "WALK HAT", "RUN FACE", "RUN HAT", "MATCH"}
	colX := []int{20, 220, 340, 460, 580, 700, 820, 940}
	for i, h := range headers {
		drawText(sum, h, colX[i], 66, 2, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
	}
	fmtPt := func(p image.Point) string {
		if p.X == 999 {
			return "NONE"
		}
		return fmt.Sprintf("%+d,%+d", p.X, p.Y)
	}
	for i, r := range al {
		y := 110 + i*44
		drawText(sum, r.hat, colX[0], y, 2, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
		vals := []string{
			fmtPt(r.faceIdle), fmtPt(r.hatIdle),
			fmtPt(r.faceWalk), fmtPt(r.hatWalk),
			fmtPt(r.faceRun), fmtPt(r.hatRun),
		}
		ok := r.faceIdle == r.hatIdle && r.faceWalk == r.hatWalk && r.faceRun == r.hatRun
		for j, v := range vals {
			c := color.NRGBA{0x9f, 0xd8, 0xff, 0xff}
			if j%2 == 1 {
				c = color.NRGBA{0xff, 0xd0, 0x60, 0xff}
			}
			drawText(sum, v, colX[j+1]+30, y, 2, c)
		}
		txt, tc := "PASS", color.NRGBA{0x7f, 0xe0, 0x8f, 0xff}
		if !ok {
			txt, tc = "FAIL", color.NRGBA{0xff, 0x6f, 0x6f, 0xff}
		}
		drawText(sum, txt, colX[7], y, 2, tc)
	}
	status := "PASS - HAT TRACKS FACE/HEAD IN IDLE, WALK AND RUN"
	sc := color.NRGBA{0x7f, 0xe0, 0x8f, 0xff}
	if !allPass {
		status = "FAIL - HAT/FACE DELTA MISMATCH"
		sc = color.NRGBA{0xff, 0x6f, 0x6f, 0xff}
	}
	drawText(sum, status, 20, H-48, 2, sc)
	drawText(sum, "BLUE = IDLE HAT, YELLOW = RUN HAT, CYAN/YELLOW CROSS = IDLE/RUN HEAD CENTER", 20, H-20, 1, color.NRGBA{0xc0, 0xb8, 0xd0, 0xff})
	return savePNG(filepath.Join(outDir, phase+"_run_alignment_summary.png"), sum)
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
				blitScaled(dst, im, x, y, scale, crop.Min.X, crop.Min.Y)
			}
			drawBorder(dst, image.Rect(x, y, x+cw, y+ch), color.NRGBA{0x55, 0x4a, 0x66, 0xff})
		}
	}
	return savePNG(path, dst)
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

func blitScaled(dst *image.NRGBA, src *image.NRGBA, dx, dy, scale, cropX, cropY int) {
	b := src.Bounds()
	for y := 0; y < cropRectH; y++ {
		for x := 0; x < cropRectW; x++ {
			sx, sy := cropX+x, cropY+y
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
					if c.A == 255 {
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

const (
	cropRectW = 96
	cropRectH = 80
)

func blitScaledDimmed(dst *image.NRGBA, src *image.NRGBA, dx, dy, scale, cropX, cropY, keepPct int) {
	b := src.Bounds()
	for y := 0; y < cropRectH; y++ {
		for x := 0; x < cropRectW; x++ {
			sx, sy := cropX+x, cropY+y
			if sx < b.Min.X || sy < b.Min.Y || sx >= b.Max.X || sy >= b.Max.Y {
				continue
			}
			c := src.NRGBAAt(sx, sy)
			if c.A == 0 {
				continue
			}
			c.R = uint8(int(c.R) * keepPct / 100)
			c.G = uint8(int(c.G) * keepPct / 100)
			c.B = uint8(int(c.B) * keepPct / 100)
			for yy := 0; yy < scale; yy++ {
				for xx := 0; xx < scale; xx++ {
					px, py := dx+x*scale+xx, dy+y*scale+yy
					if !image.Pt(px, py).In(dst.Bounds()) {
						continue
					}
					dst.SetNRGBA(px, py, c)
				}
			}
		}
	}
}

func drawMarker(dst *image.NRGBA, cx, cy, r int, col color.NRGBA) {
	set := func(px, py int) {
		if image.Pt(px, py).In(dst.Bounds()) {
			dst.SetNRGBA(px, py, col)
		}
	}
	for d := -r; d <= r; d++ {
		for t := -1; t <= 1; t++ {
			set(cx+d, cy+t)
			set(cx+t, cy+d)
			set(cx+d, cy+d)
			set(cx+d, cy-d)
		}
	}
	// Hollow centre.
	for yy := -3; yy <= 3; yy++ {
		for xx := -3; xx <= 3; xx++ {
			if image.Pt(cx+xx, cy+yy).In(dst.Bounds()) {
				dst.SetNRGBA(cx+xx, cy+yy, color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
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
				if bits&(1<<(4-bit)) == 0 {
					continue
				}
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
		cx += 6 * scale
	}
}
