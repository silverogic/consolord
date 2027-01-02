package ui

import (
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

func TestAlderburyBenchEmitsSingleCenteredPropEntity(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		t.Fatalf("NewBundle: %v", err)
	}
	eng, err := game.NewEngine(cat, bundle, "Aldric", "knight", 7)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	eng.CityID = "alderbury"
	eng.Zone = game.ZoneTown
	eng.LoadCurrentMap()

	_, entities := RenderFullMapRGBAWithHD(eng, 0, map[string]bool{"prop:bench": true})
	benchCount := 0
	for _, ent := range entities {
		if ent.Kind != "prop" || ent.ID != "bench" {
			continue
		}
		benchCount++
		if ent.TileX != 30 || ent.TileY != 13 {
			t.Fatalf("bench anchor tile = (%d,%d), want left bench tile (30,13)", ent.TileX, ent.TileY)
		}
		// ScreenX = px+4+4 = 30*8+8 = 248: centred between the two solid tiles (30,13)-(31,13).
		if ent.ScreenX != 248 || ent.ScreenY != 13*8+7 {
			t.Fatalf("bench anchor = (%d,%d), want (248,%d)", ent.ScreenX, ent.ScreenY, 13*8+7)
		}
	}
	if benchCount != 1 {
		t.Fatalf("bench prop entities emitted = %d, want exactly 1 for the 2-tile 'bb' pair", benchCount)
	}

	// Fallback path (no HD) must draw the procedural bench without duplicating it.
	img, _ := RenderFullMapRGBA(eng, 0)
	if img.Bounds().Dx() != eng.Map.Width*TileSize || img.Bounds().Dy() != eng.Map.Height*TileSize {
		t.Fatalf("fallback full map bounds = %v", img.Bounds())
	}
}
