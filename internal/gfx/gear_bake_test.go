package gfx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestGearBakeMatrixMatchesPipeline(t *testing.T) {
	dir1 := filepath.Join(t.TempDir(), "a")
	dir2 := filepath.Join(t.TempDir(), "b")
	n1, err := BakeGearMatrix(dir1, "balanced")
	if err != nil {
		t.Fatalf("BakeGearMatrix 1: %v", err)
	}
	n2, err := BakeGearMatrix(dir2, "balanced")
	if err != nil {
		t.Fatalf("BakeGearMatrix 2: %v", err)
	}
	if n1 != n2 || n1 == 0 {
		t.Fatalf("bake counts differ/empty: %d vs %d", n1, n2)
	}
	// Delegation wrapper must produce the same count.
	dir3 := filepath.Join(t.TempDir(), "c")
	n3, err := BakeAllGearAssets(dir3, "balanced")
	if err != nil || n3 != n1 {
		t.Fatalf("BakeAllGearAssets delegation = %d err=%v, want %d", n3, err, n1)
	}
	book, _ := data.LoadGearRecipes()
	want := len(book.ExpandedRecipes) * 3
	if n1 != want {
		t.Errorf("baked layers = %d, want %d (expanded recipes x 3 dirs)", n1, want)
	}
	// Variant PNGs are present in the baked layout.
	for _, p := range []string{
		filepath.Join("top", "knight_plate_gold_down.png"),
		filepath.Join("full_body", "guard_uniform_winchester_down.png"),
		filepath.Join("cape", "pack_traveler_up.png"),
	} {
		raw, err := os.ReadFile(filepath.Join(dir1, p))
		if err != nil || len(raw) == 0 {
			t.Errorf("baked variant missing %s: %v", p, err)
		}
	}
}

// TestGearLegacyPNGMigrationPolicy locks the P2-3 migration contract:
// legacy outfit/back PNGs are gone, their 8 outfits are recipe-backed,
// walking_cane is embedded as a weapon PNG, and only head/weapon PNGs remain.
func TestGearLegacyPNGMigrationPolicy(t *testing.T) {
	if err := VerifyGearAssetPolicy(); err != nil {
		t.Fatalf("VerifyGearAssetPolicy: %v", err)
	}
	entries, err := assetsFS.ReadDir("assets/sprites/paperdoll")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		if e.IsDir() {
			got = append(got, e.Name())
		}
	}
	if len(got) != 2 || got[0] != "head" || got[1] != "weapon" {
		t.Fatalf("embedded paperdoll dirs = %v, want [head weapon]", got)
	}
	for _, legacy := range []string{"outfit", "back", "body", "face"} {
		p := filepath.Join("assets", "sprites", "paperdoll", legacy)
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("legacy paperdoll dir %s must not exist on disk (err=%v)", p, err)
		}
	}

	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range legacyOutfitPNGIDs {
		r, ok := book.ByID[id]
		if !ok {
			t.Errorf("legacy outfit %q has no replacement recipe", id)
			continue
		}
		im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, BaseCharacterSpec())
		if measureGearImage(im).OpaquePixels == 0 {
			t.Errorf("legacy outfit replacement %q rendered empty", id)
		}
		// Replacement must pass the same layer QA as every other recipe.
		for _, is := range checkGearLayerQA(r, im, measureGearImage(im)) {
			if is.Severity == "fail" {
				t.Errorf("legacy outfit replacement %q QA failed: %+v", id, is)
			}
		}
	}

	// walking_cane weapon PNG must be embedded, non-empty, and 128x160.
	raw, err := assetsFS.ReadFile("assets/sprites/paperdoll/weapon/walking_cane.png")
	if err != nil || len(raw) == 0 {
		t.Fatalf("walking_cane.png missing from embedded assets: %v", err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode walking_cane.png: %v", err)
	}
	if im.Bounds().Dx() != PaperDollW || im.Bounds().Dy() != PaperDollH {
		t.Errorf("walking_cane.png bounds = %v, want %dx%d", im.Bounds(), PaperDollW, PaperDollH)
	}

	// Back/bag policy: legacy back IDs resolve to pack cape variants, not PNGs.
	b, err := data.LoadGearBindings()
	if err != nil {
		t.Fatal(err)
	}
	for legacy, want := range map[string]string{
		"knight_cape":   "crimson_cloak",
		"traveler_pack": "pack_traveler",
		"merchant_pack": "pack_merchant",
	} {
		gotID := b.NormalizeBackID(legacy)
		if gotID != want {
			t.Errorf("back alias %q -> %q, want %q", legacy, gotID, want)
		}
		r, ok := book.ByID[gotID]
		if !ok || r.Slot != "cape" {
			t.Errorf("back alias target %q missing/not cape", gotID)
		}
	}
}

func TestGearAssetPolicyDetectsUnexpectedLayout(t *testing.T) {
	// Synthetic guard: the policy list must stay aligned with embedded files.
	if len(requiredEmbeddedHeadWeapons["head"]) == 0 || len(requiredEmbeddedHeadWeapons["weapon"]) == 0 {
		t.Fatal("asset policy lists must not be empty")
	}
	foundCane := false
	for _, n := range requiredEmbeddedHeadWeapons["weapon"] {
		if n == "walking_cane" {
			foundCane = true
		}
	}
	if !foundCane {
		t.Error("asset policy weapon list must include walking_cane")
	}
}
