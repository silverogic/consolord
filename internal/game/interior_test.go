package game

import "testing"

func reachableWalkableTiles(tm *TileMap) [][]bool {
	seen := make([][]bool, tm.Height)
	for y := range seen {
		seen[y] = make([]bool, len(tm.Tiles[y]))
	}
	type pt struct{ x, y int }
	start := pt{tm.PlayerX, tm.PlayerY}
	if start.y < 0 || start.y >= tm.Height || start.x < 0 || start.x >= len(tm.Tiles[start.y]) {
		return seen
	}
	queue := []pt{start}
	seen[start.y][start.x] = true
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := cur.x+d[0], cur.y+d[1]
			if ny < 0 || ny >= tm.Height || nx < 0 || nx >= len(tm.Tiles[ny]) || seen[ny][nx] {
				continue
			}
			if isSolidTile(tm.Tiles[ny][nx]) {
				continue
			}
			seen[ny][nx] = true
			queue = append(queue, pt{nx, ny})
		}
	}
	return seen
}

func assertAllWalkableReachable(t *testing.T, label string, tm *TileMap) {
	t.Helper()
	seen := reachableWalkableTiles(tm)
	for y := 0; y < tm.Height; y++ {
		for x, ch := range tm.Tiles[y] {
			if isSolidTile(ch) {
				continue
			}
			if !seen[y][x] {
				t.Fatalf("%s: walkable tile %q at (%d,%d) is unreachable from (%d,%d)", label, ch, x, y, tm.PlayerX, tm.PlayerY)
			}
		}
	}
}

func countTile(tm *TileMap, want rune) int {
	n := 0
	for y := 0; y < tm.Height; y++ {
		for _, ch := range tm.Tiles[y] {
			if ch == want {
				n++
			}
		}
	}
	return n
}

