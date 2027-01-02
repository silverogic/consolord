package game

import "github.com/silverogic/consolord/internal/data"

// tavernInteriorRows is the enlarged tavern hall (28x14 incl. walls, main
// floor 26x12) with a small side bedroom (7x7 incl. walls, interior 6x5)
// attached on the right through a partition wall with a one-tile doorway.
// '|' marks the vertical interior partition wall, '-' the side-room top/bottom
// walls, and ' ' marks the exterior void outside the building footprint.
var tavernInteriorRows = []string{
	"############################       ",
	"#..F.......................#       ",
	"#.f......K..K............f.#       ",
	"#..Oh....KKKK.........h....|-------",
	"#..hth...CCCCCCCCC...hth...|..R...#",
	"#...h....CCCChCCCC....h....|..R...#",
	"#........CCChthCCC................#",
	"#........CCCChCCCC.........|......#",
	"#...h....CCCCCCCCC....h..O.|....f.#",
	"#..hth...............hth...|-------",
	"#...h.................h....#       ",
	"#.O..........@.............#       ",
	"#......f...........f.....O.#       ",
	"############<<<#############       ",
}

// chapelInteriorRows is the 29x19 chapel: a stepped apse (rows 0..3), a
// raised dais with a single pulpit and bishop marker (D/T/B, rows 4..5),
// steps (S, row 6), a prayer approach tile (K, row 7), a crimson centre
// runner (C, x=13..15), two symmetrical rows of 3-tile pew blocks (p, rows
// 9 and 12) separated by 2-tile cross aisles and 2 blank walkable rows, and
// a 3-wide exit (<) centred on the x=14 axis.
//
// Pew layout (rows 9 and 12, mirror-symmetric about x=14):
//
//	interior x=1..27:  side aisle 2 | pew 3 | aisle 2 | pew 3 | aisle 2 | CCC | ...
//	                   blocks at x=3..5, 8..10 (left) and 18..20, 23..25 (right)
//
// Rows 0..8 (apse/dais/steps/K/front aisle), rows 13..18 (rear aisles,
// fonts at 15, candelabras at 16, spawn at 17, exit at 18) keep the P1
// anchors untouched.
var chapelInteriorRows = []string{
	"#############################",
	"###########.......###########",
	"#########...........#########",
	"#######...............#######",
	"#..........DDDBDDD..........#",
	"#..........DDDTDDD..........#",
	"#.........L.SSSSS.L.........#",
	"#............CKC............#",
	"#............CCC............#",
	"#..ppp..ppp..CCC..ppp..ppp..#",
	"#............CCC............#",
	"#............CCC............#",
	"#..ppp..ppp..CCC..ppp..ppp..#",
	"#............CCC............#",
	"#............CCC............#",
	"#.........f..CCC..f.........#",
	"#....L.......CCC.......L....#",
	"#............C@C............#",
	"#############<<<#############",
}

// TavernInteriorRows and ChapelInteriorRows expose the ASCII interior maps for
// tooling/proof rendering (the maps themselves stay engine-private).
func TavernInteriorRows() []string { return tavernInteriorRows }
func ChapelInteriorRows() []string { return chapelInteriorRows }

// LoadCurrentMap parses the active city's town, wilds, tavern, or chapel interior ASCII map into Engine.Map.
func (e *Engine) LoadCurrentMap() {
	city := e.CurrentCity()
	rows := city.TownMap
	switch e.Zone {
	case ZoneWilds:
		rows = city.WildsMap
	case ZoneTavern:
		rows = tavernInteriorRows
	case ZoneChapel:
		rows = chapelInteriorRows
	}
	h := len(rows)
	w := 0
	if h > 0 {
		w = len([]rune(rows[0]))
	}
	tiles := make([][]rune, h)
	baseTiles := make([][]rune, h)
	px, py := 2, 2
	for y, line := range rows {
		r := []rune(line)
		tiles[y] = make([]rune, len(r))
		baseTiles[y] = make([]rune, len(r))
		for x, ch := range r {
			if ch == '@' {
				px, py = x, y
				tiles[y][x] = '.'
				baseTiles[y][x] = '.'
			} else {
				tiles[y][x] = ch
				baseTiles[y][x] = ch
			}
		}
	}
	// Infer underlying terrain (',' grass vs '.' road) beneath dynamic entities & wilds props
	for y := 0; y < h; y++ {
		for x := 0; x < len(tiles[y]); x++ {
			ch := tiles[y][x]
			if ch == '.' || ch == ',' || ch == '#' || IsDiagWallTile(ch) || ch == '~' || ch == '=' || ch == ':' || ch == '_' || ch == '"' || ch == ' ' || ((e.Zone == ZoneTavern || e.Zone == ZoneChapel) && (ch == 'C' || ch == 'S' || ch == 'D' || ch == 'T' || ch == 'B' || ch == 'p' || ch == 'L' || ch == 'f')) {
				continue
			}
			grassNeighbors := 0
			roadNeighbors := 0
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if ny >= 0 && ny < h && nx >= 0 && nx < len(tiles[ny]) {
					nb := tiles[ny][nx]
					if nb == ',' || nb == '^' || nb == 'r' || nb == 'u' {
						grassNeighbors++
					} else if nb == '.' || nb == '=' || nb == '<' || nb == '>' || nb == '_' {
						roadNeighbors++
					}
				}
			}
			if ch == '^' || ch == 'r' || ch == 'u' || grassNeighbors > roadNeighbors || (e.Zone == ZoneWilds && grassNeighbors >= 1 && roadNeighbors == 0) {
				baseTiles[y][x] = ','
			} else {
				baseTiles[y][x] = '.'
			}
		}
	}
	e.Map = &TileMap{
		Width:     w,
		Height:    h,
		Tiles:     tiles,
		BaseTiles: baseTiles,
		PlayerX:   px,
		PlayerY:   py,
	}
	e.resetSeating()
	// P2-2: rebuild the current zone's multi-NPC states from schedule/time.
	e.npcSignatureKey = ""
	e.NPCStates = nil
	e.SyncNPCStates()
}

