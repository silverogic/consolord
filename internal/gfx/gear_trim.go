package gfx

import (
	"image/color"
	"math"
)

// applyMaskTrims converts basic garment bands into trim-ramp regions before
// shading so they get their own material response (brass sheen, leather grain).
func (g *gearCanvas) applyMaskTrims(style *gearStyle) {
	r := g.recipe
	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			idx := y*g.w + x
			if !g.cells[idx].present {
				continue
			}
			c := &g.cells[idx]
			switch c.region {
			case regSleeve:
				if c.t > 0.86 {
					c.ramp = 1
					c.region = regCuff
				}
			case regGlove:
				if c.t < 0.17 {
					c.ramp = 1
					c.region = regCuff
				}
			case regBoot:
				if c.t < 0.20 {
					c.ramp = 1
					c.region = regCuff
				}
			case regLeg:
				if c.t > 0.94 && (r.Trims.Hem || r.Trims.Cuffs) {
					c.ramp = 1
					c.region = regHem
				}
			case regCape:
				if c.t < 0.055 && absF(float64(c.u)) < 0.5 {
					c.ramp = 1
					c.region = regCollar
				} else if c.t > 0.955 {
					c.ramp = 1
					c.region = regHem
				}
			case regShoulder:
				// Pauldron rim ring gets trim later in detail pass.
			}
		}
	}
}

func inBand(t float64, bands []float64, tol float64) bool {
	for _, b := range bands {
		if math.Abs(t-b) <= tol {
			return true
		}
	}
	return false
}

func (g *gearCanvas) applyDetailTrims(style *gearStyle, colors []color.NRGBA, has []bool) {
	r := g.recipe
	trims := r.Trims
	pattern := r.Pattern
	dir := g.dir
	side := g.side

	rivets := trims.Rivets || pattern.Kind == "rivets"
	lacing := recipeHasLacing(r)
	stole := recipeHasStole(r)
	buttons := trims.Buttons
	pockets := trims.Pockets
	patternRamp := style.trim
	if style.hasPattern {
		patternRamp = style.patternRmp
	}
	shapeRamp := style.trim

	for y := 0; y < g.h; y++ {
		for x := 0; x < g.w; x++ {
			idx := y*g.w + x
			if !has[idx] {
				continue
			}
			cell := g.cells[idx]
			u, t := float64(cell.u), float64(cell.t)
			au := math.Abs(u)

			// --- Pattern fills -------------------------------------------------
			if pattern.Kind == "stripe" {
				repeat := pattern.Repeat
				if repeat <= 0 {
					repeat = 4
				}
				phase := (u + 1) * 0.5 * float64(repeat)
				if int(math.Floor(phase))%2 == 0 {
					style.paintRampShaded(colors, g.w, x, y, patternRamp, cell)
				}
			} else if pattern.Kind == "checker" {
				scale := pattern.Scale
				if scale <= 0 {
					scale = 2
				}
				if ((x/scale)+(y/scale))%2 == 0 {
					style.paintRampShaded(colors, g.w, x, y, patternRamp, cell)
				}
			} else if pattern.Kind == "trim_bands" {
				bands := pattern.Bands
				if len(bands) == 0 {
					bands = []float64{0.18, 0.86}
				}
				w := pattern.Width
				if w <= 0 {
					w = 2
				}
				tol := 0.012 * float64(w+1)
				if inBand(t, bands, tol) {
					style.paintRampShaded(colors, g.w, x, y, patternRamp, cell)
				}
			} else if pattern.Kind == "embroidery" {
				nearEdge := t < 0.17 || t > 0.83
				border := au > 0.62 && t > 0.18 && t < 0.82
				if (nearEdge || border) && x%3 == 0 && y%3 == 0 {
					style.paintRamp(colors, g.w, x, y, patternRamp, 4)
				}
			}

			// --- Stole cross / edge motif -------------------------------------
			if cell.region == regStole && dir == DirDown && !side {
				for _, c := range []float64{-0.34, 0.34} {
					if math.Abs(u-c) < 0.12 {
						if math.Abs(t-0.29) < 0.028 && math.Abs(u-c) <= 0.085 {
							style.paintRamp(colors, g.w, x, y, style.trim, 4)
						}
						if math.Abs(u-c) < 0.035 && t > 0.235 && t < 0.345 {
							style.paintRamp(colors, g.w, x, y, style.trim, 4)
						}
					}
				}
			}

			// --- Belt buckle ---------------------------------------------------
			if cell.region == regBelt && !side && dir == DirDown && au < 0.16 {
				style.paintRamp(colors, g.w, x, y, style.trim, 4)
			}

			// --- Buttons -------------------------------------------------------
			if buttons && !side && dir == DirDown && (cell.region == regTorso || cell.region == regBib) {
				row := (t - 0.14) / 0.16
				if row >= 0 && row < 4.2 {
					frac := row - math.Floor(row)
					if math.Abs(frac-0.5) < 0.11 {
						buttonU := 0.0
						if au < 0.10 {
							style.paintRamp(colors, g.w, x, y, style.trim, 4)
						}
						_ = buttonU
					}
				}
			}

			// --- Bib pocket seam + strap buttons -------------------------------
			if cell.region == regBib && !side && dir == DirDown {
				if math.Abs(t-0.44) < 0.024 && au > 0.14 && au < 0.36 {
					style.paintRamp(colors, g.w, x, y, style.primary, 1)
				}
			}
			if (cell.region == regBib || cell.region == regStrap) && !side && dir == DirDown {
				if ((math.Abs(t-0.23) < 0.035 && math.Abs(au-0.43) < 0.08) ||
					(math.Abs(t-0.17) < 0.035 && math.Abs(au-0.43) < 0.08)) {
					style.paintRamp(colors, g.w, x, y, style.trim, 4)
				}
			}

			// --- Pockets -------------------------------------------------------
			if pockets && !side && dir == DirDown && cell.region == regTorso {
				if math.Abs(t-0.60) < 0.022 && au > 0.30 && au < 0.60 {
					style.paintRamp(colors, g.w, x, y, style.primary, 1)
				}
				if math.Abs(t-0.63) < 0.018 && au > 0.32 && au < 0.58 {
					style.paintRamp(colors, g.w, x, y, style.primary, 3)
				}
			}

			// --- Rivets --------------------------------------------------------
			if rivets {
				bands := pattern.Bands
				if len(bands) == 0 {
					bands = []float64{0.18, 0.62}
				}
				if cell.region == regTorso &&
					inBand(t, bands, 0.026) &&
					au < 0.86 &&
					(x%3 == 0) {
					style.paintRamp(colors, g.w, x, y, style.trim, 4)
				}
				if cell.region == regShoulder && (x+y)%3 == 0 {
					style.paintRamp(colors, g.w, x, y, style.trim, 4)
				}
				if cell.region == regHem && x%4 == 0 {
					style.paintRamp(colors, g.w, x, y, style.trim, 4)
				}
			}

			// --- Back lacing (DirUp distinct back detail) ----------------------
			if lacing && dir == DirUp && !side &&
				(cell.region == regTorso || cell.region == regBib || cell.region == regCape) &&
				t > 0.14 && t < 0.82 && au < 0.42 {
				span := (t - 0.14) / 0.085
				frac := span - math.Floor(span)
				spread := (frac - 0.5) * 0.42
				if math.Abs(u-spread) < 0.065 || math.Abs(u+spread) < 0.065 {
					style.paintRamp(colors, g.w, x, y, style.trim, 3)
				}
			}

			// --- Back detail variants -----------------------------------------
			if dir == DirUp && !side {
				switch r.BackDetail {
				case "tabard":
					if (cell.region == regTorso || cell.region == regBib) && t > 0.16 && t < 0.86 && au < 0.34 {
						if cell.ramp != 1 {
							style.paintRampShaded(colors, g.w, x, y, style.accentOrPrimary(), cell)
						}
					}
				case "split":
					if cell.region == regTorso && t > 0.55 && t < 0.92 && au < 0.10 {
						style.paintRamp(colors, g.w, x, y, style.primary, 0)
					}
				}
			}

			// --- Emblem stencil (2-colour, readable at 72px) -------------------
			if r.Emblem != "" && r.Emblem != "none" && !side &&
				(dir == DirDown || dir == DirUp) &&
				(cell.region == regTorso) && cell.ramp != 1 &&
				t > 0.16 && t < 0.54 && au < 0.44 {
				if emblemAt(r.Emblem, u, t) {
					style.paintRampShaded(colors, g.w, x, y, shapeRamp, cell)
				}
			}

			// --- Pauldron trim band --------------------------------------------
			if cell.region == regShoulder {
				// Handled by geometry disc; add trim rim on lower rim cells.
				if y > 0 && g.cells[(y-1)*g.w+x].region != regShoulder {
					// top rim highlight
				}
			}
			_ = stole
		}
	}
}

