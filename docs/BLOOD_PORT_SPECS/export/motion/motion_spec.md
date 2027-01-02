# Blood motion / animation reference strips

Machine-readable metadata: `docs/BLOOD_PORT_SPECS/export/motion/motion_manifest.json`
(`schema: consolord.blood_motion_refs.v1`).
All PNGs in this directory are generated from the Go code on CPU — nothing is
hand-authored. The generator is `cmd/motionrefs` (`go run ./cmd/motionrefs`);
`go run ./cmd/motionrefs -check` verifies the committed PNGs + manifest are
byte-identical to a fresh regeneration.

Source spec: `docs/BLOOD_PORT_SPECS/07_camera_lighting_animation.md`.
Authoritative implementation: `internal/gfx/motion.go`,
`internal/gfx/body_pose.go`, `internal/gfx/attack_motion.go`,
`internal/gfx/preview_cpu.go`, `internal/gfx/wall_door.go`,
`internal/gfx/npc_render.go`, `internal/gfx/interior.go`,
`internal/gfx/app.go`, `internal/game/tilemap.go`,
`internal/data/npc_schedule.go`, `internal/game/seat.go`.

## 1. Time base

There is no separate frame unit: **1 tick = 1/60 s** (`fps = 60`).
`App.Update` increments `a.tick++` once per update call
(`internal/gfx/app.go:219`). `animFrame` increments only every 30 ticks
(`a.tick%30 == 0` in `internal/gfx/app.go:220-222`) for water/backdrop
animation; it does **not** drive character motion.

All ticks below are verified against the current code, not inferred from the
older plan documents. In particular:

- Walk = **14 ticks**, run = **9 ticks** (`run` is confirmed by
  `internal/gfx/motion.go:326-329`; `walkDuration = 14` at
  `internal/gfx/app.go:24`).
- Attack 4-key phases `{240, 470, 600, 820}` are **per-mille (thousandths) of
  the 20-tick clip**, i.e. ticks `{4.8, 9.4, 12.0, 16.4}` — they are not tick
  counts (`internal/gfx/attack_motion.go:20,64-66`).
- Sit/stand transitions = **6 ticks each**, seated loop = **120 ticks**
  (`internal/gfx/motion.go:30-31,375-410,497`).
- Door transition = **36 ticks**, map swap at **18 ticks** (elapsed), door
  cache = **12 frames** (not 8) (`internal/gfx/app.go:236-252,1944-1959`;
  `internal/gfx/wall_door.go:1156-1209`).
- NPC patrol step = **70 ticks** (`internal/gfx/app.go:265-272`).
- Monster step roll = **54 ticks** (`internal/gfx/app.go:274-285`), monster
  walk glide = **14 ticks**, idle 2-frame alternation period = **36 ticks**
  (`internal/gfx/motion.go:542-608`, `internal/gfx/app.go:25`).

### Master tick table

