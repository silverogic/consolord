# 01 — Tilemaps & Collision

Source of truth: `internal/game/tilemap.go`, `internal/game/world.go`,
`internal/game/npc_runtime.go`, `internal/gfx/app.go`, `internal/gfx/run_rules.go`,
`internal/ui/mapview.go`, `internal/data/world.yaml`.
Base commit: `a9ca410` (branch `silverogic/blood-port-specs`, current main).
All coordinates are 0-based tile indices `(x, y)`; `y` grows downward (south).

---

## 1. Map storage model

`Engine.LoadCurrentMap()` (`internal/game/tilemap.go:70-144`) selects rows by zone:

| Zone | Rows source |
|---|---|
| `town` | `city.TownMap` (from `world.yaml` `town_map`) |
| `wilds` | `city.WildsMap` (from `world.yaml` `wilds_map`) |
| `tavern` | `tavernInteriorRows` (`tilemap.go:10-25`) |
| `chapel` | `chapelInteriorRows` (`tilemap.go:42-62`) |

Each ASCII row becomes one `[]rune` of `TileMap.Tiles`; a parallel
`TileMap.BaseTiles` stores the *underlying terrain* (`','` grass or `'.'` road)
inferred for every non-terrain marker (`tilemap.go:104-130`). The `'@'` rune is
the player spawn: it is replaced by `'.'` in both layers and sets `PlayerX/PlayerY`
(default `(2,2)` if absent) (`tilemap.go:88-103`). Map width = rune count of row 0;
rows may be shorter/longer — all access is bounds-checked.

Base-terrain inference (`tilemap.go:105-129`): for every cell whose symbol is not
in the skip set `'.' ',' '#' '/' '\' '~' '=' ':' '_' '"' ' '` (plus interior
markers `C S D T B p L f` inside tavern/chapel), count 4-neighbours that are
grass-like (`, ^ r u`) vs road-like (`. = < > _`). If grass neighbours > road
neighbours — or, in wilds, `grassNeighbors >= 1 && roadNeighbors == 0` — the base
tile becomes `','`, else `'.'`. This lets trees/props/monsters sit on grass or
road without erasing the ground.

---

## 2. Interior maps (verbatim)

### 2.1 Tavern interior — `tavernInteriorRows` (`tilemap.go:10-25`)

14 rows × 35 columns (trailing spaces are significant — they are the exterior
void `' '` east of the side bedroom).

```
"############################       ",
"#..F.......................#       ",
"#.f......K..K............f.#       ",
"#..Oh....KKKK.........h....|-------",
"#..hth...CCCCCCCCC...hth...|..R...#",
"#...h....CCCChCCCC....h....|..R...#",
"#........CCChthCCC................#",
"#........CCCChCCCC.........|......#",
"#...h....CCCCCCCCC....h..O.|....f.#",
"#..hth...............hth...|-------",
"#...h.................h....#       ",
"#.O..........@.............#       ",
"#......f...........f.....O.#       ",
"############<<<#############       ",
```

Layout notes (from `tilemap.go:5-9` and `internal/gfx/interior.go`):

- Main hall 28×14 incl. walls (floor 26×12); side bedroom 7×7 attached on the
  right through partition `'|'` (vertical) and `'-'` (horizontal) walls with a
  one-tile doorway gap at row 3 / row 8.
- `'K'` = ㄷ-shaped bar counter, solid only inside the tavern
  (`isSolidTileInZone`, §4). K tiles at `(9,2) (12,2) (9..12,3)`.
- `'@'` spawn at **(13, 11)**. `'<` exit tiles at `(12..14, 13)`.
- `'R'` = bed tiles (walkable rest trigger), `'t'` = table, `'h'` = chair,
  `'O'` = barrel, `'f'` = planter, `'F'` = hearth, `'C'` = rug.

### 2.2 Chapel interior — `chapelInteriorRows` (`tilemap.go:42-62`)

19 rows × 29 columns.

