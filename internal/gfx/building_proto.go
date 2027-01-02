package gfx

import (
	"image"
)

// R1 prototype building renderers: curated cottage / tavern / chapel designs
// for 4 cities x 2 variants. Each design composes the mass grammar, roof
// engine and material/stamp atlas through PaintCtx (no global palette state).

const (
	protoCottageW, protoCottageH         = 256, 156
	protoTavernW, protoTavernH           = 280, 188
	protoChapelW, protoChapelH           = 256, 204
	protoSmithyW, protoSmithyH           = 272, 188
	protoMarketW, protoMarketH           = 288, 112
	protoDockW, protoDockH               = 320, 188
	protoWatchtowerW, protoWatchtowerH   = 150, 204
)

// isProtoBuilding reports whether a building ID is rendered by the curated
// PaintCtx pipeline (R1: cottage/tavern/chapel, R2: + smithy/market/
// dock_warehouse/watchtower => all 7 building types).
func isProtoBuilding(id string) bool {
	switch id {
	case "cottage", "tavern", "chapel", "smithy", "market", "dock_warehouse", "watchtower":
		return true
	}
	return false
}

// ProtoBuildingIDs lists the buildings rendered by the curated pipeline
// (all 7 types since R2).
func ProtoBuildingIDs() []string {
	return []string{"cottage", "tavern", "chapel", "smithy", "market", "dock_warehouse", "watchtower"}
}

// ProtoBuildingCities lists the cities with prototype variants (including the
// base Alderbury set).
func ProtoBuildingCities() []string {
	return []string{"alderbury", "bruges", "eisenberg", "winchester"}
}

// NormalizeProtoCity maps empty/unknown city IDs onto the base Alderbury set.
func NormalizeProtoCity(city string) string {
	switch city {
	case "bruges", "eisenberg", "winchester", "alderbury":
		return city
	}
	return "alderbury"
}

func cityIndex(city string) int {
	switch city {
	case "bruges":
		return 1
	case "eisenberg":
		return 2
	case "winchester":
		return 3
	}
	return 0
}

// ProtoBuildingVariantCount returns the number of curated variants rendered
// for an R1 prototype building (2), or 1 for legacy buildings.
func ProtoBuildingVariantCount(id string) int {
	if isProtoBuilding(id) {
		return 2
	}
	return 1
}

func protoSeed(id, city string, variant int) int {
	base := 1100
	switch id {
	case "tavern":
		base = 2300
	case "chapel":
		base = 3700
	case "smithy":
		base = 5100
	case "market":
		base = 6200
	case "dock_warehouse":
		base = 7300
	case "watchtower":
		base = 8400
	}
	return base + variant*137 + cityIndex(city)*53
}

// RenderProtoBuilding renders an R1 prototype sprite and returns its exact
// measured BuildingMeta. ok is false for non-prototype IDs.
func RenderProtoBuilding(id, city string, variant int) (img *image.RGBA, meta BuildingMeta, ok bool) {
	if !isProtoBuilding(id) {
		return nil, BuildingMeta{}, false
	}
	if variant < 0 || variant >= ProtoBuildingVariantCount(id) {
		variant = 0
	}
	city = NormalizeProtoCity(city)
	ctx := NewPaintCtx(city, variant, protoSeed(id, city, variant))
	var w, h int
	var style DoorStyle
	switch id {
	case "cottage":
		w, h, style = protoCottageW, protoCottageH, DoorStyleArch
	case "tavern":
		w, h, style = protoTavernW, protoTavernH, DoorStyleTavern
	case "chapel":
		w, h, style = protoChapelW, protoChapelH, DoorStyleChapel
	case "smithy":
		w, h, style = protoSmithyW, protoSmithyH, DoorStyleTavern
	case "market":
		w, h, style = protoMarketW, protoMarketH, DoorStyleTavern
	case "dock_warehouse":
		w, h, style = protoDockW, protoDockH, DoorStyleArch
	case "watchtower":
		w, h, style = protoWatchtowerW, protoWatchtowerH, DoorStyleArch
	}
	p := newPaintBuf(w, h, ctx)
	switch id {
	case "cottage":
		paintCottageDesign(p, city, variant)
	case "tavern":
		paintTavernDesign(p, city, variant)
	case "chapel":
		paintChapelDesign(p, city, variant)
	case "smithy":
		paintSmithyDesign(p, city, variant)
	case "market":
		paintMarketDesign(p, city, variant)
	case "dock_warehouse":
		paintDockDesign(p, city, variant)
	case "watchtower":
		paintWatchtowerDesign(p, city, variant)
	}
	meta = p.buildMeta(id, string(style))
	return p.finish(), meta, true
}

// protoRoofInfoTable documents the primary roof grammar chosen for each
// curated prototype design (exposed for QA/metrics).
type protoRoofInfoTableEntry struct {
	Shape    string
	Material string
}

