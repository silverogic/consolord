package game

import (
	"fmt"
	"strings"
)

// SeatKind identifies the furniture family a Seat belongs to. P1 ships the
// tavern chair; other kinds are reserved for later seat-sharing passes.
type SeatKind string

const (
	SeatChair SeatKind = "chair"
	SeatStool SeatKind = "stool"
	SeatPew   SeatKind = "pew"
	SeatBench SeatKind = "bench"
	SeatBed   SeatKind = "bed"
)

// SeatSideSitInsetPx shifts the seated character toward the backrest for
// side-facing chairs (HD px, before direction mirroring).
const SeatSideSitInsetPx = 2.5

// Seat is a derived, immutable description of one sittable marker: tavern
// chairs ('h') and chapel pew slots ('p'). Seats are rebuilt from the active
// TileMap by SeatsForMap so no coordinates are hardcoded: chair direction
// comes from the adjacent table ('t') or counter ('K'), while pews always
// face "up" toward the altar.
type Seat struct {
	ID       string // "<zone>:<tileX>,<tileY>" e.g. "tavern:4,3"
	Zone     ZoneType
	TileX    int
	TileY    int
	FootX    float64 // HD px chair foot anchor (32 px per tile)
	FootY    float64
	SitFootX float64 // HD px seated character foot anchor
	SitFootY float64
	Facing   string // "down" | "up" | "right" | "left"
	Kind     SeatKind
	Prop     string // base prop id: "tavern_chair"
	Variant  string // "down" | "up" | "side"
	Flip     bool   // side variant mirrored for left-facing
	// Multi-seat pew slots: index within the contiguous 'p' run and seat foot
	// offset from the shared bench prop anchor (zero on chairs).
	SlotIndex int
	AnchorDX  float64
	AnchorDY  float64
}

// SeatsForMap scans tm for chair markers ('h') and chapel pew tiles ('p').
// Chair facing is derived from an orthogonally adjacent table ('t') or
// counter ('K') tile (default down). Each contiguous horizontal run of 'p'
// tiles is one multi-slot chapel pew rendered once as a 3-tile bench: every
// 'p' tile becomes a SeatPew slot facing "up" toward the altar (camera sees
// the seated occupant's back), with SlotIndex/AnchorDX relative to the bench
// block centre so the shared prop stays aligned.
func SeatsForMap(tm *TileMap, zone ZoneType) []Seat {
	if tm == nil {
		return nil
	}
	var seats []Seat
	for y := 0; y < tm.Height && y < len(tm.Tiles); y++ {
		row := tm.Tiles[y]
		for x := 0; x < len(row); x++ {
			if zone == ZoneChapel && row[x] == 'p' {
				x0 := x
				for x0 > 0 && row[x0-1] == 'p' {
					x0--
				}
				x1 := x
				for x1+1 < len(row) && row[x1+1] == 'p' {
					x1++
				}
				blockFootX := float64((x0+x1+1)*32) / 2
				fx := float64(x*32 + 16)
				fy := float64(y*32 + 30)
				seats = append(seats, Seat{
					ID:        fmt.Sprintf("%s:%d,%d", zone, x, y),
					Zone:      zone,
					TileX:     x,
					TileY:     y,
					FootX:     fx,
					FootY:     fy,
					SitFootX:  fx,
					SitFootY:  fy,
					Facing:    "up",
					Kind:      SeatPew,
					Prop:      "chapel_pew",
					Variant:   "up",
					SlotIndex: x - x0,
					AnchorDX:  fx - blockFootX,
				})
				continue
			}
			if row[x] != 'h' {
				continue
			}
			facing := seatFacingForMarker(tm, x, y)
			variant := facing
			flip := false
			switch facing {
			case "right":
				variant = "side"
			case "left":
				variant = "side"
				flip = true
			}
			fx := float64(x*32 + 16)
			fy := float64(y*32 + 30)
			// Side-facing chairs nudge the seated character toward the backrest so the
			// torso sits against the chair back while knees/feet extend over the seat.
			// (Mirrored for left-facing side chairs, which share the side art flipped.)
			sitFX := fx
			switch facing {
			case "right":
				sitFX -= SeatSideSitInsetPx
			case "left":
				sitFX += SeatSideSitInsetPx
			}
			seats = append(seats, Seat{
				ID:       fmt.Sprintf("%s:%d,%d", zone, x, y),
				Zone:     zone,
				TileX:    x,
				TileY:    y,
				FootX:    fx,
				FootY:    fy,
				SitFootX: sitFX,
				SitFootY: fy,
				Facing:   facing,
				Kind:     SeatChair,
				Prop:     "tavern_chair",
				Variant:  variant,
				Flip:     flip,
			})
		}
	}
	return seats
}

