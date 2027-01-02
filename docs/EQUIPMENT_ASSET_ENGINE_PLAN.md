# Consolord 아이템·장비 에셋 제작 엔진 개선안

**브랜치**: `silverogic/equip-engine-plan` (분기 기준 `9ceaf95`)
**기준 베이스**: `main 8d33c02` + snapshot `7a8d8b7` + `hair-beard-v2 506bf83` + `eye-round 9ceaf95`
**문서 상태**: 기획안. 이 문서의 **[제안]** 항목은 아직 구현되지 않았고, **[현재 코드]** 항목만 실제 코드에서 확인한 내용이다.
**관련 문서**: `docs/STANDARDIZATION.md`, `docs/REFACTORING_WORKPLAN.md` (WP-9 하이브리드 장비 엔진), `docs/character-redesign-ko.md`, 분기 `silverogic/npc-plan`의 `docs/NPC_BODY_ENGINE_PLAN.md` (이 워크트리에는 없음)

> 표기 규칙
> - **[현재 코드]**: 이 워크트리의 실제 코드/데이터에서 확인된 동작·수치.
> - **[제안]**: 이 문서에서 새로 설계하거나 바꾸자고 제안하는 내용.
> - **[미구현/갭]**: 현재 코드에 없거나 서로 어긋나 있는 부분.
> - 코드 인용은 `경로:줄` 형식이며, 수치는 별도 표기가 없으면 이 워크트리에서 `BaseCharacterSpec()`·`MotionIdle` 기준으로 직접 측정한 값이다.

---

## 0. 한 장 요약 (Executive Summary)

### 0.1 현재 상태 한 줄 진단 [현재 코드]

아이템·장비 시각화는 이미 **"몸에 붙는 6슬롯 YAML 레시피 + CPU 스켈레톤 드로잉"** 골격을 갖췄다(`internal/data/recipes.go:16-28`, `internal/gfx/gear_generator.go:367-575`). 그러나 실제로 그려지는 것은 **실루엣 파라미터 8개 + 3단 색 램프**뿐이고, 재질·문양·주름·장식·마모·방향별 뒷면 디자인이 없다. 레시피 23개 전수 측정 결과 한 레이어가 쓰는 색은 **최소 1색(`pack` 정면)에서 최대 10색**이며, 하의 4색·장갑 5색·신발 5색·망토 3~5색이다. 상의/로브는 정면과 후면의 **불투명 픽셀 수가 완전히 동일**하고(예: `knight_plate` 2,584=2,584) 픽셀 차이도 10~22%뿐이다. 72/240/400px 중 240/400px 뷰는 128×160을 비정수 배율(2.5×, 0.6×)로 재샘플링할 뿐 더 높은 해상도의 원본을 그리지 않는다(`preview_cpu.go:134-136`). 자동화는 `-generate-gear` 베이크까지만 있고, **검증·카탈로그·결정론 골든·CI 게이트·아이템/ NPC 연동**은 끊겨 있다.

### 0.2 세 가지 목표와 달성 기준 [제안]

| 목표 | 한 문장 정의 | 측정 가능한 완료 기준 (요약) |
|---|---|---|
| **정교한 에셋** | 72px에서 실루엣이 읽히고, 240/400px에서 재질·주름·장식이 층으로 보인다 | 재질별 패턴 존재, 천 3~5톤+주름 2줄기+AO, 금속 4톤+스페큘러, 방향별 뒷면 디자인, 4체형 핏 불변식, QA fail 0 |
| **자동화** | 명령 한 번으로 전 레시피×체형×방향 생성→검증→시트/카탈로그→게이트까지 끝난다 | `go run ./cmd/generate-gear -all` 1회, 2회 실행 바이트 동일(SHA-256), QA fail 시 exit≠0, CI에서 동일 명령 실행 |
| **게임에 어울림** | 색이 레시피마다 임의 hex가 아니라 세계/UI 공용 팔레트 토큰에서 나온다 | 새 레시피에 raw hex 0건(토큰 참조), 팔레트 일관성 테스트 통과, 도시/세력 팔레트 변형은 토큰 교체로만 생성 |

### 0.3 제안 핵심 6가지 [제안]

1. **GearRecipe v2 스키마**: 기존 23개 YAML을 그대로 읽으면서 `material / weave / pattern / folds / wear / trims / palette token / variants`를 추가한다. 기존 `primary_ramp/trim_ramp/accent_ramp`는 명시 오버라이드로 유지한다.
2. **레이어드 제너레이터**: 실루엣 마스크 → 주름·AO → 재질 텍스처 → 트림/문양/멜빵/자수/리벳 → 하이라이트·외곽선 → 내보내기. 기존 `portrait` + `solveBodyForSpec` CPU 경로를 확장해 별도 렌더러를 만들지 않는다.
3. **공용 팔레트/머티리얼 라이브러리**: `internal/ui`에 cloth/leather/iron/steel/brass/chain/ivory 토큰 램프를 추가하고, 세계 팔레트(석회석·참나무·철·황동·잉크 `#231B17`·도시 루프 램프)와 연결한다.
4. **원커맨드 파이프라인**: 새 `cmd/generate-gear`가 YAML 로드→전 매트릭스 렌더→QA→컨택트 시트/카탈로그(JSON/MD)→`previewproof`/`verify-assets` 연결까지 담당한다. 기존 `cmd/generate-assets -generate-gear`는 호환 유지.
5. **변형 자동 생성**: tier(iron→steel→gold), 지역 팔레트(alderbury/eisenberg/bruges/winchester), 마모 상태를 **토큰 교체**로 파생하되 조합 폭발을 상한·화이트리스트로 막는다.
6. **레거시 PNG·아이템·NPC 계약 정리**: 레시피/PNG 우선순위, 누락 하의·신발 자동 파생, `avatar_part` 불일치(망토·신발·사슬갑옷) 수정, 하드코딩 class switch 제거. NPC P0 요구(`tavern_overalls`, `bishop_robe`, `guard_uniform`, `smith_apron_bottom` 등)를 원샷 PNG 없이 흡수한다.

### 0.4 우선순위 한 장 로드맵 [제안]

| 단계 | 기간(인일) | 핵심 산출물 | 왜 먼저인가 |
|---|---|---|---|
| **P0** | 2~3 | 통합 계약 버그 수정 + GearRecipe v2 스키마/토큰 라이브러리 + `cmd/generate-gear -check` 골격 + 현재 수치 기준선 | 데이터 계약이 흔들리면 뒤 단계 전부 재작업. 지금도 NPC/아이템에서 옷이 사라지는 결함이 있음 |
| **P1** | 4~6 | 레이어드 제너레이터 v1(재질 4종·주름/AO·뒷면·4체형) + NPC P0 레시피(`tavern_overalls`, `bishop_robe`, `guard_uniform`) + `previewproof` gear/NPC 프리셋 | 품질 목표의 대부분이 여기서 달성됨. NPC 기획 P0과 직접 연결 |
| **P2** | 4~6 | 변형 매트릭스(tier/지역/마모) + 카탈로그/시트 + CI 게이트 + 레거시 PNG 정리 + 아이콘 프로토타입 | 자동화·게임 적합성 목표 완성, 유지비 절감 |
| **P3** | 5+ | 고해상도 디테일 전략(또는 논리 그리드 확정), 고유 실루엣 절차화(mitre/open helm/shield), 성능·캐시, 대량 NPC 의상 | 선택과 집중. P1/P2 결과를 보고 범위 확정 |

**먼저 할 일**: P0-1(통합 계약 수정) → P0-2(v2 스키마+토큰) → P0-3(파이프라인 골격). P0-2와 P0-3은 스키마 확정 후 병렬 가능하다.

**하지 말 것(권장하지 않음)**: ① 레시피마다 일회용 PNG를 다시 찍는 방식, ② 6슬롯 밖의 두 번째 렌더러/GPU 셰이더 신설, ③ YAML에 hex를 더 늘리는 것, ④ 23개 레시피를 한 번에 고해상도로 다시 그리기(먼저 스키마·파이프라인·재질 4종).

---

## 1. 현재 파이프라인 진단 (as-is)

### 1.1 데이터 흐름 [현재 코드]

```text
[데이터]
 internal/data/equipment_recipes.yaml (레시피 23개)     internal/data/items.yaml (아이템 43개 중 장비 23개)
 internal/data/classes.yaml, npcs.yaml                  internal/data/world.yaml (gear_stock)
            │                                                    │
            ▼                                                    ▼
 LoadGearRecipes()  recipes.go:43-56                 LoadCatalog()  loader.go:219-274
   └─ GearRecipe{ID, Slot, Thickness, Collar,         └─ AvatarSpec  loader.go:171-189
      Sleeve, Hem, Belt, Pauldrons, 3 ramps}             └─ Appearance()  appearance.go:4-59
            │                                                    │
            │                                     game/inventory.go:173-209
            │                                     SyncAvatarFromEquipment(): avatar_part로
            │                                     Head/Outfit/Weapon/Back만 반영 (Boots 없음)
            │                                                    │
            ├──────────────┬─────────────────────────────────────┘
            ▼              ▼
 resolveEquippedRecipes(avatar)  gear_generator.go:414-455
   ├─ ResolveLoadoutFromAvatarSpec  wearable.go:104-138  (Outfit→slot, Top이면 <outfit>_bottom 자동 장착)
   ├─ cape/top/bottom/full_body lookup
   └─ Outfit switch(knight_plate/archer_tunic/merchant_coat/mage_robe|scholar_robe)로 gloves/shoes 하드코딩
            │
            ▼
 RenderEquippedBodyCPU(avatar, pose, charSpec, hideHead)  gear_generator.go:460-575
   ├─ solveBodyForSpec()  body_pose.go:105 (관절 스켈레톤, 4체형 비례)
   ├─ drawGearCape / drawGearBottom / drawGearShoes / drawGearGloves / drawGearSleeve / drawGearTorso  gear_generator.go:23-363
   ├─ drawRoundedLimb / drawOrganicTorso  body_pose.go:458-586
   ├─ dropOrphans()  body_pose.go:742
   └─ paintOuterBlack()  body_pose.go:712  ← 순수 #000000 외곽선
            │
            ▼
 composePaperDollCPU(spec, pose)  preview_cpu.go:140-372
   ├─ [hybrid] len(resolveEquippedRecipes(spec))>0 → RenderEquippedBodyCPU + (DirUp만) legacy weapon
   │           ※ 레거시 Back PNG는 이 분기에서 그리지 않음 (preview_cpu.go:272-277 vs 283)
   ├─ [legacy] 레시피 없음 → 레거시 outfit/back PNG + tailorOutfitImageCPU  preview_cpu.go:278-300
   ├─ 얼굴/수염 절차 생성  preview_cpu.go:302-330  (hair_beard_generator.go)
   ├─ 머리카락/모자 (PNG + 절차 hair)  preview_cpu.go:332-358
   └─ 무기 PNG + grip PNG  preview_cpu.go:360-369
            │
            ▼
 RenderAvatarCPU(spec, pose, scale)  preview_cpu.go:84-138
   ├─ scale=2 → 128×160
   └─ scale>2 → scaleNRGBANearest(out, 64*scale, 80*scale)  preview_cpu.go:134-136
                 (scale=5 → 320×400, 즉 128×160의 2.5× 비정수 확대)
            │
            ├─ 게임: PaperDollComposer.ComposePose → RenderAvatarCPU(scale=2) → hyb 캐시  paperdoll.go:180-215
            │        탐험 targetH=72 (app.go:1152,1203), 인벤토리 168 (inventory_ui.go:169),
            │        전투 240 (app.go:1887, half-step 허용), 생성 400 (app.go:869, 정수배 2.0)
            └─ 증명/QA: cmd/previewproof  main.go:113-131, qa.go:24-28
                        72px(58×72)/240px(192×240)/400px(320×400) 3단계 + QA 리포트
            │
            └─ 빌드타임(게임 런타임과 분리): cmd/generate-assets -generate-gear
                   → BakeAllGearAssets(outDir, bodyType)  gear_generator.go:578-621
                   → 23레시피 × 3방향(side/down/up) × 4체형 = 276 PNG (작업계획서 WP-9와 일치)
                   ※ 출력 PNG는 assetsFS에 임베드되지 않음 (assets.go:15-16은 paperdoll만 embed)
```

**데이터→렌더 사이의 핵심 단절 3가지**

1. **게임 런타임은 베이크 PNG를 읽지 않는다.** `assets.go:15-16`의 embed 패턴은 `assets/sprites/paperdoll/*/*.png`만 포함하고, `BakeAllGearAssets` 결과물(`outDir/<slot>/<id>.png`)은 `-generate-gear`로 임의 폴더에 쓰는 산출물일 뿐 로더가 없다. 즉 베이크는 증명/외부 검수용이고, 실제 합성은 매 프레임 캐시 키로 CPU 재렌더(`RenderAvatarCPU`)를 쓴다.
2. **아이템→시각 반영이 4종류(Head/Armor/Weapon/Back)뿐이다.** `SyncAvatarFromEquipment`(`internal/game/inventory.go:173-209`)은 `HeadID/ArmorID/WeaponID/BackID`만 `AvatarSpec`에 반영한다. `BootsID`·`AccessoryID`·장갑은 반영 경로가 없고, `items.yaml`의 두 신발 아이템(`leather_boots_gear`, `steel_greaves_gear`, `items.yaml:377-393`)에는 `avatar_part` 자체가 없다.
3. **NPC/아이템 레시피는 실제로는 class 하드코딩에 의존한다.** `resolveEquippedRecipes`(`gear_generator.go:440-453`)의 `switch avatar.Outfit`이 gloves/shoes를 정한다. `miller_tunic`·`smith_apron`·`captain_coat`은 이 switch에 없고, `ResolveLoadoutFromAvatarSpec`(`wearable.go:114`)이 기대하는 `miller_tunic_bottom`/`smith_apron_bottom` 레시피도 없다.

### 1.2 현재 YAML 레시피 전수표 (23개) [현재 코드]

`internal/data/equipment_recipes.yaml:1-199`, `GearRecipe` 필드는 `internal/data/recipes.go:16-28`.
슬롯 분포: top 5 / bottom 3 / gloves 4 / shoes 4 / cape 4 / full_body 3 = **23개**.
측정값은 `BaseCharacterSpec()` + `MotionIdle`에서 레이어 단독 렌더 시 **불투명 픽셀에 등장하는 고유 색 수**다(외곽선 색 `ui.ColSpriteInk` 포함).

