package gfx

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/silverogic/consolord/internal/game"
)

const HDTilePx = 32

// RenderHDTilemapGPU renders the entire active map terrain directly on GPU using
// crisp 32x32 HD medieval pixel-art tiles (4x higher resolution than the legacy 8x8 ground).
func RenderHDTilemapGPU(dst *ebiten.Image, e *game.Engine, tiles map[string]*ebiten.Image, animFrame int) {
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
			cr, cg, cb = 0.68, 0.74, 0.92
		}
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
					if (tx*13+ty*7)%5 == 0 {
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

			tileImg := tiles[key]
			if tileImg == nil {
				tileImg = tiles["grass"]
			}
			if tileImg != nil {
				op := &ebiten.DrawImageOptions{}
				op.Filter = ebiten.FilterNearest
				op.GeoM.Translate(float64(tx*HDTilePx), float64(ty*HDTilePx))
				op.ColorScale.Scale(cr, cg, cb, 1.0)
				dst.DrawImage(tileImg, op)
			}

			// Highlight stone doorstep threshold beneath building doorways
			if ch == 'T' || ch == 'A' || ch == 'F' || ch == 'H' || ch == 'D' || ch == 'V' {
				px, py := float32(tx*HDTilePx), float32(ty*HDTilePx)
				vector.DrawFilledRect(dst, px-6, py+HDTilePx-10, HDTilePx+12, 12, color.RGBA{0x14, 0x10, 0x0C, 0x90}, false)
				vector.DrawFilledRect(dst, px+2, py+HDTilePx-8, HDTilePx-4, 7, color.RGBA{0xA8, 0x9B, 0x86, 0xFF}, false)
				vector.StrokeRect(dst, px+2, py+HDTilePx-8, HDTilePx-4, 7, 1, color.RGBA{0x23, 0x1B, 0x17, 0xFF}, false)
			}

			// Draw crisp medieval stone archway pillars + warm lantern glow on interconnected road gates
			if ch == '>' || ch == '<' || ch == '1' || ch == '2' {
				px, py := float32(tx*HDTilePx), float32(ty*HDTilePx)
				vector.DrawFilledRect(dst, px+2, py+2, 7, HDTilePx-4, color.RGBA{0x74, 0x6A, 0x5E, 0xFF}, false)
				vector.DrawFilledRect(dst, px+HDTilePx-9, py+2, 7, HDTilePx-4, color.RGBA{0x74, 0x6A, 0x5E, 0xFF}, false)
				vector.DrawFilledRect(dst, px+1, py+1, HDTilePx-2, 6, color.RGBA{0x8E, 0x82, 0x72, 0xFF}, false)
				vector.StrokeRect(dst, px+1, py+1, HDTilePx-2, 6, 1, color.RGBA{0x23, 0x1B, 0x17, 0xFF}, false)
				// Golden road-gate crest emblem
				vector.DrawFilledRect(dst, px+HDTilePx/2-3, py+2, 6, 4, colGold, false)
			}
		}
	}
}
