package game

import "testing"

func TestWorldRoutes(t *testing.T) {
	e := newTestEngine(t, "knight")
	for _, id := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		e.CityID = id
		for _, zone := range []ZoneType{ZoneTown, ZoneWilds} {
			e.Zone = zone
			e.LoadCurrentMap()
			m := e.Map
			start := [2]int{m.PlayerX, m.PlayerY}
			queue := [][2]int{start}
			seen := map[[2]int]bool{start: true}
			for len(queue) > 0 {
				p := queue[0]
				queue = queue[1:]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					x, y := p[0]+d[0], p[1]+d[1]
					q := [2]int{x, y}
					if y < 0 || y >= m.Height || x < 0 || x >= len(m.Tiles[y]) || seen[q] || isSolidTile(m.Tiles[y][x]) || e.isBlockedByBuildingWall(x, y) {
						continue
					}
					seen[q] = true
					// Facilities and exits change screens. Routes must not use them as corridors.
					switch m.Tiles[y][x] {
					case 'T', 'M', 'B', 'A', '>', '<', '1', '2':
						continue
					}
					queue = append(queue, q)
				}
			}
			for y, row := range m.Tiles {
				for x, c := range row {
					switch c {
					case 'T', 'M', 'B', 'A', '>', '<', '1', '2', '$', '*':
						if !seen[[2]int{x, y}] {
							t.Errorf("%s unreachable %c at %d,%d", id, c, x, y)
						}
					}
				}
			}
		}
	}
}
