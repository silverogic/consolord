package ui

import (
	"image"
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
					bob := (animFrame + tx + ty) % 2
					ops = append(ops, drawOp{
						sortY: ay + 7,
						fn: func() {
							fb.DrawContactShadow(ax+4, ay+7, 4, 2)
							// 12x12 overhang sprite centered over 8x8 tile
							fb.Blit(OverworldMonsterSprite(id), ax-2, ay-4-bob, false)
						},
					})
				}
			}
		}
	}

	// Add player to Y-Sort list (12x14 overhang sprite centered on 8x8 tile with 1px walk bob)
	pScreenX := tm.PlayerX*TileSize - camX
	pScreenY := tm.PlayerY*TileSize - camY
	walkBob := walkStep % 2
	ops = append(ops, drawOp{
		sortY: pScreenY + 7,
		fn: func() {
			fb.DrawContactShadow(pScreenX+4, pScreenY+7, 4, 2)
			fb.Blit(OverworldPlayerSprite(e.Player.ClassID, walkStep), pScreenX-2, pScreenY-6-walkBob, facingLeft)
		},
	})

	// Register player torchlight for night exploration (2/3 scaled radius)
	if isNight {
		fb.AddLight(float64(pScreenX+4), float64(pScreenY+2), 36.0, 1.0)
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

// WorldEntity represents a monster or player position in world pixel space for HD Ebitengine compositing.
type WorldEntity struct {
	Kind    string // "player" or "monster"
	ID      string
	ScreenX int
	ScreenY int
}

// RenderWorldSceneRGBA renders terrain, buildings, props, and multi-point lighting onto an RGBA
// framebuffer without low-res actors, returning camera offsets and entity screen coordinates so
// Ebitengine can draw full-detail HD pixel sprites on top with zero detail loss.
func RenderWorldSceneRGBA(e *game.Engine, fbW, fbH, animFrame int) (*image.RGBA, []WorldEntity) {
	tm := e.Map
	if tm == nil || tm.Height == 0 {
		return image.NewRGBA(image.Rect(0, 0, fbW, fbH)), nil
	}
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
	var entities []WorldEntity

	for ty := 0; ty < tm.Height; ty++ {
		row := tm.Tiles[ty]
		for tx := 0; tx < len(row); tx++ {
			ch := row[tx]
			px := tx*TileSize - camX
			py := ty*TileSize - camY
			if px < -40 || px > fbW+40 || py < -40 || py > fbH+40 {
				continue
			}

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

			switch ch {
			case 'T':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawTavern(fb, ax, ay, e.CityID, isNight, animFrame) }})
			case 'H':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawCottage(fb, ax, ay, e.CityID, isNight) }})
			case 'M':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawMarket(fb, ax, ay, e.CityID) }})
			case 'B':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawQuestBoard(fb, ax, ay) }})
			case '>', '<':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawGate(fb, ax, ay, isNight) }})
			case 'W':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawWell(fb, ax, ay) }})
			case 'L':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawLampPost(fb, ax, ay, isNight) }})
			case 'O':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawBarrel(fb, ax, ay) }})
			case 'f':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawFlowerBox(fb, ax, ay) }})
			case '^':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawTree(fb, ax, ay) }})
			case '*':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 6, fn: func() { DrawForage(fb, ax, ay) }})
			case '$':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 6, fn: func() { DrawChest(fb, ax, ay) }})
			default:
				if monID, ok := monBySym[ch]; ok {
					fb.DrawContactShadow(px+4, py+7, 4, 2)
					entities = append(entities, WorldEntity{Kind: "monster", ID: monID, ScreenX: px + 4, ScreenY: py + 7})
				}
			}
		}
	}

	pScreenX := tm.PlayerX*TileSize - camX
	pScreenY := tm.PlayerY*TileSize - camY
	fb.DrawContactShadow(pScreenX+4, pScreenY+7, 4, 2)
	entities = append(entities, WorldEntity{Kind: "player", ID: e.Player.ClassID, ScreenX: pScreenX + 4, ScreenY: pScreenY + 7})

	if isNight {
		fb.AddLight(float64(pScreenX+4), float64(pScreenY+2), 38.0, 1.0)
	}

	sort.SliceStable(ops, func(i, j int) bool { return ops[i].sortY < ops[j].sortY })
	for _, op := range ops {
		op.fn()
	}
	fb.ApplyLighting(e.Time)

	sort.SliceStable(entities, func(i, j int) bool { return entities[i].ScreenY < entities[j].ScreenY })
	return fb.Img, entities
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
