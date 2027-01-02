package gfx

import (
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func TestDayLightPhases(t *testing.T) {
	morning := DayLight(game.TimeMorning)
	noon := DayLight(game.TimeNoon)
	evening := DayLight(game.TimeEvening)
	night := DayLight(game.TimeNight)

	// Noon is nearly overhead: shortest, darkest shadows.
	if noon.Elevation <= morning.Elevation || noon.Elevation <= evening.Elevation {
		t.Fatalf("noon elevation %v should exceed morning %v and evening %v", noon.Elevation, morning.Elevation, evening.Elevation)
	}
	// Morning/evening are low sun: longer shadows than noon.
	for _, l := range []ShadowLight{morning, evening} {
		pm := ProjectShadow(l, 100, 0)
		pn := ProjectShadow(noon, 100, 0)
		if math.Abs(pm.Shear) <= math.Abs(pn.Shear) {
			t.Fatalf("low-sun shear %v should exceed noon shear %v", pm.Shear, pn.Shear)
		}
	}
	// Night shadows are short and cool-tinted.
	pn := ProjectShadow(night, 100, 0)
	if pn.RGB[2] <= pn.RGB[0] {
		t.Fatalf("night shadow should be blue-shifted, got %v", pn.RGB)
	}
	if pn.Alpha <= 0 || pn.Alpha > 1 {
		t.Fatalf("night alpha out of range: %v", pn.Alpha)
	}
}

func TestProjectShadowLift(t *testing.T) {
	l := DayLight(game.TimeNoon)
	air := ProjectShadow(l, 100, 40)
	ground := ProjectShadow(l, 100, 0)
	if air.OffsetX <= ground.OffsetX {
		t.Fatalf("airborne shadow should displace further along light, got %v vs %v", air.OffsetX, ground.OffsetX)
	}
	if air.Alpha >= ground.Alpha {
		t.Fatalf("airborne shadow should be fainter, got %v vs %v", air.Alpha, ground.Alpha)
	}
}

func TestNoGroundShadow(t *testing.T) {
	for _, id := range []string{"campfire", "candles", "lantern", "tavern_table", "chapel_altar"} {
		if !noGroundShadow(id) {
			t.Fatalf("expected %q to skip ground shadow", id)
		}
	}
	for _, id := range []string{"", "oak", "knight", "barrel", "tavern"} {
		if noGroundShadow(id) {
			t.Fatalf("expected %q to cast a ground shadow", id)
		}
	}
}
