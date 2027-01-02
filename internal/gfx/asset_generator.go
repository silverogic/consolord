package gfx

import (
	"image"
	"image/color"
	"image/draw"
	"math"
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

// buildConfigs maps build types to their silhouette parameters
var buildConfigs = map[string]BodySilhouetteConfig{
	"balanced": {
		torsoHeight: 42, // pixels
		torsoWidth:  32,
		shoulderW:   34,
		hipW:        28,
		armLength:   28,
		legLength:   48,
		neckToWaist: 20,
		waistToHip:  8,
		hipToKnee:   28,
		kneeToAnkle: 20,
	},
	"compact": {
		torsoHeight: 38,
		torsoWidth:  30,
		shoulderW:   32,
		hipW:        26,
		armLength:   26,
		legLength:   44,
		neckToWaist: 18,
		waistToHip:  8,
		hipToKnee:   26,
		kneeToAnkle: 18,
	},
	"broad": {
		torsoHeight: 40,
		torsoWidth:  36,
		shoulderW:   40,
		hipW:        32,
		armLength:   30,
		legLength:   46,
		neckToWaist: 19,
		waistToHip:  8,
		hipToKnee:   27,
		kneeToAnkle: 19,
	},
	"tall": {
		torsoHeight: 48,
		torsoWidth:  28,
		shoulderW:   30,
		hipW:        24,
		armLength:   32,
		legLength:   54,
		neckToWaist: 24,
		waistToHip:  8,
		hipToKnee:   32,
		kneeToAnkle: 22,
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

// GenerateBodySilhouette creates a clean 2.5D body silhouette with 3-tone shading
// buildType: "balanced", "compact", "broad", "tall"
// facing: "F" (front), "S" (side), "B" (back)
// skinTone: "light", "warm", "tan", "bronze"
// Returns a 128x160 image
func GenerateBodySilhouette(buildType, facing, skinTone string) *image.RGBA {
	cfg, ok := buildConfigs[buildType]
	if !ok {
		cfg = buildConfigs["balanced"]
	}

	palette, ok := skinPalettes[skinTone]
	if !ok {
		palette = skinPalettes["light"]
	}

	// Create canvas: 128x160
	img := image.NewRGBA(image.Rect(0, 0, 128, 160))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{255, 255, 255, 0}}, image.Point{}, draw.Src)

	centerX := 64.0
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
// Returns a 128x160 image
func ComposeCharacter(bodyType, faceShape, expression, pose, skinTone string) *image.RGBA {
	// Generate base body
	bodyImg := GenerateBodySilhouette(bodyType, "F", skinTone)

	// Create output canvas
	out := image.NewRGBA(image.Rect(0, 0, 128, 160))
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

	centerX := 64.0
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

// interpolateFrames blends two frames together with smooth motion
func interpolateFrames(frame1, frame2 *image.RGBA, progress float64) *image.RGBA {
	if frame1 == nil || frame2 == nil {
		return nil
	}

	out := image.NewRGBA(image.Rect(0, 0, 128, 160))

	// Simple cross-fade with motion blur (lerp pixel positions)
	for y := 0; y < 160; y++ {
		for x := 0; x < 128; x++ {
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
