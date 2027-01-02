# Golden fixtures for the Blood port

Deterministic expected outputs that a Blood-language reimplementation of
consolord must reproduce. Everything here is generated from **current main**
Go code — expectations are captured by running the real engine, never
hand-computed.

| File | Contents | Cases |
|---|---|---|
| `tavern_movement_cases.json` | Tavern interior ASCII map + movement/interaction step cases | 11 |
| `town_movement_cases.json` | Alderbury town ASCII map + one town collision/transition sample | 1 |
| `catalog_rules_cases.json` | Weapon/armor class-fit, ATK/DEF rounding, skill gating & misfit effect | 47 |
| `catalog_export.json` | Go-loader JSON export of all static game data (no YAML needed) | — |
| `gen/main.go` | Regenerator: drives `internal/game` and dumps the case fixtures | — |
| `export/main.go` | Exporter: dumps `data.LoadCatalog`/gear bindings/recipes to JSON | — |
| `verify/main.go` | `go run` verifier: compares Blood results JSON against a fixture | — |

Regenerate after any engine/data change:

```sh
go run ./docs/BLOOD_PORT_SPECS/golden/gen     # all *_cases.json fixtures
go run ./docs/BLOOD_PORT_SPECS/golden/export  # catalog_export.json
```

The generators record `source.commit` (git HEAD) inside each fixture.

---

## 1. `tavern_movement_cases.json`

### Top level

```json
{
  "fixture": "tavern_movement_cases",
  "version": 1,
  "source": { "repo": "consolord", "commit": "<sha>", "generated_by": "..." },
  "map": {
    "zone": "tavern", "width": 35, "height": 14,
    "rows": ["...14 verbatim ASCII rows from internal/game/tilemap.go tavernInteriorRows..."],
    "spawn": { "x": 13, "y": 11 }
  },
  "step_vocabulary": { "...": "..." },
  "cases": [ ... ]
}
```

`map.rows` is the authoritative tavern interior (post-#69 ㄷ-shaped bar
counter: `K` tiles at `(9,2) (12,2) (9..12,3)`, keeper NPC inside at
`(10,2)` day / `(11,2)` night schedule). `@` in the source rows is the spawn;
it is already replaced by `.` in `Tiles` and reported via `map.spawn`.

### Case shape

```json
{
  "case_id": "tavern_keeper_dialogue_across_counter",
  "description": "...",
  "setup":   { "class_id": "knight", "day_minutes": 540 },
  "start":   { "x": 10, "y": 4, "facing": "up" },
  "steps":   [ { "type": "interact" }, { "type": "move", "dir": "up" }, ... ],
  "expected": {
    "final": { ...state... },
    "steps": [ { ...state... }, ... ]   // one per input step, same order
  }
}
```

`setup.day_minutes` is minutes-since-midnight (540 = 09:00). It drives the
NPC schedule (keeper placement/dialogue set) exactly like the live game.
`start` places the player directly (the engine's `Map.PlayerX/Y` are set
after `LoadCurrentMap`); `start.facing` is the initial 4-direction facing.

### Step vocabulary (mirrors `internal/gfx/app.go` explore input)

| `type` | Extra fields | Semantics |
|---|---|---|
| `move` | `dir`: `up`/`down`/`left`/`right` | WASD/arrow move. Facing updates to `dir` **even when blocked** (app calls `SetFacing` before `Move`). While `screen != "explore"` it is a no-op (`note: "screen_locked"`). While seated, any move/`interact`/`sit` stands up and consumes the step (`note: "seated_stand"`). |
| `interact` | — | `[E]`/`[Enter]`. Priority: roster NPC within Chebyshev ≤ 2 → facility adjacent (≤1) → facility within 2 → nearest unoccupied seat in the 2-box (auto-sit). In dialogue screen it advances a line instead. |
| `dialogue_advance` | — | `[E]`/Space/`[Enter]` on `screen: "dialogue"`; the advance that passes the last line closes the dialogue. No-op otherwise. |
| `esc` | — | `[Esc]`: closes dialogue, or leaves `tavern`/`chapel`/`market`/`board` screens back to `explore`. |
| `sit` | `seat_id` optional (`"tavern:X,Y"`) | Sit on an explicit seat (must be within Chebyshev ≤ 2 and free → `CanSit`), or auto-pick `NearbySeat(facing)` when `seat_id` is empty/omitted. On success `facing` becomes the seat's facing. |
| `stand` | — | `StandUp()`; `note: "no_op"` when not seated. |