| Action | Duration | Frame / key structure | Loop rule | Code citation |
|---|---:|---|---|---|
| Idle | 96 t | breathing loop; inhale step at progress `[0.35, 0.78)` = ticks 34..74; blink every 191 t | `IdleClip.Loop() == true`; `HumanoidMotion.Pose` overrides blink with `(tick + phaseShift*31) % 191 >= 185` (window 185..190) | `motion.go:104-125,467-472` |
| Walk | 14 t/step | `stride0..stride7`; 8 frames span 2 tile steps = 28 t full L+R cycle | `WalkClip.Loop() == false` (one-shot step); held movement re-triggers a step | `app.go:24,2875-2889`; `motion.go:127-158,326-333,354,411-448` |
| Run | 9 t/step | 4 samples per 9-t full cycle 18 t; runtime `Action=MotionRun`, `Frame=strideN` (base preview `Run=true` uses `run0..3`) | `WalkClip`-style one-shot step, re-triggered while moving outdoors | `motion.go:326-329,414-423,435-438`; `run_rules.go:17-28` |
| Attack | 20 t | 4 keys at 240/470/600/820 ‰ = t 4.8/9.4/12.0/16.4; bands 355/535/710 ‰ | `AttackClip.Loop() == false`, auto → Idle at Timer 0 | `attack_motion.go:20,64-89,150-191`; `motion.go:160-183` |
| Sit down | 6 t | `Frame="sit"`, `Sit=smoothStep(prog)`, `Phase=prog*1000` | MotionSit **persists** at Timer 0 (`Update` does not auto-idle) | `motion.go:300-304,334-336,375-398`; `body_pose.go:530-554` |
| Seated loop | 120 t | 120-t breathing (`sin(2πt)*0.5` chest/head/shoulders) + blink (same 191 t rule) | `SitClip.Loop() == true`; stays seated until stand/move/E | `motion.go:375-398,497`; `body_pose.go:175-182` |
| Stand | 6 t | `Frame="sit"` while `prog<0.5` then `"idle"`; `Sit=1-smoothStep(prog)` | one-shot → Idle | `motion.go:337-339,399-410` |
| Talk | 18 t | frame forced to `"idle"`; rig head/arm nod `sin(prog*2π)` | one-shot → Idle | `motion.go:188-200,454-456` |
| Hurt | 14 t | recoil `sin(π*prog)` | one-shot; **never triggered in gameplay** (dead code) | `motion.go:205-218`; `07...md:400-401` |
| Pull | 20 t | pull `sin(π*prog)*2.0` | base-class cosmetic key `L`; one-shot | `motion.go:514-530` |
| Bow / Supine | 64 t each | static directional clips (`Duration()` reports 1 for the clip, Trigger overrides 64) | base-class cosmetic keys `K`/`P`; one-shot | `motion.go:340-342,505-512,532-539` |
| Door open | 36 t | 12 cached frames at `p=i/11`; frame idx = `round(round(openP*11))`; `openP=min(1,elapsed/(18*0.72))` → full at **tick 12.96** | one-shot transition, early-returns Update; map swap at elapsed 18 t; fade-out when phase-1 `p>0.56`, fade-in phase 2 | `app.go:236-252,1762-1788,1944-1959`; `app.go:1702-1708`; `wall_door.go:1156-1209` |
| NPC patrol | 70 t/waypoint | 14-t walk glide at step start, then idle; one waypoint per call | repeats every 70 t while in explore; schedule buckets re-place at 5/9/17/21 h | `app.go:265-272`; `npc_render.go:200-217`; `npc_schedule.go:114-127` |
| NPC idle_anim | 150 t default / 180 t work / 240 t preach | maps onto `MotionTalk` (hammer/forge → `MotionAttack`); `sit` → persistent `MotionSit` | triggers at `(tick+seed%97)%period==0` only when idle and timer 0 | `npc_render.go:166-197` |
| Monster walk | 14 t | `Frame="move"` while `prog<0.72`, else `"idle"`; `Offset=-dir*(1-prog)*8` logical px | one-shot glide triggered by 54-t AI roll | `motion.go:568-595` |
| Monster idle | 36 t per flip | `((tick+int(phaseShift*17))/36 % 2)==1` → `move` | repeats indefinitely | `motion.go:597-601` |

Additional confirmed timings:

- Combat FX windows: melee **20 t**, skill **22 t**, shield **14 t**, heal
  **16 t** (`internal/gfx/app.go:769-802`); `enemyFlash` 14 / 16
  (`app.go:774,788`), red flash window `Timer <= MaxTime/2 && Timer >
  MaxTime/2-2` (`app.go:2563`).
- Attack lunge curve: `-12 → +150 → 0` (`internal/gfx/landscape.go:312-323`),
  combat applies `×1.52` (`internal/gfx/app.go:2511`), dagger `×1.15`
  (`app.go:2513`); enemy knockback `sin((p-0.5)/0.5*π)*16` for `p>0.5`
  (`app.go:2516`).
- Enemy hit-swap/flinch in combat: uses `MonsterMove` during last 7 ticks of
  FX and recoils `-sin(Timer*π/7)*28` (`internal/gfx/app.go:2549-2551`).
- NPC interaction/face-player radius: Chebyshev **2 tiles**
  (`internal/gfx/npc_render.go:24-25,270-276`).
- Monster AI: `StepMonsters` every 54 t; moves when `RNG <= 0.55` (~55% move
  chance per call ≈ one tile per ~1.6 s), stalks within Manhattan ≤ 4 unless
  player at `x <= 4` safe zone (`internal/gfx/app.go:274-285`;
  `internal/game/tilemap.go:465-545`).
