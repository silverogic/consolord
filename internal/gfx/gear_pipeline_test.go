package gfx

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestGearMatrixDeterministic(t *testing.T) {
	opts := GearPipelineOptions{BodyTypes: []string{"balanced", "compact"}, Dirs: []string{"right", "down", "up"}}
	r1, err := BuildGearPipeline(opts)
	if err != nil {
		t.Fatalf("build 1: %v", err)
	}
	r2, err := BuildGearPipeline(opts)
	if err != nil {
		t.Fatalf("build 2: %v", err)
	}
	if len(r1.Layers) != len(r2.Layers) || len(r1.Layers) == 0 {
		t.Fatalf("layer counts differ: %d vs %d", len(r1.Layers), len(r2.Layers))
	}
	for i := range r1.Layers {
		a, b := r1.Layers[i], r2.Layers[i]
		if a.RelPath != b.RelPath || !bytes.Equal(a.PNG, b.PNG) {
			t.Fatalf("layer %d non-deterministic: %s vs %s", i, a.RelPath, b.RelPath)
		}
	}
	if !bytes.Equal(r1.CatalogJSON, r2.CatalogJSON) {
		t.Fatalf("catalog.json non-deterministic")
	}
	if !bytes.Equal(r1.CatalogMD, r2.CatalogMD) {
		t.Fatalf("catalog.md non-deterministic")
	}
	if r1.Manifest != r2.Manifest {
		t.Fatalf("manifest non-deterministic")
	}
	if len(r1.Sheets) != len(r2.Sheets) {
		t.Fatalf("sheet count differs")
	}
	for name, im1 := range r1.Sheets {
		im2, ok := r2.Sheets[name]
		if !ok || im1.Bounds() != im2.Bounds() || !bytes.Equal(im1.Pix, im2.Pix) {
			t.Fatalf("sheet %s non-deterministic", name)
		}
	}
}

func TestGearPipelineQA(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatal(err)
	}
	rec := book.ByID["knight_plate"]

	mk := func(fill func(im *image.NRGBA)) *image.NRGBA {
		im := image.NewNRGBA(image.Rect(0, 0, 128, 160))
		fill(im)
		return im
	}
	hasCode := func(issues []GearQAIssue, code string) bool {
		for _, is := range issues {
			if is.Code == code {
				return true
			}
		}
		return false
	}

	// Empty layer -> coverage fail.
	empty := mk(func(im *image.NRGBA) {})
	issues := checkGearLayerQA(rec, empty, measureGearImage(empty))
	if !hasCode(issues, "coverage_empty") {
		t.Errorf("empty layer issues = %+v, want coverage_empty", issues)
	}

	// Pure black pixels -> outline violation.
	black := mk(func(im *image.NRGBA) {
		for y := 50; y < 100; y++ {
			for x := 40; x < 80; x++ {
				im.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 255})
			}
		}
	})
	issues = checkGearLayerQA(rec, black, measureGearImage(black))
	if !hasCode(issues, "pure_black_or_alpha") {
		t.Errorf("pure black issues = %+v, want pure_black_or_alpha", issues)
	}
	if !hasCode(issues, "palette_violation") {
		t.Errorf("pure black issues = %+v, want palette_violation", issues)
	}

	// Semi-transparent pixel -> outline/alpha violation.
	semi := mk(func(im *image.NRGBA) {
		im.SetNRGBA(64, 80, color.NRGBA{100, 120, 140, 128})
	})
	issues = checkGearLayerQA(rec, semi, measureGearImage(semi))
	if !hasCode(issues, "pure_black_or_alpha") {
		t.Errorf("semi-alpha issues = %+v, want pure_black_or_alpha", issues)
	}

	// Off-palette opaque color -> palette violation.
	off := mk(func(im *image.NRGBA) {
		for y := 50; y < 100; y++ {
			for x := 40; x < 80; x++ {
				c := color.NRGBA{10, 200, 10, 255}
				im.SetNRGBA(x, y, c)
			}
		}
	})
	issues = checkGearLayerQA(rec, off, measureGearImage(off))
	if !hasCode(issues, "palette_violation") {
		t.Errorf("off-palette issues = %+v, want palette_violation", issues)
	}

	// Full default matrix must be clean and cover every recipe x body x dir.
	res, err := BuildGearPipeline(DefaultGearPipelineOptions())
	if err != nil {
		t.Fatalf("BuildGearPipeline: %v", err)
	}
	wantLayers := len(book.ExpandedRecipes) * len(AllBodyTypes) * 3
	if len(res.Layers) != wantLayers {
		t.Errorf("layers = %d, want %d", len(res.Layers), wantLayers)
	}
	if res.QA.Failures != 0 || res.QA.Warnings != 0 {
		t.Errorf("baseline QA not clean: failures=%d warnings=%d issues=%+v", res.QA.Failures, res.QA.Warnings, res.QA.Issues)
	}
	if res.QA.PassedLayers != wantLayers {
		t.Errorf("passed layers = %d, want %d", res.QA.PassedLayers, wantLayers)
	}
}

func TestGearGoldenManifest(t *testing.T) {
	res, err := BuildGearPipeline(DefaultGearPipelineOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := CompareGearManifest(res.Manifest, locateRepoFile("testdata/gear_manifest.sha256")); err != nil {
		t.Fatalf("gear golden manifest mismatch: %v", err)
	}
}

func TestGearCatalogIncludesBaselineSections(t *testing.T) {
	res, err := BuildGearPipeline(GearPipelineOptions{BodyTypes: []string{"balanced"}, Dirs: []string{"right", "down", "up"}})
	if err != nil {
		t.Fatal(err)
	}
	md := string(res.CatalogMD)
	for _, want := range []string{
		"# Consolord Gear Asset Catalog (P2 Variants)",
		"## QA Summary",
		"## QA Checklist",
		"## Variants",
		"`guard_uniform_winchester`",
		"`knight_plate_gold`",
		"`tavern_overalls_worn`",
		"## Layers — Recipe / Tone / Direction / Fit Baseline",
		"## Body-Type Fit Metrics",
		"## Gear Palette Tokens",
		"## Pipeline Code Map",
		"## Automated Tests",
		"`knight_plate`",
		"`bishop_robe`",
		"`tavern_overalls`",
		"`miller_tunic_bottom`",
		"`smith_apron_bottom`",
		"TestGearBindingsComplete",
		"TestGearVariantBudget",
	} {
		if !bytes.Contains([]byte(md), []byte(want)) {
			t.Errorf("catalog.md missing %q", want)
		}
	}
	if res.Catalog.RecipeCount == 0 || res.Catalog.TokenCount == 0 {
		t.Fatalf("catalog counts invalid: recipes=%d tokens=%d", res.Catalog.RecipeCount, res.Catalog.TokenCount)
	}
}
