package gfx

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
)

// PaperDollComposer builds high-detail 16-bit SNES/GBA 6-layer humanoid sprites on a 64x80
// curved-anatomy pixel canvas (matching the 2px-texel density & 128x160 aspect ratio of our HD
// hero sprites) driven directly by RigPose from MotionController, with GPU caching.
type PaperDollComposer struct {
	cache map[string]*ebiten.Image
}

func NewPaperDollComposer() *PaperDollComposer {
	return &PaperDollComposer{
		cache: make(map[string]*ebiten.Image),
	}
}

// PaperDollRenderer binds an AvatarSpec to PaperDollComposer and implements CharacterRenderer.
type PaperDollRenderer struct {
	Composer *PaperDollComposer
	Spec     data.AvatarSpec
}

func (r *PaperDollRenderer) Render(pose MotionPose) *ebiten.Image {
	if r == nil || r.Composer == nil {
		return nil
	}
	return r.Composer.ComposePose(r.Spec, pose)
}

// Compose returns a cached GPU *ebiten.Image for the given AvatarSpec and named frame.
func (p *PaperDollComposer) Compose(spec data.AvatarSpec, frame string) *ebiten.Image {
	if frame == "" {
		frame = "idle"
	}
	var rig RigPose
	switch frame {
	case "walk1":
		rig = WalkClip{}.Evaluate(0.5, 0)
	case "walk2":
		rig = WalkClip{}.Evaluate(0.5, 1)
	case "walk_mid":
		rig = WalkClip{}.Evaluate(0.85, 0)
	case "attack":
		rig = AttackClip{}.Evaluate(0.5, 0)
	default:
		rig = IdleClip{}.Evaluate(0.0, 0)
	}
	return p.ComposePose(spec, MotionPose{Frame: frame, Rig: rig})
}

// ComposePose quantizes the live RigPose to crisp pixel-art sub-keys and returns a cached GPU sprite.
func (p *PaperDollComposer) ComposePose(spec data.AvatarSpec, pose MotionPose) *ebiten.Image {
	frame := pose.Frame
	if frame == "" {
		frame = "idle"
	}
	blink := 0
	if pose.Rig.Blink {
		blink = 1
	}
	key := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%d",
		spec.Skin, spec.Back, spec.Outfit, spec.Face, spec.Head, spec.HairColor, spec.Weapon, frame, blink)
	if im, ok := p.cache[key]; ok {
		return im
	}
	rgba := ComposePaperDollPoseRGBA(spec, pose)
	eb := ebiten.NewImageFromImage(rgba)
	p.cache[key] = eb
	return eb
}

// ComposePaperDollRGBA renders a high-detail 64x80 curved-anatomy 16-bit pixel sprite for a named frame.
func ComposePaperDollRGBA(spec data.AvatarSpec, frame string) *image.RGBA {
	var rig RigPose
	switch frame {
	case "walk1":
		rig = WalkClip{}.Evaluate(0.5, 0)
	case "walk2":
		rig = WalkClip{}.Evaluate(0.5, 1)
	case "walk_mid":
		rig = WalkClip{}.Evaluate(0.85, 0)
	case "attack":
		rig = AttackClip{}.Evaluate(0.5, 0)
	default:
		rig = IdleClip{}.Evaluate(0.0, 0)
	}
	return ComposePaperDollPoseRGBA(spec, MotionPose{Frame: frame, Rig: rig})
}

// hdCanvas is a 64x80 16-bit pixel-art drawing buffer with curved shaded primitives and automatic
// warm dark-brown (#231B17) 1px pixel outlines — zero crude flat rectangles.
type hdCanvas struct {
	w, h int
	img  *image.RGBA
}

func newHDCanvas(w, h int) *hdCanvas {
	return &hdCanvas{w: w, h: h, img: image.NewRGBA(image.Rect(0, 0, w, h))}
}

func (c *hdCanvas) set(x, y int, col color.RGBA) {
	if x >= 0 && x < c.w && y >= 0 && y < c.h && col.A > 0 {
		c.img.SetRGBA(x, y, col)
	}
}

func (c *hdCanvas) fillEllipse(cx, cy, rx, ry float64, hi, mid, shd color.RGBA) {
	if rx <= 0 || ry <= 0 {
		return
	}
	minX := int(math.Floor(cx - rx - 1))
	maxX := int(math.Ceil(cx + rx + 1))
	minY := int(math.Floor(cy - ry - 1))
	maxY := int(math.Ceil(cy + ry + 1))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			nx := (float64(x) - cx) / rx
			ny := (float64(y) - cy) / ry
			d := nx*nx + ny*ny
			if d <= 1.0 {
				// Top-left 45° 3-tone shading
				light := -nx*0.55 - ny*0.65
				col := mid
				if light > 0.34 {
					col = hi
				} else if light < -0.28 {
					col = shd
				}
				c.set(x, y, col)
			}
		}
	}
}

func (c *hdCanvas) fillCapsule(x0, y0, x1, y1, r float64, hi, mid, shd color.RGBA) {
	minX := int(math.Floor(min(x0, x1) - r - 1))
	maxX := int(math.Ceil(max(x0, x1) + r + 1))
	minY := int(math.Floor(min(y0, y1) - r - 1))
	maxY := int(math.Ceil(max(y0, y1) + r + 1))
	vx, vy := x1-x0, y1-y0
	l2 := vx*vx + vy*vy
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			t := 0.0
			if l2 > 0 {
				t = ((float64(x)-x0)*vx + (float64(y)-y0)*vy) / l2
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
			}
			px, py := x0+t*vx, y0+t*vy
			dx, dy := float64(x)-px, float64(y)-py
			if dx*dx+dy*dy <= r*r {
				light := -(dx+dy)/(r*1.5)
				col := mid
				if light > 0.32 {
					col = hi
				} else if light < -0.30 {
					col = shd
				}
				c.set(x, y, col)
			}
		}
	}
}

