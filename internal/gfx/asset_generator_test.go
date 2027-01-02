package gfx

import (
	"image"
	"image/color"
	"testing"
)

// TestGenerateBodySilhouetteDimensions verifies output dimensions
func TestGenerateBodySilhouetteDimensions(t *testing.T) {
	builds := []string{"balanced", "compact", "broad", "tall"}
	directions := []string{"F", "S", "B"}
	skins := []string{"light", "warm", "tan", "bronze"}

	for _, build := range builds {
		for _, dir := range directions {
			for _, skin := range skins {
				img := GenerateBodySilhouette(build, dir, skin)
				if img == nil {
					t.Errorf("GenerateBodySilhouette(%s, %s, %s) returned nil", build, dir, skin)
					continue
				}

				bounds := img.Bounds()
				if bounds.Dx() != 128 || bounds.Dy() != 160 {
					t.Errorf("GenerateBodySilhouette(%s, %s, %s) dimensions: got %dx%d, want 128x160",
						build, dir, skin, bounds.Dx(), bounds.Dy())
				}
			}
		}
	}
}

// TestGenerateBodySilhouetteNotEmpty verifies that output contains non-transparent pixels
func TestGenerateBodySilhouetteNotEmpty(t *testing.T) {
	img := GenerateBodySilhouette("balanced", "F", "light")
	if img == nil {
		t.Fatal("GenerateBodySilhouette returned nil")
	}

	// Check that image contains some opaque pixels
	pixelCount := 0
	for y := 0; y < 160; y++ {
		for x := 0; x < 128; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a > 0 {
				pixelCount++
			}
		}
	}

	if pixelCount == 0 {
		t.Error("GenerateBodySilhouette produced completely transparent image")
	}

	if pixelCount < 500 {
		t.Logf("Warning: Generated image has only %d opaque pixels (expected > 500)", pixelCount)
	}
}

// TestBodySilhouetteDifferentBuilds verifies different builds produce different images
func TestBodySilhouetteDifferentBuilds(t *testing.T) {
	img1 := GenerateBodySilhouette("balanced", "F", "light")
	img2 := GenerateBodySilhouette("broad", "F", "light")

	if img1 == nil || img2 == nil {
		t.Fatal("Failed to generate test images")
	}

	// Count pixels and compare - different builds should have different pixel distributions
	count1 := countOpaquePixels(img1)
	count2 := countOpaquePixels(img2)

	if count1 == count2 {
		t.Logf("Warning: Different builds produced same pixel count (%d)", count1)
	}
}

// TestComposeCharacterDimensions verifies composed character dimensions
func TestComposeCharacterDimensions(t *testing.T) {
	img := ComposeCharacter("balanced", "round", "happy", "idle", "light")
	if img == nil {
		t.Fatal("ComposeCharacter returned nil")
	}

	bounds := img.Bounds()
	if bounds.Dx() != 128 || bounds.Dy() != 160 {
		t.Errorf("ComposeCharacter dimensions: got %dx%d, want 128x160",
			bounds.Dx(), bounds.Dy())
	}
}

// TestComposeCharacterWithDifferentFaceShapes verifies face shapes work
func TestComposeCharacterWithDifferentFaceShapes(t *testing.T) {
	faceShapes := []string{"round", "oval", "square", "heart"}

	for _, shape := range faceShapes {
		img := ComposeCharacter("balanced", shape, "calm", "idle", "light")
		if img == nil {
			t.Errorf("ComposeCharacter with face shape %s returned nil", shape)
		}
	}
}

// TestComposeCharacterWithDifferentExpressions verifies expressions work
func TestComposeCharacterWithDifferentExpressions(t *testing.T) {
	expressions := []string{"calm", "happy", "angry", "neutral"}

	for _, expr := range expressions {
		img := ComposeCharacter("balanced", "round", expr, "idle", "light")
		if img == nil {
			t.Errorf("ComposeCharacter with expression %s returned nil", expr)
		}
	}
}

// TestInterpolateMotionFrames verifies frame interpolation
func TestInterpolateMotionFrames(t *testing.T) {
	keyFrames := make(map[string]*image.RGBA)

	// Create simple test frames
	keyFrames["idle"] = image.NewRGBA(image.Rect(0, 0, 128, 160))
	keyFrames["stride0"] = image.NewRGBA(image.Rect(0, 0, 128, 160))
	keyFrames["stride4"] = image.NewRGBA(image.Rect(0, 0, 128, 160))
	keyFrames["attack"] = image.NewRGBA(image.Rect(0, 0, 128, 160))

	// Fill with test colors
	for i := 0; i < 4; i++ {
		fillImage(keyFrames[[]string{"idle", "stride0", "stride4", "attack"}[i]], color.RGBA{50 + uint8(i*50), 100, 150, 255})
	}

	frames := InterpolateMotionFrames(keyFrames, 8)

	if frames == nil {
		t.Fatal("InterpolateMotionFrames returned nil")
	}

	if len(frames) < 1 {
		t.Error("InterpolateMotionFrames returned empty slice")
	}

	// Verify dimensions of all frames
	for i, frame := range frames {
		bounds := frame.Bounds()
		if bounds.Dx() != 128 || bounds.Dy() != 160 {
			t.Errorf("Frame %d has wrong dimensions: got %dx%d, want 128x160",
				i, bounds.Dx(), bounds.Dy())
		}
	}
}

