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
		return renderTavernWalkableScene(e, fb, camX, camY, animFrame, hdLoaded)
	}
	if e.Zone == game.ZoneChapel {
		return renderChapelWalkableScene(e, fb, camX, camY, animFrame, hdLoaded)
	}

	isNight := e.Time == game.TimeNight
	isWilds := e.Zone == game.ZoneWilds
	isCave := isWilds && (e.CityID == "eisenberg" || e.CityID == "winchester")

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

	emitOrDrawAt := func(kind, id string, tx, ty, px, py, anchorDx int, fallback func()) {
		if hdLoaded != nil && hdLoaded[kind+":"+id] {
			entities = append(entities, WorldEntity{Kind: kind, ID: id, TileX: tx, TileY: ty, ScreenX: px + 4 + anchorDx, ScreenY: py + 7})
			return
		}
		ops = append(ops, drawOp{sortY: py + 7, fn: fallback})
	}
	emitOrDraw := func(kind, id string, tx, ty, px, py int, fallback func()) {
		emitOrDrawAt(kind, id, tx, ty, px, py, 0, fallback)
	}

	drawDoorstep := func(px, py int) {
		// Grounded 5x2 stone courtyard foundation apron + ambient shadow + front threshold step
		// anchors the rendered 2.5D building physically into the street so it never floats.
		fb.FillRect(px-14, py-2, 36, 11, ColShadow)
		fb.FillRect(px-13, py-1, 34, 9, ColStoneDark)
		fb.FillRect(px-12, py, 32, 7, ColCobbleMid)
		fb.FillRect(px-12, py, 32, 1, ColCobbleLight)
		// Prominent front stone doorstep directly below the doorway
		fb.FillRect(px-2, py+6, 12, 3, ColStoneDark)
		fb.FillRect(px-1, py+6, 10, 2, ColStoneLight)
		fb.FillRect(px, py+6, 8, 1, ColCobbleHi)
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
				DrawWallTile(fb, px, py, tx, ty, isCave, tm)
			case ':':
				DrawCliffLedgeTile(fb, px, py, tx, ty, isWilds)
			case '_':
				DrawStairsTile(fb, px, py)
			case '"':
				DrawWheatTile(fb, px, py, tx, ty, animFrame)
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

			// Legacy (non-HD) diagonal wall overlay: '/' and '\' markers sit on
			// the road/base terrain drawn above and paint only their 45° band.
			if ch == '/' {
				DrawDiagonalWallTile(fb, px, py, true)
			} else if ch == '\\' {
				DrawDiagonalWallTile(fb, px, py, false)
			}

			// Buildings, props, and dynamic entities
			ax, ay, ctx, cty := px, py, tx, ty
			switch ch {
			case 'T':
				drawDoorstep(px, py)
				emitOrDraw("building", "tavern", tx, ty, px, py, func() { DrawTavern(fb, ax, ay, e.CityID, isNight, animFrame) })
			case 'H':
				drawDoorstep(px, py)
				emitOrDraw("building", "cottage", tx, ty, px, py, func() { DrawCottage(fb, ax, ay, ctx, cty, e.CityID, isNight) })
			case 'F':
				drawDoorstep(px, py)
				if isNight {
					fb.AddLight(float64(px+4), float64(py+2), 36.0, 0.95)
				}
				emitOrDraw("building", "smithy", tx, ty, px, py, func() { DrawSmithy(fb, ax, ay, isNight, animFrame) })
			case 'A':
				drawDoorstep(px, py)
				emitOrDraw("building", "chapel", tx, ty, px, py, func() { DrawChapel(fb, ax, ay, e.CityID, isNight) })
			case 'D':
				drawDoorstep(px, py)
				emitOrDraw("building", "dock_warehouse", tx, ty, px, py, func() { DrawDockWarehouse(fb, ax, ay, animFrame) })
			case 'V':
				drawDoorstep(px, py)
				emitOrDraw("building", "watchtower", tx, ty, px, py, func() { DrawWatchtower(fb, ax, ay, e.CityID, isNight, animFrame) })
			case 'M':
				emitOrDraw("building", "market", tx, ty, px, py, func() { DrawMarket(fb, ax, ay, e.CityID) })
			case 'N':
				if npc, ok := e.Cat.NPCByCity[e.CityID]; ok {
					entities = append(entities, WorldEntity{Kind: "npc", ID: npc.ID, TileX: tx, TileY: ty, ScreenX: px + 4, ScreenY: py + 7})
				}
			case 'B':
				emitOrDraw("prop", "quest_board", tx, ty, px, py, func() { DrawQuestBoard(fb, ax, ay) })
			case '>', '<', '1', '2':
				ops = append(ops, drawOp{sortY: ay + 7, fn: func() { DrawGate(fb, ax, ay, isNight) }})
			case 'W':
				emitOrDraw("prop", "well", tx, ty, px, py, func() { DrawWell(fb, ax, ay) })
			case 'U':
				emitOrDraw("prop", "fountain", tx, ty, px, py, func() { DrawFountain(fb, ax, ay, animFrame) })
			case 'L':
				emitOrDraw("prop", "lantern", tx, ty, px, py, func() { DrawLampPost(fb, ax, ay, isNight) })
			case 'O':
				emitOrDraw("prop", "barrel", tx, ty, px, py, func() { DrawBarrel(fb, ax, ay) })
			case 'f':
				emitOrDraw("prop", "planter", tx, ty, px, py, func() { DrawFlowerBox(fb, ax, ay) })
			case 'c':
				emitOrDraw("prop", "cart", tx, ty, px, py, func() { DrawCart(fb, ax, ay, e.CityID) })
			case 'x':
				emitOrDraw("prop", "crates", tx, ty, px, py, func() { DrawCrates(fb, ax, ay) })
			case 'y':
				emitOrDraw("prop", "haystack", tx, ty, px, py, func() { DrawHaystack(fb, ax, ay) })
			case 'P':
				emitOrDraw("prop", "banner", tx, ty, px, py, func() { DrawBanner(fb, ax, ay, e.CityID, animFrame) })
			case 'b':
				// A two-tile wooden bench is authored as an adjacent "bb" pair: the
				// left 'b' emits one prop entity centred between both solid tiles,
				// and the right 'b' is skipped so the bench is never drawn twice.
				if tx > 0 && row[tx-1] == 'b' {
					continue
				}
				dx := 0
				benchX := ax
				if tx+1 < len(row) && row[tx+1] == 'b' {
					dx = 4 // half an 8px tile: centre across the 2-tile footprint
				} else {
					benchX -= 4 // lone marker: centre the 16px fallback on its tile
				}
				emitOrDrawAt("prop", "bench", tx, ty, px, py, dx, func() { DrawBench(fb, benchX, ay) })
			case 'a':
				// Smithy yard anvil (standalone prop beside the forge building).
				emitOrDraw("prop", "anvil", tx, ty, px, py, func() { DrawAnvil(fb, ax, ay) })
			case 'I':
				emitOrDraw("prop", "fence", tx, ty, px, py, func() { DrawFence(fb, ax, ay, ctx, cty, tm) })
			case 'r':
				emitOrDraw("prop", "boulder", tx, ty, px, py, func() { DrawRock(fb, ax, ay, isCave) })
			case 'u':
				emitOrDraw("prop", "stump", tx, ty, px, py, func() { DrawStump(fb, ax, ay) })
			case 'X':
				fb.AddLight(float64(px+4), float64(py+4), 34.0, 1.0)
				emitOrDraw("prop", "campfire", tx, ty, px, py, func() { DrawCampfire(fb, ax, ay, animFrame) })
			case 'Z':
				emitOrDraw("prop", "tent", tx, ty, px, py, func() { DrawRuinPillar(fb, ax, ay) })
			case 'E':
				emitOrDraw("prop", "ruin_pillar", tx, ty, px, py, func() { DrawRuinPillar(fb, ax, ay) })
			case '^':
				emitOrDraw("prop", "tree", tx, ty, px, py, func() { DrawTree(fb, ax, ay) })
			case '*':
				emitOrDraw("prop", "mushrooms", tx, ty, px, py, func() { DrawForage(fb, ax, ay) })
			case '$':
				emitOrDraw("prop", "chest", tx, ty, px, py, func() { DrawChest(fb, ax, ay) })
			default:
				if monID, ok := monBySym[ch]; ok {
					entities = append(entities, WorldEntity{Kind: "monster", ID: monID, TileX: tx, TileY: ty, ScreenX: px + 4, ScreenY: py + 7})
				}
			}
		}
	}

	entities = appendRosterNPCEntities(e, camX, camY, entities)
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