func isSolidTile(ch rune) bool {
	switch ch {
	case '#', TileDiagSlash, TileDiagBackslash, ' ', '~', '^', '+', '-', '|', ':', 'W', 'L', 'H', 'O', 'F', 't', 'h',
		'D', 'V', 'U', 'c', 'x', 'y', 'P', 'I', 'r', 'u', 'X', 'E', 'Z', 'p', 'N', 'b', 'a':
		return true
	default:
		return false
	}
}

// isSolidTileInZone applies zone-scoped marker solidity on top of the global
// tile collision table. 'B' and 'T' are walkable town triggers (quest board /
// tavern door), but inside the chapel they mark the bishop and pulpit on the
// raised dais and are blocked. 'D' (dais), 'S' (steps) and 'p'/'L' keep their
// shared collision behavior from isSolidTile / Move interactions.
func isSolidTileInZone(ch rune, zone ZoneType) bool {
	if isSolidTile(ch) {
		return true
	}
	// Tavern 'K' tiles are the solid ㄷ-shaped bar counter wrapping the keeper;
	// the player interacts across the counter from the south (NearbyFacility /
	// NearbyNPC both use a 2-tile box). Chapel 'K' stays the walkable approach
	// tile in front of the dais.
	if zone == ZoneTavern && ch == 'K' {
		return true
	}
	return zone == ZoneChapel && (ch == 'B' || ch == 'T')
}

// isBlockedByBuildingWall enforces a solid multi-tile footprint matching the rendered 2.5D
// building silhouette so the player never clips through building walls or roofs, while leaving
// ONLY the front doorway (bx, by) open for natural south-side entry.
// Tavern ('T') has its doorway at 32.5% from the left edge, so its footprint spans [-1..+3] around T.
// This invisible 5x3 box is the *collision* footprint only — the visible sprite silhouette is
// wider/taller (2.5D facade). The sprite-side door anchor and window points live in
// internal/gfx/building_meta.go (BuildingMeta.FootprintW/D mirror this box); keep them in sync
// when redrawing building art, but do not derive collision from sprite alpha.
func (e *Engine) isBlockedByBuildingWall(nx, ny int) bool {
	if e.Zone != ZoneTown || e.Map == nil {
		return false
	}
	cur := e.Map.Tiles[ny][nx]
	if cur == 'T' || cur == 'A' || cur == 'M' || cur == 'B' || cur == '>' {
		return false
	}
	for dy := 0; dy <= 2; dy++ {
		for dx := -3; dx <= 2; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			bx, by := nx+dx, ny+dy
			if by < 0 || by >= e.Map.Height || bx < 0 || bx >= len(e.Map.Tiles[by]) {
				continue
			}
			b := e.Map.Tiles[by][bx]
			if b == 'T' {
				// nx - bx == -dx; tavern extends 1 tile left (dx==1) and 3 tiles right (dx==-3..-1)
				if dx >= -3 && dx <= 1 {
					return true
				}
			} else if (b == 'A' || b == 'F' || b == 'D' || b == 'H') && dx >= -2 && dx <= 2 {
				return true
			}
		}
	}
	return false
}

func (e *Engine) monsterBySymbol(ch rune) (data.MonsterDef, bool) {
	sym := string(ch)
	for _, m := range e.Cat.Monsters {
		if m.Symbol == sym {
			return m, true
		}
	}
	return data.MonsterDef{}, false
}

