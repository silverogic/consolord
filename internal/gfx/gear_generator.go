package gfx

import (
	"fmt"
	"image"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/ui"
)

func recipeRamp(hex [3]uint32) palette {
	if hex[0] == 0 && hex[1] == 0 && hex[2] == 0 {
		return palette(ui.RampLeatherBoot.NRGBA())
	}
	return palette(ui.NewCharacterRamp(hex[0], hex[1], hex[2]).NRGBA())
}

// blitGear composites a rendered P1 gear layer onto the portrait canvas.
func (c portrait) blitGear(src *image.NRGBA) {
	if src == nil {
		return
	}
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			col := src.NRGBAAt(x, y)
			if col.A == 0 {
				continue
			}
			c.NRGBA.SetNRGBA(x, y, col)
		}
	}
}

// drawGearCape draws a flowing cloak or backpack anchored to the shoulders/collar.
func (c portrait) drawGearCape(neck, hip image.Point, side bool, dir FacingDir, widthScale float64, r data.GearRecipe) {
	gc := newGearCanvas(c.scale, r, dir)
	gc.buildCape(neck, hip, widthScale)
	c.blitGear(gc.render())
}

// drawGearBottom draws tailored trousers or plate greaves over the upper/mid pillar legs.
func (c portrait) drawGearBottom(a, k, f image.Point, side bool, dir FacingDir, rDelta float64, r data.GearRecipe) {
	gc := newGearCanvas(c.scale, r, dir)
	gc.buildBottom(a, k, f, rDelta)
	c.blitGear(gc.render())
}

// drawGearShoes draws chunky RPG boots over the ankles and feet.
func (c portrait) drawGearShoes(k, f image.Point, side bool, dir FacingDir, rDelta float64, r data.GearRecipe) {
	gc := newGearCanvas(c.scale, r, dir)
	gc.buildShoes(k, f, rDelta)
	c.blitGear(gc.render())
}

// drawGearSleeve draws a tailored sleeve along shoulder -> elbow -> wrist so arms
// stay distinctly separated from the torso (zero poncho/sack look).
func (c portrait) drawGearSleeve(a, e, h image.Point, run bool, side bool, dir FacingDir, rDelta float64, r data.GearRecipe) {
	if r.Sleeve == "none" {
		return
	}
	gc := newGearCanvas(c.scale, r, dir)
	gc.buildSleeve(a, e, h, run, rDelta)
	c.blitGear(gc.render())
}

// drawGearGloves draws fitted gloves or steel gauntlets over the wrist and fist.
func (c portrait) drawGearGloves(a, h image.Point, side bool, dir FacingDir, rDelta float64, r data.GearRecipe) {
	gc := newGearCanvas(c.scale, r, dir)
	gc.buildGloves(a, h, rDelta)
	c.blitGear(gc.render())
}

// drawGearTorso renders a tailored top or full_body robe directly over the parametric
// organic torso curve (neck -> shoulders -> chest -> tapered waist -> hips -> hem).
// drawGearTorso renders a tailored top or full_body robe using the layered P1 gear canvas.
func (c portrait) drawGearTorso(neck, hip image.Point, side bool, dir FacingDir, widthScale float64, r data.GearRecipe) {
	gc := newGearCanvas(c.scale, r, dir)
	gc.buildTorso(neck, hip, widthScale)
	c.blitGear(gc.render())
}

// canvas aligned to pose and spec (used for build-time PNG baking via cmd/generate-assets).
func RenderGearLayerCPU(recipe data.GearRecipe, pose MotionPose, spec CharacterSpec) *image.NRGBA {
	b := solveBodyForPose(pose, spec)
	dir := pose.Facing
	side := dir == DirRight || dir == DirLeft
	at := func(v joint) image.Point { return b.project(v, dir) }
	scale := max(1, spec.CanvasWidth/64)
	c := portrait{NRGBA: image.NewNRGBA(image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight)), scale: scale}
	neckPt := at(blend(b.chest, b.head, .35))
	hipPt := at(b.hip)

	switch EquipmentSlot(recipe.Slot) {
	case SlotCape:
		c.drawGearCape(neckPt, hipPt, side, dir, spec.TorsoWidthScale, recipe)
	case SlotBottom:
		for i := 0; i < 2; i++ {
			a, k, f := at(b.pelvis[i]), at(b.knee[i]), at(b.ankle[i])
			k = k.Add(kneeNudge(pose, i, side))
			f = f.Add(stepNudge(pose, i, side))
			c.drawGearBottom(a, k, f, side, dir, spec.LimbRadiusDelta, recipe)
		}
	case SlotShoes:
		for i := 0; i < 2; i++ {
			k, f := at(b.knee[i]), at(b.ankle[i])
			k = k.Add(kneeNudge(pose, i, side))
			f = f.Add(stepNudge(pose, i, side))
			c.drawGearShoes(k, f, side, dir, spec.LimbRadiusDelta, recipe)
		}
	case SlotGloves:
		for i := 0; i < 2; i++ {
			a, h := at(b.shoulder[i]), at(b.fist[i]).Add(armNudge(pose, i, side))
			c.drawGearGloves(a, h, side, dir, spec.LimbRadiusDelta, recipe)
		}
	case SlotTop, SlotFullBody:
		c.drawGearTorso(neckPt, hipPt, side, dir, spec.TorsoWidthScale, recipe)
		for i := 0; i < 2; i++ {
			a, e, h := at(b.shoulder[i]), at(b.elbow[i]), at(b.fist[i])
			nudge := armNudge(pose, i, side)
			h = h.Add(nudge)
			e = e.Add(image.Pt(nudge.X/3, nudge.Y/3))
			c.drawGearSleeve(a, e, h, pose.Action == MotionRun, side, dir, spec.LimbRadiusDelta, recipe)
		}
	}
	dropOrphans(c.NRGBA)
	return c.NRGBA
}

