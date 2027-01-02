package ui

import (
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

func TestWorldSceneRGBAAllCitiesAndZones(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		t.Fatalf("NewBundle: %v", err)
	}
	eng, err := game.NewEngine(cat, bundle, "Aldric", "archer", 7)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	for _, city := range cat.Cities {
		eng.CityID = city.ID
		eng.Zone = game.ZoneTown
		eng.LoadCurrentMap()

		for _, tod := range []game.TimeOfDay{game.TimeNoon, game.TimeNight} {
			eng.Time = tod
			img, entities := RenderWorldSceneRGBA(eng, 240, 160, 1)
			if img.Bounds().Dx() != 240 || img.Bounds().Dy() != 160 {
				t.Fatalf("city %s unexpected bounds: %v", city.ID, img.Bounds())
			}
			if len(entities) == 0 {
				t.Fatalf("city %s expected at least player entity", city.ID)
			}
		}

		eng.Zone = game.ZoneWilds
		eng.LoadCurrentMap()
		img, entities := RenderWorldSceneRGBA(eng, 240, 160, 2)
		if img.Bounds().Dx() != 240 || len(entities) < 2 {
			t.Fatalf("wilds %s expected player and monster entities, got %d", city.ID, len(entities))
		}
	}

	eng.EnterTavern()
	tImg, tEnts := RenderWorldSceneRGBA(eng, 240, 160, 1)
	playerEnts, npcEnts := 0, 0
	for _, ent := range tEnts {
		switch ent.Kind {
		case "player":
			playerEnts++
		case "npc":
			npcEnts++
		}
	}
	if tImg.Bounds().Dx() != 240 || playerEnts != 1 || npcEnts < 1 {
		t.Fatalf("walkable tavern expected 240x160, 1 player + >=1 roster NPC entity, got %v / players=%d npcs=%d all=%d", tImg.Bounds(), playerEnts, npcEnts, len(tEnts))
	}

	fullTavern, _ := RenderFullMapRGBA(eng, 1)
	if fullTavern.Bounds().Dx() != eng.Map.Width*TileSize || fullTavern.Bounds().Dy() != eng.Map.Height*TileSize {
		t.Fatalf("unexpected full tavern bounds: %v", fullTavern.Bounds())
	}

	for _, city := range cat.Cities {
		eng.CityID = city.ID
		eng.Zone = game.ZoneTown
		eng.LoadCurrentMap()
		fullTown, _ := RenderFullMapRGBA(eng, 2)
		if fullTown.Bounds().Dx() != eng.Map.Width*TileSize || fullTown.Bounds().Dy() != eng.Map.Height*TileSize {
			t.Fatalf("city %s unexpected full town bounds: %v", city.ID, fullTown.Bounds())
		}
	}

	tavern := RenderTavernInteriorRGBA(1)
	if tavern.Bounds().Dx() != 44 || tavern.Bounds().Dy() != 30 {
		t.Fatalf("unexpected tavern interior bounds: %v", tavern.Bounds())
	}
}