func (c *hdCanvas) fillTrapezoid(yTop, yBot int, xTopL, xTopR, xBotL, xBotR float64, hi, mid, shd color.RGBA) {
	if yBot <= yTop {
		return
	}
	for y := yTop; y <= yBot; y++ {
		t := float64(y-yTop) / float64(yBot-yTop)
		xl := xTopL + (xBotL-xTopL)*t
		xr := xTopR + (xBotR-xTopR)*t
		for x := int(math.Round(xl)); x <= int(math.Round(xr)); x++ {
			u := 0.5
			if xr > xl {
				u = (float64(x) - xl) / (xr - xl)
			}
			col := mid
			if u < 0.28 || t < 0.14 {
				col = hi
			} else if u > 0.72 || t > 0.84 {
				col = shd
			}
			c.set(x, y, col)
		}
	}
}

// applyWarmOutline adds a crisp 1px #231B17 pixel-art outline around all opaque pixels.
func (c *hdCanvas) applyWarmOutline(ink color.RGBA) {
	orig := make([]uint8, len(c.img.Pix))
	copy(orig, c.img.Pix)
	alphaAt := func(x, y int) uint8 {
		if x < 0 || x >= c.w || y < 0 || y >= c.h {
			return 0
		}
		return orig[(y*c.w+x)*4+3]
	}
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			if alphaAt(x, y) > 0 {
				continue
			}
			if alphaAt(x-1, y) > 0 || alphaAt(x+1, y) > 0 || alphaAt(x, y-1) > 0 || alphaAt(x, y+1) > 0 {
				c.set(x, y, ink)
			}
		}
	}
}

// ComposePaperDollPoseRGBA renders the 6-layer curved-anatomy 16-bit character on a 64x80 canvas.
func ComposePaperDollPoseRGBA(spec data.AvatarSpec, pose MotionPose) *image.RGBA {
	c := newHDCanvas(64, 80)
	ink := color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	skinHi, skinMid, skinShd := skinRamp(spec.Skin)
	hairHi, hairMid, hairShd := hairRamp(spec.HairColor, spec.Head)
	rig := pose.Rig

	// Convert RigPose part offsets to 64x80 texel coordinates
	tx := func(p PartOffset) float64 { return p.DX * 1.4 }
	ty := func(p PartOffset) float64 { return p.DY * 1.4 }

	torsoX, torsoY := 32.0+tx(rig.Torso), 45.0+ty(rig.Torso)
	headX, headY := 32.0+tx(rig.Head), 25.0+ty(rig.Head)
	lLegX, lLegY := 27.5+tx(rig.LeftLeg), 63.0+ty(rig.LeftLeg)
	rLegX, rLegY := 36.5+tx(rig.RightLeg), 63.0+ty(rig.RightLeg)
	lArmX, lArmY := 21.5+tx(rig.LeftArm), 43.0+ty(rig.LeftArm)
	rArmX, rArmY := 42.5+tx(rig.RightArm), 43.0+ty(rig.RightArm)
	backX, backY := 32.0+tx(rig.Back), 46.0+ty(rig.Back)

	// LAYER 0: Flowing Back Cloak / Cape / Ranger Quiver
	switch spec.Back {
	case "cloak", "crimson_cloak":
		c.fillTrapezoid(int(backY-9), int(backY+22), backX-9, backX+9, backX-15, backX+14,
			color.RGBA{0xB6, 0x42, 0x46, 0xFF}, color.RGBA{0x88, 0x2A, 0x30, 0xFF}, color.RGBA{0x54, 0x18, 0x1E, 0xFF})
	case "green_cloak":
		c.fillTrapezoid(int(backY-9), int(backY+21), backX-9, backX+9, backX-14, backX+13,
			color.RGBA{0x5A, 0x8A, 0x44, 0xFF}, color.RGBA{0x3E, 0x66, 0x30, 0xFF}, color.RGBA{0x26, 0x42, 0x1E, 0xFF})
	case "blue_cloak":
		c.fillTrapezoid(int(backY-9), int(backY+22), backX-9, backX+9, backX-14, backX+14,
			color.RGBA{0x44, 0x6C, 0xA8, 0xFF}, color.RGBA{0x2C, 0x4A, 0x7A, 0xFF}, color.RGBA{0x1B, 0x2F, 0x52, 0xFF})
	case "pack":
		c.fillEllipse(backX-8, backY-1, 6, 8, color.RGBA{0xB4, 0x80, 0x4C, 0xFF}, color.RGBA{0x8A, 0x5C, 0x34, 0xFF}, color.RGBA{0x5A, 0x38, 0x20, 0xFF})
	}

	// LAYER 1: Curved Base Body Mannequin (legs, boots, tapered torso, arms, hands, neck, rounded head)
	bootHi := color.RGBA{0x8A, 0x5A, 0x38, 0xFF}
	bootMid := color.RGBA{0x5E, 0x3C, 0x24, 0xFF}
	bootShd := color.RGBA{0x3B, 0x24, 0x16, 0xFF}
	pantHi := color.RGBA{0x6E, 0x66, 0x5C, 0xFF}
	pantMid := color.RGBA{0x4E, 0x48, 0x42, 0xFF}
	pantShd := color.RGBA{0x34, 0x30, 0x2C, 0xFF}

	// Left & Right Legs + Cuffed Medieval Boots
	c.fillCapsule(torsoX-4.5, torsoY+10, lLegX, lLegY+2, 3.8, pantHi, pantMid, pantShd)
	c.fillCapsule(torsoX+4.5, torsoY+10, rLegX, rLegY+2, 3.8, pantHi, pantMid, pantShd)
	c.fillCapsule(lLegX, lLegY+4, lLegX-0.5, lLegY+12, 4.2, bootHi, bootMid, bootShd)
	c.fillCapsule(rLegX, rLegY+4, rLegX+0.5, rLegY+12, 4.2, bootHi, bootMid, bootShd)
	c.fillEllipse(lLegX-1, lLegY+13.5, 4.8, 2.5, bootHi, bootMid, bootShd)
	c.fillEllipse(rLegX+1, rLegY+13.5, 4.8, 2.5, bootHi, bootMid, bootShd)

	// Bare Arms + Rounded Hands
	c.fillCapsule(torsoX-9, torsoY-5, lArmX, lArmY+10, 3.3, skinHi, skinMid, skinShd)
	c.fillCapsule(torsoX+9, torsoY-5, rArmX, rArmY+10, 3.3, skinHi, skinMid, skinShd)
	c.fillEllipse(lArmX, lArmY+11.5, 3.4, 3.2, skinHi, skinMid, skinShd)
	c.fillEllipse(rArmX, rArmY+11.5, 3.4, 3.2, skinHi, skinMid, skinShd)

	// Tapered Anatomical Torso + Neck
	c.fillTrapezoid(int(torsoY-9), int(torsoY+11), torsoX-8.5, torsoX+8.5, torsoX-7, torsoX+7, skinHi, skinMid, skinShd)
	c.fillCapsule(torsoX, torsoY-12, headX, headY+9, 3.6, skinHi, skinMid, skinShd)

	// LAYER 2: Detailed 3-Tone Medieval Outfit / Armor
	drawOutfitLayer(c, spec.Outfit, torsoX, torsoY, lArmX, lArmY, rArmX, rArmY)

	// Rounded Chibi-Medieval Head + Ears + Rosy Cheek Highlights
	c.fillEllipse(headX-10.5, headY+1, 2.6, 3.2, skinHi, skinMid, skinShd)
	c.fillEllipse(headX+10.5, headY+1, 2.6, 3.2, skinHi, skinMid, skinShd)
	c.fillEllipse(headX, headY, 11.2, 10.6, skinHi, skinMid, skinShd)
	// Subtle warm cheek blush
	blush := color.RGBA{0xE8, 0x98, 0x86, 0xFF}
	c.set(int(headX-6), int(headY+3), blush)
	c.set(int(headX-5), int(headY+3), blush)
	c.set(int(headX+5), int(headY+3), blush)
	c.set(int(headX+6), int(headY+3), blush)

	// LAYER 3: Expressive 16-Bit Face (Eyes, Catchlights, Eyebrows, Mouth, Beards, Spectacles)
	drawFaceLayer(c, spec.Face, headX+tx(rig.Face)-tx(rig.Head), headY+ty(rig.Face)-ty(rig.Head), rig.Blink, ink, hairMid, hairShd)

	// LAYER 4: Voluminous Curved Hairstyles & Sculpted Medieval Headgear
	drawHeadLayer(c, spec.Head, headX, headY, hairHi, hairMid, hairShd)

	// LAYER 5: Detailed Weapons & Held Props (articulated with RigPose.Weapon)
	wx, wy := rArmX+tx(rig.Weapon)-tx(rig.RightArm), rArmY+10+ty(rig.Weapon)-ty(rig.RightArm)
	drawWeaponLayer(c, spec.Weapon, wx, wy, lArmX, lArmY+10)

	// Final Crisp 1px Warm Dark Brown (#231B17) Pixel-Art Master Outline
	c.applyWarmOutline(ink)
	return c.img
}

