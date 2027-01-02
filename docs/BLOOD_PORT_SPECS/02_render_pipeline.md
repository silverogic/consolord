# 02 — Render Pipeline

Sources: `internal/gfx/app.go`, `internal/gfx/tileset.go`,
`internal/gfx/interior.go`, `internal/gfx/wall_door.go`,
`internal/gfx/diag_wall.go`, `internal/gfx/landscape.go`,
`internal/gfx/render_policy.go`, `internal/gfx/shadow_engine.go`,
`internal/gfx/motion.go`, `internal/gfx/character_spec.go`,
`internal/ui/framebuffer.go`, `internal/ui/mapview.go`.
Base commit: `a9ca410`.

Two render paths exist: a **legacy 8px-tile CPU framebuffer**
(`internal/ui`, `ui.TileSize = 8`, `framebuffer.go:12`) and the **HD path**
used by the live client (`internal/gfx`, `HDTilePx = 32`,
`tileset.go:13`). The HD path is authoritative for interiors.

---

## 1. Explore frame composition (`App.drawExplore`, `app.go:1245-1742`)

1. **World bake (cached per `worldCacheKey{cityID, zone, tod, animFrame, monRev}`)**
   (`app.go:1259-1307`):
   - Interiors (tavern/chapel): `RenderHDInteriorRGBA(map, zone)` baked once
     per map into `a.interiorImg`; `animFrame` forced 0 (no water/prop anim).
   - Outdoors: `a.terrain = assets.ground.bake(map, isWilds, cityID)` then
     `dressGround` for non-wilds or alderbury/bruges; `RenderHDTilemapGPU`
     draws terrain onto `a.worldImg` (size `map.W*32 × map.H*32`).
   - Fallback (no HD tiles): `ui.RenderFullMapRGBAWithHD` 8px framebuffer.
2. **Camera**: smooth sub-pixel follow of `playerWorldX/Y` (tile centre +
   `MotionPose.OffsetX/Y`), viewport `innerW/H = w-20 × h-46`, world→screen
   scale `scale = 4.0` with `ratio = HDTilePx/ui.TileSize = 4.0`
   (`app.go:1248-1249, 1311-1348`). `camX/camY` snapped to 1/scale grid.
3. **Y-sorted draw list** (`drawEnt`, `app.go:1353-1374`): player, roster
   NPCs, HD buildings, props, interior props, monsters — sorted by
   `drawSortLess(groundY, layer)`: lower `groundY` first; ties broken by
   `layer` (`app.go:1237-1243, 1600-1602`). Player `layer` is always 0.
4. Per-entity: uniform scale via `snapPixelScale(targetH, spriteH, false)`
   (`sx == sy`, `scaleY` pose factor allowed), anchor `(footX - sw*ax, footY -
   sh)`, optional horizontal flip, ground/cast shadows, night tint, then
   `vp.DrawImage` (`app.go:1622-1699`).

### Interior prop layer convention (`interior.go:65-82, 357-368`)

`InteriorProp.Layer`: `-1` = behind the actor (chair/pew back), `0` = actor
baseline, `+1` = in front (chair front, counter-top beer). Props sharing a
`FootY` sort by `FootX`, then `Layer`, then `ID` (`interior.go:357-368`).
Pews emit `chapel_pew_up_back` (layer −1) + `chapel_pew_up_front` (+1) per
contiguous `'p'` run, `TargetH 56`, baseline `FootY = y*32 + 30`
(`interior.go:312-334`). Chairs from `game.SeatsForMap` emit
`<prop>_<variant>_back` (−1) / `_front` (+1) at `SitP0ChairTargetH`
(`interior.go:339-356`). Tavern K-counter pieces are `TargetH 44`
(`CounterTargetHPx`); keg 64, mugs 48 (`interior.go:138-143`), beer overlays
get `Layer: +1` (`interior.go:245-259`).

### `InteriorProps` table (zone → tile → prop id / target height)

