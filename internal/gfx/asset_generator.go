package gfx

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// BodySilhouetteConfig holds procedural parameters for a specific build type
type BodySilhouetteConfig struct {
	torsoHeight float64
	torsoWidth  float64
	shoulderW   float64
	hipW        float64
	armLength   float64
	legLength   float64
	neckToWaist float64
	waistToHip  float64
	hipToKnee   float64
	kneeToAnkle float64
}

// buildConfigs maps build types to their silhouette parameters (2.7-head chunky RPG standard)
var buildConfigs = map[string]BodySilhouetteConfig{
	"balanced": {
		torsoHeight: 48, // pixels (~39%)
		torsoWidth:  36,
		shoulderW:   40,
		hipW:        34,
		armLength:   32,
		legLength:   31, // pixels (~25%)
		neckToWaist: 26,
		waistToHip:  10,
		hipToKnee:   16,
		kneeToAnkle: 15,
	},
	"compact": {
		torsoHeight: 44,
		torsoWidth:  34,
		shoulderW:   38,
		hipW:        32,
		armLength:   30,
		legLength:   28,
		neckToWaist: 24,
		waistToHip:  10,
		hipToKnee:   14,
		kneeToAnkle: 14,
	},
	"broad": {
		torsoHeight: 48,
		torsoWidth:  40,
		shoulderW:   44,
		hipW:        36,
		armLength:   32,
		legLength:   30,
		neckToWaist: 26,
		waistToHip:  10,
		hipToKnee:   15,
		kneeToAnkle: 15,
	},
	"tall": {
		torsoHeight: 52,
		torsoWidth:  34,
		shoulderW:   38,
		hipW:        32,
		armLength:   34,
		legLength:   36,
		neckToWaist: 28,
		waistToHip:  10,
		hipToKnee:   18,
		kneeToAnkle: 18,
	},
}

// ShadingPalette defines 3-tone shading for 2.5D silhouette
type ShadingPalette struct {
	Highlight color.RGBA // bright: skin highlight
	Mid       color.RGBA // main body tone
	Shadow    color.RGBA // darkest shadow
}

// skinPalettes provides realistic skin tones
var skinPalettes = map[string]ShadingPalette{
	"light": {
		Highlight: color.RGBA{255, 220, 200, 255},
		Mid:       color.RGBA{240, 190, 160, 255},
		Shadow:    color.RGBA{200, 140, 110, 255},
	},
	"warm": {
		Highlight: color.RGBA{255, 200, 170, 255},
		Mid:       color.RGBA{220, 160, 120, 255},
		Shadow:    color.RGBA{180, 110, 70, 255},
	},
	"tan": {
		Highlight: color.RGBA{255, 200, 140, 255},
		Mid:       color.RGBA{210, 160, 100, 255},
		Shadow:    color.RGBA{160, 110, 60, 255},
	},
	"bronze": {
		Highlight: color.RGBA{220, 170, 100, 255},
		Mid:       color.RGBA{180, 130, 70, 255},
		Shadow:    color.RGBA{130, 80, 30, 255},
	},
}

