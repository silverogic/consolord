package gfx

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/silverogic/consolord/internal/game"
)

const HDTilePx = 32

func tileHash(x, y int) int {
	v := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	v ^= v >> 16
	v *= 0x7feb352d
	return int((v ^ (v >> 15)) & 0x7fffffff)
}

func detailTile(dst *ebiten.Image, tm *game.TileMap, x, y int, key string, frame int) {
	h := tileHash(x, y)
	px, py := float32(x*32), float32(y*32)
	dot := func(u, v, w, l int, c color.RGBA) {
		vector.DrawFilledRect(dst, px+float32(u), py+float32(v), float32(w), float32(l), c, false)
	}
	water := tm.BaseAt(x, y) == '~'
	if water {
		if phase := (h + frame) % 6; phase < 3 {
			u, v := 4+h%20, 5+h/23%21
			dot(u-phase, v, 3+phase*2, 1, color.RGBA{140, 191, 198, 210})
			if phase == 1 {
				dot(u+1, v-2, 1, 5, color.RGBA{190, 222, 229, 235})
			}
		}
	} else if key == "grass" || key == "grass_flower" {
		u, v := 4+h%23, 4+h/29%24
		dot(u, v, 4, 2, color.RGBA{22, 50, 17, 115})
		dot(u+2, v-2, 1, 3, color.RGBA{112, 139, 45, 160})
		if h%9 == 1 {
			dot(u+1, v-3, 3, 2, color.RGBA{231, 165, 99, 244})
		}
		return
	} else if key != "dirt_path" && key != "plaza" && key != "cobble" {
		return
	}
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= tm.Width || ny >= tm.Height {
			continue
		}
		n := tm.BaseAt(nx, ny)
		c := color.RGBA{48, 78, 26, 136}
		if water {
			if n == '~' || n == '=' {
				continue
			}
			c = color.RGBA{12, 27, 29, 108}
		} else if n != ',' && n != '^' && n != 'r' && n != 'u' {
			continue
		}
		for i := 0; i < 32; i += 4 {
			depth := 2 + tileHash(h, i)%5
			u, v, w, l := i, 0, 4, depth
			if d[0] != 0 {
				u, v, w, l = 0, i, depth, 4
			}
			if d[0] > 0 {
				u = 32 - w
			}
			if d[1] > 0 {
				v = 32 - l
			}
			dot(u, v, w, l, c)
		}
	}
}

func drawGlow(dst *ebiten.Image, x, y float32, tick int, dark bool) {
	a := uint8(5)
	if dark {
		a = 17
	}
	for i := 1; i <= 7; i++ {
		r := float32(i) * (5 + float32(math.Sin(float64(tick)*.09))*.35)
		vector.DrawFilledCircle(dst, x, y, r, color.RGBA{a, a * 2 / 3, a / 4, a}, false)
	}
}

func drawMotes(dst *ebiten.Image, tick int, night bool) {
	b := dst.Bounds()
	for i := 0; i < 32; i++ {
		h := tileHash(i, 42)
		t := float64(tick)/60 + float64(i)
		x := b.Min.X + (h+tick/(3+i%5))%b.Dx()
		y := b.Min.Y + (h/37+tick/(5+i%6))%b.Dy()
		c := color.RGBA{107, 89, 65, 114}
		if night {
			a := uint8(120 + 105*math.Sin(t*2))
			c = color.RGBA{a, a, a / 3, a}
		}
		vector.DrawFilledRect(dst, float32(x), float32(y)+float32(math.Sin(t))*7, 3, 2, c, false)
	}
}