| # | 레시피 ID | 슬롯 | 실루엣 파라미터 | 색 구성 (ramp 수) | 측정 톤 수 (down/right/up) | 커버리지·갭 |
|---|---|---|---|---|---|---|
| 1 | `knight_plate` | top | thickness 1.4, high, full, tunic, belt, pauldrons | primary+trim+accent (9+ink) | 10 / 7 / 7 | 판금 재질감·리벳·문장 없음. 후면은 앞면의 accent 제거판 |
| 2 | `knight_plate_bottom` | bottom | thickness 1.2, waist | primary+trim (6+ink) | 4 / 4 / 4 | `trim_ramp`이 렌더에 전혀 쓰이지 않음(4색) |
| 3 | `knight_gauntlets` | gloves | thickness 1.0 | primary+trim | 5 / 5 / 5 | 손가락·관절·리벳 없음. 단일 원통+커프선 |
| 4 | `knight_boots` | shoes | thickness 1.1 | primary+trim | 5 / 5 / 5 | 커프선+밑창선 1px씩이 전부 |
| 5 | `crimson_cloak` | cape | thickness 1.0, coat | primary+trim | 5 / 3 / 5 | sine 주름만 존재. 문장/안감/걸쇠 없음 |
| 6 | `archer_tunic` | top | 1.1, vneck, three_quarter, tunic, belt | primary+trim+accent | 10 / 6 / 6 | 가죽 재질·끈/버클·화살통 없음 |
| 7 | `archer_tunic_bottom` | bottom | 1.0, waist | primary+trim | 4 / 4 / 4 | trim 미사용 |
| 8 | `archer_gloves` | gloves | 0.9 | primary+trim | 5 / 5 / 5 | — |
| 9 | `archer_boots` | shoes | 1.0 | primary+trim | 5 / 5 / 5 | — |
| 10 | `green_cloak` | cape | 1.0, tunic | primary+trim | 5 / 3 / 5 | — |
| 11 | `merchant_coat` | top | 1.2, round, full, coat, belt | primary+trim+accent | 10 / 6 / 6 | 코트 앞자락 분리 1px뿐, 단추/포켓 없음 |
| 12 | `merchant_coat_bottom` | bottom | 1.0, waist | primary+trim | 4 / 4 / 4 | — |
| 13 | `merchant_gloves` | gloves | 0.9 | primary+trim | 5 / 5 / 5 | — |
| 14 | `merchant_boots` | shoes | 1.0 | primary+trim | 5 / 5 / 5 | — |
| 15 | `pack` | cape | 1.2, waist | primary+trim | **1** / 3 / 4 | `drawGearCape`에서 `r.ID == "pack"` 하드코딩(`gear_generator.go:31`). 정면은 끈 2줄뿐 |
| 16 | `mage_robe` | full_body | 1.2, high, full, robe, belt | primary+trim+accent | 10 / 7 / 7 | 자수·소매단 장식·후드 없음 |
| 17 | `mage_gloves` | gloves | 0.8 | primary+trim | 5 / 5 / 5 | — |
| 18 | `mage_boots` | shoes | 0.9 | primary+trim | 5 / 5 / 5 | — |
| 19 | `blue_cloak` | cape | 1.0, robe | primary+trim | 5 / 3 / 5 | — |
| 20 | `scholar_robe` | full_body | 1.2, round, full, robe, belt | primary+trim | 7 / 6 / 6 | `accent_ramp` 없음. 학자 로브의 줄무늬·서책 장식 없음 |
| 21 | `miller_tunic` | top | 1.1, round, three_quarter, tunic, belt | primary+trim | 7 / 6 / 6 | **`miller_tunic_bottom` 없음**, gloves/shoes 매핑 없음 |
| 22 | `smith_apron` | top | 1.3, round, short, coat, belt | primary+trim | 7 / 6 / 6 | **`smith_apron_bottom` 없음**, 앞치마(apron) 전용 형상 없음(일반 top) |
| 23 | `captain_coat` | full_body | 1.3, high, full, coat, belt, pauldrons | primary+trim | 7 / 7 / 7 | gloves/shoes 매핑 없음. 레거시 PNG `outfit/captain_coat*.png`와 중복 |

**색/토큰 중복 [현재 코드]**
- 금색 trim 램프 `[0x8A5C24, 0xD4A042, 0xFFE38A]`가 YAML에 **16회** 하드코딩.
- 가죽 trim 램프 `[0x512D29, 0x8E5132, 0xC9824D]`가 **4회** 하드코딩(그리고 `ui.RampLeatherBoot`과 동일 값, `palette.go:238`).
- 23개 레시피의 ramp hex는 `ui.MasterPaletteEntries()`(`palette.go:357-449`)에 등록되지 않았고 `palette_consistency_test.go`의 검사 대상도 아니다.
- `recipeRamp`(`gear_generator.go:15-20`)은 램프가 전부 0이면 `ui.RampLeatherBoot`로 폴백하고, 그 외에는 `ui.NewCharacterRamp`로 outline=`ColSpriteInk`을 붙인다. 램프 간 대비/명도 순서 검증은 없다.

**레거시 PNG와의 중복·누락 [현재 코드]**
- `internal/gfx/assets/sprites/paperdoll/` 아래 실제 디렉터리는 `back(6)`, `body(14)`, `face(7)`, `head(20)`, `outfit(24)`, `weapon(11)`뿐이다. **`top/`, `bottom/`, `full_body/`, `gloves/`, `shoes/`, `cape/` PNG 디렉터리는 존재하지 않는다**(6슬롯은 순수 절차 생성).
- `outfit/` 24개 = 8개 outfit × 3방향(`id`, `_down`, `_up`): `archer_tunic`, `captain_coat`, `knight_plate`, `mage_robe`, `merchant_coat`, `miller_tunic`, `scholar_robe`, `smith_apron`. 이 8개 모두 대응 레시피가 YAML에 있어서, 레시피가 하나라도 잡히는 순간(`preview_cpu.go:272`) 레거시 outfit PNG는 **사용되지 않는다**.
- `back/` 6개: `knight_cape`, `merchant_pack`, `traveler_pack`(+`_up`). 레시피의 back ID는 `crimson_cloak`, `green_cloak`, `blue_cloak`, `pack`으로 **ID 체계가 다르다**.
- `weapon/` 11개: `archer_bow`, `forge_hammer`, `grip`, `grip_leather`, `grip_steel`, `knight_sword`, `mage_staff`, `merchant_dagger`, `spyglass`, `tome`, `wheat_sack`. `npcs.yaml:16`과 `cmd/previewproof/main.go:362`이 참조하는 **`walking_cane`은 PNG가 없다**(조용히 누락).
- NPC 기획(`NPC_BODY_ENGINE_PLAN.md`, 분기 `silverogic/npc-plan`)이 요구하는 **`tavern_overalls`(베이스 bib+straps), `bishop_robe`(흰색+금장), `bishop_mitre`, `guard_uniform`, `smith_apron_bottom`, `miller_tunic_bottom`, `priest_robe`, `commoner_boots`, `crosier`, `tankard`, open helm/kettle hat, `chapel_pulpit`** 등은 이 워크트리 코드·YAML·PNG·문자열 어디에도 없다(`git grep walking_cane|bishop|overalls|guard_uniform|mitre`는 위 두 참조만 반환).

### 1.3 제너레이터가 실제로 그리는 것 [현재 코드 + 측정]

#### 1.3.1 레이어별 드로잉 내용

| 레이어 | 함수 | 실제 사용하는 입력 | 그리는 것 | 없는 것 |
|---|---|---|---|---|
| 상의/한벌옷 몸통 | `drawGearTorso` `gear_generator.go:215-363` | Thickness, Hem, Collar(vneck만), Belt, Slot(full_body), Primary/Trim/Accent ramp | 목→겨드랑이→허리→밑단 테이퍼 스캔라인, 3톤 방향광(`lit := -u*0.65 + (0.28 - t*0.35)`), 칼라띠, 벨트띠+버클 1px, 밑단 띠, 1px 가장자리 어두운 선, 정면 한정 accent 세로 패널·v넥·코트 가운데 1px 트임 | 재질, 주름, 접힘 음영, 리벳, 단추, 자수, 스티치, 스커트 안감, 뒤판 디자인, 어깨선 하이라이트 |
| 소매 | `drawGearSleeve` `gear_generator.go:159-197` | Sleeve(full/three_quarter/short/none), Pauldrons, Thickness, ramp | `drawRoundedLimb` 1~2회 + 커프 1px 띠, pauldron은 원 3개 + 띠 1px | 팔꿈치 주름, 소매 옆선, 어깨 견장 이음선, 자수 |
| 장갑 | `drawGearGloves` `gear_generator.go:200-211` | Thickness, ramp | 손목→손 방향 `drawRoundedLimb` 1회 + 커프 띠 1px | 손가락 구분, 관절, 가죽 스티치, 철갑 판 조각 |
| 하의 | `drawGearBottom` `gear_generator.go:128-136` | Thickness, Primary ramp만 | 대퇴/정강이에 `drawRoundedLimb` 2회(앞뒤 구분 없음) | `TrimRamp` 미사용, 벨트, 무릎 보호대, 바지 주름, 밑단 |
| 신발 | `drawGearShoes` `gear_generator.go:139-155` | Thickness, ramp, side(발끝 방향만) | 발목→발 `drawRoundedLimb` 2회 + 커프 띠 + 밑창 1px | 끈, 버클, 못, 재질, 발등 곡선 |
| 망토/가방 | `drawGearCape` `gear_generator.go:23-125` | Hem(drop), ID=="pack" 특례, ramp | 높이별 폭 변화, `sin` 세로 주름 2.5주기, 상단/하단 트림 | 문장, 안감, 클라스프, 흘러내림 비대칭, 바람 방향, pack의 가죽 플랩/끈/버클 |

- **측정 결과 [현재 코드]**: 레이어 단독 렌더의 고유 색 수는 상의/로브 최대 10색(=primary 3 + trim 3 + accent 3 + outline 1), 하의 4색(primary 3 + outline), 장갑 5색, 신발 5색, 망토 3~5색, `pack` 정면 1색이다. 즉 "재질"에 해당하는 추가 색·패턴·디더가 전혀 없다.
- **2×2 논리 픽셀**: `portrait.SetNRGBA`(`body_pose.go:34-40`)가 논리 좌표 1칸을 `scale×scale`(=2×2) 실제 픽셀로 찍는다. 128×160 캔버스의 실제 아트 해상도는 64×80이며, 모든 장비·바디·머리카락이 2×2 블록 단위다(`gear_generator.go:372`, `body_pose.go:23-40`). 헤어/수염도 같은 2×2 논리 블록을 쓴다(`hair_beard_generator.go:59-76`).

#### 1.3.2 방향 인식 (4방향) [현재 코드 + 측정]

- `FacingDir`은 `DirRight(0) / DirLeft / DirDown / DirUp`이고 좌향은 우향 미러다(`wearable.go:186-207`, `preview_cpu.go:109-113`). `RenderGearLayerCPU`는 `pose.Facing`을 받지만 실제 분기는 극히 일부다.
- 몸통만 측면 프로파일이 있다(`sideFrontKnots`/`sideBackKnots`, `gear_generator.go:265-278`, `286-288`). 하의·장갑·소매는 `side` 여부로 관절 좌표만 달라지고 형상 분기가 없다. 신발은 `side`일 때 발끝 2px만 진행 방향으로 꺾는다(`145-148`).
- **정면 vs 후면**: `drawGearTorso`에서 방향 분기는 v넥(`!side && dir == DirDown`, `307`), accent 패널(`!side && dir == DirDown`, `329`), 벨트 버클(`DirDown`, `346`), 코트 트임(`DirDown`, `311`)뿐이다. 후면(`DirUp`)은 뒷머리/망토 외에는 **앞면과 같은 실루엣·같은 조명**을 쓴다(`drawGearTorso`의 `lit`에는 `DirUp` 보정이 없음; 바디의 `drawOrganicTorso`는 `DirUp`에서 `lit -= 0.10`, `body_pose.go:567-570`).
- **측정 결과**: 상의/로브/하의 레이어는 정면과 후면의 불투명 픽셀 수가 **완전히 같다**(예: `knight_plate` 2,584 / 2,584, `mage_robe` 3,068 / 3,068, `knight_plate_bottom` 1,020 / 1,020). 정면↔후면 픽셀 차이는 `knight_plate` 16.9%, `mage_robe` 18.1%, `knight_plate_bottom` 10.2%, `crimson_cloak` 22.3%로, 내용은 사실상 accent/buckle 제거와 망토 상단 트림 차이다.
- `BakeAllGearAssets`의 방향 목록은 `""`(DirRight), `_down`, `_up` 3종이며 좌향은 미러로 간주한다(`gear_generator.go:584-591`).

#### 1.3.3 체형 인식 (4체형) [현재 코드]

- `RenderGearLayerCPU`는 `CharacterSpec`을 받아 `solveBodyForSpec`(`body_pose.go:105`)과 `TorsoWidthScale`, `LimbRadiusDelta`를 적용한다(`gear_generator.go:367-372`, `215-226`). `BakeAllGearAssets(outDir, bodyType)`와 `cmd/generate-assets -bodytype all`(`cmd/generate-assets/main.go:52-74`)로 4체형(276개) 베이크가 가능하다.
- 그러나 **체형별 핏 불변식 검사가 없다**: 소매 커프가 손목 위에 있는지, 밑단이 엉덩이 아래에 있는지, 신발 밑창이 `Sockets.FootY`에 닿는지, `wrap`/`broad`에서 겨드랑이 경계가 겹치지 않는지 검증하지 않는다. `previewproof`의 기본 프리셋은 체형 매트릭스에 **knight 1개 직업만** 넣는다(`cmd/previewproof/main.go:421-424`; 전체 프리셋에서만 4직업).

#### 1.3.4 소켓 인식 [현재 코드]

- 장비 6슬롯은 `CharacterSpec.Sockets`가 아니라 `solveBodyForSpec`의 관절(neck/hip/knee/ankle/shoulder/elbow/fist)에 직접 붙는다(`gear_generator.go:373-408`, `466-471`). 망토는 `CapeNeckY` 대신 `blend(chest, head, .35)`를 목 기준으로 쓰고(`374`), 신발은 `FootY` 클램프가 없다.
- 소켓은 4실루엣 슬롯(모자/무기/방패)과 레거시 PNG 피팅(`FittingOffsetsFor`, `wearable.go:284-341`)에만 쓰인다. `CanonicalSockets` 값은 `TopY=27, BrowLineY=48, NeckY=72, HipY=116, HandX=82, HandY=112, OffHandX=46, OffHandY=112, FootY=155, CapeNeckY=72`(`character_spec.go:84-95`).
- 결과적으로 "장비는 소켓을 따른다"기보다 "장비는 스켈레톤 관절을 따른다"에 가깝고, `CapeNeckY`/`FootY` 정합을 보장하는 테스트가 없다.

#### 1.3.5 외곽선·알파·정리 규칙의 불일치 [현재 코드]

