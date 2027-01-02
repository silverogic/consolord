package gfx

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// R1 house-quality QA tests (docs/HOUSE_QUALITY_PLAN.md §4.9, §5 R0/R1).
// They validate the prototype set (cottage/tavern/chapel x 4 cities x 2
// variants): palette discipline, binary alpha, ink/fringe hygiene, roof
// grammar diversity, silhouette diversity, determinism, metadata/asset
// consistency and the PNG budget.

func protoCities() []string { return []string{"alderbury", "bruges", "eisenberg", "winchester"} }
func protoIDs() []string    { return []string{"cottage", "tavern", "chapel"} }

type protoCase struct {
	id, city string
	variant  int
	img      *image.RGBA
	meta     BuildingMeta
}

func allProtoCases(t *testing.T) []protoCase {
	t.Helper()
	var out []protoCase
	for _, city := range protoCities() {
		for _, id := range protoIDs() {
			if n := BuildingVariantCount(id); n != 2 {
				t.Fatalf("%s variant count = %d, want 2", id, n)
			}
			for v := 0; v < 2; v++ {
				img := RenderBuildingArtVariant(id, city, v)
				if img == nil {
					t.Fatalf("%s/%s/v%d render nil", id, city, v)
				}
				m, ok := BuildingMetaForVariant(id, city, v)
				if !ok {
					t.Fatalf("%s/%s/v%d meta missing", id, city, v)
				}
				out = append(out, protoCase{id, city, v, img, m})
			}
		}
	}
	return out
}

func TestBuildingQualityPaletteAlphaAndHygiene(t *testing.T) {
	for _, c := range allProtoCases(t) {
		key := c.id + "/" + c.city + "/v" + itoa(c.variant)
		pal := PaletteForCity(c.city).Colours()
		b := c.img.Bounds()
		colors := map[color.RGBA]bool{}
		semi, harsh, fringe, offPal := 0, 0, 0, 0
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				col := c.img.RGBAAt(x, y)
				if col.A == 0 {
					continue
				}
				if col.A != 255 {
					semi++
					continue
				}
				colors[col] = true
				if !pal[col] {
					offPal++
				}
				if col.R < 26 && col.G < 26 && col.B < 26 {
					harsh++
				}
				mx := max(int(col.R), max(int(col.G), int(col.B)))
				mn := min(int(col.R), min(int(col.G), int(col.B)))
				if col.R >= 185 && col.G >= 185 && col.B >= 185 && mx-mn <= 28 {
					touch := false
					for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
						nx, ny := x+d[0], y+d[1]
						_, _, _, na := c.img.At(nx, ny).RGBA()
						if nx < 0 || ny < 0 || nx >= b.Dx() || ny >= b.Dy() || na == 0 {
							touch = true
							break
						}
					}
					if touch {
						fringe++
					}
				}
			}
		}
		if semi != 0 {
			t.Errorf("%s: %d semi-transparent pixels (binary alpha required)", key, semi)
		}
		if harsh != 0 {
			t.Errorf("%s: %d harsh pure-black pixels", key, harsh)
		}
		if fringe != 0 {
			t.Errorf("%s: %d pale neutral fringe pixels", key, fringe)
		}
		if offPal != 0 {
			t.Errorf("%s: %d pixels outside the active material ramp palette", key, offPal)
		}
		if n := len(colors); n < 32 || n > 64 {
			t.Errorf("%s: unique colours = %d, want 32..64 (limited palette)", key, n)
		}
		// Corners must stay transparent (silhouette padding for outline).
		for _, pt := range [][2]int{{0, 0}, {b.Dx() - 1, 0}, {0, b.Dy() - 1}, {b.Dx() - 1, b.Dy() - 1}} {
			if c.img.RGBAAt(pt[0], pt[1]).A != 0 {
				t.Errorf("%s: corner %v not transparent", key, pt)
			}
		}
	}
}

