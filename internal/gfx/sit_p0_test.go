package gfx

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/chairgen"
	"github.com/silverogic/consolord/internal/data"
)

func decodeEmbedded(t *testing.T, path string) *image.RGBA {
	t.Helper()
	raw, err := assetsFS.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	out := image.NewRGBA(im.Bounds())
	draw.Draw(out, im.Bounds(), im, image.Point{}, draw.Src)
	return out
}

func TestChairPaletteMatchesInteriorPalette(t *testing.T) {
	pairs := []struct {
		name string
		got  color.RGBA
		want color.RGBA
	}{
		{"ink", chairgen.ColInk, colIntInk},
		{"woodDark", chairgen.ColWoodDark, colIntWoodDark},
		{"woodMid", chairgen.ColWoodMid, colIntWoodMid},
		{"woodLight", chairgen.ColWoodLight, colIntWoodLight},
		{"woodHi", chairgen.ColWoodHi, colIntWoodHi},
		{"crimson", chairgen.ColCrimson, colIntCrimson},
		{"crimsonDk", chairgen.ColCrimsonDark, colIntCrimsonDk},
		{"gold", chairgen.ColGold, colIntGold},
		{"goldDark", chairgen.ColGoldDark, colIntGoldDark},
	}
	for _, p := range pairs {
		if p.got != p.want {
			t.Errorf("chairgen %s = %v, interior palette = %v", p.name, p.got, p.want)
		}
	}
	if chairgen.ChairCanvas != 56 || chairgen.ChairTargetH != SitP0ChairTargetH || SitP0ChairTargetH != 32 {
		t.Fatalf("chair canvas/TargetH contract drift: %d/%d/%d", chairgen.ChairCanvas, chairgen.ChairTargetH, SitP0ChairTargetH)
	}
}

// TestChairAssetsCommittedMatchGenerator guarantees the committed PNGs under
// assets/sprites/props are byte-reproducible from cmd/chairgen.
func TestChairAssetsCommittedMatchGenerator(t *testing.T) {
	assets, err := chairgen.ChairAssets()
	if err != nil {
		t.Fatal(err)
	}
	if len(assets) != 6 {
		t.Fatalf("expected 6 chair assets, got %d", len(assets))
	}
	for _, a := range assets {
		committed := decodeEmbedded(t, "assets/sprites/props/"+a.Name+".png")
		if committed.Bounds() != image.Rect(0, 0, 56, 56) {
			t.Errorf("%s bounds = %v, want 56x56", a.Name, committed.Bounds())
		}
		if !bytes.Equal(committed.Pix, a.Img.Pix) {
			t.Errorf("%s committed PNG differs from chairgen output; run go run ./cmd/chairgen", a.Name)
		}
	}
}

func TestChairAssetsRegistrationAndAlphaSanity(t *testing.T) {
	registered := map[string]bool{}
	for _, id := range hdPropIDs {
		registered[id] = true
	}
	allowed := map[color.RGBA]bool{
		chairgen.ColInk: true, chairgen.ColWoodDark: true, chairgen.ColWoodMid: true, chairgen.ColWoodLight: true, chairgen.ColWoodHi: true,
		chairgen.ColCrimson: true, chairgen.ColCrimsonDark: true, chairgen.ColGold: true, chairgen.ColGoldDark: true,
	}
	names := chairgen.ChairAssetNames()
	if len(names) != 6 {
		t.Fatalf("expected 6 chair asset names, got %d", len(names))
	}
	for _, name := range names {
		if !registered[name] {
			t.Errorf("%s is not registered in hdPropIDs (assets.go)", name)
		}
		img := decodeEmbedded(t, "assets/sprites/props/"+name+".png")
		if img.Bounds() != image.Rect(0, 0, 56, 56) {
			t.Fatalf("%s bounds = %v", name, img.Bounds())
		}
		if c := img.RGBAAt(0, 0); c.A != 0 {
			t.Errorf("%s top-left corner is not transparent: %v", name, c)
		}
		if c := img.RGBAAt(55, 55); c.A != 0 {
			t.Errorf("%s bottom-right corner is not transparent: %v", name, c)
		}
		opaque := 0
		for y := 0; y < 56; y++ {
			for x := 0; x < 56; x++ {
				c := img.RGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				if c.A != 255 {
					t.Fatalf("%s has semi-transparent pixel at (%d,%d): %v", name, x, y, c)
				}
				opaque++
				rgb := color.RGBA{c.R, c.G, c.B, 255}
				if !allowed[rgb] {
					t.Fatalf("%s has off-palette pixel %v at (%d,%d)", name, rgb, x, y)
				}
			}
		}
		if opaque == 0 {
			t.Errorf("%s is empty; every layer PNG must carry content", name)
		}
	}
}

