package gfx

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
)

// Canonical HD Paper-Doll dimensions matching our Nano-Banana 16-bit hero sprite sheets.
const (
	PaperDollW = 128
	PaperDollH = 160
)

// PaperDollComposer combines fitted sprites and pixel features, retaining the original layer fallback.
// It loads modular 128x160 HD pixel-art PNG layers from assets/sprites/paperdoll/{body,back,outfit,face,head,weapon}/
// and composites them in Z-order driven by RigPose from MotionController.
// Until all modular PNG part sheets are present, it cleanly falls back to the embedded Nano-Banana HD sprites.
type PaperDollComposer struct {
	atelier *atelier
	assets  *Assets
	bodies  map[string]*ebiten.Image // "idle", "walk1", "walk_mid", "walk2", "attack"
	backs   map[string]*ebiten.Image
	outfits map[string]*ebiten.Image
	faces   map[string]*ebiten.Image
	heads   map[string]*ebiten.Image
	weapons map[string]*ebiten.Image
	cache   map[string]*ebiten.Image
}

func NewPaperDollComposer(assets *Assets) *PaperDollComposer {
	p := &PaperDollComposer{
		assets:  assets,
		bodies:  make(map[string]*ebiten.Image),
		backs:   make(map[string]*ebiten.Image),
		outfits: make(map[string]*ebiten.Image),
		faces:   make(map[string]*ebiten.Image),
		heads:   make(map[string]*ebiten.Image),
		weapons: make(map[string]*ebiten.Image),
		cache:   make(map[string]*ebiten.Image),
	}
	p.atelier = loadAtelier()
	p.loadEmbeddedParts()
	return p
}

func (p *PaperDollComposer) loadEmbeddedParts() {
	loadDir := func(sub string, dst map[string]*ebiten.Image) {
		entries, err := assetsFS.ReadDir("assets/sprites/paperdoll/" + sub)
		if err != nil {
			return
		}
		for _, ent := range entries {
			if ent.IsDir() {
				continue
			}
			name := ent.Name()
			if len(name) <= 4 || name[len(name)-4:] != ".png" {
				continue
			}
			id := name[:len(name)-4]
			if im := loadOptionalPNG("assets/sprites/paperdoll/" + sub + "/" + name); im != nil {
				dst[id] = im
			}
		}
	}
	loadDir("body", p.bodies)
	loadDir("back", p.backs)
	loadDir("outfit", p.outfits)
	loadDir("face", p.faces)
	loadDir("head", p.heads)
	loadDir("weapon", p.weapons)
}

// HasModularBody reports whether the HD PNG base body part sheets are installed and active.
func (p *PaperDollComposer) HasModularBody() bool {
	return p != nil && p.bodies["base_idle"] != nil
}

// PaperDollRenderer binds an AvatarSpec (and optional class fallback ID) to PaperDollComposer
// and implements the CharacterRenderer interface.
type PaperDollRenderer struct {
	Composer        *PaperDollComposer
	Spec            data.AvatarSpec
	FallbackClassID string
}

func (r *PaperDollRenderer) Render(pose MotionPose) *ebiten.Image {
	if r == nil || r.Composer == nil {
		return nil
	}
	return r.Composer.ComposePose(r.Spec, pose, r.FallbackClassID)
}

