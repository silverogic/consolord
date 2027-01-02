package gfx

import (
	"image"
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
	if img.Bounds().Dx() != 35*HDTilePx || img.Bounds().Dy() != 14*HDTilePx {
		t.Fatalf("unexpected interior size %v", img.Bounds())
	}
	// North wall tile: plaster field above the wainscot (tx=3 avoids timber posts)
	plaster := img.RGBAAt(3*HDTilePx+16, 10)
	if plaster.R < 150 || plaster.G < 140 || plaster.R <= plaster.B {
		t.Fatalf("expected warm plaster north wall, got %v", plaster)
	}
	// Floor tile centre: warm oak-brown tone (clear of the central rug)
	floor := img.RGBAAt(22*HDTilePx+16, 6*HDTilePx+16)
	if floor.G >= floor.R || floor.R < 60 {
		t.Fatalf("expected oak-brown floor, got %v", floor)
	}
	// Rug tile has crimson
	rug := img.RGBAAt(11*HDTilePx+16, 5*HDTilePx+16)
	if rug.R <= rug.G || rug.R < 100 {
		t.Fatalf("expected crimson rug, got %v", rug)
	}
	// Exit doorway centre tile: oak door leaf (warm R>G>B) low on the tile
	door := img.RGBAAt(13*HDTilePx+16, 13*HDTilePx+28)
	if !(door.R > door.G && door.G > door.B) {
		t.Fatalf("expected oak door leaf, got %v", door)
	}
	// Side bedroom floor uses the same oak floorboards, and its top wall is a
	// timber/plaster interior wall without exterior windows or back-bar.
	sideFloor := img.RGBAAt(29*HDTilePx+16, 7*HDTilePx+16)
	if sideFloor.G >= sideFloor.R || sideFloor.R < 60 {
		t.Fatalf("expected oak-brown side-room floor, got %v", sideFloor)
	}
	sideWall := img.RGBAAt(29*HDTilePx+16, 3*HDTilePx+10)
	if sideWall.R < 140 || sideWall.G < 120 || sideWall.R <= sideWall.B {
		t.Fatalf("expected warm plaster side-room wall, got %v", sideWall)
	}
	// Partition wall tile (x=27, y=4) is solid interior wall art, not floor.
	partition := img.RGBAAt(27*HDTilePx+16, 4*HDTilePx+8)
	if partition.G >= partition.R {
		t.Fatalf("expected plaster/wood partition wall, got %v", partition)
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

func countProps(props []InteriorProp, id string) int {
	n := 0
	for _, p := range props {
		if p.ID == id {
			n++
		}
	}
	return n
}

func findProp(props []InteriorProp, id string) (InteriorProp, bool) {
	for _, p := range props {
		if p.ID == id {
			return p, true
		}
	}
	return InteriorProp{}, false
}

func TestInteriorPropsTavernLayout(t *testing.T) {
	tm := interiorTestMap(game.TavernInteriorRows())
	props := InteriorProps(tm, game.ZoneTavern)

	want := map[string]int{
		"tavern_hearth": 1, // F
		"tavern_bar":    1, // 5-tile K run -> one centered counter
		"tavern_bed":    1, // 2-tile R run in the side bedroom -> one bed
		"tavern_table":  5, // t
		"barrel":        4, // O
		"planter":       5, // f
	}
	for id, n := range want {
		if got := countProps(props, id); got != n {
			t.Fatalf("tavern prop %s count = %d, want %d", id, got, n)
		}
	}
	for i := 1; i < len(props); i++ {
		if props[i].FootY < props[i-1].FootY {
			t.Fatalf("props not sorted by FootY: %v then %v", props[i-1], props[i])
		}
	}
	hearth, _ := findProp(props, "tavern_hearth")
	if hearth.FootX != 3*HDTilePx+16 || hearth.FootY != 1*HDTilePx+30 || hearth.TargetH != 84 {
		t.Fatalf("unexpected hearth spec: %+v", hearth)
	}
	bar, _ := findProp(props, "tavern_bar")
	if bar.FootX != 400 || bar.FootY != 1*HDTilePx+30 {
		t.Fatalf("expected bar centered across 5-tile K run at x=400, got %+v", bar)
	}
	bed, _ := findProp(props, "tavern_bed")
	if bed.TileX != 30 || bed.TileY != 5 || bed.FootX != 30*HDTilePx+16 || bed.FootY != 5*HDTilePx+30 {
		t.Fatalf("expected bed anchored at bottom of 2-tile side-room R run (30,5), got %+v", bed)
	}
	// Y-sort invariant around the centre table t(13,6): a player north of the
	// table draws behind it, a player south draws in front of it.
	tableAt13, found := (InteriorProp{}), false
	for _, p := range props {
		if p.ID == "tavern_table" && p.TileX == 13 && p.TileY == 6 {
			tableAt13, found = p, true
		}
	}
	if !found {
		t.Fatal("expected tavern_table at tile (13,6)")
	}
	if tableAt13.FootY != 6*HDTilePx+30 {
		t.Fatalf("unexpected table baseline: %v", tableAt13.FootY)
	}
	playerBehindY := float64(5*HDTilePx + 30)
	playerFrontY := float64(7*HDTilePx + 30)
	if !(playerBehindY < tableAt13.FootY && tableAt13.FootY < playerFrontY) {
		t.Fatalf("centre table Y-sort invariants broken: behind=%v table=%v front=%v", playerBehindY, tableAt13.FootY, playerFrontY)
	}
	// Bed Y-sort invariant: player standing in the doorway row (y=6) in front of
	// the bed draws in front; a player north of the bed draws behind it.
	bedBehindY := float64(4*HDTilePx + 30)
	bedFrontY := float64(6*HDTilePx + 30)
	if !(bedBehindY < bed.FootY && bed.FootY < bedFrontY) {
		t.Fatalf("side-room bed Y-sort invariants broken: behind=%v bed=%v front=%v", bedBehindY, bed.FootY, bedFrontY)
	}
}

func TestInteriorPropsChapelLayout(t *testing.T) {
	tm := interiorTestMap(game.ChapelInteriorRows())
	props := InteriorProps(tm, game.ZoneChapel)
	want := map[string]int{
		"chapel_altar":      1,
		"chapel_pew":        8,
		"chapel_candelabra": 4,
		"chapel_font":       2,
	}
	for id, n := range want {
		if got := countProps(props, id); got != n {
			t.Fatalf("chapel prop %s count = %d, want %d", id, got, n)
		}
	}
	for i := 1; i < len(props); i++ {
		if props[i].FootY < props[i-1].FootY {
			t.Fatalf("chapel props not sorted by FootY: %v then %v", props[i-1], props[i])
		}
	}
	altar, _ := findProp(props, "chapel_altar")
	if altar.FootX != 368 || altar.TileY != 1 || altar.FootY != 1*HDTilePx+30 {
		t.Fatalf("expected altar centered on 3-tile K run, got %+v", altar)
	}
	// Pew at (5,4) has baseline row4 bottom; player behind at row3, in front at row5.
	var pew InteriorProp
	found := false
	for _, p := range props {
		if p.ID == "chapel_pew" && p.TileX == 5 && p.TileY == 4 {
			pew, found = p, true
		}
	}
	if !found {
		t.Fatal("expected chapel pew at tile (5,4)")
	}
	if !(float64(3*HDTilePx+30) < pew.FootY && pew.FootY < float64(5*HDTilePx+30)) {
		t.Fatalf("pew Y-sort invariants broken: %+v", pew)
	}
}

func countDiffPixels(a, b *image.RGBA, x0, y0, x1, y1 int) int {
	rect := image.Rect(x0, y0, x1, y1).Intersect(a.Bounds()).Intersect(b.Bounds())
	n := 0
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

func TestInteriorFurniturePresentAtMarkers(t *testing.T) {
	tavernMap := interiorTestMap(game.TavernInteriorRows())
	tavernBg := RenderHDInteriorRGBA(tavernMap, game.ZoneTavern)
	tavern := RenderHDInteriorFurnishedRGBA(tavernMap, game.ZoneTavern)
	tavernRegions := []struct {
		name       string
		rect       image.Rectangle
		minChanged int
	}{
		{"fireplace F", image.Rect(70, 0, 154, 64), 250},
		{"bar K", image.Rect(330, 0, 470, 64), 600},
		{"table t (4,4)", image.Rect(84, 88, 204, 164), 300},
		{"bed R side room (30,5)", image.Rect(940, 106, 1012, 196), 300},
		{"barrel O (3,3)", image.Rect(92, 90, 132, 128), 80},
		{"planter f (7,12)", image.Rect(208, 360, 272, 414), 80},
	}
	for _, r := range tavernRegions {
		if n := countDiffPixels(tavernBg, tavern, r.rect.Min.X, r.rect.Min.Y, r.rect.Max.X, r.rect.Max.Y); n < r.minChanged {
			t.Fatalf("tavern %s: expected furniture pixels, only %d changed (min %d)", r.name, n, r.minChanged)
		}
	}

	chapelMap := interiorTestMap(game.ChapelInteriorRows())
	chapelBg := RenderHDInteriorRGBA(chapelMap, game.ZoneChapel)
	chapel := RenderHDInteriorFurnishedRGBA(chapelMap, game.ZoneChapel)
	chapelRegions := []struct {
		name       string
		rect       image.Rectangle
		minChanged int
	}{
		{"altar K", image.Rect(310, 0, 426, 64), 400},
		{"pew p (3,4)", image.Rect(64, 100, 160, 160), 300},
		{"candelabra L (5,1)", image.Rect(156, 0, 196, 64), 120},
		{"font f (3,3)", image.Rect(88, 72, 136, 122), 120},
	}
	for _, r := range chapelRegions {
		if n := countDiffPixels(chapelBg, chapel, r.rect.Min.X, r.rect.Min.Y, r.rect.Max.X, r.rect.Max.Y); n < r.minChanged {
			t.Fatalf("chapel %s: expected furniture pixels, only %d changed (min %d)", r.name, n, r.minChanged)
		}
	}
	// Furnished proof path must also be deterministic.
	again := RenderHDInteriorFurnishedRGBA(chapelMap, game.ZoneChapel)
	for i := range chapel.Pix {
		if chapel.Pix[i] != again.Pix[i] {
			t.Fatal("furnished interior render is not deterministic")
		}
	}
}

func TestInteriorNoTransparentHoles(t *testing.T) {
	for _, tc := range []struct {
		zone game.ZoneType
		rows []string
	}{
		{game.ZoneTavern, game.TavernInteriorRows()},
		{game.ZoneChapel, game.ChapelInteriorRows()},
	} {
		tm := interiorTestMap(tc.rows)
		for _, img := range []*image.RGBA{RenderHDInteriorRGBA(tm, tc.zone), RenderHDInteriorFurnishedRGBA(tm, tc.zone)} {
			b := img.Bounds()
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if a := img.RGBAAt(x, y).A; a != 255 {
						t.Fatalf("%s interior has alpha %d at (%d,%d)", tc.zone, a, x, y)
					}
				}
			}
		}
	}
}