func TestBuildingQualityRoofGrammarDiversity(t *testing.T) {
	shapes := map[string]bool{}
	materials := map[string]bool{}
	perTypeShapes := map[string]map[string]bool{}
	perTypeMats := map[string]map[string]bool{}
	count := 0
	for _, city := range protoCities() {
		for _, id := range protoIDs() {
			for v := 0; v < 2; v++ {
				shape, mat, ok := ProtoRoofInfo(id, city, v)
				if !ok {
					t.Fatalf("missing roof info for %s/%s/v%d", id, city, v)
				}
				shapes[shape] = true
				materials[mat] = true
				if perTypeShapes[id] == nil {
					perTypeShapes[id] = map[string]bool{}
					perTypeMats[id] = map[string]bool{}
				}
				perTypeShapes[id][shape] = true
				perTypeMats[id][mat] = true
				count++
			}
		}
	}
	if count != 24 {
		t.Fatalf("proto design count = %d, want 24", count)
	}
	for _, req := range []string{"GableSide", "Hip", "Mansard", "CrossGable", "SteppedGable", "GableFront"} {
		if !shapes[req] {
			t.Errorf("required roof shape %s not used by any prototype", req)
		}
	}
	for _, req := range []string{"ClayTile", "Slate", "Thatch"} {
		if !materials[req] {
			t.Errorf("required roof material %s not used by any prototype", req)
		}
	}
	if len(shapes) < 5 {
		t.Errorf("only %d distinct roof shapes, want >= 5", len(shapes))
	}
	for _, id := range protoIDs() {
		if len(perTypeShapes[id]) < 3 {
			t.Errorf("%s uses only %d roof shapes (%v), want >= 3", id, len(perTypeShapes[id]), perTypeShapes[id])
		}
		if len(perTypeMats[id]) < 2 {
			t.Errorf("%s uses only %d roof materials (%v), want >= 2", id, len(perTypeMats[id]), perTypeMats[id])
		}
	}
}

func protoMask(img *image.RGBA) ([]bool, int, int) {
	b := img.Bounds()
	m := make([]bool, b.Dx()*b.Dy())
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			m[y*b.Dx()+x] = img.RGBAAt(x, y).A != 0
		}
	}
	return m, b.Dx(), b.Dy()
}

func maskIoU(a, b *image.RGBA) (iou, diffFrac float64) {
	ma, aw, ah := protoMask(a)
	mb, bw, bh := protoMask(b)
	inter, union, diff := 0, 0, 0
	for y := 0; y < max(ah, bh); y++ {
		for x := 0; x < max(aw, bw); x++ {
			inA := x < aw && y < ah && ma[y*aw+x]
			inB := x < bw && y < bh && mb[y*bw+x]
			if inA && inB {
				inter++
			}
			if inA || inB {
				union++
			}
			if inA != inB {
				diff++
			}
		}
	}
	if union > 0 {
		iou = float64(inter) / float64(union)
	}
	if union > 0 {
		diffFrac = float64(diff) / float64(union)
	}
	return
}

func TestBuildingQualitySilhouetteDiversity(t *testing.T) {
	cases := allProtoCases(t)
	byKey := map[string]*image.RGBA{}
	for _, c := range cases {
		byKey[c.id+"/"+c.city+"/"+itoa(c.variant)] = c.img
	}
	// Same-type, same-city variants must differ in silhouette (not palette
	// swaps): IoU <= 0.90 OR mask difference >= 25%.
	for _, city := range protoCities() {
		for _, id := range protoIDs() {
			iou, diff := maskIoU(byKey[id+"/"+city+"/0"], byKey[id+"/"+city+"/1"])
			if !(iou <= 0.90 || diff >= 0.25) {
				t.Errorf("%s/%s variants too similar: IoU=%.3f diff=%.1f%%", id, city, iou, diff*100)
			}
			if diff < 0.08 {
				t.Errorf("%s/%s variants nearly identical silhouettes (diff=%.1f%%)", id, city, diff*100)
			}
		}
	}
	// Different building types must read as different silhouettes.
	for i, a := range protoIDs() {
		for _, b := range protoIDs()[i+1:] {
			iou, _ := maskIoU(byKey[a+"/alderbury/0"], byKey[b+"/alderbury/0"])
			if iou >= 0.80 {
				t.Errorf("cross-type silhouette IoU %s vs %s = %.3f, want < 0.80", a, b, iou)
			}
		}
	}
}

