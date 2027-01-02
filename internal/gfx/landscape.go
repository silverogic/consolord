package gfx

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/ui"
)

type groundArt struct{ grass, stone, earth, river *image.RGBA }

func loadGround() (groundArt, error) {
	var g groundArt
	for name, slot := range map[string]**image.RGBA{"grass": &g.grass, "stone": &g.stone, "earth": &g.earth, "river": &g.river} {
		raw, err := assetsFS.ReadFile("assets/sprites/scenery/" + name + ".png")
		if err != nil {
			return g, err
		}
		im, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return g, err
		}
		*slot = image.NewRGBA(im.Bounds())
		draw.Draw(*slot, im.Bounds(), im, image.Point{}, draw.Src)
	}
	return g, nil
}

// Interpolate four terrain samples between tile centres. The diagonal sample
// rounds inside corners without moving the walkable centre of any cell.
func terrainWeight(tm *game.TileMap, x, y int, water bool) int {
	tx, ty := (x+16)/32-1, (y+16)/32-1
	u, v := (x+16)%32, (y+16)%32
	sample := func(i, j int) int {
		c := tm.BaseAt(i, j)
		if water && (c == '~' || c == '=') || !water && (c == '.' || c == '_' || c == ':') {
			return 1
		}
		return 0
	}
	return (sample(tx, ty)*(32-u)+sample(tx+1, ty)*u)*(32-v) + (sample(tx, ty+1)*(32-u)+sample(tx+1, ty+1)*u)*v
}

func (g groundArt) bake(tm *game.TileMap, wild bool, city string) *ebiten.Image {
	road := g.stone
	if wild {
		road = g.earth
	}
	underground := wild && (city == "eisenberg" || city == "winchester")
	out := image.NewRGBA(image.Rect(0, 0, tm.Width*32, tm.Height*32))
	for y := 0; y < out.Rect.Dy(); y++ {
		for x := 0; x < out.Rect.Dx(); x++ {
			noise := tileHash(x/3, y/3)%94 - 47
			w := terrainWeight(tm, x, y, true) + noise
			p := terrainWeight(tm, x, y, false) + noise
			tex := g.grass
			shade := 100
			switch {
			case w > 490:
				tex = g.river
				if w < 630 {
					shade = 125
				} else if w < 740 {
					shade = 86
				}
			case w > 350:
				tex = g.earth
				shade = 76
			case w > 270:
				shade = 77
			case p > 540:
				tex = road
			case p > 450:
				tex = g.earth
				shade = 93
			case p > 390:
				shade = 85
			}
			u, v := x%256, y%256
			if u >= 128 {
				u = 255 - u
			}
			if v >= 128 {
				v = 255 - v
			}
			c := tex.RGBAAt(u, v)
			if wild && tex == g.grass {
				c.R = uint8(int(c.R) * 75 / 100)
				c.G = uint8(int(c.G) * 83 / 100)
				c.B += 10
			}
			if shade != 100 {
				c.R = uint8(min(255, int(c.R)*shade/100))
				c.G = uint8(min(255, int(c.G)*shade/100))
				c.B = uint8(min(255, int(c.B)*shade/100))
			}
			if underground {
				tx, ty := x/32, y/32
				wall := tm.BaseAt(tx, ty) == '#'
				if city == "winchester" {
					c = g.stone.RGBAAt(u, v)
				} else {
					c = g.earth.RGBAAt(u, v)
				}
				l := int(c.R)/3 + noise/8
				if wall {
					l = int(g.stone.RGBAAt(u, v).R) / 5
					if tm.BaseAt(tx, ty+1) != '#' {
						if y%32 < 10 {
							l += 40
						} else {
							l -= 12
						}
					}
				} else if tm.BaseAt(tx, ty-1) == '#' && y%32 < 12 {
					l -= 19
				}
				l = max(10, l)
				if city == "winchester" {
					c = color.RGBA{uint8(l * 3 / 4), uint8(l + 6), uint8(l + 15), 255}
				} else {
					c = color.RGBA{uint8(l + 16), uint8(l + 5), uint8(l), 255}
				}
			}
			out.SetRGBA(x, y, c)
		}
	}
	return ebiten.NewImageFromImage(out)
}

