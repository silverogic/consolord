package gfx

import (
	"image/color"
	"math"
)

// R0 foundation for the house-quality pipeline (docs/HOUSE_QUALITY_PLAN.md §4).
//
// Instead of rewriting package-global colour variables for each city (the old
// snapBldPalette/applyBldCityTheme swap), every render holds an explicit
// PaintCtx{Palette} value. A Palette maps each material to a 5-tone ramp
// (0=deep .. 4=highlight), so passes can shade by stepping along a ramp and
// every emitted pixel is guaranteed to belong to the active palette.

// MatID enumerates the limited material ramp set used by the new building
// renderer. Ink is a special material with a single warm dark tone.
type MatID uint8

const (
	MatInk MatID = iota
	MatStone
	MatStoneTrim
	MatBrick
	MatPlaster
	MatOak
	MatIron
	MatBrass
	MatGlass
	MatLeaf
	MatRose
	MatClay
	MatSlate
	MatThatch
	MatShingle
	MatCopper
	MatMoss
	MatCloth
	MatNum
)

// MaterialRamp is a 5-tone colour ramp: 0=deep, 1=shadow, 2=mid, 3=light, 4=hi.
type MaterialRamp [5]color.RGBA

// Palette is an immutable material→ramp mapping for one city theme.
type Palette struct {
	City  string
	Ramps [MatNum]MaterialRamp
}

// ramp builds a MaterialRamp from packed 0xRRGGBB values.
func ramp5(a, b, c, d, e uint32) MaterialRamp {
	return MaterialRamp{rgbHex(a), rgbHex(b), rgbHex(c), rgbHex(d), rgbHex(e)}
}

func rgbHex(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xFF}
}

// InkColour is the warm dark outline ink shared with wall_door.go (#231B17).
var InkColour = color.RGBA{0x23, 0x1B, 0x17, 0xFF}

// baseBuildingPalette is the Alderbury agricultural manor palette: warm honey
// limestone, cream plaster, oak, terracotta clay tile and straw thatch.
func baseBuildingPalette() Palette {
	p := Palette{City: "alderbury"}
	p.Ramps[MatInk] = MaterialRamp{InkColour, InkColour, InkColour, InkColour, InkColour}
	p.Ramps[MatStone] = ramp5(0x463D33, 0x635848, 0x867A65, 0xA6987E, 0xC9BB9B)
	p.Ramps[MatStoneTrim] = ramp5(0x4E463B, 0x6D6352, 0x93876F, 0xB5A78A, 0xD6C9A6)
	p.Ramps[MatBrick] = ramp5(0x4A2A22, 0x6B3B2E, 0x8F4F3B, 0xA96449, 0xC98A64)
	p.Ramps[MatPlaster] = ramp5(0x6B5D4A, 0x8E7F66, 0xB6A584, 0xD2C29C, 0xE6D7B3)
	p.Ramps[MatOak] = ramp5(0x33200F, 0x5A3821, 0x754B2C, 0x8F613B, 0xAA7A4E)
	p.Ramps[MatIron] = ramp5(0x2C2928, 0x45413F, 0x615D5A, 0x807B77, 0xA39E97)
	p.Ramps[MatBrass] = ramp5(0x5C3A16, 0x8F5C20, 0xBF8634, 0xDCA94E, 0xF2CE7C)
	p.Ramps[MatGlass] = ramp5(0x232E35, 0x31434C, 0x43606B, 0x5E8590, 0x8FB5B5)
	p.Ramps[MatLeaf] = ramp5(0x25381C, 0x365224, 0x4C6E2F, 0x668B3B, 0x8FAE53)
	p.Ramps[MatRose] = ramp5(0x5E2622, 0x83332C, 0xA8443C, 0xC65F4C, 0xE0876E)
	p.Ramps[MatClay] = ramp5(0x4A251B, 0x6E3524, 0x96492D, 0xB95F39, 0xD9885A)
	p.Ramps[MatSlate] = ramp5(0x262D38, 0x37424F, 0x4D5B6A, 0x6C7C8D, 0x93A2B2)
	p.Ramps[MatThatch] = ramp5(0x4C3620, 0x6E5030, 0x937040, 0xB69058, 0xD8B872)
	p.Ramps[MatShingle] = ramp5(0x332C28, 0x4A413A, 0x64584D, 0x837566, 0xA89987)
	p.Ramps[MatCopper] = ramp5(0x22423A, 0x316057, 0x458273, 0x63A690, 0x8FC7AE)
	p.Ramps[MatMoss] = ramp5(0x2E3E1E, 0x435A28, 0x587234, 0x718A44, 0x90A45B)
	p.Ramps[MatCloth] = ramp5(0x4E1E22, 0x742A30, 0x9A3A3C, 0xBC544C, 0xDA7C6A)
	return p
}