- `MotionSupine/Bow/Pull` Trigger arms 64 t (`internal/gfx/motion.go:340-342`),
  though their clips report `Duration() == 1` for Bow/Supine/Lying.
- `IdleClip.Evaluate` also computes a `progress > 0.91 && < 0.96` blink
  (`motion.go:123`), but `HumanoidMotion.Pose` overwrites `rig.Blink` with the
  191-tick phase-shifted rule (`motion.go:392,471`); runtime uses the 191-tick
  rule. The seated loop uses the same 191-tick rule (`motion.go:392`).

## 2. Scaling & reference pixel / crop notes

| Surface | Native source | Reference output | Rule / citation |
|---|---|---|---|
| Character canvas | 128×160 px | — | `CharacterSpec` 128×160, bottom-centre foot anchor (`character_spec.go:52-100`; `02_render_pipeline.md:144-159`) |
| Explore 72 px | 128×160 | **58×72** nearest | `targetH: 72` (`app.go:1410,1478,1589`); `snapPixelScale(72,160)=72/160=0.45` (`render_policy.go:56-76`; `02_render_pipeline.md:145-159`); 58 = round(128×0.45) |
| Detail 240 px | 128×160 | **192×240** nearest | card/inventory/detail stage in `export/asset_manifest.json` `viewport_stages` (`card_inv_240`, 192×240); combat detail hero also scales 240 with `snapPixelScale(240, h, true)` (`app.go:2535`) |
| Sit/stand 240 composites | 58×72 live box | player **193×240**; chair **107×107** (TargetH 32×3.333); pew **319×187** (TargetH 56×3.333) | Follows the existing live scaling formula `scale = 240/72` used by `cmd/proofgen/sit.go:117-187,224`; chair targetH 32 (`sit_p0.go:85`), pew targetH 56 (`interior.go:325`) |
| Door | 40×52 px | **160×208** = 4× nearest | `HDDoorW=40`, `HDDoorH=52` (`wall_door.go:39-40`, function at `wall_door.go:633`) |
| Monster | 112×112 px | species sheet native 112×112; timing sheet **54×54** nearest | in-game `targetH: 54` (`app.go:1540`), `snapPixelScale(54,112)=54/112`; sprites 2 frames (`assets.go:75-86`; `04_assets_inventory.md` §3) |

Pixel / crop details:

- All sprite scaling is **nearest-neighbor** (`render_policy.go:9-15`;
  `ebiten.FilterNearest` in runtime; generator uses Go nearest sampling with
  `src = x*sw/dw`).
- The 240 px strips are the full 128×160 canvas scaled to 192×240 (vertical
  and horizontal uniform 1.5×; source columns/rows repeat in a deterministic
  nearest pattern). No transparent canvas padding is cropped: the 128×160
  canvas already includes headroom and the grounded foot baseline
  (`TopY 27`, `NeckY 72`, `HipY 116`, `FootY 155`; `character_spec.go:80-95`).
- The 72 px strips are 58×72 nearest from the same 128×160 source (no extra
  padding), matching the runtime explore draw box.
- Sit/stand composite cells are **reference-only crops**:
  - Tavern chair 240: cell **208×260**, floor baseline at `y=250`; actor drawn
    with its box bottom at `baseY + round(4×scale)` (standing/chair bob -4,
    `app.go:1229-1234`), side chairs shift the actor back by
    `SeatSideSitInsetPx = 2.5 HD px` (`game/seat.go:20-22,112-119`). Chair back
    (`-1`) → actor (`0`) → chair front (`+1`) at shared baseline
    (`interior.go:339-360`; `game/seat.go:57-130`).
  - Tavern chair 72: cell **64×84**, baseline `y=78`.
  - Chapel pew back-view 240: cell **336×260**, baseline `y=250`; the
    3-tile pew texture is 128×75 at targetH 56 (≈319×187 at this crop), actor
    box bottom sits exactly on the bench baseline (pew cancels the +4 bob,
    `app.go:1223-1234`); pew back (-1) → actor (0) → pew front (+1) at shared
    FootX/FootY (`interior.go:312-337`). Pew seats always face `up`/north
    (`game/seat.go:57-95`).
  - Chapel pew 72: cell **104×86**, baseline `y=78`; pew ~96×56.
  - Both composites include a 1 px reference floor line at the baseline; this
    line is a guide, not shipped art.
  - The chair/pew reference uses the live 58×72 explore sprite as the source
    for the ×3.333 upscale (matching `cmd/proofgen/sit.go:117-187`), so a 240
    composite player is 193×240 rather than the 192×240 direct 1.5× character
    render.
