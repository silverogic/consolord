# 07 — Camera, Lighting & Animation Timing

Sources: `internal/gfx/app.go`, `internal/gfx/motion.go`,
`internal/gfx/attack_motion.go`, `internal/gfx/run_rules.go`,
`internal/gfx/render_policy.go`, `internal/gfx/shadow_engine.go`,
`internal/gfx/wall_door.go`, `internal/gfx/tileset.go`,
`internal/gfx/interior.go`, `internal/gfx/landscape.go`,
`internal/gfx/npc_render.go`, `internal/gfx/building_meta.go`,
`internal/ui/framebuffer.go`, `internal/ui/mapview.go`,
`internal/ui/buildings.go`, `internal/game/world.go`,
`internal/game/state.go`, `internal/game/npc_runtime.go`,
`internal/game/tilemap.go`, `internal/data/npc_schedule.go`,
`internal/data/npc_roster.yaml`.
Base commit: `3612de6`.

All timings are in **ticks at 60 fps** (`a.tick++` per `Update`,
`app.go:219`). There is no separate "frame" unit: 1 tick = 1/60 s.

---

## 1. Camera & viewport

### 1.1 Screen / canvas sizes

- Backbuffer: `ScreenW = 1600`, `ScreenH = 900` (`app.go:22-23`).
- HUD layout (`computeHUDLayout`, `app.go:918-952`):
  - Top bar `y 6..74`; main area `x 10..1198`, `y 80..876`
    (`mainW = 1188`, `mainH = screenH-124 = 776`).
  - With side panel hidden (`Tab`): `mainW = screenW-20 = 1580`.
  - Bottom hotkey ribbon `y screenH-38..screenH-6`.
- Explore viewport inside the main panel (`drawExplore`, `app.go:1250-1251`):
  `innerX = x+10`, `innerY = y+10`, `innerW = w-20`, `innerH = h-46`.
  At 1600×900 with side panel: **1168 × 730 px** world viewport.
- Other "viewport" sizes that exist (for the 72/240/400 question):
  - `72` = canonical explore **entity display height** (`targetH: 72`,
    `app.go:1410,1478,1589`; not a viewport).
  - `240×160` = legacy test-only `RenderWorldSceneRGBA` framebuffer
    (`internal/ui/pixel_test.go:32-44`).
  - `400` = character-creation preview viewport height
    (`computeCreationLayout`, `app.go:854-856`; frame `y 78..486`,
    viewport `+4` inset → 400 px tall).
  - `320×400` = high-detail paper-doll source canvas
    (`ui_layout_test.go:78-79`).

### 1.2 Camera model (`drawExplore`, `app.go:1309-1348`)

- **No zoom control.** Fixed `scale = 4.0` screen px per HD terrain px
  (`app.go:1248`), `ratio = HDTilePx/ui.TileSize = 4.0` (`app.go:1249`).
- Camera target = player world position in **8 px logical units**:
  `playerWorldX = Map.PlayerX*8 + 4 + pose.OffsetX`,
  `playerWorldY = Map.PlayerY*8 + 4 + pose.OffsetY` (`app.go:1310-1312`).
- View size in logical units: `viewW = innerW/scale`,
  `viewH = innerH/scale` (`app.go:1315-1316`).
- Follow rule: camera centres on the player —
  `camX = playerWorldX - viewW/2`, `camY = playerWorldY - viewH/2`
  (`app.go:1319-1320`).
- **Map-edge clamping** (`app.go:1321-1330`):
  - If `worldW <= viewW`: `camX = -(viewW-worldW)/2` (centre the world,
    letterbox). Else clamp `camX` to `[0, worldW-viewW]`.
  - Same for Y. `worldW/H` come from the 8 px framebuffer
    (`map.W*8 × map.H*8`, via `ui.RenderFullMapRGBAWithHD`,
    `mapview.go:38-40`) even on the HD path.
- **Snap**: `camX = round(camX*scale)/scale` (`app.go:1332-1333`) —
  camera quantised to the 1/4-px (¼ logical px) grid so the ×4 HD blit
  lands on integer screen pixels.
- Blit transform (`app.go:1338-1347`): `Translate(-camX*ratio,
  -camY*ratio)`, `Scale(scale/ratio)=1`, `Translate(innerX,innerY)`,
  then `snapGeoMTranslation`. HD path draws `worldImg` (map.W*32 ×
  map.H*32) 1:1 in HD px; legacy path draws the 8 px framebuffer with
  `Scale(4,4)`.