- `RenderEquippedBodyCPU` 마지막에 `paintOuterBlack(c.NRGBA, c.scale)`(`gear_generator.go:573`)이 **순수 RGB 0,0,0**으로 전체 실루엣 바깥 1논리픽셀을 덧칠한다(`body_pose.go:712-739`). 이는 "Zero Pure Black(#000000)" 규칙(`palette.go:73-76`, `qa_test.go:551-560`)과 정면에서 충돌한다.
- 반면 `BakeAllGearAssets`는 `RenderGearLayerCPU` 결과에서 26 미만 어두운 픽셀만 `ColInk(#231B17)`으로 워밍한다(`gear_generator.go:601-606`). 즉 **실시간 합성 경로와 베이크 출력의 외곽선 색이 서로 다르다**. 또한 베이크 레이어는 `paintOuterBlack`을 호출하지 않으므로 베이크 이미지의 외곽은 `prim[0]=ColSpriteInk(#311F27)`과 ramp shadow가 섞인다.
- `qa_test.go`의 순수 검정 검사 대상(`514-519`)과 프린지 검사 대상(`628-638`)은 **임베드 PNG 디렉터리만** 보며, 절차 생성 장비 레이어(`RenderGearLayerCPU`/`RenderEquippedBodyCPU`/`RenderAvatarCPU` 출력)는 검사하지 않는다. `paperdoll/back`은 두 검사 모두에서 빠져 있고, 프린지 검사는 `paperdoll/weapon`도 제외한다.

### 1.4 컴포지션·우선순위 진단 [현재 코드]

#### 1.4.1 레시피 vs 레거시 PNG 우선순위

`composePaperDollCPU`(`preview_cpu.go:140-372`)는 `len(resolveEquippedRecipes(spec)) > 0`이면 **hybrid 분기**(`272-277`)를 타고, 아니면 **legacy 분기**(`278-300`)를 탄다.

| 구성 요소 | hybrid 분기(레시피 1개 이상 매칭) | legacy 분기(레시피 없음) | 문제 |
|---|---|---|---|
| outfit 6슬롯 | `RenderEquippedBodyCPU`가 절차 렌더 | 레거시 `outfit/*.png` + `tailorOutfitImageCPU` | 8개 outfit PNG는 레시피와 중복이고 hybrid에서 안 쓰임 |
| Back/Cape | 레시피 `SlotCape`만 렌더 | 레거시 `back/*.png` 피팅 블릿(`283`) | **hybrid에서 레거시 back PNG가 완전히 누락**(`361`도 `==0`일 때만) |
| Hat/Weapon | 기존 소켓·피팅 그대로 | 동일 | 정상 |
| 얼굴/수염/머리 | 절차 레이어 | 절차 레이어 | 정상(별도 엔진) |

**구체적 결함 [현재 코드]**:
- `items.yaml`의 망토/가방 아이템 `avatar_part`은 `knight_cape`(`345-354`), `traveler_pack`(`356-364`), `merchant_pack`(`366-374`)인데, 레시피 ID는 `crimson_cloak`, `green_cloak`, `blue_cloak`, `pack`이다. 플레이어가 `plate_armor`(→`Outfit=knight_plate`, 레시피 존재)와 `knight_cape_gear`(→`Back=knight_cape`, 레시피 없음)를 같이 입으면 hybrid 분기가 되어 **망토가 렌더되지 않는다**. `traveler_pack`/`merchant_pack`도 마찬가지다.
- `chainmail` 아이템의 `avatar_part`은 `merchant_coat`(`items.yaml:278`)이라 사슬갑옷을 입으면 **붉은 상인 코트 레시피**가 그려진다. `leather_vest`→`archer_tunic`(`268`), `cloth_robe`→`mage_robe`(`258`)도 외형이 아이템과 어긋난다.
- `SyncAvatarFromEquipment`은 신발·장갑·악세서리를 반영하지 않는다(`inventory.go:173-209`). `steel_greaves_gear`(DEF+4)를 신어도 외형 변화가 0이다.
- `resolveEquippedRecipes`의 gloves/shoes는 `Outfit` 문자열 switch(`gear_generator.go:440-453`)로만 정해진다. `miller_tunic`·`smith_apron`·`captain_coat`은 매칭이 없어 장갑/신발이 비고, 하의는 `<outfit>_bottom` 레시피가 없어(`miller_tunic_bottom`, `smith_apron_bottom`) 맨다리/기본 반바지로 렌더된다.
- `LookupOutfitSlot`(`wearable.go:79-88`)과 `LookupOutfitWearable`(`wearable.go:369-378`)은 full_body/robe outfit ID 3개(`mage_robe`, `scholar_robe`, `captain_coat`)를 하드코딩한다. 새 로브/코트를 추가하려면 **YAML + `LookupOutfitSlot` + `LookupOutfitWearable` + `resolveEquippedRecipes` switch + (필요시) `items.yaml`** 5곳을 동시에 고쳐야 한다. NPC 기획의 `bishop_robe`가 이 함정에 그대로 걸린다.
- `LookupWeaponSlot`(`wearable.go:91-100`)은 `archer_bow`, `mage_staff`만 양손으로 본다. `knight_sword`/`merchant_dagger` 등은 한손.

#### 1.4.2 72/240/400px 렌더 경로 [현재 코드]

- `cmd/previewproof`는 3단계를 `explore_72`(58×72, scale 2 소스), `card_inv_240`(192×240, scale 5 소스), `creation_400`(320×400, scale 5 소스)로 정의한다(`cmd/previewproof/qa.go:24-28`, `README.md:5-11`).
- `RenderAvatarCPU(spec, pose, 5)`는 128×160을 그린 뒤 `scaleNRGBANearest(out, 320, 400)`으로 **2.5× 비정수 확대**한다(`preview_cpu.go:134-136`, `501-515`). 2.5×는 픽셀 폭이 2px/3px로 번갈아 나와 240/400px "고해상도"라고 부르기 어렵다. 이후 `previewproof`가 320×400 → 192×240으로 0.6× `scaleNearest` 재샘플링한다(`cmd/previewproof/main.go:124-131`, `sheet.go:30-46`).
- 게임 내 실제 배율은 `render_policy.go`의 정수/반정수 규칙을 따른다: 탐험 `targetH=72`(`app.go:1152,1203`), 인벤토리 168→`snapIntegerUpscale`=1.0(`inventory_ui.go:169`, `render_policy_test.go:70-75`), 전투 240→1.5 half-step(`app.go:1887`), 생성 400→2.0(`app.go:869`). 즉 **72/240/400은 "표시 박스 크기"이고, 원본 해상도는 128×160(실제 아트 64×80) 하나뿐**이다.
- `cmd/previewproof`의 현재 케이스(`buildCases`, `main.go:297-466`)는 class 5 + edge 4 + motion 2 + dir4 4·8 + body 8·20 + hair 8로, **GearRecipe 23개나 NPC outfit을 직접 순회하지 않는다**. `outfit` 필드(`qa.go:89`)는 결과에 기록만 된다.

### 1.5 테스트·툴링 진단 [현재 코드]

| 도구/테스트 | 현재 하는 일 | 비어 있는 것 |
|---|---|---|
| `gear_generator_test.go:10-38` | 레시피 ≥18개, 6슬롯 존재, `mage_robe`가 full_body인지 | 레시피 스키마 검증, 슬롯별 최소 커버리지, ID 중복, ramp 유효성 |
| `gear_generator_test.go:40-83` | 대표 6개 레시피 × 3방향 128×160·비어있지 않음, 4직업 × 4체형 `RenderAvatarCPU` 128×160 | 결정론(2회 동일), 방향 차이, 체형 차이, QA(팔레트/프린지/소켓/핏), NPC outfit |
| `qa_test.go:514-564` | 임베드 스프라이트 dirs에서 반투명/순수 검정 0 | 절차 레이어 출력, `paperdoll/back`, 베이크 PNG |
| `qa_test.go:566-590` | paperdoll 파츠 임베드 목록 | `back/` 목록, 새 NPC 파츠, 레시피↔PNG 정합 |
| `qa_test.go:628-692` | 외곽 흰/회색 프린지 0 | 절차 레이어, `back`, `weapon` |
| `qa_test.go:694-746` | 10슬롯·상호배타·Z순서·웨어러블 규칙·4방향 | 레시피 기반 outfit의 slot/robe 판정 자동 검증 |
| `palette_consistency_test.go:11-32` | outline = `ColSpriteInk`, hair/skin scale이 ui와 동일 | 장비 램프/재질 토큰, world/UI 공용 팔레트 |
| `palette_consistency_test.go:34-60` | 4개 파일의 인라인 outline 리터럴 금지 | `equipment_recipes.yaml` hex, `gear_generator.go` 하드코딩 색 |
| `hair_beard_generator_test.go:52-80+` | 헤어 4체형×4방향 결정론·톤 수·최소 픽셀·명도 범위 | **장비에는 동등한 테스트가 없음**(좋은 선례이나 미적용) |
| `cmd/generate-assets` | `-generate-gear`, `-generate-hair-beard`, `-generate-base-sheets`, `-normalize-dir`, `-export-proof`(`main.go:17-25`) | QA 게이트, 카탈로그/시트, 매니페스트, 결정론 해시, 실패 시 비정상 종료 |
| `cmd/verify-assets` | 옛 `GenerateBodySilhouette`/`ComposeCharacter`/`InterpolateMotionFrames` 호환성만 확인(`main.go:26-131`) | **활성 파이프라인(레시피/절차 장비/헤어/프리뷰) 전혀 검증 안 함** |
| `cmd/previewproof` | 3단계 시트 4장 + QA JSON/MD, `-fail-on-anomaly` exit 2(`main.go:56,83-85`), 이상 코드 9종(`qa.go:292-391`) | 장비/NPC 프리셋, 팔레트/재질/피처 검사, 시트 4번째 `hair_beard`만 있고 gear 시트 없음 |
| CI `.github/workflows/release.yml` | 태그 푸시 시 `xvfb-run go test ./...`, `go vet` 후 빌드 | 에셋 파이프라인 실행·QA 게이트·카탈로그 검증 없음 |
| `docs/STANDARDIZATION.md` / `REFACTORING_WORKPLAN.md` | 128×160 표준화, WP-9 23레시피·276 베이크 기록(`REFACTORING_WORKPLAN.md:222-236`) | 레시피 품질 기준, 자동화 계약, NPC 연계 |

### 1.6 지금 잘 되어 있는 것 (반드시 유지) [현재 코드]

- **단일 스펙**: `CharacterSpec` 128×160, 4체형, 소켓·비율의 단일 진실 원천(`character_spec.go:54-210`).
- **단일 렌더 경로**: GPU `PaperDollComposer.ComposePose`가 hybrid 조건일 때 `RenderAvatarCPU(scale 2)`를 그대로 호출해 인게임과 `previewproof`가 픽셀 동일(`paperdoll.go:177-215`).
- **스켈레톤 기반 장비**: 6슬롯이 포즈(걷기/달리기/공격)에 따라 관절을 따라가고 `dropOrphans`로 고아 픽셀을 정리(`gear_generator.go:367-411`, `body_pose.go:742+`).
- **결정론적 CPU 렌더**: 난수·시간 의존 없음. 헤어/수염은 이미 "2회 렌더 동일 + 톤 수/명도 범위" 테스트를 갖춤(`hair_beard_generator_test.go:52-80`).
- **3단계 뷰포트 QA**: bbox/마진/발 기준선/클리핑/스케일 일관성 등 9개 이상 코드와 `-fail-on-anomaly` 게이트(`cmd/previewproof/qa.go:292-391`).
- **공용 팔레트 원칙**: `internal/ui/palette.go`의 잉크·ToneRamp·도시 루프 램프·`MasterPaletteEntries`(`palette.go:115-449`).
- **임베드·정규화 자동화 기반**: `//go:embed`(`assets.go:15-16`), `NormalizeHumanSprite`, `-normalize-dir`.

### 1.7 진단 요약: 품질·자동화·게임적합성을 갉아먹는 10가지

1. 재질·문양·주름·장식·마모가 **스키마에 없고** 렌더러에도 없다(레이어당 1~10색 평면 톤).
2. **정면/후면 구분이 사실상 없다**(상의류 정면·후면 불투명 픽셀 동일, 차이 10~22%).
3. 하의가 `TrimRamp`를 무시하고, 장갑/신발/하의가 방향·체형 세부를 반영하지 않는다.
4. 240/400px 뷰가 **비정수 nearest 확대**에 의존해 "정교함"의 체감을 막는다.
5. 레시피 색이 **인라인 hex 16+4회 중복**이고 공용 팔레트와 무관하다.
6. **레시피 하드코딩 3중화**(`LookupOutfitSlot`, `LookupOutfitWearable`, `resolveEquippedRecipes` switch)로 새 의상 1개에 수정 5곳.
7. **아이템 연동 구멍**: 망토/가방 `avatar_part` 불일치로 hybrid에서 망토 소실, 신발·장갑 미반영, `chainmail`→`merchant_coat` 오매핑.
8. **NPC 누락 파츠**: `miller_tunic_bottom`, `smith_apron_bottom`, `walking_cane`, `tavern_overalls`, `bishop_robe`, `guard_uniform` 등.
9. **자동화 미완**: 베이크는 있으나 QA·카탈로그·시트·매니페스트·CI 게이트·결정론 골든이 없고, `verify-assets`는 옛 API만 검사.
10. **검증 사각지대**: 절차 레이어에 대한 팔레트/프린지/검정/소켓/핏 테스트가 없고, 실시간 경로가 순수 #000 외곽선을 칠한다.

---

## 2. 목표 (to-be)

### 2.1 "정교한 에셋" 품질 바 [제안]

단위는 **논리 셀(logical cell, 128×160 위 2×2px)** 이다. 72px 탐험뷰에서 논리 셀 1개는 약 0.9 화면 px이므로, 디테일은 최소 2논리셀(4px) 덩어리로 읽혀야 하고, 240/400px에서는 셀 단위 재질이 보여야 한다.

