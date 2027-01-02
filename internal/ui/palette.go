package ui

import "image/color"

// OutlineRole identifies the rendering domain that determines which canonical outline ink to use.
// All outline inks obey the Zero Pure Black (#000000) rule to preserve warm 16-bit pixel-art cohesion.
type OutlineRole int

const (
	// OutlineWorld is the canonical warm deep-brown ink for maps, buildings, doors, walls, and props.
	OutlineWorld OutlineRole = iota
	// OutlineCharacter is the canonical warm plum-brown ink for character sprites, portraits, and gear.
	OutlineCharacter
	// OutlineUI is the canonical dark bronze-brown outer frame ink for medieval UI panels.
	OutlineUI
)

// ToneRamp defines a 4-step pixel-art shading ramp anchored to a shared outline ink:
// Outline (linework) < Shadow (deep shade) < Mid (base tone) < Highlight (top-left 45° lit tone).
type ToneRamp struct {
	Outline   color.RGBA
	Shadow    color.RGBA
	Mid       color.RGBA
	Highlight color.RGBA
}

// RGBA returns the 4-step ramp as an array [Outline, Shadow, Mid, Highlight].
func (r ToneRamp) RGBA() [4]color.RGBA {
	return [4]color.RGBA{r.Outline, r.Shadow, r.Mid, r.Highlight}
}

// NRGBA returns the 4-step ramp as non-premultiplied NRGBA values for pixel-art sprite composition.
func (r ToneRamp) NRGBA() [4]color.NRGBA {
	return [4]color.NRGBA{
		ToNRGBA(r.Outline),
		ToNRGBA(r.Shadow),
		ToNRGBA(r.Mid),
		ToNRGBA(r.Highlight),
	}
}

// RGB constructs an opaque color.RGBA from a 24-bit 0xRRGGBB hex literal.
func RGB(hex uint32) color.RGBA {
	return color.RGBA{
		R: uint8(hex >> 16),
		G: uint8(hex >> 8),
		B: uint8(hex),
		A: 0xFF,
	}
}

// NRGBA constructs an opaque color.NRGBA from a 24-bit 0xRRGGBB hex literal.
func NRGBA(hex uint32) color.NRGBA {
	return ToNRGBA(RGB(hex))
}

// ToNRGBA converts an opaque or translucent RGBA color into NRGBA.
func ToNRGBA(c color.RGBA) color.NRGBA {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

// WithAlpha returns a copy of c with its alpha channel replaced by a.
func WithAlpha(c color.RGBA, a uint8) color.RGBA {
	c.A = a
	return c
}

// Luminance returns the Rec. 709 perceived brightness of c in [0, 255].
func Luminance(c color.RGBA) float64 {
	return 0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)
}

// IsPureBlack reports whether a visible color violates the Zero Pure Black (#000000) policy.
func IsPureBlack(c color.RGBA) bool {
	return c.A > 0 && c.R == 0 && c.G == 0 && c.B == 0
}

// NewToneRamp constructs a 4-step ToneRamp from an explicit outline ink and three 0xRRGGBB hex stops.
func NewToneRamp(outline color.RGBA, shadowHex, midHex, highlightHex uint32) ToneRamp {
	return ToneRamp{
		Outline:   outline,
		Shadow:    RGB(shadowHex),
		Mid:       RGB(midHex),
		Highlight: RGB(highlightHex),
	}
}

// NewCharacterRamp constructs a 4-step character/portrait ToneRamp anchored to ColSpriteInk.
func NewCharacterRamp(shadowHex, midHex, highlightHex uint32) ToneRamp {
	return NewToneRamp(ColSpriteInk, shadowHex, midHex, highlightHex)
}

// NewWorldRamp constructs a 4-step world/architecture ToneRamp anchored to ColInk.
func NewWorldRamp(shadowHex, midHex, highlightHex uint32) ToneRamp {
	return NewToneRamp(ColInk, shadowHex, midHex, highlightHex)
}

// OutlineColor returns the canonical outline ink for the given rendering domain.
func OutlineColor(role OutlineRole) color.RGBA {
	switch role {
	case OutlineCharacter:
		return ColSpriteInk
	case OutlineUI:
		return ColUIFrameOuter
	default:
		return ColInk
	}
}

