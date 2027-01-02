package gfx

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/ui"
)

// AllHairStyles lists all supported procedural hairstyle IDs (canonical + legacy aliases).
var AllHairStyles = []string{
	"short_spiky", "short", "short_cut", "short_brown",
	"long_wavy", "long_wave",
	"curly_messy", "curly",
	"slicked_back", "parted", "ponytail",
	"bald",
}

// CanonicalHairStyle maps legacy/alias hairstyle IDs to the canonical engine ID.
// Unknown IDs pass through unchanged so forward-compatible styles still render the base dome.
func CanonicalHairStyle(id string) string {
	switch id {
	case "short", "short_cut", "short_brown":
		return "short"
	case "long_wave":
		return "long_wavy"
	case "curly":
		return "curly_messy"
	default:
		return id
	}
}

// AllBeardStyles lists all supported procedural beard/facial-hair IDs.
var AllBeardStyles = []string{"mustache", "brown_beard", "white_beard", "full", "long", "sideburns"}

// AllFaceStyles lists all supported procedural expression/eyewear IDs.
var AllFaceStyles = []string{"calm", "determined", "cheerful", "spectacles"}

// headCenterForPose returns the exact 128x160 pixel center of the head for pose and spec.
func headCenterForPose(pose MotionPose, spec CharacterSpec) image.Point {
	b := solveBodyForSpec(pose.Action, float64(pose.Phase)/1000, spec)
	scale := max(1, spec.CanvasWidth/64)
	pt := b.project(b.head, pose.Facing)
	return image.Pt(pt.X*scale, pt.Y*scale)
}

func hairRampNRGBA(hairColor string) [4]color.NRGBA {
	if hairColor == "" {
		hairColor = "brown"
	}
	return ui.HairToneRamp(hairColor).NRGBA()
}

// setLogical2 writes a 2x2 pixel block (1 logical pixel on 128x160) within canvas bounds.
func setLogical2(dst *image.NRGBA, lx, ly int, c color.NRGBA) {
	b := dst.Bounds()
	px, py := lx*2, ly*2
	for j := 0; j < 2; j++ {
		yy := py + j
		if yy < b.Min.Y || yy >= b.Max.Y {
			continue
		}
		for i := 0; i < 2; i++ {
			xx := px + i
			if xx < b.Min.X || xx >= b.Max.X {
				continue
			}
			dst.SetNRGBA(xx, yy, c)
		}
	}
}

func outlineMaskLogical(dst *image.NRGBA, ink color.NRGBA) {
	w, h := dst.Rect.Dx(), dst.Rect.Dy()
	// Copy alpha mask first so outline does not cascade
	alpha := make([]uint8, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			alpha[y*w+x] = dst.NRGBAAt(x, y).A
		}
	}
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			if alpha[y*w+x] == 0 {
				continue
			}
			edgePix := false
			for _, d := range [4][2]int{{2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= w || ny >= h || alpha[ny*w+nx] == 0 {
					edgePix = true
					break
				}
			}
			if edgePix {
				setLogical2(dst, x/2, y/2, ink)
			}
		}
	}
}

