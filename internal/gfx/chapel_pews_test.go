package gfx

import (
	"bytes"
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/pewgen"
)

func chapelBaldSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none", HairStyle: "bald", Headgear: "none",
		Skin: "warm", Outfit: "miller_tunic",
	}
}

func TestChapelPewLayerAssetsCommitted(t *testing.T) {
	rawBase, err := assetsFS.ReadFile("assets/sprites/props/chapel_pew.png")
	if err != nil {
		t.Fatalf("missing chapel_pew.png: %v", err)
	}
	src, err := pewgen.DecodePNG(rawBase)
	if err != nil {
		t.Fatalf("decode chapel_pew.png: %v", err)
	}
	for _, a := range pewgen.AssetList(src) {
		raw, err := assetsFS.ReadFile("assets/sprites/props/" + a.Name + ".png")
		if err != nil {
			t.Fatalf("missing committed %s.png: %v", a.Name, err)
		}
		got, err := pewgen.DecodePNG(raw)
		if err != nil {
			t.Fatalf("decode %s.png: %v", a.Name, err)
		}
		if got.Bounds() != image.Rect(0, 0, pewgen.PewCanvasW, pewgen.PewCanvasH) {
			t.Fatalf("%s bounds = %v, want %dx%d", a.Name, got.Bounds(), pewgen.PewCanvasW, pewgen.PewCanvasH)
		}
		// Committed assets must match the deterministic generator output.
		if !bytes.Equal(got.Pix, a.Img.Pix) {
			t.Fatalf("%s.png differs from pewgen output; run go run ./cmd/pewgen", a.Name)
		}
		opaque := 0
		for y := got.Bounds().Min.Y; y < got.Bounds().Max.Y; y++ {
			for x := got.Bounds().Min.X; x < got.Bounds().Max.X; x++ {
				if got.RGBAAt(x, y).A > 0 {
					opaque++
				}
			}
		}
		if opaque < 800 {
			t.Fatalf("%s too sparse: %d opaque px", a.Name, opaque)
		}
	}
}

func TestChapelPewPropPairAndLayerOrder(t *testing.T) {
	tm := interiorTestMap(game.ChapelInteriorRows())
	props := InteriorProps(tm, game.ZoneChapel)
	seats := game.SeatsForMap(tm, game.ZoneChapel)
	if len(seats) != 24 {
		t.Fatalf("chapel pew seats = %d, want 24", len(seats))
	}
	type pair struct {
		back, front   bool
		backP, frontP InteriorProp
	}
	pairs := map[[2]int]*pair{}
	for _, p := range props {
		if p.ID != "chapel_pew_up_back" && p.ID != "chapel_pew_up_front" {
			continue
		}
		key := [2]int{p.TileX, p.TileY}
		pr := pairs[key]
		if pr == nil {
			pr = &pair{}
			pairs[key] = pr
		}
		switch p.ID {
		case "chapel_pew_up_back":
			pr.back, pr.backP = true, p
		case "chapel_pew_up_front":
			pr.front, pr.frontP = true, p
		}
	}
	if len(pairs) != 8 {
		t.Fatalf("pew block pairs = %d, want 8", len(pairs))
	}
	for key, pr := range pairs {
		if !pr.back || !pr.front {
			t.Fatalf("pew block %v missing a layer: %+v", key, pr)
		}
		b, f := pr.backP, pr.frontP
		if b.Layer != -1 || f.Layer != 1 {
			t.Fatalf("pew block %v layers = %d/%d, want -1/+1", key, b.Layer, f.Layer)
		}
		if b.FootX != f.FootX || b.FootY != f.FootY || b.TargetH != 56 || f.TargetH != 56 {
			t.Fatalf("pew block %v layers do not share baseline: %+v / %+v", key, b, f)
		}
		if b.AnchorX != 0.5 || f.AnchorX != 0.5 {
			t.Fatalf("pew block %v AnchorX = %v/%v, want 0.5", key, b.AnchorX, f.AnchorX)
		}
	}
	// Middle seat of row-9 inner-left block (tiles 8..10): seat anchor equals
	// the shared bench anchor (AnchorDX 0); side slots are ±32px.
	seat, ok := seatAt(tm, 9, 9)
	if !ok {
		t.Fatal("missing row-9 middle pew seat")
	}
	if seat.Kind != game.SeatPew || seat.Facing != "up" {
		t.Fatalf("unexpected row-9 middle pew seat: %+v", seat)
	}
	pr := pairs[[2]int{9, 9}]
	if pr == nil {
		t.Fatal("missing prop pair for block (9,9)")
	}
	if pr.backP.FootX != seat.FootX-seat.AnchorDX || pr.backP.FootY != seat.FootY {
		t.Fatalf("pew prop anchor (%v,%v) != seat anchor (%v,%v)", pr.backP.FootX, pr.backP.FootY, seat.FootX-seat.AnchorDX, seat.FootY)
	}
	if facingDirFromName(seat.Facing) != DirUp {
		t.Fatalf("seat facing %q did not map to DirUp", seat.Facing)
	}
	// Player draws between the pew back (-1) and front (+1) at equal FootY.
	fy := seat.SitFootY
	if !drawSortLess(fy, -1, fy, 0) || !drawSortLess(fy, 0, fy, 1) {
		t.Fatal("pew back/player/front layer order broken at shared baseline")
	}
	// Standing player in the row behind (north) draws before the pew; in front
	// (south) draws after it regardless of layer.
	if !drawSortLess(fy-32, 0, fy, -1) {
		t.Fatal("player behind pew must draw before the pew")
	}
	if !drawSortLess(fy, 1, fy+32, 0) {
		t.Fatal("player in front of pew must draw after the pew")
	}
}

