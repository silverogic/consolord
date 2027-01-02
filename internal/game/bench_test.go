package game

import (
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestAlderburyTownBenchMarkerAndCollision(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	var alderbury *data.CityDef
	for i := range cat.Cities {
		if cat.Cities[i].ID == "alderbury" {
			alderbury = &cat.Cities[i]
		}
		for _, row := range cat.Cities[i].TownMap {
			if cat.Cities[i].ID != "alderbury" && strings.ContainsRune(row, 'b') {
				t.Fatalf("city %s unexpectedly contains bench marker 'b' in %q", cat.Cities[i].ID, row)
			}
		}
	}
	if alderbury == nil {
		t.Fatal("alderbury not found in catalog")
	}
	wantW, wantH := expectedDims("alderbury", ZoneTown)
	if len(alderbury.TownMap) != wantH {
		t.Fatalf("alderbury town_map height = %d, want %d", len(alderbury.TownMap), wantH)
	}
	benchTiles := 0
	for y, row := range alderbury.TownMap {
		if len([]rune(row)) != wantW {
			t.Fatalf("alderbury town_map row %d width = %d, want %d", y, len([]rune(row)), wantW)
		}
		for x, ch := range []rune(row) {
			if ch == 'b' {
				benchTiles++
				if y != 13 || (x != 30 && x != 31) {
					t.Fatalf("unexpected bench marker at (%d,%d)", x, y)
				}
			}
		}
	}
	if benchTiles != 2 {
		t.Fatalf("alderbury town_map bench tiles = %d, want 2 (adjacent 'bb' pair)", benchTiles)
	}
	if !strings.Contains(alderbury.TownMap[13], `f.bb...........V`) {
		t.Fatalf("alderbury row 13 = %q, want bench pair on the plaza between fountain and watchtower", alderbury.TownMap[13])
	}

	eng := newTestEngine(t, "knight")
	if eng.CityID != "alderbury" || eng.Zone != ZoneTown {
		t.Fatalf("default start = %s/%s, want alderbury/town", eng.CityID, eng.Zone)
	}
	tm := eng.Map
	if isSolidTile('b') == false {
		t.Fatal("bench marker 'b' must be solid")
	}
	for _, x := range []int{30, 31} {
		if tm.Tiles[13][x] != 'b' {
			t.Fatalf("tile (%d,13) = %q, want bench 'b'", x, tm.Tiles[13][x])
		}
		if tm.BaseAt(x, 13) != '.' {
			t.Fatalf("base terrain under bench (%d,13) = %q, want paved road '.'", x, tm.BaseAt(x, 13))
		}
	}
	// Two clear walkable tiles in front of the bench for approach/Y-sort.
	for _, y := range []int{14, 15} {
		for _, x := range []int{30, 31} {
			if isSolidTile(tm.Tiles[y][x]) {
				t.Fatalf("front tile (%d,%d)=%q should be walkable", x, y, tm.Tiles[y][x])
			}
		}
	}

	// Collision: stepping into either bench tile is blocked, walking in front works.
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = 30, 14
	eng.Move(0, -1)
	if eng.Map.PlayerX != 30 || eng.Map.PlayerY != 14 {
		t.Fatalf("player should be blocked moving north into bench at (30,13), got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Move(1, 0)
	if eng.Map.PlayerX != 31 || eng.Map.PlayerY != 14 {
		t.Fatalf("player should walk freely in front of bench to (31,14), got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Move(0, -1)
	if eng.Map.PlayerX != 31 || eng.Map.PlayerY != 14 {
		t.Fatalf("player should be blocked moving north into bench at (31,13), got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Map.PlayerX, eng.Map.PlayerY = 32, 13
	eng.Move(-1, 0)
	if eng.Map.PlayerX != 32 || eng.Map.PlayerY != 13 {
		t.Fatalf("player should be blocked moving west into bench at (31,13), got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Move(0, 1)
	if eng.Map.PlayerX != 32 || eng.Map.PlayerY != 14 {
		t.Fatalf("side of bench should stay passable, got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	assertAllWalkableReachable(t, "alderbury town", tm, ZoneTown)
}