| Zone | Tile | Prop ID | TargetH | FootY offset | Source |
|---|---|---|---|---|---|
| tavern | `K` (classified) | `tavern_counter_{h,corner_left,corner_right,arm_left,arm_right}` | 44 | `y*32+30` | `interior.go:198-234` |
| tavern | `R` runs | `tavern_bed` | 76 | `y1*32+30` | `interior.go:261-266` |
| tavern | `F` | `tavern_hearth` | 84 | `y*32+30` | `interior.go:275-276` |
| tavern | `t` | `tavern_table_plain` | 56 | `y*32+30` | `interior.go:277-278` |
| tavern | `O` | `barrel` | 30 | `y*32+30` | `interior.go:279-280` |
| tavern | `f` | `planter` | 40 | `y*32+24` | `interior.go:281-284` |
| tavern | counter front run | `beer_keg` dx16, `beer_mug` dx37/84/105, `beer_mugs` dx58 | 64/48 | front baseline | `interior.go:241-260` |
| chapel | `T` | `chapel_pulpit` | 84 | `y*32+30` | `interior.go:300-301` |
| chapel | `L` | `chapel_candelabra` | 72 | `y*32+30` | `interior.go:304-305` |
| chapel | `f` | `chapel_font` | 60 | `y*32+24` | `interior.go:306-308` |
| chapel | `p` run | `chapel_pew_up_back`/`_front` | 56 | run baseline | `interior.go:318-334` |

Counter-piece classifier `classifyTavernCounterTile` uses the 4-neighbourhood
(+lower diagonals for arms) of `'K'` cells (`interior.go:152-185`).

### Baked interior shell — `RenderHDInteriorRGBA` (`interior.go:377-422`)

Per-tile procedural painter `drawTavernTile`/`drawChapelTile`
(`interior.go:552+`), then rug/runner areas, `applyInteriorAmbient`,
`interiorSceneLighting` (glows + stained-glass beams),
`applyChapelFloorPools`, `applyInteriorGlows`, `applyInteriorPropShadows`,
`applyInteriorVignette`. Furniture is NOT baked — emitted via `InteriorProps`
through the Y-sorted list so actors overlap correctly. Offline equivalent:
`RenderHDInteriorFurnishedRGBA` (`interior.go:428-486`) sorts props + the
chapel bishop actor (`ChapelBishopStillRGBA`, `ChapelBishopTargetH`) by
(footY, layer) and draws with `scaleRGBA_NN` (nearest-neighbour).

---

## 2. HD terrain pipeline (`RenderHDTilemapGPU`, `tileset.go:109-320`)

- `HDTilePx = 32`; tiles come from `assets/tiles/*.png` keyed by name.
- Base fill `ui.ColMapBackdrop`, then optional baked `terrain` image drawn
  with the time-of-day `ColorScale` (`tileset.go:119-139`).
- Per-cell key selection by zone + `BaseAt` (`tileset.go:176-225`):
  tavern `#`→`wall` else `tavern_floor`; chapel `#`→`wall` else
  `chapel_floor`; outdoors `#`→`wall`/`cave_wall`, `:`→`cliff`, `_`→`stairs`,
  `"`→`wheat`, `~`→`water1/2` (alternates every 2 anim frames), `=`→`bridge`,
  `, ^ r u`→`grass`/`grass_flower` (1/7 hash chance), else cave `cave_floor` /
  wilds `dirt_path` / town `plaza` (checkerboard `(tx+ty)%2==0` on road tiles)
  or `cobble`.
- **Autotiled walls**: `#` cells use `WallConnMask` (4-bit cardinal
  N/E/S/W over `#`/gate tiles) + `WallDiagMask` (4-bit diagonal concave
  corners) → `WallDoorCache.wallTile(mask, diag, tileHash(tx,ty)%4)` — 32×32
  ashlar tile with variant 0–3 (`tileset.go:230-240`,
  `wall_door.go:87-123, 226+`).
- **Contact shadows**: 3-step dark rects on ground south/east of `#` walls
  (`tileset.go:259-271`); doorway apron under `T A F H D V`
  (`tileset.go:273-282`); gatehouse arch `> < 1 2` via
  `gateTile(horiz)` (`tileset.go:284-294`).
- **Two-pass diagonal walls (D1)**: pass 1 draws floor/wall for `'/' '\'`
  base cells and `continue`s (`tileset.go:154-174`); pass 2 (after all cells)
  draws `diagWallTile(dir, endMask, variant)` into a padded layer
  (`DiagWallOverhangPad`) so 45° overhangs cover neighbouring tiles without
  being overdrawn (`tileset.go:298-319`, `diag_wall.go:280-380`).
- `detailTile` adds deterministic hash-based grass tufts/flowers, water glints,
  and path/plaza edge blending (`tileset.go:22-78`); `drawGlow`/`drawMotes`
  add animated light pools and drifting motes (`tileset.go:80-105`).

### `WallDoorCache` (`wall_door.go:1154-1209`)

- `walls map[int]*ebiten.Image` key `(diagMask<<6)|(mask<<2)|(variant&3)`.
- `diagWalls map[int]*ebiten.Image` key `(dir<<10)|(endMask<<2)|(variant)`.
- `gateH/gateV` single cached gate tiles.
- `doors map[doorCacheKey][12]*ebiten.Image` — 12-frame smooth door-open
  animation per (style, glow colour); `doorFrame(style, openProgress, glow)`
  picks frame `round(p*11)`.