// Move moves the player 1 tile on the 2D map and handles collisions/pickups/encounters.
func (e *Engine) Move(dx, dy int) {
	if e.Screen != ScreenExplore || e.Map == nil || e.IsSitting() {
		return
	}
	nx := e.Map.PlayerX + dx
	ny := e.Map.PlayerY + dy
	if ny < 0 || ny >= e.Map.Height || nx < 0 || nx >= len(e.Map.Tiles[ny]) {
		return
	}
	target := e.Map.Tiles[ny][nx]
	if isSolidTileInZone(target, e.Zone) || e.isBlockedByBuildingWall(nx, ny) {
		return
	}
	if _, occupied := e.npcAt(nx, ny); occupied {
		return
	}

	// Stepping into facilities or interconnected world road gates in town
	if e.Zone == ZoneTown {
		if ex, ok := e.ExitForTile(target); ok {
			e.StepThroughExit(ex)
			return
		}
		switch target {
		case 'T':
			e.EnterTavern()
			return
		case 'A':
			e.EnterChapel()
			return
		case 'M':
			e.Screen = ScreenMarket
			return
		case 'B':
			e.Screen = ScreenBoard
			return
		case '>':
			e.EnterWilds()
			return
		}
	}

	// Walkable Tavern Interior interactions
	if e.Zone == ZoneTavern {
		switch target {
		case 'K':
			e.Screen = ScreenTavern
			return
		case 'R':
			e.RestAtTavern()
			return
		case '<':
			e.ReturnToTown()
			return
		}
	}

	// Walkable Chapel Interior interactions
	if e.Zone == ZoneChapel {
		switch target {
		case 'K':
			e.Screen = ScreenChapel
			return
		case '<':
			e.ReturnToTown()
			return
		}
	}

	// Wilds interactions & interconnected world exits
	if e.Zone == ZoneWilds {
		if ex, ok := e.ExitForTile(target); ok {
			e.StepThroughExit(ex)
			return
		}
		if target == '<' {
			e.ReturnToTown()
			return
		}
		if mon, ok := e.monsterBySymbol(target); ok {
			e.StartCombat(mon.ID, nx, ny, true)
			return
		}
		if target == '*' {
			e.Map.Tiles[ny][nx] = e.Map.BaseAt(nx, ny)
			e.Map.PlayerX, e.Map.PlayerY = nx, ny
			e.handleForage()
			return
		}
		if target == '$' {
			e.Map.Tiles[ny][nx] = e.Map.BaseAt(nx, ny)
			e.Map.PlayerX, e.Map.PlayerY = nx, ny
			gold := 18 + e.RNG.Intn(28)
			e.Player.Gold += gold
			e.Log(e.I18n.T("msg.chest", gold))
			return
		}
	}

	e.Map.PlayerX, e.Map.PlayerY = nx, ny
	e.StepCounter++

	// Gradual survival tick every 8 steps in wilds or 14 steps in town (none indoors)
	if e.Zone == ZoneTavern || e.Zone == ZoneChapel {
		return
	}
	interval := 14
	if e.Zone == ZoneWilds {
		interval = 8
	}
	if e.StepCounter%interval == 0 {
		e.applyStepHunger()
	}
}

func (e *Engine) applyStepHunger() {
	e.Player.Hunger = clamp(e.Player.Hunger-3, 0, e.Player.MaxHunger)
	if e.Player.Hunger == 0 {
		e.Player.HP = clamp(e.Player.HP-4, 1, e.Player.MaxHP)
		e.Log(e.I18n.T("msg.starving"))
	}
}

func (e *Engine) handleForage() {
	city := e.CurrentCity()
	if len(city.ForageItems) == 0 {
		return
	}
	itemID := city.ForageItems[e.RNG.Intn(len(city.ForageItems))]
	it := e.Cat.ItemByID[itemID]
	if e.AddItem(itemID, 1) {
		e.Log(e.I18n.T("msg.forage", it.Name.Get(e.I18n.Lang())))
	} else {
		e.Log(e.I18n.T("msg.bag_full", e.UsedCarry(), e.MaxCarry()))
	}
}

// NearbyFacility inspects a 2-tile radius around the player for contextual hints and [E] interaction.
func (e *Engine) NearbyFacility() rune {
	if e.Map == nil || e.IsSitting() {
		return 0
	}
	px, py := e.Map.PlayerX, e.Map.PlayerY
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := px+dx, py+dy
			if ny < 0 || ny >= e.Map.Height || nx < 0 || nx >= len(e.Map.Tiles[ny]) {
				continue
			}
			ch := e.Map.Tiles[ny][nx]
			switch e.Zone {
			case ZoneTown:
				switch ch {
				case 'T', 'A', 'M', 'B', '>', 'N':
					return ch
				}
			case ZoneTavern:
				switch ch {
				case 'K', 'R', '<':
					return ch
				}
			case ZoneChapel:
				switch ch {
				case 'K', 'T', 'B', '<':
					return ch
				}
			case ZoneWilds:
				if ch == '<' {
					return ch
				}
			}
		}
	}
	return 0
}