- **No screen shake** anywhere in the codebase (no `shake` symbol).
  Camera is perfectly smooth — sub-pixel follow via `pose.OffsetX/Y`
  (`computeWalkTransform`), snapped per-frame.
- **Culling**: draw-list entries outside
  `footX ∈ [innerX-256, innerX+innerW+256]`,
  `groundY ∈ [innerY-8, innerY+innerH+targetH+16]` are skipped
  (`app.go:1623`).

### 1.3 Legacy CPU camera (`internal/ui/mapview.go:43-67`)

`RenderWorldSceneRGBA(e, fbW, fbH, animFrame)`: same centre-and-clamp
rule in 8 px units, integer `camX/camY` (no sub-pixel snap, no zoom):
`camX = playerPxX - fbW/2` clamped to `[0, worldW-fbW]`, centred when
world smaller (`mapview.go:55-66`). Entities screen pos =
`tile*8 - cam` (`mapview.go:130-131, 263-264`).

### 1.4 Camera-adjacent motion

- Water/anim frame: `animFrame++` every `tick%30==0` (`app.go:220-222`)
  → 2 anim frames per second. `~` water alternates `water1/water2`
  every **2 anim frames** = 1 s period (`tileset.go:140-143`).
- `drawRipples` on water uses `a.tick` directly (`app.go:1350`,
  `landscape.go:190-203`).
- `drawMotes` (fireflies/dust): 32 particles, drift
  `tick/(3+i%5)` / `tick/(5+i%6)` px per tick, vertical sine
  `sin(tick/60 + i)*7` (`tileset.go:91-105`). Night tint
  `(a, a, a/3)` with `a = 120+105*sin(2t)`.
- `drawGlow` (lamp/window glow pools): 7 concentric circles, radius
  `i*(5+sin(tick*0.09)*0.35)`, alpha base 5 day / 17 night
  (`tileset.go:80-89`).

---

## 2. Lighting & night

### 2.1 Game clock → time-of-day buckets

- `Engine.DayMinutes` is minutes 0..1439 (`state.go:132`); starts at
  `9*60` = 09:00 (`state.go:223`).
- Real-time mapping (`app.go:259-262`): every `tick%20==0` →
  `AdvanceMinutes(1)` → **1 game-minute per 20 ticks (3 game-min/sec);
  a full 24 h day = 8 real minutes** (comment verbatim at `app.go:260`).
- Bucket function `timeOfDayFromMinutes` (`world.go:7-19`):

  | Bucket | Hours (h = mins/60 % 24) |
  |---|---|
  | `TimeMorning` | 5 ≤ h < 9 |
  | `TimeNoon` | 9 ≤ h < 17 |
  | `TimeEvening` | 17 ≤ h < 21 |
  | `TimeNight` | else (21–24, 0–5) |

- `AdvanceMinutes` wraps at 1440, increments `Day`, resets
  `DrankAle`, refreshes market (`world.go:22-34`). Other minute costs:
  pray +15 (`world.go:56`), combat +15 (`combat.go:225`), city-hop gate
  +25 (`world.go:204`). Tavern entry sets `DayMinutes = 7*60`
  (`tavern.go:72`); chapel likewise (`tavern.go:73` sets Time=Morning).
- Time is **bucketed, not continuous** — there are no dawn/dusk
  gradients in game time; tint switches instantly at bucket edges.
  `Time.Key()` strings at `state.go:47-56`.

### 2.2 HD terrain tint (`tileset.go:121-132`)

Fullscreen multiplicative `ColorScale` on baked ground + each terrain
tile, **outdoors only** (skipped for tavern/chapel interiors):

| TimeOfDay | (cr, cg, cb) |
|---|---|
| Morning | (1.03, 0.99, 0.94) |
| Noon | (1.0, 1.0, 1.0) — no tint |
| Evening | (1.06, 0.90, 0.78) |
| Night | (0.42, 0.53, 0.78) |

`ui.ColMapBackdrop` base fill first (`tileset.go:119`).

### 2.3 HD sprite/entity night pass (`app.go`)

Per-entity `ColorScale` multipliers, applied in the draw loop:

| Condition | Scale | Source |
|---|---|---|
| `TimeNight` && (`nightFx` \|\| `isBuilding` \|\| `tree`) | (0.48, 0.59, 0.81, 1) | `app.go:1696-1698` |
| Tree canopy | (0.85, 0.91, 0.84, 1) + alpha 0.38 when occluding player | `app.go:1680-1695` |
| Door overlay at night | (0.58, 0.66, 0.84, 1) | `app.go:1615-1617` |
| Landscape backdrop at night | (0.48, 0.56, 0.78, 1) | `landscape.go:306-308` |
| Battle-foreground props | (0.66, 0.67, 0.72, 1) | `landscape.go:383` |