// OutlineNRGBA returns the canonical outline ink as color.NRGBA for pixel-level sprite composition.
func OutlineNRGBA(role OutlineRole) color.NRGBA {
	return ToNRGBA(OutlineColor(role))
}

// Unified 16-Bit SNES/GBA Medieval Master Palette (Zero Pure Black #000000).
// Every tile, building, door, wall, prop, character sprite, interior scene, and UI frame
// draws from this single source of truth with consistent top-left 45° lighting.
var (
	// --- Canonical Ink & Shadow Rules ---
	// Warm deep brown ink for world/architecture/buildings/doors/walls
	ColInk = color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	// Warm deep plum-brown ink for character sprites, portraits, and atelier linework
	ColSpriteInk = color.RGBA{0x31, 0x1F, 0x27, 0xFF}
	// Soft translucent drop shadows
	ColShadow       = color.RGBA{0x1B, 0x16, 0x24, 0x68}
	ColCombatShadow = color.RGBA{0x12, 0x0B, 0x12, 0x7E}

	// --- Sage Cobblestone ramp (reference central village plaza) ---
	ColCobbleDark  = color.RGBA{0x5A, 0x68, 0x60, 0xFF}
	ColCobbleMid   = color.RGBA{0x80, 0x90, 0x84, 0xFF}
	ColCobbleLight = color.RGBA{0xA8, 0xB6, 0xA6, 0xFF}
	ColCobbleHi    = color.RGBA{0xC6, 0xD0, 0xC0, 0xFF}

	// --- Architectural Stone, Plaster, Doorstep & Gate ramp ---
	ColStoneDark      = color.RGBA{0x4A, 0x4A, 0x4C, 0xFF}
	ColStoneMid       = color.RGBA{0x76, 0x76, 0x74, 0xFF}
	ColStoneLight     = color.RGBA{0xAA, 0xAA, 0xA2, 0xFF}
	ColPlaster        = color.RGBA{0xD6, 0xC8, 0xB0, 0xFF}
	ColPlasterShd     = color.RGBA{0xAC, 0x9C, 0x84, 0xFF}
	ColMapBackdrop    = color.RGBA{0x18, 0x15, 0x12, 0xFF}
	ColDoorstepShadow = color.RGBA{0x14, 0x10, 0x0C, 0x90}
	ColDoorstepStone  = color.RGBA{0xA8, 0x9B, 0x86, 0xFF}
	ColGateStone      = color.RGBA{0x74, 0x6A, 0x5E, 0xFF}
	ColGateLintel     = color.RGBA{0x8E, 0x82, 0x72, 0xFF}
	ColPlazaRingDark  = color.RGBA{0x48, 0x31, 0x1B, 0x78}
	ColPlazaRingLight = color.RGBA{0xB6, 0x9A, 0x62, 0xBE}

	// --- Cave / Mine Rock ramp (reference bottom-right cavern) ---
	ColCaveDark  = color.RGBA{0x2E, 0x35, 0x34, 0xFF}
	ColCaveMid   = color.RGBA{0x54, 0x60, 0x5C, 0xFF}
	ColCaveLight = color.RGBA{0x84, 0x92, 0x88, 0xFF}

	// --- Oak Wood / Leather / Bridge / Interior Floor ramp ---
	ColWoodDark   = color.RGBA{0x3A, 0x24, 0x18, 0xFF}
	ColWoodMid    = color.RGBA{0x6E, 0x45, 0x2A, 0xFF}
	ColWoodLight  = color.RGBA{0xA8, 0x74, 0x46, 0xFF}
	ColWoodHi     = color.RGBA{0xD4, 0xA5, 0x6A, 0xFF}
	ColBridgeRail = color.RGBA{0x41, 0x2A, 0x1B, 0xFF}
	ColBridgePost = color.RGBA{0xC7, 0x8E, 0x4D, 0xFF}
	ColDirtMid    = color.RGBA{0x8C, 0x72, 0x52, 0xFF}
	ColDirtLight  = color.RGBA{0xB6, 0x9A, 0x72, 0xFF}

	// --- Sunlit Forest / Meadow Grass & Flora ramp (reference top-right forest) ---
	ColGrassDeep       = color.RGBA{0x26, 0x3C, 0x24, 0xFF}
	ColGrassDark       = color.RGBA{0x46, 0x6E, 0x2E, 0xFF}
	ColGrassMid        = color.RGBA{0x72, 0x9E, 0x38, 0xFF}
	ColGrassLight      = color.RGBA{0xA8, 0xC8, 0x48, 0xFF}
	ColGrassSun        = color.RGBA{0xCF, 0xE0, 0x60, 0xFF}
	ColGrassTuftShadow = color.RGBA{0x16, 0x32, 0x11, 0x73}
	ColGrassBladeMid   = color.RGBA{0x70, 0x8B, 0x2D, 0xA0}
	ColGrassEdgeBlend  = color.RGBA{0x30, 0x4E, 0x1A, 0x88}
	ColWildflowerPetal = color.RGBA{0xE7, 0xA5, 0x63, 0xF4}

	// --- Caustic Water, Ripple & Foam ramp ---
	ColWaterDark       = color.RGBA{0x2A, 0x5C, 0x76, 0xFF}
	ColWaterMid        = color.RGBA{0x4A, 0x8C, 0xA6, 0xFF}
	ColWaterLight      = color.RGBA{0x88, 0xC6, 0xD8, 0xFF}
	ColWaterFoam       = color.RGBA{0xE2, 0xF2, 0xEE, 0xFF}
	ColWaterGlint      = color.RGBA{0x8C, 0xBF, 0xC6, 0xD2}
	ColWaterSparkle    = color.RGBA{0xBE, 0xDE, 0xE5, 0xEB}
	ColRippleLight     = color.RGBA{0x7F, 0xB6, 0xBD, 0xC6}
	ColRippleGlint     = color.RGBA{0xBF, 0xE1, 0xEC, 0xFA}
	ColWaterBankShadow = color.RGBA{0x0C, 0x1B, 0x1D, 0x6C}

	// --- Accents & Atmospheric Motes ---
	ColGoldBright = color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}
	ColGoldDark   = color.RGBA{0xC2, 0x8A, 0x28, 0xFF}
	ColSkinLight  = color.RGBA{0xEC, 0xC0, 0x98, 0xFF}
	ColSkinShadow = color.RGBA{0xC6, 0x8E, 0x68, 0xFF}
	ColCream      = color.RGBA{0xEC, 0xE2, 0xCC, 0xFF}
	ColCrimson    = color.RGBA{0xB6, 0x3E, 0x42, 0xFF}
	ColCrimsonDrk = color.RGBA{0x74, 0x22, 0x2A, 0xFF}
	ColRose       = color.RGBA{0xDF, 0x78, 0x88, 0xFF}
	ColArcane     = color.RGBA{0x68, 0xD8, 0xEC, 0xFF}
	ColSmoke      = color.RGBA{0xCC, 0xC8, 0xC0, 0xA8}
	ColMoteDay    = color.RGBA{0x6B, 0x59, 0x41, 0x72}
	ColMoteBattle = color.RGBA{0x88, 0x6F, 0x4E, 0x9A}

	// --- Character Detail & Weapon Accents ---
	ColEyeDark        = RGB(0x432016)
	ColSpectacleRim   = RGB(0x63392B)
	ColSpectacleGlint = RGB(0xFFF4CF)
	ColRibbonCrimson  = RGB(0xA53235)
	ColBowWoodIdle    = RGB(0xD29049)
	ColBowWoodDrawn   = RGB(0xE19648)
	ColBowStringIdle  = RGB(0xFFDFA4)
	ColBowStringDrawn = RGB(0xFFE7B2)
	ColArrowShaft     = RGB(0xDFB467)
	ColArrowHead      = RGB(0xC8CCD4)

	// --- UI Medieval Theme Master Palette ---
	ColUIBg         = color.RGBA{0x16, 0x13, 0x11, 0xFF}
	ColUIPanelBg    = color.RGBA{0x1F, 0x1B, 0x17, 0xFF}
	ColUIPanelDeep  = color.RGBA{0x1A, 0x16, 0x13, 0xFF}
	ColUIHeaderBand = color.RGBA{0x28, 0x21, 0x1B, 0xFF}
	ColUIBorder     = color.RGBA{0x5A, 0x50, 0x43, 0xFF}
	ColUIFrameOuter = color.RGBA{0x3E, 0x32, 0x26, 0xFF}
	ColUIFrameInner = color.RGBA{0x7A, 0x64, 0x46, 0xFF}
	ColUIFrameHi    = color.RGBA{0xC8, 0xA4, 0x64, 0xFF}
	ColUIGold       = color.RGBA{0xEB, 0xBE, 0x5E, 0xFF}
	ColUICream      = color.RGBA{0xF2, 0xEA, 0xD8, 0xFF}
	ColUIMuted      = color.RGBA{0x96, 0x8E, 0x80, 0xFF}
	ColUIRed        = color.RGBA{0xE0, 0x62, 0x6A, 0xFF}
	ColUIAmber      = color.RGBA{0xDF, 0x9C, 0x58, 0xFF}
	ColUICyan       = color.RGBA{0x5E, 0xBE, 0xCA, 0xFF}
	ColUIGreen      = color.RGBA{0x96, 0xCA, 0x72, 0xFF}
	ColUIBarBg      = color.RGBA{0x2E, 0x28, 0x22, 0xFF}
	ColUISelectBg   = color.RGBA{0x36, 0x2D, 0x22, 0xFF}
	ColUIPromptBg   = color.RGBA{0x12, 0x10, 0x0E, 0xFF}

	// --- Shared Material Tone Ramps ---
	RampCobble        = ToneRamp{Outline: ColInk, Shadow: ColCobbleDark, Mid: ColCobbleMid, Highlight: ColCobbleLight}
	RampStone         = ToneRamp{Outline: ColInk, Shadow: ColStoneDark, Mid: ColStoneMid, Highlight: ColStoneLight}
	RampCave          = ToneRamp{Outline: ColInk, Shadow: ColCaveDark, Mid: ColCaveMid, Highlight: ColCaveLight}
	RampWood          = ToneRamp{Outline: ColInk, Shadow: ColWoodDark, Mid: ColWoodMid, Highlight: ColWoodLight}
	RampGrass         = ToneRamp{Outline: ColInk, Shadow: ColGrassDark, Mid: ColGrassMid, Highlight: ColGrassLight}
	RampWater         = ToneRamp{Outline: ColInk, Shadow: ColWaterDark, Mid: ColWaterMid, Highlight: ColWaterLight}
	RampLeatherBoot   = NewCharacterRamp(0x512D29, 0x915339, 0xCD8050)
	RampPlateBoot     = NewCharacterRamp(0x3C394E, 0x646783, 0xB9C1D1)
	RampPlateGauntlet = NewCharacterRamp(0x414058, 0x858AA3, 0xDAE5ED)
	RampLeatherGlove  = NewCharacterRamp(0x583327, 0x9D5B32, 0xE29950)
)