func TestBuildingQualityDeterminismAndBudget(t *testing.T) {
	total := 0
	maxBytes := 0
	for _, c := range allProtoCases(t) {
		key := c.id + "/" + c.city + "/v" + itoa(c.variant)
		a := RenderBuildingArtVariant(c.id, c.city, c.variant)
		b := RenderBuildingArtVariant(c.id, c.city, c.variant)
		if !bytes.Equal(a.Pix, b.Pix) {
			t.Errorf("%s: render not deterministic", key)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, a); err != nil {
			t.Fatalf("encode %s: %v", key, err)
		}
		size := buf.Len()
		total += size
		if size > maxBytes {
			maxBytes = size
		}
		if size > 32*1024 {
			t.Errorf("%s: PNG %d bytes exceeds per-sprite 32KB budget", key, size)
		}
		// Committed asset must be pixel-identical to the current renderer.
		path := filepath.Join("assets", "sprites", "buildings", BuildingAssetKey(c.city, c.id, c.variant)+".png")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: missing committed PNG %s: %v", key, path, err)
		}
		// The same PNG must be embedded for runtime loading (assets.go).
		if emb, err := assetsFS.ReadFile("assets/sprites/buildings/" + BuildingAssetKey(c.city, c.id, c.variant) + ".png"); err != nil || len(emb) == 0 {
			t.Fatalf("%s: PNG key not embedded: %v", key, err)
		}
		dec, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: decode %s: %v", key, path, err)
		}
		if dec.Bounds() != a.Bounds() {
			t.Fatalf("%s: committed PNG bounds %v != render %v", key, dec.Bounds(), a.Bounds())
		}
		db := dec.Bounds()
		for y := 0; y < db.Dy(); y++ {
			for x := 0; x < db.Dx(); x++ {
				r1, g1, b1, a1 := dec.At(x, y).RGBA()
				cc := a.RGBAAt(x, y)
				if uint8(r1>>8) != cc.R || uint8(g1>>8) != cc.G || uint8(b1>>8) != cc.B || uint8(a1>>8) != cc.A {
					t.Fatalf("%s: committed PNG %s differs from renderer at (%d,%d); regenerate with -buildings -bvariants", key, path, x, y)
				}
			}
		}
	}
	if total > 2*1024*1024 {
		t.Errorf("prototype PNG total = %d bytes exceeds 2MB budget", total)
	}
	if maxBytes == 0 {
		t.Fatal("no PNGs measured")
	}
}

