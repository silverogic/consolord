package gfx

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/png"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
)

func TestChapelBishopActorExistsOnDais(t *testing.T) {
	tm := interiorTestMap(game.ChapelInteriorRows())
	if tm.Tiles[4][14] != 'B' {
		t.Fatalf("chapel map missing bishop marker B at (14,4): %q", tm.Tiles[4][14])
	}
	place, ok := ChapelBishopAt(tm)
	if !ok {
		t.Fatal("ChapelBishopAt did not find the bishop marker")
	}
	if place.TileX != 14 || place.TileY != 4 {
		t.Fatalf("bishop placement = (%d,%d), want (14,4)", place.TileX, place.TileY)
	}
	if place.ElevationPx != data.ChapelBishopElevationPx || data.ChapelBishopElevationPx != 12 {
		t.Fatalf("bishop elevation = %d, want 12", place.ElevationPx)
	}
	if place.FootX != 14*HDTilePx+16 || place.GroundY != 4*HDTilePx+30-12 {
		t.Fatalf("bishop HD placement = (%v,%v), want (464,146)", place.FootX, place.GroundY)
	}
	if _, ok := ChapelBishopAt(interiorTestMap(game.TavernInteriorRows())); ok {
		t.Fatal("tavern map should not have a chapel bishop placement")
	}

	// Shared P0 bishop preset resolution (not a duplicated avatar spec).
	spec := data.ChapelBishopSpec()
	if spec.Preset != "bishop" || spec.RoleKey != "bishop" || spec.Zone != "chapel" {
		t.Fatalf("unexpected bishop spec identity: %+v", spec)
	}
	if spec.Placement.ElevationPx != data.ChapelBishopElevationPx || spec.Facing != "down" || spec.PortraitID != "npc_bishop" {
		t.Fatalf("unexpected bishop placement/facing/portrait: %+v", spec)
	}
	resolved, err := data.ResolveChapelBishop()
	if err != nil {
		t.Fatalf("ResolveChapelBishop: %v", err)
	}
	av := ChapelBishopAvatar()
	if av != resolved.Avatar {
		t.Fatalf("ChapelBishopAvatar drifted from resolver: %+v vs %+v", av, resolved.Avatar)
	}
	if av.BodyType != "tall" || av.Skin != "light" || av.HairColor != "silver" || av.BeardColor != "silver" ||
		av.Outfit != "bishop_robe" || av.Headgear != "bishop_mitre" || av.Expression != "calm" {
		t.Fatalf("unexpected bishop avatar: %+v", av)
	}

	// Actor renders non-empty in the expected white robe + gold stole + white mitre colors.
	still := ChapelBishopStillRGBA(DirDown)
	if still == nil || still.Bounds() != image.Rect(0, 0, 128, 160) {
		t.Fatalf("bishop still bounds = %v, want 128x160", still.Bounds())
	}
	im, err := RenderAvatarCPU(av, ChapelBishopPose(0), 1)
	if err != nil {
		t.Fatalf("RenderAvatarCPU bishop: %v", err)
	}
	if im.Bounds() != image.Rect(0, 0, 128, 160) {
		t.Fatalf("bishop CPU bounds = %v, want 128x160", im.Bounds())
	}
	if n := countOpaque(im); n < 1800 {
		t.Fatalf("bishop sprite too sparse: %d opaque pixels", n)
	}
	ivory := color.NRGBA{R: 0xE6, G: 0xE1, B: 0xD6, A: 0xFF}
	gold := color.NRGBA{R: 0xD4, G: 0xA0, B: 0x42, A: 0xFF}
	if !hasColorNear(im, ivory, 24) {
		t.Error("bishop sprite missing white/ivory robe & mitre pixels")
	}
	if !hasColorNear(im, gold, 26) {
		t.Error("bishop sprite missing gold stole/trim pixels")
	}
	// Mitre crown must rise above the head/eyes region.
	topY := 160
	for y := 0; y < 160; y++ {
		for x := 0; x < 128; x++ {
			if im.NRGBAAt(x, y).A > 0 {
				if y < topY {
					topY = y
				}
			}
		}
	}
	if topY >= 40 {
		t.Fatalf("bishop mitre top y=%d, expected tall mitre crown above y<40", topY)
	}
}