- Monster timing strip: cell **100×64**, baseline `y=58`, destination foot
  anchor **x=68**. Walk samples shift the 54×54 sprite by
  `round(OffsetX×4)` HD px (8 logical px = 32 HD px = one 32 px HD tile) to
  show the glide; the 1 px vertical tick at x=68 marks the destination anchor.
  No direction-specific monster art exists; runtime mirrors left-facing
  sprites at draw time (`app.go:1541-1544`).
- Door strips: native 40×52 scaled 4× to 160×208, cell background is the
  reference backdrop (transparent pixels are composited over the cell colour
  in the sheet). Frames are `p = i/11`, i = 0..11.
- Sheet margins/titles/labels are reference annotations outside the sprite
  cells; the cell rectangles listed in the manifest (`cell_width`×
  `cell_height`) contain only the sprite/composite crop.

## 3. Manifest schema (`motion_manifest.json`)

Top level: `schema`, `generator`, `spec`, `conventions`, `timings`, `totals`,
`strips[]`.

Every strip entry records:

- `id`, `file`, `action`, `class`, `variant`, `direction` /
  `directions[]`;
- `rows`, `columns`, `frame_count`;
- `clip_duration_ticks`, `clip_duration_ms`, `loop`;
- `scaling`, `native_canvas`, `cell_width`, `cell_height`, `canvas_width`,
  `canvas_height` (sheet PNG size), `file_bytes`, `sha256`;
- `source_functions[]` and `notes[]`;
- `frames[]`: one entry per cell with `index`, `frame_index`, `row`,
  `direction`, `frame`, `label`, `tick` (+ `tick_exact` for fractional ticks
  such as attack keys / door opening), `phase` (per-mille where relevant),
  `duration_ticks`, optional `hold_ticks`, `key_index`, `open_progress`,
  `offset_x/y`, `bob`, `sit`.

`strips` and JSON object keys are ordered deterministically; there are no
timestamps in the manifest or PNG metadata.

## 4. Strip inventory (29 PNGs, 678 frame cells)

All files live in `docs/BLOOD_PORT_SPECS/export/motion/`.
`240` cells = 192×240; `72` cells = 58×72 unless noted.