// Decorations live on the static terrain layer and never block movement.
func dressGround(dst *ebiten.Image, tm *game.TileMap, props map[string]*ebiten.Image) {
	for y, row := range tm.Tiles {
		for x, c := range row {
			h := tileHash(x, y)
			px, py := float32(x*32+16), float32(y*32+16)
			switch c {
			case 'U':
				for _, r := range []float32{73, 66, 47} {
					vector.StrokeCircle(dst, px, py, r, 3, ui.ColPlazaRingDark, false)
					vector.StrokeCircle(dst, px, py, r-2, 1, ui.ColPlazaRingLight, false)
				}
			case '=', '~':
				if c == '=' {
					for _, edge := range []float32{-15, 12} {
						vector.DrawFilledRect(dst, px+edge, py-16, 3, 32, ui.ColBridgeRail, false)
						vector.DrawFilledRect(dst, px+edge-1, py-14, 5, 5, ui.ColBridgePost, false)
					}
					continue
				}
			case ',', '.':
			default:
				continue
			}
			nearWater := false
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, -1}, {0, 1}} {
				if tm.BaseAt(x+d[0], y+d[1]) == '~' {
					nearWater = true
					break
				}
			}
			id := "flowers"
			size := float64(10 + h%8)
			if nearWater && c != '~' && h%3 != 0 {
				id = "reeds"
				size = 21 + float64(h%10)
			} else if c != ',' || h%8 != 1 {
				continue
			}
			sp := props[id]
			if sp == nil {
				continue
			}
			op := newPixelDrawOptions()
			s := snapPixelScale(size, float64(sp.Bounds().Dy()), false)
			op.GeoM.Scale(s, s)
			op.GeoM.Translate(snapPixel(float64(px)-float64(sp.Bounds().Dx())*s/2), snapPixel(float64(py)-float64(sp.Bounds().Dy())*s/2))
			snapGeoMTranslation(&op.GeoM)
			dst.DrawImage(sp, op)
		}
	}
}

func drawRipples(dst *ebiten.Image, tm *game.TileMap, camX, camY, scale float64, tick int) {
	b := dst.Bounds()
	for y, row := range tm.BaseTiles {
		for x, c := range row {
			if c != '~' {
				continue
			}
			h := tileHash(x, y)
			phase := (tick/10 + h) % 12
			if phase >= 6 {
				continue
			}
			px := float32(b.Min.X) + float32((float64(x*8+2+h%4)-camX)*scale)
			py := float32(b.Min.Y) + float32((float64(y*8+2+h/7%4)-camY)*scale)
			r := float32(1 + min(phase, 5-phase)*2)
			vector.DrawFilledRect(dst, px-r, py, r*2, 1, ui.ColRippleLight, false)
			if phase == 2 {
				vector.DrawFilledRect(dst, px, py-2, 1, 5, ui.ColRippleGlint, false)
			}
		}
	}
}

func regionalProp(id string, e *game.Engine, x, y int) string {
	h := tileHash(x, y)
	if e.Zone == game.ZoneTown {
		switch id {
		case "fountain":
			return "statue"
		case "crates":
			if e.CityID == "bruges" {
				return "nets"
			}
			if e.CityID == "eisenberg" {
				return "orecart"
			}
		case "barrel":
			if e.CityID == "alderbury" {
				return "fruit"
			}
		}
		return id
	}
	if e.Zone != game.ZoneWilds {
		return id
	}
	switch e.CityID {
	case "eisenberg":
		switch id {
		case "crates":
			return "orecart"
		case "boulder":
			if h%3 == 0 {
				return "rocks"
			}
			return "crystal"
		case "ruin_pillar":
			return "pithead"
		}
	case "winchester":
		switch id {
		case "lantern":
			return "candles"
		case "ruin_pillar":
			if h%2 == 0 {
				return "column"
			}
			return "sarcophagus"
		case "boulder":
			return "grave"
		}
	case "bruges":
		switch id {
		case "stump":
			return "driftwood"
		case "crates":
			return "nets"
		case "boulder":
			return "driftwood"
		case "mushrooms":
			return "shells"
		case "ruin_pillar":
			return "column"
		}
	}
	return id
}

