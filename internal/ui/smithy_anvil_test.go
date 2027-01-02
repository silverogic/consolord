package ui

import (
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

func TestSmithyAnvilEmitsHDPropEntityAndFallbackDraw(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		t.Fatalf("NewBundle: %v", err)
	}
	for _, cid := range []string{"alderbury", "eisenberg", "winchester"} {
		eng, err := game.NewEngine(cat, bundle, "Aldric", "knight", 7)
		if err != nil {
			t.Fatalf("NewEngine: %v", err)
		}
		eng.CityID = cid
		eng.Zone = game.ZoneTown
		eng.Time = game.TimeNoon
		eng.LoadCurrentMap()
		var ax, ay int
		found := false
		for y, row := range eng.Map.Tiles {
			for x, ch := range row {
				if ch == 'a' {
					ax, ay = x, y
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("%s town map missing anvil marker", cid)
		}

		// HD path: exactly one prop entity at the marker anchor, Y-sorted by ScreenY.
		eng.Map.PlayerX, eng.Map.PlayerY = ax, ay-1
		_, entities := RenderFullMapRGBAWithHD(eng, 0, map[string]bool{"prop:anvil": true})
		anvilCount := 0
		anvilIdx := -1
		playerIdx := -1
		for i, ent := range entities {
			if ent.Kind == "prop" && ent.ID == "anvil" {
				anvilCount++
				anvilIdx = i
				if ent.TileX != ax || ent.TileY != ay {
					t.Fatalf("%s anvil anchor tile = (%d,%d), want (%d,%d)", cid, ent.TileX, ent.TileY, ax, ay)
				}
				if ent.ScreenX != ax*TileSize+4 || ent.ScreenY != ay*TileSize+7 {
					t.Fatalf("%s anvil anchor = (%d,%d), want (%d,%d)", cid, ent.ScreenX, ent.ScreenY, ax*TileSize+4, ay*TileSize+7)
				}
			}
			if ent.Kind == "player" {
				playerIdx = i
			}
		}
		if anvilCount != 1 {
			t.Fatalf("%s anvil prop entities = %d, want exactly 1", cid, anvilCount)
		}
		if playerIdx < 0 || anvilIdx < 0 || playerIdx >= anvilIdx {
			t.Fatalf("%s player north of anvil (idx %d) should sort before anvil (idx %d)", cid, playerIdx, anvilIdx)
		}
		// Player standing directly south of the anvil must draw in front of it.
		eng.Map.PlayerX, eng.Map.PlayerY = ax, ay+1
		_, entities = RenderFullMapRGBAWithHD(eng, 0, map[string]bool{"prop:anvil": true})
		anvilIdx, playerIdx = -1, -1
		for i, ent := range entities {
			if ent.Kind == "prop" && ent.ID == "anvil" {
				anvilIdx = i
			}
			if ent.Kind == "player" {
				playerIdx = i
			}
		}
		if anvilIdx < 0 || playerIdx < 0 || playerIdx <= anvilIdx {
			t.Fatalf("%s player south of anvil (idx %d) should sort after anvil (idx %d)", cid, playerIdx, anvilIdx)
		}

		// Fallback (no HD) draws a procedural anvil at the marker tile.
		withAnvil, _ := RenderFullMapRGBA(eng, 0)
		// Temporarily clear the anvil marker and compare pixels inside its tile cell.
		eng.Map.Tiles[ay][ax] = '.'
		withoutAnvil, _ := RenderFullMapRGBA(eng, 0)
		eng.Map.Tiles[ay][ax] = 'a'
		diff := 0
		for y := ay * TileSize; y < ay*TileSize+TileSize; y++ {
			for x := ax * TileSize; x < ax*TileSize+TileSize; x++ {
				if withAnvil.RGBAAt(x, y) != withoutAnvil.RGBAAt(x, y) {
					diff++
				}
			}
		}
		if diff == 0 {
			t.Fatalf("%s fallback rendering did not draw the anvil marker", cid)
		}
	}
}