// GenerateBodySilhouette creates a clean 2.5D body silhouette with 3-tone shading.
// Dimensions are derived from CharacterSpec (single source of truth: 128x160).
// buildType: "balanced", "compact", "broad", "tall"
// facing: "F" (front), "S" (side), "B" (back)
// skinTone: "light", "warm", "tan", "bronze"
func GenerateBodySilhouette(buildType, facing, skinTone string) *image.RGBA {
	spec := GetSpecForClass(buildType)
	cfg, ok := buildConfigs[buildType]
	if !ok {
		cfg = buildConfigs["balanced"]
	}

	palette, ok := skinPalettes[skinTone]
	if !ok {
		palette = skinPalettes["light"]
	}

	img := image.NewRGBA(image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{255, 255, 255, 0}}, image.Point{}, draw.Src)

	centerX := float64(spec.CanvasWidth) / 2.0
	headY := 16.0

	// Draw head (circle)
	drawFilledCircle(img, int(centerX), int(headY), int(cfg.torsoWidth/2), palette.Mid)
	drawCircleOutline(img, int(centerX), int(headY), int(cfg.torsoWidth/2), palette.Shadow)
	drawFilledCircle(img, int(centerX), int(headY-cfg.torsoWidth/4), int(cfg.torsoWidth/5), palette.Highlight)

	// Torso positions
	neckY := headY + cfg.torsoWidth/2
	waistY := neckY + cfg.neckToWaist
	hipY := waistY + cfg.waistToHip

	// Draw torso (trapezoid for perspective)
	if facing == "S" {
		// Side view: simple rectangle for torso
		drawFilledRect(img,
			int(centerX-cfg.torsoWidth/3),
			int(neckY),
			int(centerX+cfg.torsoWidth/3),
			int(hipY),
			palette.Mid)
		// Shadow edge
		drawVertLine(img, int(centerX+cfg.torsoWidth/3), int(neckY), int(hipY), palette.Shadow)
	} else if facing == "F" {
		// Front view: wider shoulders, narrower hips
		// Upper torso
		drawFilledTrapezoid(img,
			int(centerX-cfg.shoulderW/2), int(neckY),
			int(centerX-cfg.hipW/2), int(waistY),
			int(centerX+cfg.hipW/2), int(waistY),
			int(centerX+cfg.shoulderW/2), int(neckY),
			palette.Mid)
		// Lower torso/hip
		drawFilledRect(img,
			int(centerX-cfg.hipW/2),
			int(waistY),
			int(centerX+cfg.hipW/2),
			int(hipY),
			palette.Mid)
		// Vertical shadow down center
		for y := int(neckY); y < int(hipY); y++ {
			img.Set(int(centerX), y, palette.Shadow)
		}
	} else {
		// Back view: similar to front but reversed shading
		drawFilledTrapezoid(img,
			int(centerX-cfg.shoulderW/2), int(neckY),
			int(centerX-cfg.hipW/2), int(waistY),
			int(centerX+cfg.hipW/2), int(waistY),
			int(centerX+cfg.shoulderW/2), int(neckY),
			palette.Mid)
		drawFilledRect(img,
			int(centerX-cfg.hipW/2),
			int(waistY),
			int(centerX+cfg.hipW/2),
			int(hipY),
			palette.Mid)
	}

	// Draw arms (both sides)
	if facing != "B" {
		// Left arm
		shoulderX := centerX - cfg.shoulderW/2
		elbowY := neckY + cfg.armLength*0.6
		wristY := elbowY + cfg.armLength*0.4
		drawFilledLine(img, int(shoulderX), int(neckY), int(shoulderX-cfg.armLength*0.4), int(elbowY), palette.Mid, 3)
		drawFilledLine(img, int(shoulderX-cfg.armLength*0.4), int(elbowY), int(shoulderX-cfg.armLength*0.7), int(wristY), palette.Shadow, 2)

		// Right arm
		shoulderX = centerX + cfg.shoulderW/2
		drawFilledLine(img, int(shoulderX), int(neckY), int(shoulderX+cfg.armLength*0.4), int(elbowY), palette.Mid, 3)
		drawFilledLine(img, int(shoulderX+cfg.armLength*0.4), int(elbowY), int(shoulderX+cfg.armLength*0.7), int(wristY), palette.Highlight, 2)
	}

	// Draw legs
	kneeY := hipY + cfg.hipToKnee
	ankleY := kneeY + cfg.kneeToAnkle

	// Left leg
	legX := centerX - cfg.hipW/4
	drawFilledLine(img, int(legX), int(hipY), int(legX-2), int(kneeY), palette.Shadow, 4)
	drawFilledLine(img, int(legX-2), int(kneeY), int(legX-2), int(ankleY), palette.Shadow, 3)

	// Right leg
	legX = centerX + cfg.hipW/4
	drawFilledLine(img, int(legX), int(hipY), int(legX+2), int(kneeY), palette.Mid, 4)
	drawFilledLine(img, int(legX+2), int(kneeY), int(legX+2), int(ankleY), palette.Mid, 3)

	// Draw boots
	bootH := 8
	drawFilledRect(img, int(legX-6), int(ankleY), int(legX+6), int(ankleY)+bootH, color.RGBA{50, 50, 50, 255})

	legX = centerX - cfg.hipW/4
	drawFilledRect(img, int(legX-6), int(ankleY), int(legX+6), int(ankleY)+bootH, color.RGBA{60, 60, 60, 255})

	return img
}