func drawArena(dst *ebiten.Image, tiles map[string]*ebiten.Image, e *game.Engine, x, y, w, h int) {
	n := "town"
	if e.CityID == "bruges" {
		n = "harbor"
	} else if e.CityID == "eisenberg" {
		n = "forge"
	}
	if e.Zone == game.ZoneWilds {
		n = "fields"
		switch e.CityID {
		case "alderbury":
			n = "forest"
		case "winchester":
			n = "crypt"
		case "bruges":
			n = "coast"
		case "eisenberg":
			n = "cave"
		}
	}
	im := tiles["art_"+n]
	if im == nil {
		return
	}
	op := newPixelDrawOptions()
	op.GeoM.Scale(float64(w)/570, float64(h)/146)
	op.GeoM.Translate(float64(x), float64(y))
	snapGeoMTranslation(&op.GeoM)
	if e.Time == game.TimeNight {
		op.ColorScale.Scale(.48, .56, .78, 1)
	}
	dst.DrawImage(im, op)
}

func meleeDisplacement(p float64) float64 {
	switch {
	case p < .3:
		return -12 * p / .3
	case p < .5:
		return -12 + 162*(p-.3)/.2
	case p < .6:
		return 150
	default:
		return 150 * (1 - p) / .4
	}
}
func lightWindows(dst *ebiten.Image, id string, x, y, w, h float32, tick int) {
	m, _ := BuildingMetaFor(id)
	lightWindowsMeta(dst, m, id, x, y, w, h, tick)
}

// lightWindowsMeta draws the night window panes + glow for a resolved
// variant metadata set (R1: city/variant aware).
func lightWindowsMeta(dst *ebiten.Image, m BuildingMeta, id string, x, y, w, h float32, tick int) {
	// Window glow anchors live in the building metadata table so sprite
	// swaps only require updating building_meta.go, not this function.
	// x,y is the sprite's bottom-left ground point; WindowPoint.V is measured
	// from the TOP of the sprite, so the pane centre sits at y-h+h*V.
	pts := []WindowPoint{{0.5, 0.36, 0, 0}}
	if len(m.WindowPoints) > 0 {
		pts = m.WindowPoints
	} else if legacy, ok := BuildingMetaFor(id); ok && len(legacy.WindowPoints) > 0 {
		pts = legacy.WindowPoints
	}
	for _, pt := range pts {
		cx := x + w*float32(pt.U)
		cy := y - h + h*float32(pt.V)
		// Warm lit pane behind the glow so the window reads "occupied" at
		// night, sized to the painted window via the meta W/H fractions.
		pw, ph := w*float32(pt.W), h*float32(pt.H)
		if pw <= 0 {
			pw = w * 0.07
		}
		if ph <= 0 {
			ph = h * 0.09
		}
		vector.DrawFilledRect(dst, cx-pw/2, cy-ph/2, pw, ph, color.RGBA{0xF2, 0xB4, 0x5C, 190}, false)
		drawGlow(dst, cx, cy, tick, true)
	}
}

func drawBattleForeground(dst *ebiten.Image, props map[string]*ebiten.Image, e *game.Engine, x, y, w, h, tick int) {
	ids := [2]string{"barrel", "planter"}
	if e.Zone == game.ZoneWilds {
		switch e.CityID {
		case "alderbury":
			ids = [2]string{"flowers", "stump"}
		case "bruges":
			ids = [2]string{"nets", "shells"}
		case "eisenberg":
			ids = [2]string{"rocks", "crystal"}
		case "winchester":
			ids = [2]string{"candles", "grave"}
		}
	}
	for i, id := range ids {
		sp := props[id]
		if sp == nil {
			continue
		}
		op := newPixelDrawOptions()
		s := snapPixelScale(64, float64(sp.Bounds().Dx()), false)
		op.GeoM.Scale(s, s)
		op.GeoM.Translate(snapPixel(float64(x+10+i*(w-84))), snapPixel(float64(y+h-2)-float64(sp.Bounds().Dy())*s))
		snapGeoMTranslation(&op.GeoM)
		op.ColorScale.Scale(.66, .67, .72, 1)
		dst.DrawImage(sp, op)
	}
	for i := 0; i < 19; i++ {
		px := x + 5 + (tileHash(i, 15)+tick/3)%(w-10)
		py := y + 8 + (tileHash(i, 93)+tick/5)%(h-22)
		vector.DrawFilledRect(dst, float32(px), float32(py), 2, 2, ui.ColMoteBattle, false)
	}
}

func combatShadow(dst *ebiten.Image, x, y float64) {
	for i := -7; i <= 7; i++ {
		r := float32(math.Sqrt(float64(49-i*i)) * 9)
		vector.DrawFilledRect(dst, float32(x)-r, float32(y)+float32(i), 2*r, 1, ui.ColCombatShadow, false)
	}
}
