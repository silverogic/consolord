package gfx

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
)

// PaperDollComposer builds MapleStory-style 6-layer humanoid sprites from a bare Base Body
// plus modular Back, Outfit, Face, Head, and Weapon/Prop layers, caching the GPU result.
type PaperDollComposer struct {
	cache map[string]*ebiten.Image
}

func NewPaperDollComposer() *PaperDollComposer {
	return &PaperDollComposer{
		cache: make(map[string]*ebiten.Image),
	}
}

// Compose returns a cached GPU *ebiten.Image for the given AvatarSpec and MotionPose frame.
func (p *PaperDollComposer) Compose(spec data.AvatarSpec, frame string) *ebiten.Image {
	if frame == "" {
		frame = "idle"
	}
	key := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s", spec.Skin, spec.Back, spec.Outfit, spec.Face, spec.Head, spec.Weapon, frame)
	if im, ok := p.cache[key]; ok {
		return im
	}
	rgba := ComposePaperDollRGBA(spec, frame)
	eb := ebiten.NewImageFromImage(rgba)
	p.cache[key] = eb
	return eb
}

// ComposePaperDollRGBA renders the 6-layer pixel-art character onto a crisp 32x40 native RGBA canvas
// (matching our #231B17 warm dark brown outline and 16-bit SNES/GBA palette).
func ComposePaperDollRGBA(spec data.AvatarSpec, frame string) *image.RGBA {
	const w, h = 32, 40
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	ink := color.RGBA{0x23, 0x1B, 0x17, 0xFF}
	skinLight, skinShd := skinPalette(spec.Skin)

	// Stride leg/arm offsets per standardized MotionPose frame
	lLegY, rLegY := 0, 0
	lArmY, rArmY := 0, 0
	bodyY := 0
	switch frame {
	case "walk1":
		lLegY, rLegY = -2, 1
		lArmY, rArmY = 1, -1
	case "walk2":
		lLegY, rLegY = 1, -2
		lArmY, rArmY = -1, 1
	case "walk_mid":
		bodyY = -1
	case "attack":
		rArmY = -3
	}

	fill := func(x0, y0, rw, rh int, c color.RGBA) {
		for y := y0; y < y0+rh; y++ {
			for x := x0; x < x0+rw; x++ {
				if x >= 0 && x < w && y >= 0 && y < h {
					img.SetRGBA(x, y, c)
				}
			}
		}
	}
	box := func(x0, y0, rw, rh int, fillCol, outlineCol color.RGBA) {
		fill(x0, y0, rw, rh, outlineCol)
		if rw > 2 && rh > 2 {
			fill(x0+1, y0+1, rw-2, rh-2, fillCol)
		}
	}
	px := func(x, y int, c color.RGBA) {
		if x >= 0 && x < w && y >= 0 && y < h {
			img.SetRGBA(x, y, c)
		}
	}

	// LAYER 0: Back / Cloak
	if spec.Back == "cloak" {
		box(8, 19+bodyY, 16, 15, color.RGBA{0x5A, 0x2A, 0x2C, 0xFF}, ink)
	}

	// LAYER 1: Bare Base Body Mannequin (legs, torso, arms, neck, head)
	// Legs & medieval leather boots
	bootCol := color.RGBA{0x4A, 0x30, 0x20, 0xFF}
	box(10, 31+lLegY, 5, 8-lLegY, bootCol, ink)
	box(17, 31+rLegY, 5, 8-rLegY, bootCol, ink)
	px(11, 32+lLegY, color.RGBA{0x7A, 0x52, 0x36, 0xFF})
	px(18, 32+rLegY, color.RGBA{0x7A, 0x52, 0x36, 0xFF})
	// Bare torso
	box(10, 19+bodyY, 12, 13, skinLight, ink)
	// Bare arms
	box(7, 20+bodyY+lArmY, 4, 10, skinLight, ink)
	box(21, 20+bodyY+rArmY, 4, 10, skinLight, ink)
	px(8, 28+bodyY+lArmY, skinShd)
	px(22, 28+bodyY+rArmY, skinShd)
	// Head
	box(9, 7+bodyY, 14, 13, skinLight, ink)
	fill(10, 17+bodyY, 12, 2, skinShd) // chin shadow

	// LAYER 2: Outfit / Armor
	switch spec.Outfit {
	case "miller_tunic":
		// Warm flour-dusted cream linen tunic + brown belt
		box(10, 19+bodyY, 12, 13, color.RGBA{0xE6, 0xDC, 0xC4, 0xFF}, ink)
		fill(11, 20+bodyY, 10, 4, color.RGBA{0xF2, 0xEC, 0xDC, 0xFF})
		fill(10, 27+bodyY, 12, 2, color.RGBA{0x6E, 0x45, 0x2A, 0xFF})
		px(15, 27+bodyY, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
		box(7, 20+bodyY+lArmY, 4, 6, color.RGBA{0xE6, 0xDC, 0xC4, 0xFF}, ink)
		box(21, 20+bodyY+rArmY, 4, 6, color.RGBA{0xE6, 0xDC, 0xC4, 0xFF}, ink)
	case "smith_apron":
		// Dark charcoal forge shirt + heavy stitched leather blacksmith apron
		box(10, 19+bodyY, 12, 13, color.RGBA{0x3E, 0x3A, 0x38, 0xFF}, ink)
		box(11, 21+bodyY, 10, 12, color.RGBA{0x76, 0x48, 0x2C, 0xFF}, ink)
		fill(12, 20+bodyY, 2, 3, color.RGBA{0x9E, 0x66, 0x3E, 0xFF}) // strap
		fill(18, 20+bodyY, 2, 3, color.RGBA{0x9E, 0x66, 0x3E, 0xFF}) // strap
		px(13, 23+bodyY, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})        // brass rivet
		px(18, 23+bodyY, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	case "captain_coat":
		// Deep navy Flemish captain coat + gold epaulettes + crimson cravat
		box(9, 19+bodyY, 14, 14, color.RGBA{0x22, 0x38, 0x58, 0xFF}, ink)
		fill(14, 20+bodyY, 4, 6, color.RGBA{0xEC, 0xE2, 0xCC, 0xFF})
		fill(15, 20+bodyY, 2, 4, color.RGBA{0xB6, 0x3E, 0x42, 0xFF})
		fill(8, 19+bodyY, 4, 2, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})  // gold epaulette
		fill(20, 19+bodyY, 4, 2, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF}) // gold epaulette
		box(7, 20+bodyY+lArmY, 4, 8, color.RGBA{0x22, 0x38, 0x58, 0xFF}, ink)
		box(21, 20+bodyY+rArmY, 4, 8, color.RGBA{0x22, 0x38, 0x58, 0xFF}, ink)
	case "scholar_robe":
		// Deep plum royal velvet scholar robe + gold stole
		box(9, 19+bodyY, 14, 16, color.RGBA{0x5A, 0x28, 0x52, 0xFF}, ink)
		fill(14, 20+bodyY, 4, 14, color.RGBA{0xEC, 0xE2, 0xCC, 0xFF})
		fill(12, 20+bodyY, 2, 14, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
		fill(18, 20+bodyY, 2, 14, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
		box(7, 20+bodyY+lArmY, 4, 8, color.RGBA{0x5A, 0x28, 0x52, 0xFF}, ink)
		box(21, 20+bodyY+rArmY, 4, 8, color.RGBA{0x5A, 0x28, 0x52, 0xFF}, ink)
	default:
		box(10, 19+bodyY, 12, 13, color.RGBA{0x72, 0x8E, 0x5A, 0xFF}, ink)
	}

	// LAYER 3: Face / Eyes / Beard / Spectacles
	// Crisp 16-bit eyes
	fill(12, 12+bodyY, 2, 2, ink)
	fill(18, 12+bodyY, 2, 2, ink)
	px(12, 12+bodyY, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF})
	px(18, 12+bodyY, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF})
	switch spec.Face {
	case "white_beard":
		box(10, 15+bodyY, 12, 6, color.RGBA{0xE8, 0xE4, 0xDC, 0xFF}, ink)
		fill(12, 16+bodyY, 8, 2, color.RGBA{0xFF, 0xFC, 0xF4, 0xFF})
	case "brown_beard":
		box(10, 15+bodyY, 12, 6, color.RGBA{0x54, 0x34, 0x22, 0xFF}, ink)
		fill(12, 16+bodyY, 8, 2, color.RGBA{0x74, 0x4C, 0x32, 0xFF})
	case "mustache":
		fill(11, 16+bodyY, 10, 2, color.RGBA{0x7A, 0x76, 0x74, 0xFF})
		fill(12, 16+bodyY, 8, 1, color.RGBA{0xC4, 0xC0, 0xB8, 0xFF})
	case "spectacles":
		// Brass spectacles + neat silver goatee
		box(11, 11+bodyY, 4, 4, color.RGBA{0xC4, 0xE6, 0xF4, 0xFF}, color.RGBA{0xC2, 0x8A, 0x28, 0xFF})
		box(17, 11+bodyY, 4, 4, color.RGBA{0xC4, 0xE6, 0xF4, 0xFF}, color.RGBA{0xC2, 0x8A, 0x28, 0xFF})
		px(12, 12+bodyY, ink)
		px(18, 12+bodyY, ink)
		px(15, 12+bodyY, color.RGBA{0xC2, 0x8A, 0x28, 0xFF})
		px(16, 12+bodyY, color.RGBA{0xC2, 0x8A, 0x28, 0xFF})
		box(14, 17+bodyY, 4, 3, color.RGBA{0xB8, 0xB4, 0xAE, 0xFF}, ink)
	}

	// LAYER 4: Hair / Hat / Helmet
	switch spec.Head {
	case "straw_hat":
		// Wide medieval miller straw hat
		box(5, 7+bodyY, 22, 4, color.RGBA{0xDC, 0xB4, 0x62, 0xFF}, ink)
		box(9, 3+bodyY, 14, 5, color.RGBA{0xEC, 0xC6, 0x72, 0xFF}, ink)
		fill(10, 7+bodyY, 12, 1, color.RGBA{0x8E, 0x46, 0x2E, 0xFF}) // hat band
	case "short_brown":
		box(8, 5+bodyY, 16, 6, color.RGBA{0x5A, 0x38, 0x24, 0xFF}, ink)
		fill(10, 6+bodyY, 12, 2, color.RGBA{0x7E, 0x52, 0x36, 0xFF})
	case "tricorn_hat":
		box(6, 6+bodyY, 20, 4, color.RGBA{0x1E, 0x2C, 0x46, 0xFF}, ink)
		box(9, 2+bodyY, 14, 5, color.RGBA{0x28, 0x3A, 0x5A, 0xFF}, ink)
		fill(8, 7+bodyY, 16, 1, color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}) // gold trim
	case "scholar_cap":
		box(8, 4+bodyY, 16, 6, color.RGBA{0x6E, 0x30, 0x62, 0xFF}, ink)
		fill(9, 8+bodyY, 14, 1, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	}

	// LAYER 5: Held Weapon / Prop
	switch spec.Weapon {
	case "wheat_sack":
		box(22, 23+bodyY+rArmY, 8, 9, color.RGBA{0xC8, 0xA8, 0x72, 0xFF}, ink)
		fill(24, 22+bodyY+rArmY, 4, 2, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	case "forge_hammer":
		fill(23, 18+bodyY+rArmY, 2, 12, color.RGBA{0x6E, 0x45, 0x2A, 0xFF})
		box(21, 14+bodyY+rArmY, 7, 5, color.RGBA{0x88, 0x92, 0x9A, 0xFF}, ink)
		fill(22, 15+bodyY+rArmY, 5, 1, color.RGBA{0xD0, 0xDA, 0xE2, 0xFF})
	case "spyglass":
		box(22, 22+bodyY+rArmY, 7, 3, color.RGBA{0xD4, 0xA2, 0x3E, 0xFF}, ink)
		px(27, 23+bodyY+rArmY, color.RGBA{0x88, 0xD4, 0xEC, 0xFF})
	case "tome":
		box(21, 21+bodyY+rArmY, 7, 8, color.RGBA{0x8A, 0x2E, 0x36, 0xFF}, ink)
		fill(22, 22+bodyY+rArmY, 2, 6, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	}

	return img
}

func skinPalette(skin string) (light, shadow color.RGBA) {
	switch skin {
	case "tan":
		return color.RGBA{0xD4, 0x9A, 0x70, 0xFF}, color.RGBA{0xA8, 0x70, 0x4C, 0xFF}
	case "light":
		return color.RGBA{0xF4, 0xCE, 0xAA, 0xFF}, color.RGBA{0xD2, 0xA4, 0x80, 0xFF}
	default: // "warm"
		return color.RGBA{0xEC, 0xC0, 0x98, 0xFF}, color.RGBA{0xC6, 0x8E, 0x68, 0xFF}
	}
}
