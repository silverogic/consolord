package game

import (
	"path/filepath"
	"testing"
)

func TestSeatsForMapTavernLayout(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	seats := eng.Seats()
	if len(seats) != 20 {
		t.Fatalf("tavern seats = %d, want 20 (5 tables x 4 chairs)", len(seats))
	}
	byID := map[string]Seat{}
	for _, s := range seats {
		if s.Zone != ZoneTavern || s.Kind != SeatChair || s.Prop != "tavern_chair" {
			t.Fatalf("unexpected seat metadata: %+v", s)
		}
		if s.ID != "tavern:"+itoa(s.TileX)+","+itoa(s.TileY) {
			t.Fatalf("seat id %q not derived from coordinates (%d,%d)", s.ID, s.TileX, s.TileY)
		}
		if s.FootX != float64(s.TileX*32+16) || s.FootY != float64(s.TileY*32+30) {
			t.Fatalf("seat %s foot anchors wrong: %+v", s.ID, s)
		}
		wantSitX := s.FootX
		switch s.Facing {
		case "right":
			wantSitX -= SeatSideSitInsetPx
		case "left":
			wantSitX += SeatSideSitInsetPx
		}
		if s.SitFootX != wantSitX || s.SitFootY != s.FootY {
			t.Fatalf("seat %s SitFoot anchors wrong: got (%v,%v) want (%v,%v)", s.ID, s.SitFootX, s.SitFootY, wantSitX, s.FootY)
		}
		wantVariant := s.Facing
		wantFlip := false
		switch s.Facing {
		case "right":
			wantVariant = "side"
		case "left":
			wantVariant = "side"
			wantFlip = true
		}
		if s.Variant != wantVariant || s.Flip != wantFlip {
			t.Fatalf("seat %s facing %s variant/flip = %s/%v, want %s/%v", s.ID, s.Facing, s.Variant, s.Flip, wantVariant, wantFlip)
		}
		byID[s.ID] = s
	}
	// Direction is derived from the adjacent table 't': the chair faces the table.
	wantDirs := map[string]string{
		"tavern:4,3":   "down",  // north of table (4,4)
		"tavern:4,5":   "up",    // south of table (4,4)
		"tavern:3,4":   "right", // west of table (4,4)
		"tavern:5,4":   "left",  // east of table (4,4)
		"tavern:13,5":  "down",  // north of centre table (13,6)
		"tavern:13,7":  "up",    // south of centre table (13,6)
		"tavern:12,6":  "right", // west of centre table (13,6)
		"tavern:14,6":  "left",  // east of centre table (13,6)
		"tavern:22,3":  "down",
		"tavern:22,5":  "up",
		"tavern:21,4":  "right",
		"tavern:23,4":  "left",
		"tavern:4,8":   "down",
		"tavern:4,10":  "up",
		"tavern:3,9":   "right",
		"tavern:5,9":   "left",
		"tavern:22,8":  "down",
		"tavern:22,10": "up",
		"tavern:21,9":  "right",
		"tavern:23,9":  "left",
	}
	for id, dir := range wantDirs {
		s, ok := byID[id]
		if !ok {
			t.Fatalf("missing expected seat %s", id)
		}
		if s.Facing != dir {
			t.Errorf("seat %s facing = %s, want %s", id, s.Facing, dir)
		}
	}
	// Counts per facing/variant: 5 tables x (1 down, 1 up, 1 right, 1 left).
	counts := map[string]int{}
	for _, s := range seats {
		counts[s.Facing]++
	}
	for _, dir := range []string{"down", "up", "left", "right"} {
		if counts[dir] != 5 {
			t.Errorf("facing %s count = %d, want 5", dir, counts[dir])
		}
	}
}