// resolveDirectional looks up `<id><dirSuffix>` first (e.g. "knight_plate_up", "base_idle_down")
// and gracefully falls back to the canonical side `<id>` asset when a directional variant is absent.
func resolveDirectional(m map[string]*ebiten.Image, id string, dir FacingDir) *ebiten.Image {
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

// subRegion returns a clipped sub-image of img clamped to [0,0,PaperDollW,PaperDollH] for WearableEngine masking.
func subRegion(img *ebiten.Image, x0, y0, x1, y1 int) *ebiten.Image {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	if x1 <= x0 || y1 <= y0 {
		return nil
	}
	return img.SubImage(image.Rect(x0, y0, x1, y1)).(*ebiten.Image)
}

// ComposePose executes the WearableEngine pipeline: resolves 4-directional HD PNG layers,
// applies WearMode masking (headless full-helm occlusion, BrowLineY hair clipping under hats,
// underwear torso masking under outfits, and DirUp back-view Z-order), and caches the 128x160 GPU sprite.
func (p *PaperDollComposer) ComposePose(spec data.AvatarSpec, pose MotionPose, fallbackClassID string) *ebiten.Image {
	// The bald base is a finished sprite. Do not composite atelier clothes or paper-doll layers onto it.
	if fallbackClassID == "base" {
		if sp := p.basePoseSprite(pose); sp != nil {
			return sp
		}
		return p.fallbackHDSprite(spec, pose.Frame, fallbackClassID)
	}

	// Skip atelier for other classes if using paperdoll
	if p.atelier != nil && fallbackClassID != "base" {
		return p.atelier.compose(spec, pose)
	}
	frame := pose.Frame
	if frame == "" {
		frame = "idle"
	}
	dir := pose.Facing

	if p.HasModularBody() {
		bodyKey := "base_" + frame
		bodyImg := resolveDirectional(p.bodies, bodyKey, dir)
		if bodyImg == nil {
			bodyImg = resolveDirectional(p.bodies, "base_idle", dir)
		}
		if bodyImg != nil {
			blink := 0
			if pose.Rig.Blink {
				blink = 1
			}
			cacheKey := fmt.Sprintf("w21|%d|%s|%s|%s|%s|%s|%s|%s|%s|%d|%d|%d",
				int(dir), spec.Skin, spec.Back, spec.Outfit, spec.Face, spec.Head, spec.HairColor, spec.Weapon,
				frame, blink, int(math.Round(pose.Rig.Weapon.DX*2)), int(math.Round(pose.Rig.Head.DY*2)))
			cacheKey += fmt.Sprintf("|%.0f|%.0f", math.Round(pose.Rig.Weapon.DY*2), math.Round(pose.Rig.Weapon.Angle*100))
			for _, off := range []PartOffset{pose.Rig.Head, pose.Rig.Back, pose.Rig.Torso, pose.Rig.LeftArm, pose.Rig.RightArm} {
				cacheKey += fmt.Sprintf("|%d,%d", int(math.Round(off.DX*2)), int(math.Round(off.DY*2)))
			}
			cacheKey += fmt.Sprintf("|%.0f,%.0f", math.Round(pose.FootShift.DX), math.Round(pose.FootShift.DY))
			if cached, ok := p.cache[cacheKey]; ok {
				return cached
			}

			out := ebiten.NewImage(PaperDollW, PaperDollH)
			drawLayer := func(img *ebiten.Image, off PartOffset, tint color.RGBA, hasTint bool) {
				if img == nil {
					return
				}
				b := img.Bounds()
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterNearest
				// Preserve SubImage top-left position when drawing clipped WearableEngine masks
				op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
				if off.Angle != 0 {
					op.GeoM.Translate(-float64(CanonicalSockets.HandX), -float64(CanonicalSockets.HandY))
					op.GeoM.Rotate(off.Angle)
					op.GeoM.Translate(float64(CanonicalSockets.HandX), float64(CanonicalSockets.HandY))
				}
				op.GeoM.Translate(math.Round(off.DX*2), math.Round(off.DY*2))
				if hasTint {
					op.ColorScale.Scale(float32(tint.R)/255.0, float32(tint.G)/255.0, float32(tint.B)/255.0, 1.0)
				}
				out.DrawImage(img, op)
			}

			headWear := LookupHeadWearable(spec.Head)
			outfitWear := LookupOutfitWearable(spec.Outfit)
			skinTint, hasSkin := skinColorScale(spec.Skin)
			hairTint, hasHair := hairColorScale(spec.HairColor)

			backImg := resolveDirectional(p.backs, spec.Back, dir)
			outfitImg := resolveDirectional(p.outfits, spec.Outfit, dir)
			headImg := resolveDirectional(p.heads, spec.Head, dir)
			weaponImg := resolveDirectional(p.weapons, spec.Weapon, dir)

			// 1. Back / Cape layer (behind body in Front/Side views; drawn ON TOP in DirUp back view!)
			if dir == DirUp {
				drawLayer(weaponImg, pose.Rig.Weapon, color.RGBA{}, false)
			} else {
				drawLayer(backImg, pose.Rig.Back, color.RGBA{}, false)
			}

			// 2. Body layer with WearableEngine anatomical masking:
			//    - HideHeadBase (FullHelm): clip out head above NeckY so ZERO skin peeks behind helmets!
			//    - HideUnderwear (Outfit): clip out mannequin undershirt torso [NeckY+3 .. HipY-6] so zero double-outlines show!
			if outfitWear.HideUnderwear && outfitImg != nil {
				// Draw legs & boots (y >= HipY-8)
				legs := subRegion(bodyImg, 0, CanonicalSockets.HipY-8, PaperDollW, PaperDollH)
				if pose.FootShift == (PartOffset{}) {
					drawLayer(legs, PartOffset{}, skinTint, hasSkin)
				} else {
					// Anchor hips, translate boots, and distribute the offset over the shin.
					dx, dy := math.Round(pose.FootShift.DX), math.Round(pose.FootShift.DY)
					drawLayer(subRegion(legs, 0, 101, 128, 113), PartOffset{}, skinTint, hasSkin)
					for y := 112; y < 136; y++ {
						t := float64(y-112) / 24
						drawLayer(subRegion(legs, 0, y, 128, y+2), PartOffset{DX: t * dx / 2, DY: t * dy / 2}, skinTint, hasSkin)
					}
					drawLayer(subRegion(legs, 0, 136, 128, 160), PartOffset{DX: dx / 2, DY: dy / 2}, skinTint, hasSkin)
				}
				// Draw arms/hands outside core torso if needed + head/neck unless FullHelm hides head
				if !headWear.HideHeadBase {
					drawLayer(subRegion(bodyImg, 0, 0, PaperDollW, CanonicalSockets.NeckY+5), PartOffset{}, skinTint, hasSkin)
				}
				// Preserve hands at sleeve cuffs (lower forearm region) so hands emerge naturally from cuffs
				drawLayer(subRegion(bodyImg, 0, CanonicalSockets.HandY-4, 49, CanonicalSockets.HandY+12), pose.Rig.LeftArm, skinTint, hasSkin)
				if weaponImg == nil || dir == DirUp {
					drawLayer(subRegion(bodyImg, 79, CanonicalSockets.HandY-4, PaperDollW, CanonicalSockets.HandY+12), pose.Rig.RightArm, skinTint, hasSkin)
				}
			} else if headWear.HideHeadBase {
				drawLayer(subRegion(bodyImg, 0, CanonicalSockets.NeckY, PaperDollW, PaperDollH), PartOffset{}, skinTint, hasSkin)
			} else {
				drawLayer(bodyImg, PartOffset{}, skinTint, hasSkin)
			}

			// 3. Outfit layer (fitted over masked torso)
			if outfitImg != nil && (pose.Rig.LeftArm != (PartOffset{}) || pose.Rig.RightArm != (PartOffset{})) {
				// Keep the shoulder seam fixed. Overlap sleeve edges with the chest by 2 pixels.
				drawLayer(subRegion(outfitImg, 0, 0, 128, 79), pose.Rig.Torso, color.RGBA{}, false)
				drawLayer(subRegion(outfitImg, 0, 107, 128, 160), pose.Rig.Torso, color.RGBA{}, false)
				drawLayer(subRegion(outfitImg, 46, 77, 82, 108), pose.Rig.Torso, color.RGBA{}, false)
				drawLayer(subRegion(outfitImg, 0, 77, 48, 108), pose.Rig.LeftArm, color.RGBA{}, false)
				drawLayer(subRegion(outfitImg, 80, 77, 128, 108), pose.Rig.RightArm, color.RGBA{}, false)
			} else {
				drawLayer(outfitImg, pose.Rig.Torso, color.RGBA{}, false)
			}

			// 4. Face layer (hidden in DirUp back-view; locked strictly to Head PartOffset)
			if dir != DirUp && !headWear.HideHeadBase {
				faceID := spec.Face
				if pose.Rig.Blink && p.faces["blink"] != nil {
					faceID = "blink"
				}
				drawLayer(resolveDirectional(p.faces, faceID, dir), pose.Rig.Head, color.RGBA{}, false)
			}

			// 5. Headgear & Hair layer with WearableEngine BrowLineY clipping:
			//    - WearModeCap (hats): draw player's base hair clipped below BrowLineY, then seat hat cleanly on top!
			//    - WearModeFullHelm / WearModeHood: skip underlying hair completely.
			if headWear.Mode == WearModeCap {
				if baseHair := resolveDirectional(p.heads, "short_cut", dir); baseHair != nil {
					clippedHair := subRegion(baseHair, 0, headWear.ClipHairAbove, PaperDollW, PaperDollH)
					drawLayer(clippedHair, pose.Rig.Head, hairTint, hasHair)
				}
				drawLayer(headImg, PartOffset{DX: pose.Rig.Head.DX, DY: pose.Rig.Head.DY + float64(headWear.OffsetY)/2.0}, color.RGBA{}, false)
			} else if headWear.Mode == WearModeHair {
				drawLayer(headImg, pose.Rig.Head, hairTint, hasHair)
			} else {
				drawLayer(headImg, pose.Rig.Head, color.RGBA{}, false)
			}

			// 6. In DirUp (walking north / back view), back cape/pack sits ON TOP of the back!
			if dir == DirUp {
				drawLayer(backImg, pose.Rig.Back, color.RGBA{}, false)
			}

			// 7. Weapon layer
			if dir != DirUp && weaponImg != nil {
				drawLayer(weaponImg, pose.Rig.Weapon, color.RGBA{}, false)
				grip := "grip"
				if spec.Outfit == "knight_plate" {
					grip = "grip_steel"
				} else if spec.Outfit == "archer_tunic" || spec.Outfit == "merchant_coat" {
					grip = "grip_leather"
				}
				drawLayer(p.weapons[grip], pose.Rig.Weapon, skinTint, hasSkin && grip == "grip")
			}

			p.cache[cacheKey] = out
			return out
		}
	}

	return p.fallbackHDSprite(spec, frame, fallbackClassID)
}

func (p *PaperDollComposer) fallbackHDSprite(spec data.AvatarSpec, frame, fallbackClassID string) *ebiten.Image {
	if p.assets == nil {
		return nil
	}
	cid := fallbackClassID
	if cid == "" {
		// Map town NPC outfits to the closest Nano-Banana HD medieval sprite silhouette until Sheet 1-6 PNGs are generated
		switch spec.Outfit {
		case "miller_tunic", "captain_coat":
			cid = "merchant"
		case "smith_apron":
			cid = "knight"
		case "scholar_robe":
			cid = "mage"
		default:
			cid = "archer"
		}
	}
	switch frame {
	case "walk1":
		if sp := p.assets.ClassWalk[cid][0]; sp != nil {
			return sp
		}
	case "walk_mid":
		if sp := p.assets.ClassWalk[cid][1]; sp != nil {
			return sp
		}
	case "walk2":
		if sp := p.assets.ClassWalk[cid][2]; sp != nil {
			return sp
		}
	case "attack":
		if sp := p.assets.ClassAttack[cid]; sp != nil {
			return sp
		}
	}
	return p.assets.Classes[cid]
}

// DecodeFallbackClassRGBA decodes the embedded Nano-Banana HD class PNG for headless QA verification.
func DecodeFallbackClassRGBA(classID, frame string) (image.Image, error) {
	suffix := ""
	switch frame {
	case "walk1", "walk_mid", "walk2", "attack":
		suffix = "_" + frame
	}
	raw, err := assetsFS.ReadFile(fmt.Sprintf("assets/sprites/classes/%s%s.png", classID, suffix))
	if err != nil {
		return nil, err
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	return im, err
}

func skinColorScale(skin string) (color.RGBA, bool) {
	switch skin {
	case "light":
		return color.RGBA{0xFF, 0xFA, 0xF5, 0xFF}, true
	case "tan":
		return color.RGBA{0xE8, 0xD2, 0xBE, 0xFF}, true
	case "bronze":
		return color.RGBA{0xCE, 0xB0, 0x98, 0xFF}, true
	default:
		return color.RGBA{}, false
	}
}

func hairColorScale(hair string) (color.RGBA, bool) {
	switch hair {
	case "black":
		return color.RGBA{0x78, 0x76, 0x82, 0xFF}, true
	case "blonde":
		return color.RGBA{0xFF, 0xEA, 0xA8, 0xFF}, true
	case "silver":
		return color.RGBA{0xEB, 0xEE, 0xF2, 0xFF}, true
	case "auburn":
		return color.RGBA{0xEB, 0xA8, 0x92, 0xFF}, true
	default:
		return color.RGBA{}, false
	}
}

// DefaultClassAvatar returns the default Paper-Doll AvatarSpec for each playable medieval class,
// customized by skin, face, hair style, and hair color.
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
			spec.Head = "tricorn_hat"
		}
	case "mage":
		spec.Back = "blue_cloak"
		spec.Outfit = "mage_robe"
		spec.Weapon = "mage_staff"
		if spec.Head == "" {
			spec.Head = "wizard_hat"
		}
	case "base":
		// Base character: no outfit, no back, no weapon, bare head
		spec.Outfit = ""
		spec.Back = ""
		spec.Weapon = ""
		if spec.Head == "" {
			spec.Head = "bald"
		}
	default:
		spec.Outfit = "archer_tunic"
		spec.Weapon = "knight_sword"
	}
	return spec
}