```
"#############################",
"###########.......###########",
"#########...........#########",
"#######...............#######",
"#..........DDDBDDD..........#",
"#..........DDDTDDD..........#",
"#.........L.SSSSS.L.........#",
"#............CKC............#",
"#............CCC............#",
"#..ppp..ppp..CCC..ppp..ppp..#",
"#............CCC............#",
"#............CCC............#",
"#..ppp..ppp..CCC..ppp..ppp..#",
"#............CCC............#",
"#............CCC............#",
"#.........f..CCC..f.........#",
"#....L.......CCC.......L....#",
"#............C@C............#",
"#############<<<#############",
```

Layout notes (`tilemap.go:27-41`):

- Stepped apse rows 0–3 (`'.'` floor widening toward the altar), raised dais
  `D` rows 4–5 with pulpit `T` at `(14,5)` and bishop marker `B` (see
  `data.ChapelBishopSpec`, `npc_spec.go:538+`, actor at tile (14,4)).
- Steps `S` row 6 (x=11..15), prayer approach `K` at (14,7), crimson runner
  `C` column x=13..15 rows 7–17.
- Pew blocks `'p'`: rows 9 and 12, 3-tile runs at x=3..5, 8..10 (left) and
  18..20, 23..25 (right); 2-tile cross aisles.
- `'@'` spawn at **(14, 17)**; `'<` exit at `(13..15, 18)`.
- `'L'` = candelabra (x=10 row6, x=18 row6, x=4 & x=24 row 16), `'f'` = font
  at (10,16) and (18,16).

---

## 3. Town & wilds map samples (verbatim)

All four cities in `world.yaml` currently use **28 rows × 54 columns** for both
`town_map` and `wilds_map` (map sizes vary per city after PR #68; read the YAML
at runtime — do not hardcode dimensions). Alderbury sample below; the other
three cities' full maps are `world.yaml:92-149` (eisenberg), `167-224` (bruges),
`242-299` (winchester).

### 3.1 Alderbury `town_map` (`world.yaml:17-45`)

```
"######################################################",
"#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,#",
"#,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,#",
"#,,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,#",
"#,,,,^^^^^^^,,,,^^^,,,,,,^^^^^,,,,,^^^^^^,,,,^^^^^,,,#",
"#,,,,^^^^^,,,,^^,,,y,,^^,,,,,,,^^,,,,,^,,,,^,,^^^,,,,#",
"#,^,,^^^,,,^,,,.....,,,,,,,,,,,,,,.....,,,,,,,^^^,,,,#",
"#,,,,^^,,^,,,,...O...........L...........,,,,,^^^,^,,#",
"#,,,,^^,,,,,,,..T....L..M.....M..B....A..,,,,,^^^,,,,#",
"#,,^,^^^,,,,,,.....O.....................,,,,^^^^,,,,#",
"#,,,,^^^,,,,,,P.....f........f....c...P,,,,,,^^^^,,^,#",
"#,,,,^^,,,....................................^^^....#",
"#,,,^^,,,,............@....N.........................>",
"#,,,,^^,,,...\"\"\"\"f....f..U..f.bb...........V.........#",
"#,,,,^^,,,,,,\"\"\"\"\"...f.......f.........,,,,,,,,,,,,,,#",
"#,,,,^^^,,,L,\"\"\"\".....L.....L....f......L..,,,,,,,,,,#",
"#,,,,^^^,,,,,,,.....,~~~~=~~~~,,...........,,,,^^,,,,#",
"#,^,,^^^^^,,^,,,,,,,~~~~~=~~~~~,...F.......,,,^^^^,,,#",
"#,,,,^^^^^^,,,^,,.f.............Wf.,,,,^^,,,^^^^^,^,,#",
"#,,,,^^^^^,,,,^^,,,,,~~~~~,,,,,,,,^^^,,,^^^^^^^,,,,#",
"#,,^,^^^^^^^^^^,,,,^^^^^^^^^^^^^^,,,,^^^^^^^^^^^^,,,,#",
"#,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,#",
"#,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,#",
"#,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,,,,^,,,,,,,,,#",
"#,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,#",
"######################################################",
```

Key positions (computed by scanning the rows): tavern `T` (16,8), chapel `A`
(38,8), market stalls `M` (24,8) & (30,8), quest board `B` (33,8), player `@`
(22,12), town→wilds gate `>` (53,12), legacy NPC `N` (27,12).

### 3.2 Alderbury `wilds_map` (`world.yaml:46-74`)

