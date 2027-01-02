package game

import (
	"sort"
	"strings"

	"github.com/silverogic/consolord/internal/data"
)

// NPCState is the deterministic, non-persisted runtime placement for one
// roster NPC in the active city/zone. Saves never store NPC positions; they
// are reconstructed from NpcSpec.Placement + Schedule + DayMinutes on load, so
// existing save files stay compatible.
type NPCState struct {
	ID        string
	Zone      ZoneType
	TileX     int
	TileY     int
	Facing    string
	IdleAnim  string
	Patrol    []data.NpcPoint
	PatrolIdx int
}

// NPCMoveEvent records a single patrol tile step for client-side interpolation
// (mirrors MonsterMoveEvent).
type NPCMoveEvent struct {
	NPCID        string
	FromX, FromY int
	ToX, ToY     int
}

func npcPlacementZone(p data.NpcPlacement, spec data.NpcSpec) ZoneType {
	z := p.Zone
	if z == "" {
		z = spec.Zone
	}
	if z == "" {
		z = string(ZoneTown)
	}
	return ZoneType(z)
}

func npcPlacementAllowed(p data.NpcPlacement, spec data.NpcSpec) bool {
	if p.X == nil || p.Y == nil {
		return false
	}
	// Legacy npcs.yaml entries have no explicit Placement; they remain driven
	// by the single N tile / NPCByCity fallback.
	if p.Zone == "" && spec.Zone == "" && p.TileSymbol == "" && len(p.Patrol) == 0 {
		return false
	}
	return true
}

// npcSignature summarizes the active city/zone/time schedule selection. When
// it changes, NPCStates are rebuilt from the data-driven schedule.
func (e *Engine) npcSignature() string {
	if e == nil || e.Cat == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(e.CityID)
	b.WriteByte('|')
	b.WriteString(string(e.Zone))
	b.WriteByte('|')
	b.WriteString(data.NpcTimeOfDayKey(e.DayMinutes))
	b.WriteByte('|')
	for i := range e.Cat.NPCsByCity[e.CityID] {
		spec := e.Cat.NPCsByCity[e.CityID][i]
		b.WriteString(spec.ID)
		b.WriteByte(':')
		idx := data.NpcScheduleIndex(spec, e.DayMinutes)
		if idx < 0 {
			b.WriteString("-1")
		} else {
			b.WriteByte(byte('0' + (idx % 10)))
		}
		b.WriteByte(';')
	}
	return b.String()
}

// SyncNPCStates rebuilds the current zone's NPC runtime states when the city,
// zone, or active schedule selection changed. It is safe to call every frame
// and is deterministic (no map iteration / RNG / time.Now).
func (e *Engine) SyncNPCStates() bool {
	if e == nil || e.Cat == nil {
		return false
	}
	sig := e.npcSignature()
	if e.NPCStates != nil && e.npcSignatureKey == sig {
		return false
	}
	states := make(map[string]NPCState)
	for _, spec := range e.Cat.NPCsByCity[e.CityID] {
		placement, idleAnim := data.NpcPlacementAt(spec, e.DayMinutes)
		if !npcPlacementAllowed(placement, spec) {
			continue
		}
		zone := npcPlacementZone(placement, spec)
		if zone != e.Zone {
			continue
		}
		x, y := *placement.X, *placement.Y
		if e.Map != nil {
			if y < 0 || y >= e.Map.Height || x < 0 || x >= len(e.Map.Tiles[y]) {
				continue
			}
		}
		facing := spec.Facing
		if facing == "" {
			facing = "down"
		}
		patrol := append([]data.NpcPoint(nil), placement.Patrol...)
		states[spec.ID] = NPCState{
			ID:       spec.ID,
			Zone:     zone,
			TileX:    x,
			TileY:    y,
			Facing:   facing,
			IdleAnim: idleAnim,
			Patrol:   patrol,
		}
	}
	e.NPCStates = states
	e.npcSignatureKey = sig
	return true
}