// RenderHDTilemapGPU renders the entire active map terrain directly on GPU using
// crisp 32x32 HD medieval pixel-art tiles (4x higher resolution than the legacy 8x8 ground).
func RenderHDTilemapGPU(dst *ebiten.Image, e *game.Engine, tiles map[string]*ebiten.Image, animFrame int, ground ...*ebiten.Image) {
	if dst == nil || e == nil || e.Map == nil || len(tiles) == 0 {
		return
	}
	tm := e.Map
	isWilds := e.Zone == game.ZoneWilds
	isCave := isWilds && (e.CityID == "eisenberg" || e.CityID == "winchester")
	isTavern := e.Zone == game.ZoneTavern
	isChapel := e.Zone == game.ZoneChapel

	dst.Fill(color.RGBA{0x18, 0x15, 0x12, 0xFF})

	// Subtle atmospheric Day/Night color tint
	var cr, cg, cb float32 = 1.0, 1.0, 1.0
	if !isTavern && !isChapel {
		switch e.Time {
		case game.TimeMorning:
			cr, cg, cb = 1.03, 0.99, 0.94
		case game.TimeEvening:
			cr, cg, cb = 1.06, 0.90, 0.78
		case game.TimeNight:
			cr, cg, cb = 0.42, 0.53, 0.78
		}
	}

	land := len(ground) > 0 && ground[0] != nil && !isTavern && !isChapel
	if land {
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.Scale(cr, cg, cb, 1)
		dst.DrawImage(ground[0], op)
	}
	waterKey := "water1"
	if (animFrame/2)%2 == 1 {
		waterKey = "water2"
	}

	for ty := 0; ty < tm.Height; ty++ {
		row := tm.Tiles[ty]
		for tx := 0; tx < len(row); tx++ {
			ch := row[tx]
			base := tm.BaseAt(tx, ty)

			var key string
			switch {
			case isTavern:
				if base == '#' {
					key = "wall"
				} else {
					key = "tavern_floor"
				}
			case isChapel:
				if base == '#' {
					key = "wall"
				} else {
					key = "chapel_floor"
				}
			default:
				switch base {
				case '#':
					if isCave {
						key = "cave_wall"
					} else {
						key = "wall"
					}
				case ':':
					key = "cliff"
				case '_':
					key = "stairs"
				case '"':
					key = "wheat"
				case '~':
					key = waterKey
				case '=':
					key = "bridge"
				case ',', '^', 'r', 'u':
					if tileHash(tx, ty)%7 == 0 {
						key = "grass_flower"
					} else {
						key = "grass"
					}
				default:
					if isCave {
						key = "cave_floor"
					} else if isWilds {
						key = "dirt_path"
					} else if (tx+ty)%2 == 0 && (ch == '.' || ch == '@' || ch == 'M' || ch == 'U' || ch == 'N') {
						key = "plaza"
					} else {
						key = "cobble"
					}
				}
			}

			// Crisp HD autotiled medieval stone wall: unified 8px ashlar courses with
			// continuous vertical coping rails and mitered inner corners so vertical
			// runs, corners, and T-junctions join without hard cuts.
			if base == '#' && key == "wall" {
				mask := WallConnMask(tm, tx, ty)
				diag := WallDiagMask(tm, tx, ty)
				wt := defaultWallDoorCache.wallTile(mask, diag, tileHash(tx, ty)%4)
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterNearest
				op.GeoM.Translate(float64(tx*HDTilePx), float64(ty*HDTilePx))
				op.ColorScale.Scale(cr, cg, cb, 1.0)
				dst.DrawImage(wt, op)
				continue
			}

			tileImg := tiles[key]
			if tileImg == nil {
				tileImg = tiles["grass"]
			}
			if land && (isCave && base == '#' || base == '.' || base == ',' || base == '~') {
				tileImg = nil
			}
			if tileImg != nil {
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterNearest
				op.GeoM.Translate(float64(tx*HDTilePx), float64(ty*HDTilePx))
				op.ColorScale.Scale(cr, cg, cb, 1.0)
				dst.DrawImage(tileImg, op)
				if !land && !isTavern && !isChapel {
					detailTile(dst, tm, tx, ty, key, animFrame)
				}
			}

			// Grounded contact shadow cast by adjacent north/west stone walls onto walkable ground
			if !isCave && base != '#' {
				px, py := float32(tx*HDTilePx), float32(ty*HDTilePx)
				if ty > 0 && tm.BaseAt(tx, ty-1) == '#' {
					vector.DrawFilledRect(dst, px, py, HDTilePx, 2, color.RGBA{0x14, 0x0E, 0x0A, 0x6E}, false)
					vector.DrawFilledRect(dst, px, py+2, HDTilePx, 3, color.RGBA{0x14, 0x0E, 0x0A, 0x3C}, false)
					vector.DrawFilledRect(dst, px, py+5, HDTilePx, 3, color.RGBA{0x14, 0x0E, 0x0A, 0x1A}, false)
				}
				if tx > 0 && tm.BaseAt(tx-1, ty) == '#' {
					vector.DrawFilledRect(dst, px, py, 2, HDTilePx, color.RGBA{0x14, 0x0E, 0x0A, 0x48}, false)
					vector.DrawFilledRect(dst, px+2, py, 2, HDTilePx, color.RGBA{0x14, 0x0E, 0x0A, 0x1E}, false)
				}
			}

			// Subtle recessed stone threshold apron beneath building doorways
			if ch == 'T' || ch == 'A' || ch == 'F' || ch == 'H' || ch == 'D' || ch == 'V' {
				px, py := float32(tx*HDTilePx), float32(ty*HDTilePx)
				vector.DrawFilledRect(dst, px-4, py+HDTilePx-8, HDTilePx+8, 10, color.RGBA{0x14, 0x0E, 0x0A, 0x4A}, false)
				vector.DrawFilledRect(dst, px+3, py+HDTilePx-6, HDTilePx-6, 5, color.RGBA{0x96, 0x8A, 0x76, 0xCC}, false)
				vector.DrawFilledRect(dst, px+4, py+HDTilePx-6, HDTilePx-8, 1, color.RGBA{0xB8, 0xAC, 0x94, 0xCC}, false)
				vector.StrokeRect(dst, px+3, py+HDTilePx-6, HDTilePx-6, 5, 1, color.RGBA{0x23, 0x1B, 0x17, 0xAA}, false)
			}

			// Draw HD stone gatehouse archway with recessed passage and folded oak gate leaves
			// on interconnected road gates ('>'/'<' pierce vertical walls, '1'/'2' horizontal ones).
			if ch == '>' || ch == '<' || ch == '1' || ch == '2' {
				horiz := WallConnMask(tm, tx, ty)&(WallConnE|WallConnW) != 0
				gt := defaultWallDoorCache.gateTile(horiz)
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterNearest
				op.GeoM.Translate(float64(tx*HDTilePx), float64(ty*HDTilePx))
				op.ColorScale.Scale(cr, cg, cb, 1.0)
				dst.DrawImage(gt, op)
			}
		}
	}
}