var protoRoofInfoTable = map[string]protoRoofInfoTableEntry{
	"cottage/alderbury/0":  {"GableSide", "Thatch"},
	"cottage/alderbury/1":  {"CrossGable", "ClayTile"},
	"cottage/bruges/0":     {"SteppedGable", "ClayTile"},
	"cottage/bruges/1":     {"Mansard", "ClayTile"},
	"cottage/eisenberg/0":  {"GableSide", "Slate"},
	"cottage/eisenberg/1":  {"CrossGable", "Slate"},
	"cottage/winchester/0": {"GableFront", "Slate"},
	"cottage/winchester/1": {"Hip", "Slate"},
	"tavern/alderbury/0":   {"GableSide", "ClayTile"},
	"tavern/alderbury/1":   {"CrossGable", "Thatch"},
	"tavern/bruges/0":      {"SteppedGable", "ClayTile"},
	"tavern/bruges/1":      {"Mansard", "ClayTile"},
	"tavern/eisenberg/0":   {"GableSide", "Slate"},
	"tavern/eisenberg/1":   {"CrossGable", "Slate"},
	"tavern/winchester/0":  {"GableFront", "Slate"},
	"tavern/winchester/1":  {"GableSide", "Slate"},
	"chapel/alderbury/0":   {"GableFront", "ClayTile"},
	"chapel/alderbury/1":   {"GableSide", "ClayTile"},
	"chapel/bruges/0":      {"SteppedGable", "ClayTile"},
	"chapel/bruges/1":      {"GableFront", "ClayTile"},
	"chapel/eisenberg/0":   {"GableSide", "Slate"},
	"chapel/eisenberg/1":   {"GableFront", "Slate"},
	"chapel/winchester/0":  {"GableFront", "Slate"},
	"chapel/winchester/1":  {"GableSide", "Slate"},
	// R2 ported buildings (smithy/market/dock_warehouse/watchtower).
	"smithy/alderbury/0":   {"GableSide", "WoodShingle"},
	"smithy/alderbury/1":   {"CrossGable", "ClayTile"},
	"smithy/bruges/0":      {"SteppedGable", "ClayTile"},
	"smithy/bruges/1":      {"Mansard", "ClayTile"},
	"smithy/eisenberg/0":   {"GableSide", "Slate"},
	"smithy/eisenberg/1":   {"HalfHip", "WoodShingle"},
	"smithy/winchester/0":  {"GableFront", "Slate"},
	"smithy/winchester/1":  {"GableSide", "Slate"},
	"market/alderbury/0":   {"GableSide", "ClayTile"},
	"market/alderbury/1":   {"Hip", "ClayTile"},
	"market/bruges/0":      {"SteppedGable", "ClayTile"},
	"market/bruges/1":      {"Mansard", "ClayTile"},
	"market/eisenberg/0":   {"GableSide", "Slate"},
	"market/eisenberg/1":   {"HalfHip", "WoodShingle"},
	"market/winchester/0":  {"GableFront", "Slate"},
	"market/winchester/1":  {"Hip", "Slate"},
	"dock_warehouse/alderbury/0":  {"GableSide", "WoodShingle"},
	"dock_warehouse/alderbury/1":  {"HalfHip", "WoodShingle"},
	"dock_warehouse/bruges/0":     {"SteppedGable", "ClayTile"},
	"dock_warehouse/bruges/1":     {"Mansard", "ClayTile"},
	"dock_warehouse/eisenberg/0":  {"HalfHip", "WoodShingle"},
	"dock_warehouse/eisenberg/1":  {"GableSide", "Slate"},
	"dock_warehouse/winchester/0": {"GableSide", "Slate"},
	"dock_warehouse/winchester/1": {"GableFront", "Slate"},
	"watchtower/alderbury/0":  {"Pyramid", "WoodShingle"},
	"watchtower/alderbury/1":  {"GableSide", "ClayTile"},
	"watchtower/bruges/0":     {"SteppedGable", "ClayTile"},
	"watchtower/bruges/1":     {"Mansard", "ClayTile"},
	"watchtower/eisenberg/0":  {"Pyramid", "Slate"},
	"watchtower/eisenberg/1":  {"GableSide", "Slate"},
	"watchtower/winchester/0": {"Pyramid", "CopperPatina"},
	"watchtower/winchester/1": {"Pyramid", "CopperPatina"},
}

// ProtoRoofInfo reports the primary roof shape and material of a prototype
// design for QA reports.
func ProtoRoofInfo(id, city string, variant int) (shape, material string, ok bool) {
	e, ok := protoRoofInfoTable[id+"/"+NormalizeProtoCity(city)+"/"+itoa(variant)]
	if !ok {
		return "", "", false
	}
	return e.Shape, e.Material, true
}

func winOpts(stamp string, shutters, planter, record bool) windowOpts {
	return windowOpts{Stamp: stamp, Shutters: shutters, Planter: planter, Record: record}
}

func winSlotAt(cx, topY int, stamp string, shutters, planter, record bool) winSlot {
	return winSlot{X: cx, Y: topY, Opts: winOpts(stamp, shutters, planter, record)}
}

// ===========================================================================
// COTTAGE (256x156, ground line y=153, door cx=128)
// ===========================================================================

