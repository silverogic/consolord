package gfx

import (
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func TestPlayerMoveStateRunAllowed(t *testing.T) {
	cases := []struct {
		classID string
		zone    game.ZoneType
	}{
		{"knight", game.ZoneTown},
		{"knight", game.ZoneWilds},
		{"base", game.ZoneTown},
		{"base", game.ZoneWilds},
		{"archer", game.ZoneTown},
		{"archer", game.ZoneWilds},
		{"mage", game.ZoneTown},
		{"mage", game.ZoneWilds},
	}
	for _, tc := range cases {
		if got := playerMoveState(tc.classID, tc.zone, true); got != MotionRun {
			t.Errorf("playerMoveState(%q, %q, true) = %v, want MotionRun", tc.classID, tc.zone, got)
		}
		if got := playerMoveState(tc.classID, tc.zone, false); got != MotionWalk {
			t.Errorf("playerMoveState(%q, %q, false) = %v, want MotionWalk", tc.classID, tc.zone, got)
		}
	}
}

func TestPlayerMoveStateInteriorBlocksRun(t *testing.T) {
	for _, classID := range []string{"base", "knight", "archer", "mage"} {
		for _, zone := range []game.ZoneType{game.ZoneTavern, game.ZoneChapel} {
			if got := playerMoveState(classID, zone, true); got != MotionWalk {
				t.Errorf("playerMoveState(%q, %q, true) = %v, want MotionWalk inside building", classID, zone, got)
			}
		}
	}
}

func TestPlayerMoveStateMerchantNeverRuns(t *testing.T) {
	for _, zone := range []game.ZoneType{game.ZoneTown, game.ZoneWilds, game.ZoneTavern, game.ZoneChapel} {
		if got := playerMoveState("merchant", zone, true); got != MotionWalk {
			t.Errorf("playerMoveState(merchant, %q, true) = %v, want MotionWalk", zone, got)
		}
	}
}

func TestIsInteriorZone(t *testing.T) {
	interiors := []game.ZoneType{game.ZoneTavern, game.ZoneChapel}
	for _, z := range interiors {
		if !isInteriorZone(z) {
			t.Errorf("isInteriorZone(%q) = false, want true", z)
		}
		if playerCanRun("knight", z) {
			t.Errorf("playerCanRun(knight, %q) = true, want false", z)
		}
	}
	outdoors := []game.ZoneType{game.ZoneTown, game.ZoneWilds}
	for _, z := range outdoors {
		if isInteriorZone(z) {
			t.Errorf("isInteriorZone(%q) = true, want false", z)
		}
		if !playerCanRun("knight", z) {
			t.Errorf("playerCanRun(knight, %q) = false, want true", z)
		}
	}
	if playerCanRun("merchant", game.ZoneTown) || playerCanRun("merchant", game.ZoneWilds) {
		t.Error("playerCanRun(merchant, outdoor) = true, want false")
	}
}
