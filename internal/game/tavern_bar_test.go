package game

import "testing"

// TestTavernBarCounterLayoutAndCollision verifies the owner-requested reversed
// U (ㄷ) counter: solid south front run + left/right side arms, open north
// side, keeper chamber inside, all tables/seats/exit/bedroom still reachable.
func TestTavernBarCounterLayoutAndCollision(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	tm := eng.Map
	if tm.Width != 35 || tm.Height != 14 {
		t.Fatalf("tavern interior size = %dx%d, want 35x14", tm.Width, tm.Height)
	}
	wantK := map[[2]int]bool{
		{9, 2}: true, {12, 2}: true, // side arms
		{9, 3}: true, {10, 3}: true, {11, 3}: true, {12, 3}: true, // south front run
	}
	gotK := 0
	for y := 0; y < tm.Height; y++ {
		for x, ch := range tm.Tiles[y] {
			if ch == 'K' {
				gotK++
				if !wantK[[2]int{x, y}] {
					t.Fatalf("unexpected K counter tile at (%d,%d)", x, y)
				}
			}
		}
	}
	if gotK != len(wantK) {
		t.Fatalf("tavern K counter tiles = %d, want %d", gotK, len(wantK))
	}
	// Counter tiles are solid in the tavern (walk-through blocked), while the
	// global/chapel K marker stays walkable.
	if isSolidTile('K') {
		// isSolidTile('K') must stay false (chapel uses K as approach tile).
		t.Fatal("isSolidTile('K') must stay false for chapel approach tile")
	}
	if !isSolidTileInZone('K', ZoneTavern) {
		t.Fatal("tavern K must be solid via isSolidTileInZone")
	}
	if isSolidTileInZone('K', ZoneChapel) {
		t.Fatal("chapel K must stay walkable")
	}
	// Keepers stand inside the U on (10,2)/(11,2), both walkable floor tiles;
	// the north side (row 1 x=9..12) is open (no counter tile behind them).
	for _, pt := range [][2]int{{10, 2}, {11, 2}} {
		if tm.Tiles[pt[1]][pt[0]] != '.' {
			t.Fatalf("keeper chamber tile (%d,%d) = %q, want '.'", pt[0], pt[1], tm.Tiles[pt[1]][pt[0]])
		}
	}
	for x := 9; x <= 12; x++ {
		if tm.Tiles[1][x] == 'K' {
			t.Fatalf("north side (%d,1) must stay open, found K", x)
		}
	}
	// South approach directly in front of the counter is walkable but the
	// counter row between player and keeper blocks movement.
	for _, x := range []int{9, 10, 11, 12} {
		if isSolidTileInZone(tm.Tiles[4][x], ZoneTavern) {
			t.Fatalf("south approach tile (%d,4) should be walkable", x)
		}
		eng.Screen = ScreenExplore
		eng.Map.PlayerX, eng.Map.PlayerY = x, 4
		eng.Move(0, -1)
		if eng.Map.PlayerY != 4 || eng.Map.PlayerX != x {
			t.Fatalf("player moved north through counter from (%d,4) to (%d,%d)", x, eng.Map.PlayerX, eng.Map.PlayerY)
		}
	}
	// BFS from spawn covers exit, both keeper approach tiles, bedroom and an
	// approach tile for every one of the 20 seats.
	seen := reachableWalkableTiles(tm, ZoneTavern)
	mustReach := [][2]int{
		{13, 12},         // exit '<' threshold approach
		{10, 4}, {11, 4}, // south keeper approach (Chebyshev 2 to keeper)
		{27, 6}, {30, 6}, {30, 5}, // bedroom doorway / bed front
	}
	for _, pt := range mustReach {
		if !seen[pt[1]][pt[0]] {
			t.Fatalf("tavern tile (%d,%d) is not reachable from spawn", pt[0], pt[1])
		}
	}
	seats := SeatsForMap(tm, ZoneTavern)
	if len(seats) != 20 {
		t.Fatalf("tavern seats = %d, want 20", len(seats))
	}
	for _, s := range seats {
		if s.Kind != SeatChair {
			continue
		}
		reachable := false
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := s.TileX+d[0], s.TileY+d[1]
			if ny >= 0 && ny < tm.Height && nx >= 0 && nx < len(tm.Tiles[ny]) && seen[ny][nx] {
				reachable = true
				break
			}
		}
		if !reachable {
			t.Fatalf("seat %s at (%d,%d) has no reachable adjacent tile", s.ID, s.TileX, s.TileY)
		}
	}
	assertAllWalkableReachable(t, "tavern-ㄷ-counter", tm, ZoneTavern)
}

// TestTavernKeeperTalkAcrossCounter verifies the keeper is reachable via the
// 2-tile NearbyNPC box from the south side of the counter with one counter
// tile between player and NPC (player y=4, counter y=3, keeper y=2), both day
// and night keeper placements.
func TestTavernKeeperTalkAcrossCounter(t *testing.T) {
	for _, tc := range []struct {
		name    string
		minutes int
		keeper  [2]int
		player  [2]int
	}{
		{"day", 10 * 60, [2]int{10, 2}, [2]int{10, 4}},
		{"night", 22 * 60, [2]int{11, 2}, [2]int{11, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eng := newTestEngine(t, "knight")
			eng.CityID = "alderbury"
			eng.Zone = ZoneTavern
			eng.DayMinutes = tc.minutes
			eng.Time = timeOfDayFromMinutes(tc.minutes)
			eng.Screen = ScreenExplore
			eng.LoadCurrentMap()
			eng.Map.PlayerX, eng.Map.PlayerY = tc.player[0], tc.player[1]
			// Keeper state sits inside the counter chamber at the roster coords.
			foundKeeper := false
			for _, st := range eng.NPCStatesInCurrentZone() {
				if st.ID == "tavern_keeper_alderbury" {
					foundKeeper = true
					if st.TileX != tc.keeper[0] || st.TileY != tc.keeper[1] {
						t.Fatalf("keeper at (%d,%d), want (%d,%d)", st.TileX, st.TileY, tc.keeper[0], tc.keeper[1])
					}
				}
			}
			if !foundKeeper {
				t.Fatal("tavern_keeper_alderbury state missing in tavern")
			}
			npc, ok := eng.NearbyNPC()
			if !ok || npc.ID != "tavern_keeper_alderbury" {
				t.Fatalf("NearbyNPC from south side = %q ok=%v, want tavern_keeper_alderbury", npc.ID, ok)
			}
			// One counter tile (y=3) sits between the player (y=4) and keeper (y=2).
			if eng.Map.Tiles[3][tc.player[0]] != 'K' {
				t.Fatalf("expected counter tile K between player and keeper at (%d,3)", tc.player[0])
			}
			// Dialogue can always be opened with the resolved keeper spec.
			if !eng.StartDialogueWithNPC(npc.ID) || eng.Screen != ScreenDialogue {
				t.Fatalf("StartDialogueWithNPC(%s) failed, screen=%s", npc.ID, eng.Screen)
			}
		})
	}
}