// RenderHairLayerCPU generates a 128x160 procedural hairstyle tailored to the exact 2.7-head
// cranium silhouette of spec and pose. When clipForHat is true, the upper crown is clipped
// cleanly below the hat brim so hats seat without hair poking through while temples/nape stay full.
func RenderHairLayerCPU(styleID, hairColor string, pose MotionPose, spec CharacterSpec, clipForHat bool) *image.NRGBA {
	cw, ch := spec.CanvasWidth, spec.CanvasHeight
	out := image.NewNRGBA(image.Rect(0, 0, cw, ch))
	if styleID == "" || styleID == "bald" {
		return out
	}
	if styleID == "short_brown" && hairColor == "" {
		hairColor = "brown"
	}
	styleID = CanonicalHairStyle(styleID)
	ramp := hairRampNRGBA(hairColor)
	dir := pose.Facing
	side := dir == DirRight || dir == DirLeft
	rear := dir == DirUp

	// Center in logical 64x80 coordinates (1 logical px = 2px on 128x160)
	hc := headCenterForPose(pose, spec)
	cx, cy := hc.X/2, hc.Y/2

	// Cranium envelope in logical coords: bald head spans ~[-12..+12] X, [-11..+10] Y.
	// Hair wraps slightly outside (rx=13, ry=12) so ZERO bald crown/temple outline peeks out.
	rx := 13.0
	if side {
		rx = 12.5
	}
	ry := 12.5

	// Eye clearance boundary in logical Y: eyes sit at cy+2 .. cy+6.
	// Bangs must end strictly at or above cy+1 (never covering eyes!).
	bangMaxY := cy + 1
	hatClipMinY := cy - 3

	shadeHair := func(lx, ly int) color.NRGBA {
		u := float64(lx-cx) / max(1.0, rx)
		v := float64(ly-cy) / max(1.0, ry)
		lit := -u*0.55 - v*0.55
		if lit > 0.35 {
			return ramp[3]
		}
		if lit < -0.25 {
			return ramp[1]
		}
		return ramp[2]
	}

	// 1. Main dome / temples / nape
	for ly := cy - 15; ly <= cy+15; ly++ {
		if clipForHat && ly < hatClipMinY {
			continue
		}
		for lx := cx - 15; lx <= cx+15; lx++ {
			dx := float64(lx-cx) / rx
			dy := float64(ly-cy) / ry
			dist2 := dx*dx + dy*dy

			inHair := false
			if rear {
				// Back view: cover entire cranium + nape down to cy+10
				if dist2 <= 1.05 && ly <= cy+10 {
					inHair = true
				}
			} else if side {
				// Side view (facing +X): cover crown, back of head, temple, and short bangs above eye
				if dist2 <= 1.05 {
					if ly <= bangMaxY {
						inHair = true
					} else if lx <= cx+2 && ly <= cy+9 {
						// Back of head & ear-covering sideburn
						inHair = true
					}
				}
			} else {
				// Front view: full crown + bangs above eyes + sideburns framing temples
				if dist2 <= 1.05 {
					if ly <= bangMaxY {
						// Slight parted notch for "parted" style
						if styleID == "parted" && ly >= cy-1 && lx >= cx+1 && lx <= cx+4 {
							inHair = false
						} else {
							inHair = true
						}
					} else if ly <= cy+6 && absPixel(lx-cx) >= 9 {
						// Sideburns / temples framing face without touching eyes
						inHair = true
					}
				}
			}

			if inHair {
				setLogical2(out, lx, ly, shadeHair(lx, ly))
			}
		}
	}

	// 2. Style-specific silhouettes
	switch styleID {
	case "short_spiky":
		// Short, angular, textured spikes pointing upward
		if !clipForHat {
			for i := -2; i <= 2; i++ {
				px := cx + i*3
				py := cy - 12
				for oy := 0; oy <= 2; oy++ {
					for ox := -2; ox <= 2; ox++ {
						if ox*ox+oy*oy <= 4 {
							setLogical2(out, px+ox, py-oy, shadeHair(px+ox, py-oy))
						}
					}
				}
			}
		}
	case "long_wavy":
		// Flowing shoulder-length hair with wave texture down to cy+16
		for ly := cy + 2; ly <= cy+16; ly++ {
			wave := int(math.Round(math.Sin(float64(ly-cy)*0.6) * 1.2))
			if rear {
				hw := 12 - (ly-cy-2)/5
				for lx := cx - hw + wave; lx <= cx+hw+wave; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			} else if side {
				for lx := cx - 12 + wave; lx <= cx+1; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			} else {
				for lx := cx - 13 + wave; lx <= cx-8; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
				for lx := cx + 8; lx <= cx+13+wave; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			}
		}
	case "curly_messy":
		// Voluminous, curly, textured hair with rounded bumps
		if !clipForHat {
			for i := -3; i <= 3; i++ {
				for j := -1; j <= 2; j++ {
					px := cx + i*2 + j
					py := cy - 10 + absPixel(i)/3 + j
					for oy := -2; oy <= 2; oy++ {
						for ox := -2; ox <= 2; ox++ {
							if ox*ox+oy*oy <= 5 {
								setLogical2(out, px+ox, py+oy, shadeHair(px+ox, py+oy))
							}
						}
					}
				}
			}
		}
	case "slicked_back":
		// Sleek, swept-back style with defined waves
		if rear {
			for ly := cy - 10; ly <= cy+12; ly++ {
				wave := int(math.Round(math.Sin(float64(ly-cy)*0.4) * 1.5))
				hw := 10 - absPixel(ly-cy)/3
				for lx := cx - hw + wave; lx <= cx+hw+wave; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			}
		} else if side {
			for ly := cy - 10; ly <= cy+10; ly++ {
				wave := int(math.Round(math.Sin(float64(ly-cy)*0.5) * 1.0))
				for lx := cx - 11 + wave; lx <= cx+2; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			}
		} else {
			for ly := cy - 10; ly <= cy+8; ly++ {
				wave := int(math.Round(math.Sin(float64(ly-cy)*0.5) * 1.5))
				for lx := cx - 12 + wave; lx <= cx-8; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
				for lx := cx + 8 + wave; lx <= cx+12; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			}
		}
	case "parted":
		// Neat side-parted cut: short swept fringe, deepens the dome parting notch.
		if !clipForHat {
			for ly := cy - 6; ly <= cy+1; ly++ {
				shift := (ly - (cy - 6)) / 3
				for lx := cx - 11; lx <= cx-2+shift; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			}
		}
	case "ponytail":
		// Short neat crown (dome) + tied tail. The tail hangs below the brim line,
		// so it is kept even when clipForHat removes the crown.
		tieCol := ramp[0]
		if rear {
			for ly := cy - 2; ly <= cy+16; ly++ {
				prog := float64(ly-(cy-2)) / 18.0
				hw := 3
				if prog > 0.5 {
					hw = 2
				}
				wave := int(math.Round(math.Sin(float64(ly-cy)*0.55) * 1.0))
				for lx := cx - hw + wave; lx <= cx+hw+wave; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			}
			for lx := cx - 2; lx <= cx+2; lx++ {
				setLogical2(out, lx, cy-1, tieCol)
			}
		} else if side {
			for ly := cy - 4; ly <= cy+13; ly++ {
				wave := int(math.Round(math.Sin(float64(ly-cy)*0.55) * 1.0))
				for lx := cx - 12 + wave; lx <= cx-8+wave; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			}
			for ly := cy - 3; ly <= cy-2; ly++ {
				for lx := cx - 11; lx <= cx-9; lx++ {
					setLogical2(out, lx, ly, tieCol)
				}
			}
		} else {
			// Tail falls over the character's left shoulder (right side of the frame).
			for ly := cy - 2; ly <= cy+14; ly++ {
				wave := int(math.Round(math.Sin(float64(ly-cy)*0.55) * 1.0))
				for lx := cx + 9 + wave; lx <= cx+12+wave; lx++ {
					setLogical2(out, lx, ly, shadeHair(lx, ly))
				}
			}
			for lx := cx + 9; lx <= cx + 12; lx++ {
				setLogical2(out, lx, cy-1, tieCol)
			}
		}
	}

	outlineMaskLogical(out, ramp[0])
	return out
}

