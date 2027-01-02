# 무기·방어구 직업 궁합 규칙 (WEAPON_CLASS_RULES)

콘솔로드의 무기/방어구는 분류(`wclass` / `aclass`)와 직업별 적합도 테이블을 가지며,
장착 장비가 직업에 맞지 않으면 **공격력·방어력·스킬 효과**가 함께 떨어집니다.
마법 스킬은 **마법 가능 무기(지팡이)** 없이는 어떤 경우에도 발동하지 않습니다.

저장 파일 포맷은 변경되지 않습니다(모든 계산은 임베드된 YAML 데이터에서 파생).

---

## 1. 무기 분류 (`items.yaml`)

| ID | 이름 | wclass | magic | ATK |
|---|---|---|---|---:|
| `iron_dagger` | 낡은 단검 | dagger | no | 3 |
| `iron_sword` | 강철 검 | sword | no | 6 |
| `knight_blade` | 왕실 장검 | sword | no | 12 |
| `oak_bow` | 참나무 활 | bow | no | 5 |
| `hunter_bow` | 엘븐 장궁 | bow | no | 11 |
| `apprentice_staff` | 견습 지팡이 | staff | **yes** | 5 |
| `arcane_staff` | 비전 지팡이 | staff | **yes** | 13 |

- 허용 `wclass`: `sword`, `dagger`, `bow`, `staff`
- `magic: true`는 마법 채널이 가능한 무기(현재 지팡이 2종)만 가짐. 마법 스킬 게이트와 전투 FX가 이 플래그를 사용합니다.
- 맨손(무기 슬롯 비어 있음)은 무기 분류/적합도 페널티가 없습니다.

## 2. 방어구 분류 (`items.yaml`)

| ID | 이름 | aclass | DEF |
|---|---|---|---:|
| `cloth_robe` | 여행자 로브 | cloth | 2 |
| `leather_vest` | 가죽 조끼 | light | 3 |
| `chainmail` | 사슬 갑옷 | heavy | 6 |
| `plate_armor` | 기사단 판금 갑옷 | heavy | 11 |

- 허용 `aclass`: `cloth`, `light`, `heavy`
- `type: armor`인 모든 아이템은 `aclass`가 필수이며, 다른 슬롯 아이템은 `wclass/aclass`를 비워 둡니다.

---

## 3. 직업별 무기 적합도 (`classes.yaml` `weapon_fit`)

표에 없는 무기 분류는 `weapon_fit_default`를 사용합니다. (테이블 자체가 없는 직업은 1.0)

| 직업 | default | sword | dagger | bow | staff |
|---|---:|---:|---:|---:|---:|
| `base` | 0.7 | 0.9 | 0.9 | 0.8 | 0.7 |
| `knight` | 0.5 | 1.0 | 0.7 | 0.4 | 0.3 |
| `merchant` | 0.6 | 0.8 | 1.0 | 0.7 | 0.4 |
| `archer` | 0.5 | 0.6 | 0.8 | 1.0 | 0.4 |
| `mage` | 0.5 | 0.5 | 0.6 | 0.5 | 1.0 |

## 4. 직업별 방어구 적합도 (`classes.yaml` `armor_fit`)

표에 없는 방어구 분류는 `armor_fit_default`를 사용합니다. (테이블 자체가 없는 직업은 1.0)

| 직업 | default | cloth | light | heavy |
|---|---:|---:|---:|---:|
| `base` | 0.8 | 0.8 | 0.8 | 0.8 |
| `knight` | 0.6 | 0.5 | 0.65 | 1.0 |
| `merchant` | 0.75 | 0.85 | 1.0 | 0.55 |
| `archer` | 0.75 | 0.85 | 1.0 | 0.55 |
| `mage` | 0.5 | 1.0 | 0.6 | 0.35 |