// HeadModuleConfig defines head part parameterization
type HeadModuleConfig struct {
	FaceWidth  float64
	FaceHeight float64
	EarSize    float64
}

var headModules = map[string]HeadModuleConfig{
	"round":  {FaceWidth: 26, FaceHeight: 28, EarSize: 3},
	"oval":   {FaceWidth: 24, FaceHeight: 32, EarSize: 3},
	"square": {FaceWidth: 28, FaceHeight: 26, EarSize: 2},
	"heart":  {FaceWidth: 22, FaceHeight: 30, EarSize: 3},
}

// ComposeCharacter assembles a character from procedurally generated parts
// using CharacterSpec (128x160 unified standard).
func ComposeCharacter(bodyType, faceShape, expression, pose, skinTone string) *image.RGBA {
	spec := GetSpecForClass(bodyType)
	// Generate base body
	bodyImg := GenerateBodySilhouette(bodyType, "F", skinTone)

	// Create output canvas from CharacterSpec
	out := image.NewRGBA(image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight))
	draw.Draw(out, out.Bounds(), &image.Uniform{color.RGBA{255, 255, 255, 0}}, image.Point{}, draw.Src)

	// Draw body
	draw.Draw(out, bodyImg.Bounds(), bodyImg, image.Point{}, draw.Over)

	// Generate and draw head with expression
	palette, ok := skinPalettes[skinTone]
	if !ok {
		palette = skinPalettes["light"]
	}

	headConfig, hok := headModules[faceShape]
	if !hok {
		headConfig = headModules["round"]
	}

	centerX := float64(spec.CanvasWidth) / 2.0
	headY := 16.0

	// Draw face details
	drawFace(out, int(centerX), int(headY), int(headConfig.FaceWidth), int(headConfig.FaceHeight), expression, palette)

	return out
}

// drawFace adds facial features (eyes, nose, mouth) based on expression
func drawFace(img *image.RGBA, cx, cy, w, h int, expression string, palette ShadingPalette) {
	eyeY := cy - 2
	eyeSpacing := w / 2

	eyeColor := color.RGBA{30, 30, 30, 255}
	mouthColor := color.RGBA{150, 80, 80, 255}

	switch expression {
	case "calm":
		// Closed eyes, neutral mouth
		drawFilledRect(img, cx-eyeSpacing-1, eyeY, cx-eyeSpacing+1, eyeY+1, eyeColor)
		drawFilledRect(img, cx+eyeSpacing-1, eyeY, cx+eyeSpacing+1, eyeY+1, eyeColor)
		drawFilledLine(img, cx-3, cy+4, cx+3, cy+4, mouthColor, 1)
	case "happy":
		// Open eyes with highlights, smiling mouth
		drawFilledCircle(img, cx-eyeSpacing, eyeY, 2, eyeColor)
		drawFilledCircle(img, cx+eyeSpacing, eyeY, 2, eyeColor)
		drawFilledCircle(img, cx-eyeSpacing, eyeY-1, 1, color.RGBA{255, 255, 255, 255})
		drawFilledCircle(img, cx+eyeSpacing, eyeY-1, 1, color.RGBA{255, 255, 255, 255})
		// Smile arc
		for x := -3; x <= 3; x++ {
			y := cy + 4 - (x * x / 10)
			if y > 0 {
				img.Set(cx+x, int(y), mouthColor)
			}
		}
	case "angry":
		// Angry eyes, frown mouth
		drawFilledLine(img, cx-eyeSpacing-2, eyeY-1, cx-eyeSpacing+2, eyeY, eyeColor, 1)
		drawFilledLine(img, cx+eyeSpacing-2, eyeY, cx+eyeSpacing+2, eyeY-1, eyeColor, 1)
		drawFilledLine(img, cx-3, cy+5, cx+3, cy+3, mouthColor, 1)
	default:
		// neutral: simple dots
		img.Set(cx-eyeSpacing, eyeY, eyeColor)
		img.Set(cx+eyeSpacing, eyeY, eyeColor)
		img.Set(cx, cy+4, mouthColor)
	}
}