// RenderBeardLayerCPU generates a 128x160 procedural beard or mustache aligned to the
// exact jawline/chin of spec and pose. Hidden in DirUp back view.
func RenderBeardLayerCPU(beardID, beardColor string, pose MotionPose, spec CharacterSpec) *image.NRGBA {
	cw, ch := spec.CanvasWidth, spec.CanvasHeight
	out := image.NewNRGBA(image.Rect(0, 0, cw, ch))
	if beardID == "" || beardID == "none" || pose.Facing == DirUp {
		return out
	}
	if beardColor == "" || beardColor == "match" {
		switch beardID {
		case "white_beard":
			beardColor = "silver"
		default:
			beardColor = "brown"
		}
	}
	ramp := hairRampNRGBA(beardColor)
	side := pose.Facing == DirRight || pose.Facing == DirLeft
	hc := headCenterForPose(pose, spec)
	cx, cy := hc.X/2, hc.Y/2

	shade := func(lx, ly int) color.NRGBA {
		u := float64(lx-cx) / 9.0
		v := float64(ly-(cy+8)) / 8.0
		lit := -u*0.5 - v*0.4
		if lit > 0.25 {
			return ramp[3]
		}
		if lit < -0.25 {
			return ramp[1]
		}
		return ramp[2]
	}

	switch beardID {
	case "mustache":
		mx := cx
		if side {
			mx = cx + 7
		}
		for lx := mx - 5; lx <= mx+5; lx++ {
			if side && lx < cx+3 {
				continue
			}
			dy := 0
			if absPixel(lx-mx) >= 4 {
				dy = 1
			}
			setLogical2(out, lx, cy+7+dy, shade(lx, cy+7+dy))
			setLogical2(out, lx, cy+8+dy, shade(lx, cy+8+dy))
		}
	case "sideburns":
		if side {
			for ly := cy + 3; ly <= cy+9; ly++ {
				setLogical2(out, cx+1, ly, shade(cx+1, ly))
				setLogical2(out, cx+2, ly, shade(cx+2, ly))
			}
		} else {
			for ly := cy + 3; ly <= cy+9; ly++ {
				setLogical2(out, cx-10, ly, shade(cx-10, ly))
				setLogical2(out, cx-9, ly, shade(cx-9, ly))
				setLogical2(out, cx+9, ly, shade(cx+9, ly))
				setLogical2(out, cx+10, ly, shade(cx+10, ly))
			}
		}
	case "long":
		// Grand tapered wizard/elder beard down over chest
		for ly := cy + 6; ly <= cy+18; ly++ {
			prog := float64(ly-(cy+6)) / 12.0
			hw := int(math.Round(9.5 * (1.0 - 0.55*prog)))
			if side {
				for lx := cx + 2; lx <= cx+3+hw; lx++ {
					setLogical2(out, lx, ly, shade(lx, ly))
				}
			} else {
				for lx := cx - hw; lx <= cx+hw; lx++ {
					setLogical2(out, lx, ly, shade(lx, ly))
				}
			}
		}
	default:
		// "brown_beard", "white_beard", "full", "short": clean full chin/jaw beard
		for ly := cy + 6; ly <= cy+13; ly++ {
			prog := float64(ly-(cy+6)) / 7.0
			hw := int(math.Round(9.0 * (1.0 - 0.35*prog)))
			if side {
				for lx := cx + 2; lx <= cx+3+hw; lx++ {
					setLogical2(out, lx, ly, shade(lx, ly))
				}
			} else {
				for lx := cx - hw; lx <= cx+hw; lx++ {
					setLogical2(out, lx, ly, shade(lx, ly))
				}
			}
		}
	}

	outlineMaskLogical(out, ramp[0])
	return out
}

