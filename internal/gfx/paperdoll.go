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
	"github.com/silverogic/consolord/internal/ui"
)

// Canonical HD Paper-Doll dimensions matching BaseCharacterSpec() (128x160 unified standard).
const (
	PaperDollW = 128
	PaperDollH = 160
)

// PaperDollComposer combines fitted 128x160 pixel-art layers driven by CharacterSpec and MotionPose.
// It loads modular 128x160 HD pixel-art PNG layers from assets/sprites/paperdoll/{body,back,outfit,face,head,weapon}/
// and composites them in Z-order driven by RigPose from MotionController.
type PaperDollComposer struct {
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

// HasModularBody reports whether the unified 128x160 base body sheets are installed and active.
func (p *PaperDollComposer) HasModularBody() bool {
	if p == nil {
		return false
	}
	if p.assets != nil && p.assets.BaseSheet["base"] != nil {
		return true
	}
	return p.bodies["base_idle"] != nil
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

// renderDetail renders a character sprite for UI portrait previews using the unified 128x160 pipeline.
func renderDetail(r CharacterRenderer, p MotionPose) *ebiten.Image {
	if r == nil {
		return nil
	}
	return r.Render(p)
}

// ComposePose executes the WearableEngine pipeline: resolves 4-directional 128x160 HD PNG layers,
// applies CharacterSpec socket masking (headless full-helm occlusion, BrowLineY hair clipping under hats,
// underwear torso masking under outfits, and DirUp back-view Z-order), and caches the 128x160 GPU sprite.
func (p *PaperDollComposer) ComposePose(spec data.AvatarSpec, pose MotionPose, fallbackClassID string) *ebiten.Image {
	// The bald base is a finished 128x160 sprite. Do not composite paper-doll layers onto it.
	if fallbackClassID == "base" {
		if sp := p.basePoseSprite(pose); sp != nil {
			return sp
		}
		return p.fallbackHDSprite(spec, pose.Frame, fallbackClassID)
	}

	charSpec := GetSpecForBodyType(spec.BodyType)
	if spec.BodyType == "" {
		charSpec = GetSpecForClass(fallbackClassID)
	}
	cw, ch := charSpec.CanvasWidth, charSpec.CanvasHeight
	sockets := charSpec.Sockets

	frame := pose.Frame
	if frame == "" {
		frame = "idle"
	}
	dir := pose.Facing
	fit := FittingOffsetsFor(charSpec, dir)

	// Hybrid Option B + Procedural Hair/Beard/Face: render via the unified skeletal gear,
	// hair/beard/face, and socket-attached unique parts pipeline so in-game GPU output
	// is 100% pixel-identical to previewproof across all 4 body types, 4 directions, and motions.
	useUnifiedCPU := len(resolveEquippedRecipes(spec)) > 0 ||
		(spec.Head != "" && spec.Head != "bald") ||
		(spec.HairStyle != "" && spec.HairStyle != "bald") ||
		(spec.Beard != "" && spec.Beard != "none") ||
		(spec.Eyewear != "" && spec.Eyewear != "none")
	if useUnifiedCPU {
		drawDir := dir
		if drawDir == DirLeft {
			// Callers flip DirLeft horizontally at draw time.
			drawDir = DirRight
		}
		blink := 0
		if pose.Rig.Blink {
			blink = 1
		}
		quantPhase := (pose.Phase / 60) * 60
		cacheKey := fmt.Sprintf("hyb|%s|%d|%d|%d|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s|%d",
			charSpec.BodyType, int(drawDir), int(pose.Action), quantPhase, frame,
			spec.Skin, spec.Back, spec.Outfit, spec.Face, spec.Head, spec.HairStyle, spec.HairColor,
			spec.Beard, spec.BeardColor, spec.Eyewear, spec.Weapon, spec.Boots, blink)
		if cached, ok := p.cache[cacheKey]; ok {
			return cached
		}
		if len(p.cache) > 512 {
			clear(p.cache)
		}
		cpuPose := pose
		cpuPose.Facing = drawDir
		cpuPose.FacingLeft = false
		cpuPose.Phase = quantPhase
		// Cache native 128x160 pixels. Only the destination draw chooses a display size.
		if im, err := RenderAvatarCPU(spec, cpuPose, 1); err == nil && im != nil {
			out := ebiten.NewImageFromImage(im)
			p.cache[cacheKey] = out
			return out
		}
	}

	if p.HasModularBody() {
		// Use the unified 128x160 2.7-head bald base body as the canonical bottom layer.
		bodyImg := p.basePoseSprite(pose)
		if bodyImg == nil {
			bodyKey := "base_" + frame
			bodyImg = resolveDirectional(p.bodies, bodyKey, dir)
			if bodyImg == nil {
				bodyImg = resolveDirectional(p.bodies, "base_idle", dir)
			}
		}
		if bodyImg != nil {
			blink := 0
			if pose.Rig.Blink {
				blink = 1
			}
			cacheKey := fmt.Sprintf("w26|%s|%d|%s|%s|%s|%s|%s|%s|%s|%s|%d|%d|%d",
				charSpec.BodyType, int(dir), spec.Skin, spec.Back, spec.Outfit, spec.Face, spec.Head, spec.HairColor, spec.Weapon,
				frame, blink, int(math.Round(pose.Rig.Weapon.DX*2)), int(math.Round(pose.Rig.Head.DY*2)))
			cacheKey += fmt.Sprintf("|%.0f|%.0f", math.Round(pose.Rig.Weapon.DY*2), math.Round(pose.Rig.Weapon.Angle*100))
			for _, off := range []PartOffset{pose.Rig.Head, pose.Rig.Back, pose.Rig.Torso, pose.Rig.LeftArm, pose.Rig.RightArm} {
				cacheKey += fmt.Sprintf("|%d,%d", int(math.Round(off.DX*2)), int(math.Round(off.DY*2)))
			}
			cacheKey += fmt.Sprintf("|%.0f,%.0f", math.Round(pose.FootShift.DX), math.Round(pose.FootShift.DY))
			if cached, ok := p.cache[cacheKey]; ok {
				return cached
			}

			out := ebiten.NewImage(cw, ch)
			drawLayerScaled := func(img *ebiten.Image, shiftX, shiftY int, sx, sy, pivotX, pivotY float64, off PartOffset, tint color.RGBA, hasTint bool, contactShadow bool) {
				if img == nil {
					return
				}
				b := img.Bounds()
				if sx <= 0 {
					sx = 1.0
				}
				if sy <= 0 {
					sy = 1.0
				}
				makeOp := func(extraDY float64) *ebiten.DrawImageOptions {
					op := newPixelDrawOptions()
					op.GeoM.Translate(float64(b.Min.X), float64(b.Min.Y))
					if sx != 1.0 || sy != 1.0 {
						op.GeoM.Translate(-pivotX, -pivotY)
						op.GeoM.Scale(sx, sy)
						op.GeoM.Translate(pivotX, pivotY)
					}
					op.GeoM.Translate(float64(shiftX), float64(shiftY)+extraDY)
					if off.Angle != 0 {
						handPivotX := float64(sockets.HandX)
						if dir == DirRight || dir == DirLeft {
							handPivotX = float64(cw/2 + 4)
						}
						op.GeoM.Translate(-handPivotX, -float64(sockets.HandY))
						op.GeoM.Rotate(off.Angle)
						op.GeoM.Translate(handPivotX, float64(sockets.HandY))
					}
					op.GeoM.Translate(snapPixel(off.DX*2), snapPixel(off.DY*2))
					if off.Angle == 0 {
						snapGeoMTranslation(&op.GeoM)
					}
					return op
				}
				// Cast a crisp 2px contact occlusion shadow strictly onto already-drawn body skin pixels
				if contactShadow {
					sop := makeOp(2.0)
					sop.Blend = ebiten.BlendSourceAtop
					sop.ColorScale.Scale(0.18, 0.12, 0.10, 0.45)
					out.DrawImage(img, sop)
				}
				op := makeOp(0)
				if hasTint {
					op.ColorScale.Scale(float32(tint.R)/255.0, float32(tint.G)/255.0, float32(tint.B)/255.0, 1.0)
				}
				out.DrawImage(img, op)
			}
			drawLayerAt := func(img *ebiten.Image, shiftX, shiftY int, off PartOffset, tint color.RGBA, hasTint bool) {
				drawLayerScaled(img, shiftX, shiftY, 1, 1, 0, 0, off, tint, hasTint, false)
			}
			drawLayer := func(img *ebiten.Image, off PartOffset, tint color.RGBA, hasTint bool) {
				drawLayerAt(img, 0, 0, off, tint, hasTint)
			}

			headWear := LookupHeadWearable(spec.Head)
			outfitWear := LookupOutfitWearable(spec.Outfit)
			skinTint, hasSkin := skinColorScale(spec.Skin)
			hairTint, hasHair := hairColorScale(spec.HairColor)

			backImg := resolveDirectional(p.backs, spec.Back, dir)
			outfitImg := resolveDirectional(p.outfits, spec.Outfit, dir)
			headImg := resolveHeadDirectionalEbiten(p.heads, spec.Head, dir)
			weaponImg := resolveDirectional(p.weapons, spec.Weapon, dir)
			grip := "grip"
			if spec.Outfit == "knight_plate" {
				grip = "grip_steel"
			} else if spec.Outfit == "archer_tunic" || spec.Outfit == "merchant_coat" {
				grip = "grip_leather"
			}

			// 1. Back / Cape layer (behind body in Front/Side views; Weapon sits behind body in DirUp!)
			if dir == DirUp {
				drawLayerAt(weaponImg, fit.WeaponX, fit.WeaponY, pose.Rig.Weapon, color.RGBA{}, false)
			} else {
				drawLayerScaled(backImg, 0, fit.BackY, fit.OutfitScaleX, fit.OutfitScaleY, float64(cw)/2, float64(LegacyWearableSockets.NeckY), pose.Rig.Back, color.RGBA{}, false, false)
			}

			// 2. Unified 2.7-head base body layer with torso masking when wearing outfits
			//    so bare shoulders/waist/shorts never peek out behind clothes while hands stay visible.
			if outfitWear.HideUnderwear && outfitImg != nil {
				// Lower legs below shorts/hem
				drawLayer(subRegion(bodyImg, 0, sockets.HipY+2, cw, ch), PartOffset{}, skinTint, hasSkin)
				// Head & neck unless FullHelm hides head
				if !headWear.HideHeadBase {
					drawLayer(subRegion(bodyImg, 0, 0, cw, sockets.NeckY+5), PartOffset{}, skinTint, hasSkin)
				}
				// Hands/wrists emerging cleanly below sleeve cuffs on both sides
				drawLayer(subRegion(bodyImg, 0, sockets.HandY-6, cw, sockets.HandY+12), PartOffset{}, skinTint, hasSkin)
			} else if headWear.HideHeadBase {
				drawLayer(subRegion(bodyImg, 0, sockets.NeckY, cw, ch), PartOffset{}, skinTint, hasSkin)
			} else {
				drawLayer(bodyImg, PartOffset{}, skinTint, hasSkin)
			}

			// 3. Outfit layer: tailored sleeve/torso separation + 2px contact shadow onto neck/wrists/legs
			if outfitImg != nil {
				tailoredKey := fmt.Sprintf("tailored|%s|%s|%d", spec.Outfit, charSpec.BodyType, int(dir))
				tailoredGPU, ok := p.cache[tailoredKey]
				if !ok {
					if cpuSrc := resolveDirectionalCPU(loadCPUPaperDollParts().outfits, spec.Outfit, dir); cpuSrc != nil {
						tailoredGPU = ebiten.NewImageFromImage(tailorOutfitImageCPU(cpuSrc, charSpec, dir, fit))
					} else {
						tailoredGPU = outfitImg
					}
					p.cache[tailoredKey] = tailoredGPU
				}
				drawLayerScaled(tailoredGPU, 0, 0, 1, 1, 0, 0, pose.Rig.Torso, color.RGBA{}, false, true)
			}

			// 4. Face accessories/expressions (hidden in DirUp and FullHelm; base body already renders clean eyes)
			if dir != DirUp && !headWear.HideHeadBase {
				faceID := spec.Face
				if pose.Rig.Blink && p.faces["blink"] != nil {
					faceID = "blink"
				}
				if faceID != "" && faceID != "calm" {
					drawLayerAt(resolveDirectional(p.faces, faceID, dir), 0, fit.FaceY, pose.Rig.Head, color.RGBA{}, false)
				}
			}

			// 5. Headgear & Hair layer wrapped around 2.7-head cranium with contact shadow on brow/temples
			cx := float64(cw) / 2.0
			if headWear.Mode == WearModeCap {
				if baseHair := resolveDirectional(p.heads, "short_cut", dir); baseHair != nil {
					clippedHair := subRegion(baseHair, 0, headWear.ClipHairAbove, cw, ch)
					drawLayerScaled(clippedHair, 0, fit.HeadY, fit.HeadScaleX, fit.HeadScaleY, cx, float64(LegacyWearableSockets.TopY), pose.Rig.Head, hairTint, hasHair, true)
				}
				drawLayerScaled(headImg, 0, fit.CapY, fit.CapScaleX, fit.CapScaleY, cx, float64(LegacyWearableSockets.BrowLineY), pose.Rig.Head, color.RGBA{}, false, true)
			} else if headWear.Mode == WearModeFullHelm {
				drawLayerScaled(headImg, 0, fit.HelmY, fit.HelmScaleX, fit.HelmScaleY, cx, float64(LegacyWearableSockets.NeckY/2), pose.Rig.Head, color.RGBA{}, false, true)
			} else if headWear.Mode == WearModeHood {
				drawLayerScaled(headImg, 0, fit.HoodY, fit.HoodScaleX, fit.HoodScaleY, cx, float64(LegacyWearableSockets.TopY), pose.Rig.Head, color.RGBA{}, false, true)
			} else if headWear.Mode == WearModeHair {
				if headImg == nil && spec.Head != "" && spec.Head != "bald" {
					// Engine fallback: no legacy PNG for this style ID, so render the
					// procedural hair layer (already 128x160 socket-aligned, no rescale/tint).
					engDir := dir
					if engDir == DirLeft {
						engDir = DirRight // callers flip DirLeft horizontally at draw time
					}
					engPose := pose
					engPose.Facing = engDir
					engPose.FacingLeft = false
					engKey := fmt.Sprintf("enghair|%s|%s|%s|%d|%d|%d", spec.Head, spec.HairColor, charSpec.BodyType, int(engDir), int(pose.Action), pose.Phase)
					engHair, ok := p.cache[engKey]
					if !ok {
						engHair = ebiten.NewImageFromImage(RenderHairLayerCPU(spec.Head, spec.HairColor, engPose, charSpec, false))
						p.cache[engKey] = engHair
					}
					drawLayerAt(engHair, 0, 0, pose.Rig.Head, color.RGBA{}, false)
				} else {
					drawLayerScaled(headImg, 0, fit.HeadY, fit.HeadScaleX, fit.HeadScaleY, cx, float64(LegacyWearableSockets.TopY), pose.Rig.Head, hairTint, hasHair, true)
				}
			} else {
				drawLayerScaled(headImg, 0, fit.HeadY, fit.HeadScaleX, fit.HeadScaleY, cx, float64(LegacyWearableSockets.TopY), pose.Rig.Head, color.RGBA{}, false, false)
			}

			// 6. In DirUp (walking north / back view), back cape/pack sits ON TOP of the back!
			if dir == DirUp {
				drawLayerScaled(backImg, 0, fit.BackY, fit.OutfitScaleX, fit.OutfitScaleY, float64(cw)/2, float64(LegacyWearableSockets.NeckY), pose.Rig.Back, color.RGBA{}, false, true)
			}

			// 7. Weapon layer: Palm (base body) -> Weapon -> Fingers (grip) aligned strictly to Hand socket!
			if dir != DirUp && weaponImg != nil {
				drawLayerAt(weaponImg, fit.WeaponX, fit.WeaponY, pose.Rig.Weapon, color.RGBA{}, false)
				drawLayerAt(p.weapons[grip], fit.WeaponX, fit.WeaponY, pose.Rig.Weapon, skinTint, hasSkin && grip == "grip")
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
	return ui.SkinColorScale(skin)
}

func hairColorScale(hair string) (color.RGBA, bool) {
	return ui.HairColorScale(hair)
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