### Per-step state object (`expected.steps[i]` and `expected.final`)

```json
{
  "x": 13, "y": 10,               // player tile
  "zone": "tavern",               // town|wilds|tavern|chapel
  "screen": "explore",            // explore|tavern|chapel|market|board|combat|dialogue|inventory
  "sitting": false,
  "seat_id": "tavern:4,5",        // only when sitting
  "facing": "up",                 // down|up|left|right
  "day": 1, "minutes": 540,       // in-game clock (minutes since midnight)
  "gold": 60, "hp": 120, "stamina": 90, "hunger": 100,
  "moved": true,                  // player tile changed this step
  "blocked": false,               // move attempted with no effect (solid/NPC/OOB)
  "note": "moved"                 // see vocabulary below
}
```

`note` vocabulary (deterministic, produced by the harness):

- `moved` — tile changed, nothing else.
- `blocked` / `blocked:oob` — move had no effect (solid tile, NPC-occupied
  tile, building-wall footprint, or out of bounds). The tavern is fully
  walled, so `blocked:oob` is unreachable there but kept for other maps.
- `trigger:zone:<zone>` — stepped on a transition tile (`<` exit →
  `ReturnToTown`, etc.). Position may or may not change.
- `trigger:screen:<screen>` — stepped on a facility trigger.
- `trigger:vitals` — stepped on `R` bed: `RestAtTavern` fired (position does
  **not** change; day/minutes/gold/hp/stamina do).
- `screen_locked` — input ignored because `screen != "explore"`.
- `seated_stand` — input while seated stood the player up, no other effect.
- `dialogue:<npc_id>` — `[E]` started dialogue with that roster NPC.
- `dialogue_advance` / `dialogue_closed` — dialogue line advanced / closed.
- `screen:<screen>` — `[E]` opened a facility screen (e.g. `screen:tavern`
  via the `K` counter).
- `screen_closed:<screen>` — `[Esc]` left a facility screen.
- `sit:<seat_id>` / `sit_fail:<seat_id|none>` — seat attempt result.
- `stood` / `no_op` — `stand` step result / unrecognized no-op input.
- `zone:<zone>` — `[E]`-driven zone change.
- `spawn` — synthetic state emitted when a case has zero steps.

### Coverage map

| Case | Exercises |
|---|---|
| `tavern_spawn_walk_open_floor` | `.`/`C` walkable, `t` table block at (13,6) |
| `tavern_table_chair_blocked` | `t`/`h` solid probes on the (22,4) table set |
| `tavern_bar_counter_K_solid` | `K` counter solid from north & south; keeper NPC tile block; `#` wall |
| `tavern_keeper_dialogue_across_counter` | NPC dialogue across the solid counter (Chebyshev 2), movement lock in dialogue, K block after close |
| `tavern_counter_screen_via_K` | `K` facility → `screen:tavern`, NPC-priority-over-facility, Esc close |
| `tavern_sit_stand_chair` | auto/explicit sit, sit-while-seated stands, out-of-range `sit_fail`, `stand` |
| `tavern_side_room_and_bed_rest` | side-bedroom doorway (row 6), `R` bed rest trigger ×2 (gold/day/minutes), `#`/`-` bedroom walls |
| `tavern_partition_wall_blocked` | `|` partition blocks except the row-6 gap |
| `tavern_exit_return_town` | `<` exit → `ReturnToTown`, town placement below `T` door |
| `tavern_planter_f_walkable` | `f` planters are **walkable** (not in `isSolidTile`), `#` floor edge |
| `tavern_props_blocked` | `F` hearth, `O` barrel, `h` chair solid probes |

Rules verified live (see `docs/BLOOD_PORT_SPECS/01_tilemaps_collision.md` §4):
solid set `internal/game/tilemap.go:146-154`, zone-scoped `K` solidity
`tilemap.go:161-173`, move order/guards `tilemap.go:225-338`, interaction
priority `internal/game/npc_runtime.go:317-341`, seating
`internal/game/seat.go`.