func drawOutfitLayer(c *hdCanvas, outfit string, tx, ty, lax, lay, rax, ray float64) {
	goldHi := color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}
	goldMid := color.RGBA{0xC8, 0x92, 0x2E, 0xFF}
	goldShd := color.RGBA{0x8A, 0x5C, 0x1A, 0xFF}
	beltHi := color.RGBA{0x84, 0x52, 0x30, 0xFF}
	beltMid := color.RGBA{0x5A, 0x36, 0x1E, 0xFF}
	beltShd := color.RGBA{0x3A, 0x22, 0x14, 0xFF}

	switch outfit {
	case "knight_plate":
		stHi, stMid, stShd := color.RGBA{0xD6, 0xE2, 0xEE, 0xFF}, color.RGBA{0x98, 0xA8, 0xBA, 0xFF}, color.RGBA{0x5E, 0x6C, 0x7E, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+12), tx-10, tx+10, tx-9, tx+9, stHi, stMid, stShd)
		// Royal blue surcoat sash & steel pauldrons
		c.fillTrapezoid(int(ty+5), int(ty+16), tx-8, tx+8, tx-10, tx+10, color.RGBA{0x42, 0x6A, 0xA8, 0xFF}, color.RGBA{0x2A, 0x48, 0x7C, 0xFF}, color.RGBA{0x1B, 0x2E, 0x52, 0xFF})
		c.fillEllipse(tx-10.5, ty-6, 4.6, 4.0, stHi, stMid, stShd)
		c.fillEllipse(tx+10.5, ty-6, 4.6, 4.0, stHi, stMid, stShd)
		c.fillCapsule(tx-9, ty-4, lax, lay+6, 3.6, stHi, stMid, stShd)
		c.fillCapsule(tx+9, ty-4, rax, ray+6, 3.6, stHi, stMid, stShd)
		c.fillTrapezoid(int(ty+3), int(ty+6), tx-9, tx+9, tx-9, tx+9, beltHi, beltMid, beltShd)
		c.fillEllipse(tx, ty+4.5, 2.5, 2.0, goldHi, goldMid, goldShd)
	case "archer_tunic":
		gHi, gMid, gShd := color.RGBA{0x6E, 0x9C, 0x48, 0xFF}, color.RGBA{0x48, 0x72, 0x30, 0xFF}, color.RGBA{0x2E, 0x4C, 0x1E, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+14), tx-9.5, tx+9.5, tx-10.5, tx+10.5, gHi, gMid, gShd)
		c.fillCapsule(tx-9, ty-5, lax, lay+5, 3.5, gHi, gMid, gShd)
		c.fillCapsule(tx+9, ty-5, rax, ray+5, 3.5, gHi, gMid, gShd)
		// Leather chest baldric & belt
		c.fillCapsule(tx-7, ty-9, tx+7, ty+6, 1.8, beltHi, beltMid, beltShd)
		c.fillTrapezoid(int(ty+4), int(ty+7), tx-9.5, tx+9.5, tx-9.5, tx+9.5, beltHi, beltMid, beltShd)
		c.fillEllipse(tx, ty+5.5, 2.2, 1.8, goldHi, goldMid, goldShd)
	case "merchant_coat":
		cHi, cMid, cShd := color.RGBA{0xB6, 0x52, 0x48, 0xFF}, color.RGBA{0x88, 0x34, 0x30, 0xFF}, color.RGBA{0x5A, 0x1E, 0x1E, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+16), tx-10, tx+10, tx-11.5, tx+11.5, cHi, cMid, cShd)
		c.fillTrapezoid(int(ty-9), int(ty+13), tx-3.5, tx+3.5, tx-4, tx+4, color.RGBA{0xF2, 0xEA, 0xD8, 0xFF}, color.RGBA{0xDC, 0xCE, 0xB4, 0xFF}, color.RGBA{0xB8, 0xA6, 0x8A, 0xFF})
		c.fillCapsule(tx-9, ty-5, lax, lay+7, 3.7, cHi, cMid, cShd)
		c.fillCapsule(tx+9, ty-5, rax, ray+7, 3.7, cHi, cMid, cShd)
		c.fillTrapezoid(int(ty+4), int(ty+7), tx-10, tx+10, tx-10, tx+10, beltHi, beltMid, beltShd)
		c.fillEllipse(tx, ty+5.5, 2.4, 2.0, goldHi, goldMid, goldShd)
	case "mage_robe":
		mHi, mMid, mShd := color.RGBA{0x4E, 0x62, 0xA8, 0xFF}, color.RGBA{0x32, 0x42, 0x7E, 0xFF}, color.RGBA{0x1E, 0x28, 0x54, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+22), tx-10, tx+10, tx-13, tx+13, mHi, mMid, mShd)
		c.fillTrapezoid(int(ty-9), int(ty+21), tx-2.5, tx+2.5, tx-3.5, tx+3.5, goldHi, goldMid, goldShd)
		c.fillCapsule(tx-9, ty-5, lax, lay+8, 3.9, mHi, mMid, mShd)
		c.fillCapsule(tx+9, ty-5, rax, ray+8, 3.9, mHi, mMid, mShd)
	case "miller_tunic":
		lHi, lMid, lShd := color.RGBA{0xF4, 0xEE, 0xDC, 0xFF}, color.RGBA{0xDC, 0xD0, 0xB4, 0xFF}, color.RGBA{0xB6, 0xA4, 0x86, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+14), tx-9.5, tx+9.5, tx-10.5, tx+10.5, lHi, lMid, lShd)
		c.fillCapsule(tx-9, ty-5, lax, lay+5, 3.6, lHi, lMid, lShd)
		c.fillCapsule(tx+9, ty-5, rax, ray+5, 3.6, lHi, lMid, lShd)
		c.fillTrapezoid(int(ty+4), int(ty+7), tx-9.5, tx+9.5, tx-9.5, tx+9.5, beltHi, beltMid, beltShd)
		c.fillEllipse(tx, ty+5.5, 2.2, 1.8, goldHi, goldMid, goldShd)
	case "smith_apron":
		sHi, sMid, sShd := color.RGBA{0x5A, 0x54, 0x50, 0xFF}, color.RGBA{0x3E, 0x3A, 0x38, 0xFF}, color.RGBA{0x2A, 0x26, 0x24, 0xFF}
		aHi, aMid, aShd := color.RGBA{0xA4, 0x6C, 0x42, 0xFF}, color.RGBA{0x78, 0x4A, 0x2C, 0xFF}, color.RGBA{0x4E, 0x2E, 0x1A, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+12), tx-10, tx+10, tx-9.5, tx+9.5, sHi, sMid, sShd)
		c.fillTrapezoid(int(ty-5), int(ty+17), tx-7.5, tx+7.5, tx-9, tx+9, aHi, aMid, aShd)
		c.fillCapsule(tx-5, ty-10, tx-5, ty-4, 1.4, aHi, aMid, aShd)
		c.fillCapsule(tx+5, ty-10, tx+5, ty-4, 1.4, aHi, aMid, aShd)
		c.fillEllipse(tx-5, ty-4, 1.3, 1.3, goldHi, goldMid, goldShd)
		c.fillEllipse(tx+5, ty-4, 1.3, 1.3, goldHi, goldMid, goldShd)
	case "captain_coat":
		nHi, nMid, nShd := color.RGBA{0x36, 0x54, 0x80, 0xFF}, color.RGBA{0x22, 0x38, 0x58, 0xFF}, color.RGBA{0x15, 0x24, 0x3A, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+17), tx-10.5, tx+10.5, tx-12, tx+12, nHi, nMid, nShd)
		c.fillTrapezoid(int(ty-9), int(ty+6), tx-3.5, tx+3.5, tx-3, tx+3, color.RGBA{0xF0, 0xE8, 0xD4, 0xFF}, color.RGBA{0xDC, 0xD0, 0xB8, 0xFF}, color.RGBA{0xB8, 0xAA, 0x92, 0xFF})
		c.fillEllipse(tx, ty-5, 2.2, 3.0, color.RGBA{0xD6, 0x4C, 0x50, 0xFF}, color.RGBA{0xA8, 0x32, 0x36, 0xFF}, color.RGBA{0x6E, 0x1E, 0x22, 0xFF})
		c.fillEllipse(tx-10, ty-8, 4.0, 2.4, goldHi, goldMid, goldShd)
		c.fillEllipse(tx+10, ty-8, 4.0, 2.4, goldHi, goldMid, goldShd)
		c.fillCapsule(tx-9, ty-5, lax, lay+7, 3.8, nHi, nMid, nShd)
		c.fillCapsule(tx+9, ty-5, rax, ray+7, 3.8, nHi, nMid, nShd)
	case "scholar_robe":
		pHi, pMid, pShd := color.RGBA{0x86, 0x40, 0x7A, 0xFF}, color.RGBA{0x5A, 0x28, 0x52, 0xFF}, color.RGBA{0x3A, 0x18, 0x36, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+21), tx-10, tx+10, tx-12.5, tx+12.5, pHi, pMid, pShd)
		c.fillTrapezoid(int(ty-9), int(ty+20), tx-3.5, tx+3.5, tx-4.5, tx+4.5, color.RGBA{0xF2, 0xEA, 0xD8, 0xFF}, color.RGBA{0xDC, 0xCE, 0xB4, 0xFF}, color.RGBA{0xB8, 0xA6, 0x8A, 0xFF})
		c.fillCapsule(tx-4, ty-9, tx-5, ty+19, 1.3, goldHi, goldMid, goldShd)
		c.fillCapsule(tx+4, ty-9, tx+5, ty+19, 1.3, goldHi, goldMid, goldShd)
		c.fillCapsule(tx-9, ty-5, lax, lay+8, 3.9, pHi, pMid, pShd)
		c.fillCapsule(tx+9, ty-5, rax, ray+8, 3.9, pHi, pMid, pShd)
	default:
		gHi, gMid, gShd := color.RGBA{0x82, 0x9C, 0x62, 0xFF}, color.RGBA{0x5C, 0x74, 0x44, 0xFF}, color.RGBA{0x3C, 0x4E, 0x2C, 0xFF}
		c.fillTrapezoid(int(ty-10), int(ty+14), tx-9.5, tx+9.5, tx-10, tx+10, gHi, gMid, gShd)
		c.fillCapsule(tx-9, ty-5, lax, lay+5, 3.5, gHi, gMid, gShd)
		c.fillCapsule(tx+9, ty-5, rax, ray+5, 3.5, gHi, gMid, gShd)
	}
}