// NPCStatesInCurrentZone returns the active roster NPC states sorted by ID for
// deterministic rendering/collision/prompt selection.
func (e *Engine) NPCStatesInCurrentZone() []NPCState {
	if e == nil {
		return nil
	}
	e.SyncNPCStates()
	if len(e.NPCStates) == 0 {
		return nil
	}
	out := make([]NPCState, 0, len(e.NPCStates))
	for _, st := range e.NPCStates {
		if st.Zone == e.Zone {
			out = append(out, st)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// NPCSpecsInCurrentZone returns the roster NpcSpecs for the current city/zone
// in catalog order (deterministic).
func (e *Engine) NPCSpecsInCurrentZone() []data.NpcSpec {
	if e == nil || e.Cat == nil {
		return nil
	}
	e.SyncNPCStates()
	var out []data.NpcSpec
	for _, spec := range e.Cat.NPCsByCity[e.CityID] {
		if _, ok := e.NPCStates[spec.ID]; ok {
			out = append(out, spec)
		}
	}
	return out
}

func (e *Engine) npcAt(tx, ty int) (NPCState, bool) {
	if e == nil {
		return NPCState{}, false
	}
	e.SyncNPCStates()
	for _, st := range e.NPCStates {
		if st.Zone == e.Zone && st.TileX == tx && st.TileY == ty {
			return st, true
		}
	}
	return NPCState{}, false
}

func (e *Engine) npcPatrolTargetWalkable(st NPCState, x, y int) bool {
	if e.Map == nil || y < 0 || y >= e.Map.Height || x < 0 || x >= len(e.Map.Tiles[y]) {
		return false
	}
	if isSolidTileInZone(e.Map.Tiles[y][x], e.Zone) || e.isBlockedByBuildingWall(x, y) {
		return false
	}
	if e.Map.PlayerX == x && e.Map.PlayerY == y {
		return false
	}
	if other, occupied := e.npcAt(x, y); occupied && other.ID != st.ID {
		return false
	}
	return true
}

// StepNPCs advances deterministic patrol movement by one waypoint step for each
// roster NPC that has a valid patrol route in the current zone. It returns
// movement events for client animation. Save-compatible: patrol state lives
// only in NPCStates and is rebuilt from schedule on load/zone change.
func (e *Engine) StepNPCs() []NPCMoveEvent {
	if e == nil || e.Screen != ScreenExplore || e.Map == nil {
		return nil
	}
	e.SyncNPCStates()
	if len(e.NPCStates) == 0 {
		return nil
	}
	ids := make([]string, 0, len(e.NPCStates))
	for id := range e.NPCStates {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var events []NPCMoveEvent
	for _, id := range ids {
		st := e.NPCStates[id]
		if st.Zone != e.Zone || len(st.Patrol) < 2 {
			continue
		}
		nextIdx := (st.PatrolIdx + 1) % len(st.Patrol)
		target := st.Patrol[nextIdx]
		if target.X == st.TileX && target.Y == st.TileY {
			st.PatrolIdx = nextIdx
			e.NPCStates[id] = st
			continue
		}
		if !e.npcPatrolTargetWalkable(st, target.X, target.Y) {
			continue
		}
		events = append(events, NPCMoveEvent{
			NPCID: id,
			FromX: st.TileX, FromY: st.TileY,
			ToX: target.X, ToY: target.Y,
		})
		st.TileX, st.TileY = target.X, target.Y
		st.PatrolIdx = nextIdx
		e.NPCStates[id] = st
	}
	return events
}

// NpcInteractRadiusTiles is the Chebyshev interaction range shared by roster
// NPC dialogue and facility prompts.
const NpcInteractRadiusTiles = 2

// InteractionKind identifies the explore [E]/[Enter] target chosen by
// ResolveExploreInteraction.
type InteractionKind int

const (
	InteractionNone InteractionKind = iota
	InteractionFacility
	InteractionNPC
)

// ExploreInteraction is the deterministic result of explore interaction
// priority resolution. Facility is set for InteractionFacility; NPC is set for
// InteractionNPC.
type ExploreInteraction struct {
	Kind     InteractionKind
	Facility rune
	NPC      data.NpcSpec
}

// facilitySymbolAt returns the facility/door trigger rune represented by ch in
// zone, mirroring NearbyFacility's trigger table.
func facilitySymbolAt(ch rune, zone ZoneType) rune {
	switch zone {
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
	return 0
}

// AdjacentFacility returns the first facility/door trigger rune within one
// Chebyshev tile of the player (the tile the player is directly facing or
// standing beside), or 0. This is the "facility/door on its tile" tier of the
// interaction priority.
func (e *Engine) AdjacentFacility() rune {
	if e == nil || e.Map == nil || e.IsSitting() {
		return 0
	}
	px, py := e.Map.PlayerX, e.Map.PlayerY
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := px+dx, py+dy
			if ny < 0 || ny >= e.Map.Height || nx < 0 || nx >= len(e.Map.Tiles[ny]) {
				continue
			}
			if f := facilitySymbolAt(e.Map.Tiles[ny][nx], e.Zone); f != 0 {
				return f
			}
		}
	}
	return 0
}

// ResolveExploreInteraction applies the explore interaction priority:
//  1. nearest roster NPC within the 2-tile dialogue range — this wins even
//     when a solid counter/bar tile sits in between (e.g. player south of the
//     bar, keeper on the north/inside tile two tiles away), so counter service
//     tiles never hijack NPC talk,
//  2. facility/door directly on/adjacent to the player tile (Chebyshev <= 1),
//  3. any facility/door within the wider 2-tile prompt radius,
//  4. none (the UI may then fall back to seating / walk hints).
//
// Deterministic and side-effect free.
func (e *Engine) ResolveExploreInteraction() ExploreInteraction {
	if e == nil || e.Map == nil || e.IsSitting() {
		return ExploreInteraction{}
	}
	if npc, ok := e.NearbyNPC(); ok {
		return ExploreInteraction{Kind: InteractionNPC, NPC: npc}
	}
	if f := e.AdjacentFacility(); f != 0 {
		return ExploreInteraction{Kind: InteractionFacility, Facility: f}
	}
	if f := e.NearbyFacility(); f != 0 {
		return ExploreInteraction{Kind: InteractionFacility, Facility: f}
	}
	return ExploreInteraction{}
}

// InteractExplore executes the priority-resolved explore interaction and
// reports whether it started a dialogue or facility/door interaction. It does
// not handle seating (UI-owned); callers check NearbySeat when it returns false.
func (e *Engine) InteractExplore() bool {
	if e == nil || e.Screen != ScreenExplore || e.IsSitting() {
		return false
	}
	inter := e.ResolveExploreInteraction()
	switch inter.Kind {
	case InteractionNPC:
		return e.StartDialogueWithNPC(inter.NPC.ID)
	case InteractionFacility:
		e.Interact()
		return true
	default:
		return false
	}
}

// NearbyNPC returns the closest roster NPC within the 2-tile interaction
// radius (Chebyshev, matching NearbyFacility). Ties resolve by Manhattan
// distance then ID for determinism.
func (e *Engine) NearbyNPC() (data.NpcSpec, bool) {
	if e == nil || e.Cat == nil || e.Map == nil || e.IsSitting() {
		return data.NpcSpec{}, false
	}
	e.SyncNPCStates()
	px, py := e.Map.PlayerX, e.Map.PlayerY
	bestDist, bestMan, bestID := 99, 99, ""
	for _, st := range e.NPCStates {
		if st.Zone != e.Zone {
			continue
		}
		dx := st.TileX - px
		dy := st.TileY - py
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		cheb := dx
		if dy > cheb {
			cheb = dy
		}
		if cheb == 0 || cheb > NpcInteractRadiusTiles {
			continue
		}
		man := dx + dy
		if cheb < bestDist || (cheb == bestDist && (man < bestMan || (man == bestMan && (bestID == "" || st.ID < bestID)))) {
			bestDist, bestMan, bestID = cheb, man, st.ID
		}
	}
	if bestID == "" {
		return data.NpcSpec{}, false
	}
	npc, ok := e.Cat.NPCByID[bestID]
	return npc, ok
}

// StartDialogueWithNPC opens dialogue with a specific roster/story NPC id.
// Time-of-day DialogueSets are resolved dynamically via CurrentDialogues().
func (e *Engine) StartDialogueWithNPC(id string) bool {
	if e == nil || e.Cat == nil || id == "" {
		return false
	}
	npc, ok := e.Cat.NPCByID[id]
	if !ok || len(data.NpcDialoguesAt(npc, e.DayMinutes)) == 0 {
		return false
	}
	e.ActiveNPCID = id
	e.DialogueIdx = 0
	e.Screen = ScreenDialogue
	return true
}

// CloseDialogue cleanly exits the dialogue screen and clears the active NPC
// and line index. Safe to call when already closed.
func (e *Engine) CloseDialogue() {
	if e == nil {
		return
	}
	e.ActiveNPCID = ""
	e.DialogueIdx = 0
	if e.Screen == ScreenDialogue {
		e.Screen = ScreenExplore
	}
}

// CurrentDialogues returns the active dialogue lines for the current NPC,
// applying time-of-day/schedule DialogueSets when present and falling back to
// the legacy Dialogues slice.
func (e *Engine) CurrentDialogues() []data.LocalizedText {
	npc, ok := e.CurrentNPC()
	if !ok {
		return nil
	}
	lines := data.NpcDialoguesAt(npc, e.DayMinutes)
	if len(lines) == 0 {
		return npc.Dialogues
	}
	return lines
}
