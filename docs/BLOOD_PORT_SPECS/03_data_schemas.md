# 03 — Data Schemas (YAML → JSON)

Sources: `internal/data/loader.go`, `internal/data/items.yaml`,
`internal/data/classes.yaml`, `internal/data/npc_roster.yaml`,
`internal/data/npc_spec.go`, `internal/data/world.yaml`.
All YAML is embedded (`//go:embed *.yaml`, `loader.go:11-12`) and unmarshalled
with `gopkg.in/yaml.v3` (`loader.go:332-341`). Unknown fields are ignored
(no `KnownFields`). Base commit `a9ca410`.

Every localized string uses `LocalizedText { ko, en }` (`loader.go:15-18`);
`Get(lang)` prefers KO when lang is Korean and KO non-empty, else EN, else KO.

---

## 1. `items.yaml` — `[]ItemDef` (`loader.go:124-143`)

Top-level: YAML list of item objects.

| Field | YAML key | Go type | Required | Notes |
|---|---|---|---|---|
| id | `id` | string | yes | unique key into `ItemByID` |
| aliases | `aliases` | []string | no | search aliases (`FindItemByQuery`, `state.go:381-407`) |
| name | `name` | LocalizedText | yes | `{ko, en}` |
| desc | `desc` | LocalizedText | no | `{ko, en}` |
| type | `type` | ItemType | yes | enum below |
| base_price | `base_price` | int | no | market base |
| weight | `weight` | int | no | carry weight units |
| hp | `hp` | int | no | HP restored on use |
| hunger | `hunger` | int | no | hunger restored |
| stamina | `stamina` | int | no | stamina restored |
| atk | `atk` | int | no | ATK contribution (all equip slots) |
| def | `def` | int | no | DEF contribution |
| carry | `carry` | int | no | adds to `MaxCarry` when equipped (`state.go:289-299`) |
| atk_bonus | `atk_bonus` | int | no | temporary next-combat ATK (`Player.TempATK`) |
| avatar_part | `avatar_part` | string | no | paper-doll layer id |
| wclass | `wclass` | string | weapons only | `sword/dagger/bow/staff` |
| magic | `magic` | bool | no | weapon can channel magic (gates magic skills) |
| aclass | `aclass` | string | armor only | `cloth/light/heavy` |

`ItemType` enum (`loader.go:110-122`): `food, trade, loot, weapon, armor,
head, back, boots, accessory, bag, potion`.

JSON example — `healing_potion` (`items.yaml:46-53`):

```json
{
  "id": "healing_potion",
  "aliases": ["potion", "포션", "물약", "회복물약"],
  "name": { "ko": "회복 물약", "en": "Healing Potion" },
  "desc": { "ko": "전투 중 체력을 45 회복", "en": "Restores 45 HP in or out of combat" },
  "type": "potion",
  "base_price": 22,
  "weight": 1,
  "hp": 45
}
```

(omitted fields decode as zero values; `omitempty` is not used in Go structs,
so a faithful JSON export would include all fields — the example shows the
authored subset.)

Weapon/armor class rules live in `docs/WEAPON_CLASS_RULES.md` and
`internal/game/weapon_class.go` (fit multipliers, magic gate, FX kinds).

---

## 2. `classes.yaml` — `[]ClassDef` (`loader.go:51-74`)

Top-level: YAML list.

| Field | YAML key | Go type | Required | Notes |
|---|---|---|---|---|
| id | `id` | string | yes | `base/knight/merchant/archer/mage` |
| name | `name` | LocalizedText | yes | |
| desc | `desc` | LocalizedText | no | |
| base_hp | `base_hp` | int | yes | → `Player.MaxHP` |
| base_stamina | `base_stamina` | int | yes | → `Player.MaxStamina` |
| base_carry | `base_carry` | int | yes | + equipped `carry` |
| starting_gold | `starting_gold` | int | yes | |
| trade_bonus | `trade_bonus` | float64 | no | e.g. 0.12 = +12% prices |
| drop_bonus | `drop_bonus` | float64 | no | added to drop chance |
| stats | `stats` | Stats | yes | `{str, agi, vit, int, cha}` ints |
| start_weapon | `start_weapon` | string | no | item id, `""` = bare hands |
| start_armor | `start_armor` | string | no | item id |
| start_head | `start_head` | string | no | headgear item id (restored on load if empty, `save.go:70-72`) |
| skill | `skill` | SkillDef | yes | see below |
| weapon_fit | `weapon_fit` | map[string]float64 | no | wclass → ATK fraction |
| weapon_fit_default | `weapon_fit_default` | float64 | no | fallback inside table |
| armor_fit | `armor_fit` | map[string]float64 | no | aclass → DEF fraction |
| armor_fit_default | `armor_fit_default` | float64 | no | |

