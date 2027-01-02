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
	// SmokePoints are normalized anchors (U,V from top-left) where chimney
	// smoke puffs are emitted; empty for buildings without a chimney.
	SmokePoints []WindowPoint
	// ForgeGlow marks the smithy forge mouth for the flickering fire glow
	// (nil = no forge). SignGlow marks the tavern hanging sign for its
	// night lamp glow (nil = none). W/H carry the glow pane size.
	ForgeGlow *WindowPoint
	SignGlow  *WindowPoint

	// Variants (R1 extension, docs/HOUSE_QUALITY_PLAN.md §4.4/§4.10) lists
	// per-variant anchors for the base Alderbury sprite set. Prototype
	// buildings (cottage/tavern/chapel) carry 2 entries; legacy buildings
	// leave this nil (single variant). City-specific variants are resolved
	// through BuildingMetaForVariant(id, city, variant).
	Variants []VariantMeta
}

// VariantMeta holds the per-variant anchors that differ between curated
// prototype variants while canvas size, footprint and door anchor X stay
// stable (door anchor X is fixed per building ID to preserve door FX/tiles).
type VariantMeta struct {
	DoorAnchorX  float64
	DoorAnchorY  float64
	WindowPoints []WindowPoint
	SmokePoints  []WindowPoint
	ForgeGlow    *WindowPoint
	SignGlow     *WindowPoint
}

// protoMetaKey identifies a prototype sprite design by building, city and
// variant index for the generated metadata table.
type protoMetaKey struct {
	id      string
	city    string
	variant int
}

// BuildingMetaForVariant resolves the metadata for a prototype variant
// (cottage/tavern/chapel x city x variant). Legacy buildings return their
// single BuildingMetaFor entry regardless of city/variant.
func BuildingMetaForVariant(id, city string, variant int) (BuildingMeta, bool) {
	if !isProtoBuilding(id) {
		return BuildingMetaFor(id)
	}
	city = NormalizeProtoCity(city)
	if variant < 0 || variant >= ProtoBuildingVariantCount(id) {
		variant = 0
	}
	if m, ok := protoBuildingMetaTable[protoMetaKey{id: id, city: city, variant: variant}]; ok {
		return m, true
	}
	return BuildingMetaFor(id)
}

// VariantCount returns the number of metadata variants available.
func (m BuildingMeta) VariantCount() int {
	if len(m.Variants) == 0 {
		return 1
	}
	return len(m.Variants)
}

// WindowPoint is a normalized anchor inside a building sprite: U from the
// left edge, V from the TOP edge (both 0..1). W and H are the normalized
// full width/height of the lit pane drawn at night; zero falls back to a
// default pane size in lightWindows.
type WindowPoint struct {
	U, V float64
	W, H float64
}

// buildingMetaTable holds the static metadata for every curated building:
// base (Alderbury v0) anchors plus the per-variant Variants list. It is
// populated from the generated building_proto_meta.go table in init()
// (R2: all 7 building types x 4 cities x 2 variants).
var buildingMetaTable = map[string]BuildingMeta{}

// BuildingMetaFor returns the metadata for a building sprite ID.
func BuildingMetaFor(id string) (BuildingMeta, bool) {
	m, ok := buildingMetaTable[id]
	return m, ok
}