| 항목 | 측정 가능한 기준 | 검증 방법 |
|---|---|---|
| 실루엣 가독성(72px) | 58×72 다운스케일에서 장비 착용 실루엣이 나체 대비 최소 15% 이상 면적/외곽 차이, 머리·손·발 클리핑 0, `canvas_clipping`/`foot_alignment_drift_72px` fail 0 | `previewproof` 72px 스테이지 + 신규 `silhouette_readability` QA |
| 톤 계층 | 천 3~5톤(외곽선 별도), 금속 4톤(하이라이트 스페큘러 포함), 가죽 3~4톤; 레이어 총 고유색 ≤ 32색(재질 3종 이하) | 픽셀 히스토그램 테스트(`opaqueStats` 재사용), 램프 소속 검사 |
| 외곽선 | 1논리셀 `ColSpriteInk`/`ColInk`(장비는 `ColSpriteInk`), 순수 #000 0픽셀, 반투명(0<A<255) 0픽셀, 외곽 흰/회색 프린지 0 | 신규 `TestProceduralGearPaletteAndFringe` |
| 재질 정체성 | cloth: 2셀 직조 음영(경사/위사 교대), leather: 1셀 스티플+엣지 하이라이트, chainmail: 2셀 교호 링 행, steel: 대각 스페큘러 밴드, brass/gold: 별도 램프+1셀 글린트 | `material.texture == on`인 레시피에서 텍스처 픽셀 비율·패턴 시그니처 존재 검사 |
| 주름/드레이프 | 상의/하의/로브/망토 각각 주름 리지 ≥ 2줄기, 칼라·겨드랑이·허리·밑단 아래 AO 밴드 ≥ 1셀, 망토는 비대칭 흐름 | 저주파 명도 변화 횟수 검사 + 컨택트 시트 육안 검수 |
| 트림/장식 | 칼라·소매커프·밑단·벨트 기본 4종 + 칼라/로브는 최소 1개 장식(자수·스트롤·리벳·단추·멜빵·문장) 선택 가능 | YAML 트림 존재 + 픽셀 트림 색 비율 |
| 4방향 | down/right/up 3원본(+left 미러) 각각 디자인이 다름; 상의/로브 down↔up 픽셀 차이 ≥ 20%(v2 기준)이거나 뒷면 전용 요소(뒤판/lacing/clasp) 존재 검사 통과 | `TestGearDirectionsDistinct` + 뒷면 요소 플래그 |
| 4체형 | 4체형 모두 동일 레시피로 128×160, 소매 커프-손목 간격 ≥ 0, 밑단-엉덩이 간격 ≥ 0, 신발 밑창 y = `FootY` ±1, full_body/상의 착용 시 맨몸 몸통 노출 0 | `TestGearFitsAllBodyTypes` |
| 소켓 | 망토 걸쇠 y = `Sockets.CapeNeckY` ±1(정면/측면), 신발 밑창 y = `Sockets.FootY` ±1, 무기/모자 기존 `FittingOffsetsFor` 테스트 유지 | `TestGearSocketAnchors` |
| QA | 기존 9개 이상 코드 + 신규(팔레트/프린지/재질/방향/소켓/핏) fail 0 | `go run ./cmd/generate-gear -check` exit 0 |

> 품질 기준선 메모: 현재 레이어의 색 수(상의 7~10, 하의 4, 장갑/신발 5, 망토 3~5)와 down↔up 차이(10~22%)를 P0에서 스냅샷으로 기록해 두고, P1 완료 시 "모든 재질 레시피가 최소 톤/패턴 기준을 만족"하는 방향으로 상향한다. 신규 레시피는 처음부터 통과해야 한다.

### 2.2 "자동화" 기준 [제안]

- **명령 1개**: `go run ./cmd/generate-gear -all -out proof/gear`(가칭) 또는 `go run ./cmd/generate-assets -gear-pipeline`(기존 플래그 유지). 한 번에:
  1. `LoadGearRecipes()` + v2 검증 → 2. 전 레시피 × 4체형 × 3원본방향 렌더 → 3. QA(팔레트/프린지/커버리지/소켓/핏/실루엣/방향/재질) → 4. PNG 내보내기(선택) + 컨택트 시트(방향/체형/재질/변형) → 5. `catalog.json` + `catalog.md` → 6. `manifest.sha256`.
- **결정론**: 같은 입력으로 2회 실행 시 모든 PNG/JSON 해시 동일. `-check` 모드는 파일을 쓰지 않고 해시만 비교하며, 기존 골든(`testdata/gear_manifest.sha256`)과 다르면 fail.
- **실패 게이트**: QA fail 또는 스키마 오류 시 exit≠0. `previewproof -preset gear -fail-on-anomaly`도 동일하게 게이트.
- **기존 명령과의 관계**: `cmd/generate-assets -generate-gear`는 `BakeAllGearAssets` 호출로 호환 유지(또는 내부적으로 새 파이프라인 호출), `cmd/verify-assets`는 새 파이프라인 검증을 포함하도록 확장.
- **성능**: 23레시피 × 4체형 × 3방향 = 276렌더 + 변형까지. 목표는 레이어당 수 ms(순수 CPU), 전체 파이프라인 수 초 이내. 렌더는 레시피 단위 병렬화하되 출력 정렬은 ID 순으로 고정.
- **런타임 불변**: 게임은 계속 `RenderEquippedBodyCPU`/`RenderAvatarCPU` 경로를 쓰고, 베이크 PNG는 검수/카탈로그/선택적 임베드용. 하이브리드 경로와 베이크 결과가 **같은 함수**에서 나오도록 한다.

### 2.3 "게임에 어울림" 기준 [제안]

- **세계 공용 토큰**(이미 존재): `ColInk #231B17`(world), `ColSpriteInk #311F27`(character), 석회석/석재 `ColStoneDark/Mid/Light`·`ColCobble*`·`ColPlaster*`, 참나무 `ColWood*`, 금/황동 `ColGoldDark/Bright`, 크림슨 `ColCrimson*`, 아케인 `ColArcane`, 크림 `ColCream`, 도시 루프 램프 `CityRoofRamp`(alderbury 테라코타, eisenberg 슬레이트 블루, bruges 틸, winchester 플럼) — `internal/ui/palette.go:115-242, 320-347`.
- **장비 재질 토큰 신설 [제안]**: cloth(linen/wool/ivory/crimson/royal/forest), leather, iron, steel, chain, brass, wood, accent gems. 모든 토큰은 4단 ToneRamp(Outline=`ColSpriteInk`, Shadow, Mid, Highlight)로 정의하고 기존 world 색과 명도·채도 범위를 맞춘다.
- **규칙**: 새 레시피/변형은 hex가 아니라 `primary_token`, `trim_token`, `accent_token`, `material`로 참조한다(기존 23개는 마이그레이션 예외 목록으로 허용 후 점진 치환). 밝기는 **항상 좌상단 45°**, 어두운 톤은 무채색 회색이 아니라 웜 브라운/플럼 쪽으로 기울인다(기존 `NewCharacterRamp` 규칙).
- **지역 팔레트**: 도시 특산/분위기(`world.yaml`: alderbury 곡물·사과·목재, eisenberg 철광·석탄, bruges 소금·향신료·비단, winchester 보석·왕도)를 `gear_variants` 토큰 세트로 연결한다. 도시 루프 램프는 건물과 캐릭터 장비의 색조 연결고리로 쓴다.
- **검증**: 팔레트 일관성 테스트(모든 레시피 색이 라이브러리 토큰에 속함, 램프 순서 명도 단조, 순수 검정 0, 채도 상한), 72px 월드 타일 배경 대비 최소 대비비(예: 장비 mid 톤과 주변 타일 mid의 명도 차이 ≥ 18).

---

## 3. 제안 아키텍처

### 3.1 GearRecipe v2 스키마 [제안]

#### 3.1.1 설계 원칙

- **하위 호환**: 기존 `equipment_recipes.yaml` 23개를 수정 없이 읽는다. 기존 필드(`id`, `slot`, `thickness`, `collar`, `sleeve`, `hem`, `belt`, `pauldrons`, 3개 ramp)는 유지.
- **색은 토큰 우선**: `primary_token/trim_token/accent_token`이 있으면 라이브러리 램프를 쓰고, 기존 `*_ramp`가 명시되면 오버라이드로 허용(마이그레이션 호환). 둘 다 없으면 `primary_token: cloth_linen`, `trim_token: leather` 등 슬롯별 기본값.
- **형상은 슬롯 템플릿**: `material`, `weave`, `pattern`, `folds`, `wear`, `trims`는 데이터로 선언하고, 렌더러는 슬롯 템플릿(torso/bottom/gloves/shoes/cape/full_body)에 적용한다.
- **검증기**: `slot` 화이트리스트(6종), `id` 유니크 + kebab/snake 규칙, `material.kind`/`token` 존재, `pattern.scale` 정수, `hem`/`collar`/`sleeve` 허용값, `variants` 참조 유효성. `LoadGearRecipes`에서 에러 반환(현재는 파싱만 함, `recipes.go:43-56`).

#### 3.1.2 Go 구조체 초안 (제안 — 아직 코드 아님)

```go
// [제안] internal/data/recipes.go 확장 스케치.
// 기존 필드는 1줄도 바꾸지 않고 남겨 23개 레거시 YAML과 호환한다.
type GearRecipe struct {
    ID        string `yaml:"id"`
    Slot      string `yaml:"slot"`
    Version   int    `yaml:"version,omitempty"` // 0/1=legacy, 2=v2
    // --- legacy silhouette (유지) ---
    Thickness float64 `yaml:"thickness"`
    Collar    string  `yaml:"collar"`
    Sleeve    string  `yaml:"sleeve"`
    Hem       string  `yaml:"hem"`
    Belt      bool    `yaml:"belt"`
    Pauldrons bool    `yaml:"pauldrons"`
    PrimaryRamp [3]uint32 `yaml:"primary_ramp,omitempty"`
    TrimRamp    [3]uint32 `yaml:"trim_ramp,omitempty"`
    AccentRamp  [3]uint32 `yaml:"accent_ramp,omitempty"`
    // --- v2: 색 토큰 (ramp보다 우선, ramp는 오버라이드) ---
    PrimaryToken string `yaml:"primary_token,omitempty"` // e.g. "cloth_wool", "steel_plate"
    TrimToken    string `yaml:"trim_token,omitempty"`    // e.g. "brass", "leather"
    AccentToken  string `yaml:"accent_token,omitempty"`  // e.g. "crimson_cloth"
    // --- v2: 재질/표현 ---
    Material   MaterialSpec `yaml:"material,omitempty"`
    AccentMat  MaterialSpec `yaml:"accent_material,omitempty"`
    Pattern    PatternSpec  `yaml:"pattern,omitempty"`
    Folds      FoldSpec     `yaml:"folds,omitempty"`
    Wear       WearSpec     `yaml:"wear,omitempty"`
    Trims      TrimSpec     `yaml:"trims,omitempty"`
    Emblem     string       `yaml:"emblem,omitempty"` // "lion", "anchor", "sheaf", "none"
    BackDetail string       `yaml:"back_detail,omitempty"` // "lacing", "tabard", "split", "cape"
    Variants   []GearVariant `yaml:"variants,omitempty"`
    Tags       []string     `yaml:"tags,omitempty"`
}

type MaterialSpec struct {
    Kind    string  `yaml:"kind"`    // cloth | leather | iron | steel | chain | brass | ivory | wood
    Weave   string  `yaml:"weave,omitempty"`   // plain | twill | herringbone | quilted
    Grain   float64 `yaml:"grain,omitempty"`   // 0..1 stipple/pebble density (leather)
    Sheen   float64 `yaml:"sheen,omitempty"`   // 0..1 specular band intensity (metal)
    Links   int     `yaml:"links,omitempty"`   // chain ring cell pitch (2 default)
    Weathering bool `yaml:"weathering,omitempty"`
}

type PatternSpec struct {
    Kind   string    `yaml:"kind"`   // none | stripe | trim_bands | embroidery | rivets | chainmail | lacing | bib | straps | stole
    Token  string    `yaml:"token,omitempty"`
    Scale  int       `yaml:"scale,omitempty"`  // logical cells
    Bands  []float64 `yaml:"bands,omitempty"`  // normalized t positions 0..1
    Repeat int       `yaml:"repeat,omitempty"`
    Width  int       `yaml:"width,omitempty"`
    Offset float64   `yaml:"offset,omitempty"`
}

type FoldSpec struct {
    Kind     string  `yaml:"kind"`     // drape | pleat | horizontal_creases | none
    Count    int     `yaml:"count"`    // ridges
    Strength float64 `yaml:"strength"` // 0..1
    Anchor   string  `yaml:"anchor"`   // shoulders | waist | hem | neck
}

type WearSpec struct {
    Kind   string  `yaml:"kind"`   // none | faded | patched | stained | frayed
    Amount float64 `yaml:"amount,omitempty"` // 0..1
    Seed   int     `yaml:"seed,omitempty"`   // 0 = hash(recipe.ID)
}

type TrimSpec struct {
    Collar  bool `yaml:"collar,omitempty"`
    Cuffs   bool `yaml:"cuffs,omitempty"`
    Hem     bool `yaml:"hem,omitempty"`
    Belt    bool `yaml:"belt,omitempty"`
    Buckle  bool `yaml:"buckle,omitempty"`
    Rivets  bool `yaml:"rivets,omitempty"`
    Buttons bool `yaml:"buttons,omitempty"`
    Lacing  bool `yaml:"lacing,omitempty"`
    Bib     bool `yaml:"bib,omitempty"`     // 앞치마/멜빵 가슴판
    Straps  bool `yaml:"straps,omitempty"`  // 어깨 멜빵
    Stole   bool `yaml:"stole,omitempty"`   // 성직 예복 띠
    Pockets bool `yaml:"pockets,omitempty"`
}

type GearVariant struct {
    ID     string   `yaml:"id"`               // "steel", "winchester", "worn"
    Overrides map[string]string `yaml:"tokens,omitempty"` // e.g. primary_token: steel_plate
    Wear   string   `yaml:"wear,omitempty"`
    Tags   []string `yaml:"tags,omitempty"`
}
```

> 슬롯 템플릿 [제안]: `slot == "bottom"` 기본 재질 cloth, `cape` 기본 cloth+``FoldSpec{drape,2,0.35,shoulders}``, `shoes` 기본 leather, `gloves` 기본 leather/steel. 레거시 레시피(v2 미표기)는 "실루엣 파라미터만 적용, 재질/패턴 없음(P0 기준선)"으로 렌더해 기존 테스트/프리뷰가 깨지지 않게 한다.

#### 3.1.3 YAML 샘플 (제안)

