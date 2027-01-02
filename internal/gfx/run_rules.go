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

// playerCanRun reports whether running is allowed in the given zone.
// Every class (including merchant) can run outdoors; nobody can run inside buildings.
func playerCanRun(zone game.ZoneType) bool {
	return !isInteriorZone(zone)
}

// playerMoveState resolves the gait for an explore tile step.
// Running requires holding F (runHeld) while moving outdoors (any class).
func playerMoveState(zone game.ZoneType, runHeld bool) MotionState {
	if runHeld && playerCanRun(zone) {
		return MotionRun
	}
	return MotionWalk
}
