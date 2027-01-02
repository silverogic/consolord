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
	bodies  map[string]*image.NRGBA
	backs   map[string]*image.NRGBA
	outfits map[string]*image.NRGBA
	faces   map[string]*image.NRGBA
	heads   map[string]*image.NRGBA
	weapons map[string]*image.NRGBA
}

var loadCPUPaperDollParts = sync.OnceValue(func() *cpuPaperDollParts {
	parts := &cpuPaperDollParts{
		bodies:  make(map[string]*image.NRGBA),
		backs:   make(map[string]*image.NRGBA),
		outfits: make(map[string]*image.NRGBA),
		faces:   make(map[string]*image.NRGBA),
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
	loadDir("body", parts.bodies)
	loadDir("back", parts.backs)
	loadDir("outfit", parts.outfits)
	loadDir("face", parts.faces)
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
	outfitWear := LookupOutfitWearable(spec.Outfit)
	skinTint, hasSkin := skinColorScale(spec.Skin)

	backImg := resolveDirectionalCPU(parts.backs, spec.Back, dir)
	outfitImg := resolveDirectionalCPU(parts.outfits, spec.Outfit, dir)
	headImg := resolveHeadDirectionalCPU(parts.heads, headID, dir)
	weaponImg := resolveDirectionalCPU(parts.weapons, spec.Weapon, dir)
	grip := "grip"
	if spec.Outfit == "knight_plate" {
		grip = "grip_steel"
	} else if spec.Outfit == "archer_tunic" || spec.Outfit == "merchant_coat" {
		grip = "grip_leather"
	}

	headDX, headDY := int(math.Round(pose.Rig.Head.DX*2)), int(math.Round(pose.Rig.Head.DY*2))
	torsoDX, torsoDY := int(math.Round(pose.Rig.Torso.DX*2)), int(math.Round(pose.Rig.Torso.DY*2))
	backDX, backDY := int(math.Round(pose.Rig.Back.DX*2)), int(math.Round(pose.Rig.Back.DY*2))
	weapDX, weapDY := int(math.Round(pose.Rig.Weapon.DX*2)), int(math.Round(pose.Rig.Weapon.DY*2))
	cx := float64(cw) / 2.0

	// Hybrid Option B path: when YAML recipes exist for the 6 body-hugging slots
	// (top/bottom/full_body/gloves/shoes/cape), render them directly on the body_pose
	// skeleton and attach the 4 silhouette-distinct PNGs (hat/weapon/shield) via sockets.
	recipes := resolveEquippedRecipes(spec)
	_, hasCapeRecipe := recipes[SlotCape]
	if len(recipes) > 0 {
		if dir == DirUp {
			blit(weaponImg, image.Rectangle{}, weapDX+fit.WeaponX, weapDY+fit.WeaponY, color.RGBA{}, false)
		} else if !hasCapeRecipe {
			// Preserve legacy back/cape PNG layers when the hybrid path has no cape recipe.
			blitScaled(backImg, image.Rectangle{}, backDX, backDY+fit.BackY, fit.OutfitScaleX, fit.OutfitScaleY, cx, float64(LegacyWearableSockets.NeckY), color.RGBA{}, false, false)
		}
		equippedBody := RenderEquippedBodyCPU(spec, pose, charSpec, headWear.HideHeadBase)
		blit(equippedBody, image.Rectangle{}, 0, 0, color.RGBA{}, false)
	} else {
		// Fallback for legacy outfits without YAML recipes
		if dir == DirUp {
			blit(weaponImg, image.Rectangle{}, weapDX+fit.WeaponX, weapDY+fit.WeaponY, color.RGBA{}, false)
		} else {
			blitScaled(backImg, image.Rectangle{}, backDX, backDY+fit.BackY, fit.OutfitScaleX, fit.OutfitScaleY, cx, float64(LegacyWearableSockets.NeckY), color.RGBA{}, false, false)
		}
		if outfitWear.HideUnderwear && outfitImg != nil {
			blit(bodyImg, image.Rect(0, sockets.HipY+2, cw, ch), 0, 0, skinTint, hasSkin)
			if !headWear.HideHeadBase {
				blit(bodyImg, image.Rect(0, 0, cw, sockets.NeckY+5), 0, 0, skinTint, hasSkin)
			}
			blit(bodyImg, image.Rect(0, sockets.HandY-6, cw, sockets.HandY+12), 0, 0, skinTint, hasSkin)
		} else if headWear.HideHeadBase {
			blit(bodyImg, image.Rect(0, sockets.NeckY, cw, ch), 0, 0, skinTint, hasSkin)
		} else {
			blit(bodyImg, image.Rectangle{}, 0, 0, skinTint, hasSkin)
		}
		if outfitImg != nil {
			tailored := tailorOutfitImageCPU(outfitImg, charSpec, dir, fit)
			blitScaled(tailored, image.Rectangle{}, torsoDX, torsoDY, 1, 1, 0, 0, color.RGBA{}, false, true)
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
	if headWear.Mode == WearModeCap {
		if spec.HairStyle != "bald" {
			hairLayer := RenderHairLayerCPU(baseHairStyle, spec.HairColor, pose, charSpec, true)
			blitScaled(hairLayer, image.Rectangle{}, headDX, headDY, 1, 1, 0, 0, color.RGBA{}, false, true)
		}
		blitScaled(headImg, image.Rectangle{}, headDX, headDY+fit.CapY, fit.CapScaleX, fit.CapScaleY, cx, float64(LegacyWearableSockets.BrowLineY), color.RGBA{}, false, true)
	} else if headWear.Mode == WearModeFullHelm {
		blitScaled(headImg, image.Rectangle{}, headDX, headDY+fit.HelmY, fit.HelmScaleX, fit.HelmScaleY, cx, float64(LegacyWearableSockets.NeckY/2), color.RGBA{}, false, true)
	} else if headWear.Mode == WearModeHood {
		blitScaled(headImg, image.Rectangle{}, headDX, headDY+fit.HoodY, fit.HoodScaleX, fit.HoodScaleY, cx, float64(LegacyWearableSockets.TopY), color.RGBA{}, false, true)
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
		blitScaled(headImg, image.Rectangle{}, headDX, headDY+fit.HeadY, fit.HeadScaleX, fit.HeadScaleY, cx, float64(LegacyWearableSockets.TopY), color.RGBA{}, false, false)
	}

	// 6. Legacy fallback cape in DirUp (procedural cape already rendered on top inside RenderEquippedBodyCPU)
	if dir == DirUp && !hasCapeRecipe {
		blitScaled(backImg, image.Rectangle{}, backDX, backDY+fit.BackY, fit.OutfitScaleX, fit.OutfitScaleY, cx, float64(LegacyWearableSockets.NeckY), color.RGBA{}, false, true)
	}

	// 7. Silhouette-distinct Weapon: Palm -> Weapon -> Fingers (grip)
	if dir != DirUp && weaponImg != nil {
		blit(weaponImg, image.Rectangle{}, weapDX+fit.WeaponX, weapDY+fit.WeaponY, color.RGBA{}, false)
		blit(parts.weapons[grip], image.Rectangle{}, weapDX+fit.WeaponX, weapDY+fit.WeaponY, skinTint, hasSkin && grip == "grip")
	}

	return out
}

// tailorOutfitImageCPU pre-scales an outfit layer to match spec's body type and carves
// crisp armpit/inner-sleeve separation lines, waist belt cinch, and clean wrist cuffs
// so garments look tailored to the torso & arms rather than a draped sack/poncho.
func tailorOutfitImageCPU(src *image.NRGBA, spec CharacterSpec, dir FacingDir, fit WearableFittingOffsets) *image.NRGBA {
	cw, ch := spec.CanvasWidth, spec.CanvasHeight
	out := image.NewNRGBA(image.Rect(0, 0, cw, ch))
	if src == nil {
		return out
	}
	b := src.Bounds()
	cx := float64(cw) / 2.0
	pivotY := float64(LegacyWearableSockets.NeckY)
	sx, sy := fit.OutfitScaleX, fit.OutfitScaleY
	if sx <= 0 {
		sx = 1.0
	}
	if sy <= 0 {
		sy = 1.0
	}
	for ty := 0; ty < ch; ty++ {
		for tx := 0; tx < cw; tx++ {
			fx := (float64(tx)-cx)/sx + cx
			fy := (float64(ty-fit.OutfitY)-pivotY)/sy + pivotY
			rx := int(math.Floor(fx))
			ry := int(math.Floor(fy))
			if rx < b.Min.X || rx >= b.Max.X || ry < b.Min.Y || ry >= b.Max.Y {
				continue
			}
			c := src.NRGBAAt(rx, ry)
			if c.A == 0 {
				continue
			}
			out.SetNRGBA(tx, ty, c)
		}
	}

	sockets := spec.Sockets
	side := dir == DirRight || dir == DirLeft
	seamCol := color.NRGBA{0x23, 0x1B, 0x17, 0xFF}
	darken := func(x, y, pct int) {
		if x < 0 || x >= cw || y < 0 || y >= ch {
			return
		}
		c := out.NRGBAAt(x, y)
		if c.A == 0 {
			return
		}
		out.SetNRGBA(x, y, color.NRGBA{
			R: uint8(int(c.R) * pct / 100),
			G: uint8(int(c.G) * pct / 100),
			B: uint8(int(c.B) * pct / 100),
			A: c.A,
		})
	}
	paintSeam := func(x, y int) {
		if x < 0 || x >= cw || y < 0 || y >= ch {
			return
		}
		if out.NRGBAAt(x, y).A > 0 {
			out.SetNRGBA(x, y, seamCol)
		}
	}

	// Armpit-to-cuff sleeve separation seams + subtle waist cinch shadow
	armpitY := sockets.NeckY + 12
	cuffY := sockets.HandY - 2
	waistY := sockets.HipY - 6
	if !side {
		tw := int(math.Round(15.0 * max(0.85, spec.TorsoWidthScale)))
		leftSeamX := cw/2 - tw
		rightSeamX := cw/2 + tw
		for y := armpitY; y <= cuffY; y++ {
			// Crisp 2px dark inner-arm / torso boundary on both left and right sides
			paintSeam(leftSeamX, y)
			paintSeam(leftSeamX-1, y)
			darken(leftSeamX+1, y, 74)
			paintSeam(rightSeamX, y)
			paintSeam(rightSeamX+1, y)
			darken(rightSeamX-1, y, 74)
		}
		// Subtle tailored waist contour / belt shading across torso
		for x := leftSeamX + 2; x <= rightSeamX-2; x++ {
			darken(x, waistY, 68)
			darken(x, waistY+1, 78)
		}
		// Keep hands below sleeve cuffs cleanly exposed outside the torso width
		for y := cuffY + 1; y <= sockets.HandY+8; y++ {
			for x := 0; x < leftSeamX-1; x++ {
				out.SetNRGBA(x, y, color.NRGBA{})
			}
			for x := rightSeamX + 2; x < cw; x++ {
				out.SetNRGBA(x, y, color.NRGBA{})
			}
		}
	} else {
		// Side view: crisp front & back sleeve edges so the near arm reads clearly over the torso
		armBackX := cw/2 - 6
		armFrontX := cw/2 + 8
		for y := armpitY; y <= cuffY; y++ {
			paintSeam(armBackX, y)
			darken(armBackX+1, y, 78)
			paintSeam(armFrontX, y)
			darken(armFrontX-1, y, 76)
		}
		// Subtle waist cinch behind/in front of the side arm
		for x := cw/2 - 14; x <= cw/2+14; x++ {
			if x >= armBackX && x <= armFrontX {
				continue
			}
			darken(x, waistY, 72)
		}
	}
	return out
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
