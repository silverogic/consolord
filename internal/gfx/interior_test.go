package gfx

import (
	"image/color"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func interiorTestMap(rows []string) *game.TileMap {
	tm := &game.TileMap{Width: len([]rune(rows[0])), Height: len(rows)}
	tm.Tiles = make([][]rune, tm.Height)
	tm.BaseTiles = make([][]rune, tm.Height)
	for y, r := range rows {
		tm.Tiles[y] = []rune(r)
		tm.BaseTiles[y] = []rune(r)
	}
	return tm
}

func lum(c color.RGBA) int { return int(c.R) + int(c.G) + int(c.B) }

func TestRenderHDInteriorTavern(t *testing.T) {
	img := RenderHDInteriorRGBA(interiorTestMap(game.TavernInteriorRows()), game.ZoneTavern)
	if img.Bounds().Dx() != 22*HDTilePx || img.Bounds().Dy() != 11*HDTilePx {
		t.Fatalf("unexpected interior size %v", img.Bounds())
	}
	// North wall tile: plaster field above the wainscot (tx=3 avoids timber posts)
	plaster := img.RGBAAt(3*HDTilePx+16, 10)
	if plaster.R < 150 || plaster.G < 140 || plaster.R <= plaster.B {
		t.Fatalf("expected warm plaster north wall, got %v", plaster)
	}
	// Floor tile centre: warm oak-brown tone
	floor := img.RGBAAt(16*HDTilePx+16, 5*HDTilePx+16)
	if floor.G >= floor.R || floor.R < 60 {
		t.Fatalf("expected oak-brown floor, got %v", floor)
	}
	// Rug tile has crimson
	rug := img.RGBAAt(8*HDTilePx+16, 5*HDTilePx+16)
	if rug.R <= rug.G || rug.R < 100 {
		t.Fatalf("expected crimson rug, got %v", rug)
	}
	// Exit doorway centre tile: oak door leaf (warm R>G>B) low on the tile
	door := img.RGBAAt(10*HDTilePx+16, 10*HDTilePx+28)
	if !(door.R > door.G && door.G > door.B) {
		t.Fatalf("expected oak door leaf, got %v", door)
	}
	// Vignette: corner darker than centre
	corner := img.RGBAAt(2, img.Bounds().Dy()-2)
	mid := img.RGBAAt(img.Bounds().Dx()/2, img.Bounds().Dy()/2)
	if lum(corner) > lum(mid)+40 {
		t.Fatalf("expected vignetted corner darker than centre: corner=%v mid=%v", corner, mid)
	}
}

func TestRenderHDInteriorChapel(t *testing.T) {
	img := RenderHDInteriorRGBA(interiorTestMap(game.ChapelInteriorRows()), game.ZoneChapel)
	if img.Bounds().Dx() != 22*HDTilePx || img.Bounds().Dy() != 11*HDTilePx {
		t.Fatalf("unexpected interior size %v", img.Bounds())
	}
	// North wall tx=2 (no buttress/window): coursed limestone ashlar
	stone := img.RGBAAt(2*HDTilePx+16, 0*HDTilePx+16)
	if stone.R > 200 && stone.G > 190 {
		t.Fatalf("expected ashlar stone wall, got %v", stone)
	}
	// Stained-glass window tile tx=4: contains cobalt or gold pane
	win := img.RGBAAt(4*HDTilePx+11, 0*HDTilePx+10)
	if !(win.B > win.R+30 || win.R > 180) {
		t.Fatalf("expected stained-glass colour, got %v", win)
	}
	// Flagstone floor: checkered light/dark across adjacent tiles
	a := img.RGBAAt(3*HDTilePx+16, 5*HDTilePx+16)
	b := img.RGBAAt(4*HDTilePx+16, 5*HDTilePx+16)
	if lum(a) == lum(b) {
		t.Fatalf("expected checkerboard floor variation: %v vs %v", a, b)
	}
}

func TestRenderHDInteriorDeterministic(t *testing.T) {
	rows := game.TavernInteriorRows()
	a := RenderHDInteriorRGBA(interiorTestMap(rows), game.ZoneTavern)
	b := RenderHDInteriorRGBA(interiorTestMap(rows), game.ZoneTavern)
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			t.Fatal("interior render is not deterministic")
		}
	}
	// Unknown zone renders a blank-safe image
	blank := RenderHDInteriorRGBA(interiorTestMap(rows), game.ZoneWilds)
	if blank.Bounds().Empty() {
		t.Fatal("expected non-empty fallback interior image")
	}
}