// seatFacingForMarker looks at the four neighbours of a chair marker and
// returns the direction toward an adjacent table/counter (the way the seated
// occupant faces). Checks are ordered deterministically.
func seatFacingForMarker(tm *TileMap, x, y int) string {
	checks := []struct {
		dx, dy int
		facing string
	}{
		{0, -1, "up"},
		{0, 1, "down"},
		{-1, 0, "left"},
		{1, 0, "right"},
	}
	for _, c := range checks {
		nx, ny := x+c.dx, y+c.dy
		if tm == nil || ny < 0 || ny >= tm.Height || ny >= len(tm.Tiles) || nx < 0 || nx >= len(tm.Tiles[ny]) {
			continue
		}
		ch := tm.Tiles[ny][nx]
		if ch == 't' || ch == 'K' {
			return c.facing
		}
	}
	return "down"
}

func (e *Engine) resetSeating() {
	e.sittingSeatID = ""
	e.seatOccupant = make(map[string]string)
	e.seats = SeatsForMap(e.Map, e.Zone)
	e.seatByID = make(map[string]int, len(e.seats))
	for i, s := range e.seats {
		e.seatByID[s.ID] = i
	}
}

// Seats returns a copy of the active map's derived seating list.
func (e *Engine) Seats() []Seat {
	if len(e.seats) == 0 {
		return nil
	}
	out := make([]Seat, len(e.seats))
	copy(out, e.seats)
	return out
}

// SeatByID returns the derived Seat with the given id.
func (e *Engine) SeatByID(id string) (Seat, bool) {
	idx, ok := e.seatByID[id]
	if !ok || idx < 0 || idx >= len(e.seats) {
		return Seat{}, false
	}
	return e.seats[idx], true
}

// IsSitting reports whether the player is currently seated.
func (e *Engine) IsSitting() bool { return e.sittingSeatID != "" }

// SittingSeat returns the occupied seat of the player, if seated.
func (e *Engine) SittingSeat() (Seat, bool) {
	if e.sittingSeatID == "" {
		return Seat{}, false
	}
	return e.SeatByID(e.sittingSeatID)
}

// SeatOccupant returns the occupant id ("player" in P1) for a seat, or "".
func (e *Engine) SeatOccupant(seatID string) string {
	if e.seatOccupant == nil {
		return ""
	}
	return e.seatOccupant[seatID]
}

// CanSit reports whether the seat exists, is unoccupied, and the player is
// standing and close enough to use it.
func (e *Engine) CanSit(seatID string) bool {
	if e.IsSitting() || e.Screen != ScreenExplore || e.Map == nil {
		return false
	}
	idx, ok := e.seatByID[seatID]
	if !ok || idx < 0 || idx >= len(e.seats) {
		return false
	}
	if e.SeatOccupant(seatID) != "" {
		return false
	}
	s := e.seats[idx]
	return absInt(s.TileX-e.Map.PlayerX) <= 2 && absInt(s.TileY-e.Map.PlayerY) <= 2
}

// Sit seats the player on seatID when it is free and within reach. The
// player's tile coordinates are left untouched so standing up returns to the
// same spot without collision shortcuts.
func (e *Engine) Sit(seatID string) bool {
	if !e.CanSit(seatID) {
		return false
	}
	if e.seatOccupant == nil {
		e.seatOccupant = make(map[string]string)
	}
	e.seatOccupant[seatID] = "player"
	e.sittingSeatID = seatID
	return true
}

// StandUp clears the player's seated state. Returns false if not seated.
func (e *Engine) StandUp() bool {
	if e.sittingSeatID == "" {
		return false
	}
	if e.seatOccupant != nil {
		delete(e.seatOccupant, e.sittingSeatID)
	}
	e.sittingSeatID = ""
	return true
}

// ClearSitting aliases StandUp and is also used before zone changes/combat.
func (e *Engine) ClearSitting() bool { return e.StandUp() }

// NearbySeat returns the nearest unoccupied seat within a 2-tile box,
// preferring the tile directly in front of the player's facing direction.
func (e *Engine) NearbySeat(facing string) (Seat, bool) {
	if e.Map == nil || e.IsSitting() {
		return Seat{}, false
	}
	px, py := e.Map.PlayerX, e.Map.PlayerY
	fdx, fdy := seatFacingDelta(strings.ToLower(facing))
	best := -1
	bestScore := 1 << 30
	for i, s := range e.seats {
		if e.SeatOccupant(s.ID) != "" {
			continue
		}
		dx, dy := s.TileX-px, s.TileY-py
		if dx == 0 && dy == 0 {
			continue
		}
		if absInt(dx) > 2 || absInt(dy) > 2 {
			continue
		}
		score := dx*dx + dy*dy
		if dx == fdx && dy == fdy {
			score -= 100
		}
		if score < bestScore || (score == bestScore && best >= 0 && s.ID < e.seats[best].ID) {
			bestScore = score
			best = i
		}
	}
	if best < 0 {
		return Seat{}, false
	}
	return e.seats[best], true
}

func seatFacingDelta(facing string) (int, int) {
	switch facing {
	case "up":
		return 0, -1
	case "down":
		return 0, 1
	case "left":
		return -1, 0
	case "right":
		return 1, 0
	default:
		return 0, 0
	}
}