func TestInteriorMarkerWalkabilityAndInteractionsUnchanged(t *testing.T) {
	// --- Tavern -------------------------------------------------------------
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	tm := eng.Map
	if tm.Width != 35 || tm.Height != 14 {
		t.Fatalf("tavern interior size = %dx%d, want 35x14", tm.Width, tm.Height)
	}
	wantTavern := map[rune]int{'F': 1, 'K': 5, 'R': 2, 't': 5, 'O': 4, 'f': 5, 'C': 44, '#': 75, '|': 6, '-': 14}
	for ch, want := range wantTavern {
		if got := countTile(tm, ch); got != want {
			t.Fatalf("tavern tile %q count = %d, want %d", ch, got, want)
		}
	}
	for _, ch := range []rune{'F', 't', 'O'} {
		if !isSolidTile(ch) {
			t.Fatalf("tavern marker %q should remain solid", ch)
		}
	}
	for _, ch := range []rune{'K', 'R', 'C', 'f', '<', '.', '|', '-', ' '} {
		if ch == 'K' || ch == 'R' || ch == 'C' || ch == 'f' || ch == '<' || ch == '.' {
			if isSolidTile(ch) {
				t.Fatalf("tavern marker %q should remain walkable", ch)
			}
		} else if !isSolidTile(ch) {
			t.Fatalf("tavern wall/void marker %q should be solid", ch)
		}
	}
	// Player spawn is inside the main hall and the side bedroom is reachable
	// through the partition doorway at (27,6).
	if tm.Tiles[11][13] != '.' || tm.PlayerX != 13 || tm.PlayerY != 11 {
		t.Fatalf("tavern spawn = (%d,%d) tile %q, want (13,11) '.'", tm.PlayerX, tm.PlayerY, tm.Tiles[tm.PlayerY][tm.PlayerX])
	}
	if tm.Tiles[6][27] != '.' {
		t.Fatalf("tavern side-room doorway at (27,6) = %q, want '.'", tm.Tiles[6][27])
	}
	if tm.Tiles[5][30] != 'R' || tm.Tiles[4][30] != 'R' {
		t.Fatalf("tavern bed tiles missing in side room at (30,4..5)")
	}
	seen := reachableWalkableTiles(tm)
	for _, pt := range [][2]int{{27, 6}, {28, 6}, {30, 6}, {30, 5}, {30, 4}, {32, 8}, {13, 12}} {
		if !seen[pt[1]][pt[0]] {
			t.Fatalf("tavern tile (%d,%d) is not reachable from spawn", pt[0], pt[1])
		}
	}
	assertAllWalkableReachable(t, "tavern", tm)

	// K -> ScreenTavern (position stays on the approach tile).
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = 10, 2
	if got := eng.NearbyFacility(); got != 'K' {
		t.Fatalf("tavern facility near (10,2) = %q, want K", got)
	}
	eng.Move(0, -1)
	if eng.Screen != ScreenTavern {
		t.Fatalf("stepping onto tavern K should open ScreenTavern, got %s", eng.Screen)
	}
	if eng.Map.PlayerX != 10 || eng.Map.PlayerY != 2 {
		t.Fatalf("tavern K interaction should keep player on approach tile, got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}

	// R -> rest at the inn (day advances, no tile change).
	eng.Screen = ScreenExplore
	eng.Player.Gold = 100
	eng.Map.PlayerX, eng.Map.PlayerY = 30, 6
	if got := eng.NearbyFacility(); got != 'R' {
		t.Fatalf("tavern facility near side-room bed (30,6) = %q, want R", got)
	}
	dayBefore, goldBefore := eng.Day, eng.Player.Gold
	eng.Move(0, -1)
	if eng.Day != dayBefore+1 || eng.Player.Gold >= goldBefore {
		t.Fatalf("stepping onto tavern R should rest (day %d->%d, gold %d->%d)", dayBefore, eng.Day, goldBefore, eng.Player.Gold)
	}
	if eng.Map.PlayerX != 30 || eng.Map.PlayerY != 6 {
		t.Fatalf("tavern R interaction should keep player on approach tile, got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}

	// < -> back to town.
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 12
	eng.Move(0, 1)
	if eng.Zone != ZoneTown {
		t.Fatalf("stepping onto tavern exit should return to town, got %s", eng.Zone)
	}

	// --- Chapel -------------------------------------------------------------
	eng2 := newTestEngine(t, "knight")
	eng2.EnterChapel()
	ctm := eng2.Map
	if ctm.Width != 22 || ctm.Height != 11 {
		t.Fatalf("chapel interior size = %dx%d, want 22x11", ctm.Width, ctm.Height)
	}
	wantChapel := map[rune]int{'K': 3, 'p': 8, 'L': 4, 'f': 2, 'C': 35, '#': 59}
	for ch, want := range wantChapel {
		if got := countTile(ctm, ch); got != want {
			t.Fatalf("chapel tile %q count = %d, want %d", ch, got, want)
		}
	}
	for _, ch := range []rune{'p', 'L'} {
		if !isSolidTile(ch) {
			t.Fatalf("chapel marker %q should remain solid", ch)
		}
	}
	for _, ch := range []rune{'K', 'f', 'C', '<', '.'} {
		if isSolidTile(ch) {
			t.Fatalf("chapel marker %q should remain walkable", ch)
		}
	}
	assertAllWalkableReachable(t, "chapel", ctm)

	// K -> ScreenChapel.
	eng2.Screen = ScreenExplore
	eng2.Map.PlayerX, eng2.Map.PlayerY = 11, 2
	if got := eng2.NearbyFacility(); got != 'K' {
		t.Fatalf("chapel facility near (11,2) = %q, want K", got)
	}
	eng2.Move(0, -1)
	if eng2.Screen != ScreenChapel {
		t.Fatalf("stepping onto chapel K should open ScreenChapel, got %s", eng2.Screen)
	}
	if eng2.Map.PlayerX != 11 || eng2.Map.PlayerY != 2 {
		t.Fatalf("chapel K interaction should keep player on approach tile, got (%d,%d)", eng2.Map.PlayerX, eng2.Map.PlayerY)
	}

	// < -> back to town.
	eng2.Screen = ScreenExplore
	eng2.Map.PlayerX, eng2.Map.PlayerY = 11, 9
	eng2.Move(0, 1)
	if eng2.Zone != ZoneTown {
		t.Fatalf("stepping onto chapel exit should return to town, got %s", eng2.Zone)
	}
}
