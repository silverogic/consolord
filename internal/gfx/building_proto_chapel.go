package gfx

import "math"

// Chapel prototype designs (256x204, ground line y=201, portal cx=128).

func paintChapelDesign(p *paintBuf, city string, variant int) {
	ground := protoChapelH - 3 // 201
	plinthTop := 193
	doorSP := archSpec{cx: 128, topY: 151, botY: 195, ow: 20, archH: 12, pointed: true}
	_, _, seed := p.ctx.City, p.ctx.Variant, p.seed

	switch city + "_" + itoa(variant) {
	case "alderbury_0":
		// Limestone chapel: steep GableFront clay-tile roof, bell-cote with
		// bell and cross, rose window, flanking lancets, buttresses.
		bx0, bx1, wallTop := 44, 212, 94
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.placeRoseWindow(128, 114, 15, true)
		p.placeWindow(84, 108, winOpts("win_gothic", false, false, true))
		p.placeWindow(172, 108, winOpts("win_gothic", false, false, true))
		p.placeWindow(76, 156, winOpts("win_gothic", false, false, true))
		p.placeWindow(180, 156, winOpts("win_gothic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)
		p.paintButtress(38, 108, 200, 10, seed+31)
		p.paintButtress(206, 108, 200, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofClay,
			X0: 32, X1: 224, EaveY: wallTop, RidgeY: 36,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
		})
		// Small oculus set into the tiled gable face under the bell-cote.
		p.placeWindow(128, 67, winOpts("win_round", false, false, true))
		p.paintBellcote(128, 56, 18, 18, true, seed+21)
		p.placeProp("rosebush", 22, 200, false)
		p.placeProp("planter", 54, 200, false)
		p.placeProp("pot", 190, 200, false)
		p.paintWallLantern(158, 158)
		p.paintIvy(42, 150, false)

	case "alderbury_1":
		// Nave + left lean-to aisle, GableSide clay roof with ridge fleche
		// (bell + cross), rose window, gothic lancets and a wall banner.
		// Aisle wing.
		p.fillWall(26, 134, 59, plinthTop, MatStone, seed+21)
		p.shadeWallPass(26, 134, 59, plinthTop, 0.3, 0.5)
		p.paintPlinth(26, 58, plinthTop, ground, MatStone, seed+23, false)
		p.placeLancet(42, 152, true)

		bx0, bx1, wallTop := 56, 226, 106
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.placeRoseWindow(128, 130, 13, true)
		p.placeWindow(94, 124, winOpts("win_gothic", false, false, true))
		p.placeWindow(170, 124, winOpts("win_gothic", false, false, true))
		p.placeWindow(82, 160, winOpts("win_gothic", false, false, true))
		p.placeWindow(176, 160, winOpts("win_gothic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)
		p.paintBanner(160, 152, 8, 18)
		p.paintButtress(66, 124, 200, 10, seed+31)
		p.paintButtress(220, 120, 200, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofClay,
			X0: 44, X1: 238, EaveY: wallTop, RidgeY: 56,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		// Ridge fleche: small bell-cote + cross.
		p.paintBellcote(141, 74, 18, 16, true, seed+41)
		// Aisle shed roof in front.
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofClay, Seed: seed + 51,
			Shed: &ShedSpec{X0: 22, X1: 62, HighY: 112, LowY: 134, HighLeft: false, Band: 9},
		})
		p.placeProp("barrel", 8, 200, false)
		p.placeProp("planter", 80, 200, false)
		p.placeProp("pot", 162, 200, false)
		p.placeProp("sack", 232, 200, false)
		p.paintIvy(212, 150, true)

	case "bruges_0":
		// Flemish brick chapel with a crow-stepped clay-tile gable, stone
		// caps, apex cross, rose window and dressed stone lancets.
		bx0, bx1, wallTop := 52, 204, 92
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 138)
		p.placeRoseWindow(128, 118, 15, true)
		p.placeWindow(76, 110, winOpts("win_gothic", false, false, true))
		p.placeWindow(180, 110, winOpts("win_gothic", false, false, true))
		p.placeWindow(76, 156, winOpts("win_gothic", false, false, true))
		p.placeWindow(180, 156, winOpts("win_gothic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)
		p.paintButtress(46, 104, 200, 10, seed+31)
		p.paintButtress(198, 104, 200, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofSteppedGable, Material: RoofClay,
			X0: 40, X1: 216, EaveY: wallTop, RidgeY: 34,
			Ridge: RidgeCross, Steps: 7, Parapet: MatBrick,
			TrimMat: MatStoneTrim, Seed: seed + 13,
		})
		p.placeProp("barrel", 22, 200, false)
		p.placeProp("planter", 62, 200, false)
		p.placeProp("pot", 164, 200, false)
		p.placeProp("crate", 214, 200, false)
		p.paintIvy(56, 152, false)

	case "bruges_1":
		// Brick chapel with a GableFront clay-tile roof, slender copper
		// spire/flèche, rose window set in the gable face, right brick
		// aisle under a lean-to tile roof, buttresses and stone lancets.
		bx0, bx1, wallTop := 64, 200, 100
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 140)
		p.placeWindow(86, 116, winOpts("win_gothic", false, false, true))
		p.placeWindow(170, 116, winOpts("win_gothic", false, false, true))
		p.placeWindow(88, 156, winOpts("win_gothic", false, false, true))
		p.placeWindow(168, 156, winOpts("win_gothic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)
		p.paintButtress(58, 112, 200, 10, seed+31)

		// Right aisle.
		p.fillWall(198, 140, 247, plinthTop, MatBrick, seed+21)
		p.shadeWallPass(198, 140, 247, plinthTop, 0.3, 0.5)
		p.paintPlinth(198, 246, plinthTop, ground, MatStone, seed+23, false)
		p.placeLancet(222, 152, true)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofClay,
			X0: 52, X1: 212, EaveY: wallTop, RidgeY: 44,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
		})
		// Flèche: slender stone base + copper spire + cross.
		p.paintSpire(128, 60, 14, 14, 20, seed+41)
		// Rose window set into the tiled gable face.
		p.placeRoseWindow(128, 72, 12, true)
		// Aisle shed roof.
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofClay, Seed: seed + 51,
			Shed: &ShedSpec{X0: 194, X1: 250, HighY: 116, LowY: 140, HighLeft: true, Band: 9},
		})
		p.placeProp("barrel", 16, 200, false)
		p.placeProp("planter", 70, 200, false)
		p.placeProp("pot", 186, 200, false)
		p.placeProp("sack", 32, 200, false)

	case "eisenberg_0":
		// Mining-town chapel: low GableSide slate nave with a tall stone
		// west tower (belfry arch, bell, copper spire and cross), rose
		// window over the portal and gothic lancets.
		// West tower first (behind the nave junction).
		p.paintSpire(47, 193, 40, 118, 38, seed+41)
		p.stamp("bell", 47-4, 90, false)

		bx0, bx1, wallTop := 62, 228, 116
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.placeRoseWindow(128, 132, 11, true)
		p.placeWindow(84, 152, winOpts("win_gothic", false, false, true))
		p.placeWindow(196, 152, winOpts("win_gothic", false, false, true))
		p.placeWindow(80, 124, winOpts("win_round", false, false, true))
		p.placeWindow(176, 124, winOpts("win_round", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)
		p.paintButtress(164, 132, 200, 10, seed+31)
		p.paintButtress(222, 128, 200, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 52, X1: 238, EaveY: wallTop, RidgeY: 68,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		p.placeProp("barrel", 8, 200, false)
		p.placeProp("firewood", 72, 200, false)
		p.placeProp("pot", 158, 200, false)
		p.placeProp("crate", 232, 200, false)
		p.paintIvy(220, 150, true)

	case "eisenberg_1":
		// Slate GableFront chapel with a high bell-cote and cross, rose
		// window, gothic lancets, left buttress and a right lean-to aisle.
		bx0, bx1, wallTop := 52, 196, 104
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.placeRoseWindow(128, 126, 12, true)
		p.placeWindow(82, 114, winOpts("win_gothic", false, false, true))
		p.placeWindow(174, 114, winOpts("win_gothic", false, false, true))
		p.placeWindow(82, 154, winOpts("win_gothic", false, false, true))
		p.placeWindow(174, 154, winOpts("win_gothic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)
		p.paintButtress(46, 116, 200, 10, seed+31)

		// Right aisle.
		p.fillWall(194, 142, 241, plinthTop, MatStone, seed+21)
		p.shadeWallPass(194, 142, 241, plinthTop, 0.3, 0.5)
		p.paintPlinth(194, 240, plinthTop, ground, MatStone, seed+23, false)
		p.placeLancet(217, 154, true)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofSlate,
			X0: 38, X1: 210, EaveY: wallTop, RidgeY: 46,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
		})
		p.paintBellcote(128, 64, 20, 18, true, seed+61)
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofSlate, Seed: seed + 51,
			Shed: &ShedSpec{X0: 190, X1: 246, HighY: 118, LowY: 142, HighLeft: true, Band: 9},
		})
		p.placeProp("barrel", 6, 200, false)
		p.placeProp("planter", 62, 200, false)
		p.placeProp("pot", 158, 200, false)
		p.placeProp("crate", 242, 200, false)

	case "winchester_0":
		// Gothic royal chapel: steep GableFront slate roof with stone coping,
		// apex cross, corner pinnacles, big rose window and tall lancets.
		bx0, bx1, wallTop := 46, 210, 96
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.placeRoseWindow(128, 117, 15, true)
		p.placeWindow(80, 108, winOpts("win_gothic", false, false, true))
		p.placeWindow(176, 108, winOpts("win_gothic", false, false, true))
		p.placeWindow(82, 154, winOpts("win_gothic", false, false, true))
		p.placeWindow(174, 154, winOpts("win_gothic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)
		p.paintButtress(40, 108, 200, 10, seed+31)
		p.paintButtress(204, 108, 200, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofSlate,
			X0: 34, X1: 222, EaveY: wallTop, RidgeY: 36,
			Ridge: RidgeCross, TrimMat: MatStoneTrim, Seed: seed + 9,
		})
		// Gothic gable lancet set into the slate roof face.
		p.placeWindow(128, 54, winOpts("win_gothic", false, false, true))
		p.paintPinnacle(45, 106, 12, 34)
		p.paintPinnacle(211, 106, 12, 34)
		p.placeProp("barrel", 10, 200, false)
		p.placeProp("planter", 58, 200, false)
		p.placeProp("pot", 160, 200, false)
		p.placeProp("crate", 224, 200, false)
		p.paintIvy(198, 148, true)

	case "winchester_1":
		// Grand chapel with a central stone tower over the portal, copper
		// pyramid spire + cross, tower rose window and belfry louvres, twin
		// tower pinnacles, slate GableSide roofs over the flanking nave and
		// corner buttresses.
		bx0, bx1, wallTop := 26, 230, 122
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.placeWindow(44, 150, winOpts("win_gothic", false, false, true))
		p.placeWindow(74, 150, winOpts("win_gothic", false, false, true))
		p.placeWindow(182, 150, winOpts("win_gothic", false, false, true))
		p.placeWindow(212, 150, winOpts("win_gothic", false, false, true))
		p.placeWindow(56, 132, winOpts("win_round", false, false, true))
		p.placeWindow(200, 132, winOpts("win_round", false, false, true))
		p.paintButtress(20, 134, 200, 10, seed+31)
		p.paintButtress(222, 134, 200, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 16, X1: 240, EaveY: wallTop, RidgeY: 88,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})

		// Central tower body.
		tx0, tx1, tTop := 94, 162, 72
		p.fillAshlar(tx0, tTop, tx1+1, plinthTop, MatStone, seed+41, 8, 18, 2)
		p.shadeWallPass(tx0, tTop, tx1+1, plinthTop, 0.35, 0.35)
		p.paintQuoins(tx0, tTop, tx1-tx0+1, plinthTop-tTop)
		p.paintPlinth(tx0, tx1, plinthTop, ground, MatStone, seed+43, false)
		for y := tTop; y <= plinthTop; y++ {
			p.ink(tx0-1, y)
			p.ink(tx1+1, y)
		}
		// Tower buttresses at the base corners.
		p.paintButtress(88, 104, 200, 10, seed+45)
		p.paintButtress(154, 104, 200, 10, seed+47)
		// Belfry: two pointed louvred arches.
		for _, bx := range []int{112, 144} {
			sp := archSpec{cx: bx, topY: 80, botY: 98, ow: 6, archH: 8, pointed: true}
			for y := sp.topY; y <= sp.botY; y++ {
				for x := bx - sp.ow; x <= bx+sp.ow; x++ {
					if sp.inside(x, y) {
						t := 0
						if y%3 == 0 {
							t = 2
						}
						p.set(x, y, MatOak, t)
					}
				}
			}
			for y := sp.topY - 1; y <= sp.botY+1; y++ {
				for x := bx - sp.ow - 1; x <= bx+sp.ow+1; x++ {
					if sp.inside(x, y) {
						continue
					}
					if sp.inside(x-1, y) || sp.inside(x+1, y) || sp.inside(x, y-1) || sp.inside(x, y+1) {
						p.ink(x, y)
					}
				}
			}
		}
		// Rose window on the tower over the portal.
		p.placeRoseWindow(128, 124, 14, true)
		p.paintDoorway(doorSP, doorStone, 2)

		// Tower cornice.
		for x := 88; x <= 168; x++ {
			p.set(x, 66, MatStoneTrim, 4)
			p.set(x, 67, MatStoneTrim, 3)
			p.set(x, 68, MatStoneTrim, 2)
			p.set(x, 69, MatStoneTrim, 1)
			p.ink(x, 70)
		}
		p.ink(87, 66)
		p.ink(169, 66)
		p.ink(87, 69)
		p.ink(169, 69)
		for x := 90; x <= 166; x += 8 {
			p.set(x, 68, MatStoneTrim, 0)
		}
		// Copper pyramid spire.
		spireApex := 22
		rows := triangleRows(128, 36, spireApex, 66)
		base := func(x, y int) float64 {
			ty := float64(y-spireApex) / float64(66-spireApex)
			tx := float64(x-92) / 72
			return 3.2 - 0.95*ty - 0.5*tx
		}
		p.roofRows(rows, RoofCopper, seed+51, spireApex, base)
		p.paintHipRidge(128, spireApex, 92, 66, MatCopper)
		p.paintHipRidge(128, spireApex, 164, 66, MatCopper)
		// horizontal patina bands
		for _, yy := range []int{34, 46, 57} {
			t := float64(yy-spireApex) / float64(66-spireApex)
			hw := int(math.Round(36 * t))
			for x := 128 - hw; x <= 128+hw; x++ {
				if p.opaque(x, yy) {
					p.darken(x, yy, 1)
				}
			}
		}
		p.paintCross(128, spireApex)
		// Tower corner pinnacles.
		p.paintPinnacle(96, 70, 8, 20)
		p.paintPinnacle(160, 70, 8, 20)

		// Props.
		p.placeProp("barrel", 6, 200, false)
		p.placeProp("planter", 32, 200, false)
		p.placeProp("pot", 168, 200, false)
		p.placeProp("crate", 238, 200, false)
		p.paintIvy(224, 148, true)
	}
}