// MotionFrameInterpolator handles smooth animation between key poses
type MotionFrameInterpolator struct {
	KeyFrames map[string]*image.RGBA
	FPS       int
}

// InterpolateMotionFrames generates intermediate frames between key poses
// keyFrames: map of pose names to their base images
// fps: frames per second for interpolation granularity
// Returns slice of interpolated frames in order: idle, stride0-7, attack
func InterpolateMotionFrames(keyFrames map[string]*image.RGBA, fps int) []image.RGBA {
	if len(keyFrames) == 0 {
		return nil
	}

	// Ensure we have required key poses
	frames := make([]image.RGBA, 0)

	// Add idle frame
	if idle, ok := keyFrames["idle"]; ok && idle != nil {
		frames = append(frames, *idle)
	}

	// Interpolate stride0 -> stride1-3 -> stride4
	if stride0, ok0 := keyFrames["stride0"]; ok0 && stride0 != nil {
		if stride4, ok4 := keyFrames["stride4"]; ok4 && stride4 != nil {
			// Generate stride1, stride2, stride3
			for i := 1; i < 4; i++ {
				progress := float64(i) / 4.0
				interpolated := interpolateFrames(stride0, stride4, progress)
				frames = append(frames, *interpolated)
			}
			// Add stride4
			frames = append(frames, *stride4)

			// Interpolate stride4 -> stride5-7 (return to stride0, 180° rotation)
			// Generate stride5, stride6, stride7
			for i := 1; i <= 3; i++ {
				progress := float64(i) / 4.0
				interpolated := interpolateFrames(stride4, stride0, progress)
				frames = append(frames, *interpolated)
			}
		}
	}

	// Add attack frame
	if attack, ok := keyFrames["attack"]; ok && attack != nil {
		frames = append(frames, *attack)
	}

	return frames
}

// NormalizeHumanSprite fits any human pixel-art sprite onto the canonical
// spec.CanvasWidth × spec.CanvasHeight (128×160) canvas using integer nearest-neighbor
// scaling, centered horizontally and grounded at the foot baseline, preserving exact
// palette colors and binary alpha without blurring or halo artifacts.
func NormalizeHumanSprite(src image.Image, spec CharacterSpec) *image.NRGBA {
	dstW, dstH := spec.CanvasWidth, spec.CanvasHeight
	if dstW <= 0 || dstH <= 0 {
		base := BaseCharacterSpec()
		dstW, dstH = base.CanvasWidth, base.CanvasHeight
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	if src == nil {
		return dst
	}
	b := src.Bounds()
	if b.Dx() == dstW && b.Dy() == dstH {
		for y := 0; y < dstH; y++ {
			for x := 0; x < dstW; x++ {
				dst.Set(x, y, src.At(b.Min.X+x, b.Min.Y+y))
			}
		}
		return dst
	}

	// Compute opaque bounding box
	minX, maxX := b.Max.X, b.Min.X-1
	minY, maxY := b.Max.Y, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := src.At(x, y).RGBA(); a > 0 {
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
			}
		}
	}
	if maxX < minX || maxY < minY {
		return dst
	}
	ow, oh := maxX-minX+1, maxY-minY+1

	scale := 3
	if b.Dy() > 45 {
		scale = 2
	}
	for scale > 1 && (ow*scale > dstW-4 || oh*scale > dstH-12) {
		scale--
	}

	sw, sh := ow*scale, oh*scale
	offX := (dstW - sw) / 2
	footY := dstH - 8
	offY := footY - sh
	if offY < 4 {
		offY = (dstH - sh) / 2
	}

	for y := 0; y < oh; y++ {
		for x := 0; x < ow; x++ {
			c := src.At(minX+x, minY+y)
			if _, _, _, a := c.RGBA(); a == 0 {
				continue
			}
			for j := 0; j < scale; j++ {
				for i := 0; i < scale; i++ {
					dst.Set(offX+x*scale+i, offY+y*scale+j, c)
				}
			}
		}
	}
	return dst
}