// renderTavernWalkableScene draws a cozy 2.5D walkable medieval tavern interior with wood-grain
// oak planks, woven crimson-gold rug, half-timbered north walls, warm multi-point hearth/candle
// lighting, and HD 2.5D furniture sprites (hearth, innkeeper bar, dining tables, inn bed).
func renderTavernWalkableScene(e *game.Engine, fb *Framebuffer, camX, camY, animFrame int, hdLoaded map[string]bool) (*image.RGBA, []WorldEntity) {
	tm := e.Map
	fb.FillRect(0, 0, fb.Width(), fb.Height(), ColInk)

	var ops []drawOp
	var entities []WorldEntity

	emitTavernProp := func(id string, tx, ty, px, py int, fallback func()) {
		if hdLoaded != nil && hdLoaded["prop:"+id] {
			entities = append(entities, WorldEntity{Kind: "prop", ID: id, TileX: tx, TileY: ty, ScreenX: px + 4, ScreenY: py + 7})
			return
		}
		if fallback != nil {
			ops = append(ops, drawOp{sortY: py + 7, fn: fallback})
		}
	}

	for ty := 0; ty < tm.Height; ty++ {
		row := tm.Tiles[ty]
		for tx := 0; tx < len(row); tx++ {
			ch := row[tx]
			px := tx*TileSize - camX
			py := ty*TileSize - camY

			// Base floor & 2.5D interior walls
			switch ch {
			case '#':
				if ty == 0 {
					// 2.5D half-timbered north tavern interior wall with warm glowing windows
					fb.FillRect(px, py, TileSize, TileSize, ColPlaster)
					fb.FillRect(px, py, TileSize, 1, ColWoodDark)
					fb.FillRect(px, py+5, TileSize, 2, ColStoneMid) // stone wainscoting
					fb.FillRect(px, py+7, TileSize, 1, ColInk)
					fb.FillRect(px, py+8, TileSize, 2, ColShadow) // cast wall shadow on floor
					if tx%3 == 0 && tx != 6 && tx != 18 && tx != 24 {
						fb.FillRect(px, py, 2, TileSize, ColWoodDark) // vertical oak beam
					}
					if tx == 6 || tx == 18 || tx == 24 {
						// Warm mullioned tavern window
						fb.FillRect(px+1, py+1, 6, 4, ColInk)
						fb.FillRect(px+2, py+2, 4, 2, ColGoldBright)
						fb.SetEmissivePixel(px+3, py+2, ColCream)
						fb.AddLight(float64(px+4), float64(py+4), 26.0, 0.75)
					}
				} else {
					// Side & south oak timber wainscoting walls
					fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
					fb.FillRect(px, py, TileSize, 2, ColInk)
					fb.FillRect(px+1, py+2, TileSize-2, 4, ColWoodMid)
					fb.FillRect(px, py+7, TileSize, 1, ColInk)
				}
			case '|':
				// Interior partition wall: plaster above, oak wainscot below
				fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
				fb.FillRect(px+1, py, TileSize-2, 5, ColPlaster)
				fb.FillRect(px+1, py+5, TileSize-2, 2, ColWoodMid)
				fb.FillRect(px, py+7, TileSize, 1, ColInk)
			case '-':
				// Side-room horizontal wall: plaster if it is the room's top wall, timber otherwise
				if ty+1 < tm.Height && tx < len(tm.Tiles[ty+1]) && tm.Tiles[ty+1][tx] == ' ' {
					fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
					fb.FillRect(px, py, TileSize, 2, ColInk)
					fb.FillRect(px+1, py+2, TileSize-2, 4, ColWoodMid)
					fb.FillRect(px, py+7, TileSize, 1, ColInk)
				} else {
					fb.FillRect(px, py, TileSize, TileSize, ColPlaster)
					fb.FillRect(px, py, TileSize, 1, ColWoodDark)
					fb.FillRect(px, py+5, TileSize, 2, ColStoneMid)
					fb.FillRect(px, py+7, TileSize, 1, ColInk)
					if tx%3 == 0 {
						fb.FillRect(px, py, 2, TileSize, ColWoodDark)
					}
				}
			case ' ':
				// Dark exterior void outside the attached side room
				fb.FillRect(px, py, TileSize, TileSize, ColInk)
			case '<':
				// South wooden exit threshold mat
				fb.FillRect(px, py, TileSize, TileSize, ColWoodDark)
				fb.FillRect(px+1, py+1, TileSize-2, TileSize-2, ColGoldDark)
				fb.FillRect(px+2, py+2, TileSize-4, TileSize-4, ColWoodHi)
			case 'C':
				// Woven crimson & gold royal tavern rug
				fb.FillRect(px, py, TileSize, TileSize, ColCrimsonDrk)
				fb.FillRect(px+1, py+1, TileSize-2, TileSize-2, ColCrimson)
				if tx == 7 || tx == 13 || ty == 4 || ty == 7 {
					fb.FillRect(px, py, TileSize, 1, ColGoldBright)
					fb.FillRect(px, py+7, TileSize, 1, ColGoldBright)
				}
				fb.SetPixel(px+3, py+3, ColGoldDark)
				fb.SetPixel(px+4, py+4, ColGoldBright)
			default:
				// Rich horizontal oak floorboard planks with staggered seams & wood grain
				fb.FillRect(px, py, TileSize, TileSize, ColWoodMid)
				fb.FillRect(px, py+1, TileSize, 2, ColWoodLight)
				fb.FillRect(px, py+5, TileSize, 2, ColWoodLight)
				fb.FillRect(px, py+3, TileSize, 1, ColWoodDark)
				fb.FillRect(px, py+7, TileSize, 1, ColWoodDark)
				seamX := ((tx*3 + ty*5) % 6) + 1
				fb.SetPixel(px+seamX, py+1, ColWoodDark)
				fb.SetPixel(px+seamX, py+2, ColWoodDark)
				fb.SetPixel(px+(seamX+3)%7, py+5, ColWoodDark)
				fb.SetPixel(px+(seamX+3)%7, py+6, ColWoodDark)
			}

			// Interior furniture & interactive stations
			ax, ay := px, py
			switch ch {
			case 'F':
				fb.AddLight(float64(px+4), float64(py+6), 54.0, 1.0)
				emitTavernProp("tavern_hearth", tx, ty, px, py, func() {
					fb.FillRect(ax-2, ay-4, 12, 12, ColInk)
					fb.FillRect(ax-1, ay-3, 10, 10, ColStoneMid)
					fb.FillRect(ax+1, ay+2, 6, 5, ColInk)
					fl := animFrame % 2
					fb.FillRect(ax+2, ay+3-fl, 4, 3+fl, ColCrimson)
					fb.SetEmissivePixel(ax+3, ay+4-fl, ColGoldBright)
				})
			case 'K':
				if tx == 12 {
					fb.AddLight(float64(px+4), float64(py+4), 46.0, 0.92)
					emitTavernProp("tavern_bar", tx, ty, px, py, func() {
						fb.FillRect(ax, ay+1, TileSize, 7, ColInk)
						fb.FillRect(ax, ay+2, TileSize, 5, ColWoodMid)
						fb.FillRect(ax, ay+2, TileSize, 2, ColWoodHi)
					})
				} else if hdLoaded == nil || !hdLoaded["prop:tavern_bar"] {
					ops = append(ops, drawOp{sortY: ay + 7, fn: func() {
						fb.FillRect(ax, ay+1, TileSize, 7, ColInk)
						fb.FillRect(ax, ay+2, TileSize, 5, ColWoodMid)
						fb.FillRect(ax, ay+2, TileSize, 2, ColWoodHi)
					}})
				}
			case 'R':
				if ty == 5 {
					emitTavernProp("tavern_bed", tx, ty, px, py, func() {
						fb.FillRect(ax, ay, TileSize, TileSize, ColInk)
						fb.FillRect(ax+1, ay+1, TileSize-2, TileSize-2, ColCrimson)
					})
				} else if hdLoaded == nil || !hdLoaded["prop:tavern_bed"] {
					ops = append(ops, drawOp{sortY: ay + 7, fn: func() {
						fb.FillRect(ax, ay, TileSize, TileSize, ColInk)
						fb.FillRect(ax+1, ay+1, TileSize-2, TileSize-2, ColCrimson)
						fb.FillRect(ax+1, ay+1, TileSize-2, 3, ColCream)
					}})
				}
			case 't':
				fb.AddLight(float64(px+4), float64(py+4), 34.0, 0.85)
				emitTavernProp("tavern_table", tx, ty, px, py, func() {
					fb.DrawContactShadow(ax+4, ay+7, 5, 2)
					fb.DrawEllipse(ax+4, ay+4, 5, 4, ColInk)
					fb.DrawEllipse(ax+4, ay+4, 4, 3, ColWoodHi)
				})
			case 'O':
				emitTavernProp("barrel", tx, ty, px, py, func() { DrawBarrel(fb, ax, ay) })
			case 'f':
				emitTavernProp("planter", tx, ty, px, py, func() { DrawFlowerBox(fb, ax, ay) })
			}
		}
	}

	sort.SliceStable(ops, func(i, j int) bool { return ops[i].sortY < ops[j].sortY })
	for _, op := range ops {
		op.fn()
	}
	fb.ApplyLighting(game.TimeEvening)

	entities = appendRosterNPCEntities(e, camX, camY, entities)
	pScreenX := tm.PlayerX*TileSize - camX
	pScreenY := tm.PlayerY*TileSize - camY
	entities = append(entities, WorldEntity{
		Kind:    "player",
		ID:      e.Player.ClassID,
		TileX:   tm.PlayerX,
		TileY:   tm.PlayerY,
		ScreenX: pScreenX + 4,
		ScreenY: pScreenY + 7,
	})
	sort.SliceStable(entities, func(i, j int) bool { return entities[i].ScreenY < entities[j].ScreenY })
	return fb.Img, entities
}