Window/lamp/sign/forge glow masks (all gated `Night || Evening` where
noted):

- `lightWindowsMeta` (`landscape.go:331-357`): per `BuildingMeta.
  WindowPoints[]` — `WindowPoint{U,V,W,H}` normalised anchors, U from
  left, **V from TOP** (`building_meta.go:90-97`). Draws warm pane
  `{0xF2,0xB4,0x5C,190}` sized `w*W × h*H` (fallback `w*0.07 × h*0.09`,
  default point `{0.5, 0.36}`) then `drawGlow`. Called for every
  building at `TimeNight || TimeEvening` (`app.go:1713-1715`).
- `buildingStateFXMeta` (`app.go:2113-2155`): chimney smoke (3 puffs,
  `age=(tick/5+i*11)%33`, alpha `96-age*3`), smithy forge flicker
  (base alpha 64 day / 120 night, `tick*0.31`/`0.83` sines), tavern sign
  lamp (night only, pulse `sin(tick*0.12)*6`).
- `drawGlow` pools on props flagged `glow` (lantern height factor 0.76,
  default 0.36 of targetH) — `app.go:1731-1737`.
- Prop glow/lantern flags set in draw-list construction (e.g.
  `lantern` → `nightFx`/`glow`).

### 2.4 Interior lighting (fully baked, no per-frame cost)

`RenderHDInteriorRGBA` order (`interior.go:377-422`): tiles →
`applyInteriorAmbient` → `interiorSceneLighting` →
`applyInteriorBeams` → `applyChapelFloorPools` (chapel) →
`applyInteriorGlows` → `applyInteriorPropShadows` →
`applyInteriorVignette`.

- **Ambient wash** (`interior.go:1280-1300`): tavern tint
  `{0xFF,0xDC,0xB4}` @ 0.055; chapel `{0xB8,0xC8,0xE2}` @ 0.075 —
  uniform `blendToward` over the whole bake.
- **Glow model** (`interiorGlow`, `interior.go:45-53`; rasteriser
  `applyInteriorGlows` `interior.go:1302-1329`): radial falloff
  `a = (1-d)² * str`, skipped below `a ≤ 0.004` and above `minY`
  (keeps floor pools off the wall glass). Parameters per source:
  - Tavern windows `isTavernWindow(tx)` = tx ∈ {6,18,24}
    (`interior.go:781`): two glows per window — floor pool
    `(x, y=40, warm {0xF5,0xC8,0x5A}, r=125, str=0.42, minY=32)` +
    glass halo `(y=12, {0xFF,0xE0,0x9C}, r=46, str=0.24)`
    (`interior.go:1171-1179`).
  - Marker props: hearth → fire `{0xF5...colIntFire}` r155 s0.52 +
    hot core r78 s0.30; bar r128 s0.34; beer_keg r120 s0.30; tables
    r62 s0.26 (`interior.go:1180-1196`). Wall `#`/`|` cells on rows
    ty ∈ {3,7} → candle glow r84 s0.30 (`interior.go:1197-1210`).
  - Chapel: rose-window halo r118 s0.22; candelabra r92 s0.36;
    pulpit r96 s0.34; sconce rows from `chapelSconceRows`
    (`chapel_scene.go:82`) → r82 s0.30 at wall tiles (`interior.go:
    1244-1275`).
- **Beams** (`interiorBeam`, `interior.go:55-57`; `applyInteriorBeams`
  `interior.go:1331-1369`): vertical shafts `y0=34 → y1=reach`,
  width `halfW*(0.55+0.75t)` widening downward, alpha
  `side² * str * (1-t)^1.25`, optional `slant` px per row.
  Chapel rose window = 3 shafts (blue/amber/crimson, halfW 8.5/9.5/8.5,
  str 0.34/0.32/0.28) + 2×3 apse lancet shafts at cx±3 tiles,
  `slant=∓0.36`, str 0.28/0.26/0.22 (`interior.go:1214-1243`).
- **Floor pools** (`applyChapelFloorPools`, `interior.go:1374-1402`):
  `softEllipseLight` ellipses `(1-d)²*str`, floor-only (`y ≥ HDTilePx+2`),
  rose pool at `daisRow*32+22` (fallback y=150), lancet pools at
  `poolY-16`, nave pool at `stepsRow*32+42` str 0.10.