`SkillDef` (`loader.go:39-49`): `id, name{ko,en}, desc{ko,en},
stamina_cost:int, multiplier:float64, ignore_def:bool, guaranteed:bool,
def_boost:int, magic:bool`.

Fit lookup rules (`loader.go:79-106`): nil table → 1.0; missing key →
`*_default` if >0 else 0.5.

JSON example — `knight` (`classes.yaml:45-88`):

```json
{
  "id": "knight",
  "name": { "ko": "기사", "en": "Knight" },
  "desc": { "ko": "높은 체력과 방어력으로 전장을 지배하는 중갑 전사", "en": "Armored warrior with high HP, defense, and heavy strikes" },
  "base_hp": 120,
  "base_stamina": 90,
  "base_carry": 12,
  "starting_gold": 60,
  "trade_bonus": 0.0,
  "drop_bonus": 0.0,
  "stats": { "str": 9, "agi": 5, "vit": 9, "int": 3, "cha": 5 },
  "start_weapon": "iron_sword",
  "start_armor": "chainmail",
  "start_head": "iron_helm_gear",
  "weapon_fit_default": 0.5,
  "weapon_fit": { "sword": 1.0, "dagger": 0.7, "bow": 0.4, "staff": 0.3 },
  "armor_fit_default": 0.6,
  "armor_fit": { "heavy": 1.0, "light": 0.65, "cloth": 0.5 },
  "skill": {
    "id": "shield_bash",
    "name": { "ko": "방패 강타", "en": "Shield Bash" },
    "desc": { "ko": "1.7배 물리 피해 + 이번 턴 방어력 상승", "en": "1.7x physical damage + temporary defense boost" },
    "stamina_cost": 18,
    "multiplier": 1.7,
    "def_boost": 5
  }
}
```

All five classes: `base` (bald avatar class), `knight`, `merchant`, `archer`,
`mage` — full stats in `classes.yaml:1-225`.

---

## 3. `npc_roster.yaml` — `[]NpcSpec` (`npc_spec.go:18-47`)

Roster NPCs extend the legacy `npcs.yaml` `NPCDef` (alias of `NpcSpec`,
`loader.go:230-232`). Exactly 3 roster NPCs per city, 12 total
(`npc_roster.yaml:1-5`). Duplicate ids across files are rejected
(`loader.go:319-322`).

| Field | YAML key | Go type | Required | Notes |
|---|---|---|---|---|
| id | `id` | string | yes | unique |
| city_id | `city_id` | string | no | `alderbury/eisenberg/bruges/winchester` |
| zone | `zone` | string | no | `town` / `tavern` / `chapel` |
| role_key | `role_key` | string | no | preset selector, e.g. `tavern_keeper` |
| preset | `preset` | string | no | explicit `NpcPresets` name |
| seed | `seed` | uint64 | no | 0 → derived from role/city/id |
| name | `name` | LocalizedText | yes | |
| role | `role` | LocalizedText | yes | job title |
| avatar | `avatar` | AvatarSpec | no | explicit full override (legacy compat) |
| override | `override` | *NpcAvatarOverride | no | pointer-typed per-field overrides (`none`/`bald` meaningful) |
| placement | `placement` | NpcPlacement | no | see below |
| facing | `facing` | string | no | `down/right/up/left` |
| idle_anim | `idle_anim` | string | no | `idle/work/preach/hammer/trade/guard/fish/read`… |
| schedule | `schedule` | []NpcScheduleEntry | no | time-windowed placement/dialogue |
| services | `services` | []NpcService | no | `{kind, ref?}` |
| dialogues | `dialogues` | []LocalizedText | no | default lines |
| dialogue_sets | `dialogue_sets` | map[string][]LocalizedText | no | e.g. `night:` |
| variants | `variants` | []NpcVariant | no | `{when, overlay}` conditional looks |
| portrait_id | `portrait_id` | string | no | static portrait fallback, e.g. `npc_bishop` |
| portrait | `portrait` | NpcPortraitSpec | no | `{mode: auto|static|rendered|none, scale, crop: bust|full, background}` |

