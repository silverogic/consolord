package main

import (
	"fmt"
	"image"
	"log"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

func opts(im *image.NRGBA) int {
	if im == nil {
		return 0
	}
	n := 0
	for i := 3; i < len(im.Pix); i += 4 {
		if im.Pix[i] > 0 {
			n++
		}
	}
	return n
}

func main() {
	fmt.Println("=== CharacterSpec & Unified CPU Avatar Pipeline Verification ===")
	fmt.Println()

	spec := gfx.BaseCharacterSpec()
	if spec.CanvasWidth != 128 || spec.CanvasHeight != 160 {
		log.Fatalf("Unexpected BaseCharacterSpec canvas: %dx%d (want 128x160)", spec.CanvasWidth, spec.CanvasHeight)
	}
	fmt.Printf("0. CharacterSpec verified: %dx%d (sockets: TopY=%d BrowLineY=%d NeckY=%d HipY=%d Hand=(%d,%d))\n",
		spec.CanvasWidth, spec.CanvasHeight,
		spec.Sockets.TopY, spec.Sockets.BrowLineY, spec.Sockets.NeckY, spec.Sockets.HipY,
		spec.Sockets.HandX, spec.Sockets.HandY)

	fmt.Println("\n1. Testing unified bald base body (4 body types x 4 directions)...")
	for _, body := range gfx.AllBodyTypes {
		for _, dir := range []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp, gfx.DirLeft} {
			im, err := gfx.RenderAvatarCPU(data.AvatarSpec{BodyType: body}, gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}, 1)
			if err != nil {
				log.Fatalf("RenderAvatarCPU(base %s/%v): %v", body, dir, err)
			}
			if im.Bounds() != image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight) || opts(im) == 0 {
				log.Fatalf("base %s/%v invalid bounds/empty: %v opaque=%d", body, dir, im.Bounds(), opts(im))
			}
		}
	}
	fmt.Println("   base body renders cleanly for all body types and directions")

	fmt.Println("\n2. Testing playable class avatars (4 classes x 4 body types)...")
	for _, cls := range []string{"knight", "archer", "merchant", "mage"} {
		for _, body := range gfx.AllBodyTypes {
			av := gfx.DefaultClassAvatar(cls, "warm", "calm", "", "brown")
			av.BodyType = body
			im, err := gfx.RenderAvatarCPU(av.Appearance(), gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: gfx.DirDown, ScaleY: 1}, 1)
			if err != nil {
				log.Fatalf("RenderAvatarCPU(%s/%s): %v", cls, body, err)
			}
			if im.Bounds() != image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight) || opts(im) == 0 {
				log.Fatalf("%s/%s invalid bounds/empty: %v opaque=%d", cls, body, im.Bounds(), opts(im))
			}
		}
	}
	fmt.Println("   playable class avatars render cleanly across all body types")

	fmt.Println("\n3. Testing bald validation avatar (no hair, no headgear)...")
	bald := data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Beard: "none", HairStyle: "bald", Headgear: "none",
		Skin: "warm", Outfit: "miller_tunic",
	}
	baldImg, err := gfx.RenderAvatarCPU(bald, gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: gfx.DirDown, ScaleY: 1}, 1)
	if err != nil || baldImg == nil || opts(baldImg) == 0 {
		log.Fatalf("bald avatar render failed: err=%v", err)
	}
	fmt.Println("   bald validation avatar renders non-empty 128x160 sprite")

	fmt.Println("\n4. Verifying gear asset policy (legacy PNG migration, bindings, variant budget)...")
	if err := gfx.VerifyGearAssetPolicy(); err != nil {
		log.Fatalf("Gear asset policy verification failed: %v", err)
	}
	fmt.Println("   paperdoll PNG policy + bindings + variant budget verified")

	fmt.Println("\n5. Verifying gear pipeline (recipe load/render/QA + golden manifest)...")
	if err := gfx.VerifyGearPipeline(); err != nil {
		log.Fatalf("Gear pipeline verification failed: %v", err)
	}
	fmt.Println("   gear pipeline QA + golden manifest verified")

	sep := strings.Repeat("=", 50)
	fmt.Println("\n" + sep)
	fmt.Println("All compatibility tests PASSED!")
	fmt.Println(sep)
}
