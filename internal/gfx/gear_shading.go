package gfx

import (
	"image"
	"image/color"
	"math"

	"github.com/silverogic/consolord/internal/data"
)

// gearStyle bundles recipe-derived ramps and presentation parameters shared by
// the shading, material and trim passes.
type gearStyle struct {
	recipe     data.GearRecipe
	dir        FacingDir
	side       bool
	seed       uint32
	primary    gearRamp
	trim       gearRamp
	accent     gearRamp
	hasAccent  bool
	patternRmp gearRamp
	hasPattern bool
}

func newGearStyle(r data.GearRecipe, dir FacingDir, side bool) *gearStyle {
	materialKind := r.Material.Kind
	if materialKind == "" || materialKind == "none" {
		materialKind = ""
	}
	s := &gearStyle{
		recipe:  r,
		dir:     dir,
		side:    side,
		seed:    recipeSeed(r.ID, r.Wear.Seed),
		primary: gearRampForRecipe(r.PrimaryToken, r.PrimaryRamp, materialKind),
		trim:    gearRampForRecipe(r.TrimToken, r.TrimRamp, ""),
	}
	if r.AccentToken != "" || r.AccentRamp[0] != 0 || r.AccentRamp[1] != 0 || r.AccentRamp[2] != 0 {
		kind := r.AccentMat.Kind
		if kind == "" {
			kind = "cloth"
		}
		s.accent = gearRampForRecipe(r.AccentToken, r.AccentRamp, kind)
		s.hasAccent = true
	} else {
		s.accent = s.primary
	}
	if r.Pattern.Token != "" {
		if pr, ok := gearRampFromToken(r.Pattern.Token); ok {
			s.patternRmp = pr
			s.hasPattern = true
		}
	}
	return s
}

func (s *gearStyle) rampForRole(role uint8) gearRamp {
	switch role {
	case 1:
		return s.trim
	case 2:
		return s.accent
	default:
		return s.primary
	}
}

// foldField returns the drape/pleat/crease light bias for a mask cell.
func (s *gearStyle) foldField(x, y int, cell gearCell) float64 {
	f := s.recipe.Folds
	if f.Kind == "" || f.Kind == "none" {
		return 0
	}
	count := f.Count
	if count <= 0 {
		count = 2
	}
	strength := f.Strength
	if strength <= 0 {
		strength = 0.35
	}
	phase := float64(s.seed%997) / 997.0 * math.Pi * 2
	u := float64(cell.u)
	t := float64(cell.t)
	if s.dir == DirUp {
		u = -u
		phase += 1.15
	} else if s.dir == DirDown {
		phase += 0.35
	} else {
		phase += 0.65
	}
	switch f.Kind {
	case "pleat":
		v := math.Sin((u*float64(count)+t*0.40)*math.Pi + phase)
		if v < 0 {
			v *= 1.25
		}
		return v * strength * 0.62
	case "horizontal_creases":
		v := math.Sin((t*float64(count)*2.0+u*0.45)*math.Pi + phase)
		return v * strength * 0.55
	default: // drape
		v := math.Sin((u*float64(count)+t*0.60)*math.Pi*1.25 + phase)
		// Asymmetric ridge: lit side crisp, shadow side broader.
		if v > 0 {
			v *= 1.10
		}
		return v * strength * 0.58
	}
}

// aoField returns the ambient-occlusion darkening for a mask cell.
func (s *gearStyle) aoField(cell gearCell) float64 {
	u, t := float64(cell.u), float64(cell.t)
	switch cell.region {
	case regTorso:
		ao := 0.0
		if t > 0.02 && t < 0.14 {
			ao += 0.20
		}
		if t > 0.88 {
			ao += 0.22
		}
		if absF(u) > 0.80 {
			ao += 0.15
		}
		if t > 0.60 && t < 0.70 {
			ao += 0.09
		}
		return ao
	case regBib, regStrap, regStole:
		return 0
	case regCape:
		ao := 0.0
		if t < 0.13 {
			ao += 0.26
		}
		if absF(u) > 0.78 {
			ao += 0.18
		}
		if t > 0.90 {
			ao += 0.20
		}
		return ao
	case regLeg:
		ao := 0.0
		if t < 0.09 {
			ao += 0.20
		}
		if t > 0.88 {
			ao += 0.18
		}
		if absF(u) > 0.50 {
			ao += 0.12
		}
		return ao
	case regSleeve:
		ao := 0.0
		if t < 0.10 {
			ao += 0.18
		}
		if t > 0.86 {
			ao += 0.16
		}
		if absF(u) > 0.55 {
			ao += 0.10
		}
		return ao
	case regGlove:
		if t > 0.80 {
			return 0.18
		}
		return 0
	case regBoot:
		if t > 0.82 {
			return 0.16
		}
		return 0
	case regSole:
		return 0.62
	case regPack:
		if t < 0.12 || t > 0.88 {
			return 0.22
		}
		if absF(u) > 0.75 {
			return 0.16
		}
	case regCuff, regCollar, regBelt, regHem:
		return 0.05
	}
	return 0
}

