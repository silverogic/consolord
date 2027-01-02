package chairgen

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"
)

func decodeFile(t *testing.T, path string) *image.RGBA {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	out := image.NewRGBA(im.Bounds())
	draw.Draw(out, im.Bounds(), im, image.Point{}, draw.Src)
	return out
}

func testTableSource(t *testing.T) *image.RGBA {
	t.Helper()
	return decodeFile(t, filepath.Join("..", "gfx", "assets", "sprites", "props", "tavern_table.png"))
}

func TestChairAssetsDeterministic(t *testing.T) {
	a, err := ChairAssets()
	if err != nil {
		t.Fatal(err)
	}
	b, err := ChairAssets()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 6 || len(b) != 6 {
		t.Fatalf("expected 6 chair assets, got %d/%d", len(a), len(b))
	}
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Name != ChairAssetNames()[i] {
			t.Fatalf("asset order mismatch at %d: %q vs %q", i, a[i].Name, b[i].Name)
		}
		if a[i].Img.Rect != image.Rect(0, 0, ChairCanvas, ChairCanvas) {
			t.Fatalf("%s bounds %v, want %dx%d", a[i].Name, a[i].Img.Rect, ChairCanvas, ChairCanvas)
		}
		if !bytes.Equal(a[i].Img.Pix, b[i].Img.Pix) {
			t.Fatalf("%s pixels are not deterministic", a[i].Name)
		}
		pa, err := EncodePNG(a[i].Img)
		if err != nil {
			t.Fatal(err)
		}
		pb, err := EncodePNG(b[i].Img)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(pa, pb) {
			t.Fatalf("%s encoded PNG bytes are not deterministic", a[i].Name)
		}
	}
}

func TestChairAssetSanity(t *testing.T) {
	allowed := map[color.RGBA]bool{
		ColInk: true, ColWoodDark: true, ColWoodMid: true, ColWoodLight: true, ColWoodHi: true,
		ColCrimson: true, ColCrimsonDark: true, ColGold: true, ColGoldDark: true,
	}
	assets, err := ChairAssets()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range assets {
		im := a.Img
		if im.Rect != image.Rect(0, 0, ChairCanvas, ChairCanvas) {
			t.Errorf("%s bounds = %v", a.Name, im.Rect)
		}
		for _, pt := range [][2]int{{0, 0}, {ChairCanvas - 1, 0}, {0, ChairCanvas - 1}, {ChairCanvas - 1, ChairCanvas - 1}} {
			if c := im.NRGBAAt(pt[0], pt[1]); c.A != 0 {
				t.Errorf("%s corner %v not transparent: %+v", a.Name, pt, c)
			}
		}
		opaque, minY, maxY, minX, maxX := 0, 999, -1, 999, -1
		for y := 0; y < ChairCanvas; y++ {
			for x := 0; x < ChairCanvas; x++ {
				c := im.NRGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				if c.A != 255 {
					t.Fatalf("%s has semi-transparent pixel (%d,%d) alpha=%d", a.Name, x, y, c.A)
				}
				rgb := color.RGBA{c.R, c.G, c.B, 255}
				if !allowed[rgb] {
					t.Fatalf("%s has off-palette colour %v at (%d,%d)", a.Name, rgb, x, y)
				}
				opaque++
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
		if opaque < 100 {
			t.Errorf("%s is nearly empty (%d opaque px)", a.Name, opaque)
		}
		if maxY < 52 {
			t.Errorf("%s does not reach the baseline/leg zone (maxY=%d)", a.Name, maxY)
		}
		// Both layers must share the same footprint width contract (~24-28 HD px).
		// side_front only carries the front lip/front legs (minimal by design).
		srcW := maxX - minX + 1
		minW := 40
		if a.Name == "tavern_chair_side_front" {
			minW = 8
		}
		if srcW < minW || srcW > 56 {
			t.Errorf("%s content width %d source px out of expected range", a.Name, srcW)
		}
	}
	// The front/back layers must both draw the crimson seat cushion band and the
	// seat surface must sit in the 10-11 HD px budget at TargetH 32.
	for _, name := range []string{"tavern_chair_down_back", "tavern_chair_down_front"} {
		var ok bool
		layer := "back"
		if name == "tavern_chair_down_front" {
			layer = "front"
		}
		im, _ := DrawChair("down", layer)
		minR, maxR := 999, -1
		for y := 0; y < ChairCanvas; y++ {
			for x := 0; x < ChairCanvas; x++ {
				c := im.NRGBAAt(x, y)
				if c.A == 255 && (color.RGBA{c.R, c.G, c.B, 255} == ColCrimson || color.RGBA{c.R, c.G, c.B, 255} == ColCrimsonDark) {
					ok = true
					if y < minR {
						minR = y
					}
					if y > maxR {
						maxR = y
					}
				}
			}
		}
		if !ok {
			t.Fatalf("%s has no crimson cushion pixels", name)
		}
		if minR < 33 || maxR > 43 {
			t.Fatalf("%s cushion rows %d..%d outside expected seat band", name, minR, maxR)
		}
	}
	if center := SeatSurfacePxForCanvas((SeatTopRearRow + SeatTopFrontRow) / 2); center < 9.8 || center > 11.2 {
		t.Fatalf("seat surface %.2f HD px outside 10-11 budget", center)
	}
	if _, err := DrawChair("north", "front"); err == nil {
		t.Fatal("expected error for unknown chair direction")
	}
}

func TestTablePlainDeterministicAndGeometry(t *testing.T) {
	src := testTableSource(t)
	a := DrawTablePlain(src)
	b := DrawTablePlain(src)
	if a.Rect != image.Rect(0, 0, TableCanvasW, TableCanvasH) {
		t.Fatalf("plain table bounds %v, want %dx%d", a.Rect, TableCanvasW, TableCanvasH)
	}
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("plain table generation is not deterministic")
	}
	pa, _ := EncodePNG(a)
	pb, _ := EncodePNG(b)
	if !bytes.Equal(pa, pb) {
		t.Fatal("plain table PNG bytes are not deterministic")
	}
	for _, pt := range [][2]int{{0, 0}, {TableCanvasW - 1, 0}, {0, TableCanvasH - 1}, {TableCanvasW - 1, TableCanvasH - 1}} {
		if c := a.NRGBAAt(pt[0], pt[1]); c.A != 0 {
			t.Errorf("plain table corner %v not transparent: %+v", pt, c)
		}
	}
	minX, minY, maxX, maxY, opaque := 999, 999, -1, -1, 0
	for y := 0; y < TableCanvasH; y++ {
		for x := 0; x < TableCanvasW; x++ {
			c := a.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			if c.A != 255 {
				t.Fatalf("plain table semi-transparent pixel at (%d,%d) alpha=%d", x, y, c.A)
			}
			opaque++
			minX, minY = min(minX, x), min(minY, y)
			maxX, maxY = max(maxX, x), max(maxY, y)
		}
	}
	if opaque < 1000 {
		t.Fatalf("plain table looks empty (%d opaque px)", opaque)
	}
	if w, h := maxX-minX+1, maxY-minY+1; w != 81 || h != 62 {
		t.Fatalf("plain table content bbox = %dx%d, want 81x62 (68x52 HD px at TargetH 56)", w, h)
	}
}