```
"###########################1##########################",
"#^^,,^^,,^^,,^^,,^^,,^^,^^,...,,^^,,^^,,^^,,^^,^^,,^^#",
"#,,,^^^^,,,,^^^^,,,,^^^^,,,^...,,,,^^^^,,,,^^^^,,,^^^#",
"#,^,^,^,^,^,^^,^,^,^,^,^,^,^...^,^,^^,^,^,^,^,^,^,^,^#",
"#,,,,,,,,,,,,,,,,,,,,,,.,,,,...,,,,,,,,,,,,,,,,,,,,,^#",
"#^^,,,,,,,,,,,,,,,,,,...,,,...,,,,,,,,,,,,,,,,,^^,,^,#",
"#^,,^,,,,,,,,,^,^^,*....,,^...^,,,,,,s,^^,,,,,,^,,^,,#",
"#^^^,..,,,,,^^^^^w..E.,..^Z..,,,r,,,,^^^,u,,,,,^^^,,,#",
"#^........,,u^^^........X...^,^,,,,,,^^^*^^^,,,^,^,^,#",
"#..........,,,...........s....,,,,,,,E,^,,^,,,,,^^^^,#",
"<....,,...@............,.........,,.w,,,,,,,,,,,,^^,,#",
"#.^^,,,,,,...........,,,...,.X......,,,,,,,,,,,,^^,^^#",
"#,,^^,,,,,,..*.....,,,,,,...~~~.....,,,,,,,,,,,,,^^^^#",
"#^^,^,,,,,,r,,..^,w,,,,,,,.~~~~~.....,,,^,,,,s,^^,^,^#",
"#^^,,^,,,,,,,^,,^^^,,,,,,^,~~~~~,,...*.^^u^,,,,^^,,^^#",
"#^,,,^^,,,,,,,^^^,^^,,,,^^,,~~~,,,,.....,^^^,,,^,,,^^#",
"#^^,^,^,,,,,s,^,^^,^,,,,,u,^...,,,,,,.....r^,,,^^,^,^#",
"#,^^,,,,,,,,,,,,*,,,,,,,,,,...,,,,,,,,,,,..,,,,,^^,^,#",
"#,^^,,,,,,,,,,r,,,,,,,,,,,...,,,,,,,,,,,,s,,,,,,^^,,#",
"#,^^^,,,,,,,,,,,,,,,,,,,,,...,,,,,,,,,,,,,,,,,,,^^^,,#",
"#^,^,,,,,,,,,,^^^^,,,,,,,...^,,,,,,,,,,^^,,,,,,^,^,^,#",
"#^^^^^^,,,,,,,,,,,^^^^^^...^^^,,,,,,,,,,,^^^^^^^^^^^^#",
"#^,^^,^^,^^,^,,^,,^,,^,^...^,^^,^^,^,,^,,^,,^,^^,^^,^#",
"#^^,,^^,,^^,,^^,,^^,,^^,...,^^,,^^,,^^,,^^,,^^,^^,,^^#",
"#,,,^^^^,,,,^^^^,,,,,,,,...^^^,,,,^^^^,,,,^^^^,,,^^^#",
"#,^,^,^,^,^,^^,^,^,^,^,^,^...^,^,^,^^,^,^,^,^,^,^,^,^#",
"###########################2##########################",
```

Key positions: exit `1` (27,0) → eisenberg, exit `2` (27,27) → bruges,
player `<` spawn/gate at (0,10), `@` (10,10). Monster symbols visible: `s`
(slime), `w` (wolf), `E`/`r`/`u`/`X`/`Z`/`$`/`*` props & pickups.

---

## 4. Collision rules (exact)

### 4.1 `isSolidTile(ch)` — `tilemap.go:146-154`

Solid set (global, all zones):

```
'#', '/' ('\' is TileDiagBackslash — both diag walls), ' ', '~', '^', '+', '-',
'|', ':', 'W', 'L', 'H', 'O', 'F', 't', 'h',
'D', 'V', 'U', 'c', 'x', 'y', 'P', 'I', 'r', 'u', 'X', 'E', 'Z', 'p', 'N',
'b', 'a'
```