func drawFaceLayer(c *hdCanvas, face string, hx, hy float64, blink bool, ink, hairMid, hairShd color.RGBA) {
	exL, exR, ey := int(math.Round(hx-4.5)), int(math.Round(hx+4.5)), int(math.Round(hy+1))
	white := color.RGBA{0xFF, 0xFD, 0xF5, 0xFF}
	iris := color.RGBA{0x44, 0x32, 0x28, 0xFF}

	// Expressive 16-bit eyes with specular catchlight (or gentle closed curve on Blink)
	if blink {
		for dx := -1; dx <= 1; dx++ {
			c.set(exL+dx, ey+1, ink)
			c.set(exR+dx, ey+1, ink)
		}
	} else {
		for _, ex := range []int{exL, exR} {
			c.set(ex-1, ey, white)
			c.set(ex, ey, ink)
			c.set(ex+1, ey, ink)
			c.set(ex-1, ey+1, white)
			c.set(ex, ey+1, iris)
			c.set(ex+1, ey+1, ink)
			c.set(ex, ey+2, ink)
			c.set(ex, ey, white) // lively top catchlight
		}
	}

	// Eyebrows & mouth expression
	browCol := hairShd
	switch face {
	case "determined":
		c.set(exL-1, ey-2, browCol)
		c.set(exL, ey-2, browCol)
		c.set(exL+1, ey-1, browCol)
		c.set(exR+1, ey-2, browCol)
		c.set(exR, ey-2, browCol)
		c.set(exR-1, ey-1, browCol)
		for dx := -1; dx <= 1; dx++ {
			c.set(int(hx)+dx, int(hy+6), ink)
		}
	case "cheerful":
		for dx := -1; dx <= 1; dx++ {
			c.set(exL+dx, ey-2, browCol)
			c.set(exR+dx, ey-2, browCol)
		}
		c.set(int(hx)-2, int(hy+5), ink)
		c.set(int(hx)-1, int(hy+6), ink)
		c.set(int(hx), int(hy+6), ink)
		c.set(int(hx)+1, int(hy+6), ink)
		c.set(int(hx)+2, int(hy+5), ink)
	case "white_beard":
		wHi, wMid, wShd := color.RGBA{0xFF, 0xFC, 0xF4, 0xFF}, color.RGBA{0xE2, 0xDC, 0xD0, 0xFF}, color.RGBA{0xB6, 0xAE, 0xA0, 0xFF}
		for dx := -2; dx <= 1; dx++ {
			c.set(exL+dx, ey-2, wMid)
			c.set(exR-dx, ey-2, wMid)
		}
		c.fillEllipse(hx, hy+7.5, 8.8, 5.2, wHi, wMid, wShd)
		c.fillEllipse(hx, hy+5.2, 6.2, 2.2, wHi, wHi, wMid)
	case "brown_beard":
		bHi, bMid, bShd := color.RGBA{0x7C, 0x52, 0x36, 0xFF}, color.RGBA{0x58, 0x36, 0x22, 0xFF}, color.RGBA{0x38, 0x20, 0x14, 0xFF}
		for dx := -2; dx <= 1; dx++ {
			c.set(exL+dx, ey-2, bShd)
			c.set(exR-dx, ey-2, bShd)
		}
		c.fillEllipse(hx, hy+7.8, 9.2, 5.6, bHi, bMid, bShd)
		c.fillEllipse(hx, hy+5.2, 6.5, 2.2, bHi, bMid, bShd)
	case "mustache":
		mHi, mMid, mShd := color.RGBA{0xCC, 0xC8, 0xBE, 0xFF}, color.RGBA{0x86, 0x82, 0x7E, 0xFF}, color.RGBA{0x56, 0x52, 0x4E, 0xFF}
		for dx := -1; dx <= 1; dx++ {
			c.set(exL+dx, ey-2, mShd)
			c.set(exR+dx, ey-2, mShd)
		}
		c.fillEllipse(hx-3, hy+5.5, 4.2, 1.8, mHi, mMid, mShd)
		c.fillEllipse(hx+3, hy+5.5, 4.2, 1.8, mHi, mMid, mShd)
	case "spectacles":
		brass := color.RGBA{0xD6, 0xA2, 0x38, 0xFF}
		lens := color.RGBA{0xC8, 0xE8, 0xF4, 0xFF}
		for _, ex := range []int{exL, exR} {
			for dy := -2; dy <= 3; dy++ {
				for dx := -2; dx <= 2; dx++ {
					if dx*dx+dy*dy <= 6 && dx*dx+dy*dy >= 3 {
						c.set(ex+dx, ey+dy, brass)
					} else if dx == -1 && dy == -1 {
						c.set(ex+dx, ey+dy, lens)
					}
				}
			}
		}
		c.set(int(hx)-1, ey, brass)
		c.set(int(hx), ey, brass)
		c.set(int(hx)+1, ey, brass)
		c.fillEllipse(hx, hy+8.5, 3.6, 2.4, color.RGBA{0xDC, 0xD8, 0xD0, 0xFF}, color.RGBA{0xAE, 0xAA, 0xA2, 0xFF}, color.RGBA{0x7C, 0x78, 0x72, 0xFF})
	default: // "calm"
		for dx := -1; dx <= 1; dx++ {
			c.set(exL+dx, ey-2, browCol)
			c.set(exR+dx, ey-2, browCol)
		}
		c.set(int(hx)-1, int(hy+5.5), ink)
		c.set(int(hx), int(hy+6), ink)
		c.set(int(hx)+1, int(hy+5.5), ink)
	}
	_ = hairMid
}

