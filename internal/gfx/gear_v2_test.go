package gfx

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/ui"
)

func gearLayerForTest(t *testing.T, id string, body string, dir FacingDir) *image.NRGBA {
	t.Helper()
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatal(err)
	}
	rec, ok := book.ByID[id]
	if !ok {
		t.Fatalf("missing recipe %q", id)
	}
	return RenderGearLayerCPU(rec, MotionPose{Action: MotionIdle, Facing: dir, ScaleY: 1}, GetSpecForBodyType(body))
}

func opaqueColors(im *image.NRGBA) map[color.NRGBA]int {
	out := map[color.NRGBA]int{}
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := im.NRGBAAt(x, y)
			if c.A > 0 {
				out[c]++
			}
		}
	}
	return out
}

// TestGearMaterialTextureSignatures verifies that every material recipe renders
// layered tones (cloth 3+ stops, metal specular glint) and that textured
// surfaces show logical-cell micro variation.
func TestGearMaterialTextureSignatures(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range book.Recipes {
		if r.Material.Kind == "" || r.Material.Kind == "none" {
			t.Errorf("%s missing material.kind", r.ID)
			continue
		}
		im := gearLayerForTest(t, r.ID, "balanced", DirDown)
		colors := opaqueColors(im)
		if len(colors) > 32 {
			t.Errorf("%s uses %d unique colors (>32 P1 budget)", r.ID, len(colors))
		}
		primary := gearRampForRecipe(r.PrimaryToken, r.PrimaryRamp, r.Material.Kind)
		rampHits := 0
		for _, c := range []color.NRGBA{primary.deep, primary.shadow, primary.mid, primary.highlight} {
			if colors[c] > 0 {
				rampHits++
			}
		}
		minHits := 2
		kind := r.Material.Kind
		metal := kind == "steel" || kind == "iron" || kind == "brass" || kind == "gold" || kind == "chain"
		if metal {
			if primary.hasSpec && colors[primary.specular] == 0 {
				t.Errorf("%s metal material %s has no specular glint pixels", r.ID, kind)
			}
		}
		if rampHits < minHits {
			t.Errorf("%s primary material %s uses only %d/4 tones (colors=%d)", r.ID, kind, rampHits, len(colors))
		}
		// Overall layer must keep a layered 4+ tone spread (excluding outline ink).
		nonInk := 0
		ink := ui.OutlineNRGBA(ui.OutlineCharacter)
		for c := range colors {
			if c != ink {
				nonInk++
			}
		}
		if nonInk < 4 {
			t.Errorf("%s layer has only %d non-outline colors (want >=4 layered tones)", r.ID, nonInk)
		}
		// Interior micro-texture variation: count cells whose color differs from
		// the next cell at the same logical row (2px logical cells).
		interior, varied := 0, 0
		b := im.Bounds()
		w, h := b.Dx(), b.Dy()
		for y := b.Min.Y + 4; y < b.Max.Y-4; y += 2 {
			for x := b.Min.X + 4; x < b.Max.X-6; x += 2 {
				c0 := im.NRGBAAt(x, y)
				if c0.A == 0 {
					continue
				}
				left := im.NRGBAAt(x-2, y)
				right := im.NRGBAAt(x+2, y)
				up := im.NRGBAAt(x, y-2)
				down := im.NRGBAAt(x, y+2)
				if left.A == 0 || right.A == 0 || up.A == 0 || down.A == 0 {
					continue
				}
				interior++
				if c0 != right || c0 != down || left != right || up != down {
					varied++
				}
			}
		}
		if interior == 0 {
			t.Errorf("%s has no interior pixels", r.ID)
			continue
		}
		ratio := float64(varied) / float64(interior)
		minRatio := 0.12
		if metal {
			minRatio = 0.05
		}
		if ratio < minRatio {
			t.Errorf("%s interior texture variation %.3f < %.3f (kind=%s weave=%s)", r.ID, ratio, minRatio, kind, r.Material.Weave)
		}
		if w != 128 || h != 160 {
			t.Errorf("%s bounds %v, want 128x160", r.ID, im.Bounds())
		}
	}
}

func TestGearDirectionsDistinct(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range book.Recipes {
		down := gearLayerForTest(t, r.ID, "balanced", DirDown)
		up := gearLayerForTest(t, r.ID, "balanced", DirUp)
		right := gearLayerForTest(t, r.ID, "balanced", DirRight)
		diffDownUp := pixelDiffPct(down, up)
		if (r.Slot == "top" || r.Slot == "full_body") && diffDownUp < 20.0 && (r.BackDetail == "" || r.BackDetail == "none") {
			t.Errorf("%s down/up diff %.1f%% < 20%% without back_detail", r.ID, diffDownUp)
		}
		if r.Slot == "top" || r.Slot == "full_body" {
			if diffDownUp < 18.0 {
				t.Errorf("%s down/up diff %.1f%% too similar", r.ID, diffDownUp)
			}
		}
		if pixelDiffPct(down, right) < 10.0 {
			t.Errorf("%s down/right diff too low", r.ID)
		}
	}
}

