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
	if img.Bounds().Dx() != 29*HDTilePx || img.Bounds().Dy() != 19*HDTilePx {
		t.Fatalf("unexpected interior size %v", img.Bounds())
	}
	// Apse wall face (row 3, x=4 plain ashlar): stone, not bright floor.
	stone := img.RGBAAt(4*HDTilePx+16, 3*HDTilePx+14)
	if lum(stone) > 430 {
		t.Fatalf("expected ashlar stone wall, got %v", stone)
	}
	// Apse crown wall mass (row 0, x=2): dark masonry, much darker than floor.
	mass := img.RGBAAt(2*HDTilePx+16, 0*HDTilePx+16)
	naveFloor := img.RGBAAt(3*HDTilePx+16, 8*HDTilePx+16)
	if lum(mass) > 360 || lum(mass) >= lum(naveFloor) {
		t.Fatalf("expected dark apse wall mass: mass=%v floor=%v", mass, naveFloor)
	}
	// Rose window centre (14,0): bright stained-glass / gold flower.
	rose := img.RGBAAt(14*HDTilePx+16, 0*HDTilePx+16)
	if rose.R < 150 || rose.G < 110 {
		t.Fatalf("expected bright rose window glass, got %v", rose)
	}
	// Apse lancet at tx=11, row 0: contains cobalt or gold pane.
	win := img.RGBAAt(11*HDTilePx+11, 0*HDTilePx+10)
	if !(win.B > win.R+30 || win.R > 180) {
		t.Fatalf("expected stained-glass lancet colour, got %v", win)
	}
	// Dais top (D at 11,4): raised ivory marble, brighter than nave floor.
	dais := img.RGBAAt(11*HDTilePx+16, 4*HDTilePx+16)
	if lum(dais) < 480 {
		t.Fatalf("expected bright dais marble top, got %v (lum=%d)", dais, lum(dais))
	}
	// Dais front riser (row 5 south edge) differs from the top surface.
	riser := img.RGBAAt(11*HDTilePx+16, 5*HDTilePx+26)
	if lum(riser) >= lum(dais) {
		t.Fatalf("expected dais riser darker than dais top: riser=%v top=%v", riser, dais)
	}
	// Steps (S at 12,6): three treads with the upper tread brighter.
	stepTop := img.RGBAAt(12*HDTilePx+16, 6*HDTilePx+4)
	stepLow := img.RGBAAt(12*HDTilePx+16, 6*HDTilePx+27)
	if lum(stepTop) <= lum(stepLow) {
		t.Fatalf("expected upper step tread brighter than lower: top=%v low=%v", stepTop, stepLow)
	}
	// Flagstone floor: checkered light/dark across adjacent tiles in the nave.
	a := img.RGBAAt(3*HDTilePx+16, 8*HDTilePx+16)
	b := img.RGBAAt(4*HDTilePx+16, 8*HDTilePx+16)
	if lum(a) == lum(b) {
		t.Fatalf("expected checkerboard floor variation: %v vs %v", a, b)
	}
	// Runner carpet at (14,10): crimson (R clearly above G/B).
	runner := img.RGBAAt(14*HDTilePx+16, 10*HDTilePx+16)
	if runner.R <= runner.G+20 || runner.R < 110 {
		t.Fatalf("expected crimson runner carpet, got %v", runner)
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
	// Chapel render is deterministic too (prop/lighting order must not vary).
	chapelRows := game.ChapelInteriorRows()
	ca := RenderHDInteriorRGBA(interiorTestMap(chapelRows), game.ZoneChapel)
	cb := RenderHDInteriorRGBA(interiorTestMap(chapelRows), game.ZoneChapel)
	for i := range ca.Pix {
		if ca.Pix[i] != cb.Pix[i] {
			t.Fatal("chapel interior render is not deterministic")
		}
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
		"tavern_hearth":               1, // F
		"tavern_bar":                  0, // retired baked bar prop (clean art kept for legacy fallback only)
		"tavern_counter_h":            2, // front run segments at (10,3),(11,3)
		"tavern_counter_corner_left":  1, // front-left corner (9,3) joining the left arm
		"tavern_counter_corner_right": 1, // front-right corner (12,3) joining the right arm
		"tavern_counter_arm_left":     1, // left side arm north end (9,2)
		"tavern_counter_arm_right":    1, // right side arm north end (12,2)
		"beer_keg":                    1, // draft keg on left countertop
		"beer_mug":                    3, // single mugs spread across countertop
		"beer_mugs":                   1, // mug pair on countertop
		"tavern_bed":                  1, // 2-tile R run in the side bedroom -> one bed
		"tavern_table_plain":          5, // t (stools removed, standalone table)
		"tavern_table":                0, // legacy baked-stool table is no longer emitted
		"barrel":                      4, // O
		"planter":                     5, // f
		"tavern_chair_down_back":      5,
		"tavern_chair_down_front":     5,
		"tavern_chair_up_back":        5,
		"tavern_chair_up_front":       5,
		"tavern_chair_side_back":      10,
		"tavern_chair_side_front":     10,
	}
	for id, n := range want {
		if got := countProps(props, id); got != n {
			t.Fatalf("tavern prop %s count = %d, want %d", id, got, n)
		}
	}
	totalChairs := 0
	for _, p := range props {
		if p.SeatID != "" {
			totalChairs++
			if p.FootY != float64(p.TileY*32+30) || p.FootX != float64(p.TileX*32+16) {
				t.Fatalf("chair prop %s foot anchor wrong: %+v", p.ID, p)
			}
		}
	}
	if totalChairs != 40 {
		t.Fatalf("chair layer props = %d, want 40 (20 seats x back/front)", totalChairs)
	}
	for i := 1; i < len(props); i++ {
		if props[i].FootY < props[i-1].FootY {
			t.Fatalf("props not sorted by FootY: %v then %v", props[i-1], props[i])
		}
		if props[i].FootY == props[i-1].FootY {
			if props[i].FootX < props[i-1].FootX {
				t.Fatalf("props same FootY not sorted by FootX: %v then %v", props[i-1], props[i])
			}
			if props[i].FootX == props[i-1].FootX && props[i].Layer < props[i-1].Layer {
				t.Fatalf("props same FootY/FootX not sorted by Layer: %v then %v", props[i-1], props[i])
			}
		}
	}
	// Centre-table chair pairs: (13,5) faces down, (12,6)/(14,6) are side chairs.
	back, ok := findProp(props, "tavern_chair_down_back")
	_ = back
	for _, p := range props {
		if p.SeatID == "tavern:13,5" {
			if p.Layer == -1 {
				back = p
				ok = true
			}
		}
	}
	if !ok || back.ID != "tavern_chair_down_back" || back.TileX != 13 || back.TileY != 5 ||
		back.FootX != 13*32+16 || back.FootY != 5*32+30 || back.TargetH != 32 || back.Flip {
		t.Fatalf("unexpected chair back at (13,5): %+v", back)
	}
	var front InteriorProp
	for _, p := range props {
		if p.SeatID == "tavern:13,5" && p.Layer == 1 {
			front = p
		}
	}
	if front.ID != "tavern_chair_down_front" || front.FootX != back.FootX || front.FootY != back.FootY ||
		front.TargetH != back.TargetH || front.Flip != back.Flip {
		t.Fatalf("chair front does not match back layer: back=%+v front=%+v", back, front)
	}
	// Left-facing side chair at (14,6) is the mirrored side variant.
	var leftBack InteriorProp
	for _, p := range props {
		if p.SeatID == "tavern:14,6" && p.Layer == -1 {
			leftBack = p
		}
	}
	if leftBack.ID != "tavern_chair_side_back" || !leftBack.Flip {
		t.Fatalf("unexpected left chair at (14,6): %+v", leftBack)
	}
	// Shadow footprints reflect the smaller plain table + chair layers.
	if rx, ry, _, _ := interiorPropShadowFootprint("tavern_table_plain"); rx != 32 || ry != 8 {
		t.Fatalf("plain table shadow footprint = %v,%v want 32,8", rx, ry)
	}
	if rx, ry, _, _ := interiorPropShadowFootprint("tavern_chair_down_front"); rx != 10 || ry != 4 {
		t.Fatalf("chair shadow footprint = %v,%v want 10,4", rx, ry)
	}
	hearth, _ := findProp(props, "tavern_hearth")
	if hearth.FootX != 3*HDTilePx+16 || hearth.FootY != 1*HDTilePx+30 || hearth.TargetH != 84 {
		t.Fatalf("unexpected hearth spec: %+v", hearth)
	}
	// ㄷ counter: front run at y=3 (x=9..12) with corners at x=9/x=12 and
	// straight segments between; side arms at row y=2 on x=9/x=12. FootY for
	// the front run is 3*32+30=126, arms 2*32+30=94.
	type counterWant struct {
		id     string
		tx, ty int
		footY  float64
	}
	for _, w := range []counterWant{
		{"tavern_counter_corner_left", 9, 3, 126},
		{"tavern_counter_h", 10, 3, 126},
		{"tavern_counter_h", 11, 3, 126},
		{"tavern_counter_corner_right", 12, 3, 126},
		{"tavern_counter_arm_left", 9, 2, 94},
		{"tavern_counter_arm_right", 12, 2, 94},
	} {
		found := false
		for _, p := range props {
			if p.ID == w.id && p.TileX == w.tx && p.TileY == w.ty {
				found = true
				if p.FootX != float64(w.tx*HDTilePx+16) || p.FootY != w.footY || p.TargetH != CounterTargetHPx || p.Layer != 0 {
					t.Fatalf("counter prop %s at (%d,%d) unexpected spec: %+v", w.id, w.tx, w.ty, p)
				}
			}
		}
		if !found {
			t.Fatalf("missing counter prop %s at (%d,%d)", w.id, w.tx, w.ty)
		}
	}
	// Beer overlays share the front-run baseline (FootY 126) with Layer +1 so
	// they Y-sort above the counter and in front of the keeper's lower body.
	beerWant := []struct {
		id     string
		footX  float64
		layer  int
		target float64
	}{
		{"beer_keg", 304, 1, BeerKegTargetHPx},
		{"beer_mug", 325, 1, BeerMugTargetHPx},
		{"beer_mugs", 346, 1, BeerMugsTargetHPx},
		{"beer_mug", 372, 1, BeerMugTargetHPx},
		{"beer_mug", 393, 1, BeerMugTargetHPx},
	}
	for _, w := range beerWant {
		found := false
		for _, p := range props {
			if p.ID == w.id && p.FootX == w.footX {
				found = true
				if p.FootY != 126 || p.Layer != w.layer || p.TargetH != w.target || p.TileY != 3 {
					t.Fatalf("beer overlay %s unexpected spec: %+v", w.id, p)
				}
			}
		}
		if !found {
			t.Fatalf("missing beer overlay %s at FootX %v", w.id, w.footX)
		}
	}
	bed, _ := findProp(props, "tavern_bed")
	if bed.TileX != 30 || bed.TileY != 5 || bed.FootX != 30*HDTilePx+16 || bed.FootY != 5*HDTilePx+30 {
		t.Fatalf("expected bed anchored at bottom of 2-tile side-room R run (30,5), got %+v", bed)
	}
	// Y-sort invariant around the centre table t(13,6): a player north of the
	// table draws behind it, a player south draws in front of it.
	tableAt13, found := InteriorProp{}, false
	for _, p := range props {
		if p.ID == "tavern_table_plain" && p.TileX == 13 && p.TileY == 6 {
			tableAt13, found = p, true
		}
	}
	if !found {
		t.Fatal("expected tavern_table_plain at tile (13,6)")
	}
	if tableAt13.FootY != 6*HDTilePx+30 || tableAt13.TargetH != 56 {
		t.Fatalf("unexpected table spec: %+v", tableAt13)
	}
	// Centre table sits between its north and south chairs.
	northChair, southChair := InteriorProp{}, InteriorProp{}
	for _, p := range props {
		if p.SeatID == "tavern:13,5" && p.Layer == 1 {
			northChair = p
		}
		if p.SeatID == "tavern:13,7" && p.Layer == 1 {
			southChair = p
		}
	}
	if !(northChair.FootY < tableAt13.FootY && tableAt13.FootY < southChair.FootY) {
		t.Fatalf("centre chair/table Y-sort invariants broken: north=%v table=%v south=%v", northChair.FootY, tableAt13.FootY, southChair.FootY)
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
		"chapel_altar":        0, // replaced by the baked dais design
		"chapel_pulpit":       1, // T at (14,5)
		"chapel_pew":          0, // legacy flat bench unused by the layered up pews
		"chapel_pew_up_back":  8, // 8 three-tile pew blocks x back layer
		"chapel_pew_up_front": 8, // 8 three-tile pew blocks x front layer
		"chapel_candelabra":   4,
		"chapel_font":         2,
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
	pulpit, found := findProp(props, "chapel_pulpit")
	if !found {
		t.Fatal("expected chapel_pulpit prop")
	}
	if pulpit.TileX != 14 || pulpit.TileY != 5 || pulpit.FootX != 464 || pulpit.FootY != 5*HDTilePx+30 || pulpit.TargetH != 84 {
		t.Fatalf("unexpected pulpit spec: %+v", pulpit)
	}
	// Y-sort invariants: bishop position behind (146, P1) < pulpit (190) <
	// player on steps (222) < player on K approach (254) < pew row 9 (318) <
	// pew row 12 (414).
	if !(146 < pulpit.FootY && pulpit.FootY < float64(6*HDTilePx+30)) {
		t.Fatalf("pulpit Y-sort invariants broken: %+v", pulpit)
	}
	// Inner-left pew block (tiles x=8..10) is centred on tile (9,9) with
	// baseline row 9 bottom; player behind at row 8, in front at row 10.
	var pewBack, pewFront InteriorProp
	foundBack, foundFront := false, false
	for _, p := range props {
		if p.TileX == 9 && p.TileY == 9 {
			switch p.ID {
			case "chapel_pew_up_back":
				pewBack, foundBack = p, true
			case "chapel_pew_up_front":
				pewFront, foundFront = p, true
			}
		}
	}
	if !foundBack || !foundFront {
		t.Fatal("expected layered chapel pew pair at block (9,9)")
	}
	if pewBack.Layer != -1 || pewFront.Layer != 1 {
		t.Fatalf("chapel pew layers = %d/%d, want -1/+1", pewBack.Layer, pewFront.Layer)
	}
	if pewBack.FootX != 304 || pewBack.FootY != float64(9*HDTilePx+30) || pewBack.TargetH != 56 {
		t.Fatalf("unexpected pew back spec: %+v", pewBack)
	}
	if pewBack.FootX != pewFront.FootX || pewBack.FootY != pewFront.FootY || pewBack.TargetH != pewFront.TargetH {
		t.Fatalf("pew back/front do not share anchor: back=%+v front=%+v", pewBack, pewFront)
	}
	if !(float64(8*HDTilePx+30) < pewBack.FootY && pewBack.FootY < float64(10*HDTilePx+30)) {
		t.Fatalf("pew Y-sort invariants broken: %+v", pewBack)
	}
	// Second pew row sits two blank walkable rows lower (row 12 -> 414).
	var row12Found bool
	for _, p := range props {
		if p.ID == "chapel_pew_up_front" && p.TileY == 12 && p.TileX == 9 {
			if p.FootY != float64(12*HDTilePx+30) {
				t.Fatalf("row 12 pew baseline = %v, want %v", p.FootY, float64(12*HDTilePx+30))
			}
			row12Found = true
		}
	}
	if !row12Found {
		t.Fatal("expected row 12 layered pew at block (9,12)")
	}
	// Symmetric pairs: left/right pews mirror around x=14 (FootX sums to 928).
	centres := map[int]int{}
	for _, p := range props {
		if p.ID == "chapel_pew_up_back" || p.ID == "chapel_pew_up_front" || p.ID == "chapel_candelabra" || p.ID == "chapel_font" {
			centres[int(p.FootX)]++
		}
	}
	for x, n := range centres {
		if centres[928-x] != n {
			t.Fatalf("chapel props not mirror-symmetric about x=464: x=%d count=%d mirror=%d", x, n, centres[928-x])
		}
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
		{"bar counter U", image.Rect(286, 48, 418, 132), 5000},
		{"bar keg", image.Rect(288, 60, 322, 98), 150},
		{"bar mugs", image.Rect(316, 78, 406, 98), 220},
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
		{"pulpit T (14,5)", image.Rect(430, 100, 500, 194), 400},
		{"pew block (8..10,9)", image.Rect(252, 250, 356, 326), 300},
		{"candelabra L (10,6)", image.Rect(315, 145, 360, 226), 120},
		{"font f (10,15)", image.Rect(312, 438, 362, 508), 120},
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
