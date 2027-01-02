package data

// GearTokenDef is the canonical color definition for a gear material token.
// Each token carries a 3-stop character ramp (shadow, mid, highlight); the
// canonical outline is always ui.ColSpriteInk. Specular/Deep are optional
// extra stops used by higher-fidelity material passes (P1+).
type GearTokenDef struct {
	Name     string
	Kind     string // cloth | leather | iron | steel | chain | brass | ivory | wood | city
	Ramp     [3]uint32
	Specular uint32
	Deep     uint32
}

// gearTokenDefs is the ordered single table of all gear palette tokens. The
// initial values are byte-for-byte the legacy raw hex ramps from the existing
// recipes so token migration is visually neutral.
var gearTokenDefs = []GearTokenDef{
	// --- Cloth -------------------------------------------------------------
	{Name: "cloth_linen_beige", Kind: "cloth", Ramp: [3]uint32{0x8A745C, 0xC2A980, 0xEAD7B2}},
	{Name: "cloth_linen_beige_dark", Kind: "cloth", Ramp: [3]uint32{0x7E6A54, 0xB8A17B, 0xDECBA5}},
	{Name: "cloth_linen", Kind: "cloth", Ramp: [3]uint32{0x8A745C, 0xC2A980, 0xEAD7B2}},
	{Name: "cloth_ivory", Kind: "ivory", Ramp: [3]uint32{0xB7B1A4, 0xE6E1D6, 0xFAF7F0}},
	{Name: "ivory", Kind: "ivory", Ramp: [3]uint32{0xB7B1A4, 0xE6E1D6, 0xFAF7F0}},
	{Name: "cloth_bone", Kind: "cloth", Ramp: [3]uint32{0x8F877A, 0xC7BFB0, 0xEDE6D8}},
	{Name: "cloth_cream", Kind: "cloth", Ramp: [3]uint32{0xC9C0AE, 0xF1E9D6, 0xFFFDF5}},
	{Name: "cloth_crimson", Kind: "cloth", Ramp: [3]uint32{0x5A1C22, 0x9B2D30, 0xD14E4A}},
	{Name: "cloth_merchant", Kind: "cloth", Ramp: [3]uint32{0x5C2228, 0x94363C, 0xC45958}},
	{Name: "cloth_forest", Kind: "cloth", Ramp: [3]uint32{0x234227, 0x3E6E3C, 0x6BA05B}},
	{Name: "cloth_green", Kind: "cloth", Ramp: [3]uint32{0x1D3822, 0x325E35, 0x578A52}},
	{Name: "cloth_earth", Kind: "cloth", Ramp: [3]uint32{0x382820, 0x5E4434, 0x8A684E}},
	{Name: "cloth_brown", Kind: "cloth", Ramp: [3]uint32{0x4A2B26, 0x7A473C, 0xAC6E5C}},
	{Name: "cloth_charcoal", Kind: "cloth", Ramp: [3]uint32{0x2F2932, 0x504754, 0x7A7080}},
	{Name: "cloth_taupe", Kind: "cloth", Ramp: [3]uint32{0x3E2E26, 0x6B5242, 0x9C7C62}},
	{Name: "cloth_miller", Kind: "cloth", Ramp: [3]uint32{0x6E604B, 0xA89578, 0xD9C7A8}},
	{Name: "cloth_wool", Kind: "cloth", Ramp: [3]uint32{0x5A534A, 0x8A8172, 0xBCB29E}},
	{Name: "cloth_mage", Kind: "cloth", Ramp: [3]uint32{0x202D56, 0x354F8C, 0x5D82C4}},
	{Name: "cloth_mage_glove", Kind: "cloth", Ramp: [3]uint32{0x202D56, 0x3E5CA0, 0x6F94D4}},
	{Name: "cloth_mage_boot", Kind: "cloth", Ramp: [3]uint32{0x26243A, 0x444066, 0x6F6B99}},
	{Name: "cloth_blue", Kind: "cloth", Ramp: [3]uint32{0x18254A, 0x2B4482, 0x4C70B8}},
	{Name: "cloth_royal_blue", Kind: "cloth", Ramp: [3]uint32{0x1F3560, 0x355C96, 0x5E88C4}},
	{Name: "cloth_arcane", Kind: "cloth", Ramp: [3]uint32{0x1A2140, 0x2A386B, 0x4761A3}},
	{Name: "cloth_captain", Kind: "cloth", Ramp: [3]uint32{0x22334A, 0x3A557A, 0x6283AD}},

	// --- Leather -----------------------------------------------------------
	{Name: "leather", Kind: "leather", Ramp: [3]uint32{0x512D29, 0x8E5132, 0xC9824D}},
	{Name: "leather_dark", Kind: "leather", Ramp: [3]uint32{0x3B261C, 0x65412E, 0x946444}},
	{Name: "leather_overalls", Kind: "leather", Ramp: [3]uint32{0x3A2A1E, 0x5C4028, 0x9A7340}},
	{Name: "leather_deep", Kind: "leather", Ramp: [3]uint32{0x2A1912, 0x452A1C, 0x6B4630}},
	{Name: "leather_boot", Kind: "leather", Ramp: [3]uint32{0x512D29, 0x915339, 0xCD8050}},
	{Name: "leather_glove", Kind: "leather", Ramp: [3]uint32{0x583327, 0x9D5B32, 0xE29950}},
	{Name: "leather_brown", Kind: "leather", Ramp: [3]uint32{0x452A22, 0x784835, 0xAD7050}},
	{Name: "leather_pack", Kind: "leather", Ramp: [3]uint32{0x512D29, 0x8C5234, 0xC4814E}},
	{Name: "leather_smith", Kind: "leather", Ramp: [3]uint32{0x44322A, 0x6E5042, 0x9C7560}},
	{Name: "leather_commoner", Kind: "leather", Ramp: [3]uint32{0x3A251B, 0x5E3D28, 0x8C5C3C}},

	// --- Metals & Hard Materials ------------------------------------------
	{Name: "steel_plate", Kind: "steel", Ramp: [3]uint32{0x3C394E, 0x6F7694, 0xC6D2E2}, Specular: 0xF2F7FF},
	{Name: "steel", Kind: "steel", Ramp: [3]uint32{0x3C394E, 0x6F7694, 0xC6D2E2}, Specular: 0xF2F7FF},
	{Name: "steel_plate_dark", Kind: "steel", Ramp: [3]uint32{0x2C2B3B, 0x4E536B, 0x8891AD}, Specular: 0xDCE6F4},
	{Name: "steel_gauntlet", Kind: "steel", Ramp: [3]uint32{0x414058, 0x858AA3, 0xDAE5ED}, Specular: 0xF6FAFF},
	{Name: "steel_boot", Kind: "steel", Ramp: [3]uint32{0x3C394E, 0x646783, 0xB9C1D1}, Specular: 0xE8EEF8},
	{Name: "iron", Kind: "iron", Ramp: [3]uint32{0x3A3A42, 0x676A76, 0xA7ADBA}, Specular: 0xDCE0E8},
	{Name: "chain", Kind: "chain", Ramp: [3]uint32{0x33323C, 0x5E6270, 0x9AA0AE}, Specular: 0xD8DEE8},
	{Name: "brass", Kind: "brass", Ramp: [3]uint32{0x8A5C24, 0xD4A042, 0xFFE38A}, Specular: 0xFFF6C8},
	{Name: "gold", Kind: "brass", Ramp: [3]uint32{0x8A5C24, 0xD4A042, 0xFFE38A}, Specular: 0xFFF6C8},
	{Name: "wood", Kind: "wood", Ramp: [3]uint32{0x3A2418, 0x6E452A, 0xA87446}},

	// --- Regional city cloth tokens (derived from CityRoofRamp tones) -----
	{Name: "city_alderbury", Kind: "city", Ramp: [3]uint32{0x5E3626, 0x945A38, 0xC88854}},
	{Name: "city_eisenberg", Kind: "city", Ramp: [3]uint32{0x324452, 0x526C7E, 0x7E9AAC}},
	{Name: "city_bruges", Kind: "city", Ramp: [3]uint32{0x284E62, 0x44788E, 0x72A8BC}},
	{Name: "city_winchester", Kind: "city", Ramp: [3]uint32{0x52244A, 0x843C72, 0xB6629E}},
}

var gearTokenByName = func() map[string]GearTokenDef {
	m := make(map[string]GearTokenDef, len(gearTokenDefs))
	for _, def := range gearTokenDefs {
		m[def.Name] = def
	}
	return m
}()

// LookupGearToken returns a gear palette token by name.
func LookupGearToken(name string) (GearTokenDef, bool) {
	def, ok := gearTokenByName[name]
	return def, ok
}

// GearTokenNames returns all token names in stable declaration order.
func GearTokenNames() []string {
	out := make([]string, 0, len(gearTokenDefs))
	for _, def := range gearTokenDefs {
		out = append(out, def.Name)
	}
	return out
}

// GearTokenDefs returns a copy of all gear token definitions in stable order.
func GearTokenDefs() []GearTokenDef {
	out := make([]GearTokenDef, len(gearTokenDefs))
	copy(out, gearTokenDefs)
	return out
}