func drawHeadLayer(c *hdCanvas, head string, hx, hy float64, hi, mid, shd color.RGBA) {
	goldHi, goldMid, goldShd := color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}, color.RGBA{0xC8, 0x92, 0x2E, 0xFF}, color.RGBA{0x8A, 0x5C, 0x1A, 0xFF}

	switch head {
	case "long_wave":
		// Flowing side locks + full curved crown + bangs
		c.fillCapsule(hx-10, hy-2, hx-11.5, hy+12, 3.5, hi, mid, shd)
		c.fillCapsule(hx+10, hy-2, hx+11.5, hy+12, 3.5, hi, mid, shd)
		c.fillEllipse(hx, hy-6.5, 12.2, 6.8, hi, mid, shd)
		c.fillEllipse(hx-5, hy-3.5, 4.5, 3.0, hi, mid, shd)
		c.fillEllipse(hx+5, hy-3.5, 4.5, 3.0, hi, mid, shd)
	case "ponytail":
		c.fillCapsule(hx+10, hy-5, hx+15, hy+7, 3.4, hi, mid, shd)
		c.fillEllipse(hx, hy-6.5, 11.8, 6.5, hi, mid, shd)
		c.fillEllipse(hx-5, hy-3.5, 4.2, 2.8, hi, mid, shd)
		c.fillEllipse(hx+5, hy-3.5, 4.2, 2.8, hi, mid, shd)
	case "straw_hat":
		sHi, sMid, sShd := color.RGBA{0xF4, 0xD4, 0x82, 0xFF}, color.RGBA{0xD6, 0xAC, 0x56, 0xFF}, color.RGBA{0x9E, 0x76, 0x32, 0xFF}
		c.fillEllipse(hx, hy-6.5, 17.5, 4.2, sHi, sMid, sShd)
		c.fillEllipse(hx, hy-11.5, 10.5, 6.0, sHi, sMid, sShd)
		c.fillTrapezoid(int(hy-9), int(hy-7), hx-10.5, hx+10.5, hx-11, hx+11, color.RGBA{0xB6, 0x42, 0x42, 0xFF}, color.RGBA{0x88, 0x2C, 0x2E, 0xFF}, color.RGBA{0x5A, 0x1A, 0x1E, 0xFF})
	case "iron_helm":
		stHi, stMid, stShd := color.RGBA{0xDC, 0xE6, 0xF2, 0xFF}, color.RGBA{0x9A, 0xAA, 0xBC, 0xFF}, color.RGBA{0x5E, 0x6C, 0x7E, 0xFF}
		c.fillEllipse(hx, hy-7.5, 12.6, 8.2, stHi, stMid, stShd)
		c.fillTrapezoid(int(hy-5), int(hy-2), hx-12, hx+12, hx-12.5, hx+12.5, goldHi, goldMid, goldShd)
		// Crimson knight plume crest
		c.fillEllipse(hx, hy-16.5, 4.0, 4.5, color.RGBA{0xE0, 0x56, 0x5A, 0xFF}, color.RGBA{0xB0, 0x32, 0x38, 0xFF}, color.RGBA{0x72, 0x1E, 0x24, 0xFF})
	case "ranger_hood":
		gHi, gMid, gShd := color.RGBA{0x6E, 0x9C, 0x48, 0xFF}, color.RGBA{0x48, 0x72, 0x30, 0xFF}, color.RGBA{0x2E, 0x4C, 0x1E, 0xFF}
		c.fillEllipse(hx, hy-6.5, 13.0, 8.0, gHi, gMid, gShd)
		c.fillCapsule(hx-11, hy-4, hx-11, hy+6, 3.0, gHi, gMid, gShd)
		c.fillCapsule(hx+11, hy-4, hx+11, hy+6, 3.0, gHi, gMid, gShd)
		c.fillCapsule(hx+9, hy-11, hx+16, hy-16, 1.8, color.RGBA{0xF0, 0x68, 0x52, 0xFF}, color.RGBA{0xC6, 0x3E, 0x34, 0xFF}, color.RGBA{0x88, 0x24, 0x20, 0xFF}) // feather
	case "tricorn_hat":
		nHi, nMid, nShd := color.RGBA{0x36, 0x54, 0x80, 0xFF}, color.RGBA{0x22, 0x38, 0x58, 0xFF}, color.RGBA{0x15, 0x24, 0x3A, 0xFF}
		c.fillEllipse(hx, hy-7.5, 16.0, 4.5, nHi, nMid, nShd)
		c.fillEllipse(hx, hy-12.0, 10.5, 5.8, nHi, nMid, nShd)
		c.fillCapsule(hx-13, hy-8, hx+13, hy-8, 1.2, goldHi, goldMid, goldShd)
	case "wizard_hat":
		mHi, mMid, mShd := color.RGBA{0x54, 0x6A, 0xB6, 0xFF}, color.RGBA{0x34, 0x46, 0x86, 0xFF}, color.RGBA{0x20, 0x2C, 0x5A, 0xFF}
		c.fillEllipse(hx, hy-6.5, 17.0, 3.8, mHi, mMid, mShd)
		c.fillTrapezoid(int(hy-22), int(hy-7), hx+2, hx+5, hx-10, hx+10, mHi, mMid, mShd)
		c.fillTrapezoid(int(hy-9), int(hy-7), hx-10, hx+10, hx-10.5, hx+10.5, goldHi, goldMid, goldShd)
	case "scholar_cap":
		pHi, pMid, pShd := color.RGBA{0x8A, 0x44, 0x7E, 0xFF}, color.RGBA{0x60, 0x2C, 0x58, 0xFF}, color.RGBA{0x3E, 0x1A, 0x3A, 0xFF}
		c.fillEllipse(hx-10, hy-1, 2.8, 5.0, color.RGBA{0xD6, 0xD2, 0xCA, 0xFF}, color.RGBA{0xAA, 0xA6, 0x9E, 0xFF}, color.RGBA{0x7C, 0x78, 0x72, 0xFF})
		c.fillEllipse(hx+10, hy-1, 2.8, 5.0, color.RGBA{0xD6, 0xD2, 0xCA, 0xFF}, color.RGBA{0xAA, 0xA6, 0x9E, 0xFF}, color.RGBA{0x7C, 0x78, 0x72, 0xFF})
		c.fillEllipse(hx, hy-8.5, 12.2, 6.2, pHi, pMid, pShd)
		c.fillCapsule(hx-10, hy-5.5, hx+10, hy-5.5, 1.2, goldHi, goldMid, goldShd)
	default: // "short_cut" / "short_brown"
		c.fillEllipse(hx, hy-6.5, 12.0, 6.8, hi, mid, shd)
		c.fillEllipse(hx-9.5, hy-2, 3.2, 4.6, hi, mid, shd)
		c.fillEllipse(hx+9.5, hy-2, 3.2, 4.6, hi, mid, shd)
		c.fillEllipse(hx-4, hy-4, 4.2, 2.6, hi, mid, shd)
		c.fillEllipse(hx+4, hy-4, 4.2, 2.6, hi, mid, shd)
	}
}

