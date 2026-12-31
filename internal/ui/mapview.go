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

// WorldEntity represents a monster or player position in world pixel space for HD Ebitengine compositing.
type WorldEntity struct {
	Kind    string // "player" or "monster"
	ID      string
	TileX   int
	TileY   int
	ScreenX int
	ScreenY int
}

// RenderFullMapRGBA renders the entire active map (worldW x worldH) independent of player position
// so the Ebitengine client can cache the terrain once and scroll with a smooth 60fps sub-pixel camera.
func RenderFullMapRGBA(e *game.Engine, animFrame int) (*image.RGBA, []WorldEntity) {
	return RenderFullMapRGBAWithHD(e, animFrame, nil)
}

// RenderFullMapRGBAWithHD renders the full map terrain and skips procedural drawing for any building/prop
// ID present in hdLoaded, emitting it as a 2.5D Y-depth WorldEntity for HD GPU compositing instead.
func RenderFullMapRGBAWithHD(e *game.Engine, animFrame int, hdLoaded map[string]bool) (*image.RGBA, []WorldEntity) {
	tm := e.Map
	if tm == nil || tm.Height == 0 || tm.Width == 0 {
		return image.NewRGBA(image.Rect(0, 0, 8, 8)), nil
	}
	worldW := tm.Width * TileSize
	worldH := tm.Height * TileSize
	return renderWorldInternal(e, worldW, worldH, 0, 0, animFrame, false, hdLoaded)
}

// RenderWorldSceneRGBA renders a viewport-sized RGBA framebuffer centered on the player.
func RenderWorldSceneRGBA(e *game.Engine, fbW, fbH, animFrame int) (*image.RGBA, []WorldEntity) {
	tm := e.Map
	if tm == nil || tm.Height == 0 {
		return image.NewRGBA(image.Rect(0, 0, fbW, fbH)), nil
	}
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
	return renderWorldInternal(e, fbW, fbH, camX, camY, animFrame, true, nil)
}