// resolveEquippedRecipes maps an AvatarSpec to its active YAML gear recipes across the 6 body-hugging slots.
func resolveEquippedRecipes(avatar data.AvatarSpec) map[EquipmentSlot]data.GearRecipe {
	book, err := data.LoadGearRecipes()
	if err != nil || book == nil {
		return nil
	}
	loadout := ResolveLoadoutFromAvatarSpec(avatar)
	out := make(map[EquipmentSlot]data.GearRecipe)

	lookup := func(slot EquipmentSlot, id string) bool {
		if id == "" {
			return false
		}
		if r, ok := book.ByID[id]; ok {
			out[slot] = r
			return true
		}
		return false
	}

	lookup(SlotCape, loadout.Get(SlotCape))
	if fb := loadout.Get(SlotFullBody); fb != "" {
		lookup(SlotFullBody, fb)
	} else {
		lookup(SlotTop, loadout.Get(SlotTop))
		lookup(SlotBottom, loadout.Get(SlotBottom))
	}
	// Bindings drive gloves & shoes; explicit equipped boots override the default.
	lookup(SlotGloves, loadout.Get(SlotGloves))
	if avatar.Boots != "" {
		if lookup(SlotShoes, avatar.Boots) {
			return out
		}
	}
	lookup(SlotShoes, loadout.Get(SlotShoes))
	return out
}

