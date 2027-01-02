# 06 — Game Rules

Sources: `internal/game/{combat.go,state.go,weapon_class.go,save.go,economy.go,tavern.go,world.go}`,
`docs/WEAPON_CLASS_RULES.md` (authoritative Korean spec, mirrored below).
Base commit `a9ca410`.

---

## 1. Combat (`internal/game/combat.go`)

`StartCombat(monsterID, mx, my, fromMap)` opens `CombatState{EnemyHP:
mon.HP, EnemyMaxHP: mon.HP}` and switches `Screen = ScreenCombat`
(`combat.go:9-26`).

### Player attack — `CombatAttack()` (`combat.go:37-69`)

```
raw   = PlayerATK() + RNG.Intn(4) - 1        // uniform 0..3 bonus
crit  = RNG.Float64() < 0.08 + AGI*0.015     // crit chance
if crit: raw = round(raw * 1.5)
dmg   = max(1, raw - monster.DEF)
EnemyHP = max(0, EnemyHP - dmg)
```

On kill → `handleCombatVictory` (`combat.go:181-226`):

```
gold   = mon.MinGold + (MaxGold>MinGold ? RNG.Intn(MaxGold-MinGold+1) : 0)
+ gold, TempATK = 0
if FromMap: monster tile on map restored to BaseAt(); player moved onto it
for each drop d in mon.Drops: if RNG < d.Chance + class.DropBonus → AddItem(d.ItemID,1)
hunt quests: qp.Kills++ for accepted, uncompleted hunt quests on mon.ID
Combat = nil; Screen = ScreenExplore; GrantEXP(mon.EXP); AdvanceMinutes(15)
```

### Class skill — `CombatSkill()` (`combat.go:71-114`)

Gate order: skill exists → `skill.Magic` requires equipped weapon
`items[id].Magic == true` (hard block, no stamina/turn cost) → stamina ≥
`StaminaCost` → pay cost.

```
effectMult = weaponEffect(weaponFit) × armorEffect(armorFit)   // see §3
defBoost   = round(skill.DefBoost × effectMult)                // → Combat.TempDefBuff
raw        = round(PlayerATK × skill.Multiplier × effectMult)
def        = skill.IgnoreDef ? 0 : monster.DEF
dmg        = max(2, raw - def)
EnemyHP    = max(0, EnemyHP - dmg)
then enemyTurn (TempDefBuff stays until next action)
```

`effectMult < 1` logs `msg.misfit_skill`.

### Defend / item / flee (`combat.go:116-159`)

- `CombatDefend`: `Defending=true`, `Stamina += 12` (clamped), enemy turn.
- `CombatUseHealingItem`: priority `healing_potion → mutton_stew → wild_herb
  → rye_bread`; consumes via `EatItem`, then enemy turn.
- `CombatFlee`: `chance = 0.45 + AGI*0.03` (+0.15 merchant). Success →
  combat ends; fail → log + enemy turn.

### Enemy turn (`combat.go:162-179`)

```
dodge = 0.04 + AGI*0.012        // player dodge vs enemy
dmg   = max(1, (mon.ATK + RNG.Intn(3) - 1) - PlayerDEF())
if Defending: dmg = max(1, dmg/2)
HP -= dmg; if HP<=0 → handleCombatDefeat
```

### Defeat (`combat.go:228-239`)

```
penalty = min(Gold, max(10, Gold/4))   // lose up to 25%, min 10
gold   -= penalty
HP     = max(15, MaxHP/2); Stamina = max(20, MaxStamina/2)
TempATK = 0; Combat = nil; Zone = town; Screen = tavern; reload map
```

### EXP / leveling (`combat.go:241-270`)

`NextEXP` starts 50 (`state.go:233`); on level-up `NextEXP =
round(NextEXP × 1.45)`; `EXP` carries remainder.

| Class | Stat growth per level |
|---|---|
| any | `VIT += 1`; `MaxHP += 12 + VIT/2`; `MaxStamina += 8`; HP/Stamina refill |
| knight | `STR += 2`, `VIT += 1` (extra) |
| merchant | `CHA += 2`, `AGI += 1` |
| archer | `AGI += 2`, `STR += 1` |
| mage | `INT += 2`, `CHA += 1` |

### Economy-adjacent rules

- Carry: `MaxCarry = class.BaseCarry + Σ equipped item.Carry`
  (`state.go:289-297`); `UsedCarry = Σ weight×qty` (`state.go:300-311`);
  move/add blocked when exceeding (`state.go:363+`, `AddItem`).
- Hunger ≤ 0 → `PlayerATK` reduced by 3, min 1 (`state.go:330-334`).
- Victory advances clock `+15 min` (`combat.go:225`); travel `+25 min`
  (`world.go:204`); tavern rest resets to 07:00 morning (`tavern.go:72-73`).

---

## 2. Weapon/armor class fit (`internal/game/weapon_class.go`, `docs/WEAPON_CLASS_RULES.md`)

Mirrored verbatim from the authoritative doc.

### Item classes

- `wclass ∈ {sword, dagger, bow, staff}`; `magic: true` only on
  `apprentice_staff`/`arcane_staff`. Bare hands = no fit penalty.