func TestChapelBishopPoseFacesDownIdleBreathing(t *testing.T) {
	for tick := 0; tick < 240; tick += 7 {
		p := ChapelBishopPose(tick)
		if p.Facing != DirDown || p.FacingLeft || p.Frame != "idle" || p.Action != MotionIdle {
			t.Fatalf("tick %d: bishop pose must be idle DirDown, got %+v", tick, p)
		}
		if p.ScaleY < 0.98 || p.ScaleY > 1.02 {
			t.Fatalf("tick %d: idle breathing ScaleY out of range: %v", tick, p.ScaleY)
		}
	}
	av := ChapelBishopAvatar()
	rest, err := RenderAvatarCPU(av, ChapelBishopPose(5), 1)
	if err != nil {
		t.Fatalf("render rest pose: %v", err)
	}
	inhale, err := RenderAvatarCPU(av, ChapelBishopPose(40), 1)
	if err != nil {
		t.Fatalf("render inhale pose: %v", err)
	}
	if bytes.Equal(rest.Pix, inhale.Pix) {
		t.Fatal("bishop idle should show subtle 1px breathing motion")
	}
	// Periodic blink phase exists within the idle loop.
	blink := false
	for tick := 0; tick < 200; tick++ {
		if ChapelBishopPose(tick).Rig.Blink {
			blink = true
			break
		}
	}
	if !blink {
		t.Fatal("bishop idle loop never blinks")
	}
}

func TestChapelBishopBaldVariantVisible(t *testing.T) {
	bald := ChapelBishopBaldAvatar()
	if bald.HairStyle != "bald" || bald.Headgear != "none" || bald.Beard != "none" || bald.Head != "bald" {
		t.Fatalf("bald bishop cut not hair/headgear/beard free: %+v", bald)
	}
	withHead, err := RenderAvatarCPU(ChapelBishopAvatar(), ChapelBishopPose(0), 1)
	if err != nil {
		t.Fatalf("render mitred bishop: %v", err)
	}
	imBald, err := RenderAvatarCPU(bald, ChapelBishopPose(0), 1)
	if err != nil {
		t.Fatalf("render bald bishop: %v", err)
	}
	if imBald.Bounds() != image.Rect(0, 0, 128, 160) {
		t.Fatalf("bald bishop bounds = %v, want 128x160", imBald.Bounds())
	}
	if n := countOpaque(imBald); n < 1800 {
		t.Fatalf("bald bishop too sparse: %d opaque pixels", n)
	}
	if bytes.Equal(imBald.Pix, withHead.Pix) {
		t.Fatal("bald bishop cut identical to mitred bishop; head silhouette/face not exposed")
	}
	ivory := color.NRGBA{R: 0xE6, G: 0xE1, B: 0xD6, A: 0xFF}
	if !hasColorNear(imBald, ivory, 24) {
		t.Error("bald bishop missing white robe pixels")
	}
}

func TestChapelBishopPulpitPlayerLayerOrder(t *testing.T) {
	tm := interiorTestMap(game.ChapelInteriorRows())
	place, ok := ChapelBishopAt(tm)
	if !ok {
		t.Fatal("missing bishop")
	}
	pulpit, ok := findProp(InteriorProps(tm, game.ZoneChapel), "chapel_pulpit")
	if !ok {
		t.Fatal("missing chapel_pulpit prop")
	}
	behindBishop := float64(3*HDTilePx + 30) // player walking in the apse behind bishop
	onSteps := float64(6*HDTilePx + 30)      // player in front of pulpit on the steps
	frontApproach := float64(8*HDTilePx + 30) // player on the nave runner in front
	if !(behindBishop < place.GroundY && place.GroundY < pulpit.FootY &&
		pulpit.FootY < onSteps && onSteps < frontApproach) {
		t.Fatalf("chapel Y-sort order broken: playerBehind=%v bishop=%v pulpit=%v steps=%v front=%v",
			behindBishop, place.GroundY, pulpit.FootY, onSteps, frontApproach)
	}

	// Pixel-level proof: composite bishop and pulpit in Y-sort order. The pulpit
	// must overlap the bishop's lower body while the upper body stays visible
	// above the pulpit rim.
	bishop := scaleRGBA_NN(ChapelBishopStillRGBA(DirDown), ChapelBishopTargetH)
	raw, err := assetsFS.ReadFile("assets/sprites/props/chapel_pulpit.png")
	if err != nil {
		t.Fatalf("read pulpit asset: %v", err)
	}
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode pulpit asset: %v", err)
	}
	pulpitSrc := image.NewRGBA(decoded.Bounds())
	draw.Draw(pulpitSrc, pulpitSrc.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	pulpitSprite := scaleRGBA_NN(pulpitSrc, pulpit.TargetH)

	canvasRect := image.Rect(400, 40, 528, 220)
	bishopOnly := image.NewRGBA(canvasRect)
	composite := image.NewRGBA(canvasRect)
	blitAt := func(dst *image.RGBA, sp *image.RGBA, footX, footY float64) {
		x0 := int(footX - float64(sp.Bounds().Dx())/2 + 0.5)
		y0 := int(footY - float64(sp.Bounds().Dy()) + 0.5)
		draw.Draw(dst, image.Rect(x0, y0, x0+sp.Bounds().Dx(), y0+sp.Bounds().Dy()), sp, image.Point{}, draw.Over)
	}
	blitAt(bishopOnly, bishop, place.FootX, place.GroundY)
	blitAt(composite, bishop, place.FootX, place.GroundY)
	blitAt(composite, pulpitSprite, pulpit.FootX, pulpit.FootY)

	pulpitTop := int(pulpit.FootY - pulpit.TargetH)
	bishopFoot := int(place.GroundY)
	upperVisible, overlapOccluded := 0, 0
	for y := canvasRect.Min.Y; y < canvasRect.Max.Y; y++ {
		for x := canvasRect.Min.X; x < canvasRect.Max.X; x++ {
			bo := bishopOnly.RGBAAt(x, y)
			co := composite.RGBAAt(x, y)
			if bo.A == 0 {
				continue
			}
			if y < pulpitTop {
				if co == bo {
					upperVisible++
				}
			} else if y < bishopFoot && co != bo {
				overlapOccluded++
			}
		}
	}
	if upperVisible < 150 {
		t.Fatalf("bishop upper body visible above pulpit too small: %d px", upperVisible)
	}
	if overlapOccluded < 100 {
		t.Fatalf("pulpit does not occlude bishop lower body: only %d px overlapped", overlapOccluded)
	}
}