func (s *gearStyle) accentOrPrimary() gearRamp {
	if s.hasAccent {
		return s.accent
	}
	return s.primary
}

// emblemAt evaluates a compact 2-colour emblem stencil in normalized chest coords.
func emblemAt(kind string, u, t float64) bool {
	t0 := 0.33
	du := u
	dt := t - t0
	switch kind {
	case "cross":
		return (math.Abs(du) < 0.065 && math.Abs(dt) < 0.13) ||
			(math.Abs(dt) < 0.038 && math.Abs(du) < 0.19)
	case "lion":
		return math.Abs(du)*1.35+math.Abs(dt)*1.0 < 0.21 && math.Abs(du)*0.8+math.Abs(dt) > 0.06
	case "anchor":
		return (math.Abs(du) < 0.055 && math.Abs(dt) < 0.13) ||
			(math.Abs(dt-0.12) < 0.038 && math.Abs(du) < 0.17) ||
			(math.Abs(math.Hypot(du, dt+0.14)-0.07) < 0.035)
	case "sheaf":
		if math.Abs(dt) > 0.14 || math.Abs(du) > 0.24 {
			return false
		}
		return math.Abs(du) < 0.045 ||
			math.Abs(du-dt*0.8) < 0.045 ||
			math.Abs(du+dt*0.8) < 0.045
	case "star":
		r := math.Hypot(du, dt)
		if r > 0.16 || r < 0.035 {
			return false
		}
		ang := math.Atan2(dt, du)
		return r > 0.09 || math.Abs(math.Cos(ang*2.5)) > 0.55
	case "book":
		if math.Abs(du) > 0.17 || math.Abs(dt) > 0.12 {
			return false
		}
		if math.Abs(du) < 0.035 {
			return true
		}
		return math.Abs(math.Abs(du)-0.15) < 0.03 || math.Abs(math.Abs(dt)-0.11) < 0.03
	}
	return false
}
