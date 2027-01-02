package game

import (
	"strings"
	"testing"
)

func TestChapelPewLayoutSpacing(t *testing.T) {
	rows := ChapelInteriorRows()
	if len(rows) != 19 {
		t.Fatalf("chapel rows = %d, want 19", len(rows))
	}
	for y, r := range rows {
		if len([]rune(r)) != 29 {
			t.Fatalf("chapel row %d width = %d, want 29", y, len([]rune(r)))
		}
	}
	// P1 anchors in rows 0..7 and the entrance/exit rows must stay untouched.
	wantAnchors := map[int]string{
		0:  "#############################",
		1:  "###########.......###########",
		2:  "#########...........#########",
		3:  "#######...............#######",
		4:  "#..........DDDBDDD..........#",
		5:  "#..........DDDTDDD..........#",
		6:  "#.........L.SSSSS.L.........#",
		7:  "#............CKC............#",
		15: "#.........f..CCC..f.........#",
		16: "#....L.......CCC.......L....#",
		17: "#............C@C............#",
		18: "#############<<<#############",
	}
	for y, want := range wantAnchors {
		if rows[y] != want {
			t.Errorf("chapel row %d changed: got %q want %q", y, rows[y], want)
		}
	}

	// Collect pew rows and verify spacing rules.
	var pewRows []int
	for y, r := range rows {
		runes := []rune(r)
		hasPew := strings.ContainsRune(r, 'p')
		if hasPew {
			pewRows = append(pewRows, y)
		}
		// Center runner x=13..15 stays clear of pews on every row.
		for x := 13; x <= 15; x++ {
			if runes[x] == 'p' {
				t.Fatalf("pew inside centre runner at (%d,%d)", x, y)
			}
		}
		if !hasPew {
			continue
		}
		// Mirror symmetry about x=14.
		for x := 0; x < 29; x++ {
			if (runes[x] == 'p') != (runes[28-x] == 'p') {
				t.Fatalf("row %d not mirror-symmetric around centre column: x=%d", y, x)
			}
		}
		// Runs of 'p' must be 2..3 tiles long, separated by >=2 non-pew tiles,
		// with >=2 tiles of side aisle/central gap around each block.
		type run struct{ x0, x1 int }
		var runs []run
		for x := 0; x < 29; x++ {
			if runes[x] != 'p' {
				continue
			}
			x1 := x
			for x1+1 < 29 && runes[x1+1] == 'p' {
				x1++
			}
			runs = append(runs, run{x, x1})
			x = x1
		}
		if len(runs) == 0 {
			t.Fatalf("row %d has no pew runs", y)
		}
		for i, rr := range runs {
			if l := rr.x1 - rr.x0 + 1; l < 2 || l > 3 {
				t.Errorf("row %d pew run %d..%d length %d, want 2..3", y, rr.x0, rr.x1, l)
			}
			// Side aisle: gap from wall (x=0/x=28) and from centre runner.
			if rr.x0 < 3 {
				t.Errorf("row %d pew run starts at x=%d, needs >=2 tile side aisle", y, rr.x0)
			}
			if rr.x1 > 25 {
				t.Errorf("row %d pew run ends at x=%d, needs >=2 tile side aisle", y, rr.x1)
			}
			if rr.x0 >= 12 && rr.x0 <= 16 || rr.x1 >= 12 && rr.x1 <= 16 {
				t.Errorf("row %d pew run overlaps centre aisle: %d..%d", y, rr.x0, rr.x1)
			}
			if i > 0 {
				gap := rr.x0 - runs[i-1].x1 - 1
				if gap < 2 {
					t.Errorf("row %d gap between pew runs = %d tiles, want >=2", y, gap)
				}
			}
		}
	}
	if len(pewRows) < 2 || len(pewRows) > 3 {
		t.Fatalf("pew rows = %v, want 2 or 3 rows", pewRows)
	}
	for i := 1; i < len(pewRows); i++ {
		if d := pewRows[i] - pewRows[i-1]; d < 3 {
			t.Fatalf("pew rows %v need >=2 blank walkable rows between (pitch >=3), got pitch %d", pewRows, d)
		}
		for y := pewRows[i-1] + 1; y < pewRows[i]; y++ {
			if strings.ContainsRune(rows[y], 'p') {
				t.Fatalf("row %d between pew rows still contains pews", y)
			}
			if !strings.Contains(rows[y], "CCC") {
				t.Fatalf("row %d between pew rows should stay a walkable aisle row: %q", y, rows[y])
			}
		}
	}
}