| File | Action | Class / variant | Frames (rows×cols) | Cell | Sheet px | Bytes |
|---|---|---|---|---:|---|---:|
| `idle_knight_bald_240.png` | idle | knight+base / equipped+bald | 2×10 (south) | 192×240 | 2077×622 | 20,270 |
| `idle_knight_bald_72.png` | idle | knight+base / equipped+bald | 2×10 (south) | 58×72 | 737×286 | 9,461 |
| `walk_knight_4dir_240.png` | walk | knight / equipped | 4×8 | 192×240 | 1672×1118 | 51,331 |
| `walk_bald_4dir_240.png` | walk | base / bald | 4×8 | 192×240 | 1672×1118 | 37,498 |
| `walk_knight_4dir_72.png` | walk | knight / equipped | 4×8 | 58×72 | 600×446 | 28,795 |
| `walk_bald_4dir_72.png` | walk | base / bald | 4×8 | 58×72 | 600×446 | 15,596 |
| `run_knight_4dir_240.png` | run | knight / equipped | 4×8 | 192×240 | 1672×1118 | 51,016 |
| `run_bald_4dir_240.png` | run | base / bald | 4×8 | 192×240 | 1672×1118 | 46,716 |
| `run_knight_4dir_72.png` | run | knight / equipped | 4×8 | 58×72 | 600×446 | 28,642 |
| `run_bald_4dir_72.png` | run | base / bald | 4×8 | 58×72 | 600×446 | 19,226 |
| `attack_knight_4dir_4key_240.png` | attack | knight / equipped | 4×4 (keys) | 192×240 | 872×1118 | 58,037 |
| `attack_bald_4dir_4key_240.png` | attack | base / bald | 4×4 (keys) | 192×240 | 872×1118 | 42,903 |
| `attack_knight_bald_4dir_4key_72.png` | attack | knight+base / equipped+bald | 8×4 | 58×72 | 336×766 | 42,213 |
| `attack_classes_east_4key_240.png` | attack | knight/merchant/archer/mage/base | 5×4 (east) | 192×240 | 895×1366 | 65,462 |
| `attack_classes_south_4key_240.png` | attack | knight/merchant/archer/mage/base | 5×4 (south) | 192×240 | 895×1366 | 58,293 |
| `attack_knight_east_20t_72.png` | attack | knight / equipped | 1×20 (T0..T19) | 58×72 | 1427×206 | 24,377 |
| `sit_tavern_chair_knight_bald_240.png` | sit_stand | knight+base / equipped+bald | 3×14 (down/side) | 208×260 | 3137×930 | 59,272 |
| `sit_tavern_chair_knight_bald_72.png` | sit_stand | knight+base / equipped+bald | 3×14 | 64×84 | 1121×402 | 30,293 |
| `sit_chapel_pew_back_knight_bald_240.png` | sit_stand | knight+base / equipped+bald | 2×14 (north/back) | 336×260 | 4935×662 | 71,752 |
| `sit_chapel_pew_back_knight_bald_72.png` | sit_stand | knight+base / equipped+bald | 2×14 | 104×86 | 1687×314 | 27,811 |
| `door_tavern_12f.png` | door_open | door / tavern | 1×12 | 160×208 | 2093×342 | 20,539 |
| `door_chapel_12f.png` | door_open | door / chapel | 1×12 | 160×208 | 2093×342 | 19,522 |
| `door_arch_12f.png` | door_open | door / arch | 1×12 | 160×208 | 2088×342 | 21,235 |
| `npc_idle_talk_240.png` | npc_idle_talk | npc:tavern_keeper_alderbury | 1×10 | 192×240 | 2119×374 | 12,157 |
| `npc_idle_talk_72.png` | npc_idle_talk | npc:tavern_keeper_alderbury | 1×10 | 58×72 | 779×206 | 7,084 |
| `npc_patrol_240.png` | npc_patrol | npc:town_guard_eisenberg | 1×10 | 192×240 | 2101×374 | 17,323 |
| `npc_patrol_72.png` | npc_patrol | npc:town_guard_eisenberg | 1×10 | 58×72 | 761×206 | 10,029 |
| `monster_species_idle_move_112.png` | monster_idle_move_frames | monster / 9 species | 2×9 | 112×112 | 1152×366 | 203,873 |
| `monster_slime_wolf_timing_54.png` | monster_walk_idle | monster / slime+wolf | 2×12 | 100×64 | 1368×270 | 20,679 |

### Coverage notes per action

- **Idle**: samples at ticks 0/12/30/36/48/60/72/78/95/186. Tick 186 is the
  blink sample (`186 % 191 = 186` is inside window 185..190); ticks 36..72
  show the inhale pixel-step (progress 0.375..0.75 inside `[0.35,0.78)`).
  Rows: knight (equipped) and **bald** base body (no hair/headgear/beard/
  outfit/weapon). Both 240 and 72.
- **Walk**: 8-frame stride (stride0..7) in canonical order; samples at cycle
  ticks 0/3/6/10 (step 0, stride0..3) and 14/17/20/24 (step 1, stride4..7).
  4 directions: south/east/north/west. Knight + **bald**, 240 + 72.
- **Run**: 9-tile-step rhythm sampled 4× per step at step offsets 0/2/4/6
  (ticks 0/2/4/6 + 9/11/13/15 over the 18-t full gait cycle); 4 directions;
  knight + **bald**, 240 + 72.
- **Attack**: 4-key poses at phases 240/470/600/820 per-mille = ticks
  4.8/9.4/12.0/16.4. 4-direction matrix for knight and **bald** at 240, combined
  knight+bald at 72, class matrix (knight/merchant/archer/mage/base-bald) for
  east and south at 240, plus an all-20-tick east timeline at 72 showing the
  pace between keys. Header/footer and manifest carry the key bands, lunge
  curve and FX windows (`20/22/14/16` t).
- **Sit/stand**: 14 columns = 6 sit-down frames (ticks 0..5; `Sit` =
  `smoothStep(0..5/6)`), 2 seated-loop samples (ticks 0 and 30 of the 120-t
  loop), 6 stand frames (ticks 0..5; `Sit` = `1 - smoothStep`). Tavern chair:
  front (down) and side (right) knight + front **bald**, 240 and 72. Chapel
  pew: back view (facing north/up) knight + **bald**, 240 and 72, composited
  with pew back/front layers at the shared baseline.