- **Prop shadows** (`applyInteriorPropShadows`, `interior.go:1479-1518`):
  soft ellipse `(1-d)²*strength` blended toward `{0x14,0x10,0x0E}`;
  layer −1 props skipped (back layer shares front's shadow);
  footprint table `interiorPropShadowFootprint`.
- **Vignette** (`applyInteriorVignette`, `interior.go:1520-1544`):
  38 px edge range, `a = (1-edge/38)^1.7 * 0.44`, colours tavern
  `{0x12,0x0F,0x1A}`, chapel `{0x0C,0x11,0x1E}`.

### 2.5 Legacy 8 px framebuffer lighting (`internal/ui`)

`Framebuffer.ApplyLighting(tod)` (`framebuffer.go:121-176`) — per-pixel,
skips `Emissive` pixels (`SetEmissivePixel` marks lit windows/lanterns,
`framebuffer.go:63`):

- Morning: `r+10, g+6, b-6`; Evening: `r+18, g-6, b-16`
  (`framebuffer.go:134-141`).
- Night: point-light accumulation over `fb.Lights`
  (`{x,y,radius,warmth}`, e.g. smithy forge `AddLight(x0+12, y0+16,
  22.0, 0.72)` `buildings.go:186`):
  `t = 1 - dist/radius`, `best = max(t²·warmth)`; lit px
  `r=r(0.38+0.68b)+30b`, `g=g(0.40+0.55b)+16b`, `b=b(0.56+0.24b)`;
  unlit px `r*0.34, g*0.38, b*0.56` (`framebuffer.go:142-166`).
- Interiors hardcode `ApplyLighting(TimeEvening)` (`mapview.go:449,675`).

### 2.6 Cast / contact shadows (`shadow_engine.go`)

`DayLight(tod)` (`shadow_engine.go:259-270`) → `ShadowLight{Azimuth,
Elevation, Strength, ShadowRGB}`:

| ToD | Azimuth (rad) | Elevation | Strength | RGB |
|---|---|---|---|---|
| Morning | π·0.16 | 0.48 | 0.36 | warm {0.04,0.03,0.02} |
| Noon | π·0.28 | 0.85 | 0.44 | warm |
| Evening | π·0.18 | 0.40 | 0.42 | warm |
| Night | π·0.30 | 1.05 | 0.24 | cool {0.025,0.045,0.085} |

Azimuth 0 = shadow to screen-right, +π/2 toward viewer
(`shadow_engine.go:240-243`).

`ProjectShadow(light, height, lift)` (`shadow_engine.go:285-305`):
`length = 1/tan(elevation clamped [0.15, π/2-0.05])`,
`ScaleY = min(0.24, 0.06+length·|sinAz|·0.12)`,
`Shear = length·cosAz·0.3`,
`OffsetX/Y = lift·length·(cosAz, sinAz·0.5)`,
`Blur = 0.6 + height·0.012·length + lift·0.05`,
`Alpha = strength/(1+lift·0.02)` clamped 0..1.

Rasteriser `drawGroundShadow` (`shadow_engine.go:341-387`): contact
drop = silhouette shifted `clamp(shear*4, ±3)` px right, alpha ×0.45;
projection = vertically flipped, ground-foreshortened sprite
(`Scale(-sy*ScaleY)` + `Skew(atan(shear))`), 1 tap or 4-tap blur when
`Blur > 0.9`. `DrawGroundShadow` = contact+projection (characters,
monsters, props; `lift = bob+4` when airborne, `app.go:1669-1676`);
`DrawCastShadow` = projection only at `Alpha*0.5` for buildings
(`app.go:1664-1668`). `noGroundShadow` exempts campfire/candles/
lantern/flowers/etc. and all `tavern_*`/`chapel_*` props
(`shadow_engine.go:403-409`).

### 2.7 Baked contour contact shadow — `BakeBuildingShadowRGBA`

(`wall_door.go:1007-1147`; pads `BuildingShadowPadX=12`,
`BuildingShadowPadB=16`, `wall_door.go:42-45`; output size
`(w+24) × (h+16)`, drawn at `(-12, 0)` relative to sprite, cached per
sprite in `a.buildingShadowImage`, `app.go:2032-2046`).

Algorithm:
1. `ComputeBuildingBottomContour`: per column x, lowest opaque row
   (alpha > 32768), −1 if empty (`wall_door.go:1009-1023`).
2. `maxY` = lowest contour row; `groundCutoff = maxY - max(12, h*14/100)`
   — only bottom ~14 % of sprite counts as ground contact (excludes
   eaves/signs) (`wall_door.go:1040-1053`).
3. Gap bridging: columns with `grounded[x] < 0` get interpolated
   `(left+right)/2` when both neighbours within ≤3 px and span ≤4
   (`wall_door.go:1057-1081`).
4. Per grounded column, three layers composited via **max-alpha**
   accumulation (`plotMax`, no banding) (`wall_door.go:1083-1134`):
   - Broad soft shadow: dx∈[-5,8], dy∈[-2,11], elliptical falloff
     `a = (1-d)²·116`, centre offset (−1.5, −3)/normalised (7, 8.5).
   - AO skirt: dy 0..5, centre a = 168−26·dy; side taps ±1 @ 88 %/82 %,
     ±2 @ 68 %/62 % (dy≥1).
   - Base contact line: (0,by)=228, (0,by+1)=198, (−1,by+1)=165,
     (+1,by+1)=175.
5. Colour `{0x14,0x0E,0A}` warm dark-earth, never pure black
   (`wall_door.go:1136-1145`).

---

## 3. Animation & motion timing

### 3.1 Master tick table

| Constant | Value | Location |
|---|---|---|
| `ScreenW/H` | 1600×900 | `app.go:22-23` |
| `walkDuration` | **14 ticks** (~233 ms) per tile step | `app.go:24` |
| `monWalkDuration` | 14 ticks | `app.go:25` |
| `AttackDurationTicks` | **20 ticks** (~333 ms) | `attack_motion.go:20` |
| `sitDownFrames` / `standFrames` | 6 / 6 ticks (~0.10 s) | `motion.go:28-32` |
| `SitClip.Duration` | 120 ticks seated loop | `motion.go:497` |
| `IdleClip.Duration` | 96 ticks breathing loop | `motion.go:104` |
| `WalkClip.Duration` | = walkDuration = 14 | `motion.go:130` |
| `TalkClip.Duration` | 18 ticks | `motion.go:188` |
| `HurtClip.Duration` | 14 ticks | `motion.go:205` |
| `PullClip.Duration` | 20 ticks | `motion.go:517` |
| `MotionRun` override | dur = **9 ticks** | `motion.go:327-329` |
| `MotionSupine/Bow/Pull` | 64 ticks | `motion.go:340-342` |
| `animFrame` period | 30 ticks (0.5 s) | `app.go:220-222` |
| Game clock | 1 game-min / 20 ticks | `app.go:259-262` |
| NPC patrol step | every **70 ticks** (~1.17 s) | `app.go:265` |
| Monster AI step | every **54 ticks** (~0.9 s) | `app.go:274` |
| Door transition | **36 ticks** (0.6 s) | `app.go:1947-1948` |

### 3.2 Walk / run cycle

Trigger: each successful `engine.Move` → `playerMotion.Trigger(
MotionWalk|MotionRun, dx, dy)` (`app.go:579-583`); gait from
`playerMoveState(zone, F held)` — run only outdoors, never in
tavern/chapel (`run_rules.go:17-28`). One tile per trigger; key repeat
is gated by `IsMoving()` (`app.go:543`).

- `Trigger(MotionWalk)`: `steps++`, `MaxTime=14`, `Timer=max(1,13)` —
  starts immediately at stride frame 1 (`motion.go:326-333`).
- `Update`: `Timer--`; at 0 → `MotionIdle` (`motion.go:296-309`).
- Position glide `computeWalkTransform` (`app.go:2875-2898`):
  `progress = 1 - Timer/14`, `off = -dir·(1-progress)·8px·worldScale`
  — exponential-looking linear glide covering exactly one tile per
  14 ticks; `bob = sin(π·progress)·0.6` px (≤0.6 px dip);
  `ScaleY` always 1.0.
- Frame names: `stridePhase(elapsed, steps) = steps%2*4 +
  clamp(elapsed*4/14, 0..3)` → `stride0..stride7` (`motion.go:352-354`);
  `Run` flag swaps to `run{phase/2}` (`motion.go:421-423`).
- Arm counter-swing: `swing = cos(phase·π/4)` (×0.55 up/down),
  weapon angle `−swing·0.075` (`motion.go:425-434`).
- Gait cadence decoupled from travel: `gaitPhase =
  ((steps%2 + prog)·0.5)·1000 % 1000` — one full L+R cycle = 2 tile
  steps → walk 28 ticks/cycle, run 18 (`motion.go:435-438`).
- `footShift` boot correction: per-phase mid-travel points
  `[2, 5, 8.5, 12]` px, `travel = (mid-elapsed)·32·160/(14·72)`,
  `DY = bob·4·160/72 − 6` (`motion.go:358-372`).
- `MotionRun` pose overrides offsets to `-d·(1-prog)·8` directly
  (`motion.go:414-417`) — same 1-tile glide, faster 9-tick cycle.

### 3.3 Attack — 4-key phase table

Clip: `AttackClip`, `Duration=20`, non-looping (`motion.go:160-183`).
Single timeline `ready → windup → strike → follow → recover → ready`
(`attack_motion.go:8-15`).

**`AttackKeyPhases = {240, 470, 600, 820}`** — these are **thousandths
of clip progress (0..1000)**, i.e. ticks {4.8, 9.4, 12, 16.4} of the
20-tick clip, not ticks themselves (`attack_motion.go:64-66`).
`attackKeyBands = {355, 535, 710}` map live phase → nearest key
(`attack_motion.go:71-89`).

Keyframe table `attackMotionKeys` (`attack_motion.go:150-191`), `at`
= progress 0..1, fields: `lean` (spine rad), `shift`/`dip` (hip),
`wx,wy,wz` weapon-hand goal, `ox,oy,oz` off-hand goal,
`bladeSide`/`bladeFront` weapon rotation (image-space rad),
`wscale` front/back weapon scale:

| at | Role | lean | shift | dip | wx,wy,wz | ox,oy,oz | bladeSide | bladeFront | wscale |
|---|---|---|---|---|---|---|---|---|---|
| 0.00 | rest | 0 | 0 | 0 | 1.2,−14.5,0.3 | −1.2,−14.5,0.3 | 0 | 0 | 1 |
| 0.24 | windup | −0.16 | −1.8 | 1.3 | 6.5,3.0,−4.5 | −5.5,−5.0,4.0 | −0.80 | −0.28 | 0.97 |
| 0.47 | strike | 0.20 | 3.0 | 0.3 | −1.5,−2.5,11.5 | −3.0,−8.0,1.5 | 0.0 | −0.85 | 0.9 |
| 0.60 | follow | 0.34 | 4.0 | 0.9 | −9.0,−8.5,8.0 | 3.5,−10.5,−1.5 | 0.08 | −1.72 | 0.85 |
| 0.82 | recover | 0.12 | 1.1 | 0.2 | 0.5,−12.5,2.5 | −1.5,−13.0,0.6 | 0.04 | −0.18 | 0.96 |
| 1.00 | rest | = 0.00 frame | | | | | | | |

Interpolation: piecewise `lerpAttackFrame` with `ramp` easing between
keys (`attack_motion.go:193-228`). Only melee weapons
(`knight_sword`, `merchant_dagger`, `forge_hammer`) get the arc
(`weaponIsSwing`, `attack_motion.go:26-33`); `AttackWeaponScaleAt`
returns 1 for side views (`attack_motion.go:39-48`).

Rig layer (`AttackClip.Evaluate`, `motion.go:165-183`): lunge arc =
`meleeDisplacement(p)/150` — displacement curve
`attack: −12→+150→0` over progress bands p<.3/.5/.6/1
(`landscape.go:312-323`); combat screen applies `*1.52` (dagger ×1.15)
(`app.go:2510-2517`).

Combat wiring: attack input → `Trigger(MotionAttack)` +
`combatFX{Timer:20}` melee / `22` skill / `14` shield / `16` heal
(`app.go:767-802`). Enemy flinch: `enemyFlash` 14/16 ticks, red tint
window `Timer ≤ MaxTime/2` and `> MaxTime/2-2` (`app.go:2563-2565`);
enemy knockback lunge during last 7 ticks of FX (`app.go:2549-2552`).
**`MotionHurt` is never triggered in gameplay** — solver returns idle
pose; documented dead code (`docs/WP7_MOTION_REVIEW.md:56,71`).

### 3.4 Sit / stand / talk / hurt transitions

`HumanoidMotion.Trigger` (`motion.go:311-350`): facing updated from
dx/dy sign first (dx>0→Right, dx<0→Left, dy<0→Up, dy>0→Down), then
timer armed:

| State | MaxTime | Timer | Exit |
|---|---|---|---|
| MotionWalk | 14 | 13 | auto → Idle at 0 |
| MotionRun | 9 | 8 | auto → Idle |
| MotionSit | 6 | 6 | **persists** — `Update` keeps `State=MotionSit`, never auto-Idles (`motion.go:300-304`) |
| MotionStand | 6 | 6 | auto → Idle |
| MotionAttack/Talk/Hurt | clip dur (20/18/14) | dur | auto → Idle |
| MotionSupine/Bow/Pull | 64 | 64 | auto → Idle |

Pose branches (`motion.go:373-480`):
- **MotionSit**: first 6 ticks blend `sitAmt = smoothStep(prog)` with
  `Frame="sit"`; afterwards seated loop — `prog = (tick +
  phaseShift*15) mod 120 / 120`, blink when
  `(tick + phaseShift*31) % 191 ≥ 185` (`motion.go:375-398`).
- **MotionStand**: `prog = 1-Timer/6`; `Frame="sit"` while `prog<0.5`,
  `"idle"` after; `Sit = 1-smoothStep(prog)` (`motion.go:399-410`).
- **MotionTalk**: frame forced `"idle"` (talk shows via rig nod only,
  `sin(prog·2π)` head/arm, `motion.go:190-200, 454-456`).
- **MotionHurt**: recoil `sin(π·prog)` — head −2.2·recoil etc.
  (`motion.go:207-218`).
- Non-moving non-idle timer states: `prog = 1-Timer/MaxTime`,
  `Phase = prog*1000` (`motion.go:450-465`).
- `smoothStep` = cubic Hermite (`body_pose.go:529-554`).

Triggers in `app.go`: sit via `E` near seat (`app.go:629-636`),
stand on any move/E key (`app.go:526-540`), zone change forces
`MotionIdle` (`app.go:574-576`, `world.go` zone loads), queued
cosmetic actions C/J/K/L/P gated by `!IsMoving()` (`app.go:495-504`,
keys at `motion.go:611-617`).

### 3.5 Door-open FX timing

`startDoorTransition` (`app.go:1944-1959`): `doorFX{Active, Timer:36,
MaxTime:36, Switched:false, DoorTileX/Y, HasDoor, GlowCol, Style,
Action}` + `Trigger(MotionIdle)` + `PlaySFX("door")`.

- Update (`app.go:236-252`): `Timer--` each tick; when
  `Timer ≤ MaxTime/2` (elapsed ≥ 18 ticks) → `Switched=true`, run
  `Action()` (map load), `monRev++`; whole Update early-returns while
  doorFX active (no movement/NPC/clock advance).
- Door swing (`app.go:1702-1708`, fallback `1762-1776`):
  `openP = min(1, elapsed/(half·0.72))` where `half=18` → openP hits 1.0
  at elapsed ≈ 12.96 ticks (~0.22 s), i.e. door finishes opening just
  before the map swap at tick 18.
- Frame selection: `doorFrame(style, openP, glow)` →
  `idx = round(openP·11)` into a **12-frame** cache per
  (style, glow) — `doors map[doorCacheKey][12]*ebiten.Image`
  (`wall_door.go:1156-1160, 1192-1209`). Frames baked at
  `p = i/11` via `RenderHDDoorRGBA` (native 40×52, styles
  tavern/chapel/arch, `wall_door.go:37-40, 633+`). NB: an older plan
  doc says "8-frame swing" (`docs/HOUSE_ASSET_PLAN.md:54`) — the code
  is authoritative at **12 frames**.
- Glow colours per style: tavern `{0xF5,0xB8,0x52}`, chapel
  `{0x9C,0xD8,0xF5}`, arch `{0xE8,0xDC,0xC0}` (`app.go:601-610,1971-1979`).
- Fade overlay (`app.go:1762-1788`): phase 1 (elapsed < 18): fade-out
  `fadeAlpha = (p-0.56)/0.44·240` for p>0.56; phase 2: fade-in
  `(1-p)·240`; colour `{0x0C,0x0A,0x08}` over the whole viewport.

### 3.6 NPC schedule & patrol timing

- **Schedule buckets** = same hour ranges as `timeOfDayFromMinutes`
  (`npc_schedule.go:131-143` mirrors `world.go:7-19`). Named schedule
  times map morning=6:00, noon=9:00, evening=17:00, night=21:00
  (`npc_schedule.go:18-25`); ranges support `HH:MM`, `H`, and wrap
  past midnight (`npc_schedule.go:15-85`).
- `NpcPlacementAt`: first matching schedule entry's `placement`
  **replaces** base placement entirely (night post clears day patrol);
  `idle_anim`/`dialogue_set`/`avatar_overlay` override independently
  (`npc_schedule.go:87-127`).
- `SyncNPCStates` rebuilds all states when `npcSignature`
  (city|zone|ToD-key|schedule-index per NPC) changes (`npc_runtime.go:
  58-129`) — i.e. NPCs teleport to their new post at bucket edges.
- **Patrol step**: `StepNPCs` every `tick%70==0` (`app.go:265-272`);
  each NPC with ≥2 patrol points advances **one waypoint per call**
  (~1.17 s/tile), skipping occupied/solid/player tiles
  (`npc_runtime.go:200-239`). Deterministic: sorted NPC ids, waypoint
  order from YAML.
- Walk animation: `triggerNpcWalk` → per-NPC `Trigger(MotionWalk)`
  only `if !m.IsMoving()` (`npc_render.go:199-217`) — patrol moves are
  waypoint teleports smoothed by the same 14-tick glide.
- **Idle anims** (`applyNpcIdleAnim`, `npc_render.go:166-197`): skipped
  while moving/timer active; period = 150 ticks default, 180 for
  hammer/forge/work/trade/read/fish/beg, 240 for preach; trigger point
  `(tick + seed%97) % period == 0` → `MotionAttack` for hammer/forge,
  else `MotionTalk`; `sit` → persistent `MotionSit`.
- **Facing**: spec default unless player within Chebyshev 2 tiles →
  face player (`npc_render.go:248-278`); during walk, facing locked.
- Sample data: town guard patrols 4-way loop
  `{35,12}→{36,12}→{36,11}→{35,11}` by day, static post (48,12) at
  night (`npc_roster.yaml:227-235`; verified in
  `npc_runtime_test.go:205-258`).

### 3.7 Monster timing

`StepMonsters` every `tick%54==0` (`app.go:274-285` →
`tilemap.go:465-545`): each monster rolls `RNG>0.55 → skip` (~55 %
step chance per call ≈ one tile per ~1.6 s average); stalks player
within Manhattan ≤4 (dominant axis first) unless player near `<` exit
(`PlayerX ≤ 4`); else shuffled random walk; only `.`/`,` tiles;
stepping on player starts combat.
`MonsterMotion` (`motion.go:542-608`): `monWalkDuration=14` glide
`off = -d·(1-prog)·8`; frames `"move"` while `prog<0.72` else `"idle"`;
idle alternates idle/move every 36 ticks offset by `phaseShift*17`.

### 3.8 Interpolation / smoothing rules summary

- All world positions are tile-quantised; smoothness comes **only**
  from per-entity `MotionPose.OffsetX/Y` (one-tile glide) + camera
  sub-pixel follow. No physics, no easing curves beyond `smoothStep`
  sit blend and `sin` bobs.
- Rendering snaps everything: camera to ¼ logical px, GeoM
  translations to integer px (`snapGeoMTranslation`), sprite scale
  via `snapPixelScale` (uniform sx==sy; `allowHalf` only for 240 px
  combat hero at 1.5×) (`render_policy.go:19-76`).
- `FilterNearest` on every draw (`render_policy.go:11-15`).
- `ScaleY` is contractually 1.0 everywhere ("zero rubber stretch") —
  sit uses `Sit` blend + body solver, never vertical squash.

---

## 4. Blood-port cheat sheet

**Camera**: viewport = panel minus 20 px margins minus 46 px bottom;
fixed 4× zoom of a 32 px-tile world; centre-on-player with edge clamp
and centre-letterbox when world < view; snap camera to 1/4-px grid;
cull ±256 px.

**Clock**: buckets morning 5–9 / noon 9–17 / evening 17–21 / night
else; 3 game-min per real second (8 min/day). Tints: terrain
multiplier table §2.2; sprite night (0.48,0.59,0.81); door (0.58,0.66,
0.84); legacy additive grade §2.5 if keeping the CPU path.

**Lighting extras**: night window panes at meta anchors (V from top),
forge/sign glows night-only, `drawGlow` 7-ring pools, interior bakes
with radial `(1-d)²·str` glows + beams + vignette; building shadows =
baked contour contact (14 % bottom band, ≤3 px gap bridge, max-alpha
3-layer) + halved directional cast from `DayLight` table.

**Timing**: walk 14 t/tile (9 t run), attack 20 t with keys at
0.24/0.47/0.60/0.82, sit/stand 6 t + 120 t loop, talk 18 t, hurt 14 t
(unused), door 36 t (open by ~13 t, swap at 18 t, 12-frame door,
fade >0.56), NPC waypoint per 70 t, monster step per 54 t @55 %,
idle-anim periods 150/180/240 t.