func paintCottageDesign(p *paintBuf, city string, variant int) {
	ground := protoCottageH - 3 // 153
	plinthTop := 145
	doorSP := archSpec{cx: 128, topY: 105, botY: 147, ow: 18, archH: 10}
	_, _, seed := p.ctx.City, p.ctx.Variant, p.seed

	switch city + "_" + itoa(variant) {
	case "alderbury_0":
		// Thatch gable-side cottage with right lean-to wing, eyebrow dormer,
		// weather-worn plaster + timber frame, roses and barrels.
		// Right lean-to wing (behind main wall).
		wx0, wx1 := 196, 236
		p.fillWall(wx0, 114, wx1+1, plinthTop, MatPlaster, seed+9)
		p.shadeWallPass(wx0, 114, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+11, false)
		p.placeWindow(216, 128, winOpts("win_attic", false, false, true))
		// light framing on the wing
		p.paintBeamV(wx0, 114, plinthTop, 4)
		p.paintBeamV(wx1-3, 114, plinthTop, 4)
		p.paintBeamH(wx0, wx1+1, 114, 3)

		// Main body: plaster + half-timber (knee braces).
		bx0, bx1, wallTop := 54, 196, 82
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatPlaster, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		posts := []int{bx0 + 2, 92, 156, bx1 - 4}
		p.paintTimberFrame(bx0, bx1, wallTop, plinthTop, posts, []int{112}, 1, seed)
		// windows
		p.placeWindow(75, 121, winOpts("win_timber", true, true, true))
		p.placeWindow(173, 121, winOpts("win_timber", true, true, true))
		p.placeWindow(75, 91, winOpts("win_timber", false, false, true))
		p.placeWindow(173, 91, winOpts("win_timber", false, false, true))
		p.placeWindow(128, 93, winOpts("win_attic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)

		// Main roof: GableSide Thatch with finial, eyebrow dormer, chimney.
		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofThatch,
			X0: 42, X1: 208, EaveY: wallTop, RidgeY: 42,
			Ridge: RidgeFinial, TrimMat: MatOak, Seed: seed + 17,
			Dormers: []DormerSpec{{
				X: 100, Y: 70, W: 16, WallH: 17, RoofH: 9, Kind: DormerEyebrow,
				WallMat: MatPlaster, Window: winOpts("win_attic", false, false, true),
			}},
			Chimneys: []ChimneySpec{{X: 158, TopY: 28, BotY: 68, W: 15, Mat: MatStone, Pots: 1, Smoke: true}},
		})
		// Wing shed roof.
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofThatch, Seed: seed + 31,
			Shed: &ShedSpec{X0: 192, X1: 240, HighY: 104, LowY: 122, HighLeft: true, Band: 9},
		})
		// Props.
		p.placeProp("rosebush", 33, 152, false)
		p.placeProp("firewood", 40, 152, false)
		p.placeProp("barrel", 239, 152, false)
		p.placeProp("pot", 156, 152, false)
		p.paintIvy(52, 104, false)

	case "alderbury_1":
		// Wide stone cottage with a CrossGable ClayTile roof, weathervane,
		// two gabled chimney pots and an oak gabled porch.
		bx0, bx1, wallTop := 40, 216, 96
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+5, false)
		// Stone band and windows.
		p.placeWindow(64, 116, winOpts("win_timber", true, true, true))
		p.placeWindow(192, 116, winOpts("win_timber", true, true, true))
		p.paintDoorway(doorSP, doorStone, 2)

		// Main roof + cross gable + right chimney.
		p.paintRoof(RoofSpec{
			Shape: RoofCrossGable, Material: RoofClay,
			X0: 30, X1: 226, EaveY: wallTop, RidgeY: 54,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 7,
			Cross: &CrossGableSpec{
				X0: 98, X1: 158, ApexY: 26, WallTopY: 58, BaseY: wallTop,
				WallMat: MatPlaster, Window: winOpts("win_arched", false, false, true), Barge: MatOak,
			},
			Chimneys: []ChimneySpec{{X: 58, TopY: 34, BotY: 84, W: 16, Mat: MatStone, Pots: 2, Smoke: true}},
		})
		// Gable porch over the door.
		p.paintPorch(PorchSpec{Kind: PorchGable, X0: 96, X1: 160, PostTopY: 100, ApexY: 82}, seed)
		// Props.
		p.placeProp("haybale", 70, 152, false)
		p.placeProp("planter", 165, 152, false)
		p.placeProp("barrel", 232, 152, false)
		p.placeProp("pot", 240, 152, false)
		p.stamp("fence", 12, 143, false)

	case "bruges_0":
		// Narrow Flemish stepped-gable town house: brick walls, stone trim,
		// hoist beam, clay tiles and a tall finial.
		bx0, bx1, wallTop := 74, 182, 76
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.3, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 76)
		// Hoist beam with pulley & rope at upper right.
		p.paintBeamH(168, 200, 84, 4)
		p.kneeBrace(172, 96, 190, 88, 3)
		for x := 168; x < 200; x += 10 {
			p.paintBeamV(x, 88, 90, 2)
		}
		p.set(188, 88, MatIron, 2)
		p.set(189, 88, MatIron, 3)
		p.set(188, 89, MatIron, 1)
		p.set(188, 90, MatIron, 2)
		p.vLine(188, 91, 104, MatOak, 2)
		p.set(188, 105, MatIron, 2)
		p.set(189, 106, MatIron, 1)
		p.ink(187, 105)
		// Windows.
		p.placeWindow(98, 82, winOpts("win_arched", false, false, true))
		p.placeWindow(158, 82, winOpts("win_arched", false, false, true))
		p.placeWindow(90, 118, winOpts("win_timber", true, true, true))
		p.placeWindow(166, 118, winOpts("win_timber", true, true, true))
		// round attic oculus between the top windows
		p.placeWindow(128, 84, winOpts("win_round", false, false, true))
		p.paintDoorway(doorSP, doorBrick, 2)

		// Stepped-gable clay tile roof.
		p.paintRoof(RoofSpec{
			Shape: RoofSteppedGable, Material: RoofClay,
			X0: 64, X1: 192, EaveY: wallTop, RidgeY: 34,
			Ridge: RidgeFinial, Steps: 6, Parapet: MatBrick,
			TrimMat: MatStoneTrim, Seed: seed + 13,
			Chimneys: []ChimneySpec{{X: 144, TopY: 20, BotY: 60, W: 13, Mat: MatBrick, Pots: 1, Smoke: true}},
		})
		// Props.
		p.placeProp("barrel", 56, 152, false)
		p.placeProp("crate", 188, 152, false)
		p.placeProp("planter", 164, 152, false)
		p.placeProp("pot", 62, 152, false)

	case "bruges_1":
		// Wide low Flemish cottage with a Mansard clay roof, iron cresting,
		// two gable dormers, brick walls and stone quoins.
		bx0, bx1, wallTop := 36, 220, 96
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.placeWindow(68, 116, winOpts("win_timber", true, true, true))
		p.placeWindow(188, 116, winOpts("win_timber", true, true, true))
		p.placeWindow(94, 112, winOpts("win_attic", false, false, true))
		p.placeWindow(162, 112, winOpts("win_attic", false, false, true))
		p.paintDoorway(doorSP, doorBrick, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofMansard, Material: RoofClay,
			X0: 26, X1: 230, EaveY: wallTop, RidgeY: 50,
			Ridge: RidgeCresting, TrimMat: MatOak, Seed: seed + 13,
			Dormers: []DormerSpec{
				{X: 84, Y: 76, W: 22, WallH: 17, RoofH: 13, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
				{X: 172, Y: 76, W: 22, WallH: 17, RoofH: 13, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
			},
			Chimneys: []ChimneySpec{{X: 200, TopY: 30, BotY: 72, W: 14, Mat: MatBrick, Pots: 2, Smoke: true}},
		})
		// Props.
		p.placeProp("barrel", 20, 152, false)
		p.placeProp("crate", 224, 152, false)
		p.placeProp("planter", 48, 152, false)
		p.paintIvy(212, 104, true)

	case "eisenberg_0":
		// Low mining cottage: rough stone base, dark plaster upper over
		// knee braces, slate gable-side roof, big three-pot chimney and a
		// left lean-to shed wing.
		// Left shed wing (behind main wall).
		wx0, wx1 := 42, 76
		p.fillWall(wx0, 122, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, 122, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(58, 134, winOpts("win_attic", false, false, true))

		bx0, bx1, wallTop := 76, 196, 96
		// Lower stone, upper plaster.
		p.fillWall(bx0, 118, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 118, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 114, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 118, []int{bx0 + 2, 98, 150, bx1 - 4}, nil, 1, seed)
		p.placeWindow(90, 120, winOpts("win_timber", true, false, true))
		p.placeWindow(172, 120, winOpts("win_timber", true, false, true))
		p.placeWindow(90, 100, winOpts("win_attic", false, false, true))
		p.placeWindow(172, 100, winOpts("win_attic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 64, X1: 208, EaveY: wallTop, RidgeY: 58,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Chimneys: []ChimneySpec{{X: 152, TopY: 22, BotY: 74, W: 20, Mat: MatStone, Pots: 3, Smoke: true}},
		})
		// Wing shed roof (sloping down to the left).
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofSlate, Seed: seed + 31,
			Shed: &ShedSpec{X0: 38, X1: 78, HighY: 118, LowY: 132, HighLeft: false, Band: 8},
		})
		// Props.
		p.placeProp("firewood", 44, 152, false)
		p.placeProp("barrel", 206, 152, false)
		p.placeProp("pot", 158, 152, false)

	case "eisenberg_1":
		// Narrower stone-and-plaster cottage with a CrossGable slate roof,
		// big two-pot chimney on the left and a right gabled wing.
		// Right wing (behind main wall).
		wx0, wx1, wy := 186, 234, 114
		p.fillWall(wx0, wy, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, wy, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(212, 124, winOpts("win_timber", true, false, true))

		bx0, bx1, wallTop := 44, 188, 92
		p.fillWall(bx0, 124, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 124, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, 124, bx1-bx0+1, plinthTop-124)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 120, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 124, []int{bx0 + 2, 98, 150, bx1 - 4}, nil, 1, seed)
		p.placeWindow(72, 118, winOpts("win_timber", true, true, true))
		p.placeWindow(173, 118, winOpts("win_timber", true, true, true))
		p.placeWindow(72, 98, winOpts("win_attic", false, false, true))
		p.placeWindow(173, 98, winOpts("win_attic", false, false, true))
		p.paintDoorway(doorSP, doorStone, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofCrossGable, Material: RoofSlate,
			X0: 32, X1: 198, EaveY: wallTop, RidgeY: 56,
			Ridge: RidgeFinial, TrimMat: MatOak, Seed: seed + 9,
			Cross: &CrossGableSpec{
				X0: 140, X1: 188, ApexY: 34, WallTopY: 64, BaseY: wallTop,
				WallMat: MatPlaster, Window: winOpts("win_arched", false, false, true), Barge: MatOak,
			},
			Chimneys: []ChimneySpec{{X: 62, TopY: 28, BotY: 72, W: 18, Mat: MatStone, Pots: 2, Smoke: true}},
		})
		// Right wing gable roof.
		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 180, X1: 238, EaveY: wy, RidgeY: 88,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 29,
		})
		// Props.
		p.placeProp("crate", 22, 152, false)
		p.placeProp("barrel", 36, 152, false)
		p.placeProp("planter", 84, 152, false)
		p.placeProp("pot", 158, 152, false)
		p.paintIvy(42, 108, false)

	case "winchester_0":
		// Tall gothic stone cottage: steep GableFront slate roof with stone
		// coping, stone finial, lancet dormer, pointed windows and buttresses.
		bx0, bx1, wallTop := 72, 184, 78
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 104)
		p.placeWindow(92, 112, winOpts("win_gothic", false, false, true))
		p.placeWindow(164, 112, winOpts("win_gothic", false, false, true))
		p.placeWindow(92, 86, winOpts("win_round", false, false, true))
		p.placeWindow(164, 86, winOpts("win_round", false, false, true))
		sp := doorSP
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofSlate,
			X0: 60, X1: 196, EaveY: wallTop, RidgeY: 32,
			Ridge: RidgeFinial, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{{
				X: 128, Y: 74, W: 24, WallH: 21, RoofH: 14, WallMat: MatStone,
				Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim,
			}},
			Chimneys: []ChimneySpec{{X: 106, TopY: 24, BotY: 60, W: 13, Mat: MatStone, Pots: 1, Smoke: true}},
		})
		// Buttresses on both front corners.
		p.paintButtress(64, 98, 152, 10, seed+31)
		p.paintButtress(182, 98, 152, 10, seed+33)
		// Props.
		p.placeProp("barrel", 42, 152, false)
		p.placeProp("crate", 190, 152, false)
		p.placeProp("planter", 84, 152, false)
		p.placeProp("pot", 160, 152, false)

	case "winchester_1":
		// Broad stone cottage with a hipped slate roof, iron weathervane,
		// gothic dormer, tall chimney on the right and a gabled porch.
		bx0, bx1, wallTop := 44, 212, 94
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintStoneBand(bx0, bx1, 114)
		p.placeWindow(72, 118, winOpts("win_gothic", false, false, true))
		p.placeWindow(184, 118, winOpts("win_gothic", false, false, true))
		p.placeWindow(62, 98, winOpts("win_round", false, false, true))
		p.placeWindow(188, 98, winOpts("win_round", false, false, true))
		sp := doorSP
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofHip, Material: RoofSlate,
			X0: 32, X1: 224, EaveY: wallTop, RidgeY: 48,
			Ridge: RidgeWeathervane, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{{
				X: 90, Y: 82, W: 22, WallH: 20, RoofH: 12, WallMat: MatStone,
				Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim,
			}},
			Chimneys: []ChimneySpec{{X: 180, TopY: 22, BotY: 68, W: 14, Mat: MatStone, Pots: 2, Smoke: true}},
		})
		p.paintPorch(PorchSpec{Kind: PorchGable, X0: 94, X1: 162, PostTopY: 102, ApexY: 82}, seed)
		p.paintButtress(36, 112, 152, 10, seed+31)
		p.paintButtress(210, 112, 152, 10, seed+33)
		// Props.
		p.placeProp("planter", 166, 152, false)
		p.placeProp("barrel", 20, 152, false)
		p.placeProp("pot", 164, 150, false)
		p.placeProp("crate", 228, 152, false)
	}
}

