package game

import "testing"

func reachableWalkableTiles(tm *TileMap, zone ZoneType) [][]bool {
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
			if isSolidTileInZone(tm.Tiles[ny][nx], zone) {
				continue
			}
			seen[ny][nx] = true
			queue = append(queue, pt{nx, ny})
		}
	}
	return seen
}

func assertAllWalkableReachable(t *testing.T, label string, tm *TileMap, zone ZoneType) {
	t.Helper()
	seen := reachableWalkableTiles(tm, zone)
	for y := 0; y < tm.Height; y++ {
		for x, ch := range tm.Tiles[y] {
			if isSolidTileInZone(ch, zone) {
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
	wantTavern := map[rune]int{'F': 1, 'K': 6, 'R': 2, 't': 5, 'h': 20, 'O': 4, 'f': 5, 'C': 40, '#': 75, '|': 6, '-': 14}
	for ch, want := range wantTavern {
		if got := countTile(tm, ch); got != want {
			t.Fatalf("tavern tile %q count = %d, want %d", ch, got, want)
		}
	}
	for _, ch := range []rune{'F', 't', 'O', 'h'} {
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
	seen := reachableWalkableTiles(tm, ZoneTavern)
	for _, pt := range [][2]int{{27, 6}, {28, 6}, {30, 6}, {30, 5}, {30, 4}, {32, 8}, {13, 12}} {
		if !seen[pt[1]][pt[0]] {
			t.Fatalf("tavern tile (%d,%d) is not reachable from spawn", pt[0], pt[1])
		}
	}
	assertAllWalkableReachable(t, "tavern", tm, ZoneTavern)

	// K -> ScreenTavern: tavern K tiles are now solid counter tiles, so the
	// facility opens via [E]/Interact from within the 2-tile radius (position
	// stays on the approach tile). The counter itself cannot be walked onto.
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 4
	if got := eng.NearbyFacility(); got != 'K' {
		t.Fatalf("tavern facility near (13,4) = %q, want K", got)
	}
	if !isSolidTileInZone('K', ZoneTavern) {
		t.Fatal("tavern K counter tile should be solid in ZoneTavern")
	}
	eng.Interact()
	if eng.Screen != ScreenTavern {
		t.Fatalf("interacting with tavern K should open ScreenTavern, got %s", eng.Screen)
	}
	if eng.Map.PlayerX != 13 || eng.Map.PlayerY != 4 {
		t.Fatalf("tavern K interaction should keep player on approach tile, got (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	// South approach at (10,4): walking north into the counter is blocked.
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = 10, 4
	eng.Move(0, -1)
	if eng.Map.PlayerX != 10 || eng.Map.PlayerY != 4 {
		t.Fatalf("player walked through the tavern counter to (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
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
	if ctm.Width != 29 || ctm.Height != 19 {
		t.Fatalf("chapel interior size = %dx%d, want 29x19", ctm.Width, ctm.Height)
	}
	wantChapel := map[rune]int{
		'D': 12, 'B': 1, 'T': 1, 'S': 5, 'K': 1,
		'p': 24, 'L': 4, 'f': 2, 'C': 31, '#': 137, '<': 3,
	}
	for ch, want := range wantChapel {
		if got := countTile(ctm, ch); got != want {
			t.Fatalf("chapel tile %q count = %d, want %d", ch, got, want)
		}
	}
	// Spawn is the map's '@' (14,17), parsed to a walkable floor tile.
	if ctm.PlayerX != 14 || ctm.PlayerY != 17 {
		t.Fatalf("chapel spawn = (%d,%d), want (14,17)", ctm.PlayerX, ctm.PlayerY)
	}
	if ctm.Tiles[17][14] != '.' {
		t.Fatalf("chapel spawn tile = %q, want '.'", ctm.Tiles[17][14])
	}
	// Symmetric axis checks around x=14.
	if ctm.Tiles[7][14] != 'K' || ctm.Tiles[18][14] != '<' || ctm.Tiles[5][14] != 'T' || ctm.Tiles[4][14] != 'B' {
		t.Fatalf("chapel centre axis markers misplaced: K=%q T=%q B=%q exit=%q",
			ctm.Tiles[7][14], ctm.Tiles[5][14], ctm.Tiles[4][14], ctm.Tiles[18][14])
	}
	if ctm.Tiles[18][13] != '<' || ctm.Tiles[18][15] != '<' {
		t.Fatalf("chapel exit should be 3 wide centred at x=14")
	}
	// Global marker semantics (used by town maps) stay unchanged.
	if isSolidTile('B') || isSolidTile('T') {
		t.Fatalf("B/T must not be globally solid (town board/tavern triggers)")
	}
	if isSolidTileInZone('B', ZoneTown) || isSolidTileInZone('T', ZoneTown) {
		t.Fatalf("B/T should stay walkable in town maps")
	}
	for _, ch := range []rune{'p', 'L', 'D'} {
		if !isSolidTile(ch) {
			t.Fatalf("marker %q should be globally solid", ch)
		}
	}
	for _, ch := range []rune{'p', 'L', 'D', 'B', 'T'} {
		if !isSolidTileInZone(ch, ZoneChapel) {
			t.Fatalf("chapel marker %q should be solid in ZoneChapel", ch)
		}
	}
	for _, ch := range []rune{'K', 'S', 'f', 'C', '<', '.'} {
		if isSolidTile(ch) || isSolidTileInZone(ch, ZoneChapel) {
			t.Fatalf("chapel marker %q should be walkable", ch)
		}
	}
	assertAllWalkableReachable(t, "chapel", ctm, ZoneChapel)
	seen = reachableWalkableTiles(ctm, ZoneChapel)
	for _, pt := range [][2]int{{14, 6}, {14, 7}, {14, 8}, {14, 17}, {14, 18}, {10, 15}, {18, 15}, {3, 5}, {25, 5}, {14, 3}} {
		if !seen[pt[1]][pt[0]] {
			t.Fatalf("chapel walkable tile (%d,%d) is not reachable from spawn", pt[0], pt[1])
		}
	}
	// Solid markers cannot be stepped onto from walkable adjacent tiles.
	eng2.Screen = ScreenExplore
	for _, tc := range []struct {
		fromX, fromY int
		dx, dy       int
		label        string
	}{
		{14, 6, 0, -1, "pulpit T"},
		{10, 4, 1, 0, "dais D"},
		{14, 3, 0, 1, "bishop B"},
		{7, 9, 1, 0, "pew p"},
		{9, 6, 1, 0, "candelabra L"},
	} {
		eng2.Map.PlayerX, eng2.Map.PlayerY = tc.fromX, tc.fromY
		eng2.Move(tc.dx, tc.dy)
		if eng2.Map.PlayerX != tc.fromX || eng2.Map.PlayerY != tc.fromY {
			t.Fatalf("player should not walk onto %s, got (%d,%d)", tc.label, eng2.Map.PlayerX, eng2.Map.PlayerY)
		}
	}

	// K -> ScreenChapel (Move) and E interaction (Interact), position stays.
	eng2.Screen = ScreenExplore
	eng2.Map.PlayerX, eng2.Map.PlayerY = 14, 8
	if got := eng2.NearbyFacility(); got != 'K' {
		t.Fatalf("chapel facility near (14,8) = %q, want K", got)
	}
	eng2.Move(0, -1)
	if eng2.Screen != ScreenChapel {
		t.Fatalf("stepping onto chapel K should open ScreenChapel, got %s", eng2.Screen)
	}
	if eng2.Map.PlayerX != 14 || eng2.Map.PlayerY != 8 {
		t.Fatalf("chapel K interaction should keep player on approach tile, got (%d,%d)", eng2.Map.PlayerX, eng2.Map.PlayerY)
	}
	eng2.Screen = ScreenExplore
	eng2.Interact()
	if eng2.Screen != ScreenChapel {
		t.Fatalf("Interact near chapel K should open ScreenChapel, got %s", eng2.Screen)
	}
	// E near the pulpit/bishop from the steps also opens ScreenChapel.
	eng2.Screen = ScreenExplore
	eng2.Map.PlayerX, eng2.Map.PlayerY = 14, 6
	if got := eng2.NearbyFacility(); got != 'T' && got != 'B' {
		t.Fatalf("chapel facility near steps (14,6) = %q, want T or B", got)
	}
	eng2.Interact()
	if eng2.Screen != ScreenChapel {
		t.Fatalf("Interact near pulpit/bishop should open ScreenChapel, got %s", eng2.Screen)
	}

	// < -> back to town.
	eng2.Screen = ScreenExplore
	eng2.Map.PlayerX, eng2.Map.PlayerY = 14, 17
	eng2.Move(0, 1)
	if eng2.Zone != ZoneTown {
		t.Fatalf("stepping onto chapel exit should return to town, got %s", eng2.Zone)
	}
}

func TestTownBAndTMarkersStillTriggerBoardAndTavern(t *testing.T) {
	eng := newTestEngine(t, "knight")
	findApproach := func(sym rune) (tx, ty, dx, dy int, ok bool) {
		tm := eng.Map
		for y := 0; y < tm.Height; y++ {
			for x := 0; x < len(tm.Tiles[y]); x++ {
				if tm.Tiles[y][x] != sym {
					continue
				}
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := x+d[0], y+d[1]
					if ny < 0 || ny >= tm.Height || nx < 0 || nx >= len(tm.Tiles[ny]) {
						continue
					}
					if !isSolidTileInZone(tm.Tiles[ny][nx], ZoneTown) && !eng.isBlockedByBuildingWall(nx, ny) {
						return x, y, d[0], d[1], true
					}
				}
			}
		}
		return 0, 0, 0, 0, false
	}

	// Town B remains the quest board even though B is solid inside the chapel.
	bx, by, dx, dy, ok := findApproach('B')
	if !ok {
		t.Fatal("no reachable town board marker B")
	}
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = bx+dx, by+dy
	eng.Move(-dx, -dy)
	if eng.Screen != ScreenBoard {
		t.Fatalf("stepping onto town B should open ScreenBoard, got screen=%s zone=%s", eng.Screen, eng.Zone)
	}

	// Town T remains the tavern entrance even though T is solid inside the chapel.
	tx, ty, dx, dy, ok := findApproach('T')
	if !ok {
		t.Fatal("no reachable town tavern marker T")
	}
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = tx+dx, ty+dy
	eng.Move(-dx, -dy)
	if eng.Zone != ZoneTavern {
		t.Fatalf("stepping onto town T should enter tavern, got zone=%s screen=%s", eng.Zone, eng.Screen)
	}
}