func drawWeaponLayer(c *hdCanvas, weapon string, rx, ry, lx, ly float64) {
	stHi, stMid, stShd := color.RGBA{0xE8, 0xF0, 0xF8, 0xFF}, color.RGBA{0xA4, 0xB2, 0xC2, 0xFF}, color.RGBA{0x64, 0x72, 0x84, 0xFF}
	wdHi, wdMid, wdShd := color.RGBA{0xB6, 0x80, 0x4E, 0xFF}, color.RGBA{0x84, 0x56, 0x32, 0xFF}, color.RGBA{0x52, 0x34, 0x1E, 0xFF}
	gdHi, gdMid, gdShd := color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}, color.RGBA{0xC8, 0x92, 0x2E, 0xFF}, color.RGBA{0x8A, 0x5C, 0x1A, 0xFF}

	switch weapon {
	case "knight_sword":
		// Steel broadsword held upward + heater shield on left hand
		c.fillCapsule(rx+2, ry, rx+5, ry-22, 2.0, stHi, stMid, stShd)
		c.fillCapsule(rx-2, ry-2, rx+7, ry-2, 1.4, gdHi, gdMid, gdShd)
		c.fillTrapezoid(int(ly-6), int(ly+8), lx-6, lx+3, lx-3, lx+1, color.RGBA{0x44, 0x72, 0xB4, 0xFF}, color.RGBA{0x2C, 0x4E, 0x86, 0xFF}, color.RGBA{0x1C, 0x32, 0x58, 0xFF})
		c.fillEllipse(lx-1.5, ly, 2.0, 2.0, gdHi, gdMid, gdShd)
	case "archer_bow":
		// Curved recurve wooden bow
		c.fillCapsule(rx+2, ry-14, rx+7, ry-4, 1.6, wdHi, wdMid, wdShd)
		c.fillCapsule(rx+7, ry-4, rx+7, ry+4, 1.6, wdHi, wdMid, wdShd)
		c.fillCapsule(rx+7, ry+4, rx+2, ry+14, 1.6, wdHi, wdMid, wdShd)
		for y := int(ry - 13); y <= int(ry+13); y++ {
			c.set(int(rx+2), y, color.RGBA{0xE8, 0xE0, 0xCC, 0xFF})
		}
	case "merchant_dagger":
		c.fillCapsule(rx+2, ry, rx+8, ry-10, 1.7, stHi, stMid, stShd)
		c.fillCapsule(rx, ry-1, rx+5, ry+1, 1.2, gdHi, gdMid, gdShd)
	case "mage_staff":
		c.fillCapsule(rx+3, ry+14, rx+4, ry-22, 1.6, wdHi, wdMid, wdShd)
		c.fillEllipse(rx+4, ry-25, 4.4, 4.4, color.RGBA{0x9E, 0xF0, 0xFF, 0xFF}, color.RGBA{0x4A, 0xB6, 0xE6, 0xFF}, color.RGBA{0x26, 0x6E, 0xA8, 0xFF})
	case "wheat_sack":
		c.fillEllipse(rx+4, ry+1, 6.5, 7.5, color.RGBA{0xDF, 0xC2, 0x8A, 0xFF}, color.RGBA{0xB8, 0x98, 0x62, 0xFF}, color.RGBA{0x86, 0x6C, 0x42, 0xFF})
		c.fillEllipse(rx+4, ry-6.5, 3.6, 2.2, gdHi, gdMid, gdShd)
	case "forge_hammer":
		c.fillCapsule(rx+3, ry+8, rx+5, ry-14, 1.6, wdHi, wdMid, wdShd)
		c.fillTrapezoid(int(ry-20), int(ry-12), rx-1, rx+11, rx-1, rx+11, stHi, stMid, stShd)
	case "spyglass":
		c.fillCapsule(rx+1, ry, rx+11, ry-5, 2.0, gdHi, gdMid, gdShd)
		c.fillEllipse(rx+11.5, ry-5.5, 1.8, 1.8, color.RGBA{0x9E, 0xE8, 0xFA, 0xFF}, color.RGBA{0x52, 0xA8, 0xCC, 0xFF}, color.RGBA{0x2E, 0x68, 0x88, 0xFF})
	case "tome":
		c.fillTrapezoid(int(ry-7), int(ry+6), rx-1, rx+10, rx-1, rx+10, color.RGBA{0xB6, 0x44, 0x4A, 0xFF}, color.RGBA{0x86, 0x2A, 0x32, 0xFF}, color.RGBA{0x56, 0x18, 0x20, 0xFF})
		c.fillCapsule(rx+1, ry-6, rx+1, ry+5, 1.2, gdHi, gdMid, gdShd)
	}
}