---

## 1b. `town_movement_cases.json`

Same envelope and per-step state schema as the tavern fixture, but
`map.zone = "town"` and `map.rows` are the alderbury `town_map` verbatim from
`internal/data/world.yaml` (60×28; `'@'` spawn at (22,12) → `map.spawn`).

The single case `town_spawn_walk_doors_npc` covers town-only rules:

- open `.`/`,` road walking and walkable `f` planters,
- `T` door trigger → `EnterTavern` (`trigger:zone:tavern`, tavern spawn),
- `<` exit → `ReturnToTown` placement one tile below the `T` door,
- the **invisible 5×3 building-wall footprint** (`isBlockedByBuildingWall`,
  `internal/game/tilemap.go:183-212`): `(17,8)` is `.` terrain yet blocked
  because it sits inside tavern `T`'s footprint,
- roster-NPC tile collision (merchant patrol blocks the road) and
  `[E]` → `dialogue:merchant_alderbury`,
- the town survival tick: every 14 `StepCounter` increments apply
  `Hunger -= 3` (`tilemap.go:327-346`) — visible as `hunger: 100 → 97` and
  `note: "trigger:vitals"` mid-case.

## 2. `catalog_rules_cases.json`

### Top level

```json
{
  "fixture": "catalog_rules_cases", "version": 1, "source": {...},
  "notes": ["...formula provenance..."],
  "cases": [ ... ]
}
```

### Case shape

```json
{
  "case_id": "skill_mage_sword_blocked",
  "class_id": "mage",
  "weapon_id": "iron_sword",
  "armor_id": "cloth_robe",
  "monster": { "id": "rock_golem", "atk": 16, "def": 8, "hp": 85 },
  "seed": 777,
  "expected": {
    "weapon_fit": 0.5, "armor_fit": 1,
    "weapon_atk": 6, "weapon_atk_contrib": 3,
    "armor_def": 2, "armor_def_contrib": 2,
    "player_atk": 14, "player_def": 4,
    "skill": { "...": "..." }        // present only for skill cases
  }
}
```

Field semantics (all captured from real engine calls):

- `weapon_fit` / `armor_fit` — class fit ratios via
  `ClassDef.WeaponFitFor`/`ArmorFitFor` (`internal/data/loader.go`); missing
  table → 1.0, missing key → `*_default` (else 0.5).
- `weapon_atk_contrib` = `round(weapon.atk × weapon_fit)`;
  `armor_def_contrib` = `round(armor.def × armor_fit)` — `math.Round`,
  half away from zero (`internal/game/state.go` `PlayerATK`/`PlayerDEF`).
- `player_atk` / `player_def` — full `Engine.PlayerATK()`/`PlayerDEF()` with
  **only** the case weapon+armor equipped (other slots cleared); includes the
  class base term (`STR`, `INT` for mage, `(AGI+STR)/2` for archer, `VIT/2`).
- `skill` — present when the case exercises the class skill. Captured by
  actually calling `Engine.CombatSkill()` against `monster` with `seed`.
  `rock_golem` (hp 85) is used everywhere so no case kills and victory RNG
  never perturbs results.

`skill` object fields:

| Field | Meaning |
|---|---|
| `id, magic, ignore_def, stamina_cost, multiplier` | class skill definition (`classes.yaml`) |
| `allowed` | `CombatSkill()` returned true |
| `block_reason` | `magic_weapon_required` (skill.Magic && weapon lacks `magic:true`), `insufficient_stamina`, or `none` — mirrors the gate order in `internal/game/combat.go:76-84` |
| `effect_mult` | `SkillEffectMultiplierForFits(wfit,afit)` = `(0.5+0.5·clamp01(wfit))·(0.75+0.25·clamp01(afit))`, `internal/game/weapon_class.go:29-45` |
| `def_boost` | `round(skill.def_boost × effect_mult)` → `TempDefBuff` |
| `raw_damage` | `round(player_atk × multiplier × effect_mult)` (pre-defense) |
| `damage_dealt` | actual `enemy_hp_before − enemy_hp_after` (post `max(2, raw−def)`) |
| `enemy_hp_before/after, temp_def_buff, stamina_before/after, player_hp_after, screen_after` | exact post-call engine state (enemy turn RNG included, fixed by `seed`) |
| `fx_kind` | `AttackFXKindFor` result: `fireball`/`sword`/`dagger`/`arrow`/`slash` (`weapon_class.go:95-110`) |
| `misfit_logged` | `effect_mult < 1−1e-9` → `msg.misfit_skill` fires (`combat.go:104-106`) |

