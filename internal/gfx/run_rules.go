package gfx

import "github.com/silverogic/consolord/internal/game"

// isInteriorZone reports whether a zone is inside a building (no running).
func isInteriorZone(zone game.ZoneType) bool {
	switch zone {
	case game.ZoneTavern, game.ZoneChapel:
		return true
	default:
		return false
	}
}

// playerCanRun reports whether a class may run in the given zone.
// Merchants can never run; nobody can run inside buildings.
func playerCanRun(classID string, zone game.ZoneType) bool {
	if classID == "merchant" {
		return false
	}
	return !isInteriorZone(zone)
}

// playerMoveState resolves the gait for an explore tile step.
// Running requires holding F (runHeld) while moving outdoors as a non-merchant class.
func playerMoveState(classID string, zone game.ZoneType, runHeld bool) MotionState {
	if runHeld && playerCanRun(classID, zone) {
		return MotionRun
	}
	return MotionWalk
}