// GenerateBaseSheets renders all canonical 128x160 bald base class PNG sheets
// for the balanced bodyType directly from the CharacterSpec engine into dir.
func GenerateBaseSheets(dir string) (int, error) {
	return GenerateBaseSheetsForBody(dir, "balanced")
}

// GenerateBaseSheetsForBody renders all 88 128x160 bald base sheets for a specific
// bodyType ("balanced", "compact", "broad", "tall") directly from the engine into dir.
// Pure-black outlines are warmed to #231B17 for embedded sprite QA compliance.
func GenerateBaseSheetsForBody(dir, bodyType string) (int, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return 0, err
	}
	dirs := []struct {
		name string
		dir  FacingDir
	}{
		{"south", DirDown},
		{"east", DirRight},
		{"north", DirUp},
		{"west", DirLeft},
	}

	writeSheet := func(filename string, pose MotionPose) error {
		im := BaseMotionImageForBody(pose, bodyType)
		// Warm pure-black outline pixels to #231B17 (RGB 35,27,23) for embedded PNG palette compliance
		out := image.NewNRGBA(im.Bounds())
		copy(out.Pix, im.Pix)
		for i := 0; i < len(out.Pix); i += 4 {
			if out.Pix[i+3] == 255 && out.Pix[i] < 26 && out.Pix[i+1] < 26 && out.Pix[i+2] < 26 {
				out.Pix[i], out.Pix[i+1], out.Pix[i+2] = 0x23, 0x1B, 0x17
			}
		}
		f, err := os.Create(filepath.Join(dir, filename))
		if err != nil {
			return err
		}
		defer f.Close()
		return png.Encode(f, out)
	}

	count := 0
	for _, d := range dirs {
		idleName := "base_idle_" + d.name + ".png"
		if d.name == "south" {
			idleName = "base.png"
		}
		if err := writeSheet(idleName, MotionPose{Action: MotionIdle, Facing: d.dir, ScaleY: 1}); err != nil {
			return count, err
		}
		count++

		for i := 1; i <= 8; i++ {
			name := fmt.Sprintf("base_walk_%s_%d.png", d.name, i)
			if d.name == "south" {
				name = fmt.Sprintf("base_walk%d.png", i)
			}
			phase := ((i - 1) * 1000) / 8
			if err := writeSheet(name, MotionPose{Action: MotionWalk, Phase: phase, Facing: d.dir, ScaleY: 1}); err != nil {
				return count, err
			}
			count++
		}

		for i := 1; i <= 4; i++ {
			phase := ((i - 1) * 1000) / 4
			if err := writeSheet(fmt.Sprintf("base_run_%s_%d.png", d.name, i), MotionPose{Action: MotionRun, Phase: phase, Facing: d.dir, ScaleY: 1}); err != nil {
				return count, err
			}
			count++
		}

		for i := 1; i <= 3; i++ {
			phase := []int{250, 480, 750}[i-1]
			if err := writeSheet(fmt.Sprintf("base_attack_%s_%d.png", d.name, i), MotionPose{Action: MotionAttack, Phase: phase, Facing: d.dir, ScaleY: 1}); err != nil {
				return count, err
			}
			count++
			if err := writeSheet(fmt.Sprintf("base_pull_%s_%d.png", d.name, i), MotionPose{Action: MotionPull, Phase: phase, Facing: d.dir, ScaleY: 1}); err != nil {
				return count, err
			}
			count++
		}

		if err := writeSheet("base_bow_"+d.name+".png", MotionPose{Action: MotionBow, Phase: 450, Facing: d.dir, ScaleY: 1}); err != nil {
			return count, err
		}
		count++
		if err := writeSheet("base_sit_"+d.name+".png", MotionPose{Action: MotionSit, Phase: 500, Facing: d.dir, ScaleY: 1}); err != nil {
			return count, err
		}
		count++
		if err := writeSheet("base_lying_"+d.name+".png", MotionPose{Action: MotionSupine, Phase: 500, Facing: d.dir, ScaleY: 1}); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// ExportBasePreviewProof writes crisp 128x160 front/side/back/walk preview PNGs
// and a combined 2x scaled contact sheet into dir for visual QA inspection.
func ExportBasePreviewProof(dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	spec := BaseCharacterSpec()
	items := []struct {
		name string
		pose MotionPose
	}{
		{"base_front_idle.png", MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}},
		{"base_side_idle.png", MotionPose{Action: MotionIdle, Facing: DirRight, ScaleY: 1}},
		{"base_back_idle.png", MotionPose{Action: MotionIdle, Facing: DirUp, ScaleY: 1}},
		{"base_front_walk.png", MotionPose{Action: MotionWalk, Phase: 250, Facing: DirDown, ScaleY: 1}},
		{"base_side_walk.png", MotionPose{Action: MotionWalk, Phase: 250, Facing: DirRight, ScaleY: 1}},
	}

	var paths []string
	var imgs []*image.NRGBA
	for _, it := range items {
		im := BaseMotionImage(it.pose)
		imgs = append(imgs, im)
		p := filepath.Join(dir, it.name)
		f, err := os.Create(p)
		if err != nil {
			return paths, err
		}
		if err := png.Encode(f, im); err != nil {
			f.Close()
			return paths, err
		}
		f.Close()
		paths = append(paths, p)
	}

	// Also export a 2x nearest-neighbor contact sheet on a warm neutral backdrop for easy inspection
	sc := 2
	cw, ch := spec.CanvasWidth*sc, spec.CanvasHeight*sc
	sheet := image.NewNRGBA(image.Rect(0, 0, cw*len(imgs), ch))
	bg := color.NRGBA{0xE8, 0xDF, 0xD0, 0xFF}
	for y := 0; y < ch; y++ {
		for x := 0; x < cw*len(imgs); x++ {
			sheet.SetNRGBA(x, y, bg)
		}
	}
	for idx, im := range imgs {
		ox := idx * cw
		for y := 0; y < spec.CanvasHeight; y++ {
			for x := 0; x < spec.CanvasWidth; x++ {
				c := im.NRGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				for j := 0; j < sc; j++ {
					for i := 0; i < sc; i++ {
						sheet.SetNRGBA(ox+x*sc+i, y*sc+j, c)
					}
				}
			}
		}
	}
	sheetPath := filepath.Join(dir, "base_preview_sheet.png")
	f, err := os.Create(sheetPath)
	if err != nil {
		return paths, err
	}
	if err := png.Encode(f, sheet); err != nil {
		f.Close()
		return paths, err
	}
	f.Close()
	paths = append(paths, sheetPath)

	// Export 2-row walk/run consecutive frame strip (Row 1: Front+Side Walk, Row 2: Front+Side Run)
	phases := []int{0, 250, 500, 750}
	cols := len(phases) * 2
	strip := image.NewNRGBA(image.Rect(0, 0, cw*cols, ch*2))
	for y := 0; y < ch*2; y++ {
		for x := 0; x < cw*cols; x++ {
			strip.SetNRGBA(x, y, bg)
		}
	}
	blitStrip := func(row, col int, im *image.NRGBA) {
		ox, oy := col*cw, row*ch
		for y := 0; y < spec.CanvasHeight; y++ {
			for x := 0; x < spec.CanvasWidth; x++ {
				c := im.NRGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				for j := 0; j < sc; j++ {
					for i := 0; i < sc; i++ {
						strip.SetNRGBA(ox+x*sc+i, oy+y*sc+j, c)
					}
				}
			}
		}
	}
	for i, ph := range phases {
		blitStrip(0, i, BaseMotionImage(MotionPose{Action: MotionWalk, Phase: ph, Facing: DirDown, ScaleY: 1}))
		blitStrip(0, len(phases)+i, BaseMotionImage(MotionPose{Action: MotionWalk, Phase: ph, Facing: DirRight, ScaleY: 1}))
		blitStrip(1, i, BaseMotionImage(MotionPose{Action: MotionRun, Phase: ph, Facing: DirDown, ScaleY: 1}))
		blitStrip(1, len(phases)+i, BaseMotionImage(MotionPose{Action: MotionRun, Phase: ph, Facing: DirRight, ScaleY: 1}))
	}
	stripPath := filepath.Join(dir, "base_walk_run_strip.png")
	sf, err := os.Create(stripPath)
	if err != nil {
		return paths, err
	}
	if err := png.Encode(sf, strip); err != nil {
		sf.Close()
		return paths, err
	}
	sf.Close()
	paths = append(paths, stripPath)
	return paths, nil
}