`NpcPlacement` (`npc_spec.go:86-95`): `zone, tile_symbol, x*, y*,
elevation_px, prop_id, patrol:[{x,y}], wander_radius`.
`NpcService.kind` enum (comment `npc_spec.go:103`):
`dialogue/tavern/market/chapel/quests/travel/shop/rumor/smith` (smith used by
roster, `npc_roster.yaml:176`).
`NpcScheduleEntry` (`npc_spec.go:107-114`): `from:"HH:MM", to:"HH:MM",
placement?, avatar_overlay?, dialogue_set?, idle_anim?`.
`AvatarSpec` fields (`loader.go:209-228`): `body_type, face_shape, eyes,
brows, expression, beard, beard_color, eyewear, hair_style, headgear, skin,
back, outfit, face, head, hair_color, weapon, boots`.

Deterministic presets `NpcPresets` (`npc_spec.go:155-436`): `tavern_keeper`,
`bishop`, `villager`, `blacksmith`, `merchant`, `priest`, `town_guard`,
`farmer`, `noble`, `fisher`, `beggar`, `coachman` — each fixes an
`AvatarSpec` plus optional `Vary` fields resolved from the seed stream.
`ResolveNpcSpec` produces `ResolvedNpcSpec{Spec, Avatar, Seed, Digest,
PresetVersion}` with `NpcGenVersion = 1` (`npc_spec.go:12, 128-135`).

Roster example — `merchant_alderbury` (`npc_roster.yaml:86-119`):

```yaml
- id: merchant_alderbury
  city_id: alderbury
  zone: town
  role_key: merchant
  preset: merchant
  name: { ko: "상인 마틸다", en: "Merchant Matilda" }
  role: { ko: "알더베리 시장 상인", en: "Alderbury Market Merchant" }
  placement: { zone: town, x: 24, y: 11 }
  facing: left
  idle_anim: trade
  services: [{ kind: market }, { kind: shop }]
  portrait: { mode: auto, scale: 5, crop: bust }
  dialogues:
    - ko: "어서 오세요! 알더베리 시장 물가는 오늘도 좋습니다."
      en: "Welcome! Alderbury's market prices are fine today too."
  dialogue_sets:
    night:
      - ko: "시장은 문을 닫았지만 필요한 이야기는 아직 나눌 수 있지요."
        en: "The stalls are closed, but I can still share a word or two."
  schedule:
    - from: "06:00"
      to: "18:00"
      placement: {zone: town, x: 24, y: 11}
      idle_anim: trade
    - from: "18:00"
      to: "06:00"
      placement: {zone: town, x: 20, y: 11}
      idle_anim: idle
      dialogue_set: night
```

JSON conversion (faithful, all authored fields):

```json
{
  "id": "merchant_alderbury",
  "city_id": "alderbury",
  "zone": "town",
  "role_key": "merchant",
  "preset": "merchant",
  "name": { "ko": "상인 마틸다", "en": "Merchant Matilda" },
  "role": { "ko": "알더베리 시장 상인", "en": "Alderbury Market Merchant" },
  "placement": { "zone": "town", "x": 24, "y": 11 },
  "facing": "left",
  "idle_anim": "trade",
  "services": [{ "kind": "market" }, { "kind": "shop" }],
  "portrait": { "mode": "auto", "scale": 5, "crop": "bust" },
  "dialogues": [
    { "ko": "어서 오세요! 알더베리 시장 물가는 오늘도 좋습니다.", "en": "Welcome! Alderbury's market prices are fine today too." }
  ],
  "dialogue_sets": {
    "night": [
      { "ko": "시장은 문을 닫았지만 필요한 이야기는 아직 나눌 수 있지요.", "en": "The stalls are closed, but I can still share a word or two." }
    ]
  },
  "schedule": [
    { "from": "06:00", "to": "18:00",
      "placement": { "zone": "town", "x": 24, "y": 11 }, "idle_anim": "trade" },
    { "from": "18:00", "to": "06:00",
      "placement": { "zone": "town", "x": 20, "y": 11 },
      "idle_anim": "idle", "dialogue_set": "night" }
  ]
}
```

---

## 4. `world.yaml` — `[]CityDef` (`loader.go:153-168`)

Top-level: YAML list of 4 cities.

