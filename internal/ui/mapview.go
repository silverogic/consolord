package ui

import (
	"sort"

	"github.com/silverogic/consolord/internal/game"
)

type drawOp struct {
	sortY int
	fn    func()
}

// RenderWorldView composes the entire 2D medieval world onto a single RGBA pixel framebuffer
// (terrain -> Y-sorted buildings/trees/monsters/player -> day/night lighting & lit windows)
// and outputs it in one unified Half-Block (▀) pass so there are zero mixels.
func RenderWorldView(e *game.Engine, viewCols, viewRows, animFrame int, facingLeft bool, walkStep int) string {
	tm := e.Map
	if tm == nil || tm.Height == 0 {
		return ""
	}
	if viewCols < 48 {
		viewCols = 48
	}
	if viewRows < 16 {
		viewRows = 16
	}
	fbW := viewCols
	fbH := viewRows * 2 // 2 vertical pixels per terminal row via Half-Block (▀)
	fb := NewFramebuffer(fbW, fbH)

	worldW := tm.Width * TileSize
	worldH := tm.Height * TileSize

	// Smooth camera centered on player pixel position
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

	// Fill backdrop with deep grass/stone so edges look natural
	fb.FillRect(0, 0, fbW, fbH, ColGrassDeep)

	// Build monster symbol lookup
	monBySym := make(map[rune]string, len(e.Cat.Monsters))
	for _, m := range e.Cat.Monsters {
		if len(m.Symbol) > 0 {
			monBySym[rune(m.Symbol[0])] = m.ID
		}
	}

	var ops []drawOp

	// Layer 1: Ground terrain tiles (8x8 px) + collect Y-sorted buildings/props/monsters
	for ty := 0; ty < tm.Height; ty++ {
		row := tm.Tiles[ty]
		for tx := 0; tx < len(row); tx++ {
			ch := row[tx]
			px := tx*TileSize - camX
			py := ty*TileSize - camY

			// Skip tiles completely outside framebuffer (with generous margin for tall buildings)
			if px < -40 || px > fbW+40 || py < -40 || py > fbH+40 {
				continue
			}

			// Draw ground base
			switch ch {
			case '#':
				DrawWallTile(fb, px, py, tx, ty)
			case '~':
				DrawWaterTile(fb, px, py, tx, ty, animFrame, tm)
			case ',', '^':
				DrawGrassTile(fb, px, py, tx, ty)
			case '+', '-', '|':
				// Old ASCII box walls around buildings become grass/cobble underneath 3/4 pixel buildings
				DrawGrassTile(fb, px, py, tx, ty)
			default:
				DrawRoadTile(fb, px, py, tx, ty, tm)
			}

			// Queue Y-sorted 3/4 objects
			switch ch {
			case 'T':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 6,
					fn: func() {
						DrawTavern(fb, ax, ay, e.CityID, isNight, animFrame)
					},
				})
			case 'M':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 6,
					fn: func() {
						DrawMarket(fb, ax, ay, e.CityID)
					},
				})
			case 'B':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 6,
					fn: func() {
						DrawQuestBoard(fb, ax, ay)
					},
				})
			case '>', '<':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 7,
					fn: func() {
						DrawGate(fb, ax, ay, isNight)
					},
				})
			case '^':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 6,
					fn: func() {
						DrawTree(fb, ax, ay)
					},
				})
			case '*':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 5,
					fn: func() {
						DrawForage(fb, ax, ay)
					},
				})
			case '$':
				ax, ay := px, py
				ops = append(ops, drawOp{
					sortY: ay + 5,
					fn: func() {
						DrawChest(fb, ax, ay)
					},
				})
			default:
				if monID, ok := monBySym[ch]; ok {
					ax, ay := px, py
					id := monID
					ops = append(ops, drawOp{
						sortY: ay + 7,
						fn: func() {
							fb.DrawContactShadow(ax+4, ay+6, 3, 1)
							fb.Blit(OverworldMonsterSprite(id), ax, ay-2, false)
						},
					})
				}
			}
		}
	}

	// Add player to Y-Sort list
	pScreenX := tm.PlayerX*TileSize - camX
	pScreenY := tm.PlayerY*TileSize - camY
	ops = append(ops, drawOp{
		sortY: pScreenY + 7,
		fn: func() {
			fb.DrawContactShadow(pScreenX+4, pScreenY+7, 3, 1)
			fb.Blit(OverworldPlayerSprite(e.Player.ClassID, walkStep), pScreenX, pScreenY-4, facingLeft)
		},
	})

	// Layer 2: Render all objects back-to-front by Y coordinate
	sort.SliceStable(ops, func(i, j int) bool {
		return ops[i].sortY < ops[j].sortY
	})
	for _, op := range ops {
		op.fn()
	}

	// Layer 3: Time-of-day atmospheric lighting & night torchlight around player
	fb.ApplyLighting(e.Time, float64(pScreenX+4), float64(pScreenY+2))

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