func brugesBuildingPalette() Palette {
	p := baseBuildingPalette()
	p.City = "bruges"
	// Flemish terracotta brick + pale sandstone trim + ochre plaster.
	p.Ramps[MatBrick] = ramp5(0x452019, 0x6A2E20, 0x94402B, 0xB55536, 0xD27850)
	p.Ramps[MatStone] = ramp5(0x463D33, 0x655848, 0x8A7A62, 0xAB997C, 0xC9B892)
	p.Ramps[MatStoneTrim] = ramp5(0x4E4438, 0x706250, 0x998A70, 0xC0B08D, 0xDED0AA)
	p.Ramps[MatPlaster] = ramp5(0x6A5840, 0x8F795A, 0xB89E76, 0xD6BC92, 0xEAD3AC)
	p.Ramps[MatClay] = ramp5(0x4E2418, 0x76351F, 0xA34A27, 0xC96133, 0xE58854)
	p.Ramps[MatSlate] = ramp5(0x28303C, 0x394554, 0x4F6072, 0x6E8294, 0x93A6B6)
	p.Ramps[MatThatch] = ramp5(0x4A3622, 0x6A4E32, 0x8C6C42, 0xAC8A58, 0xCDAE76)
	p.Ramps[MatOak] = ramp5(0x32200F, 0x56351E, 0x704628, 0x8B5C36, 0xA6764A)
	p.Ramps[MatCopper] = ramp5(0x21443A, 0x2F6458, 0x438A76, 0x61AF96, 0x8DD0B4)
	return p
}

func eisenbergBuildingPalette() Palette {
	p := baseBuildingPalette()
	p.City = "eisenberg"
	// Harz mining town: soot-dark timber, rough grey stone, dark blue slate.
	p.Ramps[MatStone] = ramp5(0x302B26, 0x45403A, 0x615A50, 0x80776A, 0xA09687)
	p.Ramps[MatStoneTrim] = ramp5(0x36312B, 0x4D473F, 0x6C6458, 0x8E8474, 0xADA18C)
	p.Ramps[MatBrick] = ramp5(0x2E1D19, 0x482A22, 0x64382B, 0x824A36, 0xA66A50)
	p.Ramps[MatPlaster] = ramp5(0x3D3328, 0x594A39, 0x7A654C, 0x9B8362, 0xBCA37C)
	p.Ramps[MatOak] = ramp5(0x281810, 0x3E2617, 0x58361F, 0x71482A, 0x8D5F3B)
	p.Ramps[MatClay] = ramp5(0x3C2018, 0x582E20, 0x78402A, 0x975436, 0xB86F4E)
	p.Ramps[MatSlate] = ramp5(0x1E252E, 0x2C3744, 0x3E4D5E, 0x56687C, 0x788A9E)
	p.Ramps[MatThatch] = ramp5(0x3F3324, 0x5C4B33, 0x7B6542, 0x99815A, 0xB79F76)
	p.Ramps[MatShingle] = ramp5(0x2C2825, 0x423B35, 0x5A5047, 0x75695D, 0x948676)
	p.Ramps[MatLeaf] = ramp5(0x1F2F1B, 0x2E4622, 0x405E2B, 0x577A36, 0x73984B)
	p.Ramps[MatMoss] = ramp5(0x2A3520, 0x3D4E27, 0x506331, 0x66783F, 0x808F55)
	return p
}

func winchesterBuildingPalette() Palette {
	p := baseBuildingPalette()
	p.City = "winchester"
	// Gothic royal capital: pale cool limestone, deep slate, copper patina.
	p.Ramps[MatStone] = ramp5(0x4A4740, 0x696357, 0x8F8876, 0xB8AF98, 0xD9CEB2)
	p.Ramps[MatStoneTrim] = ramp5(0x514E47, 0x736D60, 0x9C9481, 0xC5BCA4, 0xE0D6BC)
	p.Ramps[MatBrick] = ramp5(0x3E3330, 0x5A4740, 0x7A5D50, 0x987763, 0xB8947C)
	p.Ramps[MatPlaster] = ramp5(0x5E584C, 0x857E6D, 0xADA591, 0xCEC6AF, 0xE6DCC0)
	p.Ramps[MatOak] = ramp5(0x30211A, 0x4E3424, 0x684830, 0x815D3F, 0x9C7553)
	p.Ramps[MatSlate] = ramp5(0x2A3340, 0x3C4A5C, 0x546578, 0x73879B, 0x9BAEC0)
	p.Ramps[MatClay] = ramp5(0x432A26, 0x603A30, 0x82503E, 0xA3684E, 0xC58A66)
	p.Ramps[MatCopper] = ramp5(0x24473E, 0x33685C, 0x498F7B, 0x69B49B, 0x96D4BA)
	p.Ramps[MatThatch] = ramp5(0x4A3C2C, 0x6A573E, 0x8B7450, 0xAB9068, 0xC9AE84)
	return p
}

