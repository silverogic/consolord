package gfx

import (
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestGearItemIconsPrototype(t *testing.T) {
	// Gear-layer icon: bbox-cropped layer scaled into a 32x32 transparent canvas.
	icon, ok := RenderGearIcon("knight_plate", GearIconSize)
	if !ok {
		t.Fatal("RenderGearIcon(knight_plate) failed")
	}
	if icon.Bounds() != image.Rect(0, 0, 32, 32) {
		t.Fatalf("icon bounds = %v, want 32x32", icon.Bounds())
	}
	m := measureGearImage(icon)
	if m.OpaquePixels == 0 || m.SemiAlphaPixels != 0 {
		t.Fatalf("icon opaque=%d semi=%d", m.OpaquePixels, m.SemiAlphaPixels)
	}
	if m.BBoxMinX == 0 && m.BBoxMinY == 0 && m.BBoxMaxX == 31 && m.BBoxMaxY == 31 {
		t.Log("icon fills full box; check crop margin visually")
	}
	// Variant recipe IDs resolve to their own icons.
	vGold, ok := RenderGearIcon("knight_plate_gold", GearIconSize)
	if !ok {
		t.Fatal("RenderGearIcon(knight_plate_gold) failed")
	}
	if string(vGold.Pix) == string(icon.Pix) {
		t.Error("gold variant icon identical to base knight_plate icon")
	}

	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	// Armor / back / bag / boots use gear layers; head / weapon use PNG crops.
	for _, itemID := range []string{"plate_armor", "knight_cape_gear", "traveler_pack", "leather_boots_gear", "straw_hat_gear", "iron_sword", "iron_dagger"} {
		it, ok := cat.ItemByID[itemID]
		if !ok {
			t.Fatalf("missing item %q", itemID)
		}
		got, ok := RenderItemIcon(it, 48)
		if !ok {
			t.Errorf("RenderItemIcon(%s) failed", itemID)
			continue
		}
		if got.Bounds() != image.Rect(0, 0, 48, 48) {
			t.Errorf("%s icon bounds = %v, want 48x48", itemID, got.Bounds())
		}
		if measureGearImage(got).OpaquePixels == 0 {
			t.Errorf("%s icon empty", itemID)
		}
	}
	// Items without a visual mapping must report ok=false to preserve text-tag fallback.
	for _, itemID := range []string{"healing_potion", "silver_ring_gear", "chainmail"} {
		it, ok := cat.ItemByID[itemID]
		if !ok {
			t.Fatalf("missing item %q", itemID)
		}
		if _, ok := RenderItemIcon(it, GearIconSize); ok {
			t.Errorf("RenderItemIcon(%s) should be false (text-tag fallback)", itemID)
		}
	}
}

func TestGearPipelineEmitsIconsAndSheet(t *testing.T) {
	res, err := BuildGearPipeline(GearPipelineOptions{BodyTypes: []string{"balanced"}, Dirs: []string{"down"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Catalog.IconCount == 0 || len(res.Icons) != res.Catalog.IconCount {
		t.Fatalf("icon count mismatch: catalog=%d map=%d", res.Catalog.IconCount, len(res.Icons))
	}
	sheet, ok := res.Sheets["sheets/gear_icons.png"]
	if !ok || measureGearImage(sheet).OpaquePixels == 0 {
		t.Fatal("missing/empty sheets/gear_icons.png")
	}
	// Manifest includes icon PNG entries.
	if !containsLine(res.Manifest, "icons/plate_armor.png") {
		t.Error("manifest missing icons/plate_armor.png")
	}
	if !containsLine(res.Manifest, "sheets/gear_icons.png") {
		t.Error("manifest missing sheets/gear_icons.png")
	}
	if !containsLine(string(res.CatalogMD), "## Item Icons (P2-5 Prototype)") {
		t.Error("catalog.md missing icon section")
	}
}

func containsLine(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