// HairToneRamp returns the canonical 4-tone character hair ramp anchored to ColSpriteInk.
func HairToneRamp(name string) ToneRamp {
	switch name {
	case "black":
		return NewCharacterRamp(0x342938, 0x493940, 0x715860)
	case "silver":
		return NewCharacterRamp(0x817987, 0xD1C9C1, 0xFFF4DF)
	case "blonde":
		return NewCharacterRamp(0xA46127, 0xEAA141, 0xFFDF80)
	case "auburn":
		return NewCharacterRamp(0x70262A, 0xB34728, 0xE98043)
	default: // brown
		return NewCharacterRamp(0x622E21, 0x9B4F2E, 0xD4854F)
	}
}

// SkinToneRamp returns the canonical 4-tone character skin ramp anchored to ColSpriteInk.
func SkinToneRamp(name string) ToneRamp {
	switch name {
	case "light":
		return NewCharacterRamp(0xC47560, 0xFFC09B, 0xFFDFBD)
	case "tan":
		return NewCharacterRamp(0x9B5040, 0xD88858, 0xF8B477)
	case "bronze":
		return NewCharacterRamp(0x632F2E, 0x995440, 0xC88053)
	default: // warm
		return NewCharacterRamp(0xB85B43, 0xEC9765, 0xFFC495)
	}
}