// interpolateFrames blends two frames together with smooth motion
func interpolateFrames(frame1, frame2 *image.RGBA, progress float64) *image.RGBA {
	if frame1 == nil || frame2 == nil {
		return nil
	}

	spec := BaseCharacterSpec()
	w, h := spec.CanvasWidth, spec.CanvasHeight
	out := image.NewRGBA(image.Rect(0, 0, w, h))

	// Simple cross-fade with motion blur (lerp pixel positions)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Get colors from both frames
			r1, g1, b1, a1 := frame1.At(x, y).RGBA()
			r2, g2, b2, a2 := frame2.At(x, y).RGBA()

			// Interpolate
			r := uint8((float64(r1>>8)*(1-progress) + float64(r2>>8)*progress))
			g := uint8((float64(g1>>8)*(1-progress) + float64(g2>>8)*progress))
			b := uint8((float64(b1>>8)*(1-progress) + float64(b2>>8)*progress))
			a := uint8((float64(a1>>8)*(1-progress) + float64(a2>>8)*progress))

			out.Set(x, y, color.RGBA{r, g, b, a})
		}
	}

	return out
}

// Helper functions for drawing primitives

// drawFilledCircle fills a circle with given color
func drawFilledCircle(img *image.RGBA, cx, cy, r int, c color.Color) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				px, py := cx+x, cy+y
				if px >= 0 && px < 128 && py >= 0 && py < 160 {
					img.Set(px, py, c)
				}
			}
		}
	}
}