```yaml
# [제안] 기존 knight_plate 업그레이드: 판금 + 천 타바드 + 황동 트림 + 리벳 + 문장
- id: knight_plate
  version: 2
  slot: top
  thickness: 1.4
  collar: high
  sleeve: full
  hem: tunic
  belt: true
  pauldrons: true
  primary_token: steel_plate
  trim_token: brass
  accent_token: royal_blue
  material: { kind: steel, sheen: 0.8, weathering: true }
  accent_material: { kind: cloth, weave: twill }
  pattern: { kind: rivets, token: brass, scale: 2, bands: [0.20, 0.62], width: 1 }
  folds: { kind: none }                # 판금은 주름 대신 패널 경계/리벳
  wear: { kind: none }
  trims: { collar: true, cuffs: true, hem: true, belt: true, buckle: true, rivets: true, lacing: false }
  emblem: lion
  back_detail: tabard
  variants:
    - { id: steel,   tokens: { primary_token: steel_plate } }
    - { id: royal,   tokens: { accent_token: crimson_cloth, trim_token: gold } }
    - { id: worn,    wear: worn }

# [제안] NPC 주인/바텐더: 베이지 멜빵 작업복 (멜빵 가슴판 + 어깨끈 + 단추)
- id: tavern_overalls
  version: 2
  slot: full_body
  thickness: 1.15
  collar: round
  sleeve: full
  hem: tunic
  belt: false
  pauldrons: false
  primary_token: cloth_linen_beige
  trim_token: leather
  accent_token: wood_oak
  material: { kind: cloth, weave: plain, weathering: true }
  pattern: { kind: bib, token: cloth_linen_beige, scale: 2, bands: [0.18, 0.78], width: 6 }
  folds: { kind: drape, count: 2, strength: 0.4, anchor: waist }
  wear: { kind: stained, amount: 0.35 }
  trims: { straps: true, buttons: true, pockets: true, hem: true, bib: true }
  back_detail: lacing

# [제안] 주교 예복: 흰색/아이보리 + 금색 스트롤/자수
- id: bishop_robe
  version: 2
  slot: full_body
  thickness: 1.25
  collar: high
  sleeve: full
  hem: robe
  belt: true
  pauldrons: false
  primary_token: cloth_ivory
  trim_token: gold
  accent_token: crimson_cloth
  material: { kind: cloth, weave: plain, weathering: false }
  pattern: { kind: stole, token: gold, scale: 2, bands: [0.16, 0.94], width: 2 }
  folds: { kind: pleat, count: 3, strength: 0.45, anchor: shoulders }
  trims: { collar: true, cuffs: true, hem: true, belt: true, stole: true, embroidery: true }
  emblem: cross
  back_detail: split

# [제안] 도시 경비병: 경량 갑옷 + 도시색 견장 + 가죽
- id: guard_uniform
  version: 2
  slot: full_body
  thickness: 1.2
  collar: high
  sleeve: three_quarter
  hem: tunic
  belt: true
  pauldrons: true
  primary_token: leather_dark
  trim_token: iron
  accent_token: city_winchester
  material: { kind: leather, grain: 0.4 }
  accent_material: { kind: cloth, weave: plain }
  pattern: { kind: trim_bands, token: city_winchester, scale: 2, bands: [0.18, 0.90] }
  folds: { kind: drape, count: 1, strength: 0.25, anchor: waist }
  trims: { collar: true, cuffs: true, hem: true, belt: true, buckle: true, rivets: true }
  variants:
    - { id: alderbury,  tokens: { accent_token: city_alderbury, trim_token: brass } }
    - { id: eisenberg,  tokens: { accent_token: city_eisenberg, trim_token: iron } }
    - { id: bruges,     tokens: { accent_token: city_bruges,    trim_token: brass } }
    - { id: winchester, tokens: { accent_token: city_winchester, trim_token: gold } }

# [제안] 누락 하의: 상의 토큰 상속 + 맞춤 바지
- id: smith_apron_bottom
  version: 2
  slot: bottom
  thickness: 1.0
  hem: waist
  primary_token: leather_dark
  trim_token: iron
  material: { kind: leather, grain: 0.5 }
  folds: { kind: horizontal_creases, count: 2, strength: 0.3, anchor: waist }
  wear: { kind: stained, amount: 0.5 }
  trims: { hem: true }
```

### 3.2 레이어드 절차 생성기 [제안]

#### 3.2.1 파이프라인 단계

```text
[같은 CPU 경로: solveBodyForSpec + portrait + spec]
1) 실루엣 마스크     : 슬롯 템플릿 + 실루엣 파라미터 + 방향/체형/포즈 → 마스크(region 태그: torso/sleeve/leg/cuff/hem/bib/strap...)
2) 베이스 채색 + 주름 + AO :
     - 기본 3톤 방향광(기존 lit 수식 유지, DirUp 보정 추가)
     - FoldSpec 주름장(field): u,t 기반 sine ridge 2~3줄기, 방향별 위상/기울기
     - AO: 칼라 아래, 겨드랑이/소매 경계, 벨트/허리, 밑단 안쪽, 다리 사이, 망토 몸통 가림부
3) 재질 텍스처      : 논리 셀 단위 마스크 클리핑 텍스처
     cloth  → weave(plain/twill) 2셀 검사/경사 교대 + 명암 1단
     leather→ grain 스티플 1셀 + 엣지 하이라이트
     chain  → 링 2셀 교호 패턴
     steel/iron → 대각 sheen 밴드 + 4톤(스페큘러 1셀)
     brass/gold → 별도 램프 + 글린트 1셀
4) 트림/패턴/장식   : 트림 밴드(칼라/커프/밑단/벨트), 버클/단추/리벳(고정 간격 + t 위치),
     bib/straps(가슴판+어깨끈 경로), lacing(뒤판 X자), stole/embroidery(정규화 좌표),
     rivets/chainmail, emblem(스텐실, 옵션)
5) 하이라이트/외곽선 : 재질별 림/스페큘러, 1논리셀 ColSpriteInk 외곽선(내부 경계는 0.5 밝기 선),
     DirUp 뒷면 전용 요소(뒤판/lacing/clasp)
6) 내보내기/QA      : 레이어 PNG 또는 합성 캐시 반환 → 팔레트/프린지/커버리지/핏/방향 검사
```

- **마스크 기반**: 각 픽셀에 `region`(예: `sleeve_l`, `sleeve_r`, `torso`, `hem_band`, `strap_l`)을 기록해 트림/패턴/AO를 "픽셀 하드코딩 좌표"가 아니라 정규화 좌표 `(u, t, region)`으로 배치한다. 이렇게 해야 4체형·4방향·포즈가 자동으로 따라온다.
- **기존 구조 재사용**: `portrait`(`body_pose.go:12-55`)와 `solveBodyForSpec`(`105`), `drawOrganicTorso`/`drawRoundedLimb`를 그대로 쓰고, `gear_generator.go`의 슬롯별 드로우 함수를 단계별 패스로 분리한다. **별도 렌더러/셰이더를 만들지 않는다.**
- **파일 분할 제안**: `internal/gfx/gear_generator.go`(슬롯 기하) + `gear_mask.go`(마스크/region) + `gear_shading.go`(톤/주름/AO) + `gear_material.go`(재질/패턴) + `gear_trim.go`(트림/자수/멜빵) + `gear_pipeline.go`(매트릭스/베이크/카탈로그). 대부분 새 파일이라 기존 브랜치와 충돌이 작다.
- **재질/방향 표**: 방향별 테이블(`down/right/up`)에 각각 정면 패널/뒷판 유무, lacing X자, 망토 안감 색, 어깨 스트랩 경로를 둔다. 좌향은 우향 미러(`RenderAvatarCPU`가 처리, `preview_cpu.go:109-113`).

#### 3.2.2 방향·체형·소켓 대응

| 축 | 구현 방식 | 검증 |
|---|---|---|
| 4방향 | 몸통·소매·하의·장갑·신발·망토 모두 `dir` 인자 전달. `DirUp`은 뒷판(lacing/tabard/clasp/후드)·뒷주름·소매 뒤축 사용. `DirDown`은 여밈/멜빵/단추. 측면은 앞/뒤 프로파일 유지 | down↔up 픽셀 차이 ≥ 목표, 뒷면 전용 요소 존재, 4방향 각각 QA |
| 4체형 | 모든 좌표를 `solveBodyForSpec` 관절 + `TorsoWidthScale`/`LimbRadiusDelta`/`TorsoLengthScale`에서 파생. 고정 픽셀 오프셋 금지(비율 `t`, `u`와 셀 인덱스만 사용) | 4체형 렌더 + 핏 불변식 + 4체형 컨택트 시트 |
| 소켓 | 망토 상단을 `Sockets.CapeNeckY`에 정렬(현재 neck-blend 대체/보정), 신발 밑창을 `Sockets.FootY`에 클램프, 바지 밑단은 `HipY`/무릎 비율, 소매 커프는 손목 관절 비율 | `TestGearSocketAnchors`(정면/측면/후면) |
| 포즈 | 기존 `SolveBody` 관절 + `kneeNudge/stepNudge/armNudge` 유지. 주름 위상은 포즈·방향·레시피 해시 시드로 고정 | 걷기/공격 2프레임 이상 QA |
| 결정론 | `hash(recipe.ID, feature, cell)` 기반 정수 해시(전역 rand/시간 금지), 동일 입력 2회 바이트 비교 | 골든 SHA-256 |

#### 3.2.3 해상도(240/400px) 처리 방침 [제안]

- 단기(P0~P2): 128×160을 진실 원천으로 유지하고, **비정수 2.5× 확대를 없앤다**. `RenderAvatarCPU(scale 5)`의 "detail"은 렌더러를 고해상도 모드로:

  - 옵션 A(저비용): 240/400 뷰는 `logical cell` 단위를 유지하되, 128×160을 정수배(2×=256×320)로만 확대하고 UI에서 스케일 정책으로 맞춘다.
  - 옵션 B(권장, P3): `CharacterSpec`에 `DetailScale=2`(논리 64×80 → 128×160, 디테일 캔버스 128×160→320×400 시 1px 단위) 변형을 두고, `portrait.SetNRGBA`의 `scale`을 1로 두는 **고해상도 원본 렌더 모드**를 추가한다. 재질/자수/리벳 같은 1px 디테일은 이 모드에서만 켠다. 런타임 72px 경로는 기존 2×2 셀 유지(성능/일관성), 240/400 카드/생성 뷰만 디테일 모드 사용.
- P1에서는 옵션 A로 비정수 왜곡부터 제거하고, P3에서 옵션 B를 파일럿한다.

### 3.3 공용 팔레트/머티리얼 라이브러리 [제안]

- **위치**: `internal/ui/material.go`(신규) — 기존 `internal/ui/palette.go`는 건드리지 않거나 `wp-3-unify-palette`와 최소 충돌 지점만 수정.
- **구성**:
  ```go
  // [제안]
  type MaterialRamp struct {
      ToneRamp                 // Outline=ColSpriteInk, Shadow, Mid, Highlight
      Specular color.RGBA      // 금속 스페큘러(없으면 zero)
      Deep     color.RGBA      // AO/접힘 그림자용 1단 더 어두운 톤(선택)
  }
  var (
      MatClothLinenBeige = MaterialRamp{ToneRamp: NewCharacterRamp(0x8A745C, 0xC2A980, 0xEAD7B2)}
      MatClothIvory      = MaterialRamp{ToneRamp: NewCharacterRamp(0xB7B1A4, 0xE6E1D6, 0xFAF7F0)}
      MatClothCrimson    = ...
      MatSteelPlate      = MaterialRamp{ToneRamp: NewCharacterRamp(0x3C394E, 0x6F7694, 0xC6D2E2), Specular: ...}
      MatLeatherDark     = MaterialRamp{ToneRamp: NewCharacterRamp(0x3A2418, 0x6E452A, 0xA87446)}
      MatBrass           = MaterialRamp{ToneRamp: NewCharacterRamp(0x8A5C24, 0xD4A042, 0xFFE38A), Specular: ...}
      // iron, chain, gold, wood, cloth_wool/royal_blue/forest, city_alderbury/eisenberg/bruges/winchester ...
  )
  func GearToken(name string) (MaterialRamp, bool)
  func GearPaletteEntries() []PaletteEntry // MasterPaletteEntries와 같은 형식으로 일관성 테스트에 편입
  ```
- **기존 값 재사용**: `RampLeatherBoot`, `RampPlateBoot`, `RampPlateGauntlet`, `RampLeatherGlove`(`palette.go:238-241`)를 토큰(`leather`, `steel_plate`, `steel_gauntlet`)으로 승격해 기존 레시피와 색이 어긋나지 않게 한다. 도시색은 `CityRoofRamp`(`320-347`)의 채도를 한 단 낮춘 직물용 변형으로 파생하고, `palette_test.go`에서 관계를 검증한다.
- **규칙/테스트**:
  - 모든 레시피의 최종 램프(토큰 또는 ramp)는 `GearToken`/허용 목록에 존재해야 함(마이그레이션 예외 테이블은 P2에 비움).
  - 램프 명도 순서 `Shadow < Mid < Highlight`(Rec.709 `ui.Luminance`), `Highlight-Mid` 대비 ≥ 18, `Mid-Shadow` ≥ 18.
  - 순수 검정 0(`ui.IsPureBlack`), outline은 항상 `ColSpriteInk`.
  - `MasterPaletteEntries` 또는 `GearPaletteEntries`에 없는 새 hex가 `gear_generator*.go`/`equipment_recipes.yaml`에 추가되면 테스트 실패.
  - **금지 패턴**: 레시피별 하드코딩 색(현재 16회 중복 금색 등) — YAML은 토큰만 참조.

### 3.4 자동화 파이프라인 [제안]

#### 3.4.1 명령 설계

**권장: 새 `cmd/generate-gear/main.go` 신설** (기존 `cmd/generate-assets/main.go`는 유지·호환).

```text
go run ./cmd/generate-gear [flags]
  -out proof/gear                 # PNG/시트/카탈로그 출력 (gitignore 대상 /proof/)
  -recipes internal/data/equipment_recipes.yaml (기본은 embed)
  -bodytypes all                  # all | balanced,compact,broad,tall
  -dirs all                       # all(right,down,up) | down,right,up
  -variants all                   # canonical | all | <id 목록>
  -stages                         # 단계별 PNG(실루엣/주름/재질/트림/완성) 저장
  -check                          # 파일 쓰지 않음: QA + 골든 해시 비교, fail 시 exit 2
  -sheet                          # 컨택트 시트 생성(기본 on)
  -catalog                        # catalog.json / catalog.md 생성(기본 on)
  -fail-on-anomaly                # QA fail 시 exit 2 (기본 true)
```

- **산출물(P2 완료 시)**:
  - `out/<slot>/<id>[_<variant>][_<dir>].png` (128×160, 정면 `_down`, 후면 `_up`, 측면 무접미)
  - `out/sheets/gear_directions.png`, `gear_bodytypes.png`, `gear_materials.png`, `gear_variants.png`, `gear_npc_p0.png`
  - `out/catalog.json`(레시피·토큰·변형·픽셀 메트릭·QA 결과), `out/catalog.md`(표)
  - `out/manifest.sha256`(파일별 해시; `-check` 골든은 `testdata/gear_manifest.sha256`)
- **`previewproof` 연결**: `cmd/previewproof`에 `-preset gear`(또는 `cmd/previewproof/gear_cases.go` 신규 파일 + `-preset` 분기 최소 수정)를 추가해 `buildCases`가 YAML 레시피/변형에서 케이스를 생성. 기존 3단계 뷰포트/QA 코드(`qa.go`)를 그대로 재사용하고, `qa.go`에는 신규 이상 코드만 추가한다(`palette_violation`, `fringe_detected`, `material_missing`, `direction_too_similar`, `socket_misaligned`, `body_fit_gap`).
- **`verify-assets` 연결**: 기존 `verify-assets` 끝에 `gfx.VerifyGearPipeline()`(신규) 호출을 추가해 레시피 로드/렌더/QA/골든을 검사. 옛 `GenerateBodySilhouette`/`ComposeCharacter` 검사는 유지 또는 정리.
- **`generate-assets` 호환**: `-generate-gear` 플래그는 내부에서 새 파이프라인의 베이크 함수(`gfx.BakeGearMatrix`)를 호출하도록 위임(시그니처 유지).