func renderWorldInternal(e *game.Engine, fbW, fbH, camX, camY, animFrame int, includePlayerLight bool, hdLoaded map[string]bool) (*image.RGBA, []WorldEntity) {
	tm := e.Map
	fb := NewFramebuffer(fbW, fbH)

	if e.Zone == game.ZoneTavern {
		return renderTavernWalkableScene(e, fb, camX, camY, animFrame)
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

	emitOrDraw := func(kind, id string, tx, ty, px, py int, fallback func()) {
		if hdLoaded != nil && hdLoaded[kind+":"+id] {
			entities = append(entities, WorldEntity{Kind: kind, ID: id, TileX: tx, TileY: ty, ScreenX: px + 4, ScreenY: py + 7})
			return
		}
		ops = append(ops, drawOp{sortY: py + 7, fn: fallback})
	}

	for ty := 0; ty < tm.Height; ty++ {
		row := tm.Tiles[ty]
		for tx := 0; tx < len(row); tx++ {
			ch := row[tx]
			base := tm.BaseAt(tx, ty)
			px := tx*TileSize - camX
			py := ty*TileSize - camY
			if px < -40 || px > fbW+40 || py < -40 || py > fbH+40 {
				continue
			}

			// Ground terrain strictly reads BaseTiles so monsters/props never erase grass
			switch base {
			case '#':
				DrawWallTile(fb, px, py, tx, ty, isCave)
			case '~':
				DrawWaterTile(fb, px, py, tx, ty, animFrame, tm)
			case '=':
				DrawWaterTile(fb, px, py, tx, ty, animFrame, tm)
				DrawBridgeTile(fb, px, py)
			case ',', '^', 'r', 'u':
				DrawGrassTile(fb, px, py, tx, ty, isWilds)
			default:
				DrawRoadTile(fb, px, py, tx, ty, tm)
			}

			// Buildings, props, and dynamic entities
			ax, ay, ctx, cty := px, py, tx, ty
			switch ch {
			case 'T':
				emitOrDraw("building", "tavern", tx, ty, px, py, func() { DrawTavern(fb, ax, ay, e.CityID, isNight, animFrame) })
			case 'H':
				emitOrDraw("building", "cottage", tx, ty, px, py, func() { DrawCottage(fb, ax, ay, ctx, cty, e.CityID, isNight) })
			case 'F':
				if isNight {
					fb.AddLight(float64(px+4), float64(py+2), 36.0, 0.95)
				}
				emitOrDraw("building", "smithy", tx, ty, px, py, func() { DrawSmithy(fb, ax, ay, isNight, animFrame) })
			case 'A':
				emitOrDraw("building", "chapel", tx, ty, px, py, func() { DrawChapel(fb, ax, ay, e.CityID, isNight) })
			case 'D':
				emitOrDraw("building", "dock_warehouse", tx, ty, px, py, func() { DrawDockWarehouse(fb, ax, ay, animFrame) })
			case 'V':
				emitOrDraw("building", "watchtower", tx, ty, px, py, func() { DrawWatchtower(fb, ax, ay, e.CityID, isNight, animFrame) })
			case 'M':
				emitOrDraw("building", "market", tx, ty, px, py, func() { DrawMarket(fb, ax, ay, e.CityID) })
			case 'B':
				emitOrDraw("prop", "quest_board", tx, ty, px, py, func() { DrawQuestBoard(fb, ax, ay) })
			case '>', '<':
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawGate(fb, ax, ay, isNight) }})
			case 'W':
				emitOrDraw("prop", "well", tx, ty, px, py, func() { DrawWell(fb, ax, ay) })
			case 'U':
				emitOrDraw("prop", "fountain", tx, ty, px, py, func() { DrawFountain(fb, ax, ay, animFrame) })
			case 'L':
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawLampPost(fb, ax, ay, isNight) }})
			case 'O':
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawBarrel(fb, ax, ay) }})
			case 'f':
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawFlowerBox(fb, ax, ay) }})
			case 'c':
				emitOrDraw("prop", "cart", tx, ty, px, py, func() { DrawCart(fb, ax, ay, e.CityID) })
			case 'x':
				emitOrDraw("prop", "crates", tx, ty, px, py, func() { DrawCrates(fb, ax, ay) })
			case 'y':
				emitOrDraw("prop", "haystack", tx, ty, px, py, func() { DrawHaystack(fb, ax, ay) })
			case 'P':
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawBanner(fb, ax, ay, e.CityID, animFrame) }})
			case 'I':
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawFence(fb, ax, ay, ctx, cty, tm) }})
			case 'r':
				emitOrDraw("prop", "boulder", tx, ty, px, py, func() { DrawRock(fb, ax, ay, isCave) })
			case 'u':
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawStump(fb, ax, ay) }})
			case 'X':
				fb.AddLight(float64(px+4), float64(py+4), 34.0, 1.0)
				emitOrDraw("prop", "campfire", tx, ty, px, py, func() { DrawCampfire(fb, ax, ay, animFrame) })
			case 'E':
				emitOrDraw("prop", "ruin_pillar", tx, ty, px, py, func() { DrawRuinPillar(fb, ax, ay) })
			case '^':
				emitOrDraw("prop", "tree", tx, ty, px, py, func() { DrawTree(fb, ax, ay) })
			case '*':
				ops = append(ops, drawOp{sortY: ay + 6, fn: func() { DrawForage(fb, ax, ay) }})
			case '$':
				emitOrDraw("prop", "chest", tx, ty, px, py, func() { DrawChest(fb, ax, ay) })
			default:
				if monID, ok := monBySym[ch]; ok {
					entities = append(entities, WorldEntity{Kind: "monster", ID: monID, TileX: tx, TileY: ty, ScreenX: px + 4, ScreenY: py + 7})
				}
			}
		}
	}

	pScreenX := tm.PlayerX*TileSize - camX
	pScreenY := tm.PlayerY*TileSize - camY
	entities = append(entities, WorldEntity{Kind: "player", ID: e.Player.ClassID, TileX: tm.PlayerX, TileY: tm.PlayerY, ScreenX: pScreenX + 4, ScreenY: pScreenY + 7})

	if isNight && includePlayerLight {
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

// renderTavernWalkableScene draws a cozy 16-bit walkable tavern interior (checkered wood floor,
// royal rug, burning stone hearth, innkeeper bar counter, inn bed, round tables, barrels, and exit door).
func renderTavernWalkableScene(e *game.Engine, fb *Framebuffer, camX, camY, animFrame int) (*image.RGBA, []WorldEntity) {
	tm := e.Map
	fb.FillRect(0, 0, fb.Width(), fb.Height(), ColInk)

	var ops []drawOp
	for ty := 0; ty < tm.Height; ty++ {
		row := tm.Tiles[ty]
		for tx := 0; tx < len(row); tx++ {
			ch := row[tx]
			px := tx*TileSize - camX
			py := ty*TileSize - camY

			// Base checkered wooden floor or rug
			switch ch {
			case '#':
				fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
				fb.FillRect(px, py, TileSize, 2, ColInk)
				fb.FillRect(px+1, py+2, TileSize-2, 4, ColWoodMid)
				fb.FillRect(px, py+7, TileSize, 1, ColInk)
			case '<':
				// South wooden exit mat / doorway
				fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
				fb.FillRect(px+1, py+1, TileSize-2, TileSize-2, ColGoldDark)
				fb.FillRect(px+2, py+2, TileSize-4, TileSize-4, ColWoodLight)
			case 'C':
				// Patterned blue/gold tavern carpet
				fb.FillRect(px, py, TileSize, TileSize, ColWaterMid)
				if tx == 7 || tx == 13 || ty == 4 || ty == 7 {
					fb.FillRect(px, py, TileSize, 1, ColGoldBright)
					fb.FillRect(px, py+7, TileSize, 1, ColGoldBright)
				}
				fb.SetPixel(px+3, py+3, ColGoldDark)
				fb.SetPixel(px+4, py+4, ColGoldBright)
			default:
				if (tx+ty)%2 == 0 {
					fb.FillRect(px, py, TileSize, TileSize, ColWoodLight)
				} else {
					fb.FillRect(px, py, TileSize, TileSize, ColWoodMid)
				}
				fb.FillRect(px, py+7, TileSize, 1, ColWoodDark)
			}

			// Interior props & interactive stations
			switch ch {
			case 'F':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() {
					// Burning stone hearth
					fb.FillRect(ax-2, ay-4, 12, 12, ColInk)
					fb.FillRect(ax-1, ay-3, 10, 10, ColStoneMid)
					fb.FillRect(ax-1, ay-3, 10, 2, ColStoneLight)
					fb.FillRect(ax+1, ay+2, 6, 5, ColInk)
					fl := animFrame % 2
					fb.FillRect(ax+2, ay+3-fl, 4, 3+fl, ColCrimson)
					fb.SetEmissivePixel(ax+3, ay+4-fl, ColGoldBright)
					fb.SetEmissivePixel(ax+4, ay+4-fl, ColCream)
				}})
			case 'K':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() {
					// Innkeeper bar counter with golden ale mugs
					fb.FillRect(ax, ay+1, TileSize, 7, ColInk)
					fb.FillRect(ax, ay+2, TileSize, 5, ColWoodMid)
					fb.FillRect(ax, ay+2, TileSize, 2, ColWoodHi)
					if tx%2 == 0 {
						fb.FillRect(ax+3, ay, 2, 2, ColGoldBright) // ale mug
					}
					if tx == 10 {
						// Innkeeper behind bar
						fb.FillRect(ax+2, ay-5, 4, 4, ColSkinLight)
						fb.FillRect(ax+2, ay-6, 4, 2, ColWoodDark)
						fb.FillRect(ax+1, ay-1, 6, 3, ColCream)
					}
				}})
			case 'R':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() {
					// Cozy inn bed with cream pillow & crimson blanket
					fb.FillRect(ax, ay, TileSize, TileSize, ColInk)
					fb.FillRect(ax+1, ay+1, TileSize-2, TileSize-2, ColCrimson)
					if ty == 1 {
						fb.FillRect(ax+1, ay+1, TileSize-2, 3, ColCream)
					} else {
						fb.FillRect(ax+1, ay+5, TileSize-2, 2, ColCrimsonDrk)
					}
				}})
			case 't':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() {
					// Round oak tavern table with stew & ale
					fb.DrawContactShadow(ax+4, ay+7, 5, 2)
					fb.DrawEllipse(ax+4, ay+4, 5, 4, ColInk)
					fb.DrawEllipse(ax+4, ay+4, 4, 3, ColWoodHi)
					fb.SetPixel(ax+3, ay+3, ColCrimson)
					fb.SetPixel(ax+5, ay+4, ColGoldBright)
				}})
			case 'O':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawBarrel(fb, ax, ay) }})
			case 'f':
				ax, ay := px, py
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawFlowerBox(fb, ax, ay) }})
			}
		}
	}

	sort.SliceStable(ops, func(i, j int) bool { return ops[i].sortY < ops[j].sortY })
	for _, op := range ops {
		op.fn()
	}

	pScreenX := tm.PlayerX*TileSize - camX
	pScreenY := tm.PlayerY*TileSize - camY
	entities := []WorldEntity{{
		Kind:    "player",
		ID:      e.Player.ClassID,
		TileX:   tm.PlayerX,
		TileY:   tm.PlayerY,
		ScreenX: pScreenX + 4,
		ScreenY: pScreenY + 7,
	}}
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
