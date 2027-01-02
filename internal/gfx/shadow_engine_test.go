package gfx

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func solidSquare(n, pad int) *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := pad; y < n-pad; y++ {
		for x := pad; x < n-pad; x++ {
			im.SetNRGBA(x, y, color.NRGBA{120, 120, 120, 255})
		}
	}
	return im
}

func TestBevelSpriteTones(t *testing.T) {
	src := solidSquare(40, 5)
	out := BevelSprite(src, BevelOptions{Width: 3})

	if out.NRGBAAt(2, 2).A != 0 || out.NRGBAAt(0, 20).A != 0 {
		t.Fatal("transparent pixels must stay untouched")
	}
	if c := out.NRGBAAt(20, 20); c != (color.NRGBA{120, 120, 120, 255}) {
		t.Fatalf("interior must be unchanged, got %v", c)
	}
	lit := out.NRGBAAt(20, 6)   // top rim faces the light (up-left)
	dark := out.NRGBAAt(20, 33) // bottom rim faces away
	if lit.R <= 120 {
		t.Fatalf("lit rim should be highlighted, got %v", lit)
	}
	if dark.R >= 120 {
		t.Fatalf("shadowed rim should be darkened, got %v", dark)
	}
	deep, shade := out.NRGBAAt(20, 34), out.NRGBAAt(20, 32)
	if deep.R >= shade.R {
		t.Fatalf("outermost rim should be darker than inner shade: %v vs %v", deep, shade)
	}
	if out.NRGBAAt(20, 5).A != 255 {
		t.Fatal("alpha must be preserved")
	}
}

func TestEdgeDistance(t *testing.T) {
	m := AlphaMask(solidSquare(20, 4), 128)
	d := EdgeDistance(m, 20, 20)
	if d[3*20+3] != 0 || d[4*20+10] != 1 || d[5*20+10] != 2 {
		t.Fatalf("unexpected distances %v %v %v", d[3*20+3], d[4*20+10], d[5*20+10])
	}
}

func TestProjectShadowScalesWithLight(t *testing.T) {
	low := ProjectShadow(ShadowLight{Azimuth: 1, Elevation: 0.4, Strength: 0.4}, 100, 0)
	high := ProjectShadow(ShadowLight{Azimuth: 1, Elevation: 1.2, Strength: 0.4}, 100, 0)
	if low.ScaleY <= high.ScaleY || low.Shear <= high.Shear {
		t.Fatalf("lower light must cast a longer shadow: %+v vs %+v", low, high)
	}
	tall := ProjectShadow(ShadowLight{Azimuth: 1, Elevation: 0.8, Strength: 0.4}, 200, 0)
	short := ProjectShadow(ShadowLight{Azimuth: 1, Elevation: 0.8, Strength: 0.4}, 40, 0)
	if tall.Blur <= short.Blur {
		t.Fatal("taller objects must have a blurrier shadow")
	}
	air := ProjectShadow(ShadowLight{Azimuth: 1, Elevation: 0.8, Strength: 0.4}, 100, 40)
	ground := ProjectShadow(ShadowLight{Azimuth: 1, Elevation: 0.8, Strength: 0.4}, 100, 0)
	if air.Alpha >= ground.Alpha || air.OffsetX <= 0 || air.Blur <= ground.Blur {
		t.Fatalf("airborne shadow must be fainter, offset and softer: %+v vs %+v", air, ground)
	}
}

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
