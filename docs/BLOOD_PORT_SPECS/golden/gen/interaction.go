// town_interaction_cases.json generator: multi-zone spawn routes, door/zone
// transitions, diagonal-wall blocking, NPC talk range, seating, and explore
// interaction priority — all driven through the real Engine via the same
// step vocabulary as the tavern/town movement fixtures.
//
// Routes are computed by a small BFS (pfFindPath) that replicates the
// engine's passability and transition rules so the emitted step lists are
// exact; every expected value is still captured from Engine state.
package main

import (
	"fmt"
	"path/filepath"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

// ---------------------------------------------------------------------------
// Pathfinder (replica of internal/game passability + transition rules)
// ---------------------------------------------------------------------------

// pfNode is one BFS state: city + zone + tile + in-game minutes (minutes only
// change on inter-city gates, +25, mirroring StepThroughExit world.go:203-206).
type pfNode struct {
	city string
	zone game.ZoneType
	x, y int
	mins int
}

type pfKey struct {
	city string
	zone game.ZoneType
}

type pfWorld struct {
	cat    *data.Catalog
	bundle *i18n.Bundle
	tiles  map[pfKey][][]rune
	spawn  map[pfKey][2]int
	npcs   map[[3]any]map[[2]int]bool // {city,zone,mins} -> occupied tiles
	monSym map[rune]bool
}

func zoneRows(cat *data.Catalog, city string, zone game.ZoneType) []string {
	switch zone {
	case game.ZoneTavern:
		return game.TavernInteriorRows()
	case game.ZoneChapel:
		return game.ChapelInteriorRows()
	case game.ZoneWilds:
		return cat.CityByID[city].WildsMap
	default:
		return cat.CityByID[city].TownMap
	}
}

func newPFWorld(cat *data.Catalog, bundle *i18n.Bundle) *pfWorld {
	w := &pfWorld{
		cat:    cat,
		bundle: bundle,
		tiles:  map[pfKey][][]rune{},
		spawn:  map[pfKey][2]int{},
		npcs:   map[[3]any]map[[2]int]bool{},
		monSym: map[rune]bool{},
	}
	for _, m := range cat.Monsters {
		for _, r := range m.Symbol {
			w.monSym[r] = true
		}
	}
	return w
}

func (w *pfWorld) tilesFor(city string, zone game.ZoneType) [][]rune {
	k := pfKey{city, zone}
	if t, ok := w.tiles[k]; ok {
		return t
	}
	rows := zoneRows(w.cat, city, zone)
	t := make([][]rune, len(rows))
	spawn := [2]int{2, 2}
	for y, line := range rows {
		r := []rune(line)
		cp := make([]rune, len(r))
		for x, ch := range r {
			if ch == '@' {
				spawn = [2]int{x, y}
				ch = '.'
			}
			cp[x] = ch
		}
		t[y] = cp
	}
	w.tiles[k] = t
	w.spawn[k] = spawn
	return t
}

// pfSolid replicates isSolidTile + isSolidTileInZone
// (internal/game/tilemap.go:146-173).
func pfSolid(ch rune, zone game.ZoneType) bool {
	switch ch {
	case '#', game.TileDiagSlash, game.TileDiagBackslash, ' ', '~', '^', '+', '-',
		'|', ':', 'W', 'L', 'H', 'O', 'F', 't', 'h',
		'D', 'V', 'U', 'c', 'x', 'y', 'P', 'I', 'r', 'u', 'X', 'E', 'Z', 'p', 'N', 'b', 'a':
		return true
	}
	if zone == game.ZoneTavern && ch == 'K' {
		return true
	}
	return zone == game.ZoneChapel && (ch == 'B' || ch == 'T')
}

// pfWallBlocked replicates isBlockedByBuildingWall (tilemap.go:183-212),
// town zone only: 5x3 footprints north of 'T'/'A'/'F'/'D'/'H' triggers.
func pfWallBlocked(tiles [][]rune, nx, ny int) bool {
	if ny < 0 || ny >= len(tiles) || nx < 0 || nx >= len(tiles[ny]) {
		return false
	}
	cur := tiles[ny][nx]
	if cur == 'T' || cur == 'A' || cur == 'M' || cur == 'B' || cur == '>' {
		return false
	}
	for dy := 0; dy <= 2; dy++ {
		for dx := -3; dx <= 2; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			bx, by := nx+dx, ny+dy
			if by < 0 || by >= len(tiles) || bx < 0 || bx >= len(tiles[by]) {
				continue
			}
			b := tiles[by][bx]
			if b == 'T' {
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

// pfNPCSet returns the roster-NPC-occupied tiles for city/zone/minutes,
// mirroring Engine.SyncNPCStates + npcAt (npc_runtime.go:87-178). NPCs never
// move in the harness (StepNPCs is not part of the step vocabulary).
func (w *pfWorld) pfNPCSet(city string, zone game.ZoneType, mins int) map[[2]int]bool {
	key := [3]any{city, string(zone), mins}
	if s, ok := w.npcs[key]; ok {
		return s
	}
	e, err := game.NewEngine(w.cat, w.bundle, "PF", "knight", 1)
	if err != nil {
		panic(err)
	}
	e.CityID = city
	e.DayMinutes = mins
	h := (mins / 60) % 24
	switch {
	case h >= 5 && h < 9:
		e.Time = game.TimeMorning
	case h >= 9 && h < 17:
		e.Time = game.TimeNoon
	case h >= 17 && h < 21:
		e.Time = game.TimeEvening
	default:
		e.Time = game.TimeNight
	}
	e.Zone = zone
	e.LoadCurrentMap()
	s := map[[2]int]bool{}
	for _, st := range e.NPCStatesInCurrentZone() {
		s[[2]int{st.TileX, st.TileY}] = true
	}
	w.npcs[key] = s
	return s
}

func (w *pfWorld) exitFor(city string, zone game.ZoneType, ch rune) (data.ExitDef, bool) {
	cityDef := w.cat.CityByID[city]
	var exits []data.ExitDef
	if zone == game.ZoneWilds {
		exits = cityDef.WildsExits
	} else {
		exits = cityDef.TownExits
	}
	s := string(ch)
	for _, ex := range exits {
		if ex.Tile == s {
			return ex, true
		}
	}
	return data.ExitDef{}, false
}

// pfStepResult describes one hypothetical engine.Move step.
type pfStepResult struct {
	kind   string // "move" | "screen" | "rest" | "combat" | "blocked"
	city   string
	zone   game.ZoneType
	x, y   int
	mins   int
	reason string // e.g. "screen:market" for terminal kinds
}

// pfStep mirrors Engine.Move (tilemap.go:225-338) for pathfinding: solid +
// building-wall + NPC collision, zone triggers, exits, and wilds encounters.
// Terminal kinds keep the player's current tile (the engine returns before
// updating PlayerX/Y for triggers).
func (w *pfWorld) pfStep(n pfNode, dx, dy int) pfStepResult {
	blocked := pfStepResult{kind: "blocked", city: n.city, zone: n.zone, x: n.x, y: n.y, mins: n.mins}
	nx, ny := n.x+dx, n.y+dy
	tiles := w.tilesFor(n.city, n.zone)
	if ny < 0 || ny >= len(tiles) || nx < 0 || nx >= len(tiles[ny]) {
		return blocked
	}
	ch := tiles[ny][nx]
	if pfSolid(ch, n.zone) {
		return blocked
	}
	if n.zone == game.ZoneTown && pfWallBlocked(tiles, nx, ny) {
		return blocked
	}
	if w.pfNPCSet(n.city, n.zone, n.mins)[[2]int{nx, ny}] {
		return blocked
	}

	term := func(kind, reason string) pfStepResult {
		return pfStepResult{kind: kind, city: n.city, zone: n.zone, x: n.x, y: n.y, mins: n.mins, reason: reason}
	}
	move := func(city string, zone game.ZoneType, x, y, mins int) pfStepResult {
		return pfStepResult{kind: "move", city: city, zone: zone, x: x, y: y, mins: mins}
	}

	switch n.zone {
	case game.ZoneTown:
		if ex, ok := w.exitFor(n.city, n.zone, ch); ok {
			return w.pfViaExit(n, ex)
		}
		switch ch {
		case 'T':
			sp := w.spawn[pfKey{n.city, game.ZoneTavern}]
			return move(n.city, game.ZoneTavern, sp[0], sp[1], n.mins)
		case 'A':
			sp := w.spawn[pfKey{n.city, game.ZoneChapel}]
			return move(n.city, game.ZoneChapel, sp[0], sp[1], n.mins)
		case 'M':
			return term("screen", "screen:market")
		case 'B':
			return term("screen", "screen:board")
		case '>':
			// EnterWilds fallback when no town_exits entry matches.
			sp := w.spawn[pfKey{n.city, game.ZoneWilds}]
			return move(n.city, game.ZoneWilds, sp[0], sp[1], n.mins)
		}
	case game.ZoneTavern:
		switch ch {
		case 'R':
			return term("rest", "trigger:vitals")
		case '<':
			return w.pfReturnToTown(n.city, game.ZoneTavern)
		}
	case game.ZoneChapel:
		switch ch {
		case 'K':
			return term("screen", "screen:chapel")
		case '<':
			return w.pfReturnToTown(n.city, game.ZoneChapel)
		}
	case game.ZoneWilds:
		if ex, ok := w.exitFor(n.city, n.zone, ch); ok {
			return w.pfViaExit(n, ex)
		}
		if ch == '<' {
			return w.pfReturnToTownWilds(n.city)
		}
		if w.monSym[ch] {
			return term("combat", "trigger:combat")
		}
		if ch == '*' || ch == '$' {
			// Consumables mutate the tile; not used as transit.
			return blocked
		}
	}
	return move(n.city, n.zone, nx, ny, n.mins)
}

// pfViaExit replicates StepThroughExit (world.go:192-238).
func (w *pfWorld) pfViaExit(n pfNode, ex data.ExitDef) pfStepResult {
	ncity := n.city
	if ex.ToCity != "" {
		ncity = ex.ToCity
	}
	nzone := game.ZoneTown
	if ex.ToZone == string(game.ZoneWilds) {
		nzone = game.ZoneWilds
	}
	mins := n.mins
	if ncity != n.city {
		mins += 25
	}
	tiles := w.tilesFor(ncity, nzone)
	// Spawn beside the first spawn_tile rune: neighbour order left, right,
	// down, up; walkable = !isSolidTile && !isBlockedByBuildingWall.
	if len(ex.SpawnTile) > 0 {
		want := rune(ex.SpawnTile[0])
		for y := 0; y < len(tiles); y++ {
			for x := 0; x < len(tiles[y]); x++ {
				if tiles[y][x] != want {
					continue
				}
				for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}} {
					nx, ny := x+d[0], y+d[1]
					if ny < 0 || ny >= len(tiles) || nx < 0 || nx >= len(tiles[ny]) {
						continue
					}
					if pfSolid(tiles[ny][nx], nzone) {
						continue
					}
					if nzone == game.ZoneTown && pfWallBlocked(tiles, nx, ny) {
						continue
					}
					return pfStepResult{kind: "move", city: ncity, zone: nzone, x: nx, y: ny, mins: mins}
				}
			}
		}
	}
	sp := w.spawn[pfKey{ncity, nzone}]
	return pfStepResult{kind: "move", city: ncity, zone: nzone, x: sp[0], y: sp[1], mins: mins}
}

// pfReturnToTown replicates ReturnToTown for interior exits (world.go:85-107):
// place one tile below the first 'T' (tavern) or 'A' (chapel) door, scanning
// rows top-down. No walkability check — the engine trusts the door front.
func (w *pfWorld) pfReturnToTown(city string, from game.ZoneType) pfStepResult {
	doorSym := 'T'
	if from == game.ZoneChapel {
		doorSym = 'A'
	}
	tiles := w.tilesFor(city, game.ZoneTown)
	for y := 0; y < len(tiles)-1; y++ {
		for x := 0; x < len(tiles[y]); x++ {
			if tiles[y][x] == doorSym {
				return pfStepResult{kind: "move", city: city, zone: game.ZoneTown, x: x, y: y + 1}
			}
		}
	}
	sp := w.spawn[pfKey{city, game.ZoneTown}]
	return pfStepResult{kind: "move", city: city, zone: game.ZoneTown, x: sp[0], y: sp[1]}
}

// pfReturnToTownWilds is the engine fallback when a wilds '<' has no ExitDef:
// beside the first '>' gate (world.go:118-134).
func (w *pfWorld) pfReturnToTownWilds(city string) pfStepResult {
	tiles := w.tilesFor(city, game.ZoneTown)
	for y := 0; y < len(tiles); y++ {
		for x := 0; x < len(tiles[y]); x++ {
			if tiles[y][x] != '>' {
				continue
			}
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if ny >= 0 && ny < len(tiles) && nx >= 0 && nx < len(tiles[ny]) &&
					!pfSolid(tiles[ny][nx], game.ZoneTown) && !pfWallBlocked(tiles, nx, ny) {
					return pfStepResult{kind: "move", city: city, zone: game.ZoneTown, x: nx, y: ny}
				}
			}
		}
	}
	sp := w.spawn[pfKey{city, game.ZoneTown}]
	return pfStepResult{kind: "move", city: city, zone: game.ZoneTown, x: sp[0], y: sp[1]}
}

var pfDirs = []struct {
	dx, dy int
	dir    string
}{
	{1, 0, "right"}, {-1, 0, "left"}, {0, 1, "down"}, {0, -1, "up"},
}

// pfFindPath BFS over (city,zone,x,y,mins). goal is evaluated as
// goal("node", n) for standing positions and goal(reason, n) for terminal
// triggers (screen/rest/combat) where n is the unchanged player tile.
// Returns the move steps plus the node where the goal matched.
func (w *pfWorld) pfFindPath(start pfNode, goal func(reason string, n pfNode) bool) ([]Step, pfNode, error) {
	prev := map[pfNode]pfNode{}
	dirTo := map[pfNode]string{}
	visited := map[pfNode]bool{start: true}
	queue := []pfNode{start}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if goal("node", n) {
			return pfReconstruct(start, n, prev, dirTo), n, nil
		}
		for _, d := range pfDirs {
			res := w.pfStep(n, d.dx, d.dy)
			if res.kind == "blocked" {
				continue
			}
			nn := pfNode{city: res.city, zone: res.zone, x: res.x, y: res.y, mins: res.mins}
			if res.kind != "move" {
				if goal(res.reason, nn) {
					steps := pfReconstruct(start, n, prev, dirTo)
					return append(steps, Step{Type: "move", Dir: d.dir}), nn, nil
				}
				continue
			}
			if visited[nn] {
				continue
			}
			visited[nn] = true
			prev[nn] = n
			dirTo[nn] = d.dir
			queue = append(queue, nn)
		}
	}
	return nil, pfNode{}, fmt.Errorf("no path from %s/%s(%d,%d)", start.city, start.zone, start.x, start.y)
}

