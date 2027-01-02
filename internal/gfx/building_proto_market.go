package gfx

// Market hall designs (288x112, ground line y=109, door cx=144).
// Low, wide arcaded market halls with striped stall awnings, counters and
// produce/fish props; roof grammar + city signatures vary across 8 designs.

func paintMarketDesign(p *paintBuf, city string, variant int) {
	ground := protoMarketH - 3 // 109
	plinthTop := 101
	door := archSpec{cx: 144, topY: 61, botY: 103, ow: 19, archH: 10}
	_, _, seed := p.ctx.City, p.ctx.Variant, p.seed

	switch city + "_" + itoa(variant) {
	case "alderbury_0":
		// Timber-framed stone market hall under a clay-tile GableSide roof
		// with eyebrow dormer, round upper windows and two striped produce
		// stalls flanking the timber doorway.
		bx0, bx1, wallTop := 28, 260, 52
		p.fillWall(bx0, 82, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 82, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 80, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 82, []int{bx0 + 2, 64, 104, 120, 168, 184, 224, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(84, 64, winOpts("win_round", false, false, true))
		p.placeWindow(204, 64, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofClay,
			X0: 16, X1: 272, EaveY: wallTop, RidgeY: 16,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Dormers: []DormerSpec{{
				X: 144, Y: 50, W: 18, WallH: 11, RoofH: 7, Kind: DormerEyebrow,
				WallMat: MatPlaster, Window: winOpts("win_attic", false, false, true),
			}},
		})

		// Left produce stall.
		p.paintAwning(30, 108, 74, 8, 105, MatCloth, MatPlaster, seed+11)
		p.paintStallCounter(32, 106, 97, 104, seed+12)
		p.placeProp("produce", 38, 95, false)
		p.placeProp("pot", 56, 95, false)
		p.placeProp("sack", 70, 95, false)
		p.placeProp("produce", 84, 95, false)
		// Right stall.
		p.paintAwning(180, 258, 74, 8, 105, MatPlaster, MatCloth, seed+21)
		p.paintStallCounter(182, 256, 97, 104, seed+22)
		p.placeProp("produce", 190, 95, false)
		p.placeProp("barrel", 208, 95, false)
		p.placeProp("sack", 226, 95, false)
		p.placeProp("pot", 240, 95, false)
		// Ground clutter at the far ends.
		p.placeProp("barrel", 8, 108, false)
		p.placeProp("crate", 266, 108, false)

	case "alderbury_1":
		// Low clay-tile Hip roof over a stucco stone hall, with a short
		// timber ridge cupola/belfry, left lean-to shed wing and wide stalls.
		// Left shed wing.
		p.fillWall(14, 72, 51, plinthTop, MatStone, seed+21)
		p.shadeWallPass(14, 72, 51, plinthTop, 0.3, 0.5)
		p.paintPlinth(14, 50, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(32, 80, winOpts("win_attic", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofClay, Seed: seed + 33,
			Shed: &ShedSpec{X0: 8, X1: 54, HighY: 60, LowY: 74, HighLeft: false, Band: 8},
		})

		bx0, bx1, wallTop := 44, 244, 54
		p.fillWall(bx0, 82, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 82, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 80, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 82, []int{bx0 + 2, 80, 116, 176, 208, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(84, 64, winOpts("win_round", false, false, true))
		p.placeWindow(204, 64, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofHip, Material: RoofClay,
			X0: 30, X1: 256, EaveY: wallTop, RidgeY: 27,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		p.paintCupola(144, 28, 16, 6, RoofClay, seed+15)

		p.paintAwning(48, 108, 74, 8, 105, MatCloth, MatPlaster, seed+11)
		p.paintStallCounter(50, 106, 97, 104, seed+12)
		p.placeProp("produce", 56, 95, false)
		p.placeProp("barrel", 74, 95, false)
		p.placeProp("sack", 90, 95, false)
		p.paintAwning(180, 240, 74, 8, 105, MatCloth, MatPlaster, seed+21)
		p.paintStallCounter(182, 238, 97, 104, seed+22)
		p.placeProp("pot", 188, 95, false)
		p.placeProp("produce", 202, 95, false)
		p.placeProp("crate", 220, 95, false)
		p.placeProp("produce", 6, 108, false)
		p.placeProp("barrel", 238, 108, false)
		p.placeProp("sack", 252, 108, false)

	case "bruges_0":
		// Flemish brick market hall with a crow-stepped clay-tile gable,
		// stone caps, hoist beam, round attic windows and two cloth stalls.
		bx0, bx1, wallTop := 34, 254, 52
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 82)
		p.placeWindow(86, 64, winOpts("win_round", false, false, true))
		p.placeWindow(202, 64, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorBrick, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofSteppedGable, Material: RoofClay,
			X0: 22, X1: 266, EaveY: wallTop, RidgeY: 27,
			Ridge: RidgeFinial, Steps: 6, Parapet: MatBrick,
			TrimMat: MatStoneTrim, Seed: seed + 13,
		})
		// Hoist beam with pulley on the right roof slope (in front of roof).
		p.paintBeamH(228, 272, 48, 4)
		p.kneeBrace(238, 60, 252, 52, 3)
		p.disc(264, 54, 3, MatIron, 2)
		p.disc(264, 54, 1, MatBrass, 3)
		p.vLine(264, 57, 86, MatOak, 2)
		p.set(264, 87, MatIron, 2)
		p.set(263, 88, MatIron, 1)
		p.set(265, 88, MatIron, 1)
		p.hLine(260, 268, 90, MatOak, 2)
		p.ink(259, 90)
		p.ink(269, 90)
		p.ink(264, 92)

		p.paintAwning(36, 108, 74, 8, 105, MatCloth, MatPlaster, seed+11)
		p.paintStallCounter(38, 106, 97, 104, seed+12)
		p.placeProp("fishcrate", 44, 95, false)
		p.placeProp("produce", 62, 95, false)
		p.placeProp("sack", 80, 95, false)
		p.placeProp("barrel", 92, 95, false)
		p.paintAwning(180, 252, 74, 8, 105, MatCloth, MatPlaster, seed+21)
		p.paintStallCounter(182, 250, 97, 104, seed+22)
		p.placeProp("barrel", 188, 95, false)
		p.placeProp("fishcrate", 206, 95, false)
		p.placeProp("produce", 226, 95, false)
		p.placeProp("pot", 242, 95, false)
		p.placeProp("barrel", 8, 108, false)
		p.placeProp("sack", 266, 108, false)

	case "bruges_1":
		// Wide brick market hall under a Mansard clay-tile roof with iron
		// cresting, two plaster dormers, string courses and twin stalls.
		bx0, bx1, wallTop := 38, 250, 54
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 84)
		p.placeWindow(88, 64, winOpts("win_round", false, false, true))
		p.placeWindow(200, 64, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorBrick, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofMansard, Material: RoofClay,
			X0: 26, X1: 262, EaveY: wallTop, RidgeY: 26,
			Ridge: RidgeCresting, TrimMat: MatOak, Seed: seed + 13,
			Dormers: []DormerSpec{
				{X: 96, Y: 51, W: 20, WallH: 14, RoofH: 9, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
				{X: 192, Y: 51, W: 20, WallH: 14, RoofH: 9, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
			},
		})

		p.paintAwning(42, 108, 74, 8, 105, MatCloth, MatPlaster, seed+11)
		p.paintStallCounter(44, 106, 97, 104, seed+12)
		p.placeProp("barrel", 50, 95, false)
		p.placeProp("produce", 66, 95, false)
		p.placeProp("fishcrate", 86, 95, false)
		p.placeProp("sack", 98, 95, false)
		p.paintAwning(182, 246, 74, 8, 105, MatCloth, MatPlaster, seed+21)
		p.paintStallCounter(184, 244, 97, 104, seed+22)
		p.placeProp("pot", 190, 95, false)
		p.placeProp("produce", 206, 95, false)
		p.placeProp("sack", 224, 95, false)
		p.placeProp("crate", 236, 95, false)
		p.placeProp("produce", 10, 108, false)
		p.placeProp("barrel", 258, 108, false)

	case "eisenberg_0":
		// Mining-town market hall: dark stone + timber, steep slate GableSide
		// roof with roof louvres, round attic windows and dark cloth stalls.
		bx0, bx1, wallTop := 30, 258, 50
		p.fillWall(bx0, 82, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 82, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, 82, bx1-bx0+1, plinthTop-82)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 80, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 82, []int{bx0 + 2, 72, 112, 176, 216, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(86, 64, winOpts("win_round", false, false, true))
		p.placeWindow(202, 64, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 18, X1: 270, EaveY: wallTop, RidgeY: 20,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		p.paintRoofLouver(92, 42, 12, MatIron, seed+17)
		p.paintRoofLouver(206, 44, 12, MatIron, seed+19)

		p.paintAwning(36, 108, 74, 8, 105, MatCloth, MatPlaster, seed+11)
		p.paintStallCounter(38, 106, 97, 104, seed+12)
		p.placeProp("produce", 44, 95, false)
		p.placeProp("firewood", 58, 95, false)
		p.placeProp("sack", 80, 95, false)
		p.placeProp("barrel", 94, 95, false)
		p.paintAwning(180, 252, 74, 8, 105, MatPlaster, MatCloth, seed+21)
		p.paintStallCounter(182, 250, 97, 104, seed+22)
		p.placeProp("crate", 188, 95, false)
		p.placeProp("produce", 206, 95, false)
		p.placeProp("barrel", 226, 95, false)
		p.placeProp("pot", 240, 95, false)
		p.placeProp("firewood", 4, 108, false)
		p.placeProp("barrel", 264, 108, false)

	case "eisenberg_1":
		// Mining market hall with a HalfHip wood-shingle roof, twin roof
		// louvres, left lean-to shed wing and darker produce stalls.
		p.fillWall(12, 74, 47, plinthTop, MatStone, seed+21)
		p.shadeWallPass(12, 74, 47, plinthTop, 0.3, 0.5)
		p.paintPlinth(12, 46, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(29, 82, winOpts("win_attic", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofShingle, Seed: seed + 33,
			Shed: &ShedSpec{X0: 6, X1: 50, HighY: 62, LowY: 76, HighLeft: false, Band: 8},
		})

		bx0, bx1, wallTop := 40, 250, 52
		p.fillWall(bx0, 84, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 84, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, 84, bx1-bx0+1, plinthTop-84)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 82, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 84, []int{bx0 + 2, 78, 116, 176, 212, bx1 - 4}, nil, 1, seed+2)
		p.placeWindow(92, 64, winOpts("win_round", false, false, true))
		p.placeWindow(196, 64, winOpts("win_round", false, false, true))
		p.paintDoorway(door, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofHalfHip, Material: RoofShingle,
			X0: 26, X1: 262, EaveY: wallTop, RidgeY: 22,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		p.paintRoofLouver(120, 42, 12, MatIron, seed+17)
		p.paintRoofLouver(168, 42, 12, MatIron, seed+19)

		p.paintAwning(52, 110, 74, 8, 105, MatCloth, MatThatch, seed+11)
		p.paintStallCounter(54, 108, 97, 104, seed+12)
		p.placeProp("produce", 60, 95, false)
		p.placeProp("barrel", 78, 95, false)
		p.placeProp("sack", 94, 95, false)
		p.paintAwning(178, 238, 74, 8, 105, MatThatch, MatCloth, seed+21)
		p.paintStallCounter(180, 236, 97, 104, seed+22)
		p.placeProp("crate", 186, 95, false)
		p.placeProp("produce", 204, 95, false)
		p.placeProp("pot", 222, 95, false)
		p.placeProp("barrel", 4, 108, false)
		p.placeProp("firewood", 18, 108, false)
		p.placeProp("sack", 244, 108, false)

	case "winchester_0":
		// Gothic market hall: steep GableFront slate roof with stone coping,
		// pointed gothic dormer and corner pinnacles, pointed portal,
		// buttresses and twin produce stalls.
		bx0, bx1, wallTop := 56, 232, 52
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 84)
		p.placeWindow(88, 64, winOpts("win_round", false, false, true))
		p.placeWindow(200, 64, winOpts("win_round", false, false, true))
		sp := door
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintButtress(48, 62, 106, 9, seed+31)
		p.paintButtress(226, 62, 106, 9, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofSlate,
			X0: 42, X1: 246, EaveY: wallTop, RidgeY: 16,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{{
				X: 144, Y: 50, W: 22, WallH: 18, RoofH: 12, WallMat: MatStone,
				Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim,
			}},
		})
		p.paintPinnacle(46, 50, 8, 20)
		p.paintPinnacle(242, 50, 8, 20)

		p.paintAwning(58, 116, 74, 8, 105, MatCloth, MatPlaster, seed+11)
		p.paintStallCounter(60, 114, 97, 104, seed+12)
		p.placeProp("produce", 66, 95, false)
		p.placeProp("sack", 82, 95, false)
		p.placeProp("pot", 98, 95, false)
		p.paintAwning(172, 230, 74, 8, 105, MatPlaster, MatCloth, seed+21)
		p.paintStallCounter(174, 228, 97, 104, seed+22)
		p.placeProp("produce", 180, 95, false)
		p.placeProp("barrel", 198, 95, false)
		p.placeProp("sack", 214, 95, false)
		p.placeProp("barrel", 14, 108, false)
		p.placeProp("crate", 256, 108, false)

	case "winchester_1":
		// Broad gothic market hall with a hipped slate roof, twin pointed
		// gothic dormers, a copper ridge flèche, buttresses and stalls.
		bx0, bx1, wallTop := 34, 254, 54
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 86)
		p.placeWindow(86, 64, winOpts("win_round", false, false, true))
		p.placeWindow(202, 64, winOpts("win_round", false, false, true))
		sp := door
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintButtress(28, 64, 108, 10, seed+31)
		p.paintButtress(246, 64, 108, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofHip, Material: RoofSlate,
			X0: 20, X1: 268, EaveY: wallTop, RidgeY: 26,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{
				{X: 88, Y: 52, W: 20, WallH: 18, RoofH: 8, WallMat: MatStone, Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim},
				{X: 200, Y: 52, W: 20, WallH: 18, RoofH: 8, WallMat: MatStone, Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim},
			},
		})
		p.paintCupola(144, 26, 16, 6, RoofCopper, seed+15)

		p.paintAwning(38, 108, 74, 8, 105, MatCloth, MatPlaster, seed+11)
		p.paintStallCounter(40, 106, 97, 104, seed+12)
		p.placeProp("produce", 46, 95, false)
		p.placeProp("barrel", 64, 95, false)
		p.placeProp("sack", 80, 95, false)
		p.placeProp("produce", 94, 95, false)
		p.paintAwning(180, 250, 74, 8, 105, MatCloth, MatPlaster, seed+21)
		p.paintStallCounter(182, 248, 97, 104, seed+22)
		p.placeProp("pot", 188, 95, false)
		p.placeProp("produce", 204, 95, false)
		p.placeProp("barrel", 222, 95, false)
		p.placeProp("sack", 238, 95, false)
		p.placeProp("barrel", 8, 108, false)
		p.placeProp("planter", 262, 108, false)
	}
}