func TestBuildingQualityMetaAndScaleContract(t *testing.T) {
	for _, c := range allProtoCases(t) {
		key := c.id + "/" + c.city + "/v" + itoa(c.variant)
		// Runtime displays prototype sprites at 1:1 native scale.
		wantH := map[string]float64{"cottage": 156, "tavern": 188, "chapel": 204}[c.id]
		b := c.img.Bounds()
		if float64(b.Dy()) != wantH {
			t.Errorf("%s: canvas height %d != display height %.0f", key, b.Dy(), wantH)
		}
		if sc := snapPixelScale(hdBuildingHeight(c.id), float64(b.Dy()), false); sc != 1.0 {
			t.Errorf("%s: runtime scale = %v, want 1.0 native 1:1", key, sc)
		}
		// Door anchor X is fixed per building type (door FX/tile alignment).
		wantDoorX := map[string]float64{"cottage": 0.5, "tavern": 0.325, "chapel": 0.5}[c.id]
		if math.Abs(c.meta.DoorAnchorX-wantDoorX) > 1e-9 {
			t.Errorf("%s: DoorAnchorX = %v, want %v", key, c.meta.DoorAnchorX, wantDoorX)
		}
		if c.meta.DoorAnchorX <= 0 || c.meta.DoorAnchorX >= 1 || c.meta.DoorAnchorY <= 0 || c.meta.DoorAnchorY >= 1 {
			t.Errorf("%s: door anchor out of range", key)
		}
		if c.meta.FootprintW != 5 || c.meta.FootprintD != 3 {
			t.Errorf("%s: footprint %dx%d, want 5x3", key, c.meta.FootprintW, c.meta.FootprintD)
		}
		if len(c.meta.WindowPoints) == 0 {
			t.Errorf("%s: no window points", key)
		}
		// Static metadata must match the measured render anchors exactly.
		_, rendered, ok := RenderProtoBuilding(c.id, c.city, c.variant)
		if !ok {
			t.Fatalf("%s: ProtoBuilding failed", key)
		}
		if math.Abs(rendered.DoorAnchorY-c.meta.DoorAnchorY) > 1e-5 {
			t.Errorf("%s: stale meta DoorAnchorY static=%v rendered=%v (rerun -bmeta)", key, c.meta.DoorAnchorY, rendered.DoorAnchorY)
		}
		if len(rendered.WindowPoints) != len(c.meta.WindowPoints) {
			t.Errorf("%s: stale meta window count static=%d rendered=%d (rerun -bmeta)", key, len(c.meta.WindowPoints), len(rendered.WindowPoints))
		} else {
			for i := range rendered.WindowPoints {
				a, b2 := rendered.WindowPoints[i], c.meta.WindowPoints[i]
				if math.Abs(a.U-b2.U) > 1e-4 || math.Abs(a.V-b2.V) > 1e-4 || math.Abs(a.W-b2.W) > 1e-4 || math.Abs(a.H-b2.H) > 1e-4 {
					t.Errorf("%s: stale meta window %d static=%+v rendered=%+v", key, i, b2, a)
				}
			}
		}
		if len(rendered.SmokePoints) != len(c.meta.SmokePoints) {
			t.Errorf("%s: stale meta smoke count static=%d rendered=%d", key, len(c.meta.SmokePoints), len(rendered.SmokePoints))
		}
		// State FX contract: cottage/tavern emit chimney smoke; tavern has the
		// hanging sign lamp; chapel has neither (incense/forge not baked here).
		switch c.id {
		case "cottage":
			if len(c.meta.SmokePoints) == 0 {
				t.Errorf("%s: cottage missing smoke anchors", key)
			}
		case "tavern":
			if len(c.meta.SmokePoints) == 0 || c.meta.SignGlow == nil {
				t.Errorf("%s: tavern missing smoke or sign anchors", key)
			}
		case "chapel":
			if len(c.meta.SmokePoints) != 0 || c.meta.SignGlow != nil {
				t.Errorf("%s: chapel should have no smoke/sign anchors", key)
			}
		}
		// Window anchors must land on painted glass (opaque within ±2px).
		for i, wp := range c.meta.WindowPoints {
			if wp.U <= 0 || wp.U >= 1 || wp.V <= 0 || wp.V >= 1 {
				t.Errorf("%s: window %d out of range", key, i)
				continue
			}
			px, py := int(wp.U*float64(b.Dx())), int(wp.V*float64(b.Dy()))
			found := false
			for dy := -2; dy <= 2 && !found; dy++ {
				for dx := -2; dx <= 2; dx++ {
					x, y := px+dx, py+dy
					if x >= 0 && y >= 0 && x < b.Dx() && y < b.Dy() && c.img.RGBAAt(x, y).A != 0 {
						found = true
						break
					}
				}
			}
			if !found {
				t.Errorf("%s: window %d (%v,%v) does not sit on opaque artwork", key, i, wp.U, wp.V)
			}
			// Night pane must be a small fraction of the sprite (sanity).
			if wp.W <= 0 || wp.H <= 0 || wp.W > 0.25 || wp.H > 0.25 {
				t.Errorf("%s: window %d pane size %vx%v looks wrong", key, i, wp.W, wp.H)
			}
		}
		// Door anchor: opaque column below 60% height.
		dx := int(c.meta.DoorAnchorX * float64(b.Dx()))
		opaque, totalPx := 0, 0
		for y := int(float64(b.Dy()) * 0.6); y < b.Dy()-2; y++ {
			for x := dx - 3; x <= dx+3; x++ {
				if x < 0 || x >= b.Dx() {
					continue
				}
				totalPx++
				if c.img.RGBAAt(x, y).A != 0 {
					opaque++
				}
			}
		}
		if totalPx == 0 || opaque*2 < totalPx {
			t.Errorf("%s: door anchor column misses artwork (%d/%d opaque)", key, opaque, totalPx)
		}
		// Smoke anchors sit just above the chimney pot (within 3px of art).
		for i, sp := range c.meta.SmokePoints {
			px, py := int(sp.U*float64(b.Dx())), int(sp.V*float64(b.Dy()))
			found := false
			for dy := -1; dy <= 3 && !found; dy++ {
				for dx2 := -3; dx2 <= 3; dx2++ {
					x, y := px+dx2, py+dy
					if x >= 0 && y >= 0 && x < b.Dx() && y < b.Dy() && c.img.RGBAAt(x, y).A != 0 {
						found = true
						break
					}
				}
			}
			if !found {
				t.Errorf("%s: smoke anchor %d (%v,%v) not near chimney art", key, i, sp.U, sp.V)
			}
		}
		// Sign glow centre must sit on opaque artwork.
		if c.meta.SignGlow != nil {
			sx, sy := int(c.meta.SignGlow.U*float64(b.Dx())), int(c.meta.SignGlow.V*float64(b.Dy()))
			found := false
			for dy := -2; dy <= 2 && !found; dy++ {
				for dx2 := -2; dx2 <= 2; dx2++ {
					x, y := sx+dx2, sy+dy
					if x >= 0 && y >= 0 && x < b.Dx() && y < b.Dy() && c.img.RGBAAt(x, y).A != 0 {
						found = true
						break
					}
				}
			}
			if !found {
				t.Errorf("%s: sign glow anchor not on opaque artwork", key)
			}
		}
	}
}

