package gfx

// BuildingMeta is the single source of truth for each HD building sprite:
// where its doorway and windows sit inside the artwork (normalized 0..1
// fractions of sprite width/height, measured from the top-left), which
// door-FX style matches its architecture, and the logical collision
// footprint in map tiles.
//
// Footprint vs. silhouette: FootprintW/FootprintD mirror the invisible
// collision box used by game.isBlockedByBuildingWall — buildings block a
// 5x3 tile area anchored on the trigger tile ('T','A','M','B','>'). The
// sprite silhouette is wider and taller than that box (2.5D facade rising
// north of the trigger tile), so the footprint deliberately covers only
// the front wall band the player can actually reach; it is NOT derived
// from the sprite's alpha outline. All buildings use a 5x3 box, but
// tavern's is shifted off-centre toward its side doorway (anchorX 0.325)
// while the others are symmetric. Keep both sides in sync when
// redrawing sprites: move DoorAnchorX when the painted door moves, and
// revisit isBlockedByBuildingWall only if the *front wall* footprint moves.
type BuildingMeta struct {
	ID           string
	DoorAnchorX  float64 // fraction of sprite width at doorway centre
	DoorAnchorY  float64 // fraction of sprite height at doorway centre
	DoorStyle    DoorStyle
	FootprintW   int // collision footprint width in tiles
	FootprintD   int // collision footprint depth in tiles (rows below trigger)
	WindowPoints []WindowPoint
}

// WindowPoint is a normalized (U from left, V from top) anchor for a lit
// window; lightWindows projects a glow at that spot on night/evening.
type WindowPoint struct {
	U, V float64
}

var buildingMetaTable = map[string]BuildingMeta{
	"tavern": {
		ID: "tavern",
		// P1 redraw (280x208): arched oak doorway centre painted at x=91 -> 91/280 = 0.325;
		// opening centre y=165 -> 165/208 = 0.793.
		DoorAnchorX: 0.325, DoorAnchorY: 0.793, DoorStyle: DoorStyleTavern,
		FootprintW: 5, FootprintD: 3,
		WindowPoints: []WindowPoint{{0.186, 0.409}, {0.636, 0.409}, {0.196, 0.591}, {0.625, 0.591}, {0.643, 0.813}},
	},
	"chapel": {
		ID: "chapel",
		// Pointed portal measured at x=[44..69] of 115px -> centre 0.491.
		DoorAnchorX: 0.491, DoorAnchorY: 0.76, DoorStyle: DoorStyleChapel,
		FootprintW: 5, FootprintD: 3,
		WindowPoints: []WindowPoint{{0.48, 0.53}},
	},
	"cottage": {
		ID: "cottage",
		// P1 redraw (256x176): arched stone doorway centre painted at x=128 -> 0.5;
		// opening centre y=144 -> 144/176 = 0.818.
		DoorAnchorX: 0.5, DoorAnchorY: 0.818, DoorStyle: DoorStyleArch,
		FootprintW: 5, FootprintD: 3,
		WindowPoints: []WindowPoint{{0.258, 0.608}, {0.742, 0.608}, {0.238, 0.784}, {0.760, 0.784}},
	},
	"smithy": {
		ID: "smithy",
		// Forge door sits near centre; opening not cleanly separable from
		// furnace glow, so centre anchor retained.
		DoorAnchorX: 0.5, DoorAnchorY: 0.77, DoorStyle: DoorStyleArch,
		FootprintW: 5, FootprintD: 3,
		WindowPoints: []WindowPoint{{0.68, 0.27}},
	},
	"market": {
		ID: "market",
		// Market hall facade; opening merged with stall shading -> 0.5.
		DoorAnchorX: 0.5, DoorAnchorY: 0.71, DoorStyle: DoorStyleArch,
		FootprintW: 5, FootprintD: 3,
		WindowPoints: []WindowPoint{{0.5, 0.32}},
	},
	"dock_warehouse": {
		ID: "dock_warehouse",
		// Cargo-bay doors centred on the warehouse front.
		DoorAnchorX: 0.5, DoorAnchorY: 0.68, DoorStyle: DoorStyleArch,
		FootprintW: 5, FootprintD: 3,
		WindowPoints: []WindowPoint{{0.5, 0.36}},
	},
	"watchtower": {
		ID: "watchtower",
		// Ground-level doorway measured at x=[30..50] of 82px -> centre 0.488.
		DoorAnchorX: 0.488, DoorAnchorY: 0.81, DoorStyle: DoorStyleArch,
		FootprintW: 5, FootprintD: 3,
		WindowPoints: []WindowPoint{{0.5, 0.36}},
	},
}

// BuildingMetaFor returns the metadata for a building sprite ID.
func BuildingMetaFor(id string) (BuildingMeta, bool) {
	m, ok := buildingMetaTable[id]
	return m, ok
}
