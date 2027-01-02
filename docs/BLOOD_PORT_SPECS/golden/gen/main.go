// Command gen regenerates the Blood-port golden fixtures under
// docs/BLOOD_PORT_SPECS/golden/ by driving the real Go engine
// (internal/game) through deterministic step sequences. It never hand-computes
// expectations: every expected value is captured from Engine state after each
// step. See README.md in the parent directory for the fixture schema.
//
// Usage (from repo root):
//
//	go run ./docs/BLOOD_PORT_SPECS/golden/gen
//
// Optional: -out-dir <dir> overrides the output directory (default: the
// directory containing this source file, i.e. the golden/ fixture dir).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

// ---------------------------------------------------------------------------
// Shared fixture envelope
// ---------------------------------------------------------------------------

type sourceInfo struct {
	Repo       string `json:"repo"`
	Commit     string `json:"commit"`
	Generated  string `json:"generated_by"`
	BaseCommit string `json:"base_commit,omitempty"`
}

func gitCommit() string {
	out, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "unknown"
	}
	return trimNL(string(out))
}

func trimNL(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

func selfDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	return filepath.Dir(file)
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

func newCatalog() (*data.Catalog, *i18n.Bundle, error) {
	cat, err := data.LoadCatalog()
	if err != nil {
		return nil, nil, err
	}
	bundle, err := i18n.NewBundle(i18n.LangEN)
	if err != nil {
		return nil, nil, err
	}
	return cat, bundle, nil
}

// ---------------------------------------------------------------------------
// tavern_movement_cases.json
// ---------------------------------------------------------------------------

// Step is one language-neutral input step. Vocabulary (mirrors the explore
// input handling in internal/gfx/app.go):
//
//	move             {"type":"move","dir":"up|down|left|right"}  (WASD/arrows)
//	interact         {"type":"interact"}                          ([E]/[Enter])
//	dialogue_advance {"type":"dialogue_advance"}                  ([E]/Space/[Enter] in dialogue)
//	esc              {"type":"esc"}                               ([Esc]: close dialogue or facility screen)
//	sit              {"type":"sit","seat_id":"tavern:X,Y"?}      (optional explicit seat; empty = auto via facing)
//	stand            {"type":"stand"}
//
// While seated, any move/interact/sit stands the player up and consumes the
// step (app.go seated branch). While Screen != explore, move is a no-op.
type Step struct {
	Type   string `json:"type"`
	Dir    string `json:"dir,omitempty"`
	SeatID string `json:"seat_id,omitempty"`
}

// State is the per-step observable engine snapshot recorded in `expected`.
// Blood must reproduce every field after each step.
type State struct {
	City    string `json:"city"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Zone    string `json:"zone"`
	Screen  string `json:"screen"`
	Sitting bool   `json:"sitting"`
	SeatID  string `json:"seat_id,omitempty"`
	Facing  string `json:"facing"`
	Day     int    `json:"day"`
	Minutes int    `json:"minutes"`
	Gold    int    `json:"gold"`
	HP      int    `json:"hp"`
	Stamina int    `json:"stamina"`
	Hunger  int    `json:"hunger"`
	Moved   bool   `json:"moved"`
	Blocked bool   `json:"blocked"`
	Note    string `json:"note"`
}

type movementCaseDef struct {
	ID         string
	Desc       string
	ClassID    string
	DayMinutes int
	StartX     int
	StartY     int
	Facing     string
	Steps      []Step
	// CityID/Zone select the case's start map for multi-zone fixtures
	// (town_interaction_cases). Empty means "use the fixture-level zone/city"
	// and is omitted from the emitted start block.
	CityID string
	Zone   game.ZoneType
}

type movementCaseJSON struct {
	CaseID      string `json:"case_id"`
	Description string `json:"description"`
	Setup       struct {
		ClassID    string `json:"class_id"`
		DayMinutes int    `json:"day_minutes"`
	} `json:"setup"`
	Start struct {
		CityID string `json:"city_id,omitempty"`
		Zone   string `json:"zone,omitempty"`
		X      int    `json:"x"`
		Y      int    `json:"y"`
		Facing string `json:"facing"`
	} `json:"start"`
	Steps    []Step `json:"steps"`
	Expected struct {
		Final State   `json:"final"`
		Steps []State `json:"steps"`
	} `json:"expected"`
}

type tavernFixture struct {
	Fixture string     `json:"fixture"`
	Version int        `json:"version"`
	Source  sourceInfo `json:"source"`
	Map     struct {
		Zone   string   `json:"zone"`
		Width  int      `json:"width"`
		Height int      `json:"height"`
		Rows   []string `json:"rows"`
		Spawn  struct {
			X int `json:"x"`
			Y int `json:"y"`
		} `json:"spawn"`
	} `json:"map"`
	StepVocabulary map[string]string  `json:"step_vocabulary"`
	Cases          []movementCaseJSON `json:"cases"`
}

func dirDelta(dir string) (int, int, bool) {
	switch dir {
	case "up":
		return 0, -1, true
	case "down":
		return 0, 1, true
	case "left":
		return -1, 0, true
	case "right":
		return 1, 0, true
	}
	return 0, 0, false
}

// movementRunner executes one case against a fresh engine and captures state.
type movementRunner struct {
	e      *game.Engine
	facing string
}

func newMovementRunner(cat *data.Catalog, bundle *i18n.Bundle, zone game.ZoneType, cityID string, def movementCaseDef) (*movementRunner, error) {
	e, err := game.NewEngine(cat, bundle, "Fixture", def.ClassID, 20240)
	if err != nil {
		return nil, err
	}
	if cityID != "" {
		e.CityID = cityID
	}
	e.DayMinutes = def.DayMinutes
	h := (def.DayMinutes / 60) % 24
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
	if e.Map == nil {
		return nil, fmt.Errorf("%s map failed to load", zone)
	}
	e.Map.PlayerX = def.StartX
	e.Map.PlayerY = def.StartY
	e.Screen = game.ScreenExplore
	e.ClearSitting()
	return &movementRunner{e: e, facing: def.Facing}, nil
}

func (r *movementRunner) snap(moved, blocked bool, note string) State {
	e := r.e
	seatID := ""
	if s, ok := e.SittingSeat(); ok {
		seatID = s.ID
	}
	return State{
		City: e.CityID,
		X:    e.Map.PlayerX, Y: e.Map.PlayerY,
		Zone: string(e.Zone), Screen: string(e.Screen),
		Sitting: e.IsSitting(), SeatID: seatID,
		Facing: r.facing,
		Day:    e.Day, Minutes: e.DayMinutes,
		Gold: e.Player.Gold, HP: e.Player.HP, Stamina: e.Player.Stamina,
		Hunger: e.Player.Hunger,
		Moved:  moved, Blocked: blocked, Note: note,
	}
}

// vitalsChanged reports whether any time/economy/vital field moved since `prev`.
func vitalsChanged(prev State, cur *movementRunner) bool {
	e := cur.e
	return e.Day != prev.Day || e.DayMinutes != prev.Minutes ||
		e.Player.Gold != prev.Gold || e.Player.HP != prev.HP ||
		e.Player.Stamina != prev.Stamina || e.Player.Hunger != prev.Hunger
}

func (r *movementRunner) doMove(dir string) State {
	e := r.e
	prev := r.snap(false, false, "")
	if e.Screen != game.ScreenExplore {
		return r.snap(false, false, "screen_locked")
	}
	if e.IsSitting() {
		e.StandUp()
		return r.snap(false, false, "seated_stand")
	}
	dx, dy, ok := dirDelta(dir)
	if !ok {
		return r.snap(false, false, "no_op")
	}
	r.facing = dir
	nx, ny := e.Map.PlayerX+dx, e.Map.PlayerY+dy
	if ny < 0 || ny >= e.Map.Height || nx < 0 || nx >= len(e.Map.Tiles[ny]) {
		return r.snap(false, true, "blocked:oob")
	}
	e.Move(dx, dy)
	cur := r.snap(false, false, "")
	if cur.X != prev.X || cur.Y != prev.Y {
		switch {
		case cur.Zone != prev.Zone:
			cur.Note = "trigger:zone:" + cur.Zone
		case cur.Screen != prev.Screen:
			cur.Note = "trigger:screen:" + cur.Screen
		case vitalsChanged(prev, r):
			cur.Note = "trigger:vitals"
		default:
			cur.Note = "moved"
		}
		cur.Moved = true
		return cur
	}
	// Position unchanged: zone triggers like 'R' (rest) and '<' (exit) return
	// early from Move without moving the player. Triggers are not "blocked".
	switch {
	case cur.Zone != prev.Zone:
		cur.Note = "trigger:zone:" + cur.Zone
	case cur.Screen != prev.Screen:
		cur.Note = "trigger:screen:" + cur.Screen
	case vitalsChanged(prev, r):
		cur.Note = "trigger:vitals"
	default:
		cur.Note = "blocked"
		cur.Blocked = true
	}
	return cur
}

func (r *movementRunner) doInteract() State {
	e := r.e
	prev := r.snap(false, false, "")
	if e.IsSitting() {
		e.StandUp()
		return r.snap(false, false, "seated_stand")
	}
	if e.Screen == game.ScreenDialogue {
		// [E]/[Enter] advances dialogue (app.go dialogue case).
		e.AdvanceDialogue()
		note := "dialogue_advance"
		if e.Screen == game.ScreenExplore {
			note = "dialogue_closed"
		}
		st := r.snap(false, false, note)
		return st
	}
	if e.Screen != game.ScreenExplore {
		return r.snap(false, false, "screen_locked")
	}
	inter := e.ResolveExploreInteraction()
	switch inter.Kind {
	case game.InteractionNPC:
		if e.StartDialogueWithNPC(inter.NPC.ID) {
			return r.snap(false, false, "dialogue:"+inter.NPC.ID)
		}
		return r.snap(false, false, "none")
	case game.InteractionFacility:
		e.Interact()
		return r.snapInteract(prev)
	default:
		if seat, ok := e.NearbySeat(r.facing); ok {
			if e.Sit(seat.ID) {
				r.facing = seat.Facing
				return r.snap(false, false, "sit:"+seat.ID)
			}
		}
		return r.snap(false, false, "none")
	}
}

func (r *movementRunner) snapInteract(prev State) State {
	e := r.e
	cur := r.snap(false, false, "")
	switch {
	case e.IsSitting():
		if s, ok := e.SittingSeat(); ok {
			cur.Note = "sit:" + s.ID
		}
	case e.Screen == game.ScreenDialogue && e.ActiveNPCID != "":
		cur.Note = "dialogue:" + e.ActiveNPCID
	case string(e.Screen) != prev.Screen:
		cur.Note = "screen:" + string(e.Screen)
	case e.Zone != game.ZoneType(prev.Zone):
		cur.Note = "zone:" + string(e.Zone)
	case vitalsChanged(prev, r):
		cur.Note = "trigger:vitals"
	default:
		cur.Note = "none"
	}
	return cur
}

func (r *movementRunner) doDialogueAdvance() State {
	e := r.e
	if e.Screen != game.ScreenDialogue {
		return r.snap(false, false, "no_op")
	}
	e.AdvanceDialogue()
	note := "dialogue_advance"
	if e.Screen == game.ScreenExplore {
		note = "dialogue_closed"
	}
	return r.snap(false, false, note)
}

func (r *movementRunner) doEsc() State {
	e := r.e
	if e.Screen == game.ScreenDialogue {
		e.CloseDialogue()
		return r.snap(false, false, "dialogue_closed")
	}
	if e.Screen != game.ScreenExplore {
		prev := string(e.Screen)
		e.Screen = game.ScreenExplore
		return r.snap(false, false, "screen_closed:"+prev)
	}
	return r.snap(false, false, "no_op")
}

func (r *movementRunner) doSit(seatID string) State {
	e := r.e
	if e.IsSitting() {
		e.StandUp()
		return r.snap(false, false, "seated_stand")
	}
	if seatID != "" {
		if e.Sit(seatID) {
			if s, ok := e.SeatByID(seatID); ok {
				r.facing = s.Facing
			}
			return r.snap(false, false, "sit:"+seatID)
		}
		return r.snap(false, false, "sit_fail:"+seatID)
	}
	seat, ok := e.NearbySeat(r.facing)
	if !ok {
		return r.snap(false, false, "sit_fail:none")
	}
	if e.Sit(seat.ID) {
		r.facing = seat.Facing
		return r.snap(false, false, "sit:"+seat.ID)
	}
	return r.snap(false, false, "sit_fail:"+seat.ID)
}

func (r *movementRunner) doStand() State {
	if r.e.StandUp() {
		return r.snap(false, false, "stood")
	}
	return r.snap(false, false, "no_op")
}

func (r *movementRunner) run(def movementCaseDef) (movementCaseJSON, error) {
	var out movementCaseJSON
	out.CaseID = def.ID
	out.Description = def.Desc
	out.Setup.ClassID = def.ClassID
	out.Setup.DayMinutes = def.DayMinutes
	out.Start.CityID = def.CityID
	out.Start.Zone = string(def.Zone)
	out.Start.X = def.StartX
	out.Start.Y = def.StartY
	out.Start.Facing = def.Facing
	out.Steps = def.Steps
	states := make([]State, 0, len(def.Steps))
	for _, st := range def.Steps {
		var cur State
		switch st.Type {
		case "move":
			cur = r.doMove(st.Dir)
		case "interact":
			cur = r.doInteract()
		case "dialogue_advance":
			cur = r.doDialogueAdvance()
		case "esc":
			cur = r.doEsc()
		case "sit":
			cur = r.doSit(st.SeatID)
		case "stand":
			cur = r.doStand()
		default:
			return out, fmt.Errorf("%s: unknown step type %q", def.ID, st.Type)
		}
		states = append(states, cur)
	}
	if len(states) == 0 {
		st := r.snap(false, false, "spawn")
		states = append(states, st)
	}
	out.Expected.Final = states[len(states)-1]
	out.Expected.Steps = states
	return out, nil
}

func movementCases() []movementCaseDef {
	m := func(dir string) Step { return Step{Type: "move", Dir: dir} }
	return []movementCaseDef{
		{
			ID: "tavern_spawn_walk_open_floor", Desc: "Spawn at (13,11); walk north across rug 'C' tiles, west, then south/east on open '.' floor.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 13, StartY: 11, Facing: "down",
			Steps: []Step{
				m("up"), m("up"), m("up"), m("up"), // (13,11)->(13,7), crosses C rug rows 8-9
				m("left"), m("left"), m("left"), m("left"), // ->(9,7)
				m("down"), m("down"), // ->(9,9) 't' table is at (4,9)/(9,4)? engine decides
				m("right"), m("right"), m("right"),
			},
		},
		{
			ID: "tavern_table_chair_blocked", Desc: "Table 't' (22,4) and chairs 'h' (21,4),(23,4),(22,5) are solid; approach from (22,6) and probe all four directions.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 22, StartY: 6, Facing: "up",
			Steps: []Step{
				m("up"),    // blocked: 't' at (22,5)? engine records truth
				m("left"),  // probe
				m("right"), // probe
				m("down"),
				m("up"), m("up"), // second approach attempt
				m("left"), m("right"),
			},
		},
		{
			ID: "tavern_bar_counter_K_solid", Desc: "ㄷ-shaped bar counter 'K' (rows 2-3, x9-12) is solid in the tavern zone; probes from north and south.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 10, StartY: 1, Facing: "down",
			Steps: []Step{
				m("down"),  // keeper NPC at (10,2) blocks
				m("right"), // ->(11,1)
				m("down"),  // ->(11,2) inside counter gap
				m("left"),  // blocked: keeper at (10,2)
				m("down"),  // blocked: 'K' at (11,3)
				m("up"),    // ->(11,2)
				m("left"),  // blocked: keeper
				m("right"), // ->(11,2)
				m("up"),    // ->(11,1)
				m("left"),  // ->(10,1)
				m("down"),  // blocked: keeper
			},
		},
		{
			ID: "tavern_keeper_dialogue_across_counter", Desc: "Player south of the bar at (10,4); [E] resolves the keeper NPC (10,2) across the solid K row (Chebyshev 2). Movement is locked during dialogue; Esc closes.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 10, StartY: 4, Facing: "up",
			Steps: []Step{
				{Type: "interact"}, // dialogue:tavern_keeper_alderbury
				m("up"),            // screen_locked while dialogue open
				{Type: "dialogue_advance"},
				{Type: "dialogue_advance"},
				{Type: "dialogue_advance"}, // closes dialogue (3 base lines)
				m("up"),                    // blocked: 'K' at (10,3)
				{Type: "interact"},         // dialogue again
				{Type: "esc"},              // dialogue_closed
				m("down"),                  // ->(10,5)
			},
		},
		{
			ID: "tavern_counter_screen_via_K", Desc: "From (7,4) the keeper is out of the 2-tile NPC radius but 'K' is within the 2-tile facility radius; [E] opens ScreenTavern. Esc returns to explore.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 7, StartY: 4, Facing: "right",
			Steps: []Step{
				{Type: "interact"}, // screen:tavern
				m("right"),         // screen_locked
				{Type: "esc"},      // screen_closed:tavern
				m("right"),         // ->(8,4)
				{Type: "interact"}, // keeper now within Chebyshev 2 -> dialogue wins over K
				{Type: "esc"},
				m("left"),          // ->(7,4): keeper out of range, K within 2
				{Type: "interact"}, // screen:tavern again
				{Type: "esc"},
			},
		},
		{
			ID: "tavern_sit_stand_chair", Desc: "Sit on chair 'h' near table (4,4)/(4,9) cluster via facing auto-seat, stand via movement key, re-sit via explicit seat_id, verify occupied/out-of-range sit_fail.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 3, StartY: 6, Facing: "up",
			Steps: []Step{
				{Type: "sit"},                       // auto NearbySeat facing up
				m("down"),                           // seated_stand (no move)
				m("down"),                           // ->(3,7)? engine records
				{Type: "sit", SeatID: "tavern:4,5"}, // explicit seat if in range
				{Type: "sit", SeatID: "tavern:4,5"}, // sit_fail while seated? actually stands first
				{Type: "stand"},
				m("left"), m("right"),
				{Type: "sit", SeatID: "tavern:22,5"}, // out of range -> sit_fail
				{Type: "interact"},                   // auto-seat fallback if any seat near
				{Type: "stand"},
			},
		},
		{
			ID: "tavern_side_room_and_bed_rest", Desc: "Cross the open doorway at row 6 into the side bedroom (x28-33), probe '|'/'-'/' ' bounds, then step toward bed 'R' (30,5): RestAtTavern fires without moving (gold permitting).",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 26, StartY: 6, Facing: "right",
			Steps: []Step{
				m("right"),             // ->(27,6) doorway
				m("right"),             // ->(28,6) bedroom
				m("right"), m("right"), // ->(30,6)
				m("up"),    // 'R' at (30,5): rest trigger, no move, day+1 gold-20
				m("up"),    // rest again while affordable
				m("right"), // ->(31,6)
				m("up"),    // probe bedroom interior
				m("right"), // ->(32,6)? engine records
				m("right"), // ->(33,6)
				m("right"), // blocked: '#' wall x34
				m("down"),  // ->(33,6)
				m("down"),  // ->(33,7)
				m("down"),  // ->(33,8)
				m("down"),  // blocked: '-' bottom wall y9
				m("up"),    // ->(33,7)
				m("left"),  // ->(32,7)
				m("up"),    // ->(32,6)
			},
		},
		{
			ID: "tavern_partition_wall_blocked", Desc: "Vertical partition '|' at x27 blocks hall->bedroom except the row-6 doorway; probes from (26,4) and (26,8).",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 26, StartY: 4, Facing: "right",
			Steps: []Step{
				m("right"),           // blocked: '|' (4,27)
				m("down"), m("down"), // ->(26,6)
				m("right"),           // doorway ->(27,6)
				m("left"),            // ->(26,6)
				m("down"), m("down"), // ->(26,8)
				m("right"), // blocked: '|' (8,27)
				m("up"), m("up"),
			},
		},
		{
			ID: "tavern_exit_return_town", Desc: "Step onto '<' exit tiles (12-14,13): ReturnToTown reloads the town map and places the player below the 'T' door.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 13, StartY: 12, Facing: "down",
			Steps: []Step{
				m("down"), // ->(13,13) '<' -> zone town
				m("down"), // first town step (records town position)
				m("left"),
			},
		},
		{
			ID: "tavern_planter_f_walkable", Desc: "Lowercase 'f' planter tiles are NOT in the solid set (tilemap.go isSolidTile): the player walks through (7,12) and (19,12). Bottom row '#' still blocks.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 7, StartY: 11, Facing: "down",
			Steps: []Step{
				m("down"),                                                                                         // ->(7,12) 'f' walkable
				m("down"),                                                                                         // blocked: '#' bottom wall (7,13)
				m("up"),                                                                                           // ->(7,11)
				m("right"),                                                                                        // ->(8,11)
				m("down"),                                                                                         // ->(8,12) '.' floor
				m("right"),                                                                                        // ->(9,12)
				m("down"),                                                                                         // ->(9,13) '#' blocked
				m("left"), m("left"), m("left"), m("left"), m("left"), m("left"), m("left"), m("left"), m("left"), // ->(0? ) engine records; '#' at x0 blocks
			},
		},
		{
			ID: "tavern_props_blocked", Desc: "Barrel 'O' (11,11)? planter 'f' walkable? hearth 'F' (3,1) solid: probe solids vs walkable props on the west side.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 4, StartY: 2, Facing: "up",
			Steps: []Step{
				m("up"),   // ->(4,1)? '.'; next up blocked by 'F' at (3,1)? engine records
				m("left"), // probe toward hearth column
				m("down"), m("down"),
				m("left"), // toward 'O' barrel (3,3)? (3,3)='O' solid
				m("right"),
				m("down"),
				m("left"),
				m("down"),
			},
		},
	}
}

// townCases exercises the alderbury town map: open-road walking, the 'T'
// tavern door trigger (EnterTavern), the invisible 5x3 building-wall
// footprint block beside the door, the 'N' legacy-NPC dialogue, and the
// 14-step hunger survival tick.
func townCases() []movementCaseDef {
	m := func(dir string) Step { return Step{Type: "move", Dir: dir} }
	return []movementCaseDef{
		{
			ID: "town_spawn_walk_doors_npc", Desc: "Alderbury spawn (22,12): walk north/west around props, enter the tavern via 'T' (16,8), exit via '<' back below the door, probe the tavern building-wall footprint, then reach 'N' (27,12) and start legacy NPC dialogue.",
			ClassID: "knight", DayMinutes: 9 * 60, StartX: 22, StartY: 12, Facing: "up",
			Steps: []Step{
				m("up"),                                                                                                                            // (22,11)
				m("up"),                                                                                                                            // (22,10)
				m("left"),                                                                                                                          // (21,10)
				m("left"),                                                                                                                          // (20,10) 'f' planter is walkable
				m("left"),                                                                                                                          // (19,10)
				m("left"),                                                                                                                          // (18,10)
				m("left"),                                                                                                                          // (17,10)
				m("up"),                                                                                                                            // (17,9)
				m("left"),                                                                                                                          // (16,9) door front
				m("up"),                                                                                                                            // (16,8) 'T' -> EnterTavern (zone:tavern, spawn 13,11)
				m("down"),                                                                                                                          // (13,12)
				m("down"),                                                                                                                          // (13,13) '<' -> ReturnToTown below 'T' at (16,9)
				m("right"),                                                                                                                         // (17,9)
				m("up"),                                                                                                                            // blocked: tavern building-wall footprint (17,8) is '.' but inside T's 5x3 box
				m("left"),                                                                                                                          // (16,9)
				m("down"),                                                                                                                          // (16,10)
				m("down"),                                                                                                                          // (16,11)
				m("right"), m("right"), m("right"), m("right"), m("right"), m("right"), m("right"), m("right"), m("right"), m("right"), m("right"), // ->(26,11)
				m("down"),          // (26,12)? engine records; 'N' at (27,12)
				m("right"),         // ->(27,12) 'N' tile walkable
				{Type: "interact"}, // 'N' facility -> StartDialogue legacy NPC
				{Type: "esc"},      // dialogue_closed
				m("up"),            // (27,11)
			},
		},
	}
}

func genZoneFixture(outDir, name string, zone game.ZoneType, cityID string, defs []movementCaseDef, cat *data.Catalog, bundle *i18n.Bundle, commit string) error {
	fx := tavernFixture{
		Fixture: name,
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
			"sit":              "sit on seat_id (tavern:X,Y) if within Chebyshev 2 and free; empty seat_id = auto-pick NearbySeat by facing",
			"stand":            "stand up (StandUp); no-op when not seated",
		},
	}
	// Verbatim map rows straight from the engine's data sources.
	probe, err := game.NewEngine(cat, bundle, "Probe", "knight", 1)
	if err != nil {
		return err
	}
	if cityID != "" {
		probe.CityID = cityID
	}
	probe.Zone = zone
	probe.LoadCurrentMap()
	fx.Map.Zone = string(zone)
	fx.Map.Width = probe.Map.Width
	fx.Map.Height = probe.Map.Height
	switch zone {
	case game.ZoneTavern:
		fx.Map.Rows = append([]string(nil), game.TavernInteriorRows()...)
	case game.ZoneChapel:
		fx.Map.Rows = append([]string(nil), game.ChapelInteriorRows()...)
	default:
		if zone == game.ZoneWilds {
			fx.Map.Rows = append([]string(nil), probe.CurrentCity().WildsMap...)
		} else {
			fx.Map.Rows = append([]string(nil), probe.CurrentCity().TownMap...)
		}
	}
	fx.Map.Spawn.X = probe.Map.PlayerX
	fx.Map.Spawn.Y = probe.Map.PlayerY

	for _, def := range defs {
		r, err := newMovementRunner(cat, bundle, zone, cityID, def)
		if err != nil {
			return err
		}
		cj, err := r.run(def)
		if err != nil {
			return err
		}
		fx.Cases = append(fx.Cases, cj)
	}
	return writeJSON(filepath.Join(outDir, name+".json"), fx)
}

func genTavern(outDir string, cat *data.Catalog, bundle *i18n.Bundle, commit string) error {
	return genZoneFixture(outDir, "tavern_movement_cases", game.ZoneTavern, "", movementCases(), cat, bundle, commit)
}

func genTown(outDir string, cat *data.Catalog, bundle *i18n.Bundle, commit string) error {
	return genZoneFixture(outDir, "town_movement_cases", game.ZoneTown, "alderbury", townCases(), cat, bundle, commit)
}

// ---------------------------------------------------------------------------
// catalog_rules_cases.json
// ---------------------------------------------------------------------------

type catalogCaseDef struct {
	ID        string
	ClassID   string
	WeaponID  string
	ArmorID   string
	SkillSlot string // "skill" = class skill combat check; "fits" = fit/contrib only
	MonsterID string
	Seed      int64
}

type catalogCaseJSON struct {
	CaseID   string `json:"case_id"`
	ClassID  string `json:"class_id"`
	WeaponID string `json:"weapon_id"`
	ArmorID  string `json:"armor_id"`
	Monster  struct {
		ID  string `json:"id"`
		ATK int    `json:"atk"`
		DEF int    `json:"def"`
		HP  int    `json:"hp"`
	} `json:"monster"`
	Seed     int64 `json:"seed"`
	Expected struct {
		WeaponFit        float64      `json:"weapon_fit"`
		ArmorFit         float64      `json:"armor_fit"`
		WeaponATK        int          `json:"weapon_atk"`
		WeaponATKContrib int          `json:"weapon_atk_contrib"`
		ArmorDEF         int          `json:"armor_def"`
		ArmorDEFContrib  int          `json:"armor_def_contrib"`
		PlayerATK        int          `json:"player_atk"`
		PlayerDEF        int          `json:"player_def"`
		Skill            *skillResult `json:"skill,omitempty"`
	} `json:"expected"`
}

// skillResult captures one real Engine.CombatSkill() execution.
type skillResult struct {
	ID            string  `json:"id"`
	Magic         bool    `json:"magic"`
	IgnoreDef     bool    `json:"ignore_def"`
	StaminaCost   int     `json:"stamina_cost"`
	Multiplier    float64 `json:"multiplier"`
	Allowed       bool    `json:"allowed"`
	BlockReason   string  `json:"block_reason"`
	EffectMult    float64 `json:"effect_mult"`
	DefBoost      int     `json:"def_boost"`
	RawDamage     int     `json:"raw_damage"`
	DamageDealt   int     `json:"damage_dealt"`
	EnemyHPBefore int     `json:"enemy_hp_before"`
	EnemyHPAfter  int     `json:"enemy_hp_after"`
	TempDefBuff   int     `json:"temp_def_buff"`
	StaminaBefore int     `json:"stamina_before"`
	StaminaAfter  int     `json:"stamina_after"`
	PlayerHPAfter int     `json:"player_hp_after"`
	ScreenAfter   string  `json:"screen_after"`
	FXKind        string  `json:"fx_kind"`
	MisfitLogged  bool    `json:"misfit_logged"`
}

type catalogFixture struct {
	Fixture string            `json:"fixture"`
	Version int               `json:"version"`
	Source  sourceInfo        `json:"source"`
	Notes   []string          `json:"notes"`
	Cases   []catalogCaseJSON `json:"cases"`
}

func round6(v float64) float64 { return math.Round(v*1e6) / 1e6 }

func catalogCases() []catalogCaseDef {
	// monster "rock_golem" (hp 85, def 8, atk 16) is used for every skill run so
	// no case kills the enemy and Victory RNG never perturbs the comparison.
	defs := []catalogCaseDef{}
	fits := []struct {
		class   string
		weapons []string
		armors  []string
	}{
		{"base", []string{"", "iron_sword", "apprentice_staff", "oak_bow"}, []string{"", "chainmail", "cloth_robe"}},
		{"knight", []string{"iron_sword", "iron_dagger", "oak_bow", "apprentice_staff"}, []string{"chainmail", "cloth_robe", "leather_vest"}},
		{"merchant", []string{"iron_dagger", "iron_sword", "oak_bow", "apprentice_staff"}, []string{"leather_vest", "chainmail", "cloth_robe"}},
		{"archer", []string{"oak_bow", "iron_dagger", "iron_sword", "apprentice_staff"}, []string{"leather_vest", "chainmail", "cloth_robe"}},
		{"mage", []string{"apprentice_staff", "arcane_staff", "iron_sword", "oak_bow"}, []string{"cloth_robe", "chainmail", "leather_vest"}},
	}
	slug := func(s string) string {
		if s == "" {
			return "bare"
		}
		return s
	}
	for _, f := range fits {
		// weapon fit sweep (armor = "" to isolate)
		for _, w := range f.weapons {
			defs = append(defs, catalogCaseDef{
				ID: "fit_" + f.class + "_w_" + slug(w), ClassID: f.class,
				WeaponID: w, ArmorID: "", SkillSlot: "fits", MonsterID: "rock_golem", Seed: 777,
			})
		}
		// armor fit sweep (weapon = "" to isolate)
		for _, a := range f.armors {
			defs = append(defs, catalogCaseDef{
				ID: "fit_" + f.class + "_a_" + slug(a), ClassID: f.class,
				WeaponID: "", ArmorID: a, SkillSlot: "fits", MonsterID: "rock_golem", Seed: 777,
			})
		}
	}
	// Skill combat cases: class skill vs rock_golem under assorted equipment.
	skillCases := []catalogCaseDef{
		{ID: "skill_base_start", ClassID: "base", WeaponID: "", ArmorID: "", MonsterID: "rock_golem", Seed: 777},
		{ID: "skill_knight_start", ClassID: "knight", WeaponID: "iron_sword", ArmorID: "chainmail", MonsterID: "rock_golem", Seed: 777},
		{ID: "skill_knight_misfit", ClassID: "knight", WeaponID: "iron_dagger", ArmorID: "cloth_robe", MonsterID: "rock_golem", Seed: 777},
		{ID: "skill_merchant_start", ClassID: "merchant", WeaponID: "iron_dagger", ArmorID: "leather_vest", MonsterID: "rock_golem", Seed: 777},
		{ID: "skill_merchant_misfit", ClassID: "merchant", WeaponID: "oak_bow", ArmorID: "chainmail", MonsterID: "rock_golem", Seed: 778},
		{ID: "skill_archer_start", ClassID: "archer", WeaponID: "oak_bow", ArmorID: "leather_vest", MonsterID: "rock_golem", Seed: 777},
		{ID: "skill_archer_misfit", ClassID: "archer", WeaponID: "apprentice_staff", ArmorID: "cloth_robe", MonsterID: "rock_golem", Seed: 779},
		{ID: "skill_mage_start", ClassID: "mage", WeaponID: "apprentice_staff", ArmorID: "cloth_robe", MonsterID: "rock_golem", Seed: 777},
		{ID: "skill_mage_arcane_heavy", ClassID: "mage", WeaponID: "arcane_staff", ArmorID: "chainmail", MonsterID: "rock_golem", Seed: 780},
		{ID: "skill_mage_sword_blocked", ClassID: "mage", WeaponID: "iron_sword", ArmorID: "cloth_robe", MonsterID: "rock_golem", Seed: 777},
		{ID: "skill_mage_dagger_blocked", ClassID: "mage", WeaponID: "iron_dagger", ArmorID: "", MonsterID: "rock_golem", Seed: 781},
		{ID: "skill_base_staff_misfit", ClassID: "base", WeaponID: "apprentice_staff", ArmorID: "", MonsterID: "rock_golem", Seed: 782},
	}
	for _, s := range skillCases {
		s.SkillSlot = "skill"
		defs = append(defs, s)
	}
	return defs
}

func genCatalog(outDir string, commit string) error {
	cat, bundle, err := newCatalog()
	if err != nil {
		return err
	}
	fx := catalogFixture{
		Fixture: "catalog_rules_cases",
		Version: 1,
		Source: sourceInfo{
			Repo: "consolord", Commit: commit,
			Generated: "docs/BLOOD_PORT_SPECS/golden/gen",
		},
		Notes: []string{
			"weapon_fit/armor_fit are the class fit ratios from internal/data/classes.yaml via ClassDef.WeaponFitFor/ArmorFitFor (internal/data/loader.go).",
			"weapon_atk_contrib = round(item.atk * weapon_fit); armor_def_contrib = round(item.def * armor_fit) — math.Round, half away from zero (internal/game/state.go PlayerATK/PlayerDEF).",
			"player_atk/player_def are computed with ONLY the case weapon+armor equipped (head/back/boots/accessory/bag cleared); they include the class base stat term (STR, or INT for mage, (AGI+STR)/2 for archer) and VIT/2.",
			"skill.* fields are captured by actually calling Engine.CombatSkill() against monster rock_golem with the given seed; enemy_hp_after/damage_dealt are exact. block_reason is 'magic_weapon_required' | 'insufficient_stamina' | 'none'.",
			"effect_mult = SkillEffectMultiplierForFits(weapon_fit, armor_fit) = (0.5+0.5*clamp01(wfit)) * (0.75+0.25*clamp01(afit)) (internal/game/weapon_class.go).",
			"misfit_logged mirrors the effectMult < 1-1e-9 check that logs msg.misfit_skill (internal/game/combat.go).",
		},
	}
	for _, def := range catalogCases() {
		cj, err := runCatalogCase(cat, bundle, def)
		if err != nil {
			return fmt.Errorf("%s: %w", def.ID, err)
		}
		fx.Cases = append(fx.Cases, cj)
	}
	return writeJSON(filepath.Join(outDir, "catalog_rules_cases.json"), fx)
}

func runCatalogCase(cat *data.Catalog, bundle *i18n.Bundle, def catalogCaseDef) (catalogCaseJSON, error) {
	var out catalogCaseJSON
	out.CaseID = def.ID
	out.ClassID = def.ClassID
	out.WeaponID = def.WeaponID
	out.ArmorID = def.ArmorID
	out.Seed = def.Seed

	e, err := game.NewEngine(cat, bundle, "Fixture", def.ClassID, def.Seed)
	if err != nil {
		return out, err
	}
	// Isolate the two slots under test.
	e.Player.WeaponID = def.WeaponID
	e.Player.ArmorID = def.ArmorID
	e.Player.HeadID = ""
	e.Player.BackID = ""
	e.Player.BootsID = ""
	e.Player.AccessoryID = ""
	e.Player.BagID = ""

	mon, ok := cat.MonsterByID[def.MonsterID]
	if !ok {
		return out, fmt.Errorf("unknown monster %q", def.MonsterID)
	}
	out.Monster.ID = mon.ID
	out.Monster.ATK = mon.ATK
	out.Monster.DEF = mon.DEF
	out.Monster.HP = mon.HP

	cls := e.CurrentClass()
	out.Expected.WeaponFit = round6(e.WeaponFitMultiplier(def.WeaponID))
	out.Expected.ArmorFit = round6(e.ArmorFitMultiplier(def.ArmorID))
	if it, ok := cat.ItemByID[def.WeaponID]; ok {
		out.Expected.WeaponATK = it.ATK
		out.Expected.WeaponATKContrib = int(math.Round(float64(it.ATK) * e.WeaponFitMultiplier(def.WeaponID)))
	}
	if it, ok := cat.ItemByID[def.ArmorID]; ok {
		out.Expected.ArmorDEF = it.DEF
		out.Expected.ArmorDEFContrib = int(math.Round(float64(it.DEF) * e.ArmorFitMultiplier(def.ArmorID)))
	}
	out.Expected.PlayerATK = e.PlayerATK()
	out.Expected.PlayerDEF = e.PlayerDEF()

	if def.SkillSlot != "skill" {
		return out, nil
	}

	skill := cls.Skill
	e.StartCombat(mon.ID, 0, 0, false)
	if e.Combat == nil {
		return out, fmt.Errorf("StartCombat failed for %s", mon.ID)
	}
	sk := &skillResult{
		ID: skill.ID, Magic: skill.Magic, IgnoreDef: skill.IgnoreDef,
		StaminaCost: skill.StaminaCost, Multiplier: skill.Multiplier,
		EnemyHPBefore: e.Combat.EnemyHP,
		StaminaBefore: e.Player.Stamina,
	}
	// Mirror the CombatSkill gate order for block_reason reporting.
	switch {
	case skill.Magic && !e.EquippedWeaponMagicCapable():
		sk.BlockReason = "magic_weapon_required"
	case e.Player.Stamina < skill.StaminaCost:
		sk.BlockReason = "insufficient_stamina"
	default:
		sk.BlockReason = "none"
	}
	sk.Allowed = e.CombatSkill()
	sk.EffectMult = round6(e.SkillEffectMultiplier())
	if e.Combat != nil {
		sk.EnemyHPAfter = e.Combat.EnemyHP
		sk.TempDefBuff = e.Combat.TempDefBuff
	} else {
		sk.EnemyHPAfter = 0
	}
	sk.DamageDealt = sk.EnemyHPBefore - sk.EnemyHPAfter
	sk.StaminaAfter = e.Player.Stamina
	sk.PlayerHPAfter = e.Player.HP
	sk.ScreenAfter = string(e.Screen)
	sk.FXKind = e.AttackFXKind()
	sk.DefBoost = int(math.Round(float64(skill.DefBoost) * e.SkillEffectMultiplier()))
	sk.RawDamage = int(math.Round(float64(e.PlayerATK()) * skill.Multiplier * e.SkillEffectMultiplier()))
	sk.MisfitLogged = e.SkillEffectMultiplier() < 1.0-1e-9
	out.Expected.Skill = sk
	return out, nil
}

func main() {
	outDir := flag.String("out-dir", "", "output directory (default: golden/ dir of this tool)")
	flag.Parse()
	dir := *outDir
	if dir == "" {
		// This file lives in golden/gen/; fixtures go one level up in golden/.
		dir = filepath.Dir(selfDir())
	}
	commit := gitCommit()
	cat, bundle, err := newCatalog()
	if err != nil {
		fmt.Fprintln(os.Stderr, "catalog:", err)
		os.Exit(1)
	}
	if err := genTavern(dir, cat, bundle, commit); err != nil {
		fmt.Fprintln(os.Stderr, "tavern fixture:", err)
		os.Exit(1)
	}
	if err := genTown(dir, cat, bundle, commit); err != nil {
		fmt.Fprintln(os.Stderr, "town fixture:", err)
		os.Exit(1)
	}
	if err := genTownInteraction(dir, cat, bundle, commit); err != nil {
		fmt.Fprintln(os.Stderr, "town interaction fixture:", err)
		os.Exit(1)
	}
	if err := genCatalog(dir, commit); err != nil {
		fmt.Fprintln(os.Stderr, "catalog fixture:", err)
		os.Exit(1)
	}
	if err := genRulesExtended(dir, commit); err != nil {
		fmt.Fprintln(os.Stderr, "rules extended fixture:", err)
		os.Exit(1)
	}
	fmt.Println("wrote fixtures to", dir)
}