// SkinColorScale returns the multiplicative tint applied to modular Paper-Doll body layers.
func SkinColorScale(skin string) (color.RGBA, bool) {
	switch skin {
	case "light":
		return color.RGBA{0xFF, 0xFA, 0xF5, 0xFF}, true
	case "tan":
		return color.RGBA{0xE8, 0xD2, 0xBE, 0xFF}, true
	case "bronze":
		return color.RGBA{0xCE, 0xB0, 0x98, 0xFF}, true
	default:
		return color.RGBA{}, false
	}
}

// HairColorScale returns the multiplicative tint applied to modular Paper-Doll hair layers.
func HairColorScale(hair string) (color.RGBA, bool) {
	switch hair {
	case "black":
		return color.RGBA{0x78, 0x76, 0x82, 0xFF}, true
	case "blonde":
		return color.RGBA{0xFF, 0xEA, 0xA8, 0xFF}, true
	case "silver":
		return color.RGBA{0xEB, 0xEE, 0xF2, 0xFF}, true
	case "auburn":
		return color.RGBA{0xEB, 0xA8, 0x92, 0xFF}, true
	default:
		return color.RGBA{}, false
	}
}

// RoofRamp defines the 3-tone shingle palette swapped per city.
type RoofRamp struct {
	Dark, Mid, Light color.RGBA
}