// ===========================================================================
// TAVERN (280x188, ground line y=185, door cx=91 = 0.325 anchor)
// ===========================================================================

func paintTavernDesign(p *paintBuf, city string, variant int) {
	ground := protoTavernH - 3 // 185
	plinthTop := 177
	doorSP := archSpec{cx: 91, topY: 134, botY: 179, ow: 18, archH: 11}
	_, _, seed := p.ctx.City, p.ctx.Variant, p.seed

	switch city + "_" + itoa(variant) {
	case "alderbury_0":
		// Alderbury inn: three-storey plaster + oak frame, jettied upper
		// floors, clay GableSide roof with weathervane, two chimneys, a
		// gabled dormer, hanging sign and flower boxes.
		bx0, bx1 := 36, 236 // ground storey
		ux0, ux1 := 30, 242 // jettied upper storeys
		wallTop := 76
		// Ground storey.
		p.fillWall(bx0, 140, bx1+1, plinthTop, MatPlaster, seed)
		p.shadeWallPass(bx0, 140, bx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, true)
		gPosts := []int{37, 63, 116, 136, 184, 218, 232}
		p.paintTimberFrame(bx0, bx1, 140, plinthTop, gPosts, nil, 1, seed)
		p.placeWindow(50, 150, winOpts("win_timber", true, false, true))
		p.placeWindow(152, 150, winOpts("win_timber", false, true, true))
		p.placeWindow(199, 150, winOpts("win_timber", true, false, true))
		p.paintDoorway(doorSP, doorTimber, 2)

		// Upper jettied block.
		p.fillWall(ux0, wallTop, ux1+1, 140, MatPlaster, seed+2)
		p.shadeWallPass(ux0, wallTop, ux1+1, 140, 0.3, 0.5)
		uPosts := []int{31, 66, 100, 134, 168, 202, 238}
		p.paintTimberFrame(ux0, ux1, wallTop, 140, uPosts, []int{104}, 1, seed+2)
		// Jetty corbels and AO on the ground storey.
		p.aoBand(ux0, ux1, 141, 9, 3)
		p.paintBeamH(ux0, ux1+1, 136, 4)
		for x := ux0 + 3; x < ux1-3; x += 18 {
			p.paintBeamV(x, 141, 147, 3)
		}
		// upper windows: second storey
		p.placeWindow(52, 112, winOpts("win_timber", false, false, true))
		p.placeWindow(153, 112, winOpts("win_timber", false, false, true))
		p.placeWindow(187, 112, winOpts("win_timber", false, false, true))
		// top storey
		p.placeWindow(52, 84, winOpts("win_timber", false, false, true))
		p.placeWindow(119, 84, winOpts("win_timber", false, false, true))
		p.placeWindow(153, 84, winOpts("win_timber", false, false, true))
		p.placeWindow(187, 84, winOpts("win_timber", false, false, true))
		// hanging sign right of the door
		p.paintHangingSign(119, 98, 116, true)
		p.paintWallLantern(114, 150)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofClay,
			X0: 24, X1: 248, EaveY: wallTop, RidgeY: 38,
			Ridge: RidgeWeathervane, TrimMat: MatOak, Seed: seed + 11,
			Dormers: []DormerSpec{{
				X: 152, Y: 70, W: 20, WallH: 14, RoofH: 11, WallMat: MatPlaster,
				Window: winOpts("win_attic", false, false, true),
			}},
			Chimneys: []ChimneySpec{
				{X: 62, TopY: 22, BotY: 64, W: 16, Mat: MatStone, Pots: 2, Smoke: true},
				{X: 196, TopY: 30, BotY: 68, W: 15, Mat: MatStone, Pots: 1, Smoke: true},
			},
		})
		// Props.
		p.placeProp("barrel", 18, 184, false)
		p.placeProp("planter", 146, 184, false)
		p.placeProp("crate", 238, 184, false)
		p.placeProp("sack", 226, 184, false)

	case "alderbury_1":
		// Thatched CrossGable inn with a left single-storey lean-to wing,
		// hanging sign, two chimneys and a gabled thatch front.
		// Left wing.
		wx0, wx1 := 20, 58
		p.fillWall(wx0, 124, wx1+1, plinthTop, MatPlaster, seed+21)
		p.shadeWallPass(wx0, 124, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.paintTimberFrame(wx0, wx1, 124, plinthTop, []int{wx0 + 1, wx1 - 4}, nil, 1, seed+21)
		p.placeWindow(42, 148, winOpts("win_timber", false, true, true))

		bx0, bx1, wallTop := 56, 244, 88
		// Lower + upper plaster walls.
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatPlaster, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, true)
		// Upper storey frame (88..132).
		uPosts := []int{57, 100, 143, 186, 229, 240}
		p.paintTimberFrame(bx0, bx1, wallTop, 132, uPosts, nil, 1, seed)
		// Ground storey frame (136..173).
		gPosts := []int{57, 63, 116, 182, 216, 240}
		p.paintTimberFrame(bx0, bx1, 136, plinthTop, gPosts, nil, 1, seed)
		p.paintBeamH(bx0, bx1+1, 132, 4)
		p.aoBand(bx0, bx1, 136, 5, 2)
		// windows
		p.placeWindow(79, 106, winOpts("win_timber", true, false, true))
		p.placeWindow(165, 106, winOpts("win_timber", true, false, true))
		p.placeWindow(207, 106, winOpts("win_timber", true, true, true))
		p.placeWindow(141, 148, winOpts("win_timber", true, true, true))
		p.placeWindow(199, 148, winOpts("win_timber", true, false, true))
		p.paintHangingSign(119, 132, 116, true)
		p.paintDoorway(doorSP, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofCrossGable, Material: RoofThatch,
			X0: 46, X1: 254, EaveY: wallTop, RidgeY: 44,
			Ridge: RidgeFinial, TrimMat: MatOak, Seed: seed + 11,
			Cross: &CrossGableSpec{
				X0: 118, X1: 190, ApexY: 28, WallTopY: 60, BaseY: wallTop,
				WallMat: MatPlaster, Window: winOpts("win_arched", false, false, true), Barge: MatOak,
			},
			Chimneys: []ChimneySpec{
				{X: 84, TopY: 30, BotY: 66, W: 14, Mat: MatStone, Pots: 1, Smoke: true},
				{X: 210, TopY: 28, BotY: 68, W: 16, Mat: MatStone, Pots: 2, Smoke: true},
			},
		})
		// Left wing shed roof (clay tiles, sloping down to the left).
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofClay, Seed: seed + 33,
			Shed: &ShedSpec{X0: 14, X1: 62, HighY: 102, LowY: 126, HighLeft: false, Band: 10},
		})
		// Props.
		p.placeProp("firewood", 26, 184, false)
		p.placeProp("barrel", 4, 184, false)
		p.placeProp("pot", 150, 184, false)
		p.placeProp("crate", 246, 184, false)
		p.placeProp("barrel", 260, 184, false)

	case "bruges_0":
		// Three-storey Flemish brick inn with a crow-stepped ClayTile gable,
		// finial, stone string courses, hoist beam, hanging sign and barrels.
		bx0, bx1, wallTop := 40, 236, 74
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, true)
		p.paintStoneBand(bx0, bx1, 108)
		p.paintStoneBand(bx0, bx1, 144)
		// Hoist beam out of the right roof slope.
		p.paintBeamH(176, 214, 48, 4)
		p.kneeBrace(184, 62, 200, 52, 3)
		// pulley wheel + rope
		p.disc(205, 54, 3, MatIron, 2)
		p.disc(205, 54, 1, MatBrass, 3)
		p.vLine(205, 58, 84, MatOak, 2)
		p.set(205, 85, MatIron, 2)
		p.set(204, 86, MatIron, 1)
		p.set(206, 86, MatIron, 1)
		p.set(205, 87, MatIron, 3)
		// windows: top row arches
		p.placeWindow(64, 82, winOpts("win_arched", false, false, true))
		p.placeWindow(110, 82, winOpts("win_arched", false, false, true))
		p.placeWindow(170, 82, winOpts("win_arched", false, false, true))
		p.placeWindow(212, 82, winOpts("win_arched", false, false, true))
		// second row timber windows with shutters
		p.placeWindow(62, 116, winOpts("win_timber", true, false, true))
		p.placeWindow(120, 116, winOpts("win_timber", true, false, true))
		p.placeWindow(172, 116, winOpts("win_timber", true, false, true))
		p.placeWindow(214, 116, winOpts("win_timber", true, false, true))
		// ground row
		p.placeWindow(53, 151, winOpts("win_timber", false, true, true))
		p.placeWindow(148, 151, winOpts("win_timber", true, false, true))
		p.placeWindow(196, 151, winOpts("win_timber", true, true, true))
		p.paintHangingSign(118, 132, 114, true)
		p.paintDoorway(doorSP, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofSteppedGable, Material: RoofClay,
			X0: 28, X1: 248, EaveY: wallTop, RidgeY: 28,
			Ridge: RidgeFinial, Steps: 7, Parapet: MatBrick,
			TrimMat: MatStoneTrim, Seed: seed + 13,
			Chimneys: []ChimneySpec{{X: 86, TopY: 20, BotY: 60, W: 14, Mat: MatBrick, Pots: 2, Smoke: true}},
		})
		// Props.
		p.placeProp("barrel", 18, 184, false)
		p.placeProp("sack", 28, 184, false)
		p.placeProp("planter", 42, 184, false)
		p.placeProp("pot", 126, 184, false)
		p.placeProp("crate", 242, 184, false)
		p.placeProp("barrel", 258, 184, false)

	case "bruges_1":
		// Wide two-storey brick inn under a Mansard clay roof with iron
		// cresting, three dormers, two chimneys, string courses and a sign.
		bx0, bx1, wallTop := 56, 248, 100
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatBrick, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.28, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, true)
		p.paintStoneBand(bx0, bx1, 136)
		p.placeWindow(84, 114, winOpts("win_timber", true, false, true))
		p.placeWindow(120, 114, winOpts("win_timber", true, false, true))
		p.placeWindow(172, 114, winOpts("win_timber", true, false, true))
		p.placeWindow(216, 114, winOpts("win_timber", true, false, true))
		p.placeWindow(142, 151, winOpts("win_timber", true, true, true))
		p.placeWindow(188, 151, winOpts("win_timber", true, false, true))
		p.placeWindow(232, 151, winOpts("win_timber", true, false, true))
		p.paintHangingSign(118, 132, 114, true)
		p.paintDoorway(doorSP, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofMansard, Material: RoofClay,
			X0: 44, X1: 260, EaveY: wallTop, RidgeY: 48,
			Ridge: RidgeCresting, TrimMat: MatOak, Seed: seed + 13,
			Dormers: []DormerSpec{
				{X: 82, Y: 86, W: 22, WallH: 18, RoofH: 13, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
				{X: 140, Y: 86, W: 22, WallH: 18, RoofH: 13, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
				{X: 198, Y: 86, W: 22, WallH: 18, RoofH: 13, WallMat: MatPlaster, Window: winOpts("win_timber", false, false, true)},
			},
			Chimneys: []ChimneySpec{
				{X: 72, TopY: 22, BotY: 68, W: 15, Mat: MatBrick, Pots: 2, Smoke: true},
				{X: 206, TopY: 26, BotY: 70, W: 14, Mat: MatBrick, Pots: 2, Smoke: true},
			},
		})
		// Props.
		p.placeProp("barrel", 34, 184, false)
		p.placeProp("pot", 122, 184, false)
		p.placeProp("crate", 252, 184, false)
		p.placeProp("barrel", 266, 184, false)
		p.placeProp("planter", 58, 184, false)

	case "eisenberg_0":
		// Mining-town inn: stone ground floor, dark timber-framed upper
		// storey with a jetty, slate GableSide roof, huge three-pot chimney
		// and a right lean-to wing.
		// Right wing.
		wx0, wx1 := 228, 270
		p.fillWall(wx0, 134, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, 134, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(249, 150, winOpts("win_timber", true, false, true))

		bx0, bx1 := 36, 226   // ground storey
		ux0, ux1 := 30, 232   // jettied upper storey
		wallTop := 96
		p.fillWall(bx0, 134, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, 134, bx1+1, plinthTop, 0.28, 0.5)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.placeWindow(52, 150, winOpts("win_timber", false, true, true))
		p.placeWindow(144, 150, winOpts("win_timber", true, true, true))
		p.placeWindow(196, 150, winOpts("win_timber", true, false, true))
		p.paintHangingSign(118, 132, 114, true)
		p.paintDoorway(doorSP, doorTimber, 2)

		p.fillWall(ux0, wallTop, ux1+1, 134, MatPlaster, seed+2)
		p.shadeWallPass(ux0, wallTop, ux1+1, 134, 0.28, 0.48)
		p.paintTimberFrame(ux0, ux1, wallTop, 134, []int{31, 64, 98, 131, 164, 197, 228}, nil, 1, seed+2)
		p.aoBand(ux0, ux1, 135, 8, 3)
		p.paintBeamH(ux0, ux1+1, 130, 4)
		for x := ux0 + 3; x < ux1-3; x += 18 {
			p.paintBeamV(x, 135, 141, 3)
		}
		p.placeWindow(47, 108, winOpts("win_attic", false, false, true))
		p.placeWindow(114, 106, winOpts("win_timber", false, false, true))
		p.placeWindow(181, 106, winOpts("win_timber", false, false, true))
		p.placeWindow(213, 108, winOpts("win_attic", false, false, true))
		p.paintWallLantern(72, 148)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 30, X1: 236, EaveY: wallTop, RidgeY: 52,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Chimneys: []ChimneySpec{{X: 150, TopY: 22, BotY: 76, W: 22, Mat: MatStone, Pots: 3, Smoke: true}},
		})
		p.paintRoof(RoofSpec{
			Shape: RoofShed, Material: RoofSlate, Seed: seed + 31,
			Shed: &ShedSpec{X0: 222, X1: 274, HighY: 116, LowY: 140, HighLeft: true, Band: 8},
		})
		// Props.
		p.placeProp("barrel", 16, 184, false)
		p.placeProp("crate", 22, 182, false)
		p.placeProp("planter", 40, 184, false)
		p.placeProp("firewood", 232, 184, false)
		p.placeProp("barrel", 266, 184, false)

	case "eisenberg_1":
		// Slate CrossGable inn with a left gabled wing, no jetty, two
		// chimneys, shuttered upper windows and a hanging sign.
		// Left wing.
		wx0, wx1, wy := 20, 64, 134
		p.fillWall(wx0, wy, wx1+1, plinthTop, MatStone, seed+21)
		p.shadeWallPass(wx0, wy, wx1+1, plinthTop, 0.3, 0.5)
		p.paintPlinth(wx0, wx1, plinthTop, ground, MatStone, seed+23, false)
		p.placeWindow(42, 150, winOpts("win_timber", true, false, true))

		bx0, bx1, wallTop := 60, 238, 108
		p.fillWall(bx0, 140, bx1+1, plinthTop, MatStone, seed)
		p.fillWall(bx0, wallTop, bx1+1, 140, MatPlaster, seed+2)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, 140, bx1-bx0+1, plinthTop-140)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, false)
		p.paintBeamH(bx0, bx1+1, 136, 4)
		p.paintTimberFrame(bx0, bx1, wallTop, 140, []int{61, 92, 126, 160, 194, 234}, nil, 1, seed)
		p.placeWindow(78, 116, winOpts("win_timber", true, false, true))
		p.placeWindow(111, 116, winOpts("win_timber", true, false, true))
		p.placeWindow(179, 116, winOpts("win_timber", true, false, true))
		p.placeWindow(216, 116, winOpts("win_timber", true, false, true))
		p.placeWindow(146, 150, winOpts("win_timber", true, true, true))
		p.placeWindow(198, 150, winOpts("win_timber", true, true, true))
		p.paintHangingSign(118, 134, 114, true)
		p.paintDoorway(doorSP, doorTimber, 2)

		p.paintRoof(RoofSpec{
			Shape: RoofCrossGable, Material: RoofSlate,
			X0: 48, X1: 250, EaveY: wallTop, RidgeY: 66,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 9,
			Cross: &CrossGableSpec{
				X0: 98, X1: 158, ApexY: 40, WallTopY: 74, BaseY: wallTop,
				WallMat: MatPlaster, Window: winOpts("win_arched", false, false, true), Barge: MatOak,
			},
			Chimneys: []ChimneySpec{
				{X: 84, TopY: 26, BotY: 76, W: 16, Mat: MatStone, Pots: 2, Smoke: true},
				{X: 200, TopY: 30, BotY: 78, W: 14, Mat: MatStone, Pots: 1, Smoke: true},
			},
		})
		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 10, X1: 68, EaveY: wy, RidgeY: 102,
			Ridge: RidgeCap, TrimMat: MatOak, Seed: seed + 31,
		})
		// Props.
		p.placeProp("barrel", 4, 184, false)
		p.placeProp("firewood", 26, 184, false)
		p.placeProp("planter", 220, 184, false)
		p.placeProp("barrel", 244, 184, false)

	case "winchester_0":
		// Tall gothic guild tavern: three stone storeys under a steep
		// GableFront slate roof with stone coping, finial, gothic gable
		// dormer, buttresses, pointed windows and twin chimneys.
		bx0, bx1, wallTop := 44, 244, 88
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, true)
		p.paintStoneBand(bx0, bx1, 112)
		p.paintStoneBand(bx0, bx1, 144)
		// windows
		for _, cx := range []int{54, 108, 180, 216} {
			p.placeWindow(cx, 98, winOpts("win_round", false, false, true))
		}
		for _, cx := range []int{54, 132, 168, 204} {
			p.placeWindow(cx, 116, winOpts("win_gothic", false, false, true))
		}
		for _, cx := range []int{145, 184, 220} {
			p.placeWindow(cx, 150, winOpts("win_gothic", false, false, true))
		}
		sp := doorSP
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintHangingSign(118, 148, 114, true)

		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofSlate,
			X0: 30, X1: 258, EaveY: wallTop, RidgeY: 34,
			Ridge: RidgeFinial, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{{
				X: 144, Y: 80, W: 24, WallH: 21, RoofH: 14, WallMat: MatStone,
				Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim,
			}},
			Chimneys: []ChimneySpec{
				{X: 70, TopY: 22, BotY: 72, W: 15, Mat: MatStone, Pots: 2, Smoke: true},
				{X: 202, TopY: 30, BotY: 78, W: 13, Mat: MatStone, Pots: 1, Smoke: true},
			},
		})
		p.paintButtress(38, 102, 184, 10, seed+31)
		p.paintButtress(242, 102, 184, 10, seed+33)
		// Props.
		p.placeProp("barrel", 16, 184, false)
		p.placeProp("planter", 26, 184, false)
		p.placeProp("pot", 124, 184, false)
		p.placeProp("crate", 254, 184, false)
		p.placeProp("barrel", 266, 184, false)

	case "winchester_1":
		// Broad gothic inn: GableSide slate roof with weathervane and two
		// gothic dormers, stone walls, buttresses and a tall projecting
		// right gabled wing with a rose window and finial.
		bx0, bx1, wallTop := 30, 210, 96
		p.fillWall(bx0, wallTop, bx1+1, plinthTop, MatStone, seed)
		p.shadeWallPass(bx0, wallTop, bx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(bx0, wallTop, bx1-bx0+1, plinthTop-wallTop)
		p.paintPlinth(bx0, bx1, plinthTop, ground, MatStone, seed+3, true)
		p.paintStoneBand(bx0, bx1, 138)
		p.placeWindow(48, 114, winOpts("win_gothic", false, false, true))
		p.placeWindow(142, 114, winOpts("win_gothic", false, false, true))
		p.placeWindow(180, 114, winOpts("win_gothic", false, false, true))
		p.placeWindow(48, 150, winOpts("win_gothic", false, false, true))
		p.placeWindow(142, 150, winOpts("win_gothic", false, false, true))
		p.placeWindow(180, 150, winOpts("win_gothic", false, false, true))
		sp := doorSP
		sp.pointed = true
		p.paintDoorway(sp, doorStone, 2)
		p.paintHangingSign(118, 132, 114, true)

		p.paintRoof(RoofSpec{
			Shape: RoofGableSide, Material: RoofSlate,
			X0: 18, X1: 216, EaveY: wallTop, RidgeY: 54,
			Ridge: RidgeWeathervane, TrimMat: MatStoneTrim, Seed: seed + 9,
			Dormers: []DormerSpec{
				{X: 76, Y: 88, W: 22, WallH: 20, RoofH: 12, WallMat: MatStone, Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim},
				{X: 166, Y: 88, W: 22, WallH: 20, RoofH: 12, WallMat: MatStone, Window: winOpts("win_gothic", false, false, true), Barge: MatStoneTrim},
			},
			Chimneys: []ChimneySpec{{X: 52, TopY: 24, BotY: 74, W: 16, Mat: MatStone, Pots: 2, Smoke: true}},
		})
		p.paintButtress(24, 110, 184, 10, seed+31)

		// Projecting right gable wing (drawn last, in front of main roof).
		wx0, wx1, wwallTop, wGroundY := 194, 272, 82, 185
		p.fillWall(wx0, wwallTop, wx1+1, plinthTop, MatStone, seed+41)
		p.shadeWallPass(wx0, wwallTop, wx1+1, plinthTop, 0.25, 0.45)
		p.paintQuoins(wx0, wwallTop, wx1-wx0+1, plinthTop-wwallTop)
		p.paintPlinth(wx0, wx1, plinthTop, wGroundY, MatStone, seed+43, false)
		p.paintStoneBand(wx0, wx1, 136)
		p.placeWindow(212, 96, winOpts("win_gothic", false, false, true))
		p.placeWindow(254, 96, winOpts("win_gothic", false, false, true))
		p.placeWindow(212, 146, winOpts("win_gothic", false, false, true))
		p.placeWindow(254, 146, winOpts("win_gothic", false, false, true))
		p.paintRoof(RoofSpec{
			Shape: RoofGableFront, Material: RoofSlate,
			X0: 188, X1: 278, EaveY: wwallTop, RidgeY: 34,
			Ridge: RidgeFinial, TrimMat: MatStoneTrim, Seed: seed + 47,
			Chimneys: []ChimneySpec{{X: 240, TopY: 30, BotY: 70, W: 14, Mat: MatStone, Pots: 1, Smoke: true}},
		})
		// Rose window set in the wing gable face.
		p.placeRoseWindow(233, 62, 9, true)

		// Props.
		p.placeProp("barrel", 6, 184, false)
		p.placeProp("planter", 22, 184, false)
		p.placeProp("planter", 238, 184, false)
		p.placeProp("sack", 258, 184, false)
	}
}