func TestGearFitsAllBodyTypes(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range book.Recipes {
		seenOpaque := map[string]int{}
		for _, body := range AllBodyTypes {
			for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
				im := gearLayerForTest(t, r.ID, body, dir)
				if im.Bounds() != image.Rect(0, 0, 128, 160) {
					t.Fatalf("%s/%s/%v bounds = %v", r.ID, body, dir, im.Bounds())
				}
				m := measureGearImage(im)
				if m.SemiAlphaPixels != 0 {
					t.Errorf("%s/%s/%v semi-alpha pixels=%d", r.ID, body, dir, m.SemiAlphaPixels)
				}
				if m.OpaquePixels < 20 {
					t.Errorf("%s/%s/%v too sparse: %d px", r.ID, body, dir, m.OpaquePixels)
				}
				if m.BBoxMinX <= 0 || m.BBoxMinY <= 0 || m.BBoxMaxX >= 127 || m.BBoxMaxY >= 159 {
					t.Errorf("%s/%s/%v touches canvas edge: bbox [%d,%d..%d,%d]",
						r.ID, body, dir, m.BBoxMinX, m.BBoxMinY, m.BBoxMaxX, m.BBoxMaxY)
				}
				if dir == DirDown {
					seenOpaque[body] = m.OpaquePixels
				}
			}
		}
		// Broad bodies must cover more pixels than compact ones for every garment.
		if seenOpaque["broad"] <= seenOpaque["compact"] {
			t.Errorf("%s fit invariant: broad opaque=%d should exceed compact=%d", r.ID, seenOpaque["broad"], seenOpaque["compact"])
		}
	}
}

func TestGearSocketAnchors(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range AllBodyTypes {
		spec := GetSpecForBodyType(body)
		for _, id := range []string{"knight_boots", "archer_boots", "commoner_boots", "bishop_boots"} {
			rec := book.ByID[id]
			for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
				im := RenderGearLayerCPU(rec, MotionPose{Action: MotionIdle, Facing: dir, ScaleY: 1}, spec)
				m := measureGearImage(im)
				if math.Abs(float64(m.FootY-spec.Sockets.FootY)) > 1 {
					t.Errorf("%s/%s/%v footY=%d want Sockets.FootY=%d ±1", id, body, dir, m.FootY, spec.Sockets.FootY)
				}
			}
		}
		for _, id := range []string{"crimson_cloak", "green_cloak", "blue_cloak"} {
			rec := book.ByID[id]
			im := RenderGearLayerCPU(rec, MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, spec)
			m := measureGearImage(im)
			// Cape clasp/collar anchors around Sockets.CapeNeckY.
			if math.Abs(float64(m.BBoxMinY-spec.Sockets.CapeNeckY)) > 6 {
				t.Errorf("%s/%s cape topY=%d drifts from CapeNeckY=%d", id, body, m.BBoxMinY, spec.Sockets.CapeNeckY)
			}
		}
	}
}

func TestGearProceduralPaletteAndFringe(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range book.Recipes {
		allowed := allowedGearColors(r)
		for _, body := range []string{"balanced", "broad"} {
			for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
				im := gearLayerForTest(t, r.ID, body, dir)
				b := im.Bounds()
				for y := b.Min.Y; y < b.Max.Y; y++ {
					for x := b.Min.X; x < b.Max.X; x++ {
						c := im.NRGBAAt(x, y)
						if c.A == 0 {
							continue
						}
						if c.A != 255 {
							t.Fatalf("%s/%s/%v semi alpha pixel", r.ID, body, dir)
						}
						if ui.IsPureBlack(ui.RGB(uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B))) {
							t.Fatalf("%s/%s/%v pure black pixel", r.ID, body, dir)
						}
						if !allowed[c] {
							t.Fatalf("%s/%s/%v off-palette color %+v", r.ID, body, dir, c)
						}
						if isOuterPaleFringe(im, x, y) {
							t.Fatalf("%s/%s/%v outer pale fringe at (%d,%d)", r.ID, body, dir, x, y)
						}
					}
				}
				// Every material layer ends with a 1-logical-cell ColSpriteInk outline.
				ink := ui.OutlineNRGBA(ui.OutlineCharacter)
				foundInk := false
				for y := b.Min.Y; y < b.Max.Y && !foundInk; y++ {
					for x := b.Min.X; x < b.Max.X; x++ {
						if im.NRGBAAt(x, y) == ink {
							foundInk = true
							break
						}
					}
				}
				if !foundInk {
					t.Errorf("%s/%s/%v missing ColSpriteInk outline", r.ID, body, dir)
				}
			}
		}
	}
}

