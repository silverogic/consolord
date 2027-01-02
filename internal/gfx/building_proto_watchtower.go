package gfx

// Watchtower designs (150x204, ground line y=201, door cx=75).
// Tall narrow stone towers with timber hoardings / battlements / gothic
// crowns, roof grammar per city (pyramid/gable/stepped/mansard, copper
// patina on Winchester), flag, brazier, arrow slits and a clear arched door.

func paintWatchtowerDesign(p *paintBuf, city string, variant int) {
	ground := protoWatchtowerH - 3 // 201
	plinthTop := 193
	door := archSpec{cx: 75, topY: 153, botY: 195, ow: 18, archH: 10}
	_, _, seed := p.ctx.City, p.ctx.Variant, p.seed

	switch city + "_" + itoa(variant) {
	case "alderbury_0":
		// Stone tower with timber hoarding gallery, wood-shingle pyramid roof,
		// streaming pennant, two arrow slits and a gallery attic window.
		p.fillWall(42, 74, 109, plinthTop, MatStone, seed)
		p.shadeWallPass(42, 74, 109, plinthTop, 0.25, 0.4)
		p.paintQuoins(42, 74, 67, plinthTop-74)
		p.paintPlinth(38, 112, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(42, 108, 116)
		p.paintStoneBand(42, 108, 152)
		p.paintArrowSlit(75, 94, 16, true)
		p.paintArrowSlit(75, 130, 16, true)
		p.paintDoorway(door, doorStone, 2)

		p.paintTowerHoarding(36, 114, 62, 80, seed+21)
		p.paintRoof(RoofSpec{
			Shape: RoofPyramid, Material: RoofShingle,
			X0: 34, X1: 116, EaveY: 60, RidgeY: 24,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		p.placeWindow(75, 68, winOpts("win_attic", false, false, true))
		p.paintFlagpole(75, 10, 24, 18, 9, MatCloth, seed+31)

		p.placeProp("barrel", 8, 200, false)
		p.placeProp("crate", 122, 200, false)
		p.placeProp("sack", 136, 200, false)

	case "alderbury_1":
		// Wider stone tower with a right-hand stair turret, battlemented
		// parapet, clay-tile GableSide roof, pennant, arrow slits and shuttered
		// turret window.
		// Right stair turret (behind main shaft).
		p.fillWall(104, 118, 131, plinthTop, MatStone, seed+21)
		p.shadeWallPass(104, 118, 131, plinthTop, 0.3, 0.5)
		p.paintPlinth(104, 130, plinthTop, ground, MatStone, seed+23, false)
		p.paintArrowSlit(117, 134, 14, true)
		p.placeWindow(117, 158, winOpts("win_attic", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofPyramid, Material: RoofClay,
			X0: 100, X1: 134, EaveY: 118, RidgeY: 96,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 41,
		})

		// Main shaft.
		p.fillWall(36, 76, 105, plinthTop, MatStone, seed)
		p.shadeWallPass(36, 76, 105, plinthTop, 0.25, 0.4)
		p.paintQuoins(36, 76, 69, plinthTop-76)
		p.paintPlinth(32, 108, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(36, 104, 112)
		p.paintStoneBand(36, 104, 150)
		p.paintArrowSlit(70, 94, 16, true)
		p.paintArrowSlit(70, 128, 16, true)
		p.paintDoorway(door, doorStone, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofClay,
			X0: 28, X1: 118, EaveY: 74, RidgeY: 40,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		p.paintCrenellations(30, 112, 80, 9, 8, 5, MatStone, seed+21)
		p.paintFlagpole(75, 12, 40, 16, 8, MatCloth, seed+31)

		p.placeProp("barrel", 4, 200, false)
		p.placeProp("sack", 16, 200, false)
		p.placeProp("crate", 134, 200, false)
		p.placeProp("pot", 124, 200, false)

	case "bruges_0":
		// Flemish brick watchtower with a crow-stepped clay-tile gable, stone
		// caps, finial, stone bands, brick-arched door and a cloth banner.
		p.fillWall(40, 78, 111, plinthTop, MatBrick, seed)
		p.shadeWallPass(40, 78, 111, plinthTop, 0.28, 0.42)
		p.paintQuoins(40, 78, 71, plinthTop-78)
		p.paintPlinth(36, 114, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(40, 110, 114)
		p.paintStoneBand(40, 110, 152)
		p.paintArrowSlit(75, 92, 16, true)
		p.paintArrowSlit(75, 128, 16, true)
		p.paintDoorway(door, doorBrick, 2)
		// Hanging Flemish cloth banner right of the slits.
		p.paintBanner(88, 112, 8, 20)

		p.paintRoof(RoofSpec{
			Shape: RoofSteppedGable, Material: RoofClay,
			X0: 32, X1: 118, EaveY: 78, RidgeY: 32,
			Ridge: RidgeFinial, Steps: 6, Parapet: MatBrick,
			TrimMat: MatStoneTrim, Seed: seed + 13,
		})

		p.placeProp("barrel", 4, 200, false)
		p.placeProp("sack", 16, 200, false)
		p.placeProp("crate", 122, 200, false)
		p.placeProp("barrel", 136, 200, false)

	case "bruges_1":
		// Brick watchtower with timber hoarding gallery, Mansard clay-tile roof
		// with iron cresting and a small dormer, streaming pennant.
		p.fillWall(42, 78, 109, plinthTop, MatBrick, seed)
		p.shadeWallPass(42, 78, 109, plinthTop, 0.28, 0.42)
		p.paintQuoins(42, 78, 67, plinthTop-78)
		p.paintPlinth(38, 112, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(42, 108, 116)
		p.paintStoneBand(42, 108, 152)
		p.paintArrowSlit(75, 94, 14, true)
		p.paintArrowSlit(75, 128, 14, true)
		p.paintDoorway(door, doorBrick, 2)

		p.paintTowerHoarding(34, 116, 60, 78, seed+21)
		p.paintRoof(RoofSpec{
			Shape: RoofMansard, Material: RoofClay,
			X0: 32, X1: 118, EaveY: 60, RidgeY: 36,
			Ridge: RidgeCresting, TrimMat: MatOak, Seed: seed + 13,
			Dormers: []DormerSpec{{
				X: 75, Y: 58, W: 16, WallH: 10, RoofH: 7, WallMat: MatPlaster,
				Window: winOpts("win_attic", false, false, true),
			}},
		})
		p.paintFlagpole(75, 12, 36, 16, 8, MatCloth, seed+31)

		p.placeProp("barrel", 4, 200, false)
		p.placeProp("sack", 16, 200, false)
		p.placeProp("crate", 136, 200, false)
		p.placeProp("pot", 122, 200, false)

	case "eisenberg_0":
		// Rough mining-town stone tower with timber hoarding, slate pyramid
		// roof, smoking brazier beacon, pennant and arrow slits.
		p.fillWall(42, 80, 109, plinthTop, MatStone, seed)
		p.shadeWallPass(42, 80, 109, plinthTop, 0.25, 0.42)
		p.paintQuoins(42, 80, 67, plinthTop-80)
		p.paintPlinth(38, 112, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(42, 108, 120)
		p.paintStoneBand(42, 108, 156)
		p.paintArrowSlit(75, 96, 14, true)
		p.paintArrowSlit(75, 132, 14, true)
		p.paintDoorway(door, doorStone, 2)

		p.paintTowerHoarding(34, 116, 62, 80, seed+21)
		p.paintRoof(RoofSpec{
			Shape: RoofPyramid, Material: RoofSlate,
			X0: 32, X1: 118, EaveY: 62, RidgeY: 30,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		// Beacon brazier perched on the gallery corner.
		p.stamp("brazier", 30, 52, false)
		p.placeWindow(75, 68, winOpts("win_attic", false, false, true))
		p.paintFlagpole(75, 12, 30, 16, 8, MatCloth, seed+31)

		p.placeProp("firewood", 4, 200, false)
		p.placeProp("barrel", 24, 200, false)
		p.placeProp("sack", 118, 200, false)
		p.placeProp("crate", 132, 200, false)

	case "eisenberg_1":
		// Stone guard-tower with a timber-framed lookout cabin, slate
		// GableSide roof, iron roof louver, pennant, side ladder and arrow slit.
		p.fillWall(44, 96, 107, plinthTop, MatStone, seed)
		p.shadeWallPass(44, 96, 107, plinthTop, 0.25, 0.42)
		p.paintQuoins(44, 96, 63, plinthTop-96)
		p.paintPlinth(40, 110, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(44, 106, 128)
		p.paintStoneBand(44, 106, 162)
		p.paintArrowSlit(75, 114, 14, true)
		p.paintDoorway(door, doorStone, 2)

		// Lookout cabin.
		p.fillWall(32, 64, 119, 97, MatPlaster, seed+41)
		p.shadeWallPass(32, 64, 119, 97, 0.28, 0.45)
		p.paintTimberFrame(32, 118, 64, 97, []int{34, 62, 88, 114}, nil, 1, seed+41)
		p.placeWindow(64, 70, winOpts("win_timber", false, false, true))
		p.placeWindow(88, 70, winOpts("win_timber", false, false, true))
		p.paintBeamH(30, 120, 96, 4)
		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 26, X1: 124, EaveY: 64, RidgeY: 36,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
		})
		p.paintRoofLouver(75, 58, 12, MatIron, seed+17)
		p.paintFlagpole(75, 10, 36, 16, 8, MatCloth, seed+31)

		// Exterior access ladder on the right flank.
		for _, lx := range []int{108, 113} {
			p.paintBeamV(lx, 100, plinthTop, 2)
		}
		for y := 106; y < plinthTop-4; y += 7 {
			p.hLine(108, 114, y, MatOak, 2)
			p.hLine(108, 114, y+1, MatOak, 1)
			p.ink(107, y)
			p.ink(115, y)
		}

		p.placeProp("firewood", 2, 200, false)
		p.placeProp("barrel", 20, 200, false)
		p.placeProp("crate", 124, 200, false)
		p.placeProp("sack", 138, 200, false)

	case "winchester_0":
		// Gothic stone watchtower with copper-patina pyramid roof, brass cross,
		// corner pinnacles, buttresses, rose and gothic windows, pointed door.
		p.fillWall(42, 74, 109, plinthTop, MatStone, seed)
		p.shadeWallPass(42, 74, 109, plinthTop, 0.25, 0.42)
		p.paintQuoins(42, 74, 67, plinthTop-74)
		p.paintPlinth(38, 112, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(42, 108, 110)
		p.paintStoneBand(42, 108, 148)
		p.placeRoseWindow(75, 86, 6, true)
		p.placeWindow(75, 100, winOpts("win_lancet", false, false, true))
		p.paintDoorway(door, doorStone, 2)
		p.paintButtress(36, 128, 192, 10, seed+31)
		p.paintButtress(104, 128, 192, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofPyramid, Material: RoofCopper,
			X0: 34, X1: 116, EaveY: 68, RidgeY: 26,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
		})
		p.paintPinnacle(40, 74, 9, 26)
		p.paintPinnacle(110, 74, 9, 26)
		p.paintCross(75, 26)

		p.placeProp("barrel", 2, 200, false)
		p.placeProp("pot", 16, 200, false)
		p.placeProp("crate", 122, 200, false)
		p.placeProp("sack", 136, 200, false)

	case "winchester_1":
		// Tall gothic spire watchtower: slender stone shaft, very tall copper
		// patina spire with a lancet lucarne and brass cross, twin corner
		// pinnacles, buttresses, gothic window and pointed portal.
		p.fillWall(46, 104, 105, plinthTop, MatStone, seed)
		p.shadeWallPass(46, 104, 105, plinthTop, 0.25, 0.42)
		p.paintQuoins(46, 104, 59, plinthTop-104)
		p.paintPlinth(42, 108, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(46, 104, 112)
		p.paintStoneBand(46, 104, 146)
		p.placeWindow(75, 116, winOpts("win_gothic", false, false, true))
		p.placeWindow(75, 134, winOpts("win_round", false, false, true))
		sp := door
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintButtress(40, 136, 192, 10, seed+31)
		p.paintButtress(100, 136, 192, 10, seed+33)

		p.paintRoof(RoofSpec{
			Shape: RoofPyramid, Material: RoofCopper,
			X0: 40, X1: 110, EaveY: 104, RidgeY: 26,
			Ridge: RidgeCap, TrimMat: MatStoneTrim, Seed: seed + 9,
		})
		// Lancet lucarne set into the copper spire face.
		p.placeWindow(75, 70, winOpts("win_lancet", false, false, true))
		p.paintPinnacle(48, 102, 8, 24)
		p.paintPinnacle(102, 102, 8, 24)
		p.paintCross(75, 26)

		p.placeProp("barrel", 2, 200, false)
		p.placeProp("pot", 16, 200, false)
		p.placeProp("sack", 118, 200, false)
		p.placeProp("crate", 132, 200, false)
	}
}