func TestSeatsForMapGeneralMarkers(t *testing.T) {
	tm := &TileMap{
		Width: 5, Height: 5,
		Tiles: [][]rune{
			[]rune("....."),
			[]rune(".hth."),
			[]rune(".hKh."),
			[]rune(".hth."),
			[]rune("....."),
		},
	}
	seats := SeatsForMap(tm, ZoneChapel)
	if len(seats) != 6 {
		t.Fatalf("expected 6 derived seats, got %d", len(seats))
	}
	found := map[string]string{}
	for _, s := range seats {
		found[itoa(s.TileX)+","+itoa(s.TileY)] = s.Facing
	}
	// Chairs beside the 'K' counter at (2,2) face it: (1,2) -> right, (3,2) -> left.
	if found["1,2"] != "right" || found["3,2"] != "left" {
		t.Fatalf("unexpected K-adjacent facings: %v", found)
	}
	// A marker with no adjacent table/counter falls back to facing down.
	orphan := &TileMap{Width: 3, Height: 3, Tiles: [][]rune{[]rune("..."), []rune(".h."), []rune("...")}}
	os := SeatsForMap(orphan, ZoneTavern)
	if len(os) != 1 || os[0].Facing != "down" {
		t.Fatalf("orphan chair facing = %+v, want down", os)
	}
}