// RenderFaceLayerCPU generates procedural eyebrows, mouth expressions, and spectacles
// aligned cleanly to the 2.7-head face eyes (never covering or clashing with eyes).
func RenderFaceLayerCPU(faceID, eyewear, hairColor string, pose MotionPose, spec CharacterSpec) *image.NRGBA {
	cw, ch := spec.CanvasWidth, spec.CanvasHeight
	out := image.NewNRGBA(image.Rect(0, 0, cw, ch))
	if pose.Facing == DirUp {
		return out
	}
	side := pose.Facing == DirRight || pose.Facing == DirLeft
	hc := headCenterForPose(pose, spec)
	cx, cy := hc.X/2, hc.Y/2
	browCol := hairRampNRGBA(hairColor)[1]
	ink := ui.OutlineNRGBA(ui.OutlineCharacter)

	// Expressions (brows + mouth)
	switch faceID {
	case "determined":
		if side {
			setLogical2(out, cx+7, cy+1, browCol)
			setLogical2(out, cx+8, cy+1, browCol)
			setLogical2(out, cx+9, cy+2, browCol)
			setLogical2(out, cx+8, cy+9, ink)
			setLogical2(out, cx+9, cy+9, ink)
		} else {
			// Angled fierce eyebrows above eyes (eyes at cy+2..cy+6, x=cx±5)
			setLogical2(out, cx-7, cy, browCol)
			setLogical2(out, cx-6, cy, browCol)
			setLogical2(out, cx-5, cy+1, browCol)
			setLogical2(out, cx-4, cy+1, browCol)
			setLogical2(out, cx+4, cy+1, browCol)
			setLogical2(out, cx+5, cy+1, browCol)
			setLogical2(out, cx+6, cy, browCol)
			setLogical2(out, cx+7, cy, browCol)
			// Firm mouth
			for lx := cx - 2; lx <= cx+2; lx++ {
				setLogical2(out, lx, cy+9, ink)
			}
		}
	case "cheerful":
		if !side {
			// Gentle raised brows + warm smile
			for _, sign := range []int{-1, 1} {
				setLogical2(out, cx+sign*6, cy, browCol)
				setLogical2(out, cx+sign*5, cy, browCol)
				setLogical2(out, cx+sign*4, cy, browCol)
			}
			setLogical2(out, cx-2, cy+8, ink)
			setLogical2(out, cx-1, cy+9, ink)
			setLogical2(out, cx, cy+9, ink)
			setLogical2(out, cx+1, cy+9, ink)
			setLogical2(out, cx+2, cy+8, ink)
		}
	}

	// Spectacles
	if eyewear == "spectacles" || faceID == "spectacles" {
		rim := color.NRGBA{ui.ColSpectacleRim.R, ui.ColSpectacleRim.G, ui.ColSpectacleRim.B, 255}
		glint := color.NRGBA{ui.ColSpectacleGlint.R, ui.ColSpectacleGlint.G, ui.ColSpectacleGlint.B, 255}
		drawLens := func(lx, ly int) {
			for x := lx - 2; x <= lx+2; x++ {
				setLogical2(out, x, ly-2, rim)
				setLogical2(out, x, ly+2, rim)
			}
			for y := ly - 1; y <= ly+1; y++ {
				setLogical2(out, lx-2, y, rim)
				setLogical2(out, lx+2, y, rim)
			}
			setLogical2(out, lx-1, ly-1, glint)
		}
		if side {
			drawLens(cx+8, cy+4)
		} else {
			drawLens(cx-5, cy+4)
			drawLens(cx+5, cy+4)
			for x := cx - 2; x <= cx+2; x++ {
				setLogical2(out, x, cy+4, rim)
			}
		}
	}
	return out
}

