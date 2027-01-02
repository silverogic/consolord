package gfx

// Dock warehouse designs (320x188, ground line y=185, door cx=160).
// Wide cargo halls with arched cargo doorways, wood-shingle/slate/clay roofs,
// roof monitors, hoist beams/cranes and dockside cargo props.

func paintDockDesign(p *paintBuf, city string, variant int) {
	ground := protoDockH - 3 // 185
	plinthTop := 177
	door := archSpec{cx: 160, topY: 137, botY: 179, ow: 19, archH: 11}
	_, _, seed := p.ctx.City, p.ctx.Variant, p.seed

	switch city + "_" + itoa(variant) {
	case "alderbury_0":
		// Wood-shingle GableSide warehouse with a louvered roof monitor,
		// timber-framed plaster over stone, stone cargo arch and a right-hand
		// timber hoist crane with hanging crate.
		bx0, bx1, wallTop := 26, 286, 100
		p.fillWall(bx0, 130, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 130, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 126, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 130, []int{bx0 + 2, 62, 120, 196, 238, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(74, 106, winOpts("win_timber", false, false, true))
		p.placeWindow(238, 106, winOpts("win_timber", false, false, true))
		p.placeWindow(160, 104, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorStone, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofShingle,
			X0: 14, X1: 298, EaveY: wallTop, RidgeY: 44,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Dormers: []DormerSpec{
				{X: 108, Y: 94, W: 26, WallH: 11, RoofH: 9, WallMat: MatOak, Window: windowOpts{Stamp: "vent"}, Barge: MatOak},
				{X: 214, Y: 94, W: 26, WallH: 11, RoofH: 9, WallMat: MatOak, Window: windowOpts{Stamp: "vent"}, Barge: MatOak},
			},
		})
		p.paintCrane(294, 184, 28, 238, seed+21)

		p.placeProp("barrel", 6, 184, false)
		p.placeProp("crate", 18, 184, false)
		p.placeProp("fishcrate", 32, 184, false)
		p.placeProp("sack", 48, 184, false)
		p.placeProp("rope_coil", 60, 184, false)
		p.placeProp("barrel", 264, 184, false)
		p.placeProp("crate", 276, 184, false)

	case "alderbury_1":
		// Half-hipped wood-shingle warehouse with a left loading lean-to,
		// louvered roof monitors, gable hoist beam with pulley, and a compact
		// cluster of dockside cargo.
		wx0, wx1, wy := 12, 60, 126
		p.fillWall(wx0, wy, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, wy, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(38, 136, winOpts("win_timber", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofShingle, Seed: seed + 33,
			Shed: &ShedSpec{X0: 8, X1: 68, HighY: 108, LowY: 128, HighLeft: false, Band: 9},
		})

		bx0, bx1, wallTop := 48, 280, 102
		p.fillWall(bx0, 132, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 132, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 128, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 132, []int{bx0 + 2, 80, 132, 188, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(84, 108, winOpts("win_timber", false, false, true))
		p.placeWindow(246, 108, winOpts("win_timber", false, false, true))
		p.placeWindow(160, 106, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorStone, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofHalfHip, Material: RoofShingle,
			X0: 34, X1: 294, EaveY: wallTop, RidgeY: 48,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Dormers: []DormerSpec{
				{X: 116, Y: 96, W: 26, WallH: 11, RoofH: 9, WallMat: MatOak, Window: windowOpts{Stamp: "vent"}, Barge: MatOak},
				{X: 222, Y: 96, W: 26, WallH: 11, RoofH: 9, WallMat: MatOak, Window: windowOpts{Stamp: "vent"}, Barge: MatOak},
			},
		})
		// Hoist beam with pulley and rope.
		p.paintBeamH(238, 282, 58, 4)
		p.kneeBrace(246, 70, 262, 62, 3)
		p.disc(276, 64, 3, MatIron, 2)
		p.disc(276, 64, 1, MatBrass, 3)
		p.vLine(276, 67, 118, MatOak, 2)
		p.set(276, 119, MatIron, 2)
		p.set(275, 120, MatIron, 1)
		p.set(277, 120, MatIron, 1)
		// Hanging cargo crate on a sling.
		p.hLine(270, 282, 118, MatThatch, 3)
		p.ink(269, 118)
		p.ink(283, 118)
		p.placeProp("crate", 270, 128, false)

		p.placeProp("barrel", 4, 184, false)
		p.placeProp("crate", 16, 184, false)
		p.placeProp("fishcrate", 32, 184, false)
		p.placeProp("sack", 48, 184, false)
		p.placeProp("rope_coil", 62, 184, false)
		p.placeProp("crate", 258, 184, false)
		p.placeProp("barrel", 274, 184, false)
		p.placeProp("sack", 290, 184, false)

	case "bruges_0":
		// Flemish brick warehouse with a crow-stepped clay-tile gable, stone
		// caps, arched windows and a right-hand dock crane.
		bx0, bx1, wallTop := 34, 286, 100
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 130)
		p.paintStoneBand(bx0, bx1, 156)
		p.placeWindow(76, 108, winOpts("win_arched", false, false, true))
		p.placeWindow(244, 108, winOpts("win_arched", false, false, true))
		p.placeWindow(160, 106, winOpts("win_round", false, false, true))
		p.placeWindow(74, 146, winOpts("win_timber", true, false, true))
		p.placeWindow(246, 146, winOpts("win_timber", true, false, true))
		p.paintDoorway(door, doorBrick, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofSteppedGable, Material: RoofClay,
			X0: 24, X1: 296, EaveY: wallTop, RidgeY: 38,
			Ridge: RidgeFinial, Steps: 7, Parapet: MatBrick,
			TrimMat: MatStoneTrim, Seed: seed + 13,
		})
		p.paintCrane(294, 184, 30, 240, seed+21)

		p.placeProp("barrel", 8, 184, false)
		p.placeProp("crate", 20, 184, false)
		p.placeProp("barrel", 34, 184, false)
		p.placeProp("fishcrate", 48, 184, false)
		p.placeProp("rope_coil", 64, 184, false)
		p.placeProp("sack", 254, 184, false)
		p.placeProp("barrel", 268, 184, false)

	case "bruges_1":
		// Broad brick warehouse under a Mansard clay-tile roof with iron
		// cresting and two plaster dormers, left storage lean-to, right hoist
		// beam with pulley and cargo.
		wx0, wx1, wy := 10, 42, 132
		p.fillWall(wx0, wy, wx1+1, plinthTop, MatBrick, seed+21)
		p.shadeWallPass(wx0, wy, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(26, 140, winOpts("win_attic", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofClay, Seed: seed + 33,
			Shed: &ShedSpec{X0: 6, X1: 48, HighY: 112, LowY: 132, HighLeft: false, Band: 9},
		})

		bx0, bx1, wallTop := 40, 280, 106
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 136)
		p.paintStoneBand(bx0, bx1, 160)
		p.placeWindow(72, 112, winOpts("win_arched", false, false, true))
		p.placeWindow(248, 112, winOpts("win_arched", false, false, true))
		p.placeWindow(72, 148, winOpts("win_timber", true, false, true))
		p.placeWindow(248, 148, winOpts("win_timber", true, false, true))
		p.paintDoorway(door, doorBrick, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofMansard, Material: RoofClay,
			X0: 28, X1: 292, EaveY: wallTop, RidgeY: 54,
			Ridge: RidgeCresting, TrimMat: MatOak, Seed: seed + 13,
			Dormers: []DormerSpec{
				{X: 104, Y: 100, W: 24, WallH: 15, RoofH: 10, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
				{X: 216, Y: 100, W: 24, WallH: 15, RoofH: 10, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
			},
		})
		// Hoist beam.
		p.paintBeamH(236, 278, 64, 4)
		p.kneeBrace(244, 76, 260, 68, 3)
		p.disc(272, 70, 3, MatIron, 2)
		p.disc(272, 70, 1, MatBrass, 3)
		p.vLine(272, 73, 120, MatOak, 2)
		p.set(272, 121, MatIron, 2)
		p.set(271, 122, MatIron, 1)
		p.set(273, 122, MatIron, 1)
		p.hLine(266, 278, 120, MatThatch, 3)
		p.ink(265, 120)
		p.ink(279, 120)
		p.placeProp("crate", 266, 130, false)

		p.placeProp("barrel", 2, 184, false)
		p.placeProp("crate", 14, 184, false)
		p.placeProp("fishcrate", 30, 184, false)
		p.placeProp("sack", 48, 184, false)
		p.placeProp("rope_coil", 62, 184, false)
		p.placeProp("crate", 254, 184, false)
		p.placeProp("barrel", 270, 184, false)
		p.placeProp("sack", 286, 184, false)

	case "eisenberg_0":
		// Mining-port warehouse: rough stone + dark plaster/timber, half-
		// hipped wood-shingle roof with a louver and roof vent, right crane
		// and ore/firewood cargo.
		bx0, bx1, wallTop := 30, 284, 102
		p.fillWall(bx0, 132, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 132, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, 132, bx1-bx0+1, plinthTop-132)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 128, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 132, []int{bx0 + 2, 66, 122, 198, 240, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(78, 108, winOpts("win_timber", false, false, true))
		p.placeWindow(242, 108, winOpts("win_timber", false, false, true))
		p.placeWindow(160, 106, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofHalfHip, Material: RoofShingle,
			X0: 16, X1: 298, EaveY: wallTop, RidgeY: 46,
			Ridge: RidgeFinial, TrimMat: MatOak, Seed: seed + 9,
			Dormers: []DormerSpec{
				{X: 118, Y: 96, W: 26, WallH: 11, RoofH: 9, WallMat: MatOak, Window: windowOpts{Stamp: "vent"}, Barge: MatOak},
			},
		})
		p.paintRoofLouver(226, 92, 12, MatIron, seed+17)
		p.paintCrane(294, 184, 30, 238, seed+21)

		p.placeProp("firewood", 4, 184, false)
		p.placeProp("barrel", 22, 184, false)
		p.placeProp("crate", 36, 184, false)
		p.placeProp("fishcrate", 50, 184, false)
		p.placeProp("sack", 66, 184, false)
		p.placeProp("rope_coil", 258, 184, false)
		p.placeProp("barrel", 274, 184, false)

	case "eisenberg_1":
		// Slate GableSide warehouse with louvered roof dormers, left loading
		// lean-to, right hoist beam and ore-town cargo.
		wx0, wx1, wy := 12, 58, 128
		p.fillWall(wx0, wy, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, wy, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(34, 138, winOpts("win_attic", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofSlate, Seed: seed + 33,
			Shed: &ShedSpec{X0: 8, X1: 66, HighY: 108, LowY: 130, HighLeft: false, Band: 8},
		})

		bx0, bx1, wallTop := 46, 286, 104
		p.fillWall(bx0, 134, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 134, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, 134, bx1-bx0+1, plinthTop-134)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 130, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 134, []int{bx0 + 2, 82, 132, 188, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(84, 110, winOpts("win_timber", false, false, true))
		p.placeWindow(248, 110, winOpts("win_timber", false, false, true))
		p.placeWindow(160, 108, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 32, X1: 300, EaveY: wallTop, RidgeY: 44,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Dormers: []DormerSpec{
				{X: 112, Y: 98, W: 26, WallH: 11, RoofH: 9, WallMat: MatOak, Window: windowOpts{Stamp: "vent"}, Barge: MatOak},
				{X: 218, Y: 98, W: 26, WallH: 11, RoofH: 9, WallMat: MatOak, Window: windowOpts{Stamp: "vent"}, Barge: MatOak},
			},
		})
		// Hoist beam.
		p.paintBeamH(228, 274, 62, 4)
		p.kneeBrace(236, 74, 252, 66, 3)
		p.disc(268, 68, 3, MatIron, 2)
		p.disc(268, 68, 1, MatBrass, 3)
		p.vLine(268, 71, 116, MatOak, 2)
		p.set(268, 117, MatIron, 2)
		p.set(267, 118, MatIron, 1)
		p.set(269, 118, MatIron, 1)
		p.hLine(262, 274, 116, MatThatch, 3)
		p.ink(261, 116)
		p.ink(275, 116)
		p.placeProp("crate", 262, 126, false)

		p.placeProp("barrel", 4, 184, false)
		p.placeProp("crate", 18, 184, false)
		p.placeProp("fishcrate", 32, 184, false)
		p.placeProp("rope_coil", 48, 184, false)
		p.placeProp("sack", 64, 184, false)
		p.placeProp("crate", 264, 184, false)
		p.placeProp("barrel", 278, 184, false)
		p.placeProp("sack", 294, 184, false)

	case "winchester_0":
		// Gothic stone dock warehouse: wide GableSide slate roof with two
		// pointed gothic dormers, corner pinnacles, buttresses, pointed cargo
		// arch and a right-hand dock crane with hanging crate.
		bx0, bx1, wallTop := 34, 286, 98
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 128)
		p.paintStoneBand(bx0, bx1, 156)
		for _, cx := range []int{74, 246} {
			p.placeWindow(cx, 112, winOpts("win_gothic", false, false, true))
			p.placeWindow(cx, 148, winOpts("win_gothic", false, false, true))
		}
		p.placeWindow(160, 110, winOpts("win_round", false, false, true))
		sp := door
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintButtress(28, 108, 184, 10, seed+31)
		p.paintButtress(282, 108, 184, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 20, X1: 300, EaveY: wallTop, RidgeY: 36,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{
				{X: 100, Y: 94, W: 24, WallH: 19, RoofH: 12, WallMat: MatStone, Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim},
				{X: 220, Y: 94, W: 24, WallH: 19, RoofH: 12, WallMat: MatStone, Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim},
			},
		})
		p.paintPinnacle(24, 96, 9, 24)
		p.paintPinnacle(296, 96, 9, 24)
		p.paintCrane(296, 184, 32, 248, seed+21)

		p.placeProp("crate", 10, 184, false)
		p.placeProp("barrel", 24, 184, false)
		p.placeProp("fishcrate", 38, 184, false)
		p.placeProp("rope_coil", 54, 184, false)
		p.placeProp("sack", 70, 184, false)
		p.placeProp("barrel", 270, 184, false)
		p.placeProp("crate", 284, 184, false)

	case "winchester_1":
		// Steep GableFront gothic warehouse with a copper ridge flèche, pointed
		// gothic dormer, corner pinnacles, buttresses and a right dock crane.
		bx0, bx1, wallTop := 54, 270, 104
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 132)
		p.paintStoneBand(bx0, bx1, 158)
		for _, cx := range []int{82, 238} {
			p.placeWindow(cx, 114, winOpts("win_gothic", false, false, true))
			p.placeWindow(cx, 148, winOpts("win_gothic", false, false, true))
		}
		p.placeWindow(160, 110, winOpts("win_round", false, false, true))
		sp := door
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintButtress(48, 112, 184, 10, seed+31)
		p.paintButtress(266, 112, 184, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofSlate,
			X0: 42, X1: 278, EaveY: wallTop, RidgeY: 28,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{{
				X: 160, Y: 100, W: 26, WallH: 20, RoofH: 14, WallMat: MatStone,
				Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim,
			}},
		})
		p.paintCupola(160, 32, 16, 6, RoofCopper, seed+15)
		p.paintPinnacle(46, 102, 8, 20)
		p.paintPinnacle(274, 102, 8, 20)
		p.paintCrane(296, 184, 34, 240, seed+21)

		p.placeProp("crate", 8, 184, false)
		p.placeProp("barrel", 22, 184, false)
		p.placeProp("fishcrate", 36, 184, false)
		p.placeProp("sack", 52, 184, false)
		p.placeProp("rope_coil", 262, 184, false)
		p.placeProp("barrel", 276, 184, false)
	}
}