| Field | YAML key | Go type | Required | Notes |
|---|---|---|---|---|
| id | `id` | string | yes | `alderbury/eisenberg/bruges/winchester` |
| name | `name` | LocalizedText | yes | |
| tavern_name | `tavern_name` | LocalizedText | no | |
| wilds_name | `wilds_name` | LocalizedText | no | hunting-ground name |
| desc | `desc` | LocalizedText | no | region banner text |
| specialties | `specialties` | []string | no | item ids cheaper here |
| demands | `demands` | []string | no | item ids pricier here |
| gear_stock | `gear_stock` | []string | no | gear ids sold at market |
| monsters | `monsters` | []string | no | monster ids in wilds |
| forage_items | `forage_items` | []string | no | `*` pickup pool |
| town_exits | `town_exits` | []ExitDef | no | town gate triggers |
| wilds_exits | `wilds_exits` | []ExitDef | no | wilds gate triggers |
| town_map | `town_map` | []string | yes | ASCII rows (see 01) |
| wilds_map | `wilds_map` | []string | yes | ASCII rows |

`ExitDef` (`loader.go:145-151`): `tile:string` (rune `> < 1 2`),
`to_city:string`, `to_zone:string` (`town`/`wilds`),
`spawn_tile:string`, `label:LocalizedText`.

Alderbury excerpt (`world.yaml:1-16`):

```yaml
- id: alderbury
  name: { ko: "알더베리", en: "Alderbury" }
  tavern_name: { ko: "백조 여관", en: "The White Swan" }
  wilds_name: { ko: "블랙우드 숲", en: "Blackwood" }
  desc: { ko: "밀밭과 사과 과수원이 펼쳐진 잉글랜드풍 중세 농업 장원", en: "A peaceful medieval farming manor of wheat fields and orchards" }
  specialties: [wheat, cider, timber]
  demands: [iron_ore, spices]
  gear_stock: [healing_potion, iron_sword, oak_bow, apprentice_staff, leather_vest, straw_hat_gear, ranger_hood_gear, leather_boots_gear, traveler_pack]
  monsters: [slime, wolf]
  forage_items: [wild_herb, timber]
  town_exits:
    - { tile: ">", to_city: alderbury, to_zone: wilds, spawn_tile: "<", label: { ko: "동문 → 셔우드 숲 (사냥터)", en: "East Gate → Sherwood Wilds" } }
  wilds_exits:
    - { tile: "<", to_city: alderbury, to_zone: town, spawn_tile: ">", label: { ko: "서문 → 알더베리 마을", en: "West Gate → Alderbury Town" } }
    - { tile: "1", to_city: eisenberg, to_zone: town, spawn_tile: "1", label: { ko: "북쪽 산길 → 아이젠베르크", en: "North Mountain Path → Eisenberg" } }
    - { tile: "2", to_city: bruges, to_zone: town, spawn_tile: "1", label: { ko: "남쪽 해안길 → 브뤼허", en: "South Coast Road → Bruges" } }
```

JSON conversion of the exits block:

```json
"town_exits": [
  { "tile": ">", "to_city": "alderbury", "to_zone": "wilds",
    "spawn_tile": "<",
    "label": { "ko": "동문 → 셔우드 숲 (사냥터)", "en": "East Gate → Sherwood Wilds" } }
],
"wilds_exits": [
  { "tile": "<", "to_city": "alderbury", "to_zone": "town",
    "spawn_tile": ">",
    "label": { "ko": "서문 → 알더베리 마을", "en": "West Gate → Alderbury Town" } },
  { "tile": "1", "to_city": "eisenberg", "to_zone": "town",
    "spawn_tile": "1",
    "label": { "ko": "북쪽 산길 → 아이젠베르크", "en": "North Mountain Path → Eisenberg" } },
  { "tile": "2", "to_city": bruges, "to_zone": "town",
    "spawn_tile": "1",
    "label": { "ko": "남쪽 해안길 → 브뤼허", "en": "South Coast Road → Bruges" } }
]
```

Also loaded but out of scope for this doc: `monsters.yaml` (`MonsterDef`,
`loader.go:175-187`), `quests.yaml` (`QuestDef`, `loader.go:196-206`),
`npcs.yaml` (legacy single-NPC `NpcSpec`), `equipment_bindings.yaml`,
`equipment_recipes.yaml`, `recipes.go`.

---

## 5. Port notes

- Field names are snake_case YAML == snake_case JSON tags.
- `LocalizedText` is always `{ko, en}`; fall back EN→KO per `Get()`.
- Enums are plain strings; unknown values are not validated at load time
  (no enum check in `loadYAML`) — validate in the port if desired.
- `x`/`y` in `NpcPlacement` are `*int` (`omitempty`) — absent means "find by
  `tile_symbol` or schedule default".
- Map rows are strings; `'@'` is spawn-only, `' '` trailing columns are
  significant.