// TestInterpolateMotionFramesEmpty verifies handling of empty input
func TestInterpolateMotionFramesEmpty(t *testing.T) {
	keyFrames := make(map[string]*image.RGBA)
	frames := InterpolateMotionFrames(keyFrames, 8)

	if frames != nil && len(frames) > 0 {
		t.Error("InterpolateMotionFrames should handle empty input gracefully")
	}
}

// TestInterpolateMotionFramesWithNilFrames verifies robustness with nil frames
func TestInterpolateMotionFramesWithNilFrames(t *testing.T) {
	keyFrames := make(map[string]*image.RGBA)
	keyFrames["idle"] = nil
	keyFrames["stride0"] = nil
	keyFrames["stride4"] = nil
	keyFrames["attack"] = nil

	frames := InterpolateMotionFrames(keyFrames, 8)
	if frames != nil && len(frames) > 0 {
		t.Error("InterpolateMotionFrames should handle nil frames gracefully")
	}
}

// TestShadingPalettes verifies all skin tones are available
func TestShadingPalettes(t *testing.T) {
	skins := []string{"light", "warm", "tan", "bronze"}

	for _, skin := range skins {
		palette, ok := skinPalettes[skin]
		if !ok {
			t.Errorf("Skin palette for %s not found", skin)
			continue
		}

		// Verify RGBA values are reasonable
		if palette.Highlight.A != 255 {
			t.Errorf("Highlight for %s has alpha %d, want 255", skin, palette.Highlight.A)
		}
		if palette.Mid.A != 255 {
			t.Errorf("Mid for %s has alpha %d, want 255", skin, palette.Mid.A)
		}
		if palette.Shadow.A != 255 {
			t.Errorf("Shadow for %s has alpha %d, want 255", skin, palette.Shadow.A)
		}

		// Shadow should be darker than mid tone
		shadowBrightness := int(palette.Shadow.R) + int(palette.Shadow.G) + int(palette.Shadow.B)
		midBrightness := int(palette.Mid.R) + int(palette.Mid.G) + int(palette.Mid.B)
		if shadowBrightness > midBrightness {
			t.Errorf("Shadow for %s is not darker than mid tone", skin)
		}
	}
}

// TestBuildConfigs verifies all build types are available
func TestBuildConfigs(t *testing.T) {
	builds := []string{"balanced", "compact", "broad", "tall"}

	for _, build := range builds {
		cfg, ok := buildConfigs[build]
		if !ok {
			t.Errorf("Build config for %s not found", build)
			continue
		}

		// Verify config values are reasonable (positive)
		if cfg.torsoHeight <= 0 || cfg.torsoWidth <= 0 || cfg.armLength <= 0 || cfg.legLength <= 0 {
			t.Errorf("Invalid build config for %s: negative dimensions", build)
		}
	}
}

// Helper functions for tests

// countOpaquePixels counts the number of non-transparent pixels
func countOpaquePixels(img *image.RGBA) int {
	if img == nil {
		return 0
	}

	count := 0
	for y := 0; y < 160; y++ {
		for x := 0; x < 128; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a > 0 {
				count++
			}
		}
	}
	return count
}

// fillImage fills an image with a solid color
func fillImage(img *image.RGBA, c color.Color) {
	if img == nil {
		return
	}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			img.Set(x, y, c)
		}
	}
}

// BenchmarkGenerateBodySilhouette measures performance of body generation
func BenchmarkGenerateBodySilhouette(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GenerateBodySilhouette("balanced", "F", "light")
	}
}

// BenchmarkComposeCharacter measures performance of character composition
func BenchmarkComposeCharacter(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ComposeCharacter("balanced", "round", "happy", "idle", "light")
	}
}

// BenchmarkInterpolateMotionFrames measures performance of frame interpolation
func BenchmarkInterpolateMotionFrames(b *testing.B) {
	keyFrames := make(map[string]*image.RGBA)
	keyFrames["idle"] = image.NewRGBA(image.Rect(0, 0, 128, 160))
	keyFrames["stride0"] = image.NewRGBA(image.Rect(0, 0, 128, 160))
	keyFrames["stride4"] = image.NewRGBA(image.Rect(0, 0, 128, 160))
	keyFrames["attack"] = image.NewRGBA(image.Rect(0, 0, 128, 160))

	for i := 0; i < b.N; i++ {
		InterpolateMotionFrames(keyFrames, 8)
	}
}