func TestTablePlainCommittedMatchesGenerator(t *testing.T) {
	src := decodeEmbedded(t, "assets/sprites/props/tavern_table.png")
	gen := chairgen.DrawTablePlain(src)
	committed := decodeEmbedded(t, "assets/sprites/props/tavern_table_plain.png")
	if committed.Bounds() != image.Rect(0, 0, 112, 67) {
		t.Fatalf("tavern_table_plain bounds = %v, want 112x67", committed.Bounds())
	}
	if !bytes.Equal(committed.Pix, gen.Pix) {
		t.Fatal("tavern_table_plain.png differs from chairgen output; run go run ./cmd/chairgen")
	}
	found := false
	for _, id := range hdPropIDs {
		if id == "tavern_table_plain" {
			found = true
		}
	}
	if !found {
		t.Fatal("tavern_table_plain not registered in hdPropIDs")
	}
	// Display numbers: 81x62 source content on the 112x67 canvas drawn at
	// TargetH 56 -> ~68x52 HD px.
	const displayW = 81.0 * chairgen.TablePlainTargetH / chairgen.TableCanvasH
	if displayW < 66 || displayW > 72 {
		t.Fatalf("plain table display width %.1f outside 66-72 px", displayW)
	}
}

func TestChairSeatHeightAndPixels(t *testing.T) {
	// Down-facing front layer: crimson cushion lip rows 38..42 map to ~7.7..10.0 HD px
	// above the baseline and the wooden seat/cushion centre sits in the 10-11 px budget.
	img := decodeEmbedded(t, "assets/sprites/props/tavern_chair_down_front.png")
	minY, maxY := 999, -1
	for y := 0; y < 56; y++ {
		for x := 0; x < 56; x++ {
			c := img.RGBAAt(x, y)
			if c.A != 255 {
				continue
			}
			cr := color.RGBA{c.R, c.G, c.B, 255}
			if cr == chairgen.ColCrimson || cr == chairgen.ColCrimsonDark {
				minY = min(minY, y)
				maxY = max(maxY, y)
			}
		}
	}
	if minY > 38 || maxY < 40 {
		t.Fatalf("down_front cushion rows %d..%d, expected front lip 38..42", minY, maxY)
	}
	centerRow := (chairgen.SeatTopRearRow + chairgen.SeatTopFrontRow) / 2
	px := chairgen.SeatSurfacePxForCanvas(centerRow)
	if px < 10.0 || px > 11.0 {
		t.Fatalf("seat surface centre %.2f HD px outside 10-11 px", px)
	}
	if px != SeatSurfacePxForCanvas(centerRow) {
		t.Fatalf("gfx seat mapping %.2f disagrees with chairgen %.2f", SeatSurfacePxForCanvas(centerRow), px)
	}
}

func opaqueBounds(im *image.NRGBA) (minX, minY, maxX, maxY int) {
	minX, minY, maxX, maxY = 1<<30, 1<<30, -1, -1
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if im.NRGBAAt(x, y).A == 0 {
				continue
			}
			minX, minY = min(minX, x), min(minY, y)
			maxX, maxY = max(maxX, x), max(maxY, y)
		}
	}
	return
}

