package gfx

import (
	"image/png"
	"os"
	"testing"
)

// buildingIDs mirrors the optional HD building set loaded in assets.go.
var buildingIDs = []string{"tavern", "chapel", "cottage", "smithy", "market", "dock_warehouse", "watchtower"}

func TestBuildingMetaCoverage(t *testing.T) {
	for _, id := range buildingIDs {
		m, ok := BuildingMetaFor(id)
		if !ok {
			t.Fatalf("missing building metadata for %q", id)
		}
		if m.ID != id {
			t.Fatalf("%s: meta ID mismatch %q", id, m.ID)
		}
		if m.DoorAnchorX <= 0 || m.DoorAnchorX >= 1 {
			t.Fatalf("%s: DoorAnchorX %v outside (0,1)", id, m.DoorAnchorX)
		}
		if m.DoorAnchorY <= 0 || m.DoorAnchorY >= 1 {
			t.Fatalf("%s: DoorAnchorY %v outside (0,1)", id, m.DoorAnchorY)
		}
		if m.FootprintW <= 0 || m.FootprintD <= 0 {
			t.Fatalf("%s: invalid footprint %dx%d", id, m.FootprintW, m.FootprintD)
		}
		if len(m.WindowPoints) == 0 {
			t.Fatalf("%s: no window points", id)
		}
		for _, wp := range m.WindowPoints {
			if wp.U <= 0 || wp.U >= 1 || wp.V <= 0 || wp.V >= 1 {
				t.Fatalf("%s: window point (%v,%v) outside (0,1)", id, wp.U, wp.V)
			}
		}
	}
}

func TestBuildingMetaAnchorConsistency(t *testing.T) {
	// hdBuildingAnchorX must agree with the metadata table.
	for _, id := range buildingIDs {
		m, _ := BuildingMetaFor(id)
		if got := hdBuildingAnchorX(id); got != m.DoorAnchorX {
			t.Fatalf("%s: hdBuildingAnchorX=%v != meta.DoorAnchorX=%v", id, got, m.DoorAnchorX)
		}
	}
	// Unknown ids fall back to centre.
	if hdBuildingAnchorX("nonexistent") != 0.5 {
		t.Fatal("unknown building should fall back to 0.5 anchor")
	}
}

func TestBuildingMetaAgainstSprites(t *testing.T) {
	// Decode each HD sprite and verify the metadata lands on the artwork:
	// the door anchor column must contain opaque pixels in the lower half
	// (the facade/door), and each window point must sit on opaque artwork.
	for _, id := range buildingIDs {
		path := "assets/sprites/buildings/" + id + ".png"
		f, err := os.Open(path)
		if err != nil {
			t.Fatalf("%s: cannot open sprite: %v", id, err)
		}
		im, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: cannot decode sprite: %v", id, err)
		}
		m, ok := BuildingMetaFor(id)
		if !ok {
			t.Fatalf("%s: no meta", id)
		}
		b := im.Bounds()
		w, h := b.Dx(), b.Dy()

		// Door anchor: sample a vertical strip around DoorAnchorX in the
		// bottom 40% — must have substantial opaque coverage (facade/door).
		dx := int(m.DoorAnchorX * float64(w))
		opaque := 0
		total := 0
		for y := int(float64(h) * 0.6); y < h-2; y++ {
			for x := dx - 3; x <= dx+3; x++ {
				if x < 0 || x >= w {
					continue
				}
				_, _, _, a := im.At(b.Min.X+x, b.Min.Y+y).RGBA()
				total++
				if a>>8 > 40 {
					opaque++
				}
			}
		}
		if total == 0 || opaque*2 < total {
			t.Fatalf("%s: door anchor x=%d has only %d/%d opaque px — anchor misses sprite", id, dx, opaque, total)
		}

		// Window points must land on opaque artwork (inside silhouette).
		for i, wp := range m.WindowPoints {
			px := int(wp.U * float64(w))
			py := int(wp.V * float64(h))
			// small neighbourhood: glow anchors are approximate
			found := false
			for dy := -2; dy <= 2 && !found; dy++ {
				for dx2 := -2; dx2 <= 2; dx2++ {
					x, y := px+dx2, py+dy
					if x < 0 || x >= w || y < 0 || y >= h {
						continue
					}
					_, _, _, a := im.At(b.Min.X+x, b.Min.Y+y).RGBA()
					if a>>8 > 40 {
						found = true
						break
					}
				}
			}
			if !found {
				t.Fatalf("%s: window point %d (%v,%v) -> px(%d,%d) outside sprite silhouette", id, i, wp.U, wp.V, px, py)
			}
		}
	}
}

func TestBuildingMetaTavernAnchorPreserved(t *testing.T) {
	// Regression guard: tavern's measured 0.325 anchor must not drift.
	m, _ := BuildingMetaFor("tavern")
	if m.DoorAnchorX != 0.325 {
		t.Fatalf("tavern DoorAnchorX drifted to %v", m.DoorAnchorX)
	}
}