// ToneRamp promotes a city roof shingle ramp into a 4-tone architectural ToneRamp anchored to ColInk.
func (r RoofRamp) ToneRamp() ToneRamp {
	return ToneRamp{
		Outline:   ColInk,
		Shadow:    r.Dark,
		Mid:       r.Mid,
		Highlight: r.Light,
	}
}

// CityRoofRamp returns the themed roof palette for each medieval city.
func CityRoofRamp(cityID string) RoofRamp {
	switch cityID {
	case "eisenberg": // Mountain slate-blue
		return RoofRamp{
			Dark:  color.RGBA{0x32, 0x44, 0x52, 0xFF},
			Mid:   color.RGBA{0x52, 0x6C, 0x7E, 0xFF},
			Light: color.RGBA{0x7E, 0x9A, 0xAC, 0xFF},
		}
	case "bruges": // Coastal teal-slate (reference right manor roof)
		return RoofRamp{
			Dark:  color.RGBA{0x28, 0x4E, 0x62, 0xFF},
			Mid:   color.RGBA{0x44, 0x78, 0x8E, 0xFF},
			Light: color.RGBA{0x72, 0xA8, 0xBC, 0xFF},
		}
	case "winchester": // Royal plum-crimson
		return RoofRamp{
			Dark:  color.RGBA{0x52, 0x24, 0x4A, 0xFF},
			Mid:   color.RGBA{0x84, 0x3C, 0x72, 0xFF},
			Light: color.RGBA{0xB6, 0x62, 0x9E, 0xFF},
		}
	default: // Alderbury warm brown-terracotta (reference left inn roof)
		return RoofRamp{
			Dark:  color.RGBA{0x5E, 0x36, 0x26, 0xFF},
			Mid:   color.RGBA{0x94, 0x5A, 0x38, 0xFF},
			Light: color.RGBA{0xC8, 0x88, 0x54, 0xFF},
		}
	}
}

// PaletteEntry associates a canonical color with its name and domain for consistency checks.
type PaletteEntry struct {
	Name   string
	Domain string
	Color  color.RGBA
}

