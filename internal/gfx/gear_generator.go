package gfx

import (
	"fmt"
	"image"
	"image/png"
	"math"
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

// drawGearCape draws a flowing cloak or backpack anchored to the shoulders/collar.
func (c portrait) drawGearCape(neck, hip image.Point, side bool, dir FacingDir, widthScale float64, r data.GearRecipe) {
	prim := recipeRamp(r.PrimaryRamp)
	trim := recipeRamp(r.TrimRamp)
	if widthScale <= 0 {
		widthScale = 1.0
	}

	// Backpack style ("pack")
	if r.ID == "pack" {
		if dir == DirDown {
			// Straps / pack edges peeking cleanly behind shoulders in front view
			topY := neck.Y + 2
			botY := hip.Y - 2
			hw := int(math.Round(9.5 * widthScale))
			c.box(neck.X-hw, topY, 3, botY-topY, prim[1])
			c.box(neck.X+hw-2, topY, 3, botY-topY, prim[1])
			return
		}
		packTop := neck.Y + 2
		packBot := hip.Y + 1
		if side {
			// Pack resting cleanly on the back in side profile
			pw := int(math.Round(6.0 * (0.5 + 0.5*widthScale)))
			c.box(neck.X-pw-4, packTop, pw+3, packBot-packTop, prim[1])
			c.box(neck.X-pw-3, packTop+1, pw+1, packBot-packTop-2, prim[2])
			c.box(neck.X-pw-3, packTop+2, pw, 2, trim[2])
			return
		}
		// DirUp: full backpack centered on back
		hw := int(math.Round(7.5 * widthScale))
		c.box(neck.X-hw, packTop, hw*2+1, packBot-packTop, prim[1])
		c.box(neck.X-hw+1, packTop+1, hw*2-1, packBot-packTop-2, prim[2])
		c.box(neck.X-hw+2, packTop+2, hw*2-3, 3, prim[3])
		c.box(neck.X-hw+1, packTop+6, hw*2-1, 2, trim[2])
		return
	}

	// Flowing medieval cloak
	topY := neck.Y + 1
	drop := 12
	switch r.Hem {
	case "robe":
		drop = 17
	case "coat":
		drop = 15
	case "tunic":
		drop = 11
	}
	botY := hip.Y + drop
	rows := max(1, botY-topY)
	for y := topY; y <= botY; y++ {
		t := float64(y-topY) / float64(rows)
		if side {
			// Drapes gently behind the back in side view
			backOff := int(math.Round(5.5 + 4.0*t))
			frontOff := int(math.Round(-1.0 + 1.5*t))
			if dir == DirUp {
				backOff = int(math.Round(8.5 * widthScale))
			}
			for x := neck.X - backOff; x <= neck.X-frontOff; x++ {
				u := float64(x-(neck.X-backOff)) / float64(max(1, backOff-frontOff))
				col := prim[2]
				if y == botY || x == neck.X-backOff {
					col = prim[1]
				} else if u > 0.65 && t < 0.7 {
					col = prim[3]
				} else if u < 0.28 {
					col = prim[1]
				}
				c.SetNRGBA(x, y, col)
			}
			continue
		}
		hw := (7.5 + 3.0*t) * widthScale
		if dir == DirDown {
			// In front view, cape peeks gracefully behind shoulders and waist
			hw = (8.8 + 2.6*t) * widthScale
		}
		start := -int(math.Ceil(hw))
		end := int(math.Ceil(hw))
		for s := start; s <= end; s++ {
			sf := float64(s)
			if sf < -hw || sf > hw {
				continue
			}
			u := sf / max(1.0, hw)
			// Vertical drapery folds
			fold := math.Sin(u*math.Pi*2.5) * 0.28
			lit := -u*0.45 + fold + (0.20 - t*0.30)
			col := prim[2]
			if y == topY && absPixel(s) <= 4 {
				col = trim[2]
			} else if y == botY {
				col = trim[1]
			} else if lit > 0.25 {
				col = prim[3]
			} else if lit < -0.25 {
				col = prim[1]
			}
			c.SetNRGBA(neck.X+s, y, col)
		}
	}
}

// drawGearBottom draws tailored trousers or plate greaves over the upper/mid pillar legs.
func (c portrait) drawGearBottom(a, k, f image.Point, rDelta float64, r data.GearRecipe) {
	prim := recipeRamp(r.PrimaryRamp)
	thick := max(0.6, r.Thickness)
	rTop := max(2.4, 3.3+rDelta+thick*0.45)
	rMid := max(2.3, 3.1+rDelta+thick*0.35)
	midShin := image.Pt((k.X+f.X)/2, (k.Y+f.Y)/2)
	c.drawRoundedLimb(a, k, rTop, rMid, prim, prim[0])
	c.drawRoundedLimb(k, midShin, rMid, rMid-0.1, prim, prim[0])
}

// drawGearShoes draws chunky RPG boots over the ankles and feet.
func (c portrait) drawGearShoes(k, f image.Point, side bool, rDelta float64, r data.GearRecipe) {
	prim := recipeRamp(r.PrimaryRamp)
	trim := recipeRamp(r.TrimRamp)
	thick := max(0.6, r.Thickness)
	cuff := image.Pt((k.X+f.X*2)/3, (k.Y+f.Y*2)/3)
	rBoot := max(2.3, 3.1+rDelta+thick*0.40)
	toe := image.Pt(0, 1)
	if side {
		toe = image.Pt(2, 0)
	}
	c.drawRoundedLimb(cuff, f, rBoot, rBoot, prim, prim[0])
	c.drawRoundedLimb(f, f.Add(toe), rBoot, rBoot-0.1, prim, prim[0])
	// Boot cuff trim band
	c.box(cuff.X-int(rBoot)+1, cuff.Y-1, int(rBoot*2)-1, 1, trim[2])
	// Dark boot sole
	c.box(f.X-int(rBoot)+1, f.Y+int(rBoot)-1, int(rBoot*2)-1, 1, prim[0])
}

// drawGearSleeve draws a tailored sleeve along shoulder -> elbow -> wrist so arms
// stay distinctly separated from the torso (zero poncho/sack look).
func (c portrait) drawGearSleeve(a, e, h image.Point, run bool, rDelta float64, r data.GearRecipe) {
	if r.Sleeve == "none" {
		return
	}
	prim := recipeRamp(r.PrimaryRamp)
	trim := recipeRamp(r.TrimRamp)
	// Overalls: cream shirt shows on the sleeves while the beige overalls cover the torso.
	if (r.Bib || r.Straps) && (r.AccentRamp[0] != 0 || r.AccentRamp[1] != 0 || r.AccentRamp[2] != 0) {
		prim = recipeRamp(r.AccentRamp)
	}
	thick := max(0.6, r.Thickness)
	r0 := max(2.4, 3.1+rDelta+thick*0.42)
	r1 := max(2.2, 2.8+rDelta+thick*0.32)

	// Shorten sleeve according to recipe style so wrists/forearms emerge naturally
	frac := 0.84 // full sleeve stops cleanly at wrist cuff
	switch r.Sleeve {
	case "three_quarter":
		frac = 0.68
	case "short":
		frac = 0.44
	}
	cuff := image.Pt(
		a.X+int(math.Round(float64(h.X-a.X)*frac)),
		a.Y+int(math.Round(float64(h.Y-a.Y)*frac)),
	)
	if run && frac > 0.55 {
		c.drawRoundedLimb(a, e, r0, (r0+r1)/2, prim, prim[0])
		c.drawRoundedLimb(e, cuff, (r0+r1)/2, r1, prim, prim[0])
	} else {
		c.drawRoundedLimb(a, cuff, r0, r1, prim, prim[0])
	}
	// Crisp cuff trim ring
	c.box(cuff.X-int(r1)+1, cuff.Y, int(r1*2)-1, 1, trim[2])
	// Layered rounded pauldron cap on shoulder when enabled (e.g. Knight)
	if r.Pauldrons {
		pr := r0 + 0.9
		c.drawDisc(a.X, a.Y, pr, prim[0])
		c.drawDisc(a.X, a.Y, pr-0.8, prim[2])
		c.drawDisc(a.X-1, a.Y-1, max(1.0, pr-1.8), prim[3])
		c.box(a.X-int(pr)+1, a.Y+int(pr)-2, int(pr*2)-1, 1, trim[2])
	}
}

// drawGearGloves draws fitted gloves or steel gauntlets over the wrist and fist.
func (c portrait) drawGearGloves(a, h image.Point, rDelta float64, r data.GearRecipe) {
	prim := recipeRamp(r.PrimaryRamp)
	trim := recipeRamp(r.TrimRamp)
	thick := max(0.5, r.Thickness)
	wrist := image.Pt(
		a.X+int(math.Round(float64(h.X-a.X)*0.78)),
		a.Y+int(math.Round(float64(h.Y-a.Y)*0.78)),
	)
	rg := max(2.1, 2.7+rDelta+thick*0.35)
	c.drawRoundedLimb(wrist, h, rg, rg, prim, prim[0])
	c.box(wrist.X-int(rg)+1, wrist.Y, int(rg*2)-1, 1, trim[2])
}

// drawGearTorso renders a tailored top or full_body robe directly over the parametric
// organic torso curve (neck -> shoulders -> chest -> tapered waist -> hips -> hem).
func (c portrait) drawGearTorso(neck, hip image.Point, side bool, dir FacingDir, widthScale float64, r data.GearRecipe) {
	prim := recipeRamp(r.PrimaryRamp)
	trim := recipeRamp(r.TrimRamp)
	hasAccent := r.AccentRamp[0] != 0 || r.AccentRamp[1] != 0 || r.AccentRamp[2] != 0
	accent := prim
	if hasAccent {
		accent = recipeRamp(r.AccentRamp)
	}
	hasBibLayout := r.Bib || r.Straps
	garment := prim
	if hasBibLayout && hasAccent {
		garment = accent // base garment is the cream shirt under the overalls
	}
	if widthScale <= 0 {
		widthScale = 1.0
	}
	thick := max(0.6, r.Thickness)

	// Extend bottom below hips based on hem style (waist, tunic, coat, full_body robe)
	extraDrop := 3.0
	switch r.Hem {
	case "tunic":
		extraDrop = 6.5
	case "coat":
		extraDrop = 9.0
	case "robe":
		extraDrop = 13.5
	}
	if r.Slot == string(SlotFullBody) && extraDrop < 11.0 {
		extraDrop = 13.5
	}

	endPt := image.Pt(hip.X, hip.Y+int(math.Round(extraDrop)))
	dx := float64(endPt.X - neck.X)
	dy := float64(endPt.Y - neck.Y)
	length := max(1.0, math.Hypot(dx, dy))
	px, py := dy/length, -dx/length
	steps := int(math.Ceil(length * 2.5))

	// Waist normalized position along neck -> endPt
	hipFrac := float64(max(1, hip.Y-neck.Y)) / max(1.0, float64(endPt.Y-neck.Y))

	frontKnots := [][2]float64{
		{0.00, 3.8 + thick*0.5},           // collar
		{0.12, 7.2 + thick*0.6},           // tailored shoulder slope
		{0.25, 8.6 + thick*0.6},           // chest fullness
		{0.48, 7.9 + thick*0.4},           // ribcage taper
		{hipFrac * 0.78, 7.1 + thick*0.3}, // crisp waist cinch
		{hipFrac, 8.2 + thick*0.5},        // hip curve
		{1.00, 8.8 + thick*0.6},           // tailored hem flare
	}
	if r.Hem == "robe" || r.Slot == string(SlotFullBody) {
		frontKnots[len(frontKnots)-1][1] = 9.6 + thick*0.6
	}

	sideFrontKnots := [][2]float64{
		{0.00, 3.2 + thick*0.4},
		{0.25, 6.2 + thick*0.5},
		{hipFrac * 0.78, 4.9 + thick*0.3},
		{hipFrac, 5.4 + thick*0.4},
		{1.00, 6.0 + thick*0.5},
	}
	sideBackKnots := [][2]float64{
		{0.00, 3.2 + thick*0.4},
		{0.28, 5.8 + thick*0.5},
		{hipFrac * 0.78, 4.6 + thick*0.3},
		{hipFrac, 5.8 + thick*0.4},
		{1.00, 6.2 + thick*0.5},
	}

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx := float64(neck.X) + dx*t
		cy := float64(neck.Y) + dy*t

		var leftW, rightW float64
		if side {
			leftW = sampleProfile(t, sideBackKnots) * (0.5 + 0.5*widthScale)
			rightW = sampleProfile(t, sideFrontKnots) * (0.5 + 0.5*widthScale)
		} else {
			hw := sampleProfile(t, frontKnots) * widthScale
			leftW, rightW = hw, hw
		}

		span := max(1.0, leftW+rightW)
		start := -int(math.Ceil(leftW))
		end := int(math.Ceil(rightW))
		isWaistBelt := r.Belt && math.Abs(t-hipFrac*0.84) < 0.045
		isCollar := t < 0.09
		isHem := t > 0.93

		for s := start; s <= end; s++ {
			sf := float64(s)
			if sf < -leftW || sf > rightW {
				continue
			}
			// V-neck opening in front view
			if !side && dir == DirDown && r.Collar == "vneck" && t < 0.22 && absPixel(s) <= int(math.Round((0.22-t)*14)) {
				continue
			}
			// Subtle center split at bottom of coat/tunic (not full_body closed robe)
			if !side && r.Slot != string(SlotFullBody) && r.Hem == "coat" && t > hipFrac+0.12 && absPixel(s) == 0 {
				continue
			}

			x := int(math.Round(cx + px*sf))
			y := int(math.Round(cy + py*sf))
			u := (sf+leftW)/span*2.0 - 1.0
			lit := -u*0.65 + (0.28 - t*0.35)

			// Base garment tone (cream shirt under overalls, primary ramp otherwise)
			col := garment[2]
			if lit > 0.30 {
				col = garment[3]
			} else if lit < -0.26 {
				col = garment[1]
			}

			// Center tabard / robe front vertical panel
			if !side && dir == DirDown && hasAccent && !hasBibLayout && !r.Stole && t > 0.14 && absPixel(s) <= 2 {
				col = accent[2]
				if lit > 0.20 {
					col = accent[3]
				} else if lit < -0.15 {
					col = accent[1]
				}
			}

			// Overalls silhouette: beige chest bib, shoulder straps and lower body panel.
			au := math.Abs(u)
			strapPixel := false
			if hasBibLayout {
				inOveralls := false
				waistT := hipFrac * 0.84
				if side {
					switch {
					case t >= waistT:
						inOveralls = true
					case r.Bib && t >= 0.22 && u >= 0.10:
						inOveralls = true
					case r.Straps && t < 0.22 && u >= 0.10 && u <= 0.56:
						inOveralls = true
						strapPixel = true
					}
				} else {
					switch {
					case t >= waistT:
						inOveralls = true
					case r.Bib && t >= 0.22 && au <= 0.52:
						inOveralls = true
					}
					if r.Straps && t < 0.22 && au >= 0.34 && au <= 0.52 {
						inOveralls = true
						strapPixel = true
					}
				}
				if inOveralls {
					col = prim[2]
					if lit > 0.22 {
						col = prim[3]
					} else if lit < -0.20 {
						col = prim[1]
					}
					// Crisp dark seam outline separating beige overalls from the cream shirt.
					if !side && t >= 0.22 && t < waistT && math.Abs(au-0.52) < 0.07 {
						col = prim[0]
					}
					if !side && strapPixel && (math.Abs(au-0.34) < 0.05 || math.Abs(au-0.52) < 0.05) {
						col = prim[0]
					}
					if side && r.Bib && t >= 0.22 && t < waistT && math.Abs(u-0.10) < 0.07 {
						col = prim[0]
					}
					if !side && math.Abs(t-0.22) < 0.025 && au < 0.34 {
						col = prim[1] // bib top edge shadow
					}
					if !side && dir == DirDown && t > 0.38 && t < 0.43 && au > 0.16 && au < 0.36 {
						col = prim[1] // bib pocket seam
					}
				}
			}

			// Clerical stole: two vertical gold bands down the front/back (one on the side profile),
			// with a small cross motif at chest height.
			if r.Stole && t > 0.07 && t < 0.93 {
				if side {
					if u >= 0.28 && u <= 0.62 {
						col = trim[2]
						if lit > 0.22 {
							col = trim[3]
						} else if lit < -0.18 {
							col = trim[1]
						}
						if math.Abs(u-0.28) < 0.05 || math.Abs(u-0.62) < 0.05 {
							col = trim[1]
						}
					}
				} else if dir == DirDown || dir == DirUp {
					for _, c := range []float64{-0.34, 0.34} {
						if math.Abs(u-c) <= 0.12 {
							col = trim[2]
							if lit > 0.22 {
								col = trim[3]
							} else if lit < -0.18 {
								col = trim[1]
							}
							if math.Abs(math.Abs(u-c)-0.12) < 0.045 {
								col = trim[1] // stole edge trim
							}
							if dir == DirDown {
								// small gold cross on both stole bands
								if math.Abs(u-c) < 0.035 && t > 0.24 && t < 0.36 {
									col = trim[3]
								}
								if math.Abs(t-0.29) < 0.025 && math.Abs(u-c) <= 0.085 {
									col = trim[3]
								}
							}
						}
					}
				}
			}

			// Crisp collar trim, waist belt + buckle, and hem trim
			if isCollar {
				if hasBibLayout && strapPixel {
					// straps pass over the collar/shoulder line
				} else if hasBibLayout {
					col = garment[3]
				} else {
					col = trim[2]
					if r.Collar == "high" && t < 0.04 {
						col = trim[3]
					}
				}
			} else if isWaistBelt {
				col = trim[1]
				if !side && dir == DirDown && absPixel(s) <= 1 {
					col = trim[3] // belt buckle
				} else if lit > 0.15 {
					col = trim[2]
				}
			} else if isHem {
				if hasBibLayout {
					col = prim[1]
					if t > 0.97 {
						col = prim[0]
					}
				} else {
					col = trim[2]
					if t > 0.97 {
						col = trim[1]
					}
				}
			} else if sf < -leftW+1.0 || sf > rightW-1.0 {
				// Crisp garment edge contour separating torso from sleeves
				col = prim[0]
			}
			c.SetNRGBA(x, y, col)
		}
	}
}