// drawCircleOutline draws a circle outline
func drawCircleOutline(img *image.RGBA, cx, cy, r int, c color.Color) {
	for angle := 0.0; angle < 2*math.Pi; angle += 0.05 {
		x := cx + int(math.Round(float64(r)*math.Cos(angle)))
		y := cy + int(math.Round(float64(r)*math.Sin(angle)))
		if x >= 0 && x < 128 && y >= 0 && y < 160 {
			img.Set(x, y, c)
		}
	}
}

// drawFilledRect fills a rectangle
func drawFilledRect(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	for y := y0; y < y1 && y < 160; y++ {
		for x := x0; x < x1 && x < 128; x++ {
			if x >= 0 && y >= 0 {
				img.Set(x, y, c)
			}
		}
	}
}

// drawVertLine draws a vertical line
func drawVertLine(img *image.RGBA, x, y0, y1 int, c color.Color) {
	for y := y0; y < y1 && y < 160; y++ {
		if x >= 0 && x < 128 && y >= 0 {
			img.Set(x, y, c)
		}
	}
}

// drawFilledLine draws a thick line using Bresenham's algorithm
func drawFilledLine(img *image.RGBA, x0, y0, x1, y1 int, c color.Color, thickness int) {
	dx := float64(x1 - x0)
	dy := float64(y1 - y0)
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist < 1 {
		return
	}

	steps := int(math.Ceil(dist))
	for i := 0; i <= steps; i++ {
		t := float64(i) / dist
		x := int(math.Round(float64(x0) + dx*t))
		y := int(math.Round(float64(y0) + dy*t))

		// Draw circle at this point for thickness
		for dy2 := -thickness; dy2 <= thickness; dy2++ {
			for dx2 := -thickness; dx2 <= thickness; dx2++ {
				px, py := x+dx2, y+dy2
				if px >= 0 && px < 128 && py >= 0 && py < 160 {
					if dx2*dx2+dy2*dy2 <= thickness*thickness {
						img.Set(px, py, c)
					}
				}
			}
		}
	}
}