// paintPorch draws an open gabled or shed entry porch: two oak posts with
// knee braces, a small roof (using the roof material of the house) and AO.
func (p *paintBuf) paintPorch(s PorchSpec, seed int) {
	if s.Kind == PorchNone || s.X1 <= s.X0 {
		return
	}
	postW := 4
	// Posts stand in front of the facade.
	p.paintBeamV(s.X0, s.PostTopY, 152, postW)
	p.paintBeamV(s.X1-postW+1, s.PostTopY, 152, postW)
	// knee braces
	p.kneeBrace(s.X0+postW-1, s.PostTopY+12, s.X0+12, s.PostTopY+1, 3)
	p.kneeBrace(s.X1-postW, s.PostTopY+12, s.X1-12, s.PostTopY+1, 3)
	// base plinths under posts
	p.fillRect(s.X0-1, 149, postW+2, 4, MatStoneTrim, 2)
	p.hLine(s.X0-1, s.X0+postW, 149, MatStoneTrim, 3)
	p.fillRect(s.X1-postW, 149, postW+2, 4, MatStoneTrim, 2)
	p.hLine(s.X1-postW, s.X1+1, 149, MatStoneTrim, 3)
	// Porch roof (Clay/Thatch selected by caller? default Clay).
	style := s.roofStyle()
	ex0, ex1 := s.X0-4, s.X1+4
	var rows []rowSpan
	if s.Kind == PorchShed {
		// lean-to strip from WallAttY down to PostTopY
		rows = trapezoidRows(ex0, ex1, ex0, ex1, s.WallAttY, s.PostTopY)
	} else {
		cx := (ex0 + ex1) / 2
		rows = triangleRows(cx, (ex1-ex0)/2, s.ApexY, s.PostTopY)
	}
	base := func(x, y int) float64 {
		top := s.PostTopY
		if s.Kind == PorchGable {
			top = s.ApexY
		} else {
			top = s.WallAttY
		}
		ty := float64(y-top) / float64(maxInt(1, s.PostTopY-top))
		tx := float64(x-ex0) / float64(maxInt(1, ex1-ex0))
		return 3.15 - 0.9*ty - 0.4*tx
	}
	p.roofRows(rows, style, seed+21, minInt(s.ApexY, s.WallAttY), base)
	// eave shadow strip
	for x := ex0; x <= ex1; x++ {
		p.set(x, s.PostTopY+1, MatOak, 2)
		p.set(x, s.PostTopY+2, MatOak, 0)
	}
	// bargeboards for gable porch
	if s.Kind == PorchGable {
		cx := (ex0 + ex1) / 2
		p.paintVergeBoard(cx, s.ApexY, ex0, s.PostTopY, 3, MatOak)
		p.paintVergeBoard(cx, s.ApexY, ex1, s.PostTopY, 3, MatOak)
		p.fillRect(cx-2, s.ApexY-2, 5, 3, MatOak, 2)
		p.hLine(cx-2, cx+2, s.ApexY-2, MatOak, 3)
		p.ink(cx-3, s.ApexY-2)
		p.ink(cx+3, s.ApexY-2)
		p.ink(cx-3, s.ApexY)
		p.ink(cx+3, s.ApexY)
	}
	// AO cast onto facade/wall under the porch roof.
	for x := ex0 + 2; x <= ex1-2; x++ {
		for d := 3; d < 7; d++ {
			p.darkenDither(x, s.PostTopY+d, 0.55*(1-float64(d-3)/5))
		}
	}
}

// roofStyle lets the porch pick a matching roof material. The prototype
// porches are timber + clay tile (Alderbury) unless overridden.
func (s PorchSpec) roofStyle() RoofMaterial {
	return RoofClay
}

// itoa is a tiny positive-int formatter used for design switch keys.
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	if v < 0 {
		return "-" + itoa(-v)
	}
	var buf [8]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
