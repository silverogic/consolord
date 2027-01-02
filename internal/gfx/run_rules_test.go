package gfx

import (
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func TestPlayerMoveStateRunAllowed(t *testing.T) {
	for _, zone := range []game.ZoneType{game.ZoneTown, game.ZoneWilds} {
		if !playerCanRun(zone) {
			t.Errorf("playerCanRun(%q) = false, want true", zone)
		}
		if got := playerMoveState(zone, true); got != MotionRun {
			t.Errorf("playerMoveState(%q, true) = %v, want MotionRun", zone, got)
		}
		if got := playerMoveState(zone, false); got != MotionWalk {
			t.Errorf("playerMoveState(%q, false) = %v, want MotionWalk", zone, got)
		}
	}
}

func TestPlayerMoveStateInteriorBlocksRun(t *testing.T) {
	for _, zone := range []game.ZoneType{game.ZoneTavern, game.ZoneChapel} {
		if playerCanRun(zone) {
			t.Errorf("playerCanRun(%q) = true, want false", zone)
		}
		if got := playerMoveState(zone, true); got != MotionWalk {
			t.Errorf("playerMoveState(%q, true) = %v, want MotionWalk inside building", zone, got)
		}
	}
}

func TestIsInteriorZone(t *testing.T) {
	for _, z := range []game.ZoneType{game.ZoneTavern, game.ZoneChapel} {
		if !isInteriorZone(z) {
			t.Errorf("isInteriorZone(%q) = false, want true", z)
		}
	}
	for _, z := range []game.ZoneType{game.ZoneTown, game.ZoneWilds} {
		if isInteriorZone(z) {
			t.Errorf("isInteriorZone(%q) = true, want false", z)
		}
	}
}