// shadeCell resolves the final ramp stop for one mask cell including direction
// lighting, folds, AO, material texture and wear.
func (s *gearStyle) shadeCell(x, y int, cell gearCell) color.NRGBA {
	ramp := s.rampForRole(cell.ramp)
	kind := s.effectiveKind(cell.ramp, ramp)
	isCloth := kind == "cloth" || kind == "ivory" || kind == "city"
	metal := ramp.isMetal()

	lit := float64(cell.lit)
	switch s.dir {
	case DirUp:
		// Back view: softer key light, reversed side modulation and distinct folds.
		lit -= 0.12
		lit += float64(cell.u) * 0.12
	case DirDown:
		lit -= float64(cell.u) * 0.05
	default:
		if s.side {
			lit += 0.07
		}
	}
	if s.recipe.Wear.Kind == "faded" {
		lit = lit*0.75 + 0.04
	}

	// Folds apply to cloth/leather garment cells, not metal trim.
	if cell.ramp == 0 || cell.ramp == 2 {
		if isCloth || kind == "leather" {
			if cell.region == regTorso || cell.region == regCape || cell.region == regLeg ||
				cell.region == regSleeve || cell.region == regBib || cell.region == regPack {
				lit += s.foldField(x, y, cell)
			}
		}
	}

	lit -= s.aoField(cell)

	// Material micro-texture. Trim uses its token kind (metal glint, leather grain).
	textureKind := kind
	if cell.ramp == 1 {
		textureKind = ramp.kind
		if textureKind == "" {
			textureKind = "cloth"
		}
	}
	if textureKind == "cloth" || textureKind == "ivory" || textureKind == "city" ||
		textureKind == "leather" || textureKind == "chain" || textureKind == "steel" ||
		textureKind == "iron" || textureKind == "brass" || textureKind == "gold" || textureKind == "wood" {
		lit += s.textureDelta(x, y, cell, ramp, cell.ramp)
	}

	lit += s.wearDelta(x, y, cell)

	useSpec := metal || ramp.hasSpec
	return ramp.tone(lit, useSpec)
}

// paintOuterInk turns the outer ring of a sprite into the provided ink color.
// radius is in real pixels (2 = one logical cell on the 128x160 canvas).
func paintOuterInk(im *image.NRGBA, radius int, ink color.RGBA) {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	stride := im.Stride
	pix := im.Pix
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := y*stride + x*4
			if pix[o+3] == 0 {
				continue
			}
			edgePix := false
		scan:
			for dy := -radius; dy <= radius; dy++ {
				yy := y + dy
				for dx := -radius; dx <= radius; dx++ {
					xx := x + dx
					if xx < 0 || yy < 0 || xx >= w || yy >= h || pix[yy*stride+xx*4+3] == 0 {
						edgePix = true
						break scan
					}
				}
			}
			if edgePix {
				pix[o], pix[o+1], pix[o+2], pix[o+3] = ink.R, ink.G, ink.B, 255
			}
		}
	}
}

// gearColorHelpers used by trim pass to paint deterministic ramp stops.
func (s *gearStyle) paintRamp(colors []color.NRGBA, w, x, y int, ramp gearRamp, tone int) {
	if x < 0 || y < 0 || x >= w {
		return
	}
	i := y*w + x
	if i < 0 || i >= len(colors) {
		return
	}
	switch tone {
	case 0:
		colors[i] = ramp.deep
	case 1:
		colors[i] = ramp.shadow
	case 2:
		colors[i] = ramp.mid
	case 3:
		colors[i] = ramp.highlight
	default:
		if ramp.hasSpec {
			colors[i] = ramp.specular
		} else {
			colors[i] = ramp.highlight
		}
	}
}

func (s *gearStyle) paintRampShaded(colors []color.NRGBA, w, x, y int, ramp gearRamp, cell gearCell) {
	lit := float64(cell.lit) - s.aoField(cell)
	col := ramp.tone(lit, ramp.isMetal())
	s.paintColor(colors, w, x, y, col)
}

func (s *gearStyle) paintColor(colors []color.NRGBA, w, x, y int, c color.NRGBA) {
	if x < 0 || y < 0 || x >= w {
		return
	}
	i := y*w + x
	if i >= 0 && i < len(colors) {
		colors[i] = c
	}
}

var _ = math.Pi