// Interact triggers the priority-resolved explore interaction when the player
// presses [E] or [Enter]: a nearby roster NPC (within 2 tiles, even across a
// solid counter tile) takes priority over facility triggers; otherwise the
// adjacent/wider facility or door action fires.
func (e *Engine) Interact() {
	if e.Screen != ScreenExplore || e.IsSitting() {
		return
	}
	inter := e.ResolveExploreInteraction()
	if inter.Kind == InteractionNPC {
		e.StartDialogueWithNPC(inter.NPC.ID)
		return
	}
	if inter.Kind != InteractionFacility {
		return
	}
	switch inter.Facility {
	case 'T':
		if e.Zone == ZoneChapel {
			e.Screen = ScreenChapel
		} else {
			e.EnterTavern()
		}
	case 'A':
		e.EnterChapel()
	case 'M':
		e.Screen = ScreenMarket
	case 'B':
		if e.Zone == ZoneChapel {
			e.Screen = ScreenChapel
		} else {
			e.Screen = ScreenBoard
		}
	case 'N':
		e.StartDialogue()
	case '>':
		e.EnterWilds()
	case '<':
		e.ReturnToTown()
	case 'K':
		if e.Zone == ZoneChapel {
			e.Screen = ScreenChapel
		} else {
			e.Screen = ScreenTavern
		}
	case 'R':
		e.RestAtTavern()
	}
}

// MonsterMoveEvent records a single monster tile step for smooth client-side interpolation.
type MonsterMoveEvent struct {
	MonsterID string
	FromX     int
	FromY     int
	ToX       int
	ToY       int
}

// StepMonsters advances wilds monster wandering/chasing AI by 1 tile.
// Monsters patrol open tiles and gently stalk nearby players (respecting the town exit safe zone).
func (e *Engine) StepMonsters() []MonsterMoveEvent {
	if e.Screen != ScreenExplore || e.Zone != ZoneWilds || e.Map == nil {
		return nil
	}
	type monPos struct {
		x, y int
		ch   rune
		id   string
	}
	var list []monPos
	for y := 0; y < e.Map.Height; y++ {
		for x := 0; x < len(e.Map.Tiles[y]); x++ {
			ch := e.Map.Tiles[y][x]
			if mon, ok := e.monsterBySymbol(ch); ok {
				list = append(list, monPos{x: x, y: y, ch: ch, id: mon.ID})
			}
		}
	}

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	var events []MonsterMoveEvent

	for _, m := range list {
		// Each monster moves ~55% of ticks for natural organic pacing
		if e.RNG.Float64() > 0.55 {
			continue
		}
		if e.Map.Tiles[m.y][m.x] != m.ch {
			continue
		}

		dx := e.Map.PlayerX - m.x
		dy := e.Map.PlayerY - m.y
		dist := absInt(dx) + absInt(dy)

		var cand [][2]int
		// Stalk player if within 4 tiles and player is away from the '<' exit safe zone (x > 4)
		if dist <= 4 && e.Map.PlayerX > 4 {
			if absInt(dx) >= absInt(dy) && dx != 0 {
				cand = append(cand, [2]int{signInt(dx), 0})
			}
			if dy != 0 {
				cand = append(cand, [2]int{0, signInt(dy)})
			}
		}
		// Shuffle random wander fallback
		perm := e.RNG.Perm(4)
		for _, idx := range perm {
			cand = append(cand, dirs[idx])
		}

		for _, d := range cand {
			nx, ny := m.x+d[0], m.y+d[1]
			if ny < 1 || ny >= e.Map.Height-1 || nx < 2 || nx >= len(e.Map.Tiles[ny])-1 {
				continue
			}
			// Stepping onto player initiates combat
			if nx == e.Map.PlayerX && ny == e.Map.PlayerY {
				if e.Map.PlayerX > 4 {
					e.StartCombat(m.id, m.x, m.y, true)
					return events
				}
				continue
			}
			t := e.Map.Tiles[ny][nx]
			if t == '.' || t == ',' {
				e.Map.Tiles[m.y][m.x] = e.Map.BaseAt(m.x, m.y)
				e.Map.Tiles[ny][nx] = m.ch
				events = append(events, MonsterMoveEvent{
					MonsterID: m.id,
					FromX:     m.x,
					FromY:     m.y,
					ToX:       nx,
					ToY:       ny,
				})
				break
			}
		}
	}
	return events
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func signInt(v int) int {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}
