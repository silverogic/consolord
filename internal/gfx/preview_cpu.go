package gfx

import (
	"bytes"
	"image"
	"image/color"
	_ "image/png"
	"math"
	"strings"
	"sync"

	"github.com/silverogic/consolord/internal/data"
)

type cpuPaperDollParts struct {
	heads   map[string]*image.NRGBA
	weapons map[string]*image.NRGBA
}

var loadCPUPaperDollParts = sync.OnceValue(func() *cpuPaperDollParts {
	parts := &cpuPaperDollParts{
		heads:   make(map[string]*image.NRGBA),
		weapons: make(map[string]*image.NRGBA),
	}
	loadDir := func(sub string, dst map[string]*image.NRGBA) {
		entries, err := assetsFS.ReadDir("assets/sprites/paperdoll/" + sub)
		if err != nil {
			return
		}
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".png") {
				continue
			}
			raw, err := assetsFS.ReadFile("assets/sprites/paperdoll/" + sub + "/" + ent.Name())
			if err != nil {
				continue
			}
			img, _, err := image.Decode(bytes.NewReader(raw))
			if err != nil {
				continue
			}
			b := img.Bounds()
			nrgba := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
			for y := 0; y < b.Dy(); y++ {
				for x := 0; x < b.Dx(); x++ {
					nrgba.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
				}
			}
			dst[strings.TrimSuffix(ent.Name(), ".png")] = nrgba
		}
	}
	loadDir("head", parts.heads)
	loadDir("weapon", parts.weapons)
	return parts
})

func resolveDirectionalCPU(m map[string]*image.NRGBA, id string, dir FacingDir) *image.NRGBA {
	if id == "" || m == nil {
		return nil
	}
	if suf := dir.DirSuffix(); suf != "" {
		if im := m[id+suf]; im != nil {
			return im
		}
	}
	return m[id]
}

// RenderAvatarCPU renders an AvatarSpec and MotionPose purely on CPU into an *image.NRGBA
// using the unified 128x160 4-body-type BaseMotionImageForBody engine and socket-aligned
// Paper-Doll wrapping + contact occlusion shadows (no Ebiten GPU/window context required).
func RenderAvatarCPU(spec data.AvatarSpec, pose MotionPose, scale int) (*image.NRGBA, error) {
	if pose.Frame == "" {
		pose.Frame = "idle"
	}
	if pose.ScaleY == 0 {
		pose.ScaleY = 1.0
	}
	dir := pose.Facing

	basePose := pose
	if basePose.Action == 0 {
		switch {
		case strings.HasPrefix(basePose.Frame, "stride"), strings.HasPrefix(basePose.Frame, "walk"):
			basePose.Action = MotionWalk
			basePose.Phase = 250
		case strings.HasPrefix(basePose.Frame, "run"):
			basePose.Action = MotionRun
			basePose.Phase = 250
		case strings.HasPrefix(basePose.Frame, "sit"):
			basePose.Action = MotionSit
			basePose.Phase = 500
			basePose.Sit = 1
		case basePose.Frame == "attack":
			basePose.Action = MotionAttack
			basePose.Phase = 480
		default:
			basePose.Action = MotionIdle
		}
	}
	mirrorLeft := dir == DirLeft || pose.FacingLeft
	if mirrorLeft {
		basePose.Facing = DirRight
		basePose.FacingLeft = false
	}

	isBareBase := spec.Outfit == "" && spec.Back == "" && spec.Weapon == "" &&
		(spec.Head == "" || spec.Head == "bald") &&
		(spec.Headgear == "" || spec.Headgear == "none") &&
		(spec.HairStyle == "" || spec.HairStyle == "bald") &&
		(spec.Beard == "" || spec.Beard == "none") &&
		(spec.Eyewear == "" || spec.Eyewear == "none") &&
		(spec.Face == "" || spec.Face == "calm")

	var out *image.NRGBA
	if isBareBase {
		out = BaseMotionImageForBody(basePose, spec.BodyType)
	} else {
		out = composePaperDollCPU(spec, basePose)
	}

	if mirrorLeft {
		out = flipNRGBAHorizontal(out)
	}

	if scale > 2 {
		out = scaleNRGBANearest(out, 64*scale, 80*scale)
	}
	return out, nil
}