Everything else is walkable terrain/trigger, including `. , @ T A M B > < 1 2
K R C S f K(p) * $` and all monster symbols.

Diag wall constants (`internal/game/diag_wall.go:10-16`):
`TileDiagSlash = '/'`, `TileDiagBackslash = '\\'`;
`IsDiagWallTile(ch)` = either.

### 4.2 `isSolidTileInZone(ch, zone)` — `tilemap.go:161-173`

```
if isSolidTile(ch) → solid
if zone == ZoneTavern && ch == 'K' → solid   // bar counter blocks player
return zone == ZoneChapel && (ch == 'B' || ch == 'T')  // bishop + pulpit on dais
```

Consequences: tavern `'K'` counter is solid (player interacts across it from the
south via the 2-tile box); chapel `'K'` stays walkable (approach tile);
chapel `'B'`/`'T'` are solid on the dais while town `'B'`/`'T'` are walkable
triggers (quest board / tavern door).

### 4.3 `isBlockedByBuildingWall(nx, ny)` — `tilemap.go:183-212`

Town zone only. If the target tile is a door/building trigger
(`T A M B >`) → not blocked. Otherwise scan a footprint box
`dx ∈ [-3..+2]`, `dy ∈ [0..+2]` around the target (i.e. the 5×3 collision
footprint to the *north* of the sprite base):

- building `'T'` (tavern) blocks when `dx ∈ [-3..+1]` (doorway column dx=0,dy=0
  exempted, footprint extends 1 left / 3 right of the door tile);
- buildings `'A' 'F' 'D' 'H'` block when `dx ∈ [-2..+2]`.

Comment (`tilemap.go:175-182`): invisible collision footprint only; the visible
2.5D sprite silhouette is wider. Keep in sync with
`internal/gfx/building_meta.go` `FootprintW/D`.

### 4.4 Player move order — `Engine.Move(dx, dy)` (`tilemap.go:225-338`)

Guards, in order:

1. `Screen != ScreenExplore` or `Map == nil` or `IsSitting()` → ignore.
2. Out-of-bounds → ignore.
3. `isSolidTileInZone(target, zone)` OR `isBlockedByBuildingWall` → blocked.
4. `npcAt(nx, ny)` occupied by a roster NPC in this zone → blocked
   (`npc_runtime.go:167-178`).
5. Zone triggers (each `return`s without moving):
   - **Town**: `ExitForTile` → `StepThroughExit`; `T`→`EnterTavern`,
     `A`→`EnterChapel`, `M`→`ScreenMarket`, `B`→`ScreenBoard`,
     `>`→`EnterWilds`.
   - **Tavern**: `K`→`ScreenTavern`, `R`→`RestAtTavern`, `<`→`ReturnToTown`.
   - **Chapel**: `K`→`ScreenChapel`, `<`→`ReturnToTown`.
   - **Wilds**: `ExitForTile` → `StepThroughExit`; `<`→`ReturnToTown`; monster
     symbol → `StartCombat(mon.ID, nx, ny, true)`; `*` → forage pickup
     (tile restored to `BaseAt`); `$` → chest, `gold = 18 + RNG.Intn(28)`.
6. Otherwise `PlayerX/Y = nx,ny`, `StepCounter++`. Survival tick every
   **8 steps in wilds / 14 in town** (none indoors): `Hunger -= 3`, clamped
   `[0, MaxHunger]`; at 0 hunger `HP -= 4` (min 1) + `msg.starving`
   (`tilemap.go:327-346`).

### 4.5 Walk vs run speeds

Movement is tile-per-animation-step, driven by `HumanoidMotion`
(`internal/gfx/motion.go`) gated in `App.update` (`internal/gfx/app.go:543-594`):

- One `engine.Move(dx,dy)` call fires only when `!playerMotion.IsMoving()`;
  `IsMoving()` = state Walk/Run with `Timer > 0` (`motion.go:275-277`).
- Direction priority per frame: W/Up → S/Down → A/Left → D/Right
  (`app.go:545-557`); facing is set before the move.