// BakeAllHairBeardAssets bakes all procedural hairstyles, beards, and face accessories
// into 128x160 PNGs under outDir/{hair,beard,face}/<id><dir>.png.
func BakeAllHairBeardAssets(outDir, bodyType string) (int, error) {
	spec := GetSpecForBodyType(bodyType)
	dirs := []struct {
		suffix string
		dir    FacingDir
	}{
		{"", DirRight},
		{"_down", DirDown},
		{"_up", DirUp},
	}

	writeBaked := func(sub, name string, im *image.NRGBA) error {
		subDir := filepath.Join(outDir, sub)
		if err := os.MkdirAll(subDir, 0755); err != nil {
			return err
		}
		// Warm pure-black pixels to ColInk for embedded sprite QA compliance
		for i := 0; i < len(im.Pix); i += 4 {
			if im.Pix[i+3] == 255 && im.Pix[i] < 26 && im.Pix[i+1] < 26 && im.Pix[i+2] < 26 {
				im.Pix[i], im.Pix[i+1], im.Pix[i+2] = ui.ColInk.R, ui.ColInk.G, ui.ColInk.B
			}
		}
		f, err := os.Create(filepath.Join(subDir, name))
		if err != nil {
			return err
		}
		defer f.Close()
		return png.Encode(f, im)
	}

	count := 0
	for _, h := range AllHairStyles {
		if h == "bald" {
			continue
		}
		for _, d := range dirs {
			im := RenderHairLayerCPU(h, "brown", MotionPose{Action: MotionIdle, Facing: d.dir, ScaleY: 1}, spec, false)
			if err := writeBaked("hair", fmt.Sprintf("%s%s.png", h, d.suffix), im); err != nil {
				return count, err
			}
			count++
		}
	}
	for _, b := range AllBeardStyles {
		for _, d := range dirs {
			if d.dir == DirUp {
				continue
			}
			im := RenderBeardLayerCPU(b, "", MotionPose{Action: MotionIdle, Facing: d.dir, ScaleY: 1}, spec)
			if err := writeBaked("beard", fmt.Sprintf("%s%s.png", b, d.suffix), im); err != nil {
				return count, err
			}
			count++
		}
	}
	for _, f := range AllFaceStyles {
		for _, d := range dirs {
			if d.dir == DirUp {
				continue
			}
			im := RenderFaceLayerCPU(f, "", "brown", MotionPose{Action: MotionIdle, Facing: d.dir, ScaleY: 1}, spec)
			if err := writeBaked("face", fmt.Sprintf("%s%s.png", f, d.suffix), im); err != nil {
				return count, err
			}
			count++
		}
	}
	return count, nil
}