- Generators: `RenderHDWallWithCornersRGBA` (32×32), `RenderHDGateTileRGBA`
  (32×32), `RenderHDDoorRGBA` (`DoorStyle` tavern/chapel/arch, 40×52 native,
  `wall_door.go:31-45, 629+`), `RenderHDDiagonalWallLayerRGBA` (32×32 in
  padded layer).

### Legacy 8px fallback (`internal/ui`)

`Framebuffer` RGBA canvas, `TileSize = 8`; `DrawWallTile/DrawGrassTile/...`
per-symbol painters (`ui/mapview.go:125-258`), ops sorted by `sortY` then
entities by `ScreenY` (`mapview.go:445-448, 688`). `ApplyLighting(tod)`
applies the per-pixel time-of-day grade (§4). HD building/prop PNGs override
procedural sprites via `hdLoaded`/`emitOrDraw` entity list.

---

## 3. Character sprite scaling

- Canonical paper-doll canvas: **128×160** logical px
  (`character_spec.go:52-100`, `CanvasWidth/Height`, `BodyRatio 2.7`,
  sockets e.g. `TopY 27, NeckY 72, HipY 116, FootY 155`).
- Explore display: `drawEnt.targetH = 72` for the player
  (`app.go:1410`), NPCs/monsters similar; buildings/props carry their own
  `TargetH` (e.g. interior props above).
- Scale rule: `sc = snapPixelScale(targetH, spriteH, false)`
  (`render_policy.go:56-76`). For a 160-px-tall sprite → `target < src` →
  downscale branch → `dst = round(72) = 72` → **scale = 72/160 = 0.45**,
  uniform (`sx == sy`; `sy` additionally multiplied by pose `ScaleY`, always
  1.0 in current clips — "zero rubber stretch", `motion.go:355-357`).
- Filtering: `ebiten.FilterNearest` everywhere via `newPixelDrawOptions()`
  (`render_policy.go:9-15`); all GeoM translations snapped to integer pixels
  (`snapPixel`, `snapGeoMTranslation`, `render_policy.go:19-40`).
- Sprite origin: bottom-centre anchor — translate `(-sw*ax, -sh)` then scale,
  then translate to `(footX, groundY - bob)` (`app.go:1640-1678`). Player
  `anchorX = 0.5`, `flip = FacingLeft`, `bob = pose.Bob*scale -
  footBaseline - 4` (seated pew variant adds +4, `app.go:1229-1235`).
- Character creation preview uses clean 0.5-step scales (2.5×/2.0× of 128×160)
  (`app.go:874-881`).

---

## 4. Night / time-of-day tint

### 4.1 HD terrain `ColorScale` (`tileset.go:121-132`)

Applied to terrain tiles only (not interiors — `isTavern/isChapel` skip):

| TimeOfDay | (cr, cg, cb) |
|---|---|
| Morning | (1.03, 0.99, 0.94) |
| Noon | (1.0, 1.0, 1.0) — no tint |
| Evening | (1.06, 0.90, 0.78) |
| Night | (0.42, 0.53, 0.78) |

### 4.2 Sprite night pass (`app.go:1696-1698`)

At `TimeNight`, entities flagged `nightFx` (buildings except smithy/tavern/
chapel, trees, most props) get `ColorScale.Scale(0.48, 0.59, 0.81, 1)`.
Door overlay at night: `(0.58, 0.66, 0.84)` (`app.go:1615-1617`).

### 4.3 Legacy framebuffer `ApplyLighting` (`framebuffer.go:121-176`)

Per-pixel additive grade (skips `Emissive` pixels):

- Morning: `r+10, g+6, b-6`
- Evening: `r+18, g-6, b-16`
- Night: point-light accumulation — for each `PointLight{x,y,radius,warmth}`,
  `t = 1 - dist/radius`, `best = max(t²·warmth)`; lit px:
  `r = r·(0.38+0.68·best) + 30·best`, `g = g·(0.40+0.55·best) + 16·best`,
  `b = b·(0.56+0.24·best)`; unlit px: `r·0.34, g·0.38, b·0.56`.
- Interior renders hardcode `fb.ApplyLighting(game.TimeEvening)`
  (`mapview.go:449, 675`).

### 4.4 Cast shadows (`shadow_engine.go:240-270`)

`DayLight(tod)` returns `ShadowLight{Azimuth, Elevation, Strength, ShadowRGB}`:

| ToD | Azimuth (rad) | Elevation | Strength | RGB |
|---|---|---|---|---|
| Morning | π·0.16 | 0.48 | 0.36 | warm {0.04,0.03,0.02} |
| Noon | π·0.28 | 0.85 | 0.44 | warm |
| Evening | π·0.18 | 0.40 | 0.42 | warm |
| Night | π·0.30 | 1.05 | 0.24 | cool {0.025,0.045,0.085} |

Buildings get baked contour-hugging shadow (`buildingShadowImage`,
pad 12×16 `wall_door.go:42-45`) + directional `DrawCastShadow` at half alpha;
other sprites get `DrawGroundShadow` with `lift = bob+4` when airborne
(`app.go:1649-1676`). Interior props skip ground shadows (`!d.interiorProp`).

---

## 5. Palette (exact hex)

### Limestone wall ramp (`wall_door.go:50-60`)

| Name | Hex |
|---|---|
| colWallInk | #231B17 |
| colWallMortar | #3E362D |
| colWallDeep | #4E463B |
| colWallShadow | #61584B |
| colWallMid | #7A7060 |
| colWallMidWarm | #837866 |
| colWallLight | #998E7A |
| colWallHi | #B4A890 |
| colWallCap | #C4B89F |
| colWallMossDark | #45572C |
| colWallMossMid | #62763B |

### Oak / iron / brass (`wall_door.go:63-72`)

| Name | Hex |
|---|---|
| colOakInk | #231B17 |
| colOakDark | #432918 |
| colOakShadow | #5A3821 |
| colOakMid | #754B2C |
| colOakLight | #8F613B |
| colOakHi | #AA7A4E |
| colIronDark | #2C2928 |
| colIronMid | #4B4847 |
| colIronHi | #74716F |
| colBrass | #D6A64E |

### Interior palette (`interior.go:20-42`)

| Name | Hex | Role |
|---|---|---|
| colIntInk | #231B17 | outlines / void |
| colIntPlaster | #D6C8B0 | wall plaster |
| colIntPlasterSh | #AC9C84 | plaster shade |
| colIntWoodDark | #3A2418 | wainscot/void base |
| colIntWoodMid | #6E452A | floor mid |
| colIntWoodLight | #A87446 | floor light |
| colIntWoodHi | #D4A56A | floor highlight |
| colIntCrimson | #B63E42 | rug/runner |
| colIntCrimsonDk | #74222A | rug dark |
| colIntGold | #F5C85A | trim |
| colIntGoldDark | #C28A28 | trim dark |
| colIntBlue | #4A6EC8 | stained glass |
| colIntBlueDeep | #2E468E | glass deep |
| colIntRose | #DF7888 | glass rose |
| colIntFire | #F28E36 | firelight |
| colIntFireHot | #FFE292 | flame hot |
| colIntCandle | #FFE9A8 | candle |
| colIntPewter | #8A8E90 | metal |
| colIntBottleGr | #5E865A | bottle green |
| colIntCoolDark | #10141 6→#101416 | cold shade (see note) |
| colIntWarmDark | #140E0A | warm shade |

Note: `colIntCoolDark` literal is `color.RGBA{0x10, 0x14, 0x22, 0xFF}`
= **#101422** (`interior.go:41`).

### Misc HD colours cited in tileset

Water glint/sparkle `ui.ColWaterGlint/ColWaterSparkle`, grass
`ColGrassTuftShadow/ColGrassBladeMid/ColWildflowerPetal/ColGrassEdgeBlend/
ColWaterBankShadow`, wall-shadow `#140E0A` @ alphas 0x6E/0x3C/0x1A (south) and
0x48/0x1E (west), doorway apron `#140E0A`@0x4A + `#968A76`@0xCC +
`#B8AC94`@0xCC — all in `tileset.go:32-44, 263-281`.

---

## 6. Summary for a Blood port

- Tile size: logical 8 px (legacy) / 32 px HD; explore viewport renders world
  at `scale = 4.0` screen px per HD px (1 screen px = 1 HD px before the ×4
  viewport zoom — effectively 4× nearest upscale of the 8px logical grid).
- Draw order: baked terrain → sorted entities (groundY asc, layer −1/0/+1) →
  per-entity shadow → sprite → night tint → glows/motes.
- Interiors: fully baked floor/walls + prop sprites Y-sorted with actors;
  layer −1 behind, +1 in front at equal FootY.
- Character: 128×160 canvas → 72 px display (×0.45 nearest), bottom-centre
  anchor at foot baseline `tileY*8+7` (8px grid) / `tileY*32+30` prop baseline.
- Palette + tint tables above are sufficient to reproduce day/night look.
