package ui

import (
	"sort"

	"github.com/silverogic/consolord/internal/game"
)

type drawOp struct {
	sortY int
	fn    func()
}

// RenderWorldView composes the entire 12x12 organic 16-bit pixel world onto a single RGBA
// framebuffer (terrain + 16-way rounded auto-tiling -> Y-sorted gable buildings, village props,
// monsters, and 12x18 player -> multi-point night lighting) and renders it in one Half-Block pass.
func RenderWorldView(e *game.Engine, viewCols, viewRows, animFrame int, facingLeft bool, walkStep int) string {
	tm := e.Map
	if tm == nil || tm.Height == 0 {
		return ""
	}
	if viewCols < 48 {
		viewCols = 48
	}
	if viewRows < 14 {
		viewRows = 14
	}
	fbW := viewCols
	fbH := viewRows * 2 // 2 vertical pixels per terminal row via Half-Block (▀)
	fb := NewFramebuffer(fbW, fbH)

	worldW := tm.Width * TileSize
	worldH := tm.Height * TileSize

	playerPxX := tm.PlayerX*TileSize + TileSize/2
	playerPxY := tm.PlayerY*TileSize + TileSize/2

	camX := playerPxX - fbW/2
	camY := playerPxY - fbH/2
	if worldW <= fbW {
		camX = -(fbW - worldW) / 2
	} else {
		camX = clampInt(camX, 0, worldW-fbW)
	}
	if worldH <= fbH {
		camY = -(fbH - worldH) / 2
	} else {
		camY = clampInt(camY, 0, worldH-fbH)
	}

	isNight := e.Time == game.TimeNight
	isWilds := e.Zone == game.ZoneWilds
	isCave := isWilds && (e.CityID == "ironcrag" || e.CityID == "crownhold")

	// Fill backdrop
	if isCave {
		fb.FillRect(0, 0, fbW, fbH, ColCaveDark)
	} else {
		fb.FillRect(0, 0, fbW, fbH, ColGrassDeep)
	}

	monBySym := make(map[rune]string, len(e.Cat.Monsters))
	for _, m := range e.Cat.Monsters {
		if len(m.Symbol) > 0 {
			monBySym[rune(m.Symbol[0])] = m.ID
		}
	}

	var ops []drawOp

	// Layer 1: 12x12 ground tiles + collect Y-sorted buildings, props, and monsters
	for ty := 0; ty < tm.Height; ty++ {
		row := tm.Tiles[ty]
		for tx := 0; tx < len(row); tx++ {
			ch := row[tx]
			px := tx*TileSize - camX
			py := ty*TileSize - camY

			if px < -56 || px > fbW+56 || py < -56 || py > fbH+56 {
				continue
			}

			// Base terrain
			switch ch {
			case '#':
				DrawWallTile(fb, px, py, tx, ty, isCave)
			case '~':
				DrawWaterTile(fb, px, py, tx, ty, animFrame, tm)
			case '=':
				DrawWaterTile(fb, px, py, tx, ty, animFrame, tm)
				DrawBridgeTile(fb, px, py)
			case ',', '^':
				DrawGrassTile(fb, px, py, tx, ty, isWilds)
			default:
				DrawRoadTile(fb, px, py, tx, ty, tm)
			}

			// Y-sorted 3/4 objects & props
			switch ch {
			case 'T':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 11,
					fn: func() {
						DrawTavern(fb, ax, ay, e.CityID, isNight, animFrame)
					},
				})
			case 'H':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 11,
					fn: func() {
						DrawCottage(fb, ax, ay, e.CityID, isNight)
					},
				})
			case 'M':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 11,
					fn: func() {
						DrawMarket(fb, ax, ay, e.CityID)
					},
				})
			case 'B':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 10,
					fn: func() {
						DrawQuestBoard(fb, ax, ay)
					},
				})
			case '>', '<':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 11,
					fn: func() {
						DrawGate(fb, ax, ay, isNight)
					},
				})
			case 'W':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 10,
					fn: func() {
						DrawWell(fb, ax, ay)
					},
				})
			case 'L':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 10,
					fn: func() {
						DrawLampPost(fb, ax, ay, isNight)
					},
				})
			case 'O':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 10,
					fn: func() {
						DrawBarrel(fb, ax, ay)
					},
				})
			case 'f':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 10,
					fn: func() {
						DrawFlowerBox(fb, ax, ay)
					},
				})
			case '^':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 10,
					fn: func() {
						DrawTree(fb, ax, ay)
					},
				})
			case '*':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 9,
					fn: func() {
						DrawForage(fb, ax, ay)
					},
				})
			case '$':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 9,
					fn: func() {
						DrawChest(fb, ax, ay)
					},
				})
			default:
				if monID, ok := monBySym[ch]; ok {
					ax, ay := px, py
					id := monID
					ops = append(ops, drawOp{
						sortY: ay + 11,
						fn: func() {
							fb.DrawContactShadow(ax+6, ay+10, 5, 2)
							fb.Blit(OverworldMonsterSprite(id), ax, ay-2, false)
						},
					})
				}
			}
		}
	}

	// Add player to Y-Sort list (12x18 px anchored on 12x12 tile)
	pScreenX := tm.PlayerX*TileSize - camX
	pScreenY := tm.PlayerY*TileSize - camY
	ops = append(ops, drawOp{
		sortY: pScreenY + 11,
		fn: func() {
			fb.DrawContactShadow(pScreenX+6, pScreenY+10, 5, 2)
			fb.Blit(OverworldPlayerSprite(e.Player.ClassID, walkStep), pScreenX, pScreenY-6, facingLeft)
		},
	})

	// Register player torchlight for night exploration
	if isNight {
		fb.AddLight(float64(pScreenX+6), float64(pScreenY+3), 52.0, 1.0)
	}

	// Layer 2: Back-to-front Y-Sort render
	sort.SliceStable(ops, func(i, j int) bool {
		return ops[i].sortY < ops[j].sortY
	})
	for _, op := range ops {
		op.fn()
	}

	// Layer 3: Time-of-day tint & multi-point night lighting
	fb.ApplyLighting(e.Time)

	// Layer 4: Single Half-Block TrueColor pass
	return RenderRGBA(fb.Img, nil, 0)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
