package game

import (
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestSmithyAnvilMarkerYardPlacementAndCollision(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	smithyCities := 0
	for _, city := range cat.Cities {
		var fx, fy, ax, ay, fCount, aCount int
		for y, row := range city.TownMap {
			for x, ch := range []rune(row) {
				switch ch {
				case 'F':
					fCount++
					fx, fy = x, y
				case 'a':
					aCount++
					ax, ay = x, y
				}
			}
		}
		if fCount == 0 {
			if aCount != 0 {
				t.Fatalf("city %s has no smithy but has %d anvil marker(s)", city.ID, aCount)
			}
			continue
		}
		smithyCities++
		if fCount != 1 {
			t.Fatalf("city %s smithy markers = %d, want 1", city.ID, fCount)
		}
		if aCount != 1 {
			t.Fatalf("city %s anvil markers = %d, want 1 in smithy yard", city.ID, aCount)
		}
		dx, dy := ax-fx, ay-fy
		// Anvil must stand in the yard just in front (south) of the smithy,
		// near one flank, not on the doorway tile.
		if dy != 1 {
			t.Fatalf("city %s anvil at (%d,%d) is not in the front yard row of smithy (%d,%d)", city.ID, ax, ay, fx, fy)
		}
		if dx < -4 || dx > 4 || dx == 0 {
			t.Fatalf("city %s anvil offset from smithy = (%d,%d), want near forge-side flank (|dx| 1..4, dy=1)", city.ID, dx, dy)
		}
		if ax == fx && ay == fy {
			t.Fatalf("city %s anvil overlaps smithy doorway", city.ID)
		}
	}
	if smithyCities != 3 {
		t.Fatalf("smithy cities found = %d, want 3 (alderbury, eisenberg, winchester)", smithyCities)
	}

	eng := newTestEngine(t, "knight")
	if !isSolidTile('a') || !isSolidTileInZone('a', ZoneTown) {
		t.Fatal("anvil marker 'a' must be solid in town")
	}
	for _, cid := range []string{"alderbury", "eisenberg", "winchester"} {
		eng.CityID = cid
		eng.Zone = ZoneTown
		eng.Screen = ScreenExplore
		eng.LoadCurrentMap()
		tm := eng.Map
		var fx, fy, ax, ay int
		for y, row := range tm.Tiles {
			for x, ch := range row {
				if ch == 'F' {
					fx, fy = x, y
				}
				if ch == 'a' {
					ax, ay = x, y
				}
			}
		}
		if tm.Tiles[ay][ax] != 'a' {
			t.Fatalf("%s town tile at anvil (%d,%d) = %q, want 'a'", cid, ax, ay, tm.Tiles[ay][ax])
		}
		if base := tm.BaseAt(ax, ay); base != '.' && base != ',' {
			t.Fatalf("%s anvil base terrain = %q, want walkable ground '.' or ','", cid, base)
		}
		if eng.isBlockedByBuildingWall(ax, ay) {
			t.Fatalf("%s anvil at (%d,%d) collides with smithy building footprint", cid, ax, ay)
		}
		// Doorway tile and the tile directly in front of the smithy must stay open.
		if isSolidTile(tm.Tiles[fy+1][fx]) || eng.isBlockedByBuildingWall(fx, fy+1) {
			t.Fatalf("%s smithy front approach tile (%d,%d) is blocked", cid, fx, fy+1)
		}
		if (ax == fx && ay == fy+1) || (ax == fx && ay == fy) {
			t.Fatalf("%s anvil blocks smithy doorway/front approach", cid)
		}
		// Player spawn must not overlap the anvil.
		if tm.PlayerX == ax && tm.PlayerY == ay {
			t.Fatalf("%s player spawn overlaps anvil", cid)
		}
		// Door approach must still be reachable from spawn with the anvil solid.
		seen := map[[2]int]bool{{tm.PlayerX, tm.PlayerY}: true}
		queue := [][2]int{{tm.PlayerX, tm.PlayerY}}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := p[0]+d[0], p[1]+d[1]
				q := [2]int{nx, ny}
				if ny < 0 || ny >= tm.Height || nx < 0 || nx >= len(tm.Tiles[ny]) || seen[q] {
					continue
				}
				if isSolidTile(tm.Tiles[ny][nx]) || eng.isBlockedByBuildingWall(nx, ny) {
					continue
				}
				seen[q] = true
				queue = append(queue, q)
			}
		}
		if !seen[[2]int{fx, fy + 1}] {
			t.Fatalf("%s smithy front approach unreachable from spawn with anvil placed", cid)
		}
		// Walking into the anvil must be blocked while a neighboring tile stays walkable.
		var nx, ny int
		found := false
		for _, d := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
			cx, cy := ax+d[0], ay+d[1]
			if cy >= 0 && cy < tm.Height && cx >= 0 && cx < len(tm.Tiles[cy]) &&
				!isSolidTile(tm.Tiles[cy][cx]) && !eng.isBlockedByBuildingWall(cx, cy) && tm.Tiles[cy][cx] != 'F' {
				nx, ny = cx, cy
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s anvil has no walkable neighbor for collision test", cid)
		}
		eng.Map.PlayerX, eng.Map.PlayerY = nx, ny
		eng.Move(ax-nx, ay-ny)
		if eng.Map.PlayerX != nx || eng.Map.PlayerY != ny {
			t.Fatalf("%s player walked through anvil at (%d,%d)", cid, ax, ay)
		}
	}
}