func TestGearAllMaterialWeaveKindsRenderable(t *testing.T) {
	cases := []struct {
		kind   string
		weave  string
		token  string
		accent string
	}{
		{"cloth", "plain", "cloth_linen", "cloth_cream"},
		{"cloth", "twill", "cloth_forest", "leather_dark"},
		{"cloth", "herringbone", "cloth_merchant", "cloth_taupe"},
		{"cloth", "quilted", "cloth_brown", "cloth_cream"},
		{"leather", "", "leather_smith", "cloth_cream"},
		{"chain", "", "chain", "city_winchester"},
		{"steel", "", "steel_plate", "cloth_royal_blue"},
		{"iron", "", "iron", "cloth_captain"},
		{"brass", "", "brass", "cloth_crimson"},
		{"gold", "", "gold", "cloth_ivory"},
		{"ivory", "", "cloth_ivory", "cloth_crimson"},
		{"wood", "", "wood", "cloth_earth"},
	}
	for _, tc := range cases {
		r := data.GearRecipe{
			ID: "synthetic_" + tc.kind + "_" + tc.weave, Slot: "top", Version: 2,
			Thickness: 1.15, Collar: "round", Sleeve: "full", Hem: "tunic", Belt: true,
			PrimaryToken: tc.token, TrimToken: "brass", AccentToken: tc.accent,
			Material:  data.MaterialSpec{Kind: tc.kind, Weave: tc.weave, Grain: 0.5, Sheen: 0.7, Links: 2},
			Pattern:   data.PatternSpec{Kind: "trim_bands", Token: "brass", Scale: 2, Bands: []float64{0.18, 0.86}, Width: 1},
			Folds:     data.FoldSpec{Kind: "drape", Count: 2, Strength: 0.4, Anchor: "waist"},
			Wear:      data.WearSpec{Kind: "stained", Amount: 0.2},
			Trims:     data.TrimSpec{Collar: true, Cuffs: true, Hem: true, Belt: true, Buckle: true, Buttons: true, Rivets: true, Lacing: true, Pockets: true},
			Emblem:    "star", BackDetail: "lacing",
		}
		im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, BaseCharacterSpec())
		m := measureGearImage(im)
		if m.OpaquePixels == 0 || m.SemiAlphaPixels != 0 {
			t.Errorf("%s/%s empty or semi-alpha: %+v", tc.kind, tc.weave, m)
		}
		issues := checkGearLayerQA(r, im, m)
		for _, is := range issues {
			if is.Severity == "fail" {
				t.Errorf("%s/%s QA failed: %+v", tc.kind, tc.weave, is)
			}
		}
	}
}

