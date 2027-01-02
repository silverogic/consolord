package gfx

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestHeadgearSideGeneratorReproducesAssets verifies that the committed side
// PNGs are deterministic output of WriteHeadgearSideAssets (what
// `go run ./cmd/generate-hat-side` invokes), both across runs and against the
// embedded assets.
func TestHeadgearSideGeneratorReproducesAssets(t *testing.T) {
	dirA, dirB := t.TempDir(), t.TempDir()
	if n, err := WriteHeadgearSideAssets(dirA); err != nil || n != len(sideHeadgearIDs) {
		t.Fatalf("WriteHeadgearSideAssets(A) n=%d err=%v", n, err)
	}
	if _, err := WriteHeadgearSideAssets(dirB); err != nil {
		t.Fatalf("WriteHeadgearSideAssets(B): %v", err)
	}
	for _, id := range sideHeadgearIDs {
		name := id + "_side.png"
		rawA, err := os.ReadFile(filepath.Join(dirA, name))
		if err != nil {
			t.Fatal(err)
		}
		rawB, err := os.ReadFile(filepath.Join(dirB, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(rawA, rawB) {
			t.Errorf("%s generation is not deterministic across runs", name)
		}
		embedded, err := assetsFS.ReadFile("assets/sprites/paperdoll/head/" + name)
		if err != nil {
			t.Fatalf("embedded %s: %v", name, err)
		}
		genImg, err := png.Decode(bytes.NewReader(rawA))
		if err != nil {
			t.Fatalf("decode generated %s: %v", name, err)
		}
		embImg, err := png.Decode(bytes.NewReader(embedded))
		if err != nil {
			t.Fatalf("decode embedded %s: %v", name, err)
		}
		if genImg.Bounds() != embImg.Bounds() {
			t.Errorf("%s generated bounds %v != embedded %v", name, genImg.Bounds(), embImg.Bounds())
			continue
		}
		b := embImg.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				gr, gg, gb, ga := genImg.At(x, y).RGBA()
				er, eg, eb, ea := embImg.At(x, y).RGBA()
				if gr != er || gg != eg || gb != eb || ga != ea {
					t.Fatalf("%s differs from generator output at (%d,%d): run `go run ./cmd/generate-hat-side` and commit the PNG", name, x, y)
				}
			}
		}
	}
}