func TestChapelFurnishedIncludesBishop(t *testing.T) {
	tm := interiorTestMap(game.ChapelInteriorRows())
	bg := RenderHDInteriorRGBA(tm, game.ZoneChapel)
	furnished := RenderHDInteriorFurnishedRGBA(tm, game.ZoneChapel)
	// Bishop upper body region above the pulpit rim (y≈74..106) must change
	// versus the baked shell only.
	if n := countDiffPixels(bg, furnished, 430, 70, 500, 108); n < 200 {
		t.Fatalf("furnished chapel missing bishop actor pixels above pulpit: %d changed", n)
	}
}

func TestChapelScreenBishopPortraitAndFallback(t *testing.T) {
	both := &Assets{Portraits: map[string]*ebiten.Image{
		"npc_priest": new(ebiten.Image),
		"npc_bishop": new(ebiten.Image),
	}}
	if got := chapelPortraitID(both); got != "npc_bishop" {
		t.Fatalf("chapel portrait with bishop asset = %q, want npc_bishop", got)
	}
	priestOnly := &Assets{Portraits: map[string]*ebiten.Image{"npc_priest": new(ebiten.Image)}}
	if got := chapelPortraitID(priestOnly); got != "npc_priest" {
		t.Fatalf("chapel portrait fallback = %q, want npc_priest", got)
	}
	if got := chapelPortraitID(&Assets{}); got != "" {
		t.Fatalf("chapel portrait with no assets = %q, want empty", got)
	}
	if got := chapelPortraitID(nil); got != "" {
		t.Fatalf("chapel portrait with nil assets = %q, want empty", got)
	}

	raw, err := assetsFS.ReadFile("assets/sprites/portraits/npc_bishop.png")
	if err != nil {
		t.Fatalf("missing embedded npc_bishop portrait: %v", err)
	}
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode npc_bishop portrait: %v", err)
	}
	if decoded.Bounds() != image.Rect(0, 0, 128, 128) {
		t.Fatalf("npc_bishop bounds = %v, want 128x128", decoded.Bounds())
	}
	// The committed portrait is generated from the actor so it never drifts.
	gen := RenderChapelBishopPortraitRGBA()
	for y := 0; y < 128; y++ {
		for x := 0; x < 128; x++ {
			if c := decoded.At(x, y); c != gen.RGBAAt(x, y) {
				// compare via RGBA conversion to ignore concrete image type
				r0, g0, b0, a0 := c.RGBA()
				r1, g1, b1, a1 := gen.RGBAAt(x, y).RGBA()
				if r0 != r1 || g0 != g1 || b0 != b1 || a0 != a1 {
					t.Fatalf("npc_bishop.png differs from RenderChapelBishopPortraitRGBA at (%d,%d)", x, y)
				}
			}
		}
	}
}