// RenderGearLayerCPU renders a single procedural gear recipe onto a transparent 128x160
// canvas aligned to pose and spec (used for build-time PNG baking via cmd/generate-assets).
func RenderGearLayerCPU(recipe data.GearRecipe, pose MotionPose, spec CharacterSpec) *image.NRGBA {
	b := solveBodyForSpec(pose.Action, float64(pose.Phase)/1000, spec)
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
			if dir == DirUp && pose.Action == MotionSit {
				f.Y++
			}
			c.drawGearBottom(a, k, f, spec.LimbRadiusDelta, recipe)
		}
	case SlotShoes:
		for i := 0; i < 2; i++ {
			k, f := at(b.knee[i]), at(b.ankle[i])
			k = k.Add(kneeNudge(pose, i, side))
			f = f.Add(stepNudge(pose, i, side))
			if dir == DirUp && pose.Action == MotionSit {
				f.Y++
			}
			c.drawGearShoes(k, f, side, spec.LimbRadiusDelta, recipe)
		}
	case SlotGloves:
		for i := 0; i < 2; i++ {
			a, h := at(b.shoulder[i]), at(b.fist[i]).Add(armNudge(pose, i, side))
			c.drawGearGloves(a, h, spec.LimbRadiusDelta, recipe)
		}
	case SlotTop, SlotFullBody:
		c.drawGearTorso(neckPt, hipPt, side, dir, spec.TorsoWidthScale, recipe)
		for i := 0; i < 2; i++ {
			a, e, h := at(b.shoulder[i]), at(b.elbow[i]), at(b.fist[i])
			nudge := armNudge(pose, i, side)
			h = h.Add(nudge)
			e = e.Add(image.Pt(nudge.X/3, nudge.Y/3))
			c.drawGearSleeve(a, e, h, pose.Action == MotionRun, spec.LimbRadiusDelta, recipe)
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

	lookup := func(slot EquipmentSlot, id string) {
		if id == "" {
			return
		}
		if r, ok := book.ByID[id]; ok {
			out[slot] = r
		}
	}

	lookup(SlotCape, loadout.Get(SlotCape))
	if fb := loadout.Get(SlotFullBody); fb != "" {
		lookup(SlotFullBody, fb)
	} else {
		lookup(SlotTop, loadout.Get(SlotTop))
		lookup(SlotBottom, loadout.Get(SlotBottom))
	}

	// Class-matched gloves & shoes recipes
	switch avatar.Outfit {
	case "knight_plate":
		lookup(SlotGloves, "knight_gauntlets")
		lookup(SlotShoes, "knight_boots")
	case "archer_tunic":
		lookup(SlotGloves, "archer_gloves")
		lookup(SlotShoes, "archer_boots")
	case "merchant_coat":
		lookup(SlotGloves, "merchant_gloves")
		lookup(SlotShoes, "merchant_boots")
	case "mage_robe", "scholar_robe":
		lookup(SlotGloves, "mage_gloves")
		lookup(SlotShoes, "mage_boots")
	case "bishop_robe":
		lookup(SlotGloves, "bishop_gloves")
		lookup(SlotShoes, "bishop_boots")
	case "tavern_overalls":
		lookup(SlotShoes, "commoner_boots")
	}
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

	b := solveBodyForSpec(pose.Action, float64(pose.Phase)/1000, charSpec)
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
		if dir == DirUp && pose.Action == MotionSit {
			// Back view projects the seated forward foot offset upward; re-plant the soles.
			f.Y++
		}
		legSeam := flesh[1]
		c.drawRoundedLimb(a, k, max(2.2, 3.3+rDelta), max(2.1, 3.1+rDelta), flesh, legSeam)
		c.drawRoundedLimb(k, f, max(2.1, 3.1+rDelta), max(2.0, 3.0+rDelta), flesh, legSeam)
		toe := image.Pt(0, 1)
		if side {
			toe = image.Pt(2, 0)
		}
		c.drawRoundedLimb(f, f.Add(toe), max(2.0, 3.0+rDelta), max(1.9, 2.9+rDelta), flesh, legSeam)
		if hasBottom {
			c.drawGearBottom(a, k, f, rDelta, bottomRec)
		}
		if hasShoes {
			c.drawGearShoes(k, f, side, rDelta, shoesRec)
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
			c.drawGearSleeve(a, e, h, pose.Action == MotionRun, rDelta, torsoRec)
		}
		if hasGloves {
			c.drawGearGloves(a, h, rDelta, glovesRec)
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
	paintOuterBlack(c.NRGBA, c.scale)
	return c.NRGBA
}

// BakeAllGearAssets bakes all YAML gear recipes into 128x160 PNGs under outDir/<slot>/<id><dir>.png.
func BakeAllGearAssets(outDir, bodyType string) (int, error) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		return 0, err
	}
	spec := GetSpecForBodyType(bodyType)
	dirs := []struct {
		suffix string
		dir    FacingDir
	}{
		{"", DirRight},
		{"_down", DirDown},
		{"_up", DirUp},
	}

	count := 0
	for _, r := range book.Recipes {
		slotDir := filepath.Join(outDir, r.Slot)
		if err := os.MkdirAll(slotDir, 0755); err != nil {
			return count, err
		}
		for _, d := range dirs {
			im := RenderGearLayerCPU(r, MotionPose{Action: MotionIdle, Facing: d.dir, ScaleY: 1}, spec)
			// Warm pure-black outline to ColInk (#231B17) for embedded PNG compliance
			for i := 0; i < len(im.Pix); i += 4 {
				if im.Pix[i+3] == 255 && im.Pix[i] < 26 && im.Pix[i+1] < 26 && im.Pix[i+2] < 26 {
					im.Pix[i], im.Pix[i+1], im.Pix[i+2] = ui.ColInk.R, ui.ColInk.G, ui.ColInk.B
				}
			}
			p := filepath.Join(slotDir, fmt.Sprintf("%s%s.png", r.ID, d.suffix))
			f, err := os.Create(p)
			if err != nil {
				return count, err
			}
			if err := png.Encode(f, im); err != nil {
				f.Close()
				return count, err
			}
			f.Close()
			count++
		}
	}
	return count, nil
}
