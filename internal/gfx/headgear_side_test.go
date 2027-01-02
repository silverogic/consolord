package gfx

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"testing"
)

func decodeSidePNG(t *testing.T, id string) image.Image {
	t.Helper()
	p := fmt.Sprintf("assets/sprites/paperdoll/head/%s_side.png", id)
	raw, err := assetsFS.ReadFile(p)
	if err != nil || len(raw) == 0 {
		t.Fatalf("missing embedded headgear profile sprite %s: %v", p, err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode %s: %v", p, err)
	}
	return im
}

func sidePNGBounds(im image.Image) (minX, minY, maxX, maxY, opaque int) {
	b := im.Bounds()
	minX, minY, maxX, maxY = b.Max.X, b.Max.Y, -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := im.At(x, y).RGBA(); a == 0 {
				continue
			}
			opaque++
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	return
}

func TestHeadgearSideAssetsEmbedded(t *testing.T) {
	want := []string{"iron_helm", "ranger_hood", "wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap"}
	got := SideHeadgearIDs()
	if len(got) != len(want) {
		t.Fatalf("SideHeadgearIDs() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SideHeadgearIDs()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	for _, id := range want {
		im := decodeSidePNG(t, id)
		if im.Bounds() != image.Rect(0, 0, PaperDollW, PaperDollH) {
			t.Errorf("%s_side.png bounds = %v, want %dx%d", id, im.Bounds(), PaperDollW, PaperDollH)
		}
		minX, minY, maxX, maxY, opaque := sidePNGBounds(im)
		if opaque < 800 {
			t.Errorf("%s_side.png has only %d opaque pixels, want a non-trivial profile sprite", id, opaque)
		}
		if maxX < minX || maxX-minX < 30 || maxY-minY < 20 {
			t.Errorf("%s_side.png silhouette %dx%d is too small to be headgear", id, maxX-minX+1, maxY-minY+1)
		}
		if minX < 0 || minY < 0 || maxX >= PaperDollW || maxY >= PaperDollH {
			t.Errorf("%s_side.png silhouette %d..%d,%d..%d exceeds %dx%d canvas", id, minX, maxX, minY, maxY, PaperDollW, PaperDollH)
		}
		// Sprite must sit in the upper head region of the 128x160 canvas,
		// leaving the torso area transparent (it is a head layer).
		if maxY > 100 {
			t.Errorf("%s_side.png extends to y=%d, want head-layer art above y=100", id, maxY)
		}
	}
}

func TestHeadgearSideDirectionResolution(t *testing.T) {
	base := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	up := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	side := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	m := map[string]*image.NRGBA{
		"wizard_hat":      base,
		"wizard_hat_up":   up,
		"wizard_hat_side": side,
	}
	for _, dir := range []FacingDir{DirRight, DirLeft} {
		if got := resolveHeadDirectionalCPU(m, "wizard_hat", dir); got != side {
			t.Errorf("CPU resolveHeadDirectional(wizard_hat, %v) did not return _side sprite", dir)
		}
		if key, ok := headDirectionalSideKey("wizard_hat", dir); !ok || key != "wizard_hat_side" {
			t.Errorf("headDirectionalSideKey(wizard_hat, %v) = %q,%v want wizard_hat_side,true", dir, key, ok)
		}
	}
	if got := resolveHeadDirectionalCPU(m, "wizard_hat", DirDown); got != base {
		t.Errorf("CPU resolveHeadDirectional(wizard_hat, DirDown) did not return base sprite")
	}
	if got := resolveHeadDirectionalCPU(m, "wizard_hat", DirUp); got != up {
		t.Errorf("CPU resolveHeadDirectional(wizard_hat, DirUp) did not return _up sprite")
	}
	if key, ok := headDirectionalSideKey("wizard_hat", DirDown); ok {
		t.Errorf("headDirectionalSideKey(wizard_hat, DirDown) = %q,true want no side key", key)
	}
	if key, ok := headDirectionalSideKey("wizard_hat", DirUp); ok {
		t.Errorf("headDirectionalSideKey(wizard_hat, DirUp) = %q,true want no side key", key)
	}

	// Missing _side sprite must fall back to the base sprite for side facings.
	noSide := map[string]*image.NRGBA{"long_wave": base}
	for _, dir := range []FacingDir{DirRight, DirLeft} {
		if got := resolveHeadDirectionalCPU(noSide, "long_wave", dir); got != base {
			t.Errorf("CPU resolveHeadDirectional(long_wave, %v) did not fall back to base sprite", dir)
		}
	}
}

// TestHeadgearSideSilhouettesAreTrueProfiles guards against regressing to a
// horizontally squashed front sprite. A squashed front asset stays centred and
// stops around the face; genuine profile art projects forward past x=100 for
// brimmed hats and sweeps behind the skull for hood/helm.
func TestHeadgearSideSilhouettesAreTrueProfiles(t *testing.T) {
	// Old squash-only bounds after FittingOffsetsFor side compression:
	// wizard/straw/tricorn/scholar right edge <= ~94, hood left edge >= ~40,
	// helm left edge >= ~35. Genuine profile assets exceed those comfortably.
	brimmed := []string{"wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap"}
	for _, id := range brimmed {
		_, _, maxX, _, _ := sidePNGBounds(decodeSidePNG(t, id))
		if maxX < 102 {
			t.Errorf("%s_side.png forward silhouette ends at x=%d, want >=102 (forward-projecting profile brim)", id, maxX)
		}
	}
	if minX, _, _, _, _ := sidePNGBounds(decodeSidePNG(t, "ranger_hood")); minX > 30 {
		t.Errorf("ranger_hood_side.png starts at x=%d, want <=30 (draped back of hood in profile)", minX)
	}
	helmMin, _, helmMax, _, _ := sidePNGBounds(decodeSidePNG(t, "iron_helm"))
	if helmMin > 20 || helmMax < 96 {
		t.Errorf("iron_helm_side.png x-range %d..%d, want <=20..>=96 (plume behind, visor forward)", helmMin, helmMax)
	}
	for _, id := range []string{"wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap"} {
		base := decodeHeadBaseForTest(t, id)
		side := decodeSidePNG(t, id)
		if bytes.Equal(pngBytesForTest(t, base), pngBytesForTest(t, side)) {
			t.Errorf("%s_side.png is identical to front sprite", id)
		}
	}
}

func decodeHeadBaseForTest(t *testing.T, id string) image.Image {
	t.Helper()
	p := fmt.Sprintf("assets/sprites/paperdoll/head/%s.png", id)
	raw, err := assetsFS.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode %s: %v", p, err)
	}
	return im
}

func pngBytesForTest(t *testing.T, im image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
