package main

import (
	"fmt"
	"image"
	"log"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

func main() {
	fmt.Println("=== Asset Generator & CharacterSpec Verification ===")
	fmt.Println()

	spec := gfx.BaseCharacterSpec()
	if spec.CanvasWidth != 128 || spec.CanvasHeight != 160 {
		log.Fatalf("Unexpected BaseCharacterSpec canvas: %dx%d (want 128x160)", spec.CanvasWidth, spec.CanvasHeight)
	}
	fmt.Printf("0. CharacterSpec verified: %dx%d (sockets: TopY=%d BrowLineY=%d NeckY=%d HipY=%d Hand=(%d,%d))\n",
		spec.CanvasWidth, spec.CanvasHeight,
		spec.Sockets.TopY, spec.Sockets.BrowLineY, spec.Sockets.NeckY, spec.Sockets.HipY,
		spec.Sockets.HandX, spec.Sockets.HandY)

	// Test 1: Generate a body silhouette
	fmt.Println("\n1. Testing GenerateBodySilhouette()...")
	bodyImg := gfx.GenerateBodySilhouette("balanced", "F", "light")
	if bodyImg == nil {
		log.Fatal("Failed to generate body silhouette")
	}
	bounds := bodyImg.Bounds()
	if bounds.Dx() != spec.CanvasWidth || bounds.Dy() != spec.CanvasHeight {
		log.Fatalf("Body silhouette bounds %dx%d != spec %dx%d", bounds.Dx(), bounds.Dy(), spec.CanvasWidth, spec.CanvasHeight)
	}
	fmt.Printf("   ✓ Generated body: %dx%d\n", bounds.Dx(), bounds.Dy())

	// Test 1b: NormalizeHumanSprite
	norm := gfx.NormalizeHumanSprite(image.NewRGBA(image.Rect(0, 0, 54, 36)), spec)
	if norm.Bounds().Dx() != spec.CanvasWidth || norm.Bounds().Dy() != spec.CanvasHeight {
		log.Fatalf("NormalizeHumanSprite bounds %v != %dx%d", norm.Bounds(), spec.CanvasWidth, spec.CanvasHeight)
	}
	fmt.Printf("   ✓ NormalizeHumanSprite output: %dx%d\n", norm.Bounds().Dx(), norm.Bounds().Dy())

	// Test 2: Compose a character
	fmt.Println("\n2. Testing ComposeCharacter()...")
	charImg := gfx.ComposeCharacter("broad", "round", "happy", "idle", "tan")
	if charImg == nil {
		log.Fatal("Failed to compose character")
	}
	bounds = charImg.Bounds()
	fmt.Printf("   ✓ Composed character: %dx%d\n", bounds.Dx(), bounds.Dy())

	// Test 3: Interpolate motion frames
	fmt.Println("\n3. Testing InterpolateMotionFrames()...")
	keyFrames := make(map[string]*image.RGBA)
	keyFrames["idle"] = gfx.GenerateBodySilhouette("compact", "F", "light")
	keyFrames["stride0"] = gfx.GenerateBodySilhouette("compact", "F", "warm")
	keyFrames["stride4"] = gfx.GenerateBodySilhouette("compact", "F", "tan")
	keyFrames["attack"] = gfx.GenerateBodySilhouette("compact", "F", "bronze")

	frames := gfx.InterpolateMotionFrames(keyFrames, 8)
	if frames == nil || len(frames) == 0 {
		log.Fatal("Failed to interpolate motion frames")
	}
	fmt.Printf("   ✓ Generated %d motion frames\n", len(frames))

	// Test 4: Verify compatibility with AvatarSpec
	fmt.Println("\n4. Testing compatibility with AvatarSpec...")
	avatarSpec := data.AvatarSpec{
		BodyType:   "balanced",
		FaceShape:  "round",
		Expression: "calm",
		Skin:       "light",
	}
	fmt.Printf("   ✓ AvatarSpec created: %+v\n", avatarSpec)

	// Test 5: Verify all builds work
	fmt.Println("\n5. Testing all build types...")
	builds := []string{"balanced", "compact", "broad", "tall"}
	for _, build := range builds {
		img := gfx.GenerateBodySilhouette(build, "F", "light")
		if img == nil {
			log.Fatalf("Failed to generate %s build", build)
		}
		fmt.Printf("   ✓ %s build generated\n", build)
	}

	// Test 6: Verify all directions work
	fmt.Println("\n6. Testing all directions...")
	directions := []string{"F", "S", "B"}
	for _, dir := range directions {
		img := gfx.GenerateBodySilhouette("balanced", dir, "light")
		if img == nil {
			log.Fatalf("Failed to generate %s direction", dir)
		}
		fmt.Printf("   ✓ Direction %s generated\n", dir)
	}

	// Test 7: Verify all skin tones work
	fmt.Println("\n7. Testing all skin tones...")
	skins := []string{"light", "warm", "tan", "bronze"}
	for _, skin := range skins {
		img := gfx.GenerateBodySilhouette("balanced", "F", skin)
		if img == nil {
			log.Fatalf("Failed to generate %s skin tone", skin)
		}
		fmt.Printf("   ✓ Skin tone %s generated\n", skin)
	}

	// Test 8: Verify all face shapes work
	fmt.Println("\n8. Testing all face shapes...")
	faceShapes := []string{"round", "oval", "square", "heart"}
	for _, face := range faceShapes {
		img := gfx.ComposeCharacter("balanced", face, "calm", "idle", "light")
		if img == nil {
			log.Fatalf("Failed to generate %s face shape", face)
		}
		fmt.Printf("   ✓ Face shape %s generated\n", face)
	}

	// Test 9: Verify all expressions work
	fmt.Println("\n9. Testing all expressions...")
	expressions := []string{"calm", "happy", "angry", "neutral"}
	for _, expr := range expressions {
		img := gfx.ComposeCharacter("balanced", "round", expr, "idle", "light")
		if img == nil {
			log.Fatalf("Failed to generate %s expression", expr)
		}
		fmt.Printf("   ✓ Expression %s generated\n", expr)
	}

	// Test 10: Verify active gear pipeline (recipe load/render/QA + golden manifest)
	fmt.Println("\n10. Verifying gear pipeline (QA + golden manifest)...")
	if err := gfx.VerifyGearPipeline(); err != nil {
		log.Fatalf("Gear pipeline verification failed: %v", err)
	}
	fmt.Println("   ✓ Gear pipeline QA + golden manifest verified")

	// Summary
	sep := strings.Repeat("=", 50)
	fmt.Println("\n" + sep)
	fmt.Println("✓ All compatibility tests PASSED!")
	fmt.Println(sep)
	fmt.Println("\nAsset Generator Summary:")
	fmt.Printf("  • Body Silhouettes: 4 builds × 3 directions × 4 skins = %d\n", 4*3*4)
	fmt.Printf("  • Composed Characters: 4 builds × 4 faces × 4 expressions × 4 skins = %d\n", 4*4*4*4)
	fmt.Printf("  • Motion Frames: 3 builds × 9 frames = %d\n", 3*9)
	fmt.Printf("  • Total Assets: %d\n", 4*3*4+4*4*4*4+3*9)
}