- **Walk**: `walkDuration = 14` ticks ≈ 233 ms/tile at 60 tps
  (`app.go:24`); `Trigger(MotionWalk)` sets `Timer = dur-1 = 13`
  (`motion.go:326-333`). 8-phase stride cycle `stride0..stride7`, gait cadence
  decoupled: 1 full gait per 2 tile steps (walk ≈ 28 ticks/cycle)
  (`motion.go:352-354, 435-438`).
- **Run**: `Trigger(MotionRun)` uses `dur = 9` ticks ≈ 150 ms/tile
  (`motion.go:327-329`); sub-tile offset interpolates `-d*(1-prog)*TileSize`
  (`motion.go:414-417`).
- **Run eligibility** (`internal/gfx/run_rules.go`): `playerCanRun(zone)` = zone
  is NOT tavern/chapel; run requires holding **F** while moving
  (`playerMoveState`, `run_rules.go:23-28`). Every class can run outdoors.
  Run frames use `run0..run3` sheet names (`motion.go:421-423`).

### 4.6 Interaction / dialogue lock rules

- `Move`, `NearbyFacility`, `NearbyNPC`, `ResolveExploreInteraction` all no-op
  while `IsSitting()` (`tilemap.go:226,364`; `npc_runtime.go:328,366`).
  Seated: E/Enter or any movement key stands up, consuming the frame
  (`app.go:525-541`).
- Explore `[E]`/`[Enter]` priority (`ResolveExploreInteraction`,
  `npc_runtime.go:317-341`):
  1. **NPC**: nearest roster NPC within Chebyshev distance ≤ 2
     (`NpcInteractRadiusTiles = 2`, `npc_runtime.go:243`) — wins even across a
     solid counter tile;
  2. **Adjacent facility**: trigger rune within Chebyshev ≤ 1
     (`AdjacentFacility`, `npc_runtime.go:295-315`);
  3. **Nearby facility**: 2-tile radius scan (`NearbyFacility`,
     `tilemap.go:363-402`).
- Facility trigger sets per zone (`facilitySymbolAt`, `npc_runtime.go:266-289`):
  town `T A M B > N`; tavern `K R <`; chapel `K T B <`; wilds `<`.
- While `Screen == ScreenDialogue`, movement keys do nothing — dialogue advance
  is E/Space/Enter, Esc closes (`app.go:653-667`). Other screens
  (Tavern/Chapel/Market/Board/Combat/Inventory) have their own key handlers and
  never call `Move`.
- Door transitions: town `T`/`A` and interior `<` exits play a door-open FX
  (`startDoorTransition`, `app.go:599-611`) before the zone switch.

### 4.7 Zone transitions & spawns

- `EnterTavern/EnterChapel/EnterWilds` set zone + `ScreenExplore` +
  `LoadCurrentMap` (`world.go:36-83`). `EnterWilds` first stores
  `LastTownX/Y` for seamless return.
- `ReturnToTown` (`world.go:85-141`): from tavern/chapel places the player one
  tile *below* the matching door symbol `T`/`A` (first match scanning rows);
  from wilds restores `LastTownX/Y` if still walkable, else stands beside the
  first `'>'` gate.
- Inter-city gates (`StepThroughExit`, `world.go:192-238`): stepping on an exit
  rune fires the matching `ExitDef` — sets `CityID`/`Zone`, reloads the map,
  then scans for the `spawn_tile` rune and places the player on the first
  walkable non-building-blocked 4-neighbour (priority order left, right, down,
  up). Crossing cities costs `AdvanceMinutes(25)` + `RefreshMarket()`.
- Exit tables are the `town_exits` / `wilds_exits` YAML lists (see §3 and
  `world.yaml:11-16` etc.). `NearbyExit` finds an exit rune within 2 tiles for
  signpost UI (`world.go:168-188`).
- Legacy `H` key toggles town↔wilds directly (`app.go:639-647`).

### 4.8 Monster stepping (wilds)

`StepMonsters` (`tilemap.go:465-545`): each monster symbol on the map moves with
p≈0.55 per tick. If Manhattan distance to player ≤ 4 and player x > 4 (exit
safe zone), it biases toward the player (dominant axis first, then the other,
then shuffled random dirs). Stepping onto the player starts combat (only when
player x > 4). Monsters may only move onto `'.'` or `','` tiles and restore
their old tile to `BaseAt`. Returns `MonsterMoveEvent` for interpolation.