func TestBuildingQualityVariantSelectionAndAssetKeys(t *testing.T) {
	// Every prototype/city can produce both variants from tile coordinates.
	for _, city := range protoCities() {
		for _, id := range protoIDs() {
			seen := map[int]int{}
			for tx := 0; tx < 32; tx++ {
				for ty := 0; ty < 24; ty++ {
					v := BuildingVariantForTile(id, city, tx, ty)
					if v < 0 || v >= 2 {
						t.Fatalf("%s/%s: variant %d out of range", id, city, v)
					}
					if again := BuildingVariantForTile(id, city, tx, ty); again != v {
						t.Fatalf("variant selection not deterministic")
					}
					seen[v]++
				}
			}
			if seen[0] == 0 || seen[1] == 0 {
				t.Errorf("%s/%s: tile hash never selects both variants (%v)", id, city, seen)
			}
		}
	}
	// Legacy buildings have a single variant.
	if BuildingVariantForTile("smithy", "alderbury", 3, 4) != 0 || BuildingVariantCount("smithy") != 1 {
		t.Error("legacy building should always select variant 0")
	}
	// Asset key mapping contract.
	if got := BuildingAssetKey("alderbury", "cottage", 0); got != "cottage" {
		t.Errorf("alderbury v0 key = %q, want cottage", got)
	}
	if got := BuildingAssetKey("bruges", "cottage", 0); got != "bruges_cottage" {
		t.Errorf("bruges v0 key = %q, want bruges_cottage", got)
	}
	if got := BuildingAssetKey("bruges", "cottage", 1); got != "bruges_cottage_v1" {
		t.Errorf("bruges v1 key = %q, want bruges_cottage_v1", got)
	}
	if got := BuildingAssetKey("alderbury", "cottage", 1); got != "alderbury_cottage_v1" {
		t.Errorf("alderbury v1 key = %q, want alderbury_cottage_v1", got)
	}
	if got := BuildingAssetKey("", "tavern", 0); got != "tavern" {
		t.Errorf("empty city key = %q, want tavern", got)
	}
	// Base metadata carries the Alderbury variant list.
	for _, id := range protoIDs() {
		m, ok := BuildingMetaFor(id)
		if !ok {
			t.Fatalf("missing base meta for %s", id)
		}
		if m.VariantCount() != 2 || len(m.Variants) != 2 {
			t.Errorf("%s base meta Variants len = %d, want 2", id, len(m.Variants))
		}
		// Variant 0 must mirror base anchors.
		v0 := m.Variants[0]
		if math.Abs(v0.DoorAnchorX-m.DoorAnchorX) > 1e-6 || math.Abs(v0.DoorAnchorY-m.DoorAnchorY) > 1e-6 {
			t.Errorf("%s Variants[0] door mismatch", id)
		}
		// BuildingMetaForVariant falls back to base for legacy IDs/cities.
		if _, ok := BuildingMetaForVariant("smithy", "bruges", 1); !ok {
			t.Error("legacy meta lookup should succeed")
		}
		// Empty/unknown city normalizes to alderbury.
		ma, _ := BuildingMetaForVariant(id, "", 1)
		mb, _ := BuildingMetaForVariant(id, "alderbury", 1)
		if len(ma.WindowPoints) != len(mb.WindowPoints) {
			t.Errorf("%s empty city did not normalize to alderbury", id)
		}
	}
}

