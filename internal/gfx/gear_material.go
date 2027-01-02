package gfx

import (
	"image/color"
	"math"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/ui"
)

// gearRamp is the expanded shade set used by the P1 layered generator.
// It keeps the canonical 4-step character ToneRamp (outline/shadow/mid/highlight)
// and adds optional Deep (fold/AO shade) and Specular (metal glint) stops.
// Every stop comes from the shared ui/data gear token library so palette QA can
// validate every rendered pixel deterministically.
type gearRamp struct {
	outline    color.NRGBA
	deep       color.NRGBA
	shadow     color.NRGBA
	mid        color.NRGBA
	highlight  color.NRGBA
	specular   color.NRGBA
	hasSpec    bool
	kind       string
	hasOutline bool
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func blendRGB(a, b color.NRGBA, t float64) color.NRGBA {
	return color.NRGBA{
		R: clampByte(float64(a.R)*(1-t) + float64(b.R)*t),
		G: clampByte(float64(a.G)*(1-t) + float64(b.G)*t),
		B: clampByte(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 0xFF,
	}
}

func gearDeepFallback(shadow color.NRGBA) color.NRGBA {
	// Warm deep shade, pulled toward the shared character ink instead of neutral black.
	return blendRGB(shadow, ui.ToNRGBA(ui.ColSpriteInk), 0.42)
}

func gearRampFromToken(token string) (gearRamp, bool) {
	if token == "" {
		return gearRamp{}, false
	}
	mr, ok := ui.GearToken(token)
	if !ok {
		return gearRamp{}, false
	}
	r := gearRamp{
		outline:   ui.ToNRGBA(ui.ColSpriteInk),
		shadow:    ui.ToNRGBA(mr.Shadow),
		mid:       ui.ToNRGBA(mr.Mid),
		highlight: ui.ToNRGBA(mr.Highlight),
		kind:      mr.Kind,
	}
	if mr.Deep.A != 0 {
		r.deep = ui.ToNRGBA(mr.Deep)
	} else {
		r.deep = gearDeepFallback(r.shadow)
	}
	if mr.Specular.A != 0 {
		r.specular = ui.ToNRGBA(mr.Specular)
		r.hasSpec = true
	}
	return r, true
}

func gearRampFromRamp(ramp [3]uint32, kind string) gearRamp {
	if ramp[0] == 0 && ramp[1] == 0 && ramp[2] == 0 {
		ramp = [3]uint32{0x512D29, 0x915339, 0xCD8050}
	}
	p := recipeRamp(ramp)
	r := gearRamp{
		outline:   p[0],
		shadow:    p[1],
		mid:       p[2],
		highlight: p[3],
		kind:      kind,
	}
	r.deep = gearDeepFallback(r.shadow)
	return r
}

func gearRampForRecipe(token string, ramp [3]uint32, fallbackKind string) gearRamp {
	if r, ok := gearRampFromToken(token); ok {
		if r.kind == "" {
			r.kind = fallbackKind
		}
		return r
	}
	return gearRampFromRamp(ramp, fallbackKind)
}

func (r gearRamp) stops() []color.NRGBA {
	out := []color.NRGBA{r.outline, r.deep, r.shadow, r.mid, r.highlight}
	if r.hasSpec {
		out = append(out, r.specular)
	}
	return out
}

func (r gearRamp) isMetal() bool {
	switch r.kind {
	case "steel", "iron", "brass", "gold", "chain":
		return true
	}
	return false
}

// tone maps a scalar light value to one of the ramp stops.
func (r gearRamp) tone(lit float64, useSpec bool) color.NRGBA {
	if lit < -0.44 {
		return r.deep
	}
	if lit < -0.14 {
		return r.shadow
	}
	if lit < 0.20 {
		return r.mid
	}
	if lit < 0.56 {
		return r.highlight
	}
	if useSpec && r.hasSpec {
		return r.specular
	}
	return r.highlight
}

func nextTone(r gearRamp, c color.NRGBA, metal bool) color.NRGBA {
	switch c {
	case r.deep:
		return r.shadow
	case r.shadow:
		return r.mid
	case r.mid:
		return r.highlight
	case r.highlight:
		if metal && r.hasSpec {
			return r.specular
		}
		return r.highlight
	default:
		return c
	}
}

// gearHash is a deterministic integer hash (no global rand/time) used for
// material grain, wear patches and fold phases.
func gearHash(seed uint32, x, y int) uint32 {
	h := seed*0x9E3779B1 + uint32(x)*0x85EBCA6B + uint32(y)*0xC2B2AE35
	h ^= h >> 16
	h *= 0x7FEB352D
	h ^= h >> 15
	h *= 0x846CA68B
	h ^= h >> 16
	return h
}

func recipeSeed(id string, extra int) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(id); i++ {
		h ^= uint32(id[i])
		h *= 16777619
	}
	if extra != 0 {
		h ^= uint32(extra) * 0x9E3779B1
	}
	return h
}

// materialForRole returns the MaterialSpec applying to a cell ramp role.
func (s *gearStyle) materialForRole(role uint8) data.MaterialSpec {
	switch role {
	case 1:
		return data.MaterialSpec{Kind: s.trim.kind}
	case 2:
		if s.recipe.AccentMat.Kind != "" && s.recipe.AccentMat.Kind != "none" {
			return s.recipe.AccentMat
		}
		return data.MaterialSpec{Kind: "cloth"}
	default:
		m := s.recipe.Material
		if m.Kind == "" || m.Kind == "none" {
			// Derive a useful default from the token/material kind.
			m.Kind = s.primary.kind
		}
		if m.Kind == "cloth" || m.Kind == "ivory" || m.Kind == "city" {
			if m.Weave == "" {
				m.Weave = "plain"
			}
		}
		if s.recipe.Pattern.Kind == "chainmail" {
			m.Kind = "chain"
		}
		return m
	}
}

func (s *gearStyle) effectiveKind(role uint8, ramp gearRamp) string {
	if role == 1 {
		if ramp.kind != "" {
			return ramp.kind
		}
		return "cloth"
	}
	mat := s.materialForRole(role)
	if mat.Kind != "" && mat.Kind != "none" {
		return mat.Kind
	}
	return ramp.kind
}

// textureDelta returns a deterministic light bias from the material micro-pattern.
func (s *gearStyle) textureDelta(x, y int, cell gearCell, ramp gearRamp, role uint8) float64 {
	mat := s.materialForRole(role)
	kind := s.effectiveKind(role, ramp)
	seed := s.seed ^ uint32(role+1)*0x9E3779B1
	switch kind {
	case "cloth", "ivory", "city":
		switch mat.Weave {
		case "twill":
			if ((x + y*2) & 3) < 2 {
				return 0.13
			}
			return -0.09
		case "herringbone":
			xx := x
			if (y/2)&1 == 1 {
				xx = 64 - x
			}
			if ((xx + y) & 3) < 2 {
				return 0.12
			}
			return -0.08
		case "quilted":
			if (x+y)%4 == 0 || (x-y+128)%4 == 0 {
				return -0.26
			}
			return 0.04
		default: // plain weave: alternating warp/weft cells
			if (x+y)&1 == 0 {
				return 0.075
			}
			return -0.075
		}
	case "leather":
		grain := mat.Grain
		if grain <= 0 {
			grain = 0.45
		}
		h := gearHash(seed, x, y)
		pct := int(h % 100)
		if pct < int(20+30*grain) {
			return -0.18
		}
		if pct > 92 {
			return 0.15
		}
		return 0
	case "chain":
		pitch := mat.Links
		if pitch < 2 {
			pitch = 2
		}
		row := y / pitch
		offset := 0
		if row&1 == 1 {
			offset = pitch / 2
		}
		hx := ((x + offset) % pitch + pitch) % pitch
		hy := y % pitch
		if hx == 0 && hy == 0 {
			return 0.46
		}
		if hx == 0 || hy == 0 {
			return -0.20
		}
		if hx == pitch/2 && hy == pitch/2 {
			return 0.14
		}
		return -0.05
	case "steel", "iron":
		sheen := mat.Sheen
		if sheen <= 0 {
			if kind == "steel" {
				sheen = 0.68
			} else {
				sheen = 0.42
			}
		}
		band := ((x + y*2) % 7 + 7) % 7
		if band == 0 && sheen > 0.30 {
			return 0.24 + 0.40*sheen
		}
		if band == 1 {
			return 0.22
		}
		if band == 2 {
			return 0.10
		}
		if band == 4 {
			return -0.11
		}
		return 0
	case "brass", "gold":
		band := ((x - y + 128) % 6 + 6) % 6
		if band == 0 {
			return 0.52
		}
		if band == 1 {
			return 0.18
		}
		if band == 4 {
			return -0.11
		}
		return 0.03
	case "wood":
		if y&1 == 0 {
			return 0.09
		}
		return -0.07
	}
	return 0
}

func (s *gearStyle) wearDelta(x, y int, cell gearCell) float64 {
	switch s.recipe.Wear.Kind {
	case "stained":
		amt := s.recipe.Wear.Amount
		if amt <= 0 {
			amt = 0.3
		}
		h := gearHash(s.seed^0x7a11, x/3, y/3)
		if float64(h%100)/100.0 < amt*0.45 {
			return -0.30
		}
		return 0
	case "patched":
		h := gearHash(s.seed^0x9d17, x/4, y/4)
		if h%5 == 0 {
			return 0.16
		}
		return 0
	case "frayed":
		if cell.t > 0.90 {
			h := gearHash(s.seed^0x11f3, x, y)
			if h&1 == 0 {
				return -0.28
			}
		}
		return 0
	}
	return 0
}

func absF(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