- `aclass ∈ {cloth, light, heavy}`; required on all `type: armor`.

### Fit tables (`classes.yaml`)

Weapon fit (missing class → `weapon_fit_default`; nil table → 1.0):

| Class | default | sword | dagger | bow | staff |
|---|---:|---:|---:|---:|---:|
| base | 0.7 | 0.9 | 0.9 | 0.8 | 0.7 |
| knight | 0.5 | 1.0 | 0.7 | 0.4 | 0.3 |
| merchant | 0.6 | 0.8 | 1.0 | 0.7 | 0.4 |
| archer | 0.5 | 0.6 | 0.8 | 1.0 | 0.4 |
| mage | 0.5 | 0.5 | 0.6 | 0.5 | 1.0 |

Armor fit:

| Class | default | cloth | light | heavy |
|---|---:|---:|---:|---:|
| base | 0.8 | 0.8 | 0.8 | 0.8 |
| knight | 0.6 | 0.5 | 0.65 | 1.0 |
| merchant | 0.75 | 0.85 | 1.0 | 0.55 |
| archer | 0.75 | 0.85 | 1.0 | 0.55 |
| mage | 0.5 | 1.0 | 0.6 | 0.35 |

### Formulas

```
weaponATKcontrib = round(weapon.ATK × weaponFit)   // weapon slot only
armorDEFcontrib  = round(armor.DEF  × armorFit)    // armor slot only
head/back/boots/accessory ATK·DEF: raw sum

baseATK = STR  (mage→INT; archer→(AGI+STR)/2)
PlayerATK = baseATK + ΣATK + TempATK  (−3 if Hunger≤0, min 1)
PlayerDEF = VIT/2 + ΣDEF + TempDefBuff

skillWeaponEffect(fit) = 0.5  + 0.5  × clamp01(fit)   // SkillWeaponFitFloor
skillArmorEffect(fit)  = 0.75 + 0.25 × clamp01(fit)   // SkillArmorFitFloor
effectMult = product
DefBoost    = round(skill.DefBoost × effectMult)
```

### Magic gate & FX

- Magic skills require `magic:true` weapon; otherwise hard-blocked (no cost,
  no turn).
- FX kind by equipped weapon: `staff+magic→fireball`, `sword→sword`,
  `dagger→dagger`, `bow→arrow`, `staff/non-magic or bare→slash`.

---

## 3. Save JSON schema (`internal/game/save.go`)

Path: `~/.consolord_save.json` (`DefaultSavePath`, `save.go:25-29`).
`json.MarshalIndent` 2-space; load is lenient (`json.Unmarshal`, missing maps
recreated, `HeadID` backfilled from class default `save.go:55-72`).

```json
{
  "lang": "ko",
  "player": {
    "name": "Aldric",
    "class_id": "knight",
    "level": 1,
    "exp": 0,
    "next_exp": 50,
    "hp": 120, "max_hp": 120,
    "hunger": 100, "max_hunger": 100,
    "stamina": 90, "max_stamina": 90,
    "gold": 60,
    "stats": { "str": 9, "agi": 5, "vit": 9, "int": 3, "cha": 5 },
    "weapon_id": "iron_sword",
    "armor_id": "chainmail",
    "head_id": "iron_helm_gear",
    "back_id": "", "boots_id": "", "accessory_id": "",
    "bag_id": "",
    "inventory": { "rye_bread": 3, "healing_potion": 1 },
    "avatar": { "body_type": "balanced", "...": "AvatarSpec fields — see 03 §3" },
    "temp_atk": 0,
    "drank_ale": false
  },
  "day": 1,
  "day_minutes": 420,
  "time": "morning",
  "city_id": "alderbury",
  "zone": "town",
  "daily_prices": { "alderbury": { "wheat": 8 } },
  "boom": { "city_id": "", "item_id": "" },
  "quests": { "q_id": { "accepted": true, "completed": false, "kills": 0 } }
}
```

Field ↔ struct map: `SaveSnapshot` (`save.go:11-21`) → `Player`
(`state.go:60-84`), `QuestProgress` (`state.go:87-91`), `MarketBoom`
(`state.go:93-96`). `CombatState` is **not persisted** (transient).
`day_minutes` is minutes-since-midnight 0..1439; `time` is the bucket
(`morning/noon/evening/night` — `TimeOfDay`, `world.go:9-19`).

### Time-of-day buckets (`world.go:9-19`)

`timeOfDayFromMinutes` (`world.go:7-19`): hour buckets of `day_minutes/60 % 24`:

| Hours (0-23) | TimeOfDay |
|---|---|
| 05:00–08:59 | `morning` |
| 09:00–16:59 | `noon` |
| 17:00–20:59 | `evening` |
| 21:00–04:59 | `night` |

---

## 4. Port checklist

- All combat RNG via a seedable stream; crit/dodge/loot/flee use single
  `Float64()` draws — order matters for determinism.
- `round` = `math.Round` (half away from zero).
- Fit lookups: nil map → 1.0; missing key → `*_default` if >0 else 0.5
  (`loader.go:79-106`).
- Save file is plain JSON; tolerant reader (unknown fields ignored by
  `encoding/json` default).