Fit tables: `internal/data/classes.yaml` per class (`weapon_fit`,
`weapon_fit_default`, `armor_fit`, `armor_fit_default`); mirrored in
`docs/BLOOD_PORT_SPECS/06_game_rules.md` §2 and `docs/WEAPON_CLASS_RULES.md`.

Case counts: 35 fit/contrib sweeps (5 classes × weapons/armors incl. bare
hands) + 12 skill executions = **47**.

---

## 2b. `catalog_export.json`

One deterministic JSON document produced by `export/main.go` from the real Go
loaders — the Blood side can parse actual game data without YAML:

- `classes` — all `ClassDef` (stats, skill, `weapon_fit`/`armor_fit` tables + defaults)
- `items` — all `ItemDef` (type, atk/def, `wclass`/`aclass`/`magic`, prices, carry)
- `cities` — all `CityDef` incl. verbatim `town_map`/`wilds_map` rows, exits, specialties/demands/gear_stock/forage
- `monsters`, `quests` — full defs incl. drops
- `npcs` — legacy `npcs.yaml` single-N town NPCs; `npc_roster` — `npc_roster.yaml` roster (placement, schedule, services, dialogues/dialogue_sets)
- `equipment_bindings` — `equipment_bindings.yaml` outfits + back/weapon aliases
- `equipment_recipes` — `equipment_recipes.yaml` canonical recipes **and** resolved variants (`ExpandedRecipes`)

Field names are the YAML keys (snake_case); maps have sorted keys; output is
stable across runs. Regenerate with `go run ./docs/BLOOD_PORT_SPECS/golden/export`.

---

## 3. `verify/main.go` — result verifier

```sh
go run ./docs/BLOOD_PORT_SPECS/golden/verify \
  -fixture docs/BLOOD_PORT_SPECS/golden/tavern_movement_cases.json \
  -results blood_tavern_results.json
```

Flags: `-eps <float>` (float tolerance, default `0` = exact),
`-max-diffs <n>` (default 50).

### Results file schema (language-neutral)

The Blood side emits one JSON document per fixture:

```json
{
  "results": [
    { "case_id": "tavern_keeper_dialogue_across_counter",
      "result": { "final": { ... }, "steps": [ ... ] } },
    { "case_id": "skill_mage_sword_blocked",
      "result": { "weapon_fit": 0.5, "...": "..." } }
  ]
}
```

- `result` must mirror the fixture's `expected` object **exactly** — same
  keys, same array lengths/order. The verifier deep-compares field-by-field
  and prints diffs like `.steps[4].note: expected "blocked", got "moved"`.
- A bare JSON array of the same entry objects is also accepted.
- Exit code `0` = all cases present and identical; `1` = any diff, missing
  case, or unknown `case_id`; `2` = usage/parse error.

### How the Blood side consumes a fixture

1. Parse `map.rows` (tavern fixture) — 14 strings × 35 runes, `' '` void is
   solid, `@` already replaced by `.` with `map.spawn` giving the start.
2. For each case: build initial state from `setup` + `start`, then replay
   `steps` in order applying the documented step vocabulary, snapshotting the
   same state fields after **every** step.
3. Emit `{"case_id", "result": {"final": <last state>, "steps": [...]}}` —
   or for catalog cases `result` = the `expected` object itself.
4. Run the verifier; iterate until exit 0.

Determinism notes: fixture generation uses fixed seeds (`20240` movement,
`777+` catalog) and sorted/stable JSON output; the only RNG-dependent fields
(`player_hp_after`, `damage_dealt` tails) are pinned by `seed`.

## 4. Verification of this deliverable

```sh
go build ./...
go vet ./...
go test -count=1 ./...
```

`gen` and `verify` are plain `main` packages under `docs/`; they add no
production code and no test files.