시작 장비는 모두 적합도 1.0입니다: 기사 `iron_sword`+`chainmail`, 상인 `iron_dagger`+`leather_vest`,
궁수 `oak_bow`+`leather_vest`, 마법사 `apprentice_staff`+`cloth_robe`.

---

## 5. 계산 공식

### 5.1 무기/방어구 적합도 배율

```
weaponFit = class.weapon_fit[item.wclass] (없으면 weapon_fit_default, 테이블 없으면 1.0)
armorFit  = class.armor_fit[item.aclass]   (없으면 armor_fit_default,  테이블 없으면 1.0)

무기 ATK 기여 = round(weapon.ATK × weaponFit)   // 무기 슬롯에만 적용
방어구 DEF 기여 = round(armor.DEF × armorFit)   // 갑옷 슬롯에만 적용
```

- 반올림은 Go `math.Round` (0.5는 0에서 먼 쪽).
- 머리/등/신발/장신구의 ATK·DEF는 적합도 배율 없이 그대로 더합니다.
- 무기/방어구 슬롯이 비어 있거나 `wclass/aclass`가 없으면 배율 1.0.

### 5.2 PlayerATK / PlayerDEF

```
기본 공격력 = STR (mage: INT, archer: (AGI+STR)/2)
PlayerATK   = 기본 공격력 + Σ 장착 ATK(무기 슬롯은 weaponFit 반영) + TempATK
              (배고픔 0 이하이면 -3, 최소 1)

PlayerDEF   = VIT/2 + Σ 장착 DEF(갑옷 슬롯은 armorFit 반영) + TempDefBuff
```

### 5.3 스킬 효과 배율 (무기 + 방어구 부적합 페널티)

튜닝 상수 (`internal/game/weapon_class.go`):

| 상수 | 값 | 의미 |
|---|---:|---|
| `SkillWeaponFitFloor` | 0.5 | 무기 적합도 0일 때 남는 스킬 효과 비율 |
| `SkillArmorFitFloor` | 0.75 | 방어구 적합도 0일 때 남는 스킬 효과 비율 (완만한 페널티) |

```
clamp01(x) = min(1, max(0, x))

weaponEffect(weaponFit) = 0.5  + 0.5  × clamp01(weaponFit)   // skillWeaponFitFloor + (1-floor)×fit
armorEffect(armorFit)   = 0.75 + 0.25 × clamp01(armorFit)    // skillArmorFitFloor  + (1-floor)×fit

effectMult = weaponEffect(weaponFit) × armorEffect(armorFit)
```

- 완벽한 장비(둘 다 1.0)면 `effectMult = 1.0`. 무기/방어구 미착용 시에도 각각 1.0으로 계산됩니다.
- 예: 기사가 `oak_bow`(fit 0.4) → `weaponEffect = 0.7`, `plate` 대신 `cloth_robe`(fit 0.5) → `armorEffect = 0.875`, 합계 `0.6125`.
- 예: 마법사가 `iron_sword`(fit 0.5) → `weaponEffect = 0.75`, `cloth_robe`(fit 1.0) → `armorEffect = 1.0`, 합계 `0.75`.

스킬 피해/방어 버프:

```
raw     = round(PlayerATK × skill.Multiplier × effectMult)
def     = skill.IgnoreDef ? 0 : monster.DEF
damage  = max(2, raw - def)

DefBoost(적용) = round(skill.DefBoost × effectMult)   // knight shield_bash: 5 × effectMult
```

- 기본 공격(1번)에는 `effectMult`를 추가로 곱하지 않습니다(무기 ATK의 weaponFit만 반영).
- `effectMult < 1.0`이면 스킬 사용 후 `msg.misfit_skill` 로그가 추가됩니다.

---

## 6. 마법 게이트

