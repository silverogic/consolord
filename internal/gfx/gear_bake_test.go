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