#### 3.4.2 QA 체크리스트 (기존 + 신규)

| 코드 | 검사 | 현재 | 제안 |
|---|---|---|---|
| 기존 9종 | `empty_sprite`, `resolution_mismatch`, `canvas_clipping`, `tiny_silhouette`, `oversized_silhouette`, `foot_alignment_drift`, `foot_alignment_drift_72px`, `center_offset_excessive`, `viewport_scale_inconsistency` (`cmd/previewproof/qa.go:292-391`) | 존재 | 그대로 사용 + gear 프리셋에도 적용 |
| `palette_violation` | 레이어 픽셀 색이 토큰 램프/허용 잉크 밖 | 없음 | 신규(절차 레이어 대상) |
| `pure_black_or_alpha` | 순수 #000, 0<A<255, 26 미만 어두운 값 | PNG 일부만 | 절차/베이크/합성 전부 |
| `fringe_detected` | 외곽 흰/회색 프린지 | PNG 일부만 | 절차/합성 전부 |
| `material_missing` | `material.kind != none`인데 텍스처 픽셀 비율/패턴 시그니처 미달 | 없음 | 신규 |
| `direction_too_similar` | 상의/로브 down↔up 픽셀 차이 < 20%이면서 뒷면 요소 플래그 없음 | 없음 | 신규 |
| `socket_misaligned` | 망토 걸쇠/신발 밑창이 `CapeNeckY`/`FootY` ±1 밖 | 없음 | 신규 |
| `body_fit_gap` | 소매 커프-손목, 밑단-힙, 겨드랑이 경계 음수, 상의 착용 시 몸통 노출 | 없음 | 신규 |
| `orphan_pixels` | 절차 레이어 고아 컴포넌트 | `dropOrphans`가 지우지만 검증 없음 | 신규(합성 후 0 확인) |
| `determinism_mismatch` | 2회 렌더/골든 해시 불일치 | 없음 | 신규(`-check`) |

#### 3.4.3 골든/결정론 테스트 [제안]

- `TestGearMatrixDeterministic`: 대표(또는 전체) 레시피 × 4체형 × 3방향 × idle을 두 번 렌더해 `bytes.Equal`(헤어 테스트 선례 `hair_beard_generator_test.go:52-65`).
- `TestGearGoldenManifest`: `testdata/gear_manifest.sha256`과 현재 매트릭스 해시 비교. 의도적 변경 시 `go run ./cmd/generate-gear -update-golden`(명시 플래그)로만 갱신.
- `TestGearAllRecipesRenderInvariants`: 모든 레시피에 대해 bounds 128×160, 최소 불투명 픽셀, 톤 수 하한, 슬롯별 필수 영역 존재(예: shoes 커프/밑창, top 칼라/밑단).
- `TestGearVariantBudget`: 변형 수 상한(§3.5) 검사.
- `TestGearBindingsComplete`: 모든 outfit/레시피 ID에 대해 slot/glove/shoe/bottom 바인딩이 해석되는지(누락 0).

#### 3.4.4 성능/캐싱 [제안]

- 렌더 1회 단위는 64×80 논리 셀(마스크+패스 5~6회)로 수천 셀 수준 → 레시피당 수 ms 목표. 벤치마크 `BenchmarkRenderGearLayer`로 회귀 감시.
- 매트릭스 생성은 `runtime.NumCPU()` 워커로 레시피 단위 병렬화하되 수집 순서는 정렬 고정(결정론). 파일 쓰기는 버퍼링.
- 텍스처(weave/stipple/ring/sheath 패턴)는 `(kind, scale, token)` 키로 `sync.Map`/사전 캐시.
- 런타임: 기존 `hyb` 캐시 키(`paperdoll.go:196-199`)에 레시피 버전/변형 ID가 들어가도록 키 문자열만 확장(레시피는 정적 embed이므로 실질 변화는 없지만 변형 도입 시 필요).

#### 3.4.5 CI 게이트 아이디어 [제안]

- `.github/workflows/release.yml`의 `Run unit & QA tests` 단계에 추가:
  ```yaml
  - name: Gear pipeline check
    run: |
      go run ./cmd/generate-gear -check
      go run ./cmd/previewproof -out proof/viewport-preview -preset gear -fail-on-anomaly
  ```
- PR/브랜치용으로는 가벼운 `go test ./internal/gfx ./internal/data ./cmd/...` + `go run ./cmd/generate-gear -check -bodytypes balanced`(또는 전체) 제안. 전체 매트릭스가 수 초 내면 전체를 게이트로 둔다.
- 아티팩트로 `catalog.md`/컨택트 시트를 업로드하면 디자이너가 diff를 눈으로 검수 가능.

### 3.5 변형 자동 생성 [제안]

#### 3.5.1 변형 축

| 축 | 예 | 구현 |
|---|---|---|
| **tier/등급** | iron → steel → gold | `tokens.primary_token` 교체, 재질 `kind`/`sheen` 승격. 실루엣 유지. 예: `knight_plate` steel→gold |
| **지역/세력** | alderbury / eisenberg / bruges / winchester | `tokens.accent_token`/`trim_token`을 도시 토큰으로 교체. `guard_uniform_<city>`, `noble_garb_<city>` |
| **직업/용도** | knight / archer / merchant / mage | 기본 클래스 레시피(기존 4세트) 유지, 변형 아님 |
| **마모/상태** | pristine / worn / field_repair(patched·stained·frayed) | `wear.kind/amount` + 시드. 색은 동일, AO/하이라이트 감소 + 패치/얼룩 |
| **문양/엠블럼** | lion / anchor / sheaf / cross / none | `emblem` 스텐실. 2색 이내, 72px에서 읽히는 2셀 이상 |

#### 3.5.2 구현과 폭발 방지

- **정규 레시피 1개 + 변형 목록**: 변형은 YAML의 `variants:`에 \*\*명시적으로 선언한 것만\*\* 생성한다. 암묵적 데카르트 곱(tier×region×wear×emblem) 금지.
- **예산 상한**: 레시피당 변형 ≤ 12개, 전체 변형 포함 레이어 ≤ 300개(현재 23 + NPC P0 ~30 기준). 초과 시 로드/테스트 fail.
- **ID 규칙**: `<base>[_<variant>]` (예: `guard_uniform_winchester`, `knight_plate_gold`, `tavern_overalls_worn`). 슬롯 파일명은 `<slot>/<id><dir>.png`. 변형 ID는 전역 유니크.
- **런타임 사용**: 변형은 `AvatarSpec`에 직접 새 필드를 늘리지 않고, NPC/아이템 바인딩 테이블(`data.GearBinding{Outfit, Variant, Gloves, Shoes, Bottom}`)에서 해석한 **레시피 ID 문자열**로 전달한다(`resolveEquippedRecipes`가 `book.ByID[id]` 조회). 아이템 `avatar_part`도 변형 ID를 그대로 쓸 수 있다.
- **검증**: 변형은 토큰만 바꾸므로 QA(팔레트/핏/소켓)를 정규 레시피와 동일하게 통과해야 하고, 컨택트 시트 `gear_variants.png`로 한눈에 비교한다.
- **아이콘(선택, P2/P3)**: 인벤토리 아이템 아이콘은 `RenderGearLayerCPU` 출력의 슬롯별 bbox 크롭 + 32×32/48×48 nearest 축소로 자동 생성 제안. 현재 인벤토리는 텍스트 태그만 표시(`inventory_ui.go:345-393`, `itemTypeTag`)하고 아이콘 필드가 없다.

### 3.6 레거시 PNG ↔ 절차 통합 [제안]

#### 3.6.1 우선순위 계약 (단일 소스)

슬롯별 해석 순서를 명시하고 테스트로 고정한다.

1. **레시피 v2** (해당 슬롯에 유효 레시피가 있으면) → 절차 레이어.
2. **레거시 PNG** (방향별 `_down`/`_up` 우선, 없으면 기본) → 기존 `FittingOffsetsFor` + `tailorOutfitImageCPU`.
3. **엔진 폴백** (베이스 바디/기본 반바지/맨발).

- **즉시 수정 [제안/P0]**: `composePaperDollCPU` hybrid 분기에서 `SlotCape` 레시피가 없고 레거시 `back` PNG가 있으면 `backImg`를 그려야 한다(현재는 누락). 레거시 back ID → 레시피 ID 별칭 테이블을 두거나, 아이템 `avatar_part`을 레시피 ID로 바꾼다.
  - 권장: **아이템/NPC가 레시피 ID를 직접 참조**하도록 정규화(`knight_cape`→`crimson_cloak`, `traveler_pack`/`merchant_pack`→`pack` 또는 PNG 전용 유지 시 hybrid에서 legacy blit). 두 방법 모두 테스트로 고정.
- **레거시 outfit PNG 8종 정리**: 이미 8종 모두 레시피가 있어 hybrid에서 PNG가 안 쓰인다. P1에서 레시피 결과가 PNG 대비 QA를 통과하면 `paperdoll/outfit/*.png` 임베드를 제거하고 `TestAllPaperDollPNGPartsEmbedded`/`qa_test.go` 목록을 갱신한다(단, remove는 별도 커밋). `head/`(모자)·`weapon/`(고유 실루엣)·`back/`(가방 폼)은 유지.

#### 3.6.2 바인딩을 데이터로 이동 [제안]

- `LookupOutfitSlot`, `LookupOutfitWearable`, `resolveEquippedRecipes`의 하드코딩 switch를 `data.GearBindings`(YAML: `equipment_bindings.yaml` 또는 `equipment_recipes.yaml`의 `outfits:` 섹션)로 대체:
  ```yaml
  # [제안]
  outfits:
    - id: miller_tunic
      slot: top
      bottom: miller_tunic_bottom      # 자동 파생 가능
      gloves: common_gloves
      shoes: commoner_boots
      wearable: tunic                  # tunic | robe
    - id: bishop_robe
      slot: full_body
      gloves: bishop_gloves            # 미지정 시 기본 mage_gloves
      shoes: bishop_boots
      wearable: robe
    - id: tavern_overalls
      slot: full_body
      shoes: commoner_boots
      wearable: tunic
  ```
- **자동 파생 규칙** (누락 시):
  - `bottom` 없음 + 상의 slot → 상의 `primary_token`/`trim_token`을 상속한 `[slot=bottom]` 템플릿을 런타임/생성 시 자동 생성(레시피 ID `<outfit>_bottom`을 암묵 레시피로). 명시 레시피가 있으면 그것을 사용. P0에서는 `miller_tunic_bottom`, `smith_apron_bottom` YAML을 명시 추가하는 것이 1순위.
  - `gloves`/`shoes` 없음 → 슬롯 기본(클래스 없는 NPC는 `common_gloves`, `commoner_boots`) 또는 상의 재질(`leather`면 `leather_boots`) 상속.
  - `slot`은 YAML 레시피의 `slot`에서 파생(단일 소스). `LookupOutfitSlot`은 "레시피 북에 있으면 recipe.Slot, 없으면 legacy 규칙"으로 축소.

#### 3.6.3 `avatar_part` 동기화 함정과 정리 [제안]

현재 `items.yaml` 매핑의 문제를 표로 고정한다.

| 아이템 (`items.yaml`) | 현재 `avatar_part` | 현재 결과 | 제안 |
|---|---|---|---|
| `cloth_robe` (`250`) | `mage_robe` | 파란 마법사 로브 | 유지(또는 `traveler_robe` 신설 여부 결정) |
| `leather_vest` (`260`) | `archer_tunic` | 궁수 튜닉 | `leather_vest` 레시피 신설 또는 유지 명시 |
| `chainmail` (`270`) | `merchant_coat` **(오매핑)** | 붉은 상인 코트 | `chainmail_hauberk` 레시피(chain 재질) |
| `plate_armor` (`280`) | `knight_plate` | 판금 | 유지 |
| `knight_cape_gear` (`345`) | `knight_cape` | hybrid에서 **망토 사라짐** | `crimson_cloak` 또는 hybrid legacy blit |
| `traveler_pack` (`356`) | `traveler_pack` | hybrid에서 **가방 사라짐** | `pack` 변형(`pack_traveler`) 또는 legacy blit |
| `merchant_pack` (`366`) | `merchant_pack` | hybrid에서 사라짐 | `pack` 변형(`pack_merchant`) |
| `leather_boots_gear` (`377`) | 없음 | 외형 반영 0 | `leather_boots` recipe + `SyncAvatarFromEquipment` boots 반영 |
| `steel_greaves_gear` (`386`) | 없음 | 외형 반영 0 | `steel_greaves` recipe + boots 반영 |
| `iron_dagger` (`179`) | `merchant_dagger` | PNG 표시 | 유지(무기 PNG) |
| head 5종 (`291-342`) | 각 모자 PNG ID | 정상 | 유지 |

- `AvatarSpec`은 `Weapon/Back/Outfit/Headgear`만 있다. 신발/장갑을 아이템에서 구동하려면 ① `AvatarSpec`에 `Feet`/`Hands`(또는 `Gear map[string]string`)을 추가하고 `SyncAvatarFromEquipment`이 `BootsID`를 반영, ② `ResolveLoadoutFromAvatarSpec`/`resolveEquippedRecipes`가 이를 사용하도록 확장. 기존 저장 호환을 위해 빈 값이면 기존 동작.
- `SyncHeadSlotFromAvatar`(`inventory.go:157-169`)는 `ItemHead`의 `avatar_part`과 일치하는 첫 아이템을 찾는다. NPC 전용 모자(`bishop_mitre` 등)는 아이템이 없으므로 `headgear` 직접 지정 경로(NPC YAML)를 유지하고, `Appearance()`의 `Headgear` 매핑(`appearance.go:50-57`)에 신규 모자를 추가한다.

#### 3.6.4 누락 하의/신발 자동 파생 우선순위 [제안]

1. 명시 레시피(`miller_tunic_bottom`, `smith_apron_bottom`, `commoner_boots`, `tavern_overalls_bottom` 등) 추가 — P0/P1.
2. 미존재 시 상의 토큰 상속 기본 템플릿으로 폴백(런타임/베이크 동일 결과).
3. 최종 폴백은 기존 `drawOrganicShorts`/맨발 대신 "중립 바지/신발" 레시피로 채워 맨다리 노출 0. `previewproof` QA에 맨몸 노출 검사 추가.

### 3.7 NPC/컨텐츠 연결 [제안]