func TestSitPoseNumericPrototypeAllDirections(t *testing.T) {
	if !isSitFrame("sit") || !isSitFrame("sit_down") || isSitFrame("idle") || isSitFrame("walk1") {
		t.Fatal("isSitFrame prefix matching broken")
	}
	spec := data.AvatarSpec{
		Skin: "light", Face: "calm", HairStyle: "short_cut", HairColor: "brown",
		Headgear: "none", Outfit: "merchant_coat", Weapon: "merchant_dagger",
	}
	for _, dir := range []FacingDir{DirDown, DirUp, DirRight, DirLeft} {
		sitPose := SitP0Pose(dir)
		if sitPose.Frame != "sit" || sitPose.Facing != dir {
			t.Fatalf("SitP0Pose(%v) = %+v", dir, sitPose)
		}
		seated, err := RenderPoseRGBA(spec, sitPose)
		if err != nil {
			t.Fatal(err)
		}
		if seated.Rect != image.Rect(0, 0, 128, 160) {
			t.Fatalf("seated %v bounds %v, want 128x160", dir, seated.Rect)
		}
		again, err := RenderPoseRGBA(spec, sitPose)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(seated.Pix, again.Pix) {
			t.Fatalf("seated %v render is not deterministic", dir)
		}
		standing, err := RenderPoseRGBA(spec, MotionPose{Facing: dir, Frame: "idle"})
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(seated.Pix, standing.Pix) {
			t.Fatalf("seated %v pose identical to standing", dir)
		}
		sx0, sy0, sx1, sy1 := opaqueBounds(seated)
		stx0, sty0, stx1, sty1 := opaqueBounds(standing)
		_ = sx0
		_ = stx0
		_ = sx1
		_ = stx1
		seatedH := sy1 - sy0 + 1
		standingH := sty1 - sty0 + 1
		if seatedH >= standingH {
			t.Errorf("%v seated height %d should be shorter than standing %d", dir, seatedH, standingH)
		}
		if seatedH < standingH*80/100 {
			t.Errorf("%v seated height %d collapsed too far vs standing %d", dir, seatedH, standingH)
		}
		// Feet stay planted at the same sole row as the standing pose.
		if sy1 != sty1 {
			t.Errorf("%v seated sole row %d != standing sole row %d", dir, sy1, sty1)
		}
		// Head lower (hunch + pelvis drop): seated top is below standing top.
		if sy0 <= sty0 {
			t.Errorf("%v seated top row %d should be lower than standing %d", dir, sy0, sty0)
		}
	}
}

func TestSitPoseBaldCharacterVisible(t *testing.T) {
	// Owner QA requirement: always include a bald, headgear-free character so
	// silhouette / face / sitting are validated without hats or hair.
	baldBase := data.AvatarSpec{Skin: "light", Face: "calm", HairStyle: "bald", Headgear: "none"}
	baldRobe := data.AvatarSpec{Skin: "tan", Face: "calm", HairStyle: "bald", Headgear: "none", Outfit: "mage_robe"}
	for _, spec := range []data.AvatarSpec{baldBase, baldRobe} {
		for _, dir := range []FacingDir{DirDown, DirUp, DirRight, DirLeft} {
			seated, err := RenderPoseRGBA(spec, SitP0Pose(dir))
			if err != nil {
				t.Fatal(err)
			}
			_, sy0, _, sy1 := opaqueBounds(seated)
			if sy0 >= sy1 {
				t.Fatalf("bald %v/%v rendered empty", spec.Skin, dir)
			}
			if dir == DirDown {
				// The bald head must show bare skin in the upper head region with
				// no hair/hat covering the face (top of canvas before the torso).
				skinCount := 0
				for y := 0; y < 70 && y < seated.Bounds().Dy(); y++ {
					for x := 0; x < seated.Bounds().Dx(); x++ {
						c := seated.NRGBAAt(x, y)
						if c.A != 255 {
							continue
						}
						if c.R >= 150 && c.G >= 90 && c.B >= 60 && c.R > c.G && c.G > c.B {
							skinCount++
						}
					}
				}
				if skinCount < 200 {
					t.Fatalf("bald %s seated down has too few bare-head skin pixels (%d)", spec.Skin, skinCount)
				}
			}
		}
	}
	if !strings.Contains(SitP0Numbers(), "sitHunch=4") {
		t.Fatalf("SitP0Numbers() missing tuned values: %s", SitP0Numbers())
	}
}