var buildingPalettes = map[string]*Palette{}

func init() {
	for _, build := range []func() Palette{
		baseBuildingPalette,
		brugesBuildingPalette,
		eisenbergBuildingPalette,
		winchesterBuildingPalette,
	} {
		p := build()
		buildingPalettes[p.City] = &p
	}
}

// PaletteForCity returns the immutable city palette (Alderbury for empty or
// unknown city IDs). It never mutates shared state.
func PaletteForCity(city string) *Palette {
	if p, ok := buildingPalettes[city]; ok {
		return p
	}
	return buildingPalettes["alderbury"]
}

// Colours returns every colour in the palette (including ink) for QA checks.
func (p *Palette) Colours() map[color.RGBA]bool {
	out := make(map[color.RGBA]bool, int(MatNum)*5)
	for m := MatID(0); m < MatNum; m++ {
		for t := 0; t < 5; t++ {
			var c color.RGBA
			if m == MatInk {
				c = InkColour
			} else {
				c = p.Ramps[m][t]
			}
			out[c] = true
		}
	}
	return out
}

// PaintCtx is the explicit render context for the new building pipeline. It
// carries city, variant and seed so rendering is pure and deterministic.
type PaintCtx struct {
	City    string
	Variant int
	Seed    int
	Pal     *Palette
}

// NewPaintCtx builds a deterministic PaintCtx for (city, variant, seed).
func NewPaintCtx(city string, variant, seed int) *PaintCtx {
	if city == "" {
		city = "alderbury"
	}
	return &PaintCtx{City: city, Variant: variant, Seed: seed, Pal: PaletteForCity(city)}
}

// Ramp returns the 5-tone ramp for a material.
func (c *PaintCtx) Ramp(m MatID) MaterialRamp {
	if int(m) >= int(MatNum) {
		return c.Pal.Ramps[MatInk]
	}
	return c.Pal.Ramps[m]
}

// Col resolves a (material, tone) pair to its palette colour.
func (c *PaintCtx) Col(m MatID, tone int) color.RGBA {
	if m == MatInk {
		return InkColour
	}
	if tone < 0 {
		tone = 0
	}
	if tone > 4 {
		tone = 4
	}
	return c.Ramp(m)[tone]
}

// PaletteColours returns every colour in the palette (including ink) for QA
// verification that sprites stay inside their material ramps.
func (c *PaintCtx) PaletteColours() map[color.RGBA]bool {
	out := make(map[color.RGBA]bool, int(MatNum)*5)
	for m := MatID(0); m < MatNum; m++ {
		for t := 0; t < 5; t++ {
			out[c.Col(m, t)] = true
		}
	}
	return out
}

// bayer4 is the 4x4 ordered-dither threshold matrix (0..15).
var bayer4 = [4][4]uint8{
	{0, 8, 2, 10},
	{12, 4, 14, 6},
	{3, 11, 1, 9},
	{15, 7, 13, 5},
}

// Bayer4 returns the ordered-dither threshold (0..15) at pixel (x,y).
func Bayer4(x, y int) int {
	return int(bayer4[y&3][x&3])
}

// mixTone picks an integer tone between lo..hi by ordered dither fraction f.
func mixTone(lo int, f float64, x, y int) int {
	if f <= 0 {
		return lo
	}
	if f >= 1 {
		return lo + 1
	}
	if float64(Bayer4(x, y))+0.5 < f*16 {
		return lo + 1
	}
	return lo
}

// clampTone keeps ramp indices inside 0..4.
func clampTone(t int) uint8 {
	if t < 0 {
		return 0
	}
	if t > 4 {
		return 4
	}
	return uint8(t)
}

// clampInt clamps v into [lo, hi].
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// normU converts a pixel x coordinate inside a sprite into a 0..1 meta value.
func normU(x, w int) float64 { return float64(x) / float64(w) }

// normV converts a pixel y coordinate inside a sprite into a 0..1 meta value.
func normV(y, h int) float64 { return float64(y) / float64(h) }

// smoothstep returns a smooth 0..1 interpolation.
func smoothstep(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * (3 - 2*t)
}