func pfReconstruct(start, goal pfNode, prev map[pfNode]pfNode, dirTo map[pfNode]string) []Step {
	var rev []string
	for n := goal; n != start; n = prev[n] {
		rev = append(rev, dirTo[n])
	}
	steps := make([]Step, 0, len(rev))
	for i := len(rev) - 1; i >= 0; i-- {
		steps = append(steps, Step{Type: "move", Dir: rev[i]})
	}
	return steps
}

// ---------------------------------------------------------------------------
// Case assembly helpers
// ---------------------------------------------------------------------------

func pfMoveSteps(dirs ...string) []Step {
	out := make([]Step, 0, len(dirs))
	for _, d := range dirs {
		out = append(out, Step{Type: "move", Dir: d})
	}
	return out
}

// pfGoalPos matches an exact standing tile.
func pfGoalPos(city string, zone game.ZoneType, x, y int) func(string, pfNode) bool {
	return func(reason string, n pfNode) bool {
		return reason == "node" && n.city == city && n.zone == zone && n.x == x && n.y == y
	}
}

// pfGoalNeighbor matches any tile orthogonally adjacent to (tx,ty) — used to
// path next to solid props (well 'W', fountain 'U', anvil 'a', ...).
func pfGoalNeighbor(city string, zone game.ZoneType, tx, ty int) func(string, pfNode) bool {
	return func(reason string, n pfNode) bool {
		if reason != "node" || n.city != city || n.zone != zone {
			return false
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if n.x+d[0] == tx && n.y+d[1] == ty {
				return true
			}
		}
		return false
	}
}