`docs/NPC_BODY_ENGINE_PLAN.md`(분기 `silverogic/npc-plan`)의 P0 요구는 이 엔진 개선의 **직접 수요**다.

| NPC/수요 | 필요한 파츠 | 이 엔진에서의 해결 |
|---|---|---|
| 선술집 주인/바텐더 (`tavern_keeper`, broad + brown full beard) | 베이지 멜빵 작업복 `tavern_overalls` (bib+straps), `commoner_boots` | v2 레시피(`pattern.bib`, `trims.bib/straps/buttons`, cloth weave, wear stained) + 바인딩. 전용 PNG 0 |
| 주교 (`bishop`) | 흰색 `bishop_robe`(alb/cassock) + 금 스트롤/자수, `bishop_mitre`, `chapel_pulpit` | `bishop_robe` v2 레시피(cloth ivory + gold stole) + 변형. `bishop_mitre`는 고유 실루엣이라 PNG/headgear 소켓(추후 절차화), `chapel_pulpit`은 prop 파이프라인 |
| 경비병 (`town_guard`) | `guard_uniform`, open helm/kettle hat, 방패 | `guard_uniform` v2 레시피 + 도시 변형 4종. open helm은 headgear PNG+`WearModeCap`(가칭)로 별도 |
| 대장장이 (`smith_bruno`) | `smith_apron_bottom`, 앞치마 형상 | `smith_apron`에 `trims.bib/lacing` + `smith_apron_bottom` 추가, `common_gloves`/`work_boots` |
| 방앗간지기 (`miller_thomas`) | `miller_tunic_bottom`, `walking_cane` | 하의 자동 파생/명시 레시피, `walking_cane`은 weapon PNG 추가(또는 `grip` 소켓 + 목재 절차 지팡이) |
| 일반 주민/농부/어부/귀족/거지 | `commoner_tunic`, `farmer_tunic`, `fisher_coat`, `noble_garb`, `ragged_tunic`, `commoner_boots` | 전부 v2 레시피로 작성, 마을/직업별 토큰·변형으로 파생. NPC YAML에는 `outfit` ID만 지정 |

- **NPC가 원샷 PNG 없이 새 의상을 얻는 절차**: ① `equipment_recipes.yaml`에 v2 레시피 추가 → ② (상의면) 하의/신발 바인딩 선언(또는 자동 파생) → ③ 코드 수정 0(바인딩 로드가 YAML에서 이뤄지면) → ④ `generate-gear -check` + `previewproof -preset gear -fail-on-anomaly` 통과 → ⑤ NPC YAML `avatar.outfit` 지정. 별도 PNG가 필요한 것은 고유 실루엣(모자/무기/방패/가방)과 소품(강단)뿐이다.
- **변형 연결**: `guard_uniform`의 도시별 변형은 `NPC_BODY_ENGINE_PLAN`의 지역 팔레트(alderbury 초록, eisenberg 철회색+주황, bruges 바다청+금색, winchester 진홍+금)와 동일 토큰을 사용해 NPC 기획과 엔진이 한 벌의 색 토큰을 공유한다.

---

## 4. 단계별 로드맵 (P0~P3)

> 공수 표기: S ≤ 0.5일, M ≈ 1~2일, L ≥ 3일(1인 기준). 의존성은 "선행 완료 후 시작 가능"을 뜻한다.

### P0 — 기반 정리와 계약 고정 (2~3일)

| ID | 작업 | 공수 | 의존 | 리스크/완화 | 검증·증명 |
|---|---|---|---|---|---|
| P0-1 | **통합 계약 버그 수정**: hybrid 분기 legacy back blit 누락, back/가방 `avatar_part`↔레시피 ID 정규화(또는 별칭 테이블), `SyncAvatarFromEquipment` boots 반영(+`AvatarSpec` 확장), `resolveEquippedRecipes` class switch를 데이터 바인딩으로 이전, `miller_tunic_bottom`/`smith_apron_bottom` YAML 추가, `captain_coat`/`smith_apron`/`miller_tunic` gloves/shoes 기본 바인딩 | M | 없음 | `AvatarSpec` 확장은 저장 호환 주의 → 빈 값은 기존 동작, 골든 저장 테스트. `paperdoll`/`preview_cpu` 수정은 `hat-side-assets`와 충돌 가능 → 최소 diff | 신규 `TestGearBindingsComplete`, `TestAvatarItemSyncBootsAndBack`, `TestEquippedCapeNotDropped`, `previewproof` 31+ 케이스 fail 0 |
| P0-2 | **GearRecipe v2 스키마 + 팔레트/머티리얼 라이브러리**: `recipes.go` 구조체 확장, `LoadGearRecipes` 검증(유니크/슬롯/토큰), `ui/material.go` 신규 토큰, `GearToken`/`GearPaletteEntries`, 기존 23개 레시피 토큰 치환(hex→토큰) | M | 없음(P0-1과 병렬 가능) | 기존 hex 색이 ui 토큰과 미세하게 달라 시각 변화 가능 → 기존 램프 값을 그대로 토큰 초기값으로 흡수. `ui/palette.go`는 수정 최소화하고 새 파일에 정의 | v2 파싱·하위호환 테스트, `palette_consistency_test` 확장(토큰 존재/명도 순서/순수 검정 0), 골든 픽셀 스냅샷(토큰 치환 전후 동일) |
| P0-3 | **자동화 골격**: `cmd/generate-gear` 신설(`-check`, `-out`, `-bodytypes`, `-dirs`, `-update-golden`), QA 러너(팔레트/프린지/커버리지), `catalog.json/md` 최소판, `testdata/gear_manifest.sha256`, `verify-assets`에 `VerifyGearPipeline` 연결, `previewproof -preset gear` 뼈대 | M | P0-2(스키마) | CI 시간 증가 → `-check`는 수 초 목표, 우선 balanced만 옵션 허용. 결정론 깨짐 → 전역 rand 금지, 정렬 고정 | 2회 실행 해시 동일, `-check` exit 0, 골든 불일치 시 exit 2 테스트 |
| P0-4 | **기준선 측정 문서화**: 현재 23개 레시피 톤 수/방향 차이/핏 메트릭을 `catalog.md`에 기록(P0 완료 시점 스냅샷) | S | P0-3 | 측정 기준 흔들림 → 문서에 측정 조건 명시 | `catalog.md` 커밋 또는 `-check` 출력 |

**P0 완료 기준**: 기존 테스트 전부 통과 + 신규 바인딩/스키마/결정론 테스트 통과 + `go run ./cmd/generate-gear -check` exit 0 + `previewproof` fail 0. **P0-1과 P0-2는 병렬 가능**, P0-3은 P0-2 이후.

### P1 — 레이어드 제너레이터 v1과 NPC P0 (4~6일)

| ID | 작업 | 공수 | 의존 | 리스크/완화 | 검증·증명 |
|---|---|---|---|---|---|
| P1-1 | **마스크/패스 구조 리팩터**: `gear_mask.go`, `gear_shading.go` — region 태그 마스크, `DirUp` 보정, 주름/ AO(천 계열·망토), 기존 6슬롯 불변식(핏/소켓) | L | P0 | 기존 레거시 레시피 시각 회귀 → v2만 새 패스 활성화, v1은 기존 드로잉 유지(이중 경로 아님, 패스 토글) | 4체형×4방향 핏/소켓 테스트, 기존 골든 유지(레거시), 신규 케이스 골든 |
| P1-2 | **재질 텍스처 4종 + 트림/패턴**: cloth(weave 3종), leather(grain), chainmail, steel(스페큘러), brass/gold, rivets/buttons/lacing/bib/straps/stole/emblem, 1셀 외곽선 `ColSpriteInk` 통일(실시간 경로 `paintOuterBlack` 대체) | L | P1-1 | 텍스처 과밀 → 72px 실루엣 가독성 QA로 상한, `scale` 기본값 보수화. 색 예산 초과 → 레이어 ≤32색 검사 | 재질 시그니처 테스트, 팔레트/프린지/순수검정 테스트, `gear_materials.png` 컨택트 시트 |
| P1-3 | **방향/체형/해상도 정책**: 뒷면 디자인(back_detail), `scale 5` 비정수 확대 제거(옵션 A: 256×320 정수 2×), `previewproof` 240/400 스테이지 정합 | M | P1-1 | 게임 내 400/240 UI 레이아웃과 다른 배율 → `render_policy` 규칙과 동일한 정수 배율만 사용 | `direction_too_similar` 0, 72/240/400 시트 회귀 없음, `viewport_scale_inconsistency` 0 |
| P1-4 | **레시피 업그레이드 + NPC P0**: 기존 23개에 재질/토큰 적용(우선 `knight_plate`, `archer_tunic`, `merchant_coat`, `mage_robe`, `scholar_robe`, `miller_tunic`, `smith_apron`, `captain_coat`), 신규 `tavern_overalls`, `bishop_robe`, `guard_uniform`(+도시 변형 4), `smith_apron_bottom`, `miller_tunic_bottom`, `commoner_boots`, `common_gloves` | L | P1-2, P0-1 | 색/실루엣 취향 이견 → 컨택트 시트로 사전 승인, 작업 순서 분할 | `gear_npc_p0.png`, `gear_directions.png`, `gear_bodytypes.png`, QA fail 0, `previewproof -preset gear` NPC 케이스 |
| P1-5 | **previewproof gear 프리셋 완성**: `cmd/previewproof/gear_cases.go` 신규, NPC P0/클래스/방향/체형/경계 케이스 자동 생성, README 갱신(별도 커밋) | M | P1-4 | `main.go` 수정 최소화(새 파일+1줄 분기) | `go run ./cmd/previewproof -preset gear -fail-on-anomaly` exit 0, `qa-report.md`에 gear/npc 카테고리 |

**P1 완료 기준**: v2 레시피 전부 품질 바(§2.1) 통과, NPC P0 4종 컨택트 시트, `previewproof -preset gear` fail 0, `generate-gear -check` 통과. **P1-1/P1-2와 P1-4 데이터 작성은 스키마 확정 후 일부 병렬 가능**(단, P1-4 최종 검증은 P1-2 이후).

### P2 — 변형·자동화 완성·레거시 정리 (4~6일)

| ID | 작업 | 공수 | 의존 | 리스크/완화 | 검증·증명 |
|---|---|---|---|---|---|
| P2-1 | **변형 매트릭스**: tier/지역/마모/엠블럼 변형 해석·예산 상한·ID 규칙, `gear_variants.png`, NPC/아이템 바인딩에 변형 연결 | M | P1-4 | 조합 폭발 → 명시 변형만, 레시피당 ≤12·전체 ≤300 테스트. 품질 편차 → 변형도 동일 QA | `TestGearVariantBudget`, 변형 시트, `catalog.json` 변형 목록 |
| P2-2 | **자동화 파이프라인 완성**: 전체 QA 코드(§3.4.2), 컨택트 시트 자동화(방향/체형/재질/변형/NPC), `catalog.md`(레시피·토큰·메트릭·QA), `manifest` 골든, `generate-assets -generate-gear` 위임, `verify-assets` 정리 | M | P0-3, P1 | 카탈로그가 코드와 어긋남 → 파이프라인이 생성해 커밋(또는 -check에서 diff). 빌드 시간 → 병렬화 | `generate-gear -check` 2회 동일, `catalog` 해시 고정, `verify-assets` 통과 |
| P2-3 | **레거시 PNG 마이그레이션/정리**: outfit PNG 8종 제거(레시피 대체 확인 후), back/가방 변형 또는 PNG 정책 확정, `walking_cane` PNG 추가, `qa_test.go` 임베드 목록 갱신 | M | P1-4, P2-2 | 코드/테스트/임베드 목록 동시 수정 충돌 → 별도 작은 커밋, remove 전 1단계 호환 기간 | `go test ./...`, `previewproof` fail 0, `assetsFS` 목록 테스트 |
| P2-4 | **CI 게이트**: `.github/workflows/release.yml`에 `generate-gear -check` + `previewproof -preset gear` 추가, (권장) PR용 경량 워크플로 | S/M | P2-2 | CI 시간/플레이키 → 결정론 보장, 타임아웃 로그 | CI에서 게이트 통과/의도적 위반 시 실패 확인 |
| P2-5 | **인벤토리 아이콘 프로토타입(선택)**: 레이어 bbox 크롭→아이콘 생성, `items.yaml` 아이콘 참조 또는 런타임 생성 | M | P2-2 | UI 변경 범위 확대 → 아이콘 없는 기존 텍스트 태그 폴백 유지 | 아이콘 시트, 인벤토리 스크린샷(별도 증명) |

**P2 완료 기준**: `generate-gear -all` 한 번으로 전 산출물 생성, CI 게이트 동작, 변형 시트/카탈로그 검수 통과, 레거시 outfit PNG 정리 완료.

### P3 — 고도화 (5일+)

| ID | 작업 | 공수 | 의존 | 리스크/완화 | 검증 |
|---|---|---|---|---|---|
| P3-1 | **고해상도 디테일 모드(옵션 B)**: `DetailScale` 캔버스(128×160→320×400)에서 1px 재질/자수/리벳, 240/400 뷰 전용 | L | P1-3 | 렌더 성능/메모리, 72px와 디자인 이질감 → 디테일은 1px 장식만 추가, 실루엣/팔레트 동일 | 상세 뷰 시트, 벤치마크, 72px 회귀 0 |
| P3-2 | **고유 실루엣 절차화**: `bishop_mitre`, open helm/kettle hat, 방패, 지팡이/곡괭이 등 headgear/weapon 절차 레이어(기존 PNG 피팅과 공존) | L | P1-2 | 기존 PNG 소켓/클립 규칙과 충돌 → `LookupHeadWearable` 규칙 재사용, Cap 클립 테스트 필수 | 4방향/체형/모자 클립 QA, `headgear` 시트 |
| P3-3 | **NPC 확장 의상 대량 생산**: `commoner_tunic`, `farmer_tunic`, `fisher_coat`, `noble_garb`, `ragged_tunic`, `priest_robe`, `common_gloves`, `work_boots` 등 + 주민 시드 변형 | L | P2-1 | 품질 균일성 → 템플릿/토큰 재사용, 변형 예산 준수 | NPC 로스터 시트, QA |
| P3-4 | **런타임 캐시/성능 최적화**: 변형 ID 캐시 키, LRU(현재 512 초과 시 전체 clear, `paperdoll.go:203-205`), 프리베이크 임베드 옵션 검토 | M | P3-1 | 캐시 버그(깜빡임/오배열) → 키/해시 테스트, 벤치마크 | 60fps 벤치마크/메모리 상한 |

**권장 시작 순서**: P0-1 → P0-2 → P0-3 → (P1-1 ∥ P1-4 초안) → P1-2 → P1-3 → P1-4 완료 → P1-5 → P2-1/P2-2 → P2-3/P2-4 → P3.