- `Skill.Magic == true`인 스킬(현재 마법사 `fireball`)은 **장착 무기의 `magic` 플래그가 true일 때만** 사용 가능합니다.
- 즉 `apprentice_staff` / `arcane_staff` 장착 시에만 발동하며, 검·단검·활·맨손 등 비마법 무기에서는 **하드 차단**됩니다.
- 차단 시 동작 (`CombatSkill()`이 `false` 반환):
  - 기력 소모 없음
  - 적 피해 없음
  - `TempDefBuff` 미적용 / 적 턴 진행 없음
  - 공격 모션(`MotionAttack`)·스킬 사운드·슬래시/화염 FX·피해 숫자 표시 없음
  - 로그에만 `msg.no_magic_weapon` 메시지 출력
- 마법 스킬이라도 지팡이 적합도에 따라 5.3의 `effectMult`가 적용됩니다(현재 마법사 지팡이 fit 1.0 → 페널티 없음).

## 7. 전투 FX 규칙 (`internal/game/weapon_class.go`, `internal/gfx/app.go`)

일반 공격·스킬 FX는 **직업이 아니라 장착 무기의 분류/마법 플래그**로 결정됩니다.

| 장착 무기 | 조건 | FX Kind | 설명 |
|---|---|---|---|
| `apprentice_staff` / `arcane_staff` | `wclass=staff && magic=true` | `fireball` | 마법 화염 투사체 |
| `sword` 계열 | — | `sword` | 검 베기 궤적 |
| `dagger` 계열 | — | `dagger` | 단검 X자 베기 |
| `bow` 계열 | — | `arrow` | 화살 투사체 |
| 비마법 `staff` | `magic=false` | `slash` | 일반 물리 참격 |
| 맨손(무기 없음) | — | `slash` | 일반 물리 참격 |

- 따라서 마법사가 검/단검/활/맨손을 들면 일반 공격에서도 **물리 FX만** 나오고, 지팡이를 들 때만 `fireball`이 나옵니다.
- 차단된 스킬(`CombatSkill() == false`)은 모션·사운드·FX를 전혀 재생하지 않습니다. 사유는 로그로만 표시합니다.
- 스킬 차단 사유에는 마법 무기 미장착뿐 아니라 기력 부족도 포함되며, 두 경우 모두 동일하게 연출을 생략합니다.

## 8. UI / 로그 피드백

- 인벤토리/장비 화면 툴팁:
  - 무기: `직업 적성 N%` + 마법 무기면 `[마법 가능]` / `[MAGIC]`
  - 방어구: `천/가벼움/중갑 방어구  직업 적성 N%` (영문 `Cloth/Light/Heavy armor  class fit N%`)
- 장착 시 부적합 경고(적합도 < 100%일 때만):
  - `msg.misfit_equip` — `%s은(는) 직업에 맞지 않는 무기입니다 - 무기 공격력 %d%%로 감소.`
  - `msg.misfit_armor` — `%s은(는) 직업에 맞지 않는 방어구입니다 - 방어력 %d%%로 감소.`
- 스킬 페널티 로그:
  - `msg.misfit_skill` — `%s: 장비 부적합으로 스킬 효과가 %d%%로 감소했습니다.`
- 마법 차단 로그:
  - `msg.no_magic_weapon` — `마법 무기가 없어 스킬이 실패했습니다. (지팡이/완드 필요)`
- 영문 로케일(`internal/i18n/locales/en.yaml`)에도 동일 키가 있습니다.

## 9. 검증

- 스키마: 모든 `type: weapon`에 유효한 `wclass`, 모든 `type: armor`에 유효한 `aclass`, 모든 직업에 `weapon_fit`/`armor_fit` 테이블 존재.
- 테스트: `internal/game/weapon_class_test.go` (분류 검증, 적합/부적합 무기·방어구 ATK/DEF/스킬 피해/DefBoost, 마법 스킬 차단·성공, FX 선택, 결과 상태), `internal/gfx/qa_test.go` (FX 선택).
- 회귀: `go test -count=1 ./...`, `go vet ./...`, `go build ./...`, `go run ./cmd/verify-assets`.
