package ui

import (
	"image/color"
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

func TestAllEmbeddedSpritesRender(t *testing.T) {
	cases := []struct {
		cat string
		id  string
	}{
		{"classes", "knight"},
		{"classes", "merchant"},
		{"classes", "archer"},
		{"classes", "mage"},
		{"npcs", "innkeeper"},
		{"monsters", "slime"},
		{"monsters", "wolf"},
		{"monsters", "goblin"},
		{"monsters", "rock_golem"},
		{"monsters", "pirate"},
		{"monsters", "sea_serpent"},
		{"monsters", "skeleton"},
		{"monsters", "dark_knight"},
		{"monsters", "bandit"},
	}

	for _, tc := range cases {
		out := RenderSprite(tc.cat, tc.id)
		if out == "" {
			t.Fatalf("sprite %s/%s rendered empty", tc.cat, tc.id)
		}
		if !strings.Contains(out, "▀") && !strings.Contains(out, "▄") {
			t.Fatalf("sprite %s/%s missing half-block characters", tc.cat, tc.id)
		}
	}

	flash := RenderSpriteFlash("classes", "knight", color.RGBA{R: 255, G: 60, B: 60, A: 255}, 0.55)
	if flash == "" || !strings.Contains(flash, "\x1b[38;2;") {
		t.Fatalf("expected truecolor ANSI flash sprite")
	}
}

func TestUnifiedPixelFramebufferAllCitiesAndZones(t *testing.T) {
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

		// Test daytime and nighttime (lit windows + torchlight)
		for _, tod := range []game.TimeOfDay{game.TimeNoon, game.TimeNight} {
			eng.Time = tod
			out := RenderWorldView(eng, 64, 18, 1, false, 1)
			if !strings.Contains(out, "▀") {
				t.Fatalf("city %s tod %d missing half-block output", city.ID, tod)
			}
			lines := strings.Split(out, "\n")
			if len(lines) != 18 {
				t.Fatalf("city %s expected 18 terminal rows, got %d", city.ID, len(lines))
			}
		}

		// Test wilds zone with overworld monsters & trees
		eng.Zone = game.ZoneWilds
		eng.LoadCurrentMap()
		out := RenderWorldView(eng, 64, 18, 2, true, 0)
		if !strings.Contains(out, "▀") {
			t.Fatalf("wilds %s missing half-block output", city.ID)
		}
	}
}