- **Door**: 12 frames per style (tavern/chapel/arch) at `p=i/11`, 4× nearest.
  Frame index at runtime is `round(openP*11)`, opening reaches full at tick
  12.96 and the map swaps at tick 18 of the 36-t transition. Closing is not a
  separate runtime animation (the return exit uses `HasDoor=false`), so the
  strip documents closing as `11→00` reverse play of the same cache.
- **NPC**: idle+talk uses resolved `tavern_keeper_alderbury` (4 idle samples at
  ticks 0/24/48/72 + 6 talk samples at ticks 0/3/6/9/12/15), 240 + 72.
  Patrol uses resolved `town_guard_eisenberg` (10 samples over the 70-t
  step: walk ticks 0/2/4/6/8/10/12, idle ticks 13/30/69), 240 + 72.
  Resolved avatars are deterministic from roster YAML/seed
  (`npc_roster.yaml`; `data.ResolveNpcSpec`).
- **Monster**: all 9 species × idle/move frames at native 112×112; slime +
  wolf walk (W0/2/4/6/8/10/11/13 with glide shift) and idle alternation
  (I35/36/71/72) at actual in-game 54 px height. The 54 px sprite height is
  intentional — monsters use `targetH 54`, not the 72 px character height.

## 5. Size summary

- PNG strips: **29 files**, **1,121,397 bytes (1.07 MiB / 1.12 MB)**.
- `motion_manifest.json`: **261,049 bytes (254.9 KiB)**.
- Combined committed motion export: **1,382,446 bytes (1.32 MiB)**.
- No stray temp files; generator writes only the 29 PNGs + manifest into the
  export directory. Total is well under the few-MB target; the largest strip
  is `monster_species_idle_move_112.png` (~204 KB).

## 6. Regeneration & verification

```sh
# regenerate committed reference strips + manifest (from repo root)
go run ./cmd/motionrefs

# verify committed outputs match fresh deterministic regeneration (no writes)
go run ./cmd/motionrefs -check

# manifest/file integrity + coverage unit test
go test ./cmd/motionrefs
```

Full repo validation for this change: `go test -count=1 ./...`,
`go vet ./...`, `go build ./...`.

## 7. Known gaps / caveats

- **Hurt (14 t)**: implemented in `HurtClip` but never triggered in gameplay
  (`docs/WP7_MOTION_REVIEW.md:56,71`; 07 doc §3.3); not rendered as a runtime
  strip, timing recorded in the manifest only.
- **Bow / Pull / Supine (64 t)**: base-class cosmetic keys only; outside the
  requested motion reference scope (only attack/idle/walk/run/sit/door/NPC/
  monster are rendered). Timing/loop rules are documented in §1.
- **NPC/player blink phase**: reference uses `PhaseShift=0`; runtime NPCs use
  seed-derived phase shifts in `[0.2,1.2)` (`npc_render.go:96-148`), so exact
  blink tick offsets vary per NPC. The reference isolates the motion shape.
- **Door closing**: code opens the door before the swap and the return path
  has no swinging overlay (`HasDoor=false`, `app.go:1979`); closing timing is
  therefore represented as reverse frame order, not as a separate runtime
  clip.
- **Monster timing**: monster walk timing strip is rendered for slime + wolf
  representatives; all 9 species frames are present in the species sheet.
  Same `MonsterMotion` clip logic applies to every species.
- **Rendering fidelity**: strips are CPU reference renders (no night tint,
  ground/projected shadows, viewport camera, or UI overlays). Those are
  specified separately in 07 doc §1–§2 and in `export/ref/`.
- **240 px composite crops**: sit composites use the live 58×72 explore
  sprite upscaled ×3.333 (193×240) to match `cmd/proofgen/sit.go`; pure
  character 240 strips are direct 128×160 → 192×240. This 1 px width
  difference is documented above and in the manifest `scaling` field.
- Older `docs/HOUSE_ASSET_PLAN.md:54` mentions an 8-frame door swing; the code
  and these strips use the authoritative **12-frame** cache
  (`wall_door.go:1156-1209`).
