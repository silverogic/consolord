package gfx

// Smithy designs (272x188, ground line y=185, door cx=136).
// The standalone yard anvil is a map prop (anvil.png, marker 'a'); no anvil is
// baked into the smithy artwork.

func paintSmithyDesign(p *paintBuf, city string, variant int) {
	ground := protoSmithyH - 3 // 185
	plinthTop := 177
	door := archSpec{cx: 136, topY: 134, botY: 179, ow: 18, archH: 10}
	_, _, seed := p.ctx.City, p.ctx.Variant, p.seed

	switch city + "_" + itoa(variant) {
	case "alderbury_0":
		// Timber-framed stone smithy with a wood-shingle gable-side roof,
		// right lean-to workshop bay, big two-pot forge chimney and a quench
		// trough by the yard.
		// Right lean-to bay (behind main wall).
		wx0, wx1 := 194, 252
		p.fillWall(wx0, 130, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, 130, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(224, 140, winOpts("win_timber", false, false, true))
		p.paintBeamV(wx0, 130, plinthTop, 4)
		p.paintBeamV(wx1-3, 130, plinthTop, 4)
		p.paintBeamH(wx0, wx1+1, 130, 3)

		// Main body: stone base + plaster upper with half-timbering.
		bx0, bx1, wallTop := 34, 198, 86
		p.fillWall(bx0, 130, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 130, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 126, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 130, []int{bx0 + 2, 96, 168, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(74, 104, winOpts("win_timber", true, false, true))
		p.placeWindow(176, 104, winOpts("win_timber", false, false, true))
		p.paintDoorway(door, doorTimber, 2)
		p.paintForgeHearth(82, 176, 14, 26, seed)
		p.paintToolRack(170, 136)
		p.paintWallLantern(133, 110)

		// Wood-shingle GableSide roof with dormer + big stone chimney.
		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofShingle,
			X0: 22, X1: 204, EaveY: wallTop, RidgeY: 30,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 11,
			Dormers: []DormerSpec{{
				X: 102, Y: 82, W: 20, WallH: 13, RoofH: 10, WallMat: MatPlaster,
				Window: winOpts("win_attic", false, false, true),
			}},
			Chimneys: []ChimneySpec{{X: 48, TopY: 18, BotY: 74, W: 20, Mat: MatStone, Pots: 2, Smoke: true}},
		})
		// Lean-to wood-shingle shed roof.
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofShingle, Seed: seed + 31,
			Shed: &ShedSpec{X0: 190, X1: 256, HighY: 106, LowY: 130, HighLeft: true, Band: 9},
		})

		// Yard props (quench trough, barrels, firewood, sack) ??no anvil.
		p.paintQuenchTrough(200, 184)
		p.placeProp("barrel", 4, 184, false)
		p.placeProp("sack", 16, 184, false)
		p.placeProp("firewood", 236, 184, false)
		p.placeProp("barrel", 258, 184, false)

	case "alderbury_1":
		// Cross-gable clay-tile smithy with a gabled forge bay, left lean-to,
		// twin stone chimneys and weathered plaster over stone.
		wx0, wx1 := 18, 60
		p.fillWall(wx0, 124, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, 124, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(40, 136, winOpts("win_attic", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofClay, Seed: seed + 33,
			Shed: &ShedSpec{X0: 12, X1: 64, HighY: 102, LowY: 126, HighLeft: false, Band: 9},
		})

		bx0, bx1, wallTop := 56, 238, 88
		p.fillWall(bx0, 132, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 132, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 128, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 132, []int{bx0 + 2, 94, 180, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(80, 108, winOpts("win_timber", true, false, true))
		p.placeWindow(194, 108, winOpts("win_timber", true, false, true))
		p.placeWindow(202, 150, winOpts("win_timber", false, true, true))
		p.paintDoorway(door, doorStone, 2)
		p.paintForgeHearth(82, 176, 14, 26, seed)
		p.paintToolRack(164, 139)
		p.paintWallLantern(133, 112)

		p.paintRoof(RoofSpec{
			Shape: RoofCrossGable, Material: RoofClay,
			X0: 44, X1: 250, EaveY: wallTop, RidgeY: 42,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Cross: &CrossGableSpec{
				X0: 100, X1: 172, ApexY: 26, WallTopY: 64, BaseY: 88,
				WallMat: MatPlaster, Window: winOpts("win_arched", false, false, true), Barge: MatOak,
			},
			Chimneys: []ChimneySpec{
				{X: 202, TopY: 28, BotY: 78, W: 18, Mat: MatStone, Pots: 2, Smoke: true},
				{X: 70, TopY: 32, BotY: 76, W: 14, Mat: MatStone, Pots: 1, Smoke: true},
			},
		})

		p.paintQuenchTrough(198, 184)
		p.placeProp("barrel", 4, 184, false)
		p.placeProp("sack", 16, 184, false)
		p.placeProp("firewood", 236, 184, false)
		p.placeProp("crate", 256, 184, false)

	case "bruges_0":
		// Flemish brick smithy with a crow-stepped clay-tile gable, stone
		// caps, hoist beam, brick chimney and string courses.
		bx0, bx1, wallTop := 56, 216, 82
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 112)
		p.paintStoneBand(bx0, bx1, 148)
		// Hoist beam with pulley & rope on the right.
		p.paintBeamH(174, 210, 54, 4)
		p.kneeBrace(182, 66, 198, 58, 3)
		p.disc(205, 60, 3, MatIron, 2)
		p.disc(205, 60, 1, MatBrass, 3)
		p.vLine(205, 63, 96, MatOak, 2)
		p.set(205, 97, MatIron, 2)
		p.set(204, 98, MatIron, 1)
		p.set(206, 98, MatIron, 1)
		// Windows.
		for _, cx := range []int{74, 108} {
			p.placeWindow(cx, 92, winOpts("win_arched", false, false, true))
		}
		for _, cx := range []int{170, 202} {
			p.placeWindow(cx, 92, winOpts("win_arched", false, false, true))
		}
		for _, cx := range []int{70, 98, 174, 202} {
			p.placeWindow(cx, 122, winOpts("win_timber", true, false, true))
		}
		p.paintDoorway(door, doorBrick, 2)
		p.paintForgeHearth(82, 176, 14, 26, seed)
		p.paintToolRack(168, 146)
		p.paintWallLantern(133, 116)

		p.paintRoof(RoofSpec{
			Shape: RoofSteppedGable, Material: RoofClay,
			X0: 42, X1: 230, EaveY: wallTop, RidgeY: 24,
			Ridge: RidgeFinial, Steps: 7, Parapet: MatBrick,
			TrimMat: MatStoneTrim, Seed: seed + 13,
			Chimneys: []ChimneySpec{{X: 152, TopY: 16, BotY: 58, W: 15, Mat: MatBrick, Pots: 2, Smoke: true}},
		})

		p.placeProp("barrel", 22, 184, false)
		p.placeProp("sack", 36, 184, false)
		p.placeProp("crate", 210, 184, false)
		p.placeProp("planter", 236, 184, false)

	case "bruges_1":
		// Wide two-storey brick smithy under a Mansard clay-tile roof with
		// iron cresting, two plaster dormers, stone string courses and a
		// tall brick forge chimney.
		bx0, bx1, wallTop := 40, 232, 94
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 134)
		for _, cx := range []int{72, 104, 168, 200} {
			p.placeWindow(cx, 110, winOpts("win_timber", true, false, true))
		}
		p.placeWindow(206, 148, winOpts("win_timber", false, true, true))
		p.paintDoorway(door, doorBrick, 2)
		p.paintForgeHearth(82, 176, 14, 26, seed)
		p.paintToolRack(168, 140)
		p.paintWallLantern(133, 114)

		p.paintRoof(RoofSpec{
			Shape: RoofMansard, Material: RoofClay,
			X0: 28, X1: 244, EaveY: wallTop, RidgeY: 44,
			Ridge: RidgeCresting, TrimMat: MatOak, Seed: seed + 13,
			Dormers: []DormerSpec{
				{X: 96, Y: 88, W: 22, WallH: 16, RoofH: 11, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
				{X: 176, Y: 88, W: 22, WallH: 16, RoofH: 11, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
			},
			Chimneys: []ChimneySpec{{X: 60, TopY: 24, BotY: 72, W: 16, Mat: MatBrick, Pots: 2, Smoke: true}},
		})

		p.placeProp("barrel", 10, 184, false)
		p.placeProp("crate", 24, 184, false)
		p.placeProp("planter", 238, 184, false)
		p.placeProp("sack", 252, 184, false)
		p.placeProp("barrel", 264, 184, false)

	case "eisenberg_0":
		// Mining-town smithy: rough stone base, dark plaster/timber upper,
		// steep slate GableSide roof, huge three-pot stone chimney, soot,
		// roof louver and a right lean-to.
		wx0, wx1 := 200, 256
		p.fillWall(wx0, 126, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, 126, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(228, 136, winOpts("win_attic", false, false, true))

		bx0, bx1, wallTop := 34, 204, 86
		p.fillWall(bx0, 122, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 122, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, 122, bx1-bx0+1, plinthTop-122)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 118, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 122, []int{bx0 + 2, 92, 160, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(74, 104, winOpts("win_attic", false, false, true))
		p.placeWindow(176, 104, winOpts("win_attic", false, false, true))
		p.paintDoorway(door, doorTimber, 2)
		p.paintForgeHearth(82, 176, 14, 26, seed)
		p.paintToolRack(166, 142)
		p.paintWallLantern(133, 108)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 22, X1: 210, EaveY: wallTop, RidgeY: 38,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Chimneys: []ChimneySpec{{X: 52, TopY: 16, BotY: 74, W: 24, Mat: MatStone, Pots: 3, Smoke: true}},
		})
		p.paintRoofLouver(172, 78, 12, MatIron, seed+17)
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofSlate, Seed: seed + 31,
			Shed: &ShedSpec{X0: 196, X1: 260, HighY: 104, LowY: 126, HighLeft: true, Band: 8},
		})

		p.paintQuenchTrough(206, 184)
		p.placeProp("firewood", 4, 184, false)
		p.placeProp("barrel", 22, 184, false)
		p.placeProp("barrel", 244, 184, false)
		p.placeProp("sack", 258, 184, false)

	case "eisenberg_1":
		// Half-hipped wood-shingle smithy with a left gabled wing, big
		// three-pot chimney, roof louver and soot-dark timber.
		// Left gabled wing.
		wx0, wx1, wy := 18, 64, 118
		p.fillWall(wx0, wy, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, wy, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(40, 136, winOpts("win_timber", true, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 12, X1: 68, EaveY: wy, RidgeY: 92,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 41,
		})

		bx0, bx1, wallTop := 54, 222, 92
		p.fillWall(bx0, 126, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 126, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, 126, bx1-bx0+1, plinthTop-126)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 122, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 126, []int{bx0 + 2, 104, 168, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(82, 108, winOpts("win_attic", false, false, true))
		p.placeWindow(194, 108, winOpts("win_attic", false, false, true))
		p.placeWindow(198, 146, winOpts("win_timber", true, false, true))
		p.paintDoorway(door, doorTimber, 2)
		p.paintForgeHearth(82, 176, 14, 26, seed)
		p.paintToolRack(164, 139)
		p.paintWallLantern(133, 108)

		p.paintRoof(RoofSpec{
			Shape: RoofHalfHip, Material: RoofShingle,
			X0: 42, X1: 234, EaveY: wallTop, RidgeY: 42,
			Ridge: RidgeFinial, TrimMat: MatOak, Seed: seed + 9,
			Chimneys: []ChimneySpec{{X: 178, TopY: 18, BotY: 72, W: 20, Mat: MatStone, Pots: 3, Smoke: true}},
		})
		p.paintRoofLouver(98, 84, 12, MatIron, seed+17)

		p.paintQuenchTrough(110, 184)
		p.placeProp("barrel", 4, 184, false)
		p.placeProp("crate", 18, 184, false)
		p.placeProp("firewood", 232, 184, false)
		p.placeProp("sack", 250, 184, false)

	case "winchester_0":
		// Gothic royal smithy: steep GableFront slate roof with stone coping,
		// gothic dormer, corner pinnacles, pointed portal, buttresses and
		// tall stone forge chimney.
		bx0, bx1, wallTop := 58, 210, 88
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 122)
		p.placeWindow(188, 138, winOpts("win_gothic", false, false, true))
		p.placeWindow(84, 108, winOpts("win_gothic", false, false, true))
		p.placeWindow(188, 108, winOpts("win_gothic", false, false, true))
		sp := door
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintForgeHearth(82, 176, 14, 26, seed)
		p.paintToolRack(122, 108)
		p.paintWallLantern(166, 140)
		p.paintButtress(52, 104, 184, 10, seed+31)
		p.paintButtress(206, 104, 184, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofSlate,
			X0: 44, X1: 224, EaveY: wallTop, RidgeY: 24,
			Ridge: RidgeFinial, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{{
				X: 136, Y: 84, W: 26, WallH: 20, RoofH: 14, WallMat: MatStone,
				Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim,
			}},
			Chimneys: []ChimneySpec{{X: 104, TopY: 18, BotY: 62, W: 14, Mat: MatStone, Pots: 1, Smoke: true}},
		})
		p.paintPinnacle(48, 86, 9, 26)
		p.paintPinnacle(220, 86, 9, 26)

		p.placeProp("barrel", 8, 184, false)
		p.placeProp("planter", 24, 184, false)
		p.placeProp("crate", 240, 184, false)
		p.placeProp("pot", 224, 184, false)

	case "winchester_1":
		// Broad gothic smithy with a GableSide slate roof, two pointed gothic
		// dormers, end pinnacles, pointed windows, buttresses and a right
		// lean-to annex.
		wx0, wx1 := 222, 264
		p.fillWall(wx0, 128, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, 128, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(243, 140, winOpts("win_gothic", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofSlate, Seed: seed + 33,
			Shed: &ShedSpec{X0: 216, X1: 270, HighY: 106, LowY: 128, HighLeft: true, Band: 8},
		})

		bx0, bx1, wallTop := 30, 228, 90
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 126)
		p.paintStoneBand(bx0, bx1, 156)
		for _, cx := range []int{56, 204} {
			p.placeWindow(cx, 106, winOpts("win_gothic", false, false, true))
			p.placeWindow(cx, 148, winOpts("win_gothic", false, false, true))
		}
		p.placeWindow(52, 132, winOpts("win_round", false, false, true))
		p.placeWindow(216, 132, winOpts("win_round", false, false, true))
		sp := door
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintForgeHearth(82, 176, 14, 26, seed)
		p.paintToolRack(166, 136)
		p.paintWallLantern(88, 136)
		p.paintButtress(24, 112, 184, 10, seed+31)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 16, X1: 242, EaveY: wallTop, RidgeY: 40,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{
				{X: 92, Y: 86, W: 22, WallH: 18, RoofH: 12, WallMat: MatStone, Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim},
				{X: 176, Y: 86, W: 22, WallH: 18, RoofH: 12, WallMat: MatStone, Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim},
			},
			Chimneys: []ChimneySpec{{X: 204, TopY: 22, BotY: 72, W: 16, Mat: MatStone, Pots: 2, Smoke: true}},
		})
		p.paintPinnacle(20, 88, 9, 24)
		p.paintPinnacle(236, 88, 9, 24)

		p.placeProp("barrel", 4, 184, false)
		p.placeProp("sack", 16, 184, false)
		p.placeProp("crate", 244, 184, false)
		p.placeProp("barrel", 258, 184, false)
	}
}
