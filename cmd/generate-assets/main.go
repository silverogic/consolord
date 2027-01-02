package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/gfx"
)

func main() {
	outputDir := flag.String("output", "./test-assets", "Output directory for generated assets")
	flag.Parse()

	// Create output directory
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	log.Printf("Generating assets to: %s\n", *outputDir)

	// Task 1: Generate body silhouettes for all builds and directions
	log.Println("\n=== Task 1: Generating Body Silhouettes ===")
	generateBodySilhouettes(*outputDir)

	// Task 2: Compose characters with heads
	log.Println("\n=== Task 2: Composing Characters ===")
	composeCharacters(*outputDir)

	// Task 3: Generate motion frames (interpolation demo)
	log.Println("\n=== Task 3: Generating Motion Frames ===")
	generateMotionFrames(*outputDir)

	log.Println("\n✓ Asset generation complete!")
}

// generateBodySilhouettes creates silhouettes for all builds
func generateBodySilhouettes(outputDir string) {
	bodyDir := filepath.Join(outputDir, "body_silhouettes")
	os.MkdirAll(bodyDir, 0755)

	builds := []string{"balanced", "compact", "broad", "tall"}
	directions := []string{"F", "S", "B"}
	skins := []string{"light", "warm", "tan", "bronze"}

	for _, build := range builds {
		for _, dir := range directions {
			for _, skin := range skins {
				filename := fmt.Sprintf("body_%s_%s_%s.png", build, dirName(dir), skin)
				filepath := filepath.Join(bodyDir, filename)

				img := gfx.GenerateBodySilhouette(build, dir, skin)
				if img == nil {
					log.Printf("ERROR: Failed to generate %s\n", filename)
					continue
				}

				f, err := os.Create(filepath)
				if err != nil {
					log.Printf("ERROR creating %s: %v\n", filename, err)
					continue
				}
				defer f.Close()

				if err := png.Encode(f, img); err != nil {
					log.Printf("ERROR encoding %s: %v\n", filename, err)
					continue
				}

				log.Printf("✓ Generated: %s\n", filename)
			}
		}
	}

	log.Printf("Total body silhouettes: %d\n", len(builds)*len(directions)*len(skins))
}

// composeCharacters creates full characters with heads and expressions
func composeCharacters(outputDir string) {
	charDir := filepath.Join(outputDir, "composed_characters")
	os.MkdirAll(charDir, 0755)

	builds := []string{"balanced", "compact", "broad", "tall"}
	faceShapes := []string{"round", "oval", "square", "heart"}
	expressions := []string{"calm", "happy", "angry", "neutral"}
	skins := []string{"light", "warm", "tan", "bronze"}

	count := 0
	for _, build := range builds {
		for _, face := range faceShapes {
			for _, expr := range expressions {
				for _, skin := range skins {
					filename := fmt.Sprintf("char_%s_%s_%s_%s.png", build, face, expr, skin)
					filepath := filepath.Join(charDir, filename)

					img := gfx.ComposeCharacter(build, face, expr, "idle", skin)
					if img == nil {
						log.Printf("ERROR: Failed to compose %s\n", filename)
						continue
					}

					f, err := os.Create(filepath)
					if err != nil {
						log.Printf("ERROR creating %s: %v\n", filename, err)
						continue
					}
					defer f.Close()

					if err := png.Encode(f, img); err != nil {
						log.Printf("ERROR encoding %s: %v\n", filename, err)
						continue
					}

					count++
					if count%8 == 0 {
						log.Printf("✓ Generated %d characters...\n", count)
					}
				}
			}
		}
	}

	log.Printf("Total characters: %d\n", count)
}

// generateMotionFrames creates interpolated animation frames
func generateMotionFrames(outputDir string) {
	motionDir := filepath.Join(outputDir, "motion_sequences")
	os.MkdirAll(motionDir, 0755)

	builds := []string{"balanced", "compact", "broad"}
	skin := "light"

	for _, build := range builds {
		// Create key frames for this build
		keyFrames := make(map[string]*image.RGBA)

		poses := []string{"idle", "stride0", "stride4", "attack"}
		for _, p := range poses {
			// Generate key pose frame
			// For this demo, we'll use the same body in different "poses"
			// In production, this would use actual animation key frames
			keyFrames[p] = gfx.GenerateBodySilhouette(build, "F", skin)
		}

		// Interpolate frames (this would generate stride1-7)
		interpolated := gfx.InterpolateMotionFrames(keyFrames, 8)

		// Save sequence
		for i, frame := range interpolated {
			filename := fmt.Sprintf("motion_%s_frame%02d.png", build, i)
			filepath := filepath.Join(motionDir, filename)

			// Convert image.RGBA to *image.RGBA for encoding
			framePtr := &frame

			f, err := os.Create(filepath)
			if err != nil {
				log.Printf("ERROR creating %s: %v\n", filename, err)
				continue
			}
			defer f.Close()

			if err := png.Encode(f, framePtr); err != nil {
				log.Printf("ERROR encoding %s: %v\n", filename, err)
				continue
			}

			log.Printf("✓ Generated: %s\n", filename)
		}
	}

	log.Println("Motion frame sequences complete!")
}

// dirName converts direction codes to names
func dirName(dir string) string {
	switch dir {
	case "F":
		return "front"
	case "S":
		return "side"
	case "B":
		return "back"
	default:
		return "unknown"
	}
}