// drawFilledTrapezoid fills a trapezoid (4-point polygon)
func drawFilledTrapezoid(img *image.RGBA, x0, y0, x1, y1, x2, y2, x3, y3 int, c color.Color) {
	// Simple scan-line fill for trapezoid
	minY, maxY := y0, y0
	if y1 < minY {
		minY = y1
	}
	if y1 > maxY {
		maxY = y1
	}
	if y2 < minY {
		minY = y2
	}
	if y2 > maxY {
		maxY = y2
	}
	if y3 < minY {
		minY = y3
	}
	if y3 > maxY {
		maxY = y3
	}

	for y := minY; y <= maxY && y < 160; y++ {
		if y < 0 {
			continue
		}

		// Find left and right edges at this y
		var left, right float64 = 127, 0

		// Top edge: (x0,y0) to (x3,y3)
		if y0 != y3 {
			t := float64(y-y0) / float64(y3-y0)
			if t >= 0 && t <= 1 {
				x := float64(x0) + t*float64(x3-x0)
				if x < left {
					left = x
				}
				if x > right {
					right = x
				}
			}
		}

		// Right edge: (x3,y3) to (x2,y2)
		if y3 != y2 {
			t := float64(y-y3) / float64(y2-y3)
			if t >= 0 && t <= 1 {
				x := float64(x3) + t*float64(x2-x3)
				if x < left {
					left = x
				}
				if x > right {
					right = x
				}
			}
		}

		// Bottom edge: (x2,y2) to (x1,y1)
		if y2 != y1 {
			t := float64(y-y2) / float64(y1-y2)
			if t >= 0 && t <= 1 {
				x := float64(x2) + t*float64(x1-x2)
				if x < left {
					left = x
				}
				if x > right {
					right = x
				}
			}
		}

		// Left edge: (x1,y1) to (x0,y0)
		if y1 != y0 {
			t := float64(y-y1) / float64(y0-y1)
			if t >= 0 && t <= 1 {
				x := float64(x1) + t*float64(x0-x1)
				if x < left {
					left = x
				}
				if x > right {
					right = x
				}
			}
		}

		// Fill horizontal line
		for x := int(math.Ceil(left)); x <= int(math.Floor(right)) && x < 128; x++ {
			if x >= 0 {
				img.Set(x, y, c)
			}
		}
	}
}
