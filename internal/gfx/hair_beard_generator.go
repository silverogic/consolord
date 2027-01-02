package gfx

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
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
	b := solveBodyForPose(pose, spec)
	scale := max(1, spec.CanvasWidth/64)
	pt := b.project(b.head, pose.Facing)
	return image.Pt(pt.X*scale, pt.Y*scale)
}

// HeadAnchorDeltaForPose returns the canvas-pixel offset of the projected head
// center relative to the idle head anchor for the same facing. Procedural face,
// hair and beard layers are re-rendered at the pose's head center; static
// headgear sprites must apply this same delta to follow the leaning head.
func HeadAnchorDeltaForPose(pose MotionPose, spec CharacterSpec) image.Point {
	cur := headCenterForPose(pose, spec)
	idle := headCenterForPose(MotionPose{Action: MotionIdle, Facing: pose.Facing, ScaleY: 1}, spec)
	return cur.Sub(idle)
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
	hc := headCenterForPose(pose, spec)
	renderHairArt(styleID, out, ramp, hc.X/2, hc.Y/2, pose.Facing, clipForHat)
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
	hc := headCenterForPose(pose, spec)
	renderBeardArt(beardID, out, ramp, hc.X/2, hc.Y/2, pose.Facing)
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
			// Side-profile eye is centred at sideEyeCenter atlas px = sideEyeCenter/2 logical px.
			sx := cx + sideEyeCenter/2
			setLogical2(out, sx-1, cy+1, browCol)
			setLogical2(out, sx, cy+1, browCol)
			setLogical2(out, sx+1, cy+2, browCol)
			setLogical2(out, sx, cy+9, ink)
			setLogical2(out, sx+1, cy+9, ink)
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
			drawLens(cx+sideEyeCenter/2, cy+4)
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