// pfFindMarker locates the first rune in a city map (row-major), mirroring
// the engine's door scans.
func pfFindMarker(cat *data.Catalog, city string, zone game.ZoneType, sym rune) (int, int, bool) {
	for y, row := range zoneRows(cat, city, zone) {
		for x, ch := range []rune(row) {
			if ch == sym {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// pfGoalScreen matches opening a facility screen (terminal reason
// "screen:<name>").
func pfGoalScreen(screen string) func(string, pfNode) bool {
	return func(reason string, n pfNode) bool {
		return reason == "screen:"+screen
	}
}

// pfDiagLeg routes from start to any walkable neighbour of the solid diag
// tile (tx,ty), appends a probe move into it (engine records blocked:true),
// and returns the accumulated steps plus the unchanged end node.
func (w *pfWorld) pfDiagLeg(steps []Step, start pfNode, city string, zone game.ZoneType, tx, ty int) ([]Step, pfNode, error) {
	s, end, err := w.pfFindPath(start, pfGoalNeighbor(city, zone, tx, ty))
	if err != nil {
		return nil, pfNode{}, err
	}
	d, ok := pfDirToward(end.x, end.y, tx, ty)
	if !ok {
		return nil, pfNode{}, fmt.Errorf("end (%d,%d) not adjacent to diag tile (%d,%d)", end.x, end.y, tx, ty)
	}
	s = append(s, Step{Type: "move", Dir: d})
	return append(steps, s...), end, nil
}

// pfDirToward returns the single-axis dir from (x,y) to an orthogonally
// adjacent (tx,ty).
func pfDirToward(x, y, tx, ty int) (string, bool) {
	switch {
	case tx == x+1 && ty == y:
		return "right", true
	case tx == x-1 && ty == y:
		return "left", true
	case ty == y+1 && tx == x:
		return "down", true
	case ty == y-1 && tx == x:
		return "up", true
	}
	return "", false
}

// ---------------------------------------------------------------------------
// Fixture assembly
// ---------------------------------------------------------------------------

type mapBlockJSON struct {
	Zone   string   `json:"zone"`
	Width  int      `json:"width"`
	Height int      `json:"height"`
	Rows   []string `json:"rows"`
	Spawn  struct {
		X int `json:"x"`
		Y int `json:"y"`
	} `json:"spawn"`
}

func mapBlockFor(cat *data.Catalog, city string, zone game.ZoneType) mapBlockJSON {
	var mb mapBlockJSON
	rows := zoneRows(cat, city, zone)
	mb.Zone = string(zone)
	mb.Height = len(rows)
	if len(rows) > 0 {
		mb.Width = len([]rune(rows[0]))
	}
	mb.Rows = append([]string(nil), rows...)
	// '@' spawn, same rule as LoadCurrentMap (default 2,2).
	mb.Spawn.X, mb.Spawn.Y = 2, 2
	for y, row := range rows {
		for x, ch := range []rune(row) {
			if ch == '@' {
				mb.Spawn.X, mb.Spawn.Y = x, y
				goto done
			}
		}
	}
done:
	return mb
}

type townInteractionFixture struct {
	Fixture        string                  `json:"fixture"`
	Version        int                     `json:"version"`
	Source         sourceInfo              `json:"source"`
	StepVocabulary map[string]string       `json:"step_vocabulary"`
	Maps           map[string]mapBlockJSON `json:"maps"`
	Cases          []movementCaseJSON      `json:"cases"`
}

func (w *pfWorld) pfRoute(id, desc, classID string, mins int, startX, startY int, city string, zone game.ZoneType, goal func(string, pfNode) bool, facing string, tail []Step) (movementCaseDef, error) {
	steps, end, err := w.pfFindPath(pfNode{city: city, zone: zone, x: startX, y: startY, mins: mins}, goal)
	if err != nil {
		return movementCaseDef{}, fmt.Errorf("%s: %w", id, err)
	}
	_ = end
	steps = append(steps, tail...)
	return movementCaseDef{
		ID: id, Desc: desc, ClassID: classID, DayMinutes: mins,
		StartX: startX, StartY: startY, Facing: facing, Steps: steps,
		CityID: city, Zone: zone,
	}, nil
}

func genTownInteraction(outDir string, cat *data.Catalog, bundle *i18n.Bundle, commit string) error {
	w := newPFWorld(cat, bundle)
	const noon = 9 * 60
	var defs []movementCaseDef
	must := func(d movementCaseDef, err error) error {
		if err != nil {
			return err
		}
		defs = append(defs, d)
		return nil
	}

	// ---- Spawn routes: one case per (city, destination) ----
	cityOrder := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	type routeSpec struct {
		suffix    string
		kind      string // "doorT" | "doorA" | "smithy" | "prop" | "wilds"
		sym       rune   // marker for "smithy"/"prop"
		extraTail []Step
	}
	routes := map[string][]routeSpec{
		"alderbury": {
			{suffix: "tavern_door", kind: "doorT"},
			{suffix: "chapel_door", kind: "doorA"},
			{suffix: "smithy", kind: "smithy", sym: 'F', extraTail: pfMoveSteps("up")},
			{suffix: "well", kind: "prop", sym: 'W'},
			{suffix: "fountain", kind: "prop", sym: 'U'},
			{suffix: "wilds_gate", kind: "wilds"},
		},
		"eisenberg": {
			{suffix: "tavern_door", kind: "doorT"},
			{suffix: "chapel_door", kind: "doorA"},
			{suffix: "smithy", kind: "smithy", sym: 'F', extraTail: pfMoveSteps("up")},
			{suffix: "well", kind: "prop", sym: 'W'},
			{suffix: "wilds_gate", kind: "wilds"},
		},
		"bruges": {
			{suffix: "tavern_door", kind: "doorT"},
			{suffix: "chapel_door", kind: "doorA"},
			{suffix: "fountain", kind: "prop", sym: 'U'},
			{suffix: "wilds_gate", kind: "wilds"},
		},
		"winchester": {
			{suffix: "tavern_door", kind: "doorT"},
			{suffix: "chapel_door", kind: "doorA"},
			{suffix: "smithy", kind: "smithy", sym: 'F', extraTail: pfMoveSteps("up")},
			{suffix: "fountain", kind: "prop", sym: 'U'},
			{suffix: "wilds_gate", kind: "wilds"},
		},
	}
	for _, city := range cityOrder {
		w.tilesFor(city, game.ZoneTown) // populate spawn cache
		sp := w.spawn[pfKey{city, game.ZoneTown}]
		for _, r := range routes[city] {
			var goal func(string, pfNode) bool
			var tail []Step
			switch r.kind {
			case "doorT", "doorA":
				gz := game.ZoneTavern
				if r.kind == "doorA" {
					gz = game.ZoneChapel
				}
				gs := w.spawn[pfKey{city, gz}]
				goal = pfGoalPos(city, gz, gs[0], gs[1])
			case "smithy":
				fx, fy, found := pfFindMarker(cat, city, game.ZoneTown, r.sym)
				if !found {
					return fmt.Errorf("%s: smithy marker not found", city)
				}
				goal = pfGoalPos(city, game.ZoneTown, fx, fy+1)
				tail = r.extraTail
			case "prop":
				mx, my, found := pfFindMarker(cat, city, game.ZoneTown, r.sym)
				if !found {
					return fmt.Errorf("%s: prop %q not found", city, r.sym)
				}
				goal = pfGoalNeighbor(city, game.ZoneTown, mx, my)
				// Probe into the solid prop: dir computed from the reached tile.
				tail = []Step{{Type: "move", Dir: "__PROBE__"}}
			case "wilds":
				goal = func(reason string, n pfNode) bool {
					return reason == "node" && n.city == city && n.zone == game.ZoneWilds
				}
			}
			steps, end, err := w.pfFindPath(pfNode{city: city, zone: game.ZoneTown, x: sp[0], y: sp[1], mins: noon}, goal)
			if err != nil {
				return fmt.Errorf("%s_spawn_to_%s: %w", city, r.suffix, err)
			}
			for i := range tail {
				if tail[i].Dir == "__PROBE__" {
					// end is adjacent to the marker; step toward it (blocked).
					mx, my, _ := pfFindMarker(cat, city, game.ZoneTown, r.sym)
					d, ok := pfDirToward(end.x, end.y, mx, my)
					if !ok {
						return fmt.Errorf("%s %s: end (%d,%d) not adjacent to %q (%d,%d)", city, r.suffix, end.x, end.y, r.sym, mx, my)
					}
					tail[i].Dir = d
				}
			}
			steps = append(steps, tail...)
			if err := must(movementCaseDef{
				ID:      city + "_spawn_to_" + r.suffix,
				Desc:    fmt.Sprintf("%s town spawn (%d,%d) routed to %s.", city, sp[0], sp[1], r.suffix),
				ClassID: "knight", DayMinutes: noon,
				StartX: sp[0], StartY: sp[1], Facing: "down", Steps: steps,
				CityID: city, Zone: game.ZoneTown,
			}, nil); err != nil {
				return err
			}
		}
	}

	// ---- Door/zone round trips (alderbury) ----
	// tavern: spawn -> 'T' -> interior walk -> '<' -> town below door.
	// Each leg is a BFS route chained on the previous leg's end node so the
	// emitted steps are exact.
	{
		w.tilesFor("alderbury", game.ZoneTavern)
		tSp := w.spawn[pfKey{"alderbury", game.ZoneTavern}]
		leg1, end1, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneTown, x: 22, y: 12, mins: noon},
			pfGoalPos("alderbury", game.ZoneTavern, tSp[0], tSp[1]),
		)
		if err != nil {
			return err
		}
		// Leg 2: an interior walk, then the '<' exit back to town below the
		// first 'T' door (same scan ReturnToTown uses).
		tx, ty, _ := pfFindMarker(cat, "alderbury", game.ZoneTown, 'T')
		leg2, _, err := w.pfFindPath(
			pfNode{city: end1.city, zone: end1.zone, x: end1.x, y: end1.y, mins: end1.mins},
			pfGoalPos("alderbury", game.ZoneTown, tx, ty+1),
		)
		if err != nil {
			return err
		}
		steps := append(leg1, leg2...)
		if err := must(movementCaseDef{
			ID:      "alderbury_town_tavern_roundtrip",
			Desc:    "Spawn -> 'T' door -> tavern interior walk -> '<' exit -> town below the 'T' door. Covers town<->tavern zone transitions and both spawn rules.",
			ClassID: "knight", DayMinutes: noon, StartX: 22, StartY: 12, Facing: "up",
			Steps: steps, CityID: "alderbury", Zone: game.ZoneTown,
		}, nil); err != nil {
			return err
		}
	}
	// chapel: spawn -> 'A' -> pew sit/stand -> '<' -> town below 'A'.
	{
		leg1, _, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneTown, x: 22, y: 12, mins: noon},
			pfGoalPos("alderbury", game.ZoneChapel, 14, 17),
		)
		if err != nil {
			return err
		}
		// Inside chapel: route to the pew approach (4,10), sit on pew
		// chapel:4,9, stand via a move key, sit again, then walk to '<'.
		toPew, pewEnd, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneChapel, x: 14, y: 17, mins: noon},
			pfGoalPos("alderbury", game.ZoneChapel, 4, 10),
		)
		if err != nil {
			return err
		}
		_ = pewEnd
		toExit, _, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneChapel, x: 4, y: 10, mins: noon},
			pfGoalPos("alderbury", game.ZoneTown, 38, 9), // below 'A' door (38,8)
		)
		if err != nil {
			return err
		}
		steps := append(leg1, toPew...)
		steps = append(steps,
			Step{Type: "sit", SeatID: "chapel:4,9"},
			Step{Type: "move", Dir: "down"}, // seated_stand
			Step{Type: "sit", SeatID: "chapel:4,9"},
			Step{Type: "stand"},
		)
		steps = append(steps, toExit...)
		if err := must(movementCaseDef{
			ID:      "alderbury_town_chapel_roundtrip_pew",
			Desc:    "Spawn -> 'A' chapel door -> chapel interior -> sit/stand on a pew (SeatPew faces up) -> '<' exit -> town below the 'A' door.",
			ClassID: "knight", DayMinutes: noon, StartX: 22, StartY: 12, Facing: "up",
			Steps: steps, CityID: "alderbury", Zone: game.ZoneTown,
		}, nil); err != nil {
			return err
		}
	}
	// wilds: spawn -> '>' -> wilds -> '<' -> town beside '>'.
	{
		leg1, _, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneTown, x: 22, y: 12, mins: noon},
			func(reason string, n pfNode) bool {
				return reason == "node" && n.city == "alderbury" && n.zone == game.ZoneWilds
			},
		)
		if err != nil {
			return err
		}
		// From the wilds entry tile, route to the town tile beside '>'.
		// Entry tile is deterministic: neighbour of wilds '<' (0,10) -> (1,10).
		leg2, _, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneWilds, x: 1, y: 10, mins: noon},
			pfGoalPos("alderbury", game.ZoneTown, 58, 12),
		)
		if err != nil {
			return err
		}
		steps := append(leg1, leg2...)
		if err := must(movementCaseDef{
			ID:      "alderbury_town_wilds_roundtrip",
			Desc:    "Spawn -> '>' east gate -> alderbury wilds -> '<' west gate -> town beside '>'. Covers town<->wilds transitions via StepThroughExit.",
			ClassID: "knight", DayMinutes: noon, StartX: 22, StartY: 12, Facing: "up",
			Steps: steps, CityID: "alderbury", Zone: game.ZoneTown,
		}, nil); err != nil {
			return err
		}
	}
	// inter-city: alderbury wilds '1' -> eisenberg town.
	{
		// Start already inside alderbury wilds near the '<' gate, walk to '1'.
		leg, _, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneWilds, x: 10, y: 10, mins: noon},
			func(reason string, n pfNode) bool {
				return reason == "node" && n.city == "eisenberg" && n.zone == game.ZoneTown
			},
		)
		if err != nil {
			return err
		}
		if err := must(movementCaseDef{
			ID:      "alderbury_wilds_to_eisenberg_gate",
			Desc:    "Alderbury wilds spawn -> north mountain path '1' -> StepThroughExit into eisenberg town beside its '1' gate (+25 minutes city-change rule).",
			ClassID: "knight", DayMinutes: noon, StartX: 10, StartY: 10, Facing: "up",
			Steps: leg, CityID: "alderbury", Zone: game.ZoneWilds,
		}, nil); err != nil {
			return err
		}
	}

	// ---- Interaction cases ----
	// Tavern keeper talk across the U-counter (2-tile Chebyshev, solid K row).
	if err := must(movementCaseDef{
		ID:      "tavern_keeper_dialogue_across_counter",
		Desc:    "Tavern (10,4): [E] resolves keeper NPC (10,2) across the solid K counter row (Chebyshev 2). Movement locked in dialogue; 'K' blocks after close.",
		ClassID: "knight", DayMinutes: noon, StartX: 10, StartY: 4, Facing: "up",
		Steps: []Step{
			{Type: "interact"},        // dialogue:tavern_keeper_alderbury
			{Type: "move", Dir: "up"}, // screen_locked
			{Type: "dialogue_advance"},
			{Type: "dialogue_advance"},
			{Type: "dialogue_advance"}, // closes (3 day lines)
			{Type: "move", Dir: "up"},  // blocked: 'K' at (10,3)
			{Type: "interact"},         // dialogue again
			{Type: "esc"},              // dialogue_closed
			{Type: "move", Dir: "down"},
		},
		CityID: "alderbury", Zone: game.ZoneTavern,
	}, nil); err != nil {
		return err
	}
	// Night schedule: keeper moves to (11,2) with the night dialogue set.
	if err := must(movementCaseDef{
		ID:      "tavern_keeper_night_dialogue",
		Desc:    "Tavern at 22:00: keeper schedule places him at (11,2) with the night dialogue set; [E] from (11,4) opens night lines (2 lines).",
		ClassID: "knight", DayMinutes: 22 * 60, StartX: 11, StartY: 4, Facing: "up",
		Steps: []Step{
			{Type: "interact"},
			{Type: "dialogue_advance"},
			{Type: "dialogue_advance"}, // closes (2 night lines)
			{Type: "move", Dir: "up"},  // blocked: 'K' at (11,3)
		},
		CityID: "alderbury", Zone: game.ZoneTavern,
	}, nil); err != nil {
		return err
	}
	// Priority: facility vs seat vs NPC.
	if err := must(movementCaseDef{
		ID:      "tavern_facility_beats_seat_priority",
		Desc:    "Tavern (7,4): keeper out of the 2-tile NPC radius but 'K' counter within 2 -> [E] opens screen:tavern even though chairs are in seat range. After Esc and one step west, K leaves the 2-box and [E] auto-sits the nearby chair.",
		ClassID: "knight", DayMinutes: noon, StartX: 7, StartY: 4, Facing: "left",
		Steps: []Step{
			{Type: "interact"},          // screen:tavern (K within 2)
			{Type: "esc"},               // screen_closed:tavern
			{Type: "move", Dir: "left"}, // ->(6,4): K now Chebyshev 3
			{Type: "interact"},          // sit:tavern:5,4 (auto NearbySeat)
			{Type: "move", Dir: "down"}, // seated_stand
		},
		CityID: "alderbury", Zone: game.ZoneTavern,
	}, nil); err != nil {
		return err
	}
	// Chapel pew sit/stand dedicated case + K approach screen.
	if err := must(movementCaseDef{
		ID:      "chapel_pew_sit_stand",
		Desc:    "Chapel (4,10) below the left pew block: explicit sit on chapel:4,9 (SeatPew, facing up), stand via move key, re-sit from two tiles away, then a sit on an out-of-range seat — Sit() stands first (note seated_stand) before the distance check fails — and a final no-op stand.",
		ClassID: "knight", DayMinutes: noon, StartX: 4, StartY: 10, Facing: "up",
		Steps: []Step{
			{Type: "sit", SeatID: "chapel:4,9"},
			{Type: "move", Dir: "down"}, // seated_stand
			{Type: "move", Dir: "down"}, // ->(4,11)
			{Type: "sit", SeatID: "chapel:4,9"},
			{Type: "sit", SeatID: "chapel:20,9"}, // occupied? no - different seat but out of Chebyshev 2? (20,9) far -> sit_fail
			{Type: "stand"},
		},
		CityID: "alderbury", Zone: game.ZoneChapel,
	}, nil); err != nil {
		return err
	}
	if err := must(movementCaseDef{
		ID:      "chapel_k_approach_screen",
		Desc:    "Chapel (14,8): step north onto the walkable prayer approach 'K' (14,7) -> ScreenChapel without moving; Esc closes; [E] on K reopens the chapel screen.",
		ClassID: "knight", DayMinutes: noon, StartX: 14, StartY: 8, Facing: "up",
		Steps: []Step{
			{Type: "move", Dir: "up"}, // 'K' -> screen:chapel (position stays 14,8)
			{Type: "esc"},             // screen_closed:chapel
			{Type: "interact"},        // 'K' facility within 1 -> screen:chapel
			{Type: "esc"},
			{Type: "move", Dir: "down"},
		},
		CityID: "alderbury", Zone: game.ZoneChapel,
	}, nil); err != nil {
		return err
	}
	// Town market + board screens via BFS legs.
	{
		leg1, mEnd, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneTown, x: 22, y: 12, mins: noon},
			pfGoalScreen("market"),
		)
		if err != nil {
			return err
		}
		leg2, _, err := w.pfFindPath(
			pfNode{city: mEnd.city, zone: mEnd.zone, x: mEnd.x, y: mEnd.y, mins: mEnd.mins},
			pfGoalScreen("board"),
		)
		if err != nil {
			return err
		}
		steps := append(leg1, Step{Type: "esc"})
		steps = append(steps, leg2...)
		steps = append(steps, Step{Type: "esc"})
		if err := must(movementCaseDef{
			ID:      "alderbury_town_market_board_screens",
			Desc:    "Spawn -> market stall 'M' -> screen:market -> Esc -> quest board 'B' -> screen:board -> Esc. Facility triggers fire on the step attempt without moving the player.",
			ClassID: "knight", DayMinutes: noon, StartX: 22, StartY: 12, Facing: "up",
			Steps: steps, CityID: "alderbury", Zone: game.ZoneTown,
		}, nil); err != nil {
			return err
		}
	}
	// Legacy 'N' NPC talk + roster NPC talk.
	{
		leg, _, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneTown, x: 22, y: 12, mins: noon},
			pfGoalPos("alderbury", game.ZoneTown, 27, 13),
		)
		if err != nil {
			return err
		}
		steps := append(leg,
			Step{Type: "interact"}, // 'N' facility adjacent -> dialogue:miller_thomas
			Step{Type: "dialogue_advance"},
			Step{Type: "dialogue_advance"},
			Step{Type: "dialogue_advance"},
			Step{Type: "esc"},
		)
		if err := must(movementCaseDef{
			ID:      "alderbury_town_legacy_npc_talk",
			Desc:    "Spawn -> beside 'N' board marker (27,13): [E] resolves the legacy single-N town NPC (miller_thomas) via the facility path, distinct from roster NPCs.",
			ClassID: "knight", DayMinutes: noon, StartX: 22, StartY: 12, Facing: "up",
			Steps: steps, CityID: "alderbury", Zone: game.ZoneTown,
		}, nil); err != nil {
			return err
		}
	}
	{
		leg, _, err := w.pfFindPath(
			pfNode{city: "alderbury", zone: game.ZoneTown, x: 22, y: 12, mins: noon},
			pfGoalPos("alderbury", game.ZoneTown, 24, 12),
		)
		if err != nil {
			return err
		}
		steps := append(leg,
			Step{Type: "interact"}, // roster merchant_alderbury (24,11) Chebyshev 1
			Step{Type: "dialogue_advance"},
			Step{Type: "dialogue_advance"}, // closes (2 lines)
			Step{Type: "esc"},
		)
		if err := must(movementCaseDef{
			ID:      "alderbury_town_roster_npc_talk",
			Desc:    "Spawn -> (24,12): [E] resolves roster NPC merchant_alderbury within Chebyshev 1 (NPC priority over the 'N' facility two tiles west).",
			ClassID: "knight", DayMinutes: noon, StartX: 22, StartY: 12, Facing: "up",
			Steps: steps, CityID: "alderbury", Zone: game.ZoneTown,
		}, nil); err != nil {
			return err
		}
	}

	// ---- Diagonal wall blocking (#68 '/' '\\') ----
	// Each case routes to a walkable neighbour of a '/' diag tile, probes
	// into it (blocked), then routes to a neighbour of a nearby '\' diag
	// tile and probes again. pfDiagLeg chains on the previous end node.
	{
		start := pfNode{city: "alderbury", zone: game.ZoneTown, x: 22, y: 12, mins: noon}
		steps, node, err := w.pfDiagLeg(nil, start, "alderbury", game.ZoneTown, 54, 15) // '/'
		if err != nil {
			return err
		}
		steps, _, err = w.pfDiagLeg(steps, node, "alderbury", game.ZoneTown, 57, 15) // '\'
		if err != nil {
			return err
		}
		if err := must(movementCaseDef{
			ID:      "alderbury_town_diag_wall_mansion",
			Desc:    "Town route east to the manor diag-wall corners ('/' at 54,15 and '\\' at 57,15): approach and probe moves into both diag tiles record blocked:true (IsDiagWallTile solid set, #68).",
			ClassID: "knight", DayMinutes: noon, StartX: 22, StartY: 12, Facing: "up",
			Steps: steps, CityID: "alderbury", Zone: game.ZoneTown,
		}, nil); err != nil {
			return err
		}
	}
	{
		start := pfNode{city: "alderbury", zone: game.ZoneWilds, x: 10, y: 10, mins: noon}
		steps, node, err := w.pfDiagLeg(nil, start, "alderbury", game.ZoneWilds, 37, 29) // '/'
		if err != nil {
			return err
		}
		steps, _, err = w.pfDiagLeg(steps, node, "alderbury", game.ZoneWilds, 38, 30) // '\'
		if err != nil {
			return err
		}
		if err := must(movementCaseDef{
			ID:      "alderbury_wilds_diag_wall_garden",
			Desc:    "Wilds route south to the fenced garden ruin diag walls ('/' at 37,29 and '\\' at 38,30): approach and blocked probes on both orientations.",
			ClassID: "knight", DayMinutes: noon, StartX: 10, StartY: 10, Facing: "up",
			Steps: steps, CityID: "alderbury", Zone: game.ZoneWilds,
		}, nil); err != nil {
			return err
		}
	}
	{
		start := pfNode{city: "winchester", zone: game.ZoneWilds, x: 9, y: 10, mins: noon}
		steps, node, err := w.pfDiagLeg(nil, start, "winchester", game.ZoneWilds, 10, 26) // '/'
		if err != nil {
			return err
		}
		steps, _, err = w.pfDiagLeg(steps, node, "winchester", game.ZoneWilds, 18, 26) // '\'
		if err != nil {
			return err
		}
		if err := must(movementCaseDef{
			ID:      "winchester_wilds_diag_wall_garden",
			Desc:    "Winchester wilds route to the crypt garden ruin diag walls ('/' at 10,26 and '\\' at 18,26): approach and blocked probes.",
			ClassID: "knight", DayMinutes: noon, StartX: 9, StartY: 10, Facing: "up",
			Steps: steps, CityID: "winchester", Zone: game.ZoneWilds,
		}, nil); err != nil {
			return err
		}
	}

	// ---- Emit fixture ----
	fx := townInteractionFixture{
		Fixture: "town_interaction_cases",
		Version: 1,
		Source: sourceInfo{
			Repo: "consolord", Commit: commit,
			Generated: "docs/BLOOD_PORT_SPECS/golden/gen",
		},
		StepVocabulary: map[string]string{
			"move":             "move one tile: dir up|down|left|right (WASD/arrow keys); facing updates even when blocked",
			"interact":         "[E]/[Enter]: NPC within Chebyshev 2 wins, then adjacent facility (<=1), then nearby facility (<=2), else sit on nearest seat in 2-box",
			"dialogue_advance": "[E]/Space/[Enter] while Screen=dialogue: advance one line; last advance closes",
			"esc":              "[Esc]: close dialogue, or leave tavern/chapel/market/board screen back to explore",
			"sit":              "sit on seat_id (zone:X,Y) if within Chebyshev 2 and free; empty seat_id = auto-pick NearbySeat by facing",
			"stand":            "stand up (StandUp); no-op when not seated",
		},
		Maps: map[string]mapBlockJSON{},
	}
	for _, city := range cityOrder {
		fx.Maps[city+".town"] = mapBlockFor(cat, city, game.ZoneTown)
		fx.Maps[city+".wilds"] = mapBlockFor(cat, city, game.ZoneWilds)
	}
	fx.Maps["interior.tavern"] = mapBlockFor(cat, "alderbury", game.ZoneTavern)
	fx.Maps["interior.chapel"] = mapBlockFor(cat, "alderbury", game.ZoneChapel)

	for _, def := range defs {
		r, err := newMovementRunner(cat, bundle, def.Zone, def.CityID, def)
		if err != nil {
			return err
		}
		cj, err := r.run(def)
		if err != nil {
			return err
		}
		fx.Cases = append(fx.Cases, cj)
	}
	return writeJSON(filepath.Join(outDir, "town_interaction_cases.json"), fx)
}