func TestBuildingQualityStampAtlasCommittedAndUsed(t *testing.T) {
	raw, err := buildingAtlasFS.ReadFile("assets/building_parts/atlas.png")
	if err != nil {
		t.Fatalf("atlas missing: %v", err)
	}
	dec, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("atlas decode: %v", err)
	}
	want := buildStampAtlasRGBA()
	if dec.Bounds() != want.Bounds() {
		t.Fatalf("committed atlas bounds %v != generated %v; run -batlas", dec.Bounds(), want.Bounds())
	}
	b := want.Bounds()
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r1, g1, b1, a1 := dec.At(x, y).RGBA()
			w := want.RGBAAt(x, y)
			if uint8(r1>>8) != w.R || uint8(g1>>8) != w.G || uint8(b1>>8) != w.B || uint8(a1>>8) != w.A {
				t.Fatalf("committed atlas pixel (%d,%d) differs from stamp definitions; run -batlas", x, y)
			}
		}
	}
	// Loader exposes every stamp and they are non-empty.
	sp := loadStampAtlas()
	if len(sp) != len(stampDefs) {
		t.Fatalf("loaded %d stamps, want %d", len(sp), len(stampDefs))
	}
	required := []string{"win_timber", "win_arched", "win_gothic", "win_lancet", "win_round", "win_attic", "win_box", "barrel", "crate", "planter", "lantern", "firewood", "ivy", "rosebush", "haybale", "sign_board", "bell", "sack"}
	for _, name := range required {
		s, ok := sp[name]
		if !ok || s == nil {
			t.Errorf("required stamp %s missing from atlas", name)
			continue
		}
		opaque := 0
		for _, ok := range s.ok {
			if ok {
				opaque++
			}
		}
		if opaque == 0 {
			t.Errorf("stamp %s is empty", name)
		}
	}
}

func TestBuildingQualityOldAPIStillCompilesForLegacyBuildings(t *testing.T) {
	// Legacy renderers must continue working unchanged (old snap/restore palette
	// path for smithy/market/dock_warehouse/watchtower) and not leak state.
	before := RenderBuildingArt("smithy")
	for _, city := range BuildingVariantCities() {
		RenderBuildingArtFor("smithy", city)
	}
	after := RenderBuildingArt("smithy")
	if !bytes.Equal(before.Pix, after.Pix) {
		t.Error("legacy palette leaked after city variant render")
	}
	if bldBrickCourses || bldPointedArches {
		t.Error("legacy variant flags leaked")
	}
	// Prototype renders must not touch the legacy globals either.
	_ = RenderBuildingArtVariant("cottage", "bruges", 1)
	if bldBrickCourses || bldPointedArches {
		t.Error("proto render touched legacy theme globals")
	}
}