---

## 5. 머지/충돌 리스크

### 5.1 활성 브랜치가 건드리는 파일 (merge-base 기준)

각 브랜치의 merge-base(공통 조상)에서 갈라진 실제 변경 파일만 정리했다. 일부 구브랜치는 베이스가 오래되어(`8d33c02`, `7a8d8b7`, `43e5b3a`) 리베이스 시 큰 diff가 나지만, 아래는 그 브랜치가 **고유하게 수정한** 파일이다.

| 브랜치 | 베이스 | 고유 변경 파일(관련 파일 위주) | 이 계획과의 충돌 위험 |
|---|---|---|---|
| `silverogic/hat-side-assets` | `8d33c02` | **신규**: `cmd/generate-hat-side/`, `cmd/hatsideproof/`, `internal/gfx/headgear_side*.go`, `head/*_side.png` / **수정**: `internal/gfx/paperdoll.go`, `internal/gfx/preview_cpu.go`, `internal/gfx/wearable.go` | **높음**: 컴포지션/웨어러블 수정 시 직접 충돌. 새 파일 다수라 신규 파일은 병합 쉬움 |
| `silverogic/hat-worn-fix` | `506bf83` | `internal/gfx/wearable.go`, `head/*.png` 5개 | 높음(웨어러블) |
| `silverogic/wp-1-optimize-render` | `8d33c02` | `internal/gfx/paperdoll.go` | 중간(paperdoll 최소 수정) |
| `silverogic/wp-2-previewproof-render` | `8d33c02` | `cmd/previewproof/{README,main,main_test,qa,sheet}.go` | **높음**(previewproof 수정). gear 케이스는 **새 파일** `gear_cases.go`로 분리해 충돌 최소화 |
| `silverogic/wp-3-unify-palette` | `8d33c02` | `internal/ui/palette.go`, `internal/gfx/palette_consistency_test.go`, `docs/WP-3_PALETTE.md` | **높음**(팔레트). 신규 토큰은 **새 파일 `internal/ui/material.go`**에 두고 `palette.go`는 수정 최소 |
| `silverogic/jawfish-bodyfit` | `7a8d8b7` | `internal/gfx/character_spec.go`, `internal/gfx/gear_generator.go`, `internal/gfx/paperdoll.go` | **매우 높음**(제너레이터/스펙) — 먼저 머지/정리 후 이 작업 rebase 필요 |
| `silverogic/knight-followup` | `8d33c02` | `internal/data/items.yaml`, `internal/game/appearance_test.go` | 중간(`items.yaml` 수정 — P0-1과 겹침) |
| `silverogic/knight-sword-fix` | `8d33c02` | 신규 `internal/game/knight_armory_test.go`, `internal/gfx/knight_armory_visibility_test.go` | 낮음(신규 테스트 파일) |
| `silverogic/npc-plan` | `9ceaf95` | 신규 `docs/NPC_BODY_ENGINE_PLAN.md`만 | 낮음(문서만). 내용 의존(요구사항) |
| `silverogic/sprat`, `interior-improve`, `building-p1`, `chapel-plan`, `tavern-expand`, `town-bench`, `sit-plan` | `43e5b3a` | `docs/HOUSE_ASSET_PLAN.md`, `docs/CHAPEL_REDESIGN_PLAN.md`, 내부/건물/앱 코드(`app.go`, `assets.go`, `mapview.go` 등). 관련 캐릭터 파일은 고유 변경 목록에 없음 | 낮음~중간(파일 직접 겹침은 적지만 `app.go`/`assets.go` 공유 및 구베이스 리베이스 비용). `previewproof`/`palette` 수정은 간접 충돌 |
| `silverogic/wp7-motion` / `knight-sword-qa` | 구베이스 | 현재 고유 커밋 0 (병합/정리 필요) | 낮음(정리 대상) |

> 참고: `9ceaf95` 대비 diff로 보면 `hat-side-assets`·`wp-1`·`wp-2`·`wp-3` 등은 `hair_beard_art.go` 삭제, `body_eye_test.go` 삭제 같은 큰 차이가 보이는데, 이는 브랜치 고유 변경이 아니라 **베이스가 오래되어 506bf83/9ceaf95 스냅샷을 포함하지 않기 때문**이다. 머지 전 각 브랜치를 최신 베이스로 리베이스해야 한다.

### 5.2 충돌 최소화 전략 [제안]

1. **새 파일 우선(가장 중요)**
   - `internal/gfx/gear_mask.go`, `gear_shading.go`, `gear_material.go`, `gear_trim.go`, `gear_pipeline.go`
   - `internal/ui/material.go` (팔레트 토큰; `palette.go` 수정 회피)
   - `cmd/generate-gear/` (신규 명령; `generate-assets/main.go` 수정 회피)
   - `cmd/previewproof/gear_cases.go` (신규 케이스; `main.go`/`qa.go` 수정 최소)
   - `internal/data/equipment_bindings.yaml`(또는 `equipment_recipes.yaml` 내 `outfits:` 섹션) + `recipes.go` 확장
   - 테스트: `internal/gfx/gear_v2_test.go`, `gear_palette_test.go`, `gear_fit_test.go` 등 신규 파일
2. **공유 파일은 작은 커밋으로 분리**
   - `equipment_recipes.yaml`: P0 토큰 치환 커밋 / P1 기존 23개 업그레이드 커밋 / P1 NPC 신규 레시피 커밋을 분리해 리뷰·충돌 범위 축소. 한 번에 전면 재작성 금지.
   - `gear_generator.go`: P0-1 바인딩 수정과 P1 패스 분리를 분리. 새 로직은 새 파일에 두고 `gear_generator.go`는 호출점만 연결.
   - `recipes.go`: 구조체 확장 1커밋, 검증 로직 1커밋.
   - `preview_cpu.go`/`paperdoll.go`/`wearable.go`: P0-1 버그 수정만 최소 수정하고, `hat-side-assets`/`hat-worn-fix`/`wp-1`과는 **머지 순서를 합의**(가능하면 그쪽을 먼저 머지하고 이 작업이 리베이스).
   - `palette.go`/`palette_consistency_test.go`: `wp-3-unify-palette`와 겹치므로 이 작업에서는 `material.go` 신규 파일과 별도 테스트 파일만 사용. `palette.go`에 토큰 등록이 꼭 필요하면 1개 커밋으로 최소 추가.
   - `items.yaml`: `knight-followup`과 충돌하므로 P0-1의 아이템 매핑 수정은 한 커밋에 모으고, 머지 타이밍을 조율.
   - `cmd/previewproof/main.go`/`qa.go`: `wp-2-previewproof-render`와 겹침. 신규 QA 코드/케이스는 새 파일에 두고 `main.go`에는 프리셋 분기 1곳만 추가.
   - `.github/workflows/release.yml`: P2에서 1개 커밋.
   - `qa_test.go`: 기존 검사 목록 확장은 마이그레이션(P2-3) 시점의 별도 커밋으로 미룸.
3. **문서/의존 순서**
   - 이 문서(`docs/EQUIPMENT_ASSET_ENGINE_PLAN.md`)는 신규 파일이라 충돌 없음.
   - `docs/NPC_BODY_ENGINE_PLAN.md`(npc-plan)의 P0 요구를 P1 레시피 목록의 입력으로 사용하고, 두 문서가 같은 토큰/ID(`tavern_overalls`, `bishop_robe`, `guard_uniform`, `bishop_mitre`, `smith_apron_bottom`, `miller_tunic_bottom`, `commoner_boots`)를 쓰도록 맞춘다.
4. **머지 순서 권장**
   1) `npc-plan` 문서(이미 base 동일) → 2) 이 문서 → 3) P0-1/P0-2(작은 공유 파일 커밋) → 4) `hat-side-assets`/`hat-worn-fix`/`wp-1`/`wp-2`/`wp-3` 중 해당 공유 파일을 먼저 건드리는 브랜치를 정리·머지하거나 rebase 후 P1 진행 → 5) `jawfish-bodyfit`은 `gear_generator.go`/`character_spec.go`를 직접 건드리므로 **P1 착수 전에 처리 방향 결정**(흡수 또는 폐기) → 6) P1/P2.
5. **사전 체크 명령**
   ```powershell
   git diff --name-only (git merge-base HEAD <branch>) <branch>   # 브랜치 고유 변경 파일 확인
   git log --oneline (git merge-base HEAD <branch>)..<branch>     # 브랜치 고유 커밋 확인
   ```

---

## 6. 부록

### 6.1 제안 파일 맵 (신규/수정)

| 구분 | 파일 | 내용 |
|---|---|---|
| 신규 | `internal/ui/material.go` | 재질/토큰 `MaterialRamp`, `GearToken`, `GearPaletteEntries`, 도시 토큰 |
| 신규 | `internal/data/equipment_bindings.yaml` + `bindings.go` | outfit→slot/bottom/gloves/shoes/wearable 바인딩(하드코딩 switch 대체) |
| 신규 | `internal/gfx/gear_mask.go` | region 태그 마스크/실루엣 템플릿 |
| 신규 | `internal/gfx/gear_shading.go` | 3~5톤, 주름장, AO, DirUp 보정 |
| 신규 | `internal/gfx/gear_material.go` | cloth/leather/chain/steel/brass 텍스처 |
| 신규 | `internal/gfx/gear_trim.go` | 트림/리벳/단추/멜빵/자수/문장 |
| 신규 | `internal/gfx/gear_pipeline.go` | 매트릭스 렌더, QA, 카탈로그/매니페스트, 변형 해석 |
| 신규 | `cmd/generate-gear/main.go` | 원커맨드 파이프라인 (`-check`, `-out`, `-sheet`, `-catalog`, `-update-golden`) |
| 신규 | `cmd/previewproof/gear_cases.go` | gear/NPC 프리셋 케이스 |
| 신규 | `internal/gfx/gear_v2_test.go` 등 | 스키마/결정론/골든/핏/방향/재질/팔레트 테스트 |
| 수정(소량) | `internal/data/recipes.go` | `GearRecipe` v2 필드 + 검증 |
| 수정(데이터) | `internal/data/equipment_recipes.yaml` | 토큰 치환 + v2 속성 + NPC P0 레시피 |
| 수정(소량) | `internal/gfx/gear_generator.go` | 패스 호출 연결, `paintOuterBlack` 규칙 통일, 바인딩 사용 |
| 수정(소량) | `internal/gfx/preview_cpu.go`, `paperdoll.go`, `wearable.go` | hybrid legacy back, 바인딩 파생, 캐시 키 |
| 수정(소량) | `internal/game/inventory.go` | boots/gloves 반영, 아이템 매핑 |
| 수정(소량) | `cmd/verify-assets/main.go`, `cmd/previewproof/main.go`, `cmd/generate-assets/main.go` | 연결/위임 |
| 수정(소량) | `internal/gfx/qa_test.go`, `palette_consistency_test.go` | 절차 레이어/토큰 검사 |
| 수정(CI) | `.github/workflows/release.yml` | `generate-gear -check` + `previewproof -preset gear` |
| 정리 | `internal/gfx/assets/sprites/paperdoll/outfit/*.png` | 레시피 대체 확인 후 제거(P2-3, 별도 커밋) |

### 6.2 검증 명령 치트시트 (현재/제안)

```powershell
# 현재 존재하는 명령 [현재 코드]
go test -count=1 ./...
go build ./...
go run ./cmd/verify-assets
go run ./cmd/generate-assets -generate-gear test-assets/gear -bodytype all
go run ./cmd/previewproof -out proof/viewport-preview -preset full -fail-on-anomaly

# 제안 명령 [제안]
go run ./cmd/generate-gear -check                            # QA+골든 검증, 파일 미기록
go run ./cmd/generate-gear -out proof/gear -bodytypes all    # PNG/시트/카탈로그 생성
go run ./cmd/previewproof -out proof/viewport-preview -preset gear -fail-on-anomaly
go test -count=2 ./internal/gfx -run 'Gear|Equipment'
```

### 6.3 용어

| 용어 | 의미 |
|---|---|
| 6슬롯 | `top`, `bottom`, `full_body`, `gloves`, `shoes`, `cape` — 절차 레시피 대상(`wearable.go:5-19`) |
| 4실루엣 슬롯 | `hat`, `one_hand_weapon`, `two_hand_weapon`, `shield` — 고유 실루엣 PNG 소켓 부착 |
| 논리 셀 | 128×160 캔버스에서 2×2 실제 픽셀(= 64×80 격자 1칸). `portrait.scale=2` |
| 토큰 | `ui` 팔레트 라이브러리의 이름 있는 ToneRamp/색 |
| 변형(variant) | 정규 레시피의 토큰/마모만 바꾼 파생 ID |

### 6.4 근거 코드 인덱스 (이 문서에서 인용한 주요 위치)

- 레시피: `internal/data/recipes.go:16-56`, `internal/data/equipment_recipes.yaml:1-199`
- 아이템/아바타: `internal/data/loader.go:83-99,171-189,219-274`, `internal/data/appearance.go:4-59`, `internal/data/items.yaml:178-413`, `internal/data/npcs.yaml:1-86`, `internal/data/world.yaml:1-242`
- 게임 연동: `internal/game/inventory.go:9-51,96-117,135-209`
- 절차 장비: `internal/gfx/gear_generator.go:15-621`
- 바디/포즈: `internal/gfx/body_pose.go:12-55,105,278-279,445-641,647-740,861`
- 스펙/웨어러블: `internal/gfx/character_spec.go:5-215`, `internal/gfx/wearable.go:5-378`
- 컴포지션/프리뷰: `internal/gfx/preview_cpu.go:84-516`, `internal/gfx/paperdoll.go:25-544`
- 에셋/임베드: `internal/gfx/assets.go:15-220`, `internal/gfx/hair_beard_generator.go:15-300`
- 팔레트: `internal/ui/palette.go:6-449`, `internal/ui/palette_test.go`
- 렌더 정책: `internal/gfx/render_policy.go:11-107`
- 테스트: `internal/gfx/gear_generator_test.go:1-83`, `internal/gfx/qa_test.go:1-768`, `internal/gfx/palette_consistency_test.go:1-60`, `internal/gfx/hair_beard_generator_test.go:52-80`
- CLI/CI: `cmd/generate-assets/main.go:16-138`, `cmd/verify-assets/main.go:13-143`, `cmd/previewproof/main.go:49-486`, `cmd/previewproof/qa.go:15-509`, `cmd/previewproof/sheet.go:30-359`, `cmd/previewproof/README.md:1-36`, `.github/workflows/release.yml`
- 문서: `docs/STANDARDIZATION.md`, `docs/REFACTORING_WORKPLAN.md:222-298`, `docs/character-redesign-ko.md`
- 분기 참조(이 워크트리 밖): `silverogic/npc-plan:docs/NPC_BODY_ENGINE_PLAN.md`
