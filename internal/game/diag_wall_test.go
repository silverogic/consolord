package game

import (
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

// diagTestRows is a compact town fixture with a '/' run (x+y=6),
// a '\' run (x-y=6), and free ends on both runs. Kept in Go test code so
// production world.yaml stays untouched during D1.
var diagTestRows = []string{
	".............",
	"...../.\\.....",
	"..../...\\....",
	".../.....\\...",
	"../.......\\..",
	"./.........\\.",
	".............",
}

func newDiagTestEngine(t *testing.T) *Engine {
	t.Helper()
	eng := newTestEngine(t, "knight")
	eng.Cat.CityByID["diagwalltest"] = data.CityDef{ID: "diagwalltest", TownMap: diagTestRows}
	eng.CityID = "diagwalltest"
	eng.Zone = ZoneTown
	eng.Screen = ScreenExplore
	eng.LoadCurrentMap()
	return eng
}

func TestDiagMarkersLoadAndRetainBaseTiles(t *testing.T) {
	eng := newDiagTestEngine(t)
	m := eng.Map
	if m == nil || m.Width != 13 || m.Height != 7 {
		t.Fatalf("unexpected map size: %+v", m)
	}
	for y, row := range diagTestRows {
		rr := []rune(row)
		for x, want := range rr {
			if got := m.Tiles[y][x]; got != want {
				t.Fatalf("tile (%d,%d) = %q, want %q", x, y, got, want)
			}
			if got := m.BaseAt(x, y); got != want {
				t.Fatalf("base tile (%d,%d) = %q, want %q (diag markers must survive terrain inference)", x, y, got, want)
			}
		}
	}
	if !IsDiagWallTile('/') || !IsDiagWallTile('\\') || IsDiagWallTile('#') {
		t.Fatalf("IsDiagWallTile classification broken")
	}
	if !isSolidTile('/') || !isSolidTile('\\') {
		t.Fatalf("diagonal markers must be solid in isSolidTile")
	}
	if isSolidTile('.') || isSolidTile(',') {
		t.Fatalf("walkable floor must remain non-solid")
	}
}

func TestDiagMoveBlockedAndPassable(t *testing.T) {
	eng := newDiagTestEngine(t)
	// (3,3) is '/' and (4,2) is '/'; (3,2) is open floor.
	eng.Map.PlayerX, eng.Map.PlayerY = 3, 2
	eng.Move(0, 1) // into '/' at (3,3)
	if eng.Map.PlayerX != 3 || eng.Map.PlayerY != 2 {
		t.Fatalf("player entered '/' at (3,3): now (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Move(1, 0) // into '/' at (4,2)
	if eng.Map.PlayerX != 3 || eng.Map.PlayerY != 2 {
		t.Fatalf("player entered '/' at (4,2): now (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Move(-1, 0) // open road at (2,2)
	if eng.Map.PlayerX != 2 || eng.Map.PlayerY != 2 {
		t.Fatalf("expected walk to (2,2), got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}

	// (8,3) is open; '\' sits at (9,3) east and (8,2) north.
	eng.Map.PlayerX, eng.Map.PlayerY = 8, 3
	eng.Move(1, 0)
	if eng.Map.PlayerX != 8 || eng.Map.PlayerY != 3 {
		t.Fatalf("player entered '\\' at (9,3): now (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Move(0, -1)
	if eng.Map.PlayerX != 8 || eng.Map.PlayerY != 3 {
		t.Fatalf("player entered '\\' at (8,2): now (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Move(0, 1) // open at (8,4)
	if eng.Map.PlayerX != 8 || eng.Map.PlayerY != 4 {
		t.Fatalf("expected walk to (8,4), got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
}

func TestDiagMapReachabilityWithFreeEnds(t *testing.T) {
	eng := newDiagTestEngine(t)
	m := eng.Map
	start := [2]int{3, 2}
	queue := [][2]int{start}
	seen := map[[2]int]bool{start: true}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y := p[0]+d[0], p[1]+d[1]
			q := [2]int{x, y}
			if y < 0 || y >= m.Height || x < 0 || x >= len(m.Tiles[y]) || seen[q] || isSolidTile(m.Tiles[y][x]) || eng.isBlockedByBuildingWall(x, y) {
				continue
			}
			seen[q] = true
			queue = append(queue, q)
		}
	}
	// Every walkable tile must be reachable around the free ends; no wall cell may be seen.
	for y := 0; y < m.Height; y++ {
		for x := 0; x < len(m.Tiles[y]); x++ {
			if IsDiagWallTile(m.Tiles[y][x]) {
				if seen[[2]int{x, y}] {
					t.Errorf("BFS crossed diagonal wall at (%d,%d)", x, y)
				}
				continue
			}
			if !seen[[2]int{x, y}] {
				t.Errorf("walkable tile (%d,%d) unreachable around free diagonal ends", x, y)
			}
		}
	}
	// Both ends of both runs are walkable-adjacent.
	for _, pt := range [][2]int{{5, 0}, {0, 5}, {6, 1}, {12, 5}} {
		if !seen[pt] {
			t.Errorf("expected reachable end approach %v", pt)
		}
	}
}
