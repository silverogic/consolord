package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/silverogic/consolord/internal/gfx"
)

func main() {
	outputDir := flag.String("output", "./test-assets", "Output directory for generated assets")
	normalizeDir := flag.String("normalize-dir", "", "If set, normalize matching PNGs in this directory to CharacterSpec (128x160)")
	generateBaseDir := flag.String("generate-base-sheets", "", "If set, regenerate all 128x160 base*.png sheets from the engine into this directory")
	generateGearDir := flag.String("generate-gear", "", "If set, bake all YAML procedural 6-slot gear recipes into 128x160 PNGs in this directory")
	generateHairBeardDir := flag.String("generate-hair-beard", "", "If set, bake all procedural 128x160 hair, beard, and face PNGs into this directory")
	bodyType := flag.String("bodytype", "balanced", "Body type for generation: balanced, compact, broad, tall, or all")
	exportProofDir := flag.String("export-proof", "", "If set, export front/side/walk 128x160 preview PNGs into this directory")
	prefix := flag.String("prefix", "base", "Filename prefix filter for -normalize-dir (empty = all PNGs)")
	flag.Parse()

	spec := gfx.BaseCharacterSpec()
	handled := false
	if *generateHairBeardDir != "" {
		bt := strings.ToLower(strings.TrimSpace(*bodyType))
		if bt == "all" {
			total := 0
			for _, b := range gfx.AllBodyTypes {
				sub := filepath.Join(*generateHairBeardDir, b)
				n, err := gfx.BakeAllHairBeardAssets(sub, b)
				if err != nil {
					log.Fatalf("BakeAllHairBeardAssets(%s) failed: %v", b, err)
				}
				log.Printf("Baked %d %dx%d %s hair/beard/face PNGs in %s\n", n, spec.CanvasWidth, spec.CanvasHeight, b, sub)
				total += n
			}
			log.Printf("Total 4-body-type baked hair/beard/face PNGs: %d\n", total)
		} else {
			n, err := gfx.BakeAllHairBeardAssets(*generateHairBeardDir, bt)
			if err != nil {
				log.Fatalf("BakeAllHairBeardAssets(%s) failed: %v", bt, err)
			}
			log.Printf("Baked %d %dx%d %s hair/beard/face PNGs in %s\n", n, spec.CanvasWidth, spec.CanvasHeight, bt, *generateHairBeardDir)
		}
		handled = true
	}
	if *generateGearDir != "" {
		bt := strings.ToLower(strings.TrimSpace(*bodyType))
		if bt == "all" {
			total := 0
			for _, b := range gfx.AllBodyTypes {
				sub := filepath.Join(*generateGearDir, b)
				n, err := gfx.BakeAllGearAssets(sub, b)
				if err != nil {
					log.Fatalf("BakeAllGearAssets(%s) failed: %v", b, err)
				}
				log.Printf("Baked %d %dx%d %s gear PNGs in %s\n", n, spec.CanvasWidth, spec.CanvasHeight, b, sub)
				total += n
			}
			log.Printf("Total 4-body-type baked gear PNGs: %d\n", total)
		} else {
			n, err := gfx.BakeAllGearAssets(*generateGearDir, bt)
			if err != nil {
				log.Fatalf("BakeAllGearAssets(%s) failed: %v", bt, err)
			}
			log.Printf("Baked %d %dx%d %s gear PNGs in %s\n", n, spec.CanvasWidth, spec.CanvasHeight, bt, *generateGearDir)
		}
		handled = true
	}
	if *generateBaseDir != "" {
		bt := strings.ToLower(strings.TrimSpace(*bodyType))
		if bt == "all" {
			total := 0
			for _, b := range gfx.AllBodyTypes {
				sub := filepath.Join(*generateBaseDir, b)
				n, err := gfx.GenerateBaseSheetsForBody(sub, b)
				if err != nil {
					log.Fatalf("GenerateBaseSheetsForBody(%s) failed: %v", b, err)
				}
				log.Printf("Generated %d %dx%d %s base sheets in %s\n", n, spec.CanvasWidth, spec.CanvasHeight, b, sub)
				total += n
			}
			log.Printf("Total 4-body-type sheets generated: %d\n", total)
		} else {
			n, err := gfx.GenerateBaseSheetsForBody(*generateBaseDir, bt)
			if err != nil {
				log.Fatalf("GenerateBaseSheetsForBody(%s) failed: %v", bt, err)
			}
			log.Printf("Generated %d %dx%d %s base sheets in %s\n", n, spec.CanvasWidth, spec.CanvasHeight, bt, *generateBaseDir)
		}
		handled = true
	}
	if *normalizeDir != "" {
		if err := normalizeDirectory(*normalizeDir, *prefix, spec); err != nil {
			log.Fatalf("Normalization failed: %v", err)
		}
		handled = true
	}
	if *exportProofDir != "" {
		paths, err := gfx.ExportBasePreviewProof(*exportProofDir)
		if err != nil {
			log.Fatalf("ExportBasePreviewProof failed: %v", err)
		}
		for _, p := range paths {
			log.Printf("Exported proof: %s\n", p)
		}
		handled = true
	}
	if handled {
		return
	}

	// Create output directory
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	log.Printf("Generating %dx%d assets (CharacterSpec) to: %s\n", spec.CanvasWidth, spec.CanvasHeight, *outputDir)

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

// normalizeDirectory converts matching PNGs in dir to the canonical CharacterSpec (128x160) size.
func normalizeDirectory(dir, prefix string, spec gfx.CharacterSpec) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	converted, skipped := 0, 0
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".png") {
			continue
		}
		if prefix != "" && name != prefix+".png" && !strings.HasPrefix(name, prefix+"_") {
			continue
		}
		full := filepath.Join(dir, name)
		f, err := os.Open(full)
		if err != nil {
			return err
		}
		src, err := png.Decode(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
		if src.Bounds().Dx() == spec.CanvasWidth && src.Bounds().Dy() == spec.CanvasHeight {
			skipped++
			continue
		}
		dst := gfx.NormalizeHumanSprite(src, spec)
		out, err := os.Create(full)
		if err != nil {
			return err
		}
		if err := png.Encode(out, dst); err != nil {
			out.Close()
			return err
		}
		out.Close()
		converted++
	}
	log.Printf("Normalized %d PNGs (%d already %dx%d) in %s\n", converted, skipped, spec.CanvasWidth, spec.CanvasHeight, dir)
	return nil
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