func TestSeatedDirUpBackVisibleOnPew(t *testing.T) {
	spec := chapelBaldSpec()
	pose := func(dir FacingDir) MotionPose {
		return MotionPose{Action: MotionSit, Sit: 1, Phase: 500, Frame: "sit", Facing: dir, ScaleY: 1}
	}
	upA, err := RenderPoseRGBA(spec, pose(DirUp))
	if err != nil {
		t.Fatal(err)
	}
	upB, err := RenderPoseRGBA(spec, pose(DirUp))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(upA.Pix, upB.Pix) {
		t.Fatal("seated DirUp render is not deterministic")
	}
	down, err := RenderPoseRGBA(spec, pose(DirDown))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(upA.Pix, down.Pix) {
		t.Fatal("seated DirUp render identical to DirDown")
	}
	// Facing must materially change the rendered head/torso (DirDown shows the
	// face, DirUp shows the back of the head/outfit; proof sheet verifies no
	// face features on the up-facing seated pose).
	diffCenter := 0
	for y := 20; y < 110 && y < upA.Bounds().Dy(); y++ {
		for x := 24; x < 104 && x < upA.Bounds().Dx(); x++ {
			if upA.NRGBAAt(x, y) != down.NRGBAAt(x, y) {
				diffCenter++
			}
		}
	}
	if diffCenter < 150 {
		t.Fatalf("DirUp vs DirDown seated pose differs in only %d centre px; facing not applied", diffCenter)
	}
	// Seated motion timeline for DirUp matches the shared MotionSit/MotionStand.
	hm := NewHumanoidMotion(0)
	hm.SetFacing(DirUp)
	hm.Trigger(MotionSit, 0, 0)
	p0 := hm.Pose(0)
	if p0.Action != MotionSit || p0.Facing != DirUp || p0.Sit > 0.05 {
		t.Fatalf("initial DirUp sit pose = %+v", p0)
	}
	for i := 0; i < sitDownFrames; i++ {
		hm.Update()
	}
	seated := hm.Pose(sitDownFrames)
	if hm.State != MotionSit || seated.Sit != 1 || seated.Facing != DirUp {
		t.Fatalf("fully seated DirUp pose = %+v state=%v", seated, hm.State)
	}
	hm.Trigger(MotionStand, 0, 0)
	hm.Update()
	stMid := hm.Pose(3)
	if stMid.Action != MotionStand || stMid.Sit <= 0 || stMid.Sit >= 1 {
		t.Fatalf("stand mid pose = %+v", stMid)
	}
	for i := 0; i < standFrames; i++ {
		hm.Update()
	}
	if hm.State != MotionIdle {
		t.Fatalf("state after stand = %v, want Idle", hm.State)
	}
}

func TestSeatedPlayerBobPewVsChair(t *testing.T) {
	pose := MotionPose{Action: MotionSit, Sit: 1, Frame: "sit", Facing: DirUp, ScaleY: 1}
	pew := seatedPlayerBob(pose, 4, true, game.Seat{Kind: game.SeatPew})
	if pew != 0 {
		t.Fatalf("pew seated bob = %v, want 0 (box bottom on bench baseline)", pew)
	}
	chair := seatedPlayerBob(pose, 4, true, game.Seat{Kind: game.SeatChair})
	if chair != -4 {
		t.Fatalf("chair seated bob = %v, want -4 (standard bob)", chair)
	}
	standing := seatedPlayerBob(MotionPose{Frame: "idle", Facing: DirUp, ScaleY: 1}, 4, false, game.Seat{})
	if standing != -4 {
		t.Fatalf("standing bob = %v, want -4", standing)
	}
}

func TestChapelPewFurnishedLayersRender(t *testing.T) {
	tm := interiorTestMap(game.ChapelInteriorRows())
	bg := RenderHDInteriorRGBA(tm, game.ZoneChapel)
	furnished := RenderHDInteriorFurnishedRGBA(tm, game.ZoneChapel)
	// Row 9 inner-left pew block (tiles 8..10): backrest/back layers change pixels.
	if n := countDiffPixels(bg, furnished, 252, 250, 356, 326); n < 400 {
		t.Fatalf("furnished chapel missing row-9 pew pixels: %d changed", n)
	}
	// Row 12 inner-right pew block (tiles 18..20): x=18*32=576..672, FootY=414.
	if n := countDiffPixels(bg, furnished, 572, 346, 676, 422); n < 400 {
		t.Fatalf("furnished chapel missing row-12 pew pixels: %d changed", n)
	}
	// Determinism including the layered pew props.
	again := RenderHDInteriorFurnishedRGBA(tm, game.ZoneChapel)
	for i := range furnished.Pix {
		if furnished.Pix[i] != again.Pix[i] {
			t.Fatal("furnished chapel render with layered pews is not deterministic")
		}
	}
}

func seatAt(tm *game.TileMap, x, y int) (game.Seat, bool) {
	for _, s := range game.SeatsForMap(tm, game.ZoneChapel) {
		if s.TileX == x && s.TileY == y {
			return s, true
		}
	}
	return game.Seat{}, false
}