// RenderEquippedBodyCPU renders the 2.7-head 4-body-type skeleton together with all active
// procedural body-hugging gear slots (cape, shoes, bottom, top/full_body, sleeves, gloves)
// in anatomically exact Z-order so garments hug the body and arms stay cleanly separated.
func RenderEquippedBodyCPU(avatar data.AvatarSpec, pose MotionPose, charSpec CharacterSpec, hideHead bool) *image.NRGBA {
	recipes := resolveEquippedRecipes(avatar)
	if len(recipes) == 0 {
		return baseFrameForSpec(pose, charSpec)
	}

	b := solveBodyForPose(pose, charSpec)
	dir := pose.Facing
	side := dir == DirRight || dir == DirLeft
	at := func(v joint) image.Point { return b.project(v, dir) }
	scale := max(1, charSpec.CanvasWidth/64)
	c := portrait{NRGBA: image.NewNRGBA(image.Rect(0, 0, charSpec.CanvasWidth, charSpec.CanvasHeight)), scale: scale}

	chest := at(b.chest)
	neckPt := at(blend(b.chest, b.head, .35))
	hipPt := at(b.hip)
	rDelta := charSpec.LimbRadiusDelta

	capeRec, hasCape := recipes[SlotCape]
	bottomRec, hasBottom := recipes[SlotBottom]
	shoesRec, hasShoes := recipes[SlotShoes]
	glovesRec, hasGloves := recipes[SlotGloves]
	torsoRec, hasTorso := recipes[SlotFullBody]
	if !hasTorso {
		torsoRec, hasTorso = recipes[SlotTop]
	}

	// 1. Cape behind body in front/side views
	if hasCape && dir != DirUp {
		c.drawGearCape(neckPt, hipPt, side, dir, charSpec.TorsoWidthScale, capeRec)
	}

	drawLeg := func(i int) {
		a, k, f := at(b.pelvis[i]), at(b.knee[i]), at(b.ankle[i])
		k = k.Add(kneeNudge(pose, i, side))
		f = f.Add(stepNudge(pose, i, side))
		legSeam := flesh[1]
		c.drawRoundedLimb(a, k, max(2.2, 3.3+rDelta), max(2.1, 3.1+rDelta), flesh, legSeam)
		c.drawRoundedLimb(k, f, max(2.1, 3.1+rDelta), max(2.0, 3.0+rDelta), flesh, legSeam)
		toe := image.Pt(0, 1)
		if side {
			toe = image.Pt(2, 0)
		}
		c.drawRoundedLimb(f, f.Add(toe), max(2.0, 3.0+rDelta), max(1.9, 2.9+rDelta), flesh, legSeam)
		if hasBottom {
			c.drawGearBottom(a, k, f, side, dir, rDelta, bottomRec)
		}
		if hasShoes {
			c.drawGearShoes(k, f, side, dir, rDelta, shoesRec)
		}
	}

	drawArm := func(i int) {
		a, e, h := at(b.shoulder[i]), at(b.elbow[i]), at(b.fist[i])
		nudge := armNudge(pose, i, side)
		h = h.Add(nudge)
		seam := flesh[1]
		if side && i == 1 {
			seam = rgb(0x7c3e26)
		}
		if pose.Action == MotionRun {
			e = e.Add(image.Pt(nudge.X/3, nudge.Y/3))
			c.drawRoundedLimb(a, e, max(2.2, 3.1+rDelta), max(2.1, 2.9+rDelta), flesh, seam)
			c.drawRoundedLimb(e, h, max(2.1, 2.9+rDelta), max(2.0, 2.7+rDelta), flesh, seam)
		} else {
			c.drawRoundedLimb(a, h, max(2.2, 3.1+rDelta), max(2.0, 2.8+rDelta), flesh, seam)
		}
		if hasTorso {
			c.drawGearSleeve(a, e, h, pose.Action == MotionRun, side, dir, rDelta, torsoRec)
		}
		if hasGloves {
			c.drawGearGloves(a, h, side, dir, rDelta, glovesRec)
		}
	}

	// 2. Back arm
	drawArm(0)
	if dir == DirUp {
		drawArm(1)
	}

	// 3. Legs + Bottom + Shoes
	drawLeg(0)
	drawLeg(1)

	// 4. Torso + Shorts + Top/FullBody garment
	c.drawOrganicTorso(neckPt, chest, hipPt, side, dir, charSpec.TorsoWidthScale, flesh)
	if !hasBottom && !hasTorso {
		c.drawOrganicShorts(hipPt, at(b.pelvis[0]), at(b.pelvis[1]), side, charSpec.TorsoWidthScale, shorts)
	}
	if hasTorso {
		c.drawGearTorso(neckPt, hipPt, side, dir, charSpec.TorsoWidthScale, torsoRec)
	}

	// 5. Front arm(s) + Tailored sleeves + Gloves + Pauldrons
	if dir == DirDown {
		drawArm(0)
	}
	if dir != DirUp {
		drawArm(1)
	}

	// 6. Head (skipped for FullHelm so zero skin peeks behind helmet)
	if !hideHead {
		drawHead(c.NRGBA, at(b.head).Mul(c.scale), dir, b, pose.Rig.Blink)
	}

	// 7. Cape on top in DirUp back view
	if hasCape && dir == DirUp {
		c.drawGearCape(neckPt, hipPt, side, dir, charSpec.TorsoWidthScale, capeRec)
	}

	dropOrphans(c.NRGBA)
	paintOuterInk(c.NRGBA, c.scale, ui.ColSpriteInk)
	return c.NRGBA
}

// BakeGearMatrix delegates build-time layer baking to the P2 pipeline so
// exported PNGs (including explicit variants) share the same render + QA path
// as `cmd/generate-gear`. Output layout: outDir/<slot>/<id><dir>.png.
func BakeGearMatrix(outDir, bodyType string) (int, error) {
	bt := bodyType
	if bt == "" {
		bt = "balanced"
	}
	res, err := BuildGearPipeline(GearPipelineOptions{
		BodyTypes: []string{bt},
		Dirs:      []string{"right", "down", "up"},
		Variants:  []string{"all"},
	})
	if err != nil {
		return 0, err
	}
	if res.QA.Failures > 0 {
		return 0, fmt.Errorf("gear matrix QA failed: failures=%d (first: %+v)", res.QA.Failures, res.QA.Issues[0])
	}
	count := 0
	for _, l := range res.Layers {
		slotDir := filepath.Join(outDir, l.Slot)
		if err := os.MkdirAll(slotDir, 0755); err != nil {
			return count, err
		}
		p := filepath.Join(slotDir, filepath.Base(filepath.FromSlash(l.RelPath)))
		f, err := os.Create(p)
		if err != nil {
			return count, err
		}
		if _, err := f.Write(l.PNG); err != nil {
			f.Close()
			return count, err
		}
		if err := f.Close(); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// BakeAllGearAssets is retained for backward compatibility (cmd/generate-assets
// -generate-gear); it now delegates to BakeGearMatrix.
func BakeAllGearAssets(outDir, bodyType string) (int, error) {
	return BakeGearMatrix(outDir, bodyType)
}