func skinRamp(skin string) (hi, mid, shd color.RGBA) {
	switch skin {
	case "light":
		return color.RGBA{0xFD, 0xDF, 0xC2, 0xFF}, color.RGBA{0xF2, 0xC8, 0xA4, 0xFF}, color.RGBA{0xCA, 0x98, 0x74, 0xFF}
	case "tan":
		return color.RGBA{0xE2, 0xAE, 0x82, 0xFF}, color.RGBA{0xC8, 0x8E, 0x64, 0xFF}, color.RGBA{0x98, 0x64, 0x42, 0xFF}
	case "bronze":
		return color.RGBA{0xB8, 0x80, 0x5A, 0xFF}, color.RGBA{0x94, 0x60, 0x40, 0xFF}, color.RGBA{0x66, 0x3E, 0x28, 0xFF}
	default: // "warm"
		return color.RGBA{0xF8, 0xD2, 0xAC, 0xFF}, color.RGBA{0xE8, 0xB8, 0x8E, 0xFF}, color.RGBA{0xBE, 0x88, 0x62, 0xFF}
	}
}

func hairRamp(hairColor, head string) (hi, mid, shd color.RGBA) {
	switch hairColor {
	case "black":
		return color.RGBA{0x52, 0x4E, 0x58, 0xFF}, color.RGBA{0x34, 0x30, 0x38, 0xFF}, color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	case "blonde":
		return color.RGBA{0xF8, 0xDC, 0x84, 0xFF}, color.RGBA{0xDC, 0xB0, 0x50, 0xFF}, color.RGBA{0xA4, 0x78, 0x2C, 0xFF}
	case "silver":
		return color.RGBA{0xF2, 0xF0, 0xEC, 0xFF}, color.RGBA{0xC6, 0xC2, 0xBC, 0xFF}, color.RGBA{0x8A, 0x86, 0x82, 0xFF}
	case "auburn":
		return color.RGBA{0xC8, 0x66, 0x42, 0xFF}, color.RGBA{0x96, 0x42, 0x28, 0xFF}, color.RGBA{0x62, 0x28, 0x18, 0xFF}
	default: // "brown"
		_ = head
		return color.RGBA{0x8A, 0x5C, 0x3A, 0xFF}, color.RGBA{0x62, 0x3E, 0x26, 0xFF}, color.RGBA{0x3E, 0x24, 0x16, 0xFF}
	}
}