// renderChapelWalkableScene draws a serene 2.5D walkable Gothic medieval cathedral/chapel interior
// with checkered marble flagstones, a crimson-gold central aisle, stained-glass north windows,
// warm candlelight, and HD 2.5D chapel props (altar, oak pews, candelabras, holy water fonts).
func renderChapelWalkableScene(e *game.Engine, fb *Framebuffer, camX, camY, animFrame int, hdLoaded map[string]bool) (*image.RGBA, []WorldEntity) {
	tm := e.Map
	fb.FillRect(0, 0, fb.Width(), fb.Height(), ColInk)

	var ops []drawOp
	var entities []WorldEntity

	emitChapelProp := func(id string, tx, ty, px, py int, fallback func()) {
		if hdLoaded != nil && hdLoaded["prop:"+id] {
			entities = append(entities, WorldEntity{Kind: "prop", ID: id, TileX: tx, TileY: ty, ScreenX: px + 4, ScreenY: py + 7})
			return
		}
		if fallback != nil {
			ops = append(ops, drawOp{sortY: py + 7, fn: fallback})
		}
	}

	cx := tm.Width / 2
	isDais := func(ch rune) bool { return ch == 'D' || ch == 'B' || ch == 'T' }
	tileAt := func(x, y int) rune {
		if y < 0 || y >= tm.Height || y >= len(tm.Tiles) || x < 0 || x >= len(tm.Tiles[y]) {
			return 0
		}
		return tm.Tiles[y][x]
	}
	for ty := 0; ty < tm.Height; ty++ {
		row := tm.Tiles[ty]
		for tx := 0; tx < len(row); tx++ {
			ch := row[tx]
			px := tx*TileSize - camX
			py := ty*TileSize - camY

			switch {
			case ch == '#':
				northFace := ty+1 < tm.Height && tileAt(tx, ty+1) != '#'
				southFace := ty > 0 && tileAt(tx, ty-1) != '#'
				if northFace {
					// 2.5D Gothic ashlar stone wall face (apse + nave north wall)
					fb.FillRect(px, py, TileSize, TileSize, ColStoneMid)
					fb.FillRect(px, py, TileSize, 1, ColStoneDark)
					fb.FillRect(px, py+5, TileSize, 2, ColStoneDark)
					fb.FillRect(px, py+6, TileSize, 1, ColInk)
					fb.FillRect(px, py+7, TileSize, 1, ColShadow)
					if ty == 0 && (tx == cx-3 || tx == cx+3) {
						// Stained-glass lancet (cobalt/gold/crimson).
						fb.FillRect(px+1, py+1, 6, 6, ColInk)
						fb.FillRect(px+2, py+2, 2, 4, ColArcane)
						fb.FillRect(px+4, py+2, 2, 4, ColGoldBright)
						fb.SetEmissivePixel(px+3, py+3, ColRose)
						fb.SetEmissivePixel(px+3, py+2, ColCream)
						fb.AddLight(float64(px+4), float64(py+10), 34.0, 0.85)
					} else if ty == 0 && tx >= cx-1 && tx <= cx+1 {
						// Rose window: 3-tile stained-glass composition.
						fb.FillRect(px, py+1, TileSize, 6, ColInk)
						dx := tx - cx
						if dx == 0 {
							fb.FillRect(px+2, py+2, 4, 4, ColGoldBright)
							fb.SetPixel(px+3, py+2, ColArcane)
							fb.SetPixel(px+4, py+2, ColRose)
							fb.SetPixel(px+3, py+4, ColCrimson)
							fb.SetPixel(px+4, py+4, ColArcane)
							fb.SetEmissivePixel(px+4, py+3, ColCream)
							fb.AddLight(float64(px+4), float64(py+12), 54.0, 0.95)
						} else if dx < 0 {
							fb.FillRect(px+3, py+2, 3, 4, ColArcane)
							fb.SetPixel(px+3, py+3, ColGoldBright)
						} else {
							fb.FillRect(px+2, py+2, 3, 4, ColCrimson)
							fb.SetPixel(px+4, py+3, ColGoldBright)
						}
					} else if ty == 0 && (tx == cx-2 || tx == cx+2) {
						fb.FillRect(px+2, py, 4, TileSize, ColStoneLight)
						fb.FillRect(px+5, py, 1, TileSize, ColStoneDark)
					} else if ty == 3 && (tx == cx-9 || tx == cx+9) {
						// Hanging banner.
						fb.FillRect(px+1, py+1, TileSize-2, 1, ColStoneDark)
						fb.FillRect(px+2, py+2, TileSize-4, 5, ColCrimson)
						fb.FillRect(px+2, py+2, TileSize-4, 1, ColGoldBright)
						fb.FillRect(px+4, py+3, 1, 3, ColGoldBright)
					} else if ty == 3 && (tx == cx-12 || tx == cx+12) {
						// Saint niche.
						fb.FillRect(px+2, py+1, 4, 6, ColStoneDark)
						fb.FillRect(px+3, py+2, 2, 4, ColStoneLight)
						fb.SetPixel(px+4, py+2, ColGoldBright)
					}
				} else if southFace {
					// Inner face of the south wall.
					fb.FillRect(px, py, TileSize, TileSize, ColStoneDark)
					fb.FillRect(px, py, TileSize, 2, ColInk)
					fb.FillRect(px+1, py+2, TileSize-2, 4, ColStoneMid)
					fb.FillRect(px, py+7, TileSize, 1, ColInk)
				} else {
					// Side wall / thick apse masonry.
					fb.FillRect(px, py, TileSize, TileSize, ColStoneDark)
					fb.FillRect(px+1, py+1, TileSize-2, 2, ColStoneMid)
					fb.FillRect(px+1, py+4, TileSize-2, 2, ColShadow)
					fb.FillRect(px, py+7, TileSize, 1, ColInk)
				}
			case ch == '<':
				fb.FillRect(px, py, TileSize, TileSize, ColStoneDark)
				fb.FillRect(px+1, py+1, TileSize-2, TileSize-2, ColGoldDark)
				fb.FillRect(px+2, py+2, TileSize-4, TileSize-4, ColCream)
			case ch == 'C' || ch == 'K':
				// Royal crimson-and-gold nave runner carpet.
				fb.FillRect(px, py, TileSize, TileSize, ColCrimsonDrk)
				fb.FillRect(px+1, py, TileSize-2, TileSize, ColCrimson)
				if tx == cx-1 {
					fb.FillRect(px, py, 1, TileSize, ColGoldBright)
				}
				if tx == cx+1 {
					fb.FillRect(px+TileSize-1, py, 1, TileSize, ColGoldBright)
				}
				if (tx+ty)%2 == 0 {
					fb.SetPixel(px+3, py+3, ColGoldDark)
					fb.SetPixel(px+4, py+4, ColGoldBright)
				}
			case isDais(ch):
				// Raised marble dais (dais/bishop/pulpit tiles).
				if (tx+ty)%2 == 0 {
					fb.FillRect(px, py, TileSize, TileSize, ColCobbleLight)
				} else {
					fb.FillRect(px, py, TileSize, TileSize, ColCobbleMid)
				}
				if !isDais(tileAt(tx, ty-1)) {
					fb.FillRect(px, py, TileSize, 1, ColGoldBright)
				}
				if !isDais(tileAt(tx-1, ty)) {
					fb.FillRect(px, py, 1, TileSize, ColGoldBright)
				}
				if !isDais(tileAt(tx+1, ty)) {
					fb.FillRect(px+TileSize-1, py, 1, TileSize, ColGoldBright)
				}
				if !isDais(tileAt(tx, ty+1)) {
					fb.FillRect(px, py+TileSize-3, TileSize, 3, ColStoneDark)
					fb.FillRect(px, py+TileSize-3, TileSize, 1, ColGoldDark)
				}
			case ch == 'S':
				// Three-step marble stair run.
				fb.FillRect(px, py, TileSize, TileSize, ColCobbleLight)
				fb.FillRect(px, py+2, TileSize, 1, ColStoneDark)
				fb.FillRect(px, py+5, TileSize, 1, ColStoneDark)
				if tx == cx-2 || tx == cx+2 {
					fb.FillRect(px, py, 1, TileSize, ColStoneDark)
				}
			default:
				// Checkered pale limestone & marble sanctuary flagstones
				if (tx+ty)%2 == 0 {
					fb.FillRect(px, py, TileSize, TileSize, ColCobbleLight)
					fb.FillRect(px, py, TileSize, 1, ColCobbleHi)
				} else {
					fb.FillRect(px, py, TileSize, TileSize, ColCobbleMid)
				}
				fb.FillRect(px, py+7, TileSize, 1, ColStoneDark)
				fb.FillRect(px+7, py, 1, TileSize, ColStoneDark)
			}

			// Interior sanctuary furniture & interactive markers
			ax, ay := px, py
			switch ch {
			case 'T':
				emitChapelProp("chapel_pulpit", tx, ty, px, py, func() {
					fb.FillRect(ax+1, ay+1, 6, 6, ColInk)
					fb.FillRect(ax+2, ay+2, 4, 4, ColWoodMid)
					fb.FillRect(ax+2, ay+2, 4, 1, ColWoodHi)
					fb.FillRect(ax+3, ay, 2, 2, ColCream)
					fb.SetEmissivePixel(ax+4, ay, ColGoldBright)
					fb.AddLight(float64(px+4), float64(py+2), 28.0, 0.8)
				})
			case 'p':
				emitChapelProp("chapel_pew", tx, ty, px, py, func() {
					fb.FillRect(ax, ay+2, TileSize, 5, ColInk)
					fb.FillRect(ax+1, ay+3, TileSize-2, 3, ColWoodMid)
					fb.FillRect(ax+1, ay+3, TileSize-2, 1, ColWoodHi)
				})
			case 'L':
				fb.AddLight(float64(px+4), float64(py+4), 42.0, 0.92)
				emitChapelProp("chapel_candelabra", tx, ty, px, py, func() {
					fb.FillRect(ax+3, ay+1, 2, 6, ColGoldDark)
					fb.SetEmissivePixel(ax+3, ay, ColGoldBright)
					fb.SetEmissivePixel(ax+4, ay, ColCream)
				})
			case 'f':
				emitChapelProp("chapel_font", tx, ty, px, py, func() {
					fb.FillRect(ax+1, ay+1, 6, 6, ColStoneLight)
					fb.FillRect(ax+2, ay+2, 4, 3, ColWaterLight)
				})
			}
			// P0 pulpit prop centered in front of the altar (11,2), facing the nave.
			if tx == 11 && ty == 2 {
				emitChapelProp("chapel_pulpit", tx, ty, px, py, func() {
					fb.DrawContactShadow(ax+4, ay+7, 8, 2)
					fb.FillRect(ax-1, ay-3, 18, 12, ColInk)
					fb.FillRect(ax, ay-2, 16, 10, ColWoodMid)
					fb.FillRect(ax+1, ay-1, 14, 3, ColGoldDark)
					fb.FillRect(ax+2, ay-1, 12, 2, ColCrimson)
					fb.FillRect(ax+4, ay+3, 2, 4, ColGoldBright)
					fb.FillRect(ax+2, ay+4, 6, 2, ColGoldBright)
				})
			}
		}
	}

	sort.SliceStable(ops, func(i, j int) bool { return ops[i].sortY < ops[j].sortY })
	for _, op := range ops {
		op.fn()
	}
	fb.ApplyLighting(game.TimeEvening)

	entities = appendRosterNPCEntities(e, camX, camY, entities)
	pScreenX := tm.PlayerX*TileSize - camX
	pScreenY := tm.PlayerY*TileSize - camY
	entities = append(entities, WorldEntity{
		Kind:    "player",
		ID:      e.Player.ClassID,
		TileX:   tm.PlayerX,
		TileY:   tm.PlayerY,
		ScreenX: pScreenX + 4,
		ScreenY: pScreenY + 7,
	})
	sort.SliceStable(entities, func(i, j int) bool { return entities[i].ScreenY < entities[j].ScreenY })
	return fb.Img, entities
}

// appendRosterNPCEntities emits P2 multi-NPC roster actors for the active
// city/zone; the legacy single N-tile NPC keeps its map-driven emission.
func appendRosterNPCEntities(e *game.Engine, camX, camY int, entities []WorldEntity) []WorldEntity {
	if e == nil {
		return entities
	}
	for _, st := range e.NPCStatesInCurrentZone() {
		if st.TileX < 0 || st.TileY < 0 {
			continue
		}
		entities = append(entities, WorldEntity{
			Kind:    "npc",
			ID:      st.ID,
			TileX:   st.TileX,
			TileY:   st.TileY,
			ScreenX: st.TileX*TileSize - camX + 4,
			ScreenY: st.TileY*TileSize - camY + 7,
		})
	}
	return entities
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