func TestChapelPewSeatsDerivedAndSitStand(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterChapel()
	seats := eng.Seats()
	if len(seats) != 24 {
		t.Fatalf("chapel pew seats = %d, want 24 (8 blocks x 3 slots)", len(seats))
	}
	for _, s := range seats {
		if s.Zone != ZoneChapel || s.Kind != SeatPew || s.Prop != "chapel_pew" {
			t.Fatalf("unexpected pew seat metadata: %+v", s)
		}
		if s.Facing != "up" || s.Variant != "up" || s.Flip {
			t.Fatalf("pew seat %s must face up: %+v", s.ID, s)
		}
		if s.ID != "chapel:"+itoa(s.TileX)+","+itoa(s.TileY) {
			t.Fatalf("pew seat id %q not derived from coordinates (%d,%d)", s.ID, s.TileX, s.TileY)
		}
		if eng.Map.Tiles[s.TileY][s.TileX] != 'p' {
			t.Fatalf("pew seat %s tile is %q, want p", s.ID, eng.Map.Tiles[s.TileY][s.TileX])
		}
		if s.FootX != float64(s.TileX*32+16) || s.FootY != float64(s.TileY*32+30) {
			t.Fatalf("pew seat %s foot anchors wrong: %+v", s.ID, s)
		}
		if s.SitFootX != s.FootX || s.SitFootY != s.FootY {
			t.Fatalf("pew seat %s SitFoot anchors wrong: %+v", s.ID, s)
		}
		if s.SlotIndex < 0 || s.SlotIndex > 2 {
			t.Fatalf("pew seat %s SlotIndex = %d, want 0..2", s.ID, s.SlotIndex)
		}
		// AnchorDX must equal the seat offset from the 3-tile block centre.
		blockFootX := s.FootX - s.AnchorDX
		// Block left tile = TileX-SlotIndex, run length 3 => centre = left+1.
		wantBlockFootX := float64((s.TileX-s.SlotIndex+1)*32 + 16)
		if blockFootX != wantBlockFootX {
			t.Fatalf("pew seat %s AnchorDX=%v gives block foot %v, want %v", s.ID, s.AnchorDX, blockFootX, wantBlockFootX)
		}
	}
	// Middle slot of the inner-left row-9 block.
	seat, ok := eng.SeatByID("chapel:9,9")
	if !ok {
		t.Fatal("missing pew seat chapel:9,9")
	}
	if seat.SlotIndex != 1 || seat.AnchorDX != 0 || seat.FootX != 9*32+16 {
		t.Fatalf("middle slot seat unexpected: %+v", seat)
	}
	leftSlot, _ := eng.SeatByID("chapel:8,9")
	rightSlot, _ := eng.SeatByID("chapel:10,9")
	if leftSlot.AnchorDX != -32 || rightSlot.AnchorDX != 32 {
		t.Fatalf("edge slot AnchorDX = %v/%v, want -32/+32", leftSlot.AnchorDX, rightSlot.AnchorDX)
	}

	// Reachability BFS: spawn -> K, exit, and a walkable tile adjacent to every seat.
	eng.Screen = ScreenExplore
	seen := reachableWalkableTiles(eng.Map, ZoneChapel)
	if !seen[7][14] {
		t.Fatal("chapel K approach is unreachable from spawn")
	}
	if !seen[18][14] || !seen[18][13] || !seen[18][15] {
		t.Fatal("chapel exit tiles are unreachable from spawn")
	}
	for _, s := range seats {
		adjacent := false
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := s.TileX+d[0], s.TileY+d[1]
			if ny >= 0 && ny < eng.Map.Height && nx >= 0 && nx < len(eng.Map.Tiles[ny]) && seen[ny][nx] {
				adjacent = true
				break
			}
		}
		if !adjacent {
			t.Fatalf("pew seat %s has no reachable adjacent tile", s.ID)
		}
	}

	// Sit/Stand flow on a chapel pew: approach from the aisle below seat (9,9).
	eng.Map.PlayerX, eng.Map.PlayerY = 9, 10
	near, ok := eng.NearbySeat("up")
	if !ok || near.ID != "chapel:9,9" {
		t.Fatalf("NearbySeat(up) = %+v ok=%v, want chapel:9,9", near, ok)
	}
	if !eng.CanSit(near.ID) {
		t.Fatal("CanSit should be true near an empty pew seat")
	}
	if !eng.Sit(near.ID) {
		t.Fatal("Sit failed on empty pew seat")
	}
	if !eng.IsSitting() {
		t.Fatal("IsSitting false after pew Sit")
	}
	if got, ok := eng.SittingSeat(); !ok || got.ID != near.ID || got.Facing != "up" {
		t.Fatalf("SittingSeat = %+v ok=%v, want up-facing chapel:9,9", got, ok)
	}
	if eng.Map.PlayerX != 9 || eng.Map.PlayerY != 10 {
		t.Fatal("Sit must not change player tile coordinates")
	}
	eng.Move(0, -1)
	if eng.Map.PlayerX != 9 || eng.Map.PlayerY != 10 {
		t.Fatal("Move succeeded while seated on pew")
	}
	if eng.Sit("chapel:9,9") {
		t.Fatal("second Sit on occupied pew seat should fail")
	}
	// Far spawn seat cannot be sat from.
	eng.StandUp()
	eng.Map.PlayerX, eng.Map.PlayerY = 14, 17
	if eng.Sit("chapel:9,9") {
		t.Fatal("Sit on far pew seat should fail")
	}
	// Sit on a neighboring slot from the aisle and clear on zone change.
	eng.Map.PlayerX, eng.Map.PlayerY = 10, 10
	if !eng.Sit("chapel:10,9") {
		t.Fatal("Sit failed on next pew slot")
	}
	eng.ReturnToTown()
	if eng.IsSitting() {
		t.Fatal("returning to town must clear pew sitting")
	}
	eng.EnterChapel()
	eng.Map.PlayerX, eng.Map.PlayerY = 9, 10
	if !eng.Sit("chapel:9,9") {
		t.Fatal("Sit failed after re-entering chapel")
	}
	eng.StartCombat("slime", 10, 10, true)
	if eng.IsSitting() {
		t.Fatal("StartCombat must clear pew sitting")
	}
}