func TestSitStandStateMachine(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	eng.Screen = ScreenExplore
	// Seat (13,5) faces down (centre table at 13,6); approach from (13,4).
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 4
	seats := eng.Seats()
	if len(seats) == 0 {
		t.Fatal("no seats loaded")
	}
	seat, ok := eng.NearbySeat("down")
	if !ok || seat.ID != "tavern:13,5" {
		t.Fatalf("NearbySeat(down) = %+v ok=%v, want tavern:13,5", seat, ok)
	}
	if !eng.CanSit(seat.ID) {
		t.Fatal("CanSit should be true near empty seat")
	}
	if !eng.Sit(seat.ID) {
		t.Fatal("Sit failed on empty nearby seat")
	}
	if !eng.IsSitting() {
		t.Fatal("IsSitting false after Sit")
	}
	gotSeat, ok := eng.SittingSeat()
	if !ok || gotSeat.ID != seat.ID {
		t.Fatalf("SittingSeat = %+v ok=%v", gotSeat, ok)
	}
	if eng.SeatOccupant(seat.ID) != "player" {
		t.Fatalf("occupant = %q, want player", eng.SeatOccupant(seat.ID))
	}
	if eng.CanSit(seat.ID) {
		t.Fatal("CanSit should be false while occupied")
	}
	if eng.Map.PlayerX != 13 || eng.Map.PlayerY != 4 {
		t.Fatal("Sit must not change player tile coordinates")
	}
	if eng.NearbyFacility() != 0 {
		t.Fatal("NearbyFacility should be 0 while seated")
	}
	// Movement and interactions are locked while seated.
	eng.Move(0, 1)
	eng.Move(-1, 0)
	if eng.Map.PlayerX != 13 || eng.Map.PlayerY != 4 {
		t.Fatalf("Move succeeded while seated: (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.Interact()
	if eng.IsSitting() != true {
		t.Fatal("Interact should not clear sitting")
	}
	// Occupied seat rejects a second Sit.
	if eng.Sit(seat.ID) {
		t.Fatal("Sit on occupied seat should fail")
	}
	if !eng.StandUp() {
		t.Fatal("StandUp returned false while seated")
	}
	if eng.IsSitting() || eng.SeatOccupant(seat.ID) != "" {
		t.Fatal("standing did not clear occupancy")
	}
	if eng.StandUp() {
		t.Fatal("second StandUp should return false")
	}
	// Movement works again after standing (west of the seat is open rug).
	eng.Move(-1, 0)
	if eng.Map.PlayerX != 12 || eng.Map.PlayerY != 4 {
		t.Fatalf("Move after StandUp failed: (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
}

func TestSitRejectsFarSeatAndOccupiedSeat(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 11 // spawn, far from all seats
	if eng.Sit("tavern:13,5") {
		t.Fatal("Sit succeeded from far away")
	}
	if eng.Sit("tavern:99,99") {
		t.Fatal("Sit succeeded on unknown seat id")
	}
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 4
	if !eng.Sit("tavern:13,5") {
		t.Fatal("Sit failed adjacent to seat")
	}
	eng.StandUp()
	// Simulate a future NPC occupant.
	eng.seatOccupant["tavern:13,5"] = "npc_innkeeper"
	if eng.Sit("tavern:13,5") {
		t.Fatal("Sit succeeded on externally occupied seat")
	}
	if _, ok := eng.NearbySeat("down"); ok {
		if s, _ := eng.NearbySeat("down"); s.ID == "tavern:13,5" {
			t.Fatal("NearbySeat should skip occupied seats")
		}
	}
}

func TestNearbySeatPrefersFacing(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	eng.Screen = ScreenExplore
	// (12,5) is adjacent to seat (13,5) to the east and seat (12,6) to the south.
	eng.Map.PlayerX, eng.Map.PlayerY = 12, 5
	sRight, ok := eng.NearbySeat("right")
	if !ok || sRight.ID != "tavern:13,5" {
		t.Fatalf("NearbySeat(right) = %+v ok=%v, want tavern:13,5", sRight, ok)
	}
	sDown, ok := eng.NearbySeat("down")
	if !ok || sDown.ID != "tavern:12,6" {
		t.Fatalf("NearbySeat(down) = %+v ok=%v, want tavern:12,6", sDown, ok)
	}
}

func TestSittingClearedOnZoneChangeAndLoad(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 4
	if !eng.Sit("tavern:13,5") {
		t.Fatal("Sit failed")
	}
	eng.ReturnToTown()
	if eng.IsSitting() {
		t.Fatal("zone change should clear sitting")
	}
	if len(eng.Seats()) != 0 {
		t.Fatalf("town should have no seats, got %d", len(eng.Seats()))
	}
	eng.EnterTavern()
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 4
	if !eng.Sit("tavern:13,5") {
		t.Fatal("Sit failed after re-entering tavern")
	}
	path := filepath.Join(t.TempDir(), "save.json")
	if err := eng.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
	eng.LoadCurrentMap()
	if eng.IsSitting() {
		t.Fatal("LoadCurrentMap should clear sitting")
	}
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 4
	if !eng.Sit("tavern:13,5") {
		t.Fatal("Sit failed before save load test")
	}
	if err := eng.SaveToFile(path); err != nil {
		t.Fatal(err)
	}
	if err := eng.LoadFromFile(path); err != nil {
		t.Fatal(err)
	}
	if eng.IsSitting() {
		t.Fatal("LoadFromFile should clear sitting")
	}
	if eng.Zone != ZoneTavern {
		t.Fatalf("loaded zone = %s, want tavern", eng.Zone)
	}
	if len(eng.Seats()) != 20 {
		t.Fatalf("reloaded tavern seats = %d, want 20", len(eng.Seats()))
	}
	// StartCombat also clears sitting as a safety net.
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 4
	if !eng.Sit("tavern:13,5") {
		t.Fatal("Sit failed before combat test")
	}
	eng.StartCombat("slime", 10, 10, true)
	if eng.IsSitting() {
		t.Fatal("StartCombat should clear sitting")
	}
}

func TestChairTilesSolidAndWalkableUnchanged(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	for _, s := range eng.Seats() {
		if !isSolidTile('h') || !isSolidTileInZone('h', ZoneTavern) {
			t.Fatal("chair marker 'h' must be solid")
		}
		// All chair tiles cannot be walked onto.
		if eng.Map.Tiles[s.TileY][s.TileX] != 'h' {
			t.Fatalf("seat %s tile is %q, want h", s.ID, eng.Map.Tiles[s.TileY][s.TileX])
		}
	}
	// Stand on the tile beside a chair and attempt to walk onto it.
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 4
	eng.Move(0, 1) // chair at (13,5)
	if eng.Map.PlayerX != 13 || eng.Map.PlayerY != 4 {
		t.Fatalf("player walked onto chair tile: (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	// Every walkable tile remains reachable from spawn with the chairs in place.
	assertAllWalkableReachable(t, "tavern-with-chairs", eng.Map, ZoneTavern)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