func TestGearAllPatternTrimEmblemKindsRenderable(t *testing.T) {
	base := data.GearRecipe{
		ID: "pattern_test", Slot: "full_body", Version: 2,
		Thickness: 1.25, Collar: "high", Sleeve: "full", Hem: "robe", Belt: true,
		PrimaryToken: "cloth_ivory", TrimToken: "brass", AccentToken: "cloth_crimson",
		Material: data.MaterialSpec{Kind: "cloth", Weave: "plain"},
		Folds:    data.FoldSpec{Kind: "pleat", Count: 3, Strength: 0.4, Anchor: "shoulders"},
		Trims:    data.TrimSpec{Collar: true, Cuffs: true, Hem: true, Belt: true, Buckle: true, Rivets: true, Buttons: true, Lacing: true, Bib: true, Straps: true, Stole: true, Pockets: true},
	}
	for _, kind := range []string{"none", "stripe", "checker", "trim_bands", "embroidery", "rivets", "chainmail", "lacing", "bib", "straps", "stole"} {
		r := base
		r.Pattern = data.PatternSpec{Kind: kind, Token: "brass", Scale: 2, Bands: []float64{0.16, 0.88}, Repeat: 4, Width: 2}
		im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, BaseCharacterSpec())
		if measureGearImage(im).OpaquePixels == 0 {
			t.Errorf("pattern %s rendered empty", kind)
		}
		for _, is := range checkGearLayerQA(r, im, measureGearImage(im)) {
			if is.Severity == "fail" {
				t.Errorf("pattern %s QA failed: %+v", kind, is)
			}
		}
	}
	for _, kind := range []string{"drape", "pleat", "horizontal_creases", "none"} {
		r := base
		r.Folds.Kind = kind
		im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, BaseCharacterSpec())
		if measureGearImage(im).OpaquePixels == 0 {
			t.Errorf("fold %s rendered empty", kind)
		}
	}
	for _, emblem := range []string{"lion", "cross", "anchor", "sheaf", "star", "book", "none"} {
		r := base
		r.Emblem = emblem
		for _, dir := range []FacingDir{DirDown, DirUp} {
			im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: dir, ScaleY: 1}, BaseCharacterSpec())
			for _, is := range checkGearLayerQA(r, im, measureGearImage(im)) {
				if is.Severity == "fail" {
					t.Errorf("emblem %s/%v QA failed: %+v", emblem, dir, is)
				}
			}
		}
	}
	for _, wear := range []string{"none", "faded", "patched", "stained", "frayed"} {
		r := base
		r.Wear = data.WearSpec{Kind: wear, Amount: 0.4}
		im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}, BaseCharacterSpec())
		for _, is := range checkGearLayerQA(r, im, measureGearImage(im)) {
			if is.Severity == "fail" {
				t.Errorf("wear %s QA failed: %+v", wear, is)
			}
		}
	}
	for _, back := range []string{"lacing", "tabard", "split", "cape"} {
		r := base
		r.BackDetail = back
		im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: DirUp, ScaleY: 1}, BaseCharacterSpec())
		for _, is := range checkGearLayerQA(r, im, measureGearImage(im)) {
			if is.Severity == "fail" {
				t.Errorf("back_detail %s QA failed: %+v", back, is)
			}
		}
	}
}

func TestGearSilhouetteReadability72px(t *testing.T) {
	outfits := []string{"knight_plate", "archer_tunic", "merchant_coat", "mage_robe", "tavern_overalls", "bishop_robe", "smith_apron"}
	for _, outfit := range outfits {
		base := data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "bald", Head: "bald", Headgear: "none", Beard: "none", Face: "calm"}
		equipped := base
		equipped.Outfit = outfit
		pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}
		imBase, err := RenderAvatarCPU(base, pose, 2)
		if err != nil {
			t.Fatal(err)
		}
		imEq, err := RenderAvatarCPU(equipped, pose, 2)
		if err != nil {
			t.Fatal(err)
		}
		smallBase := scaleNRGBANearest(imBase, 58, 72)
		smallEq := scaleNRGBANearest(imEq, 58, 72)
		union, diff := 0, 0
		seen := map[color.NRGBA]bool{}
		for y := 0; y < 72; y++ {
			for x := 0; x < 58; x++ {
				cBase := smallBase.NRGBAAt(x, y)
				cEq := smallEq.NRGBAAt(x, y)
				a := cBase.A > 0
				b := cEq.A > 0
				if a || b {
					union++
				}
				if a != b {
					diff++
				}
				if cEq.A > 0 {
					seen[cEq] = true
				}
			}
		}
		if union == 0 || float64(diff)/float64(union) < 0.02 {
			t.Errorf("%s 72px silhouette diff %.2f (union=%d) too low", outfit, float64(diff)/float64(union), union)
		}
		// 72px readability: garment must visibly change the character's pixels
		// and retain several distinct tones/materials at explore scale.
		changed := 0
		for y := 0; y < 72; y++ {
			for x := 0; x < 58; x++ {
				if smallBase.NRGBAAt(x, y) != smallEq.NRGBAAt(x, y) {
					changed++
				}
			}
		}
		if union == 0 || float64(changed)/float64(union) < 0.25 {
			t.Errorf("%s 72px outfit readability %.2f (changed=%d union=%d) < 25%%", outfit, float64(changed)/float64(union), changed, union)
		}
		if len(seen) < 6 {
			t.Errorf("%s 72px detail has only %d distinct colors (want >=6)", outfit, len(seen))
		}
		// 400px detail check: scale 5 render must be 320x400 and carry layered colors.
		detail, err := RenderAvatarCPU(equipped, pose, 5)
		if err != nil {
			t.Fatal(err)
		}
		if detail.Bounds() != image.Rect(0, 0, 320, 400) {
			t.Errorf("%s detail bounds = %v, want 320x400", outfit, detail.Bounds())
		}
		if len(opaqueColors(detail)) < 24 {
			t.Errorf("%s 400px detail carries only %d colors", outfit, len(opaqueColors(detail)))
		}
	}
}