// DefaultClassAvatar returns the default Paper-Doll AvatarSpec for each playable medieval class,
// customized by skin, face, hair style, and hair color, and dynamically reflecting equipped gear.
func DefaultClassAvatar(classID, skin, face, head, hairColor string) data.AvatarSpec {
	spec := data.AvatarSpec{
		Skin:      skin,
		Face:      face,
		Head:      head,
		HairColor: hairColor,
	}
	if spec.Skin == "" {
		spec.Skin = "warm"
	}
	if spec.Face == "" {
		spec.Face = "calm"
	}
	if spec.HairColor == "" {
		spec.HairColor = "brown"
	}
	switch classID {
	case "knight":
		spec.Back = "crimson_cloak"
		spec.Outfit = "knight_plate"
		spec.Weapon = "knight_sword"
		if spec.Head == "" {
			spec.Head = "iron_helm"
		}
	case "archer":
		spec.Back = "green_cloak"
		spec.Outfit = "archer_tunic"
		spec.Weapon = "archer_bow"
		if spec.Head == "" {
			spec.Head = "ranger_hood"
		}
	case "merchant":
		spec.Back = "pack"
		spec.Outfit = "merchant_coat"
		spec.Weapon = "merchant_dagger"
		if spec.Head == "" {
			spec.Head = "short_cut"
		}
	case "mage":
		spec.Back = "blue_cloak"
		spec.Outfit = "mage_robe"
		spec.Weapon = "mage_staff"
		if spec.Head == "" {
			spec.Head = "wizard_hat"
		}
	default:
		spec.Outfit = "archer_tunic"
		spec.Weapon = "knight_sword"
	}
	return spec
}