// MasterPaletteEntries returns all named colors in the master palette for automated verification.
func MasterPaletteEntries() []PaletteEntry {
	return []PaletteEntry{
		{"ColInk", "outline", ColInk},
		{"ColSpriteInk", "outline", ColSpriteInk},
		{"ColUIFrameOuter", "outline", ColUIFrameOuter},
		{"ColShadow", "world", ColShadow},
		{"ColCombatShadow", "world", ColCombatShadow},
		{"ColCobbleDark", "world", ColCobbleDark},
		{"ColCobbleMid", "world", ColCobbleMid},
		{"ColCobbleLight", "world", ColCobbleLight},
		{"ColCobbleHi", "world", ColCobbleHi},
		{"ColStoneDark", "world", ColStoneDark},
		{"ColStoneMid", "world", ColStoneMid},
		{"ColStoneLight", "world", ColStoneLight},
		{"ColPlaster", "world", ColPlaster},
		{"ColPlasterShd", "world", ColPlasterShd},
		{"ColMapBackdrop", "world", ColMapBackdrop},
		{"ColDoorstepShadow", "world", ColDoorstepShadow},
		{"ColDoorstepStone", "world", ColDoorstepStone},
		{"ColGateStone", "world", ColGateStone},
		{"ColGateLintel", "world", ColGateLintel},
		{"ColPlazaRingDark", "world", ColPlazaRingDark},
		{"ColPlazaRingLight", "world", ColPlazaRingLight},
		{"ColCaveDark", "world", ColCaveDark},
		{"ColCaveMid", "world", ColCaveMid},
		{"ColCaveLight", "world", ColCaveLight},
		{"ColWoodDark", "world", ColWoodDark},
		{"ColWoodMid", "world", ColWoodMid},
		{"ColWoodLight", "world", ColWoodLight},
		{"ColWoodHi", "world", ColWoodHi},
		{"ColBridgeRail", "world", ColBridgeRail},
		{"ColBridgePost", "world", ColBridgePost},
		{"ColDirtMid", "world", ColDirtMid},
		{"ColDirtLight", "world", ColDirtLight},
		{"ColGrassDeep", "world", ColGrassDeep},
		{"ColGrassDark", "world", ColGrassDark},
		{"ColGrassMid", "world", ColGrassMid},
		{"ColGrassLight", "world", ColGrassLight},
		{"ColGrassSun", "world", ColGrassSun},
		{"ColGrassTuftShadow", "world", ColGrassTuftShadow},
		{"ColGrassBladeMid", "world", ColGrassBladeMid},
		{"ColGrassEdgeBlend", "world", ColGrassEdgeBlend},
		{"ColWildflowerPetal", "world", ColWildflowerPetal},
		{"ColWaterDark", "world", ColWaterDark},
		{"ColWaterMid", "world", ColWaterMid},
		{"ColWaterLight", "world", ColWaterLight},
		{"ColWaterFoam", "world", ColWaterFoam},
		{"ColWaterGlint", "world", ColWaterGlint},
		{"ColWaterSparkle", "world", ColWaterSparkle},
		{"ColRippleLight", "world", ColRippleLight},
		{"ColRippleGlint", "world", ColRippleGlint},
		{"ColWaterBankShadow", "world", ColWaterBankShadow},
		{"ColGoldBright", "world", ColGoldBright},
		{"ColGoldDark", "world", ColGoldDark},
		{"ColSkinLight", "character", ColSkinLight},
		{"ColSkinShadow", "character", ColSkinShadow},
		{"ColCream", "world", ColCream},
		{"ColCrimson", "world", ColCrimson},
		{"ColCrimsonDrk", "world", ColCrimsonDrk},
		{"ColRose", "world", ColRose},
		{"ColArcane", "world", ColArcane},
		{"ColSmoke", "world", ColSmoke},
		{"ColMoteDay", "world", ColMoteDay},
		{"ColMoteBattle", "world", ColMoteBattle},
		{"ColEyeDark", "character", ColEyeDark},
		{"ColSpectacleRim", "character", ColSpectacleRim},
		{"ColSpectacleGlint", "character", ColSpectacleGlint},
		{"ColRibbonCrimson", "character", ColRibbonCrimson},
		{"ColBowWoodIdle", "character", ColBowWoodIdle},
		{"ColBowWoodDrawn", "character", ColBowWoodDrawn},
		{"ColBowStringIdle", "character", ColBowStringIdle},
		{"ColBowStringDrawn", "character", ColBowStringDrawn},
		{"ColArrowShaft", "character", ColArrowShaft},
		{"ColArrowHead", "character", ColArrowHead},
		{"ColUIBg", "ui", ColUIBg},
		{"ColUIPanelBg", "ui", ColUIPanelBg},
		{"ColUIPanelDeep", "ui", ColUIPanelDeep},
		{"ColUIHeaderBand", "ui", ColUIHeaderBand},
		{"ColUIBorder", "ui", ColUIBorder},
		{"ColUIFrameInner", "ui", ColUIFrameInner},
		{"ColUIFrameHi", "ui", ColUIFrameHi},
		{"ColUIGold", "ui", ColUIGold},
		{"ColUICream", "ui", ColUICream},
		{"ColUIMuted", "ui", ColUIMuted},
		{"ColUIRed", "ui", ColUIRed},
		{"ColUIAmber", "ui", ColUIAmber},
		{"ColUICyan", "ui", ColUICyan},
		{"ColUIGreen", "ui", ColUIGreen},
		{"ColUIBarBg", "ui", ColUIBarBg},
		{"ColUISelectBg", "ui", ColUISelectBg},
		{"ColUIPromptBg", "ui", ColUIPromptBg},
	}
}