func composePaperDollCPU(spec data.AvatarSpec, pose MotionPose) *image.NRGBA {
	charSpec := GetSpecForBodyType(spec.BodyType)
	cw, ch := charSpec.CanvasWidth, charSpec.CanvasHeight
	sockets := charSpec.Sockets
	parts := loadCPUPaperDollParts()

	dir := pose.Facing
	fit := FittingOffsetsFor(charSpec, dir)

	// Unified 128x160 4-body-type bald base body as the bottom layer
	bodyImg := BaseMotionImageForBody(pose, spec.BodyType)

	out := image.NewNRGBA(image.Rect(0, 0, cw, ch))

	// blitScaled draws src with nearest-neighbor scaling around (pivotX, pivotY), shifted by (dx, dy),
	// and optionally casts a 2px contact occlusion shadow strictly onto already-drawn opaque body pixels.
	blitScaled := func(src *image.NRGBA, clip image.Rectangle, dx, dy int, sx, sy, pivotX, pivotY float64, tint color.RGBA, hasTint bool, contactShadow bool) {
		if src == nil {
			return
		}
		b := src.Bounds()
		if clip.Empty() {
			clip = b
		} else {
			clip = clip.Intersect(b)
		}
		if sx <= 0 {
			sx = 1.0
		}
		if sy <= 0 {
			sy = 1.0
		}
		sample := func(tx, ty int, extraDY int) (color.NRGBA, bool) {
			fx := (float64(tx-dx)-pivotX)/sx + pivotX
			fy := (float64(ty-dy-extraDY)-pivotY)/sy + pivotY
			rx := int(math.Floor(fx))
			ry := int(math.Floor(fy))
			if rx < clip.Min.X || rx >= clip.Max.X || ry < clip.Min.Y || ry >= clip.Max.Y {
				return color.NRGBA{}, false
			}
			c := src.NRGBAAt(rx, ry)
			if c.A == 0 {
				return color.NRGBA{}, false
			}
			return c, true
		}

		// Pass 1: 2px contact occlusion shadow ONLY onto already-drawn opaque skin/body pixels (SourceAtop)
		if contactShadow {
			for ty := 0; ty < ch; ty++ {
				for tx := 0; tx < cw; tx++ {
					dst := out.NRGBAAt(tx, ty)
					if dst.A == 0 {
						continue
					}
					if _, ok := sample(tx, ty, 2); ok {
						// Soft warm contact shadow (45% darken)
						out.SetNRGBA(tx, ty, color.NRGBA{
							R: uint8(int(dst.R) * 58 / 100),
							G: uint8(int(dst.G) * 52 / 100),
							B: uint8(int(dst.B) * 50 / 100),
							A: dst.A,
						})
					}
				}
			}
		}

		// Pass 2: Crisp nearest-neighbor layer blit
		for ty := 0; ty < ch; ty++ {
			for tx := 0; tx < cw; tx++ {
				c, ok := sample(tx, ty, 0)
				if !ok {
					continue
				}
				if hasTint {
					c.R = uint8(int(c.R) * int(tint.R) / 255)
					c.G = uint8(int(c.G) * int(tint.G) / 255)
					c.B = uint8(int(c.B) * int(tint.B) / 255)
				}
				if c.A == 255 {
					out.SetNRGBA(tx, ty, c)
				} else {
					dst := out.NRGBAAt(tx, ty)
					a := int(c.A)
					inv := 255 - a
					out.SetNRGBA(tx, ty, color.NRGBA{
						R: uint8((int(c.R)*a + int(dst.R)*inv) / 255),
						G: uint8((int(c.G)*a + int(dst.G)*inv) / 255),
						B: uint8((int(c.B)*a + int(dst.B)*inv) / 255),
						A: uint8(min(255, a+int(dst.A)*inv/255)),
					})
				}
			}
		}
	}

	blit := func(src *image.NRGBA, clip image.Rectangle, dx, dy int, tint color.RGBA, hasTint bool) {
		blitScaled(src, clip, dx, dy, 1, 1, 0, 0, tint, hasTint, false)
	}

	headID := spec.Head
	if headID == "" && spec.Headgear != "" && spec.Headgear != "none" {
		headID = spec.Headgear
	}
	if headID == "" && spec.HairStyle != "" && spec.HairStyle != "bald" {
		headID = spec.HairStyle
	}
	headWear := LookupHeadWearable(headID)
	skinTint, hasSkin := skinColorScale(spec.Skin)

	headImg := resolveHeadDirectionalCPU(parts.heads, headID, dir)
	weaponImg := resolveDirectionalCPU(parts.weapons, spec.Weapon, dir)
	grip := "grip"
	if spec.Outfit == "knight_plate" {
		grip = "grip_steel"
	} else if spec.Outfit == "archer_tunic" || spec.Outfit == "merchant_coat" {
		grip = "grip_leather"
	}

	headDX, headDY := int(math.Round(pose.Rig.Head.DX*2)), int(math.Round(pose.Rig.Head.DY*2))
	weapDX, weapDY := int(math.Round(pose.Rig.Weapon.DX*2)), int(math.Round(pose.Rig.Weapon.DY*2))
	cx := float64(cw) / 2.0
	// Seated weapon handling (plan §3.4): long weapons (staff/bow/cane) are
	// sheathed away; short blades/daggers follow the seated lap hand down.
	if (pose.Action == MotionSit || pose.Action == MotionStand) && pose.Sit > 0.25 && isLongSeatedWeapon(spec.Weapon) {
		weaponImg = nil
	}
	if pose.Action == MotionSit || pose.Action == MotionStand {
		weapDY += int(math.Round(10.0 * pose.Sit))
		if dir == DirRight || dir == DirLeft {
			weapDX += int(math.Round(4.0 * pose.Sit))
		}
	}

	// Weapon layer: attacks grip the solved fist and rotate through the
	// four-key swing arc; every other action keeps the static socket blit.
	weaponGripSrc := image.Pt(LegacyWearableSockets.HandX, LegacyWearableSockets.HandY)
	drawWeapon := func(withGrip bool) {
		if weaponImg == nil {
			return
		}
		if pose.Action == MotionAttack && weaponIsSwing(spec.Weapon) {
			at := float64(pose.Phase) / 1000
			gx, gy := attackWeaponGrip(at, charSpec, dir)
			rot := attackBladeAngle(at, dir)
			wScale := AttackWeaponScaleAt(at, dir)
			blitWeaponLayer(out, weaponImg, weaponGripSrc, image.Pt(gx, gy), rot, wScale, color.RGBA{}, false)
			if withGrip {
				if g := parts.weapons[grip]; g != nil {
					blitWeaponLayer(out, g, weaponGripSrc, image.Pt(gx, gy), rot, wScale, skinTint, hasSkin && grip == "grip")
				}
			}
			return
		}
		wx, wy := weapDX+fit.WeaponX, weapDY+fit.WeaponY
		blit(weaponImg, image.Rectangle{}, wx, wy, color.RGBA{}, false)
		if withGrip {
			blit(parts.weapons[grip], image.Rectangle{}, wx, wy, skinTint, hasSkin && grip == "grip")
		}
	}

	// Hybrid Option B path: when YAML recipes exist for the 6 body-hugging slots
	// (top/bottom/full_body/gloves/shoes/cape), render them directly on the body_pose
	// skeleton and attach the silhouette-distinct PNGs (hat/weapon/shield) via sockets.
	recipes := resolveEquippedRecipes(spec)
	if len(recipes) > 0 {
		// Back-view attacks are drawn on top after the body (the swing must
		// stay readable over the cape); static back weapons stay behind.
		if dir == DirUp && pose.Action != MotionAttack {
			drawWeapon(false)
		}
		equippedBody := RenderEquippedBodyCPU(spec, pose, charSpec, headWear.HideHeadBase)
		blit(equippedBody, image.Rectangle{}, 0, 0, color.RGBA{}, false)
	} else {
		if dir == DirUp && pose.Action != MotionAttack {
			drawWeapon(false)
		}
		if headWear.HideHeadBase {
			blit(bodyImg, image.Rect(0, sockets.NeckY, cw, ch), 0, 0, skinTint, hasSkin)
		} else {
			blit(bodyImg, image.Rectangle{}, 0, 0, skinTint, hasSkin)
		}
	}

	// 4. Procedural Face (expressions/spectacles) & Beard aligned to 2.7-head jawline/eyes
	if dir != DirUp && !headWear.HideHeadBase {
		exprID := spec.Expression
		if exprID == "" {
			exprID = spec.Face
		}
		faceLayer := RenderFaceLayerCPU(exprID, spec.Eyewear, spec.HairColor, pose, charSpec)
		blit(faceLayer, image.Rectangle{}, headDX, headDY, color.RGBA{}, false)

		beardID := spec.Beard
		if beardID == "" || beardID == "none" {
			switch spec.Face {
			case "white_beard", "brown_beard", "mustache":
				beardID = spec.Face
			}
		}
		if beardID != "" && beardID != "none" {
			beardCol := spec.BeardColor
			if beardCol == "" || beardCol == "match" {
				if beardID == "white_beard" {
					beardCol = "silver"
				} else {
					beardCol = spec.HairColor
				}
			}
			beardLayer := RenderBeardLayerCPU(beardID, beardCol, pose, charSpec)
			blitScaled(beardLayer, image.Rectangle{}, headDX, headDY, 1, 1, 0, 0, color.RGBA{}, false, true)
		}
	}

	// 5. Procedural Hair + Silhouette-distinct Headgear wrapped around 2.7-head cranium
	baseHairStyle := spec.HairStyle
	if baseHairStyle == "" || baseHairStyle == "bald" {
		baseHairStyle = "short_spiky"
	}
	// Hats/headgear are authored around the idle head anchor. In moving side
	// poses (especially run) the body lean pushes the head/face forward, so
	// shift the headgear by the same projected head-center delta that the face,
	// hair, beard and base head already receive. Smooth per pose (no binary
	// run switch): idle is unchanged, walk tracks its slight lean, run tracks
	// the full forward jutting profile in every direction.
	headAnchorDX, headAnchorDY := headDX, headDY
	if delta := HeadAnchorDeltaForPose(pose, charSpec); delta.X != 0 || delta.Y != 0 {
		headAnchorDX += delta.X
		headAnchorDY += delta.Y
	}

	if headWear.Mode == WearModeCap {
		if spec.HairStyle != "bald" {
			hairLayer := RenderHairLayerCPU(baseHairStyle, spec.HairColor, pose, charSpec, true)
			// Hats cast no contact shadow: the hat-clipped fringe must not receive
			// a dark band under the brim either.
			blitScaled(hairLayer, image.Rectangle{}, headDX, headDY, 1, 1, 0, 0, color.RGBA{}, false, false)
		}
		blitScaled(headImg, image.Rectangle{}, headAnchorDX, headAnchorDY+fit.CapY, fit.CapScaleX, fit.CapScaleY, cx, float64(LegacyWearableSockets.BrowLineY), color.RGBA{}, false, false)
	} else if headWear.Mode == WearModeFullHelm {
		blitScaled(headImg, image.Rectangle{}, headAnchorDX, headAnchorDY+fit.HelmY, fit.HelmScaleX, fit.HelmScaleY, cx, float64(LegacyWearableSockets.NeckY/2), color.RGBA{}, false, false)
	} else if headWear.Mode == WearModeHood {
		blitScaled(headImg, image.Rectangle{}, headAnchorDX, headAnchorDY+fit.HoodY, fit.HoodScaleX, fit.HoodScaleY, cx, float64(LegacyWearableSockets.TopY), color.RGBA{}, false, false)
	} else if headWear.Mode == WearModeHair {
		style := headID
		if style == "" {
			style = spec.HairStyle
		}
		if style != "" && style != "bald" {
			hairLayer := RenderHairLayerCPU(style, spec.HairColor, pose, charSpec, false)
			blitScaled(hairLayer, image.Rectangle{}, headDX, headDY, 1, 1, 0, 0, color.RGBA{}, false, true)
		}
	} else {
		blitScaled(headImg, image.Rectangle{}, headAnchorDX, headAnchorDY+fit.HeadY, fit.HeadScaleX, fit.HeadScaleY, cx, float64(LegacyWearableSockets.TopY), color.RGBA{}, false, false)
	}

	// 6. Silhouette-distinct Weapon: Palm -> Weapon -> Fingers (grip).
	// Attack poses rotate/grip-track the weapon through the WP-7 key arc;
	// back-view attacks are also drawn here, on top of cape/body.
	if dir != DirUp || pose.Action == MotionAttack {
		drawWeapon(true)
	}

	return out
}

func isLongSeatedWeapon(id string) bool {
	switch id {
	case "mage_staff", "archer_bow", "walking_cane":
		return true
	}
	return false
}

func flipNRGBAHorizontal(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.SetNRGBA(w-1-x, y, src.NRGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func scaleNRGBANearest(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	if sw <= 0 || sh <= 0 || dstW <= 0 || dstH <= 0 {
		return dst
	}
	for y := 0; y < dstH; y++ {
		sy := b.Min.Y + y*sh/dstH
		for x := 0; x < dstW; x++ {
			sx := b.Min.X + x*sw/dstW
			dst.SetNRGBA(x, y, src.NRGBAAt(sx, sy))
		}
	}
	return dst
}
