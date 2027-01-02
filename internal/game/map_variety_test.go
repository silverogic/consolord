package game

import (
	"fmt"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

// mapVarietyExpectedDims pins the intentional per-city town/wilds sizes added
// by the map-variety pass. Towns and wilds each use four distinct sizes.
var mapVarietyExpectedDims = map[string][2]int{
	"alderbury/town":   {60, 28},
	"alderbury/wilds":  {62, 32},
	"eisenberg/town":   {64, 34},
	"eisenberg/wilds":  {62, 34},
	"bruges/town":      {70, 28},
	"bruges/wilds":     {70, 26},
	"winchester/town":  {54, 32},
	"winchester/wilds": {54, 32},
}

func expectedDims(city string, zone ZoneType) (int, int) {
	z := "town"
	if zone == ZoneWilds {
		z = "wilds"
	}
	d, ok := mapVarietyExpectedDims[city+"/"+z]
	if !ok {
		panic(fmt.Sprintf("missing expected dims for %s/%s", city, z))
	}
	return d[0], d[1]
}

func mapRowsFor(city data.CityDef, zone ZoneType) []string {
	if zone == ZoneWilds {
		return city.WildsMap
	}
	return city.TownMap
}

func TestAllMapsRectangularAndDistinctSizes(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	if len(cat.Cities) != 4 {
		t.Fatalf("cities = %d, want 4", len(cat.Cities))
	}
	townSizes := map[[2]int]string{}
	wildsSizes := map[[2]int]string{}
	for _, city := range cat.Cities {
		for _, zone := range []ZoneType{ZoneTown, ZoneWilds} {
			rows := mapRowsFor(city, zone)
			wantW, wantH := expectedDims(city.ID, zone)
			if len(rows) != wantH {
				t.Fatalf("%s/%s height = %d, want %d", city.ID, zone, len(rows), wantH)
			}
			for y, row := range rows {
				rr := []rune(row)
				if len(rr) != wantW {
					t.Fatalf("%s/%s row %d width = %d, want %d", city.ID, zone, y, len(rr), wantW)
				}
				for x, ch := range rr {
					if ch == ' ' || ch == '\t' || ch == 0 {
						t.Fatalf("%s/%s has void tile at (%d,%d)", city.ID, zone, x, y)
					}
				}
			}
			// Outer edge must be solid terrain/wall/water with only exit gate markers open.
			for y := 0; y < wantH; y++ {
				for x := 0; x < wantW; x++ {
					if x != 0 && y != 0 && x != wantW-1 && y != wantH-1 {
						continue
					}
					ch := []rune(rows[y])[x]
					isGate := ch == '>' || ch == '<' || ch == '1' || ch == '2'
					if !isSolidTile(ch) && !isGate {
						t.Fatalf("%s/%s edge (%d,%d) = %q is neither solid nor an exit gate", city.ID, zone, x, y, ch)
					}
				}
			}
			size := [2]int{wantW, wantH}
			bucket := townSizes
			if zone == ZoneWilds {
				bucket = wildsSizes
			}
			if other, dup := bucket[size]; dup {
				t.Fatalf("%s/%s size %dx%d duplicates %s", city.ID, zone, wantW, wantH, other)
			}
			bucket[size] = city.ID

			slashes, backslashes := 0, 0
			for _, row := range rows {
				for _, ch := range row {
					switch ch {
					case TileDiagSlash:
						slashes++
					case TileDiagBackslash:
						backslashes++
					}
				}
			}
			if slashes == 0 || backslashes == 0 {
				t.Fatalf("%s/%s diagonal markers = /:%d \\:%d, want both directions present", city.ID, zone, slashes, backslashes)
			}
		}
	}
	if len(townSizes) != 4 {
		t.Fatalf("distinct town sizes = %d, want 4", len(townSizes))
	}
	if len(wildsSizes) != 4 {
		t.Fatalf("distinct wilds sizes = %d, want 4", len(wildsSizes))
	}
}

func TestMapVarietyReachabilityOfFacilitiesPropsAndNPCs(t *testing.T) {
	eng := newTestEngine(t, "knight")
	cat := eng.Cat
	for _, city := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		for _, zone := range []ZoneType{ZoneTown, ZoneWilds} {
			eng.CityID = city
			eng.Zone = zone
			eng.Screen = ScreenExplore
			eng.LoadCurrentMap()
			m := eng.Map
			wantW, wantH := expectedDims(city, zone)
			if m.Width != wantW || m.Height != wantH {
				t.Fatalf("%s/%s loaded dims = %dx%d, want %dx%d", city, zone, m.Width, m.Height, wantW, wantH)
			}
			if m.PlayerX < 0 || m.PlayerX >= m.Width || m.PlayerY < 0 || m.PlayerY >= m.Height {
				t.Fatalf("%s/%s spawn out of bounds: (%d,%d)", city, zone, m.PlayerX, m.PlayerY)
			}
			if isSolidTile(m.Tiles[m.PlayerY][m.PlayerX]) || eng.isBlockedByBuildingWall(m.PlayerX, m.PlayerY) {
				t.Fatalf("%s/%s spawn (%d,%d) is on solid/blocked tile %q", city, zone, m.PlayerX, m.PlayerY, m.Tiles[m.PlayerY][m.PlayerX])
			}
			// BFS from spawn through walkable terrain. Facility trigger tiles are
			// endpoints (entering them changes screens) and solid markers are
			// approached from an adjacent reachable tile.
			start := [2]int{m.PlayerX, m.PlayerY}
			seen := map[[2]int]bool{start: true}
			queue := [][2]int{start}
			for len(queue) > 0 {
				p := queue[0]
				queue = queue[1:]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					x, y := p[0]+d[0], p[1]+d[1]
					q := [2]int{x, y}
					if y < 0 || y >= m.Height || x < 0 || x >= len(m.Tiles[y]) || seen[q] {
						continue
					}
					ch := m.Tiles[y][x]
					if isSolidTileInZone(ch, zone) || eng.isBlockedByBuildingWall(x, y) {
						continue
					}
					seen[q] = true
					switch ch {
					case 'T', 'A', 'M', 'B', '>', '<', '1', '2':
						continue
					}
					queue = append(queue, q)
				}
			}
			walkableMarkers := ""
			solidMarkers := ""
			if zone == ZoneTown {
				walkableMarkers = "TMAB><12" // building doors/board triggers + exits
				solidMarkers = "FHVDbaN"    // buildings, bench, anvil, legacy NPC
			} else {
				walkableMarkers = "<12$*"
				solidMarkers = ""
			}
			for y := 0; y < m.Height; y++ {
				for x := 0; x < len(m.Tiles[y]); x++ {
					ch := m.Tiles[y][x]
					if containsRune(walkableMarkers, ch) {
						if !seen[[2]int{x, y}] {
							t.Errorf("%s/%s %c at (%d,%d) unreachable from spawn", city, zone, ch, x, y)
						}
					}
					if containsRune(solidMarkers, ch) {
						adjacentOK := false
						for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
							if seen[[2]int{x + d[0], y + d[1]}] {
								adjacentOK = true
								break
							}
						}
						if !adjacentOK {
							t.Errorf("%s/%s solid marker %c at (%d,%d) has no reachable approach tile", city, zone, ch, x, y)
						}
					}
				}
			}
			// Legacy town gate '>' must exist and be reachable in town; wilds exits too.
			if zone == ZoneTown {
				foundGate := false
				for y := 0; y < m.Height && !foundGate; y++ {
					for x := 0; x < len(m.Tiles[y]); x++ {
						if m.Tiles[y][x] == '>' && seen[[2]int{x, y}] {
							foundGate = true
							break
						}
					}
				}
				if !foundGate {
					t.Errorf("%s town has no reachable '>' wilds gate", city)
				}
			}
		}
	}
	// Also validate roster town placements (day + night schedules) stay walkable
	// on the resized maps at their existing npc_roster.yaml coordinates.
	for _, city := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		eng.CityID = city
		eng.Zone = ZoneTown
		eng.LoadCurrentMap()
		for _, spec := range cat.NPCsByCity[city] {
			if spec.RoleKey == "" {
				continue
			}
			for _, minute := range []int{10 * 60, 22 * 60} {
				pl, _ := data.NpcPlacementAt(spec, minute)
				zone := pl.Zone
				if zone == "" {
					zone = spec.Zone
				}
				if zone != "town" || pl.X == nil || pl.Y == nil {
					continue
				}
				x, y := *pl.X, *pl.Y
				if y < 0 || y >= eng.Map.Height || x < 0 || x >= len(eng.Map.Tiles[y]) {
					t.Errorf("roster NPC %s placement (%d,%d) out of bounds in %s", spec.ID, x, y, city)
					continue
				}
				if isSolidTileInZone(eng.Map.Tiles[y][x], ZoneTown) || eng.isBlockedByBuildingWall(x, y) {
					t.Errorf("roster NPC %s placement (%d,%d) blocked by tile %q in %s", spec.ID, x, y, eng.Map.Tiles[y][x], city)
				}
			}
		}
	}
}

func containsRune(s string, target rune) bool {
	for _, r := range s {
		if r == target {
			return true
		}
	}
	return false
}
