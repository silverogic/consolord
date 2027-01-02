# Consolord NPC Body 엔진 기획서

**기준 워크트리**: `silverogic/npc-plan` (분기 기준 `9ceaf95`, `silverogic/eye-round`)
**기준 베이스**: `main` `8d33c02` + `7a8d8b7` 스냅샷 + `hair-beard-v2` `506bf83` + `eye-round` `9ceaf95`
**문서 상태**: 기획서(提案). 이 문서에 적힌 신규 구조·파일·ID 중 **[제안]** 표시는 아직 코드에 없습니다. 아래의 **[현재 코드]** 내용만 실제 코드에서 확인한 사실입니다.

> 표기 규칙
> - **[현재 코드]**: 이 워크트리에 실제로 존재하고 동작하는 내용.
> - **[제안]**: NPC body 엔진을 위해 새로 설계하는 내용(미구현).
> - **[갭/에셋 TODO]**: 현재 엔진에 필요한 파츠/레시피/에셋이 없어 추가 제작이 필요한 내용.

---

## 0. 요약 (한 장)

NPC를 플레이어와 **다른 렌더러로 새로 만들지 않는다.** 현재 플레이어 캐릭터는 `AvatarSpec` → `CharacterSpec` → 128×160 절차적/레이어드 body 파이프라인으로 렌더링되며, 이 파이프라인은 이미 `PaperDollRenderer`/`CharacterRenderer` 인터페이스 뒤에 있습니다. NPC도 같은 `AvatarSpec`·`CharacterSpec`·`HumanoidMotion`을 쓰되, 그 위에 **NPC 전용 정의 계층(`NpcSpec`)**, **결정론적 외형 생성기(역할 프리셋 + 시드 변형)**, **NPC 배치/일정/상호작용 연결**, **NPC 전용 캐시/프리베이크**만 추가하는 것이 핵심입니다.

권장 아키텍처 요약:

1. **단일 body 엔진 재사용**: NPC 외형은 `data.AvatarSpec`을 그대로 사용하고, `GetSpecForBodyType`/`FittingOffsetsFor`/`RenderAvatarCPU`/`PaperDollComposer`/`HumanoidMotion`을 공유한다.
2. **정의와 표현 분리**: NPC 고유 필드(id, role_key, city, seed, placement, schedule, services, dialogue hooks, variants)는 `NpcSpec`에 두고, 외형은 `AvatarSpec`으로 해석(resolve)한다.
3. **결정론**: `id + role_key + city_id` 해시(또는 명시 seed)로 외형을 재현 가능하게 생성한다. 맵 순회/시간/전역 RNG를 금지한다.
4. **점진적 적용**: P0에서 **선술집 주인/바텐더**(건장한 체격 + 갈색 수염 + 베이지색 멜빵 한벌옷)와 **성당 주교(bishop)**(흰색 한 벌옷 + 흰색 주교모자 + 강단 위 배치)를 첫 구체 프리셋으로 고정하고, 부족한 멜빵복/흰 로브/주교모자/강단 에셋을 먼저 해결한다. 이후 P1에서 런타임 통합, P2에서 역할 로스터/도시 변형, P3에서 일정/순찰/아이 체형 등을 다룬다.

**P0 첫 사례(오너 요구)**:
- **선술집 주인/바텐더**: `body_type: broad`, `beard: full` + `beard_color: brown`(현재 엔진의 "갈색 수염" 표현), `outfit: tavern_overalls`(신규 베이지색 멜빵 한벌옷)로 고정한다. 현재 코드에 `overalls` 계열 outfit/레시피/PNG는 **없으므로** P0에 신규 레시피+생성기 확장(또는 PNG 레이어)이 필수다(§3.4, §5, 부록 A).
- **성당(교회) 주교(bishop)**: `outfit: bishop_robe`(신규 흰색 한 벌옷/alb·cassock), `headgear: bishop_mitre`(신규 흰색 주교모자)로 고정하고, 성당 내부 강단(pulpit/dais) 위에서 `DirDown`으로 신도석을 바라보게 배치한다. 현재 코드에 흰 로브/주교모자/강단 프랍/엘리베이션 배치가 **없으므로** P0에 신규 레시피·PNG·프랍·배치 처리가 필요하다(§3.4, §3.6, §5, 부록 A.4).

---

## 1. 현재 body 엔진 자산 조사 **[현재 코드]**

### 1.1 전체 파이프라인 (as-is)

```text
[정의/데이터]
 classes.yaml / items.yaml / npcs.yaml / 장비 장착 상태
        │
        ▼
 AvatarSpec (internal/data/loader.go:171-189)
   + AvatarSpec.Appearance() (internal/data/appearance.go:4-59)  ← 레거시 Face/Head 정규화
        │
        ├── CharacterSpec = GetSpecForBodyType(BodyType) (internal/gfx/character_spec.go:199-210)
        │      128×160 캔버스, 4체형, 소켓(TopY/BrowLineY/NeckY/HipY/Hand/Face/Foot/Cape)
        │
        ├── FittingOffsetsFor(spec, dir) (internal/gfx/wearable.go:284-341)
        │      레거시 128×160 파츠를 2.7등신 소켓에 맞추는 스케일/오프셋
        │
        ├── MotionPose (internal/gfx/motion.go:58-72) ← HumanoidMotion.Pose (motion.go:345-417)
        │
        ▼
 CharacterRenderer.Render(pose) (motion.go:87-89; PaperDollRenderer: paperdoll.go:92-103)
        │
        ▼
 PaperDollComposer.ComposePose(spec, pose, fallbackClassID) (paperdoll.go:154-420)
   ├─ (A) fallbackClassID == "base" → basePoseSprite()/fallbackHDSprite()
   ├─ (B) useUnifiedCPU (paperdoll.go:180-185)
   │      → RenderAvatarCPU(spec, pose, 2) (preview_cpu.go:84-138)
   │         → isBareBase ? BaseMotionImageForBody : composePaperDollCPU (preview_cpu.go:140-372)
   │            → BaseMotionImageForBody = baseFrameForSpec (body_pose.go:647-710, drawHead:861+)
   │            → RenderEquippedBodyCPU (gear_generator.go:460-576)  ← YAML GearRecipe 6슬롯
   │            → RenderFaceLayerCPU / RenderBeardLayerCPU / RenderHairLayerCPU (hair_beard_generator.go:110/128/150)
   │            → 레거시 PNG(face/head/outfit/back/weapon) 합성
   │      → 결과를 *ebiten.Image로 변환 후 hyb 캐시에 저장 (paperdoll.go:196-214)
   ├─ (C) HasModularBody() → BaseSheet + paperdoll PNG 레이어 GPU 합성 (paperdoll.go:217-417)
   └─ (D) fallbackHDSprite (paperdoll.go:422-459): 클래스 HD 스프라이트로 폴백
        │
        ▼
 표시 경로
   - 탐험 72px: app.go drawExplore drawList (app.go:1031, 1274 y-sort, 1334 nightFx)
   - 생성 400px: app.go drawCreation (786) / snapIntegerUpscale(400, sh) (869)
   - 전투 240px: app.go snapPixelScale(240.0, sh, true) (1887)
   - 인벤토리: inventory_ui.go 168px 박스 + Q/E 4방향
   - 증명/QA: cmd/previewproof (72 / 240 / 400), cmd/basemotionproof
```

### 1.2 캐릭터 정의: `CharacterSpec`, `AvatarSpec`

- **`CharacterSpec`** — `internal/gfx/character_spec.go:5-47`
  - 단일 기준: `CanvasWidth=128`, `CanvasHeight=160`, `DisplayScale=2`, `HeadHeight=45`, `TorsoHeight=48`, `LegsHeight=31`, `TotalBodyHeight=124`, `BodyRatio=2.7`, `HeadWidth=46`.
  - `BodySockets` (wearable.go:225-236): `TopY=27`, `BrowLineY=48`, `NeckY=72`, `HipY=116`, `HandX=82`, `HandY=112`, `OffHandX=46`, `OffHandY=112`, `FootY=155`, `CapeNeckY=72`.
  - 4체형: `AllBodyTypes = {"balanced","compact","broad","tall"}` (character_spec.go:50). 각 체형은 `CompactCharacterSpec`(137-154), `BroadCharacterSpec`(157-175), `TallCharacterSpec`(178-196)로 수치만 다르게 생성되고 `applyBodyTypeSockets`(108-134)가 소켓 y/hand를 재계산한다. `Compact`는 2.5등신, `Balanced` 2.7, `Tall` 3.0, `Broad`는 어깨 1.24배.
  - 애니메이션 메타: `WalkFrameCount=8`, `RunFrameCount=8`, `IdleFrameCount=1`.
- **`AvatarSpec`** — `internal/data/loader.go:171-189`
  - 필드: `BodyType, FaceShape, Eyes, Brows, Expression, Beard, BeardColor, Eyewear, HairStyle, Headgear, Skin, Back, Outfit, Face, Head, HairColor, Weapon`.
  - **`AvatarSpec.Appearance()`** — `internal/data/appearance.go:4-59`: 레거시 `Face`/`Head` 값을 새 필드로 해석한다.
    - `Face`의 `determined/cheerful/hurt/blink` → `Expression`; `white_beard/brown_beard` → `Beard=full` + `BeardColor=silver/brown`; `mustache` → `Beard=mustache`; `spectacles` → `Eyewear=spectacles`.
    - `Head`가 머리 스타일이면 `HairStyle`, 모자면 `Headgear`로 매핑. `short_brown`/`short_cut` → `short`, `long_wave` → `long_wavy`, `curly` → `curly_messy`.
  - **주의 [현재 코드]**: `FaceShape`, `Eyes`, `Brows`는 스타일링 UI(`styling.go`)와 `AvatarSpec`에 저장되지만, 현재 절차적 렌더 경로(`composePaperDollCPU`/`RenderFaceLayerCPU`)는 `Expression`(와 `Face` 폴백), `Beard`, `Eyewear`, `HairStyle`, `Headgear`, `Skin`, `Outfit`, `Back`, `Weapon`, `HairColor`만 실제 픽셀에 반영한다. `FaceShape/Eyes/Brows`는 현재 픽셀 효과가 없다(§3.1에서 NPC 프리셋은 실제 렌더되는 필드만 사용).

### 1.3 지원 ID 목록 (코드 기준 실제 값) **[현재 코드]**

| 분류 | 지원 값 (ID) | 코드 근거 |
|---|---|---|
| BodyType | `balanced`, `compact`, `broad`, `tall` | `character_spec.go:50`, 199-210 |
| Skin | `warm`, `light`, `tan`, `bronze` | `app.go:29` `customSkins`, `ui/palette.go` `SkinToneRamp/SkinColorScale` |
| HairStyle | `short_spiky`, `short`, `long_wavy`, `curly_messy`, `slicked_back`, `parted`, `ponytail`, `bald` (별칭: `short_cut`, `short_brown`, `long_wave`, `curly`) | `hair_beard_generator.go:15-37` |
| HairColor | `brown`, `black`, `blonde`, `silver`, `auburn` (`""`/`match`은 brown/기본 처리) | `app.go:32`, `hair_beard_generator.go:52-58`, `ui/palette.go:244-258` |
| Beard | `none`, `mustache`, `sideburns`, `full`, `long`, `white_beard`, `brown_beard`, `short`(렌더 허용) | `hair_beard_generator.go:39`, `hair_beard_art.go:1579+` (`renderBeardArt` switch) |
| BeardColor | `match`, `silver`, `black`, `brown`, `blonde`, `auburn` | `styling.go:23`, `hair_beard_art.go:1579+` |
| Expression / Face | `calm`, `determined`, `cheerful` (`Face` 레거시: `white_beard`, `brown_beard`, `mustache`, `spectacles`) | `hair_beard_generator.go:42,150-229`, `appearance.go:11-36` |
| Eyewear | `none`, `spectacles` | `hair_beard_generator.go:150-229`, `styling.go:22` |
| Headgear/Head | 머리 없음/`bald`, `straw_hat`, `iron_helm`, `ranger_hood`, `tricorn_hat`, `wizard_hat`, `scholar_cap` | `wearable.go:355-366`, `app.go:31`, `assets/sprites/paperdoll/head/` |
| Outfit (레시피+PNG) | `knight_plate`, `archer_tunic`, `merchant_coat`, `mage_robe`, `scholar_robe`, `miller_tunic`, `smith_apron`, `captain_coat` | `equipment_recipes.yaml:7-199`, `assets/sprites/paperdoll/outfit/`, `paperdoll.go:486+`, `qa_test.go:566-590` |
| Back/Cape | 레시피: `crimson_cloak`, `green_cloak`, `blue_cloak`, `pack`; 레거시 PNG: `knight_cape`, `merchant_pack`, `traveler_pack` (+`_up`) | `equipment_recipes.yaml:39,78,117,149`, `assets/sprites/paperdoll/back/` |
| Weapon/Prop (PNG) | `knight_sword`, `archer_bow`, `merchant_dagger`, `mage_staff`, `wheat_sack`, `forge_hammer`, `spyglass`, `tome` (+ grip PNG: `grip`, `grip_leather`, `grip_steel`) | `assets/sprites/paperdoll/weapon/`, `qa_test.go:578` |
| Facing | `DirRight`(기본), `DirLeft`(미러), `DirDown`, `DirUp` | `wearable.go:186-207` |

**렌더되지 않는/누락된 ID (현재 코드에서 확인한 갭)**
- `walking_cane`: `npcs.yaml:16`의 `miller_thomas`와 `previewproof`의 `edge_elder_cane`이 참조하지만 `assets/sprites/paperdoll/weapon/`에 PNG가 없다 → 렌더 시 조용히 무시된다. **[갭/에셋 TODO]**
- `miller_tunic`, `smith_apron`: `equipment_recipes.yaml`에 `top` 레시피만 있고 `*_bottom`이 없다. `resolveEquippedRecipes`(gear_generator.go:414-458)는 `LookupOutfitSlot`이 `SlotTop`을 반환하면 `<outfit>_bottom`을 찾고, `miller_tunic`/`smith_apron`은 클래스용 gloves/shoes 매핑에도 없다 → 해당 NPC는 하의/신발이 비어 맨다리·맨발로 렌더된다. **[현재 코드의 결함/갭]**
- `iron_helm`은 `WearModeFullHelm` + `HideHeadBase`라서 얼굴/수염이 완전히 가려진다(`wearable.go:357-358`). 얼굴이 보이는 경비병용 open helm/kettle hat은 없다. **[갭]**
- `overalls`/`멜빵` 계열 outfit, 레시피, `bib`/`straps` 속성, PNG는 어디에도 없다. **[갭/에셋 TODO]**
- **흰색 한 벌옷(white robe/alb/cassock)과 주교모자(mitre/miter)는 없다.** 현재 robe 레시피는 `mage_robe`(파란색 `primary_ramp: [0x202D56,0x354F8C,0x5D82C4]`, `equipment_recipes.yaml:124-135`), `scholar_robe`(갈색 `[0x4A2B26,0x7A473C,0xAC6E5C]`, `157-166`), `captain_coat`(남색, `190-199`)뿐이고 흰색/아이보리 램프 로브는 없다. 헤드기어는 `straw_hat`, `iron_helm`, `ranger_hood`, `tricorn_hat`, `wizard_hat`(뾰족 모자), `scholar_cap`(납작 캡)뿐이며 `mitre`/`miter`/`bishop` 문자열은 코드·에셋·로케일 어디에도 없다. `white_beard`는 수염 전용이고 흰 로브가 아니다. **[갭/에셋 TODO]**
- 강단(pulpit)/단상(dais) 프랍, 촛대/제단 외 성직자용 소품, 엘리베이션 배치 필드도 없다(`chapelInteriorRows`에는 `K` 제단/카운터, `p` 신도석, `L` 촛대, `f` 성수반만 있음; `ui/mapview.go:496-527`). **[갭/에셋 TODO]**
- 사제 전용 의상, 경비병 제복(가벼운 갑옷/서코트), 귀족 예복, 어부 작업복, 거지 누더기, 아이 체형/의상, 방패, 창/미늘창, 지게/쟁기/낚싯대/머그잔/걸레/빗자루, 주교 지팡이(crosier) 같은 NPC 소품은 없다. **[갭]**

### 1.4 절차적 레이어·컴포저 상세

- **베이스 바디**: `internal/gfx/body_pose.go`
  - `solveBodyForSpec`(105-260): `MotionIdle/Walk/Run/Attack/Sit/Bow/Pull/Supine` 자세를 관절 체인으로 계산.
  - `baseFrameForSpec`(647-710): 체형 스케일로 몸통/팔/다리/머리를 그림, `drawHead`(861+), `paintOuterBlack`, `dropOrphans`.
  - `drawHead`는 `base_model.go:12-46`의 `standing()`(승인된 `assets/sprites/model/approved.png` 4방향 아틀라스)에서 만든 `heads`를 사용한다.
  - 눈: `eyeOffset`/`isEyePixel`(body_pose.go:826-859)이 5×10 둥근 사각형 눈을 그리며 `9ceaf95`에서 모서리가 둥글게 바뀌었다. `body_eye_test.go`가 이를 검증.
  - `base_model.go:65-73`: `BaseMotionImage`/`BaseMotionImageForBody` 공개 API.
- **헤어·수염·얼굴**: `internal/gfx/hair_beard_generator.go`, `internal/gfx/hair_beard_art.go`
  - `RenderHairLayerCPU`(110-126): `CanonicalHairStyle` 정규화, `hairRampNRGBA`, `renderHairArt`(art:1458)로 128×160 레이어 생성.
  - `addHatFringe`(art:1498): 모자 착용 시 `clipForHat=true`로 정수리 위를 잘라내고 챙 아래 머리선만 남김. `TestHatClippingRemovesCrownAndKeepsFringe`/`TestHatClippingCompositeNeverPokesAboveBrim`으로 검증.
  - `RenderBeardLayerCPU`(128-148) + `renderBeardArt`(art:1579+): `mustache`, `sideburns`, `white_beard`(flowing/wizard), `long`(flowing), `full`, `short`/`brown_beard`/`short_beard`. 눈/코/입 위쪽을 자르는 안전 클리핑 포함.
  - `RenderFaceLayerCPU`(150-229): `determined`/`cheerful` 눈썹·입, `spectacles` 렌즈. `DirUp`에서는 아예 그리지 않음.
  - `BakeAllHairBeardAssets`(232+): 빌드용 베이크(디렉터리에 PNG 출력).
- **웨어러블/소켓**: `internal/gfx/wearable.go`
  - 10 장비 슬롯(`EquipmentSlot`, 5-33), 상호배타 규칙(`EquipmentLoadout.Equip`, 47-67), `LookupOutfitSlot`(79-88), `LookupWeaponSlot`(91-100), `ResolveLoadoutFromAvatarSpec`(104-138), `SlotZOrder`(142-184).
  - `FacingDir`(186-207): `DirRight`=0, `DirLeft`=미러, `DirDown`=`_down`, `DirUp`=`_up`. `DirLeft.DirSuffix()`는 `""`(DirRight와 동일 파일).
  - `LegacyWearableSockets`(244-255) → `FittingOffsetsFor`(284-341)가 `HeadY/HeadScale`, `CapY/CapScale`(챙), `Hood`, `Helm`, `FaceY`, `OutfitY/Scale`, `BackY`, `WeaponX/Y`를 계산. 측면(`DirRight/Left`)은 모자/후드/헬름을 수평 압축(0.70/0.80/0.76)하고 손 소켓을 `CanvasWidth/2+4`로 옮긴다.
  - `LookupHeadWearable`(355-366): `iron_helm`=FullHelm(HideHeadBase), `ranger_hood`=Hood, `wizard_hat/straw_hat/tricorn_hat/scholar_cap`=Cap(ClipHairAbove=Legacy BrowLineY), 그 외=Hair.
  - `LookupOutfitWearable`(369-378): `mage_robe/scholar_robe/captain_coat`=Robe(HideUnderwear), 그 외= Tunic(HideUnderwear).
- **절차적 의상 레시피**: `internal/data/recipes.go` (`GearRecipe`: id, slot, thickness, collar, sleeve, hem, belt, pauldrons, primary_ramp, trim_ramp, accent_ramp, 11-24), `internal/data/equipment_recipes.yaml`(1-199), `internal/gfx/gear_generator.go` (`RenderGearLayerCPU`:367, `resolveEquippedRecipes`:414-458, `RenderEquippedBodyCPU`:460-576, `BakeAllGearAssets`:578+).
  - 6개 몸 밀착 슬롯(`top/bottom/full_body/gloves/shoes/cape`)은 YAML 램프/형태로 체형별 자동 렌더; 4개 실루엣 슬롯(hat/weapon/shield)은 PNG 소켓 부착.
  - 주의: `resolveEquippedRecipes`의 클래스 매핑(switch 424-456)은 knight/archer/merchant/mage/scholar만 gloves/shoes를 붙인다. NPC outfit `miller_tunic`/`smith_apron`은 bottom/shoes 레시피가 없다(§1.3).
- **CPU/GPU 컴포저**:
  - `internal/gfx/preview_cpu.go`: `RenderAvatarCPU`(84-138) — `isBareBase`면 `BaseMotionImageForBody`, 아니면 `composePaperDollCPU`(140-372). `DirLeft`면 `flipNRGBAHorizontal`로 내부 미러(109-113, 130-132). `scale > 2`면 `64*scale × 80*scale`로 nearest 업스케일(134-136: scale 2=128×160, scale 5=320×400). `composePaperDollCPU`은 레시피 장비가 있으면 `RenderEquippedBodyCPU`를 먼저 깔고, 없으면 레거시 PNG outfit/bottom fallback을 쓴다(272-300). 얼굴(`RenderFaceLayerCPU`+`RenderBeardLayerCPU`, 302-330), 헤어/모자(`RenderHairLayerCPU`/PNG, 332-358), 망토/무기/그립(360-369) 순서. `tailorOutfitImageCPU`(377-487)가 레거시 outfit PNG를 체형에 맞춰 자른다.
  - `internal/gfx/paperdoll.go`: `PaperDollComposer`(25-49), `loadEmbeddedParts`(51-77, `assets/sprites/paperdoll/*/*.png` 임베드), `HasModularBody`(80-88), `PaperDollRenderer`(92-103). `ComposePose`(154-420): 통합 CPU 경로(180-215), 모듈러 GPU 경로(217-417), HD 폴백(422-459).
  - **캐시/성능 [현재 코드]**: 통합 CPU 경로 캐시 키 `hyb|BodyType|dir|action|quantPhase|frame|Skin|Back|Outfit|Face|Head|HairStyle|HairColor|Beard|BeardColor|Eyewear|Weapon|blink`(196-199), 512개 초과 시 `clear(p.cache)`(203-205). `w26` 키(232-242)는 `HairStyle`, `Beard`, `BeardColor`, `Expression`, `Eyewear`를 포함하지 않고, `hyb` 키는 `pose.Rig`(호흡/고개 오프셋)를 포함하지 않는다 → NPC 대기 호흡/미세 모션 캐시에 주의해야 한다(§3.6).
- **베이스 시트/생성기**: `internal/gfx/base_sheet.go` (`BaseSheetName`:15-68 — `base`, `base_idle_{north,east,west}`, `base_walk*`, `base_run*`, `base_attack*`, `base_sit*`, `base_bow*`, `base_lying*`, `base_pull*`; `CreationPreviewPose`:102; `basePoseSprite`:106), `internal/gfx/asset_generator.go` (`GenerateBodySilhouette`:116, `ComposeCharacter`:246, `NormalizeHumanSprite`:375, `GenerateBaseSheets`:455, `GenerateBaseSheetsForBody`:462, `ExportBasePreviewProof`:555). 실제 임베드된 베이스시트는 `assets/sprites/classes/base*.png`(128×160)와 `assets/sprites/paperdoll/body/base_*`(idle/walk1/walk_mid/walk2, `_down`, `_up`)이다.
- **모션**: `internal/gfx/motion.go`
  - `MotionState`: `MotionIdle, MotionWalk, MotionAttack, MotionTalk, MotionHurt, MotionRun, MotionSit, MotionBow, MotionPull, MotionSupine`(12-25).
  - `RigPose`/`MotionPose`(28-72), `MotionController`(74-85), `CharacterRenderer`(87-89).
  - 클립: `IdleClip`(93-117, 96틱, 호흡 + 91~96% 구간 눈 깜빡임), `WalkClip`(119), `AttackClip`(152), `TalkClip`(173, 18틱), `HurtClip`(190), `SitClip`(430), `BowClip`(439), `PullClip`(448), `LyingClip`(466). `DefaultMotionRegistry`(213-222)에 등록되며 `Register`(225)로 확장 가능.
  - `HumanoidMotion`(237-417): 플레이어와 레이어드 NPC가 공유하도록 설계됨(주석 73, 236). `Trigger`(289-322)가 dx/dy로 4방향 facing을 정하고 상태별 타이머를 설정. `Pose(tick)`(345-417)가 이동/대기 자세를 생성. `MonsterMotion`(477+)은 별도.
- **스타일링(생성 UI)**: `internal/gfx/styling.go` — `appearanceChoices`(15-27: 체형/얼굴형/눈/눈썹/수염/수염색/안경/머리/머리색/피부/표정/머리장비), `createdAvatar`(36-64), `editAppearance`(67-122), `preview`(124-142), `drawStylist`(144-182). `app.go`의 `customSkins/customFaces/customHeads/customHairCols`(29-32). 현재 플레이어 UI 머리 선택지는 5종뿐이며 엔진의 8종 전체를 노출하지 않는다. NPC 의상 선택 UI는 없다.
- **인게임 표시 크기/스케일 [현재 코드]**:
  - 탐험: `targetH: 72` + `snapPixelScale(72, 160)` → 128×160 원본이 72px 높이로 nearest 축소(`app.go:1141-1160`, 1203; `render_policy.go`).
  - 생성: `snapIntegerUpscale(400, sh)` (`app.go:869-880`, 400px 목표).
  - 전투: `snapPixelScale(240.0, sh, true)` (`app.go:1887`).
  - 인벤토리 피팅룸: 168px 박스 (`inventory_ui.go`), Q/E 4방향.
  - `cmd/previewproof/qa.go:24-28`의 3단계 뷰포트: `explore_72`(58×72), `card_inv_240`(192×240), `creation_400`(320×400).
- **검증 도구 [현재 코드]**:
  - `cmd/previewproof`: `RunPreviewProof`(main.go:88), `buildCases`(main.go:297), `evaluateQAReport`(qa.go:194), `checkStageMetrics`(qa.go:292), 시트 `buildThreeStageComparisonSheet`(sheet.go:58)/`buildCompactGridSheet`(sheet.go:190). 현재 카테고리: `class`, `edge`, `motion`, `dir4`, `body`, `hair`. QA 이상 코드: `empty_sprite`, `resolution_mismatch`, `canvas_clipping`, `tiny_silhouette`, `oversized_silhouette`, `foot_alignment_drift`, `foot_alignment_drift_72px`, `center_offset_excessive`, `viewport_scale_inconsistency`.
  - `cmd/basemotionproof/main.go` → `gfx.WriteBaseMotionProof`(base_proof.go:13)로 idle/walk/run/sit/slash/shoot/pull/lie PNG 생성.
  - 기존 단위 테스트 84개(`go test` 기준): `TestHairStylesRenderAllFacingsBodyTypesAndAreDeterministic`(hair_beard_generator_test.go:52), `TestBeardStylesRenderAllFacingsBodyTypesAndAreDeterministic`(124), `TestHairNeverCoversEyes`(156), `TestBeardKeepsUpperFaceAndMouthClear`(193), `TestHatClippingRemovesCrownAndKeepsFringe`(311), `TestHatClippingCompositeNeverPokesAboveBrim`(349), `TestHairAndBeardCompositeAllBodyTypes`(397), `TestRenderedEyesHaveRoundedCorners`/`TestEyeShapeRoundedCorners`(body_eye_test.go), `TestFourBodyTypesDistinctAndGrounded`(qa_test.go:103), `TestHatsNeverCoverEyes`(225), `TestAllPaperDollPNGPartsEmbedded`(566), `TestZeroBlackOrSemiAlphaArtifactsOnAllSprites`(514).

---

## 2. 현재 NPC/캐릭터 구현 상태 **[현재 코드]**

### 2.1 데이터

- `internal/data/npcs.yaml:1-86`: 정확히 **4명**의 NPC가 있고 도시당 1명이다.

| id | city_id | portrait_id | 이름(ko) | 역할 | avatar 요약 |
|---|---|---|---|---|---|
| `miller_thomas` | `alderbury` | `npc_miller` | 토마스 영감 | 알더베리 방앗간지기 | `skin: warm`, `outfit: miller_tunic`, `body_type: compact`, `face_shape: round`, `brows: thick`, `beard_color: silver`, `beard: long`, `face: white_beard`, `head: bald`, `weapon: walking_cane` |
| `smith_bruno` | `eisenberg` | `npc_smith` | 브루노 대장장이 | 아이젠베르크 철광 장인 | `skin: tan`, `outfit: smith_apron`, `body_type: broad`, `face_shape: square`, `face: brown_beard`, `head: short_brown`, `weapon: forge_hammer` |
| `captain_hendrik` | `bruges` | `npc_captain` | 헨드릭 선장 | 브뤼허 북해 항해사 | `skin: warm`, `outfit: captain_coat`, `body_type: tall`, `brows: sharp`, `face: mustache`, `head: tricorn_hat`, `weapon: spyglass` |
| `scholar_edward` | `winchester` | `npc_scholar` | 에드워드 학자 | 윈체스터 왕실 연대기 작가 | `skin: light`, `outfit: scholar_robe`, `face_shape: wide`, `hair_style: long_wave`, `face: spectacles`, `head: scholar_cap`, `weapon: tome` |

- 각 NPC는 `dialogues` 3줄(ko/en `LocalizedText`)을 가진다.
- 구조체: `NPCDef` — `internal/data/loader.go:191-199` (`ID, CityID, PortraitID, Name, Role, Avatar, Dialogues`). `Catalog` — `loader.go:202-216`; 로드 루프 `loader.go:265-271`에서 `NPCByID[n.ID]`, `NPCByCity[n.CityID]`에 동시에 넣는다. **`NPCByCity`는 도시당 1명만 저장**(도시에 2명 이상이면 마지막 1명이 덮어씀).
- NPC 고유 필드(역할 키, seed, 배치 좌표, 스케줄, 상점/퀘스트 훅, 시간대 변형)는 현재 **없다**. `Role`은 표시용 `LocalizedText`뿐이다.
- 로드 시 `AvatarSpec.Appearance()`를 호출하지 않는다(렌더 레이어별 폴백에 맡김).

### 2.2 월드 배치·렌더·대화

- **배치**: `world.yaml`의 각 `town_map`에 `N` 타일이 도시당 정확히 1개 있다(예: alderbury `world.yaml:33`, eisenberg `:111`, bruges `:189`, winchester `:267`). `isSolidTile`이 `'N'`을 고체 타일로 취급한다(`game/tilemap.go:105-122`).
- **엔티티 생성**: `internal/ui/mapview.go:180-183` — `renderWorldInternal`이 `N` 타일을 만나면 `e.Cat.NPCByCity[e.CityID]`을 찾아 `WorldEntity{Kind:"npc", ID:npc.ID, TileX, TileY, ScreenX:px+4, ScreenY:py+7}`을 append. `WorldEntity`(mapview.go:16-22). 렌더 월드 오프스크린 캐시(`app.go:1031-1071`, `RenderFullMapRGBAWithHD`)와 함께 `a.cachedEntities`에 저장된다.
- **그리기**: `internal/gfx/app.go:1187-1212` (`drawExplore`의 `case "npc"`):
  - 모든 NPC가 공유하는 단일 `a.npcMotion`(`NewHumanoidMotion(1.7)`, app.go:89, 146, Update 227-229)을 사용.
  - `pose := a.npcMotion.Pose(a.tick)` 후 `pose.Facing = DirRight`로 **항상 측면 고정**; `flip: e.Map.PlayerX < ent.TileX`로 플레이어 쪽 좌우만 전환.
  - `var npcRend CharacterRenderer = &PaperDollRenderer{Composer: a.paperdoll, Spec: npc.Avatar}` → `npcRend.Render(pose)`.
  - `targetH: 72`, `anchorX: 0.5`, `nightFx: false`, `drawList`에 append 후 `groundY` 기준 Y-sort(app.go:1274) → 다른 건물/소품/플레이어와 깊이 정렬됨. `e.Time == TimeNight`일 때 `nightFx`가 false라 NPC는 야간 색 틴트가 적용되지 않는다(app.go:1334).
  - 플레이어와 2타일 이내면 머리 위 `[E]` 말풍선 표시(app.go:1365-1378). 하단 프롬프트 `prompt.near_npc`(app.go:1447-1449, ko/en locale 67행).
- **상호작용/대화**:
  - `NearbyFacility`(tilemap.go:296-336)가 2타일 반경 내 `'N'`을 반환. `Interact`(tilemap.go:338-361)의 `case 'N'` → `e.StartDialogue()`. `Move`(tilemap.go:161+)에서는 `'N'`이 고체 타일이라 직접 밟을 수 없다.
  - `Engine.ActiveNPCID`, `DialogueIdx`(state.go:142-143), `CurrentNPC`(155-161), `StartDialogue`(164-174)은 `NPCByCity[e.CityID]` 1명을 열고 `ScreenDialogue`로 전환. `AdvanceDialogue`(176-190)이 줄을 넘기고 끝나면 `ScreenExplore`.
  - `App.Update`의 `ScreenDialogue` 처리(app.go:601-611): E/Space/Enter로 다음 줄, `a.npcMotion.Trigger(MotionTalk, 0, 0)`. Esc로 닫기.
  - `drawDialogue`(app.go:1537-1585): 하단 168px 상자, `npc.PortraitID`가 있으면 `a.assets.Portraits[npc.PortraitID]` 128×128을 `drawPortraitBox`(app.go:1656-1670)로 그림. 없으면 초상화 영역을 건너뜀. `Name · Role` 헤더, `(i/n)` 페이지, 줄바꿈 대화, `[E / Space] Next/Finish`.
  - 현재 4개 `portrait_id`(`npc_miller`, `npc_smith`, `npc_captain`, `npc_scholar`)는 모두 `internal/gfx/assets/sprites/portraits/`에 정적 PNG로 존재하고 `assets.go:160-166` 임베드 목록에 포함된다.

### 2.3 시설 화면의 NPC(하드코딩)

월드 NPC 외에 시설 화면의 NPC는 `NPCDef`가 아니라 **정적 초상화 PNG + i18n 문자열**로 하드코딩되어 있다.

| 시설 | 화면/함수 | 초상화/문구 | 연결 트리거 |
|---|---|---|---|
| 선술집 | `drawTavern` app.go:1672-1715 | `Portraits["npc_innkeeper"]` 128×128 (`:1696-1700`), 이름 "여관 주인/Innkeeper", 대사 `i18n.Pick("여관 주인","Innkeeper")` + "뜨끈한 스튜와 신선한 에일이 준비됐네요!" 하드코딩. 상단 `tavern.greeting` | town `T` / interior `K` → `ScreenTavern` (`tilemap.go` Move, `NearbyFacility`) |
| 예배당 | `drawChapel` app.go:1718-1746 | `Portraits["npc_priest"]` 160×160 (`:1727-1731`), "예배당 사제/Chapel Priest" | town `A` / interior `K` → `ScreenChapel` |
| 시장 | `drawMarket` app.go:1750-1805 | `Portraits["npc_merchant"]` 64×64 (`:1756-1759`) | town `M` → `ScreenMarket` |
| 의뢰 게시판 | `drawBoard` app.go:1807-1845 | `Portraits["npc_guildmaster"]` 56×56 (`:1813-1816`) | town `B` → `ScreenBoard`; 퀘스트는 `quests.yaml` 도시당 2개 |
| 이동/마차 | `drawTravel` app.go:2095-2115 | `Portraits["npc_coachman"]` 64×64 (`:2101-2104`) | `M` 키 → `ScreenTravel` |

- 내부 맵: `tavernInteriorRows`(tilemap.go:5-17)와 `chapelInteriorRows`(tilemap.go:19-30)는 ASCII 고정 맵이며 `K`(카운터/제단) 타일이 시설 화면 트리거. 내부에도 NPC 엔티티(걷기/서기)는 없다(`renderTavernWalkableScene`/`renderChapelWalkableScene`은 prop/player만 방출; mapview.go:254, 413).
- `npc_innkeeper`, `npc_merchant`, `npc_guildmaster`, `npc_coachman`, `npc_priest` + `tavern_interior` PNG가 `assets/sprites/portraits/`에 존재(`assets.go:160-166`, `qa_test.go:468-476`).
- 이름/대사의 이중언어는 `LocalizedText.Get(lang)`(loader.go:20-29) 및 `i18n/locales/{ko,en}.yaml`(67행 `prompt.near_npc`, 77-104행 시설 문구)로 처리된다.

### 2.4 현재 존재 vs 부재 요약

| 항목 | 상태 |
|---|---|
| NPC 1도시 1명 정의/대화/초상화 | **있음** (`npcs.yaml`, `NPCDef`, `dialogue` 흐름) |
| NPC를 플레이어 body 엔진으로 72px 월드 렌더 | **있음** (`drawExplore`의 `PaperDollRenderer`) |
| 4방향 facing/걷기/개별 모션 | **없음** (공유 `npcMotion` 1개, `DirRight`+좌우 flip 고정) |
| 도시당 여러 NPC, 좌표 배치, 순찰/일정 | **없음** (`NPCByCity` 1개, `N` 타일 1개, `N` 고체 타일) |
| 역할별 외형 프리셋/결정론적 시드 변형 | **없음** |
| 시설 NPC를 `NPCDef`로 통합 | **없음** (정적 초상화 + 하드코딩 문구) |
| NPC 전용 초상화(대화/시설)을 body 엔진으로 생성 | **없음** (정적 PNG 사용, 없으면 생략) |
| NPC 상점/퀘스트 훅 메타데이터 | **없음** (시설/퀘스트가 고정 로직) |
| 베이지 멜빵옷/사제복/경비병 open helm/각종 소품 | **없음 [갭]** |
| NPC 전용 검증(결정론/로스터/시트) | **없음** (기존 4 NPC 스펙 필수 필드 정도만 검사: `qa_test.go:502-512`) |

---

## 3. NPC body 엔진 설계 **[제안]**

### 3.1 설계 원칙

1. **렌더러 분기 금지**: NPC도 `AvatarSpec`을 입력으로 `PaperDollRenderer`/`RenderAvatarCPU`/`PaperDollComposer`/`HumanoidMotion`을 그대로 쓴다. NPC 전용 렌더 함수는 "NPC 스펙을 `AvatarSpec`+`MotionPose`+캐시 키로 변환하는 어댑터"까지만 둔다.
2. **`CharacterSpec` 불변**: 128×160 캔버스/소켓 계약은 유지한다. NPC도 동일한 4체형(`balanced/compact/broad/tall`)을 사용한다(아이 체형은 P3 별도 과제).
3. **표현과 메타데이터 분리**: 시각적 결과는 `AvatarSpec`(기존 구조체)으로 완전히 결정되고, NPC 고유 정보는 `NpcSpec`에 둔다. `AvatarSpec`에 NPC 전용 필드를 섞지 않는다.
4. **결정론**: 같은 입력(id/role/city/seed/version)은 같은 `AvatarSpec`과 같은 PNG 바이트를 만든다. Go map 순회, `time.Now`, 전역 `math/rand`, 부동소수점 누적 순서 의존을 금지한다.
5. **하위 호환**: 기존 `npcs.yaml` 4명과 `NPCDef` YAML은 수정 없이 로드되어야 한다. `Avatar` 전체 지정은 "명시적 override"로 취급한다.
6. **부족한 에셋은 숨기지 말고 갭으로 실패**: 알 수 없는 outfit/headgear/weapon ID는 테스트에서 실패시키고, 프리셋 표에는 현재 지원 ID와 신규 필요 에셋을 명시한다.

### 3.2 제안 구조체 (`NpcSpec`)

패키지 경계는 `internal/data`가 `AvatarSpec`/`CharacterSpec`(gfx 아님)을 알고, `internal/gfx`가 `data`+`ui`를, `internal/game`이 `data`+`i18n`을 아는 현재 방향을 유지한다.

- **`internal/data/npc_spec.go` [제안]**: 정의 + 순수 결정론 resolver (gfx/game 의존 없음).
- **`internal/game/npc_runtime.go` [제안]**: 배치/스케줄/상호작용/서비스 연결.
- **`internal/gfx/npc_render.go` [제안]**: `ResolvedNPC` → `AvatarSpec`/`HumanoidMotion`/캐시/초상화/프리베이크.

```go
// 제안: internal/data/npc_spec.go
package data

// NpcSpec은 기존 NPCDef를 확장(또는 별칭)한다. 기존 YAML은 새 필드가 비어 있어도 그대로 로드된다.
type NpcSpec struct {
    ID         string        `yaml:"id" json:"id"`
    CityID     string        `yaml:"city_id,omitempty" json:"city_id,omitempty"`   // "alderbury" 등 실제 도시 ID
    Zone       string        `yaml:"zone,omitempty" json:"zone,omitempty"`         // "town" | "tavern" | "chapel" (기본 town)
    RoleKey    string        `yaml:"role_key,omitempty" json:"role_key,omitempty"` // "tavern_keeper", "blacksmith" ...
    Preset     string        `yaml:"preset,omitempty" json:"preset,omitempty"`     // RoleKey와 별도로 프리셋 이름 지정 가능
    Seed       uint64        `yaml:"seed,omitempty" json:"seed,omitempty"`         // 0이면 문자열 해시로 자동 파생
    Name       LocalizedText `yaml:"name" json:"name"`
    Role       LocalizedText `yaml:"role" json:"role"`

    // 외형: 명시 override. 기존 YAML 호환을 위해 AvatarSpec 그대로 유지.
    Avatar     AvatarSpec       `yaml:"avatar,omitempty" json:"avatar,omitempty"`
    Override   *NpcAvatarOverride `yaml:"override,omitempty" json:"override,omitempty"` // 관례적 "미지정 vs none" 구분이 필요할 때 사용

    // 배치/행동
    Placement  NpcPlacement        `yaml:"placement,omitempty" json:"placement,omitempty"`
    Facing     string              `yaml:"facing,omitempty" json:"facing,omitempty"`       // down/right/up/left
    IdleAnim   string              `yaml:"idle_anim,omitempty" json:"idle_anim,omitempty"` // idle/work/read/hammer/...
    Schedule   []NpcScheduleEntry  `yaml:"schedule,omitempty" json:"schedule,omitempty"`

    // 상호작용
    Services   []NpcService        `yaml:"services,omitempty" json:"services,omitempty"`
    Dialogues  []LocalizedText     `yaml:"dialogues,omitempty" json:"dialogues,omitempty"`
    DialogueSets map[string][]LocalizedText `yaml:"dialogue_sets,omitempty" json:"dialogue_sets,omitempty"` // "night", "quest_ready" 등
    Variants   []NpcVariant        `yaml:"variants,omitempty" json:"variants,omitempty"` // 시간/상태별 외형 오버레이

    // 초상화
    PortraitID string          `yaml:"portrait_id,omitempty" json:"portrait_id,omitempty"` // 레거시/정적 HD 초상화 있으면 우선 옵션
    Portrait   NpcPortraitSpec `yaml:"portrait,omitempty" json:"portrait,omitempty"`
}

// NpcAvatarOverride는 "값이 있는 필드만 덮어쓴다"를 명확히 하기 위한 제안 타입.
type NpcAvatarOverride struct {
    BodyType   *string `yaml:"body_type,omitempty"`
    Skin       *string `yaml:"skin,omitempty"`
    HairStyle  *string `yaml:"hair_style,omitempty"`
    HairColor  *string `yaml:"hair_color,omitempty"`
    Beard      *string `yaml:"beard,omitempty"`       // "none"도 명시적 값
    BeardColor *string `yaml:"beard_color,omitempty"`
    Expression *string `yaml:"expression,omitempty"`
    Eyewear    *string `yaml:"eyewear,omitempty"`
    Outfit     *string `yaml:"outfit,omitempty"`
    Headgear   *string `yaml:"headgear,omitempty"`
    Back       *string `yaml:"back,omitempty"`
    Weapon     *string `yaml:"weapon,omitempty"`
}

type NpcPlacement struct {
    TileSymbol   string     `yaml:"tile_symbol,omitempty" json:"tile_symbol,omitempty"` // 기존 'N' 호환
    X, Y         *int       `yaml:"x,omitempty" json:"x,omitempty"`                     // 도시/내부 맵 절대 좌표
    ElevationPx  int        `yaml:"elevation_px,omitempty" json:"elevation_px,omitempty"` // [제안] 강단/단상 위 발 기준선 상승(월드 px, scale 적용 전)
    PropID       string     `yaml:"prop_id,omitempty" json:"prop_id,omitempty"`       // [제안] 서 있는 프랍/강단 ID (예: "chapel_pulpit")
    Patrol       []NpcPoint `yaml:"patrol,omitempty" json:"patrol,omitempty"`
    WanderRadius int        `yaml:"wander_radius,omitempty" json:"wander_radius,omitempty"`
}
type NpcPoint struct { X int `yaml:"x" json:"x"`; Y int `yaml:"y" json:"y"` }

type NpcService struct {
    Kind string `yaml:"kind" json:"kind"` // "dialogue","tavern","market","chapel","quests","travel","shop","rumor"
    Ref  string `yaml:"ref,omitempty" json:"ref,omitempty"`
}

type NpcScheduleEntry struct {
    From, To        string         `yaml:"from" json:"from"` // "06:00"~"18:00" 또는 "morning" 등
    Placement       *NpcPlacement  `yaml:"placement,omitempty" json:"placement,omitempty"`
    AvatarOverlay   *NpcAvatarOverride `yaml:"avatar_overlay,omitempty" json:"avatar_overlay,omitempty"`
    DialogueSet     string         `yaml:"dialogue_set,omitempty" json:"dialogue_set,omitempty"`
    IdleAnim        string         `yaml:"idle_anim,omitempty" json:"idle_anim,omitempty"`
}

type NpcVariant struct {
    When   string             `yaml:"when" json:"when"` // "time:night", "city:bruges", "quest:ready" ...
    Overlay NpcAvatarOverride `yaml:"overlay" json:"overlay"`
}

type NpcPortraitSpec struct {
    Mode      string `yaml:"mode,omitempty" json:"mode,omitempty"` // "auto" | "static" | "rendered" | "none"
    Scale     int    `yaml:"scale,omitempty" json:"scale,omitempty"` // 기본 5 (320x400 상세 원본)
    Crop      string `yaml:"crop,omitempty" json:"crop,omitempty"`   // "bust" | "full"
    Background string `yaml:"background,omitempty" json:"background,omitempty"`
}
```

> 호환성: 현재 `NPCDef`(loader.go:191-199)는 위 `NpcSpec`의 부분집합과 동일 필드명을 이미 사용한다. 구현 시에는 `NPCDef`를 확장하거나 `type NPCDef = NpcSpec` 별칭으로 바꾸고 기존 `NPCDef.Avatar` 사용처(`drawExplore`, `qa_test.go`)를 유지한다. `OptionalText`/`LocalizedText`는 기존 `Get(lang)`을 재사용한다.

**런타임 표현 구조 [제안]**

```go
// 제안: internal/data/npc_spec.go (순수 함수, 결정론)
type ResolvedNpcSpec struct {
    Spec         NpcSpec
    Avatar       AvatarSpec // Appearance() 적용 완료, 모든 필드 정규화
    Seed         uint64
    Digest       string     // canonical AvatarSpec + seed + presetVersion의 SHA-256 앞 16 hex
    PresetVersion int
}

func ResolveNpcSpec(spec NpcSpec) (ResolvedNpcSpec, error) { /* §3.3 */ }
```

```go
// 제안: internal/gfx/npc_render.go
type NpcVisual struct {
    Resolved *data.ResolvedNpcSpec
    CharSpec CharacterSpec        // GetSpecForBodyType(avatar.BodyType)
    Renderer CharacterRenderer    // &PaperDollRenderer{Composer: composer, Spec: avatar}
    Motion   *HumanoidMotion      // per-NPC, Idle phase offset는 seed에서 유도
}
```

### 3.3 결정론적 생성 (Preset + Seed)

**시드 규칙 [제안]**

```text
seed = spec.Seed (0이 아니면 그대로 사용)
     = FNV-1a64("npc-v{npcGenVersion}|" + roleKey + "|" + cityID + "|" + id)  (0이면)

난수원 = splitmix64(seed) 또는 math/rand.New(rand.NewSource(int64(seed)))
         단, 선택 대상 슬라이스는 항상 코드에 고정된 정렬 배열(예: hairVariantsForRole)만 사용
```

**해석 순서 [제안]**

```text
1) RoleKey/Preset 선택:
   presetTable[roleKey]  (없으면 error; yaml에 명시적 preset이 있으면 그것 사용)
   → 기본 AvatarSpec(고정값) + "변형 가능 필드"(`Vary` 목록) 정의
2) Seed 변형:
   Vary 필드마다 role preset의 허용 목록에서 seed 스트림으로 1개 선택
   (예: tavern_keeper: 피부 warm|tan, 머리색 brown|auburn, 눈매/표정 calm|cheerful 中 1개)
   * 고정 필드(body_type, beard, beard_color, outfit 등)는 seed와 무관하게 항상 동일
3) City Modifier:
   cityVariants[cityID]가 있으면 지정 필드만 덮어씀
   (예: bruges의 guard → back "blue_cloak", winchester의 noble → accent 색상)
4) Explicit Override:
   YAML의 `avatar`에 비어 있지 않은 필드가 있으면 최우선으로 덮어씀
   `override`(포인터)가 있으면 포인터 필드만 덮어씀 ("none"/"bald"도 명시적 값으로 인정)
5) Appearance() 정규화:
   결과 AvatarSpec에 Appearance() 적용 (Face/Head 레거시 → 새 필드)
6) State Variant (런타임, 비영속):
   시간대/퀘스트 등 `spec.Variants`의 overlay를 렌더 시점에 적용
   → 캐시 키에는 최종 AvatarSpec(또는 그 digest)가 들어가므로 상태별 캐시가 분리됨
```

**결정론 요건 [제안]**
- 프리셋 테이블은 코드(또는 YAML)에서 정렬된 고정 순서를 가지며 `PresetVersion`을 올리면 의도적으로 외형이 재생성된다. 기존 NPC의 외형을 바꾸지 않으려면 변형 허용 목록을 추가할 때 기존 인덱스를 유지하거나 이름 기반 해시(`hash(seed|field|name) % len`)를 사용한다.
- `AvatarSpec`을 캐시 키/다이제스트로 직렬화할 때는 필드 순서를 고정한다(예: 명시적 `String()` 또는 `fmt.Sprintf` 순서 고정, `encoding/json`은 struct 필드 순서 고정이지만 slice/map 금지).
- 테스트에서 동일 입력 2회 + 별도 프로세스(또는 `go test -count=2`)에서 `AvatarSpec` digest와 PNG SHA-256이 동일해야 한다.
- `ResolveNpcSpec`은 알 수 없는 ID(프리셋, outfit, headgear, weapon, skin, hair 등)를 에러로 반환한다. 단, 기존 `npcs.yaml`의 `walking_cane`처럼 이미 존재하는 레거시 갭은 P0에서 별도 처리(에셋 추가 또는 명시적 대체)한다.

### 3.4 역할별 외형 프리셋 표 **[제안 + 현재 지원 ID 기준]**

- "현재 지원 ID"는 §1.3에서 확인한 값만 사용한다.
- `신규` 표시가 있는 outfit/소품은 **[갭/에셋 TODO]**이며, 해당 에셋이 생기기 전에는 같은 행에 "임시 대체"를 적어둔 현재 지원 ID를 사용한다(최종 출시 외형으로 쓰지 않음).
- 공통 팔레트 규칙: 피부 `warm/light/tan/bronze`, 머리색 `brown/black/blonde/silver/auburn`만 사용. 의상 램프는 `GearRecipe.primary_ramp/trim_ramp/accent_ramp`로 표현하며, 레거시 PNG outfit은 런타임 램프 변경을 지원하지 않으므로 도시/역할별 색 변형은 **신규 레시피 ID**로 만든다.

| 역할 (`role_key`) | 체형 | 피부 | 머리 (style/color) | 수염 (beard/color) | 표정/안경 | 의상 (outfit) | 머리장식 | 무기/소품 | 팔레트/비고 |
|---|---|---|---|---|---|---|---|---|---|
| **선술집 주인/바텐더** `tavern_keeper` **(P0 첫 프리셋)** | `broad` | `warm` | `short` / `brown` | **`full` / `brown`** | `cheerful` / `none` | **`tavern_overalls` (신규: 베이지색 멜빵 한벌옷)** — 구현 전 임시 `miller_tunic`(부적합) | `none` | `none` (머그잔 `tankard` 소품 신규 권장) | 베이지 램프 `primary [shadow 0x8A745C, mid 0xC2A980, hi 0xEAD7B2]` + 크림 셔츠/어두운 갈색 벨트. 행주/앞치마가 아니라 **멜빵(bib+straps)** 실루엣. 발 맨발 금지(부츠 레시피 포함) |
| 대장장이 `blacksmith` | `broad` | `tan` | `short_spiky` / `black` | `full` / `brown` (또는 `black`) | `determined` / `none` | `smith_apron` (현재 top 레시피; **`smith_apron_bottom`/신발 신규 필요**) | `none` (가죽 두건/밴다나 신규 여지) | `forge_hammer` | 철회색 `primary` + 가죽 갈색 `trim`, 앞치마 소매 `short`. 기존 `smith_bruno`와 호환 |
| 상인 `merchant` | `compact` | `warm` | `slicked_back` / `brown` | `mustache` / `brown` (젊은 상인은 `none`) | `cheerful` / `none` | `merchant_coat` (현재 레시피, `top`+`_bottom` 있음) | `tricorn_hat` 또는 `none` | `merchant_dagger` 또는 `none` (동전주머니/장부 소품 신규 권장) | 버건디 `primary` + 금색 `trim` + 가죽 `accent` |
| 사제 `priest` | `balanced` | `light` | `silver` / `silver` 또는 `bald` | `none` (노사제는 `long` / `silver`) | `calm` / `none` | `scholar_robe` 임시 (현재 레시피) → **`priest_robe` 신규(아이보리/금색 스톨)** | `none` (사제 두건/미트라 신규) | `none` (성서/향로 소품 신규) | 아이보리+금+하늘색. `mage_robe`는 마법사 전용 색이라 피함 |
| **주교 `bishop`** **(P0 예시)** | `tall` 또는 `balanced` | `light` | `short` / `silver` (또는 `bald`) | `white_beard`/`long` + `silver` (젊은 주교는 `none`) | `calm` / `none` | **`bishop_robe` 신규: 흰색 한 벌옷(alb/cassock)** — 현재 흰 로브 없음(`scholar_robe`는 갈색, `mage_robe`는 파랑) | **`bishop_mitre` 신규: 흰색 주교모자(mitre)** — 현재 없음(임시로도 유사 형태 없음) | `none` (주교 지팡이 `crosier` 신규 선택) | 아이보리/흰색 + 금색 띠, `full_body`/`hem: robe`, `collar: high`, `belt: true`. 강단 위 `DirDown`(신도석 방향) 고정. **P0 필수 에셋 갭** |
| 경비병 `town_guard` | `broad` | `warm` | `short` / `brown` | `none` 또는 `mustache` / `brown` | `determined` / `none` | `knight_plate` 임시 (현재 레시피) → **`guard_uniform` 신규(가벼운 흉갑/서코트)** | `iron_helm`(얼굴 가림) 또는 `none`; **open helm/kettle hat 신규** | `knight_sword` (창/미늘창/방패 신규) | 강철 청회색 + 도시별 사시 색(alderbury 초록, eisenberg 녹슨 주황, bruges 남청, winchester 진홍/금). 낮/밤 순찰 |
| 마을 주민 `villager` | `balanced`/`compact`/`tall` (seed 변형) | `warm`/`light`/`tan` (seed) | `short`/`short_spiky`/`parted`/`ponytail`/`long_wavy` (seed) / `brown`/`black`/`blonde`/`auburn` (seed) | `none`/`mustache`/`sideburns` (seed, 색은 `match` 또는 hair color) | `calm`/`cheerful` (seed) / `none` | `miller_tunic` 임시 (현재 레시피, **`miller_tunic_bottom`/신발 신규 필요**) → **`commoner_tunic`/`commoner_dress` 신규** | `none` 또는 농촌은 `straw_hat` | `none` 또는 `wheat_sack` | 린넨/갈색/올리브 등 흙빛. 얼굴·머리로 개인차 |
| 농부 `farmer` | `compact` 또는 `balanced` | `tan`/`bronze` | `short` / `brown`/`blonde` | `none` 또는 `mustache` / `brown` | `calm`/`cheerful` | `miller_tunic` 임시 → **`farmer_tunic` 신규(바지+부츠 포함)** | `straw_hat` | `wheat_sack` (쟁기/괭이/낫 신규) | 밀짚 노랑/올리브/흙갈색. 도시 `alderbury`에서 비중 높음 |
| 귀족 `noble` | `tall` | `light` | `slicked_back`/`parted`/`ponytail` / `blonde`/`auburn`/`silver` | `mustache`/`none` (색 `match`) | `calm`/`determined` / `none` | `merchant_coat` 또는 `scholar_robe` 임시 → **`noble_garb` 신규(자수 더블릿/망토)** | `tricorn_hat`/`scholar_cap` 임시 (관/티아라 신규) | `none` 또는 `tome` (홀/부채 신규) | 자주/로열블루/금. `back: blue_cloak` 또는 `crimson_cloak` 레시피 사용 가능. `winchester` 중심 |
| 어부 `fisher` | `balanced` | `tan`/`bronze` | `short`/`curly_messy` / `black`/`brown` | `full`/`mustache` / `match` 또는 `brown` | `calm` / `none` | `miller_tunic` 임시 → **`fisher_coat` 신규(짧은 소매/롤업, 방수천)** | `straw_hat` 또는 `ranger_hood` 임시 (남방머리/고무장화 신규) | `spyglass` 임시 → **`fishing_rod`/생선 바구니 신규** | 바다 남색/소금 흰색/밧줄 황갈색. `bruges` 중심 |
| 거지 `beggar` | `compact` 또는 `tall` | `tan`/`warm`/`bronze` | `curly_messy`/`parted`/`bald` / `brown`/`silver` | `long`/`full`/`sideburns` / `match` | `calm`/`determined` / `none` | **`ragged_tunic`/누더기 신규** (구현 전 `miller_tunic`+어두운 갈색 램프 임시) | `ranger_hood`(후드) 또는 `none` | `none` (구걸 그릇/지팡이 신규; `walking_cane` 에셋 자체가 현재 없음) | 탁한 갈색/회색/올리브. 도시 외곽/골목 배치 |
| 아이 `child` | **현재 없음** — `compact`는 성인 왜소 체형(2.5등신, 수염/어깨 소켓 그대로)이라 대체 불가 | — | — | — | — | — | — | — | **P3 연구 과제 [갭]**: 새 `child` 체형(별도 `CharacterSpec` 비율/소켓/모션/그림자 스케일) 또는 안전한 축소 정책 필요. 현재 엔진에서 "아이"로 보이게 하는 것은 권장하지 않음 |

**공통 갭 정리 (프리셋 표에서 파생)**
- **신규 의상 레시피/에셋**: `tavern_overalls`(+`_bottom` 또는 full_body), `smith_apron_bottom`, `miller_tunic_bottom`, 공용 `commoner_boots`, `priest_robe`, **`bishop_robe`(흰색 한 벌옷)**, `guard_uniform`, `noble_garb`, `fisher_coat`, `ragged_tunic`, `farmer_tunic` 등.
- **신규 헤드기어**: **`bishop_mitre`(흰색 주교모자)**, open helm/kettle hat, 사제 두건/미트라, 관/티아라, 남방 모자 등.
- **신규 무기/소품**: `walking_cane`(기존 참조 누락분), `crosier`(주교 지팡이), `chapel_pulpit`(강단/단상 프랍), `tankard`/mug, 지팡이, 쟁기/괭이, 낚싯대/생선, 구걸 그릇, 창/미늘창/방패, 성서/향로.
- **데이터/코드 지원**: 멜빵(bib+straps) 형태는 `GearRecipe`에 `Bib`/`Straps` 같은 필드가 없으므로 `internal/data/recipes.go` + `internal/gfx/gear_generator.go` 확장 필요. 의상 런타임 색상 오버레이(도시 변형)도 현재 없음 → 레시피 ID로 분리하거나 신규 램프 오버라이드 옵션 필요.

#### P0 첫 프리셋: 선술집 주인/바텐더 상세 **[제안]**

- **체형**: `body_type: broad` (건장한 체격).
- **수염**: 현재 엔진에서 "갈색 수염(brown beard)"을 표현하는 가장 명확한 조합은 **`beard: full` + `beard_color: brown`**이다. `face: brown_beard` 레거시 값도 `Appearance()`에서 `Beard=full`, `BeardColor=brown`으로 해석되지만(§1.2), 새 `NpcSpec`에서는 명시 필드를 쓴다. (`BeardColor: "match"`도 머리색이 `brown`이면 갈색이 되지만, 의도가 분명하도록 `brown`을 명시한다. `brown_beard`를 `Beard`에 직접 넣으면 `renderBeardArt`에서 `short`로 렌더되는 레거시 경로이므로 혼동을 피한다.)
- **의상**: **베이지색 멜빵 한벌옷**은 현재 코드에 없다. `equipment_recipes.yaml`의 outfit은 8종뿐이고 `overalls`/`bib`/`straps`/`멜빵` 문자열은 저장소 어디에도 없다. 구현 옵션:
  1. **(권장) 절차적 레시피**: `internal/data/equipment_recipes.yaml`에 `tavern_overalls`(top 또는 full_body)와 `tavern_overalls_bottom`(bottom)을 추가. `GearRecipe`(`internal/data/recipes.go`)에 `Bib bool`, `Straps bool`(또는 `StrapRamp [3]uint32`)를 추가하고 `internal/data/recipes.go:LoadGearRecipes`는 그대로 사용. `internal/gfx/gear_generator.go`의 `drawGearTorso`(215+)에 앞판(bib)과 어깨끈(straps) 드로잉을 추가하고 `resolveEquippedRecipes`(414+)에서 bottom/shoes 매핑을 연결. `wearable.go:LookupOutfitSlot`(79-88)에서 full_body면 `SlotFullBody`로 매핑하고 `LookupOutfitWearable`(369-378)에서 `HideUnderwear` 처리. 색은 베이지 램프. 장갑/부츠 기본 레시피(`commoner_boots` 등)도 함께 추가.
  2. **(보조/플레이어 노출 시) PNG 레이어**: `internal/gfx/assets/sprites/paperdoll/outfit/tavern_overalls.png`(+ `_down`, `_up`, 128×160)를 추가하고 `qa_test.go:566-590` 임베드 목록/`TestAllPaperDollPNGPartsEmbedded`에 등록. 단, 현재 NPC/플레이어 통합 CPU 경로는 `resolveEquippedRecipes`가 있으면 레시피를 우선하므로, P0 권장은 1번(레시피)이고 PNG는 레거시 fallback/플레이어 인벤토리 노출이 필요할 때 추가한다.
  3. `items.yaml` 등록은 플레이어가 입을 수 있게 할 때만 필요(예: `type: armor`, `avatar_part: tavern_overalls`). NPC 전용이면 `NpcSpec.Avatar.Outfit`만으로 동작한다.
  4. `internal/gfx/qa_test.go`의 임베드/파츠 검증, `gear_generator_test.go`의 레시피/렌더 검증, `cmd/previewproof` NPC 로스터 시트에 자동 포함.
- **행동/서비스**: `services: [{kind: tavern}, {kind: rumor}]`, `placement: {zone: tavern, tile_symbol: "K"}`(또는 내부 좌표; 기존 `tavernInteriorRows`의 K는 x=8..12, y=1), `facing: down`, `idle_anim: lean/work`(신규 연출 훅). P0에서는 `ScreenTavern` 초상화/이름/대사에 이 NPC를 연결하고, 기존 `npc_innkeeper` 정적 PNG는 `portrait_id` 폴백으로 남긴다.

시드 고정 예시(부록 A 참고):

```yaml
# 예시: docs/NPC_BODY_ENGINE_PLAN.md 부록 A / npcs.yaml 확장안 (제안)
- id: innkeeper_borin
  city_id: alderbury
  zone: tavern
  role_key: tavern_keeper
  preset: tavern_keeper
  seed: 424242
  name: { ko: "여관 주인 보린", en: "Innkeeper Borin" }
  role: { ko: "알더베리 백조 여관 주인", en: "Keeper of The White Swan" }
  avatar:
    body_type: broad
    skin: warm
    hair_style: short
    hair_color: brown
    beard: full
    beard_color: brown
    expression: cheerful
    eyewear: none
    outfit: tavern_overalls   # [신규 에셋 TODO] 베이지색 멜빵 한벌옷
    headgear: none
    weapon: none
  placement: { zone: tavern, tile_symbol: "K" }
  facing: down
  idle_anim: work
  services:
    - { kind: tavern }
  portrait:
    mode: auto
    scale: 5
    crop: bust
  dialogues:
    - ko: "어서 오게! 갓 끓인 스튜와 시원한 에일이 준비돼 있지."
      en: "Welcome in! Hot stew and cold ale are ready for you."
    - ko: "백조 여관에서 하룻밤 쉬면 체력과 기력이 온전히 회복되네."
      en: "A night at The White Swan restores your health and stamina in full."
```

#### P0 두 번째 프리셋: 성당 주교/주교(bishop) 상세 **[제안]**

- **역할**: 성당(교회) 주교. 강단(raised pulpit/dais) 위에 서서 신도석(남쪽/플레이어 진입 방향)을 내려다보며, `ScreenChapel`의 예배/치유/기도 서비스와 대화를 담당한다.
- **외형**: `outfit: bishop_robe`(흰색 한 벌옷, alb/cassock), `headgear: bishop_mitre`(흰색 주교모자), `facing: down`, `idle_anim: preach`(정적/상체 미세 호흡). 체형은 `tall` 또는 `balanced`, 피부 `light`, 머리 `silver`(흰 머리 계열은 현재 `silver`가 가장 가깝다), 수염은 젊은 주교 `none` 또는 노주교 `long`/`white_beard` + `silver`.
- **현재 엔진 확인 결과 [현재 코드]**:
  - **흰 로브 없음**: robe 레시피 3종은 `mage_robe`(파랑), `scholar_robe`(갈색), `captain_coat`(남색)뿐(`equipment_recipes.yaml:124-199`). `scholar_robe`/`mage_robe`는 흰색이 아니므로 임시 대체로도 부적합.
  - **주교모자 없음**: 헤드기어 PNG/`LookupHeadWearable` 목록은 `straw_hat`, `iron_helm`, `ranger_hood`, `tricorn_hat`, `wizard_hat`, `scholar_cap`뿐(`wearable.go:355-366`). `wizard_hat`은 뾰족 마법사 모자, `scholar_cap`은 납작 캡이라 mitre(두 봉우리 + 늘어진 끈)와 실루엣이 다르다. `mitre`/`miter`/`bishop` 문자열은 저장소에 없다.
  - **강단/단상 프랍·엘리베이션 배치 없음**: `chapelInteriorRows`(`game/tilemap.go:19-30`)는 `K`(제단 `chapel_altar`는 `x=11,y=1`, `ui/mapview.go:499-507`), `C`(중앙 복도 카펫), `p`(신도석), `L`(촛대), `f`(성수반)만 있다. `NpcPlacement`에 높낮이/단상 필드도 아직 없다(§3.2에서 `ElevationPx` 추가 제안).
- **필요한 신규 에셋/코드 [갭/에셋 TODO]**:
  1. **`bishop_robe` 레시피**: `internal/data/equipment_recipes.yaml`에 `slot: full_body`, `hem: robe`, `collar: high`, `sleeve: full`, `belt: true`, `pauldrons: false`, 흰색/아이보리 `primary_ramp`(예: shadow `0xB7B1A4`, mid `0xE6E1D6`, highlight `0xFAF7F0`), 금색 `trim_ramp`(기존 `[0x8A5C24, 0xD4A042, 0xFFE38A]` 재사용 가능), 선택적 `accent_ramp`(옅은 하늘/금). 스톨/장식 띠가 필요하면 `GearRecipe`에 `Stole`/`Sash` 같은 필드를 추가하거나 `drawGearTorso`(`gear_generator.go:215+`)에 케이프/스톨 드로잉을 추가한다. `wearable.go:LookupOutfitSlot`(79-88)의 `SlotFullBody` 목록과 `LookupOutfitWearable`(369-378)의 `WearModeRobe` 목록에 `bishop_robe`를 추가한다. `resolveEquippedRecipes`(gear_generator.go:414-458)에서 흰 신발/장갑(`bishop_boots`/`bishop_gloves` 또는 기존 `mage_boots/gloves` 재사용)을 매핑한다.
  2. **`bishop_mitre` 헤드기어**: 128×160 PNG `internal/gfx/assets/sprites/paperdoll/head/bishop_mitre.png`(+ `bishop_mitre_up.png`; 기존 head 파츠처럼 후면 뷰용 `_up`). 흰 천 + 금색 밴드/십자 장식, 챙 대신 이마 위에 앉는 형태. `wearable.go:LookupHeadWearable`에 `WearModeCap` + `ClipHairAbove: LegacyWearableSockets.BrowLineY`(+ 필요 시 `OffsetY`)로 등록해야 머리카락이 뚫고 나오지 않는다. 레거시 `head:` 값 호환이 필요하면 `internal/data/appearance.go:50-56`의 `Headgear` 매핑에 추가한다. `assets.go:15`의 `paperdoll/*/*.png` 임베드와 `loadEmbeddedParts`(`paperdoll.go:75` `loadDir("head", ...)`)는 새 PNG를 자동 로드하지만, `qa_test.go:566-590`의 `AllPaperDollPNGPartsEmbedded` 기대 목록, `TestHatsNeverCoverEyes`(qa_test.go:225), `TestHatClippingCompositeNeverPokesAboveBrim`(hair_beard_generator_test.go:349, 현재 caps 하드코딩 목록)에 `bishop_mitre`를 추가해야 한다. `cmd/previewproof`의 `hat clipping` 케이스에도 포함한다.
  3. **강단 프랍 `chapel_pulpit`**: `internal/gfx/assets/sprites/props/chapel_pulpit.png`(또는 절차적 `ui`/`gfx` 드로잉)과 `assets.go:147-154` props 로드 목록, `qa_test.go:456-475` 임베드 검증 목록에 추가. `chapelInteriorRows`에 강단 타일(예: `P`)을 추가하거나 `NpcPlacement`의 `x,y`로 배치한다.
  4. **(선택) 플레이어 노출 시**: `internal/data/items.yaml`에 `bishop_robe`(`type: armor`, `avatar_part: bishop_robe`)와 `bishop_mitre`(`type: head`, `avatar_part: bishop_mitre`) 아이템 추가. NPC 전용이면 불필요.
- **강단 배치·Y정렬·발 위치 [제안]**:
  - `chapelInteriorRows` 기준 제단은 `(11,1)`(`chapel_altar`), 신도석 `p`는 4·6행, 중앙 카펫 `C`는 9~13열이다. 중앙 강단을 새로 둘 경우 **`x=11, y=2`**(제단 바로 앞, 신도석 북쪽)에 `chapel_pulpit`을 배치하고 주교를 그 위에 세워 `DirDown`(남쪽 신도석/입장한 플레이어 쪽)을 바라보게 한다. 중앙 통로를 비워야 하면 측면 강단(예: `x=13, y=3`)으로 대체 가능.
  - `NpcPlacement`에 `ElevationPx int`(월드 픽셀 기준, 예: 2~3 world px ≈ 탐험 72px 화면에서 8~12px 상승)를 추가한다. `renderChapelWalkableScene`이 강단 프랍 엔티티를 방출할 때 `ScreenY`를 강단 바닥 기준으로 두고, 주교 월드 엔티티는 `ScreenY = baseScreenY - elevation`(world px)로 올린다. `drawExplore`의 `groundY = innerY + (ScreenY - camY)*scale + 2`(app.go:1199-1200, 1274 Y-sort)가 그대로 적용되어 발 위치·그림자·정렬이 일관된다. 강단 위 발밑 그림자는 강단 상판에 그려지도록 `groundY`를 상승분만큼 올리고, `ElevationPx`는 `scale` 적용 전 월드 단위로 정의해 해상도/확대에 독립적으로 유지한다.
  - **레이어 순서**: 강단을 단일 스프라이트로 그리면 주교가 강단 앞면에 가려지거나 위로 떠 보인다. `chapel_pulpit`을 **뒤판(back) + 앞 난간/앞판(front)** 두 레이어로 나눠(또는 `drawEnt`에 `frontOverlay`/`sortBias` 추가) 뒤판은 주교 `groundY`보다 낮은 sortY, 앞판은 주교보다 큰 sortY로 그린다. `sort.SliceStable`(app.go:1274)과 `renderChapelWalkableScene`의 `ops/entities` 정렬(mapview.go:533-537)을 유지하면 된다. 플레이어도 강단 앞판 뒤/앞을 자연스럽게 오갈 수 있어야 하므로 강단 타일은 고체/충돌 영역으로 두어 플레이어가 단상에 올라가지 못하게 한다(`isSolidTile` 또는 chapel 전용 충돌).
  - **상호작용 연결 [제안]**: `services: [{kind: chapel}]`. `NearbyFacility`(tilemap.go:296-336)의 `ZoneChapel` 분기에 강단 타일(예: `P`) 또는 주교 엔티티 근접을 추가한다. `K`(제단)는 기존처럼 `ScreenChapel`을 열고, 강단의 주교에게 E를 누르면 `ScreenDialogue`(주교 설교/대화)를 열거나 `ScreenChapel`로 진입하게 한다. 권장: **강단 NPC E → 주교 대화(`ScreenDialogue`, `NpcSpec.Dialogues`/`DialogueSets`) → 마지막 줄 이후 `ScreenChapel` 서비스 메뉴(기도/봉헌 치유)로 연결**하고, `ScreenChapel`(`app.go:1718-1746`)의 정적 `npc_priest` 초상화·이름·인사말은 도시별 `bishop`/`priest` NPC의 생성 초상화·`Name.Get(lang)`·대사로 대체(없으면 기존 `npc_priest` PNG/`chapel.greeting` 폴백). `ChapelPray`/`ChapelHeal` 로직(`world.go:65-88`)은 그대로 둔다.
  - **도시 적용**: 4개 도시 모두 `A`(성당)가 있으므로 도시별 주교/사제를 둘 수 있다. 기본 예시는 `winchester`(왕국 대성당)이며, 다른 도시는 같은 `bishop` 프리셋에 city seed/변형을 적용하거나 `priest`/`bishop`을 겸용할 수 있다.

### 3.5 도시/지역 변형 · 시간/상태 변형 **[제안]**

**도시 ID는 `world.yaml`의 실제 4개 도시만 사용한다.**

| city_id | 도시 성격 (world.yaml) | 기본 시각 모티프 | 선호 프리셋/의상 | 팔레트/변형 아이디어 |
|---|---|---|---|---|
| `alderbury` | 농업 장원(밀, 사과주, 목재) | 밀짚모자, 밀 이삭, 린넨, 과수원 | `farmer`, `villager`, `tavern_keeper` | 밀 노랑/올리브/흙갈색; `straw_hat` 비율 높음; `wheat_sack` 소품; 낮에는 모자, 밤에는 `none` 변형 |
| `eisenberg` | 산악 철광 도시(철광석, 석탄) | 대장간/갱도, 두꺼운 가죽, 철회색 | `blacksmith`, `town_guard`, `villager` | 철회색/녹슨 주황/숯검정; `smith_apron`, `forge_hammer`; 추운 밤에는 `back: traveler_pack`/`ranger_hood` 변형 |
| `bruges` | 플랑드르 무역항(소금, 향신료, 비단) | 항구, 돛, 이국 상인 | `merchant`, `fisher`, `town_guard` | 남청/소금 흰색/황갈색; `captain_coat`/`tricorn_hat`; 바다 안개/저녁 변형(색상 틴트) |
| `winchester` | 왕국 옛 수도(대성당, 귀족 시장) | 성당, 왕실, 연대기 | `bishop`, `priest`, `noble`, `town_guard`, `merchant` | 자주/로열블루/금/아이보리; `scholar_robe`, `tricorn_hat`; 경비병 사시 색 진홍/금; 대성당 주교(`bishop_robe`/`bishop_mitre`) 배치 |

- **도시 변형 적용 방식 [제안]**: 1차는 `cityVariants` 테이블로 `NpcAvatarOverride`를 덮어쓰는 방식(예: `bruges.guard.back = blue_cloak`, `winchester.guard.accent`는 신규 레시피 `guard_uniform_winchester`). 2차로 `NpcSpec.Variants`에 `when: "city:bruges"` 오버레이를 허용한다. 현재 `GearRecipe`는 레시피별 램프 고정이고 레거시 PNG outfit은 런타임 램프 오버레이가 없으므로, 색 변형은 **신규 레시피 ID** 또는 `RenderGearLayerCPU`에 선택적 램프 오버라이드 인자를 추가하는 방식으로 구현한다.
- **도시별 전용 NPC 생성 [제안]**: 시드에 `cityID`가 포함되므로 같은 `role_key`라도 도시가 다르면 기본 변형(피부/머리색 등)이 달라진다. 단, 오너가 지정한 `tavern_keeper`처럼 고정 외형이 중요한 프리셋은 `Vary` 목록을 비워 도시와 무관하게 동일하게 유지할 수 있다.
- **시간대 변형**: `internal/game/state.go:38-56`의 `TimeOfDay`(Morning/Noon/Evening/Night)와 `DayMinutes`(0..1439)가 이미 존재한다. 제안:
  - P1: NPC `drawEnt`에 `nightFx`를 켜서 기존 야간 틴트(`app.go:1334`)를 적용하고, 실내/조명 근처 예외를 둔다. 현재는 NPC만 `nightFx:false`다.
  - P2: `Schedule`로 시간대별 배치 변경(예: 농부는 낮에 밭/`straw_hat`+`wheat_sack`, 밤에는 선술집/집 앞, 경비병은 밤에 성문/횃불 근처). `IdleAnim`/`DialogueSets`도 시간대별 전환.
  - P2: 상태 변형(비/축제/퀘스트 완료/시장 붐)은 기존 파츠 조합으로만 우선 구현(예: 밤 `ranger_hood`/`blue_cloak`, 낮 `straw_hat` 제거, 퀘스트 준비 시 `expression: cheerful`). 새 소품(우산/랜턴)은 에셋 TODO.
  - 일정은 `DayMinutes`+seed의 결정론적 함수로 계산해 저장 파일에 NPC 상태를 저장하지 않아도 되게 한다(퀘스트/관계 플래그만 저장).

### 3.6 렌더링 통합 **[제안]**

```text
NpcSpec (YAML/코드)
   │ ResolveNpcSpec (순수, 결정론)  ──▶ ResolvedNpcSpec{Avatar.Appearance(), digest}
   │
   ├─ [월드 스프라이트: 72px, 4방향, idle/walk/sit]
   │    per-NPC HumanoidMotion (map[npcID]*HumanoidMotion, phase from seed)
   │    MotionPose → PaperDollRenderer{Spec: avatar}.Render(pose)
   │    → PaperDollComposer cache (key includes spec digest+dir+frame+action+blink+rig)
   │    → drawExplore drawList{sp, targetH:72, flip, groundY} (Y-sort/SHADOW/야간틴트)
   │
   ├─ [초상화: 대화 128×128 / 시장·게시판·마차 56~64px / 선술집·예배당 128~160px]
   │    NpcPortraitCache[digest+crop+scale] → RenderAvatarCPU(avatar, idlePose, 5) (320×400)
   │    → bust crop (머리+어깨) nearest scale → drawPortraitBox (화면 비율 유지)
   │    * Portrait.Mode=="static" 또는 PortraitID만 있으면 기존 정적 PNG 우선(레거시 호환)
   │
   └─ [프리베이크(atlas) 옵션]
        빌드 타임 도구가 고정 로스터(역할×방향×idle/walk)를 128×160 PNG/아틀라스로 베이크
        → Assets.NpcSprites 로드 → 런타임 CPU 합성 비용 0 (동적 seed NPC만 런타임 합성)
```

**월드 스프라이트 통합 세부**
- `drawExplore`의 기존 `case "npc"`(app.go:1187-1212)를 유지하되 `a.npcMotion` 1개 대신 `a.npcMotions map[string]*HumanoidMotion`(ID 키)로 교체한다. 초기 phase는 `seed`에서 유도(`NewHumanoidMotion(0.2 + float64(seed%1000)/1000.0)`)해 NPC마다 호흡/깜빡임이 겹치지 않게 한다.
- **4방향**: NPC 기본 facing은 `NpcSpec.Facing`(기본 `down`). 플레이어가 2타일 이내 상호작용 반경에 오면 플레이어 위치 기준으로 `DirLeft/DirRight/DirDown/DirUp` 중 하나로 전환한다(대각선이면 dx 우선 또는 더 큰 축). `HumanoidMotion.SetFacing`/`Trigger`를 사용한다.
- **DirLeft 미러 주의**: `PaperDollRenderer` 경로는 `ComposePose`가 `DirLeft`를 `DirRight`로 바꿔 렌더하고 호출자가 `flip`해야 한다(paperdoll.go:186-190). 반면 `RenderAvatarCPU`를 직접 부르면 내부에서 `DirLeft`를 미러한다(preview_cpu.go:109-113). 혼용 시 이중 반전이 생기므로 NPC 월드 경로는 **`PaperDollRenderer` + `flip: pose.Facing == DirLeft`**로 통일하고, 초상화/proof의 `RenderAvatarCPU` 직접 호출은 `DirLeft` 미러 동작을 그대로 따른다.
- **idle/walk/sit**:
  - idle: `IdleClip`의 호흡/깜빡임을 그대로 사용(이미 `HumanoidMotion.Pose`가 처리).
  - walk: `HumanoidMotion.Trigger(MotionWalk, dx, dy)` + `Update()`; `OffsetX/OffsetY`로 타일 간 보간(기존 플레이어와 동일). 엔진 타일 이동 이벤트(`NpcMoveEvent`, `StepMonsters`와 유사)와 연결.
  - sit: `MotionState == MotionSit`은 `solveBodyForSpec`이 이미 자세를 계산한다(body_pose.go:142-151, 221-227). `SitClip`/`base_sit_*` 시트도 있다. NPC용 `idle_anim: sit`을 허용하되 `MotionSit`의 `Phase`를 고정(예: 500)해 정지 자세로 캐시한다.
  - **현재 CPU 경로 한계**: `composePaperDollCPU`는 `baseFrameForSpec(pose.Action, pose.Phase)`를 쓰고 `pose.Frame` 문자열을 직접 보지 않는다. `base_sheet`의 `base_sit_*` 시트는 `baseRenderer`/`BaseSheetName` 경로용이다. `MotionSit`은 Action 기반으로 동작하므로 `Action: MotionSit`을 사용하면 통합 CPU 경로에서도 앉은 자세가 나온다. 단, `IdleClip`의 Rig 오프셋(호흡/고개)이 `hyb` 캐시 키에 없으므로(§1.4) idle 캐시가 고정될 수 있다 → P1에서 캐시 키를 보강하거나 NPC idle은 사전 계산된 소수 프레임으로 고정한다.
- **Y-sort/레이어**: `drawList`는 `groundY` 기준 `sort.SliceStable`(app.go:1274)이며 그림자는 `DrawGroundShadow`, 야간 틴트는 `nightFx`(app.go:1334)다. NPC도 같은 `drawEnt`에 넣어 건물/나무/플레이어/다른 NPC와 자연스럽게 앞뒤가 정렬된다. NPC가 여러 명일 때는 각자 고유 `groundY`(=타일 `ScreenY`)를 사용한다.
- **캐시/캐시 키**:
  - NPC는 `AvatarSpec`이 고정이므로 `PaperDollComposer`의 기존 캐시를 그대로 쓸 수 있다. 다만 `w26` 키 누락 필드(HairStyle/Beard/BeardColor/Expression/Eyewear)와 `hyb` 키 Rig 누락을 NPC 공용 캐시 키 함수(`NpcCacheKey(spec, pose)` 또는 `AvatarCacheKey`)로 통합해 수정한다. 키에는 최소한 `digest(BodyType, Skin, HairStyle, HairColor, Beard, BeardColor, Expression, Eyewear, Head, Headgear, Outfit, Back, Weapon, Appearance 정규화 결과)` + `Facing` + `Action/Phase(양자화)` + `Frame` + `Blink` + `Rig`(양자화) + `CharSpec` 버전이 들어가야 한다.
  - NPC 전용 캐시 상한 권장: 렌더 캐시 최대 1024개(기존 512 `clear` 정책은 NPC 추가 시 재계산 thrash가 생길 수 있음). 삽입 순서 기반 LRU(또는 세대 교체)로 바꾸고, `digest`가 고정된 NPC는 프리베이크로 우선 채운다.
  - **캐시 키 수 계산 예시**: 1 NPC가 4방향 × idle 8프레임(호흡 2단계 × blink 2단계 × dir 등) + talk 4프레임 + walk 8프레임이면 약 36~60개. 8명이면 300~480개로 기존 512 상한에 근접한다. NPC idle을 2~4프레임으로 양자화하고 프리베이크를 쓰면 상한 내에서 안정적이다.
- **초상화 통합**:
  - 대화: `drawDialogue`(app.go:1537-1585)에서 `npc.PortraitID` 정적 PNG가 있으면 우선 사용(레거시 4명 및 HD 대체용), 없으면 `NpcPortraitCache`의 생성 초상화를 사용한다. `Portrait.Mode: "rendered"`면 정적 PNG가 있어도 생성 초상화를 쓴다.
  - 생성 초상화는 `RenderAvatarCPU(avatar, MotionPose{Frame:"idle", Action: MotionIdle, Facing: DirDown, ScaleY: 1}, 5)`(320×400)에서 머리~상반신 영역을 잘라 `128×128`(대화), `160×160`(예배당), `128×128`(선술집), `64×64`(시장/마차), `56×56`(게시판)에 맞춘다. `drawPortraitBox`(app.go:1656-1670)는 현재 이미지 비율을 박스에 맞춰 늘리므로, 정사각형이 아닌 원본은 비율 유지(letterbox/crop)하거나 정사각형으로 미리 crop한 이미지를 넘긴다.
  - 캐시 키: `digest + crop + scale + stateVariantDigest`; 초상화는 대화 열 때 1회만 생성하면 비용이 작다.
- **프리베이크/아틀라스 옵션**:
  - 고정 스토리 NPC(도시별 4~8명, 총 16~32명 예상)를 빌드 타임에 4방향 × {idle, walk 8, talk, sit}로 베이크해 `internal/gfx/assets/sprites/npc/<id>/...png`로 임베드하는 안. **주의**: 현재 `assets.go:15`의 embed 패턴은 `assets/sprites/*/*.png`(한 단계)이므로 `assets/sprites/npc/<id>/*.png` 2단계 구조는 임베드되지 않는다. 1단계 파일명(`assets/sprites/npc/<id>_<dir>_<frame>.png`)으로 두거나 embed 패턴을 확장해야 한다. `qa_test.go`의 128×160/무검정/무반투명 검사에도 추가한다.
  - 메모리 추정: 128×160 RGBA 1장 ≈ 80KB. 1 NPC가 4방향 × (idle 1 + walk 8 + talk 1 + sit 1)=44장이면 ≈ 3.5MB(압축 전), 16명이면 ≈ 56MB로 부담이 크다. 권장은 **프레임을 8방향/보행 4프레임 등으로 축소하거나 아틀라스+GPU 텍스처로 묶고**, 동적 시드 NPC는 런타임 `PaperDollComposer` 캐시로 처리하는 하이브리드다.
  - 성능 예산 제안: 화면 동시 표시 NPC ≤ 8~12명, 존당 등록 NPC ≤ 24명, 60fps에서 NPC 렌더로 인한 추가 프레임 시간 ≤ 1ms(캐시 히트 시 0, 신규 합성 1회만). 동적 NPC가 많은 경우 `ResolveNpcSpec`은 로드/존 진입 시 1회만 계산하고 `NpcVisual`을 캐시한다.

### 3.7 행동·연출 **[제안]**

| 연출 | 구현 | 현재 엔진 의존 |
|---|---|---|
| idle 호흡/눈 깜빡임 | `HumanoidMotion` IdleClip + seed 기반 phase offset | `IdleClip`, `HumanoidMotion.Pose` (motion.go:93-117, 345-417) |
| 플레이어 응시 | 상호작용 반경(2타일) 진입/대화 시작 시 NPC facing을 플레이어 쪽으로 (`SetFacing`/`Trigger`) | `FacingDir`, `HumanoidMotion.SetFacing` |
| 대화 끄덕임 | `Trigger(MotionTalk, 0, 0)` + `Update()`; 현재 공용 `npcMotion` → NPC별 motion으로 | `TalkClip` (motion.go:173-189) |
| 순찰/배회 | `NpcPlacement.Patrol/WanderRadius` + `Engine.StepNPCs(tick)`가 타일 이동 이벤트를 방출, 앱이 `Mock`처럼 `NpcMotion` 보간 | `StepMonsters`(tilemap.go) 패턴 재사용 [제안] |
| 작업 연출 | `IdleAnim` 훅: `hammer`(대장장이: `forge_hammer` + 느린 `MotionAttack` 루프), `read`(학자: `tome` + `MotionTalk`/idle 변형), `pray`(사제: 정적 자세), `stir/lean`(바텐더: 상체 기울임) 등. 새 `MotionClip`은 `MotionRegistry.Register`로 추가 가능 | `MotionRegistry`, `MotionClip` (motion.go:50-56, 209-235) — 일부 신규 클립 제안 |
| 앉기 | `MotionSit` + `SitClip`(고정 phase) | body_pose.go:142-151, 221-227; `base_sit_*` 시트 |
| 이름표 | 현재 `[E]` 말풍선 + 하단 프롬프트만 있음. NPC 머리 위 소형 이름표(옵션: 근접/대화 중만) 제안. 72px에서 가독성 위해 1~2단어 이름 또는 `Name.Get(lang)` 축약 | `LocalizedText.Get(lang)`, `drawText` |
| 대화 UI | 현재 `drawDialogue`(초상화+이름·역할+페이지+줄바꿈) 재사용. 상태별 `DialogueSets`/퀘스트 마커는 훅으로 확장 | app.go:1537-1585 |
| 상점/시설 UI | 기존 `ScreenTavern`/`ScreenMarket`/`ScreenChapel`/`ScreenBoard`/`ScreenTravel`을 유지하고 초상화·이름·인사말만 NPC 스펙에서 주입 | app.go:1672+, i18n locale |
| 퀘스트 마커 | P3: NPC 머리 위 `!`/`?` 표시, `QuestDef`에 giver/turn-in NPC 참조 [제안] | `quests.yaml`, `drawBoard` |

- `npcMotion` 현재 동작: `ScreenExplore`에서 E/Enter로 상호작용하면 `MotionTalk` 트리거(app.go:577), `ScreenDialogue`에서 다음 줄마다 `MotionTalk`(app.go:604). NPC별 motion으로 바꾸면 대화 중인 NPC만 Talk하고 다른 NPC는 idle을 유지해야 한다.
- `IdleAnim`은 NPC movement와 독립적으로 동작해야 하며, `MotionController` 상태가 walk 중이면 walk가 우선한다.

### 3.8 데이터/상호작용 연결 **[제안]**

**현재 구조와의 접점**
- `Engine.ActiveNPCID`/`DialogueIdx`/`StartDialogue`/`AdvanceDialogue`(state.go:142-190)는 도시 NPC 1명만 다룬다. `CurrentNPC()`는 `ActiveNPCID`로 `NPCDef`를 찾는다.
- `NearbyFacility()`/`Interact()`(tilemap.go:296-361)는 타일 rune `T/A/M/B/N/K/R`으로 시설을 식별한다.
- `ScreenTavern`/`ScreenChapel`/`ScreenMarket`/`ScreenBoard`/`ScreenTravel`은 `drawTavern` 등에서 정적 초상화/고정 i18n 문구를 사용한다.
- 시설 로직: `game/tavern.go`(TavernMenu, EatItem, RestAtTavern, HearRumor, CityQuests, InteractQuest), `game/economy.go`(시장 가격), `game/world.go`(EnterTavern/EnterChapel/ReturnToTown), `game/inventory.go`(장비/아바타 동기화).

**제안 연결 방식**
1. **도시/존 NPC 목록**: `Catalog`에 `NPCsByCity map[string][]data.NpcSpec`(및 `NPCsByZone`), 기존 `NPCByID`/`NPCByCity`는 호환을 위해 유지(첫 번째/`tile_symbol:"N"` NPC를 `NPCByCity`에 채움). `LoadCatalog`에서 새 `NpcSpec` 필드 로드 + `ResolveNpcSpec` 검증. `N` 타일 외 추가 NPC는 `Placement.X/Y`와 `Engine.NPCStates`로 배치하고, 기존 `N` 타일은 그대로 지원한다.
2. **동적 배치/충돌**: `Engine`에 `NPCStates map[string]NpcRuntimeState{ID, Zone, TileX, TileY, Facing, Motion...}` 추가. `Move`/`StepMonsters`처럼 `StepNPCs`가 스케줄/순찰을 진행한다. 현재 `'N'`은 `isSolidTile`에 포함되지만(tilemap.go:105-122), 동적 NPC는 타일이 아니라 엔티티로 두고 충돌(원하면 통과 불가)은 별도 처리한다.
3. **상호작용 대상 식별**: `Save/Engine`에 `InteractNPCID`를 추가해 `NearbyFacility`가 가장 가까운 NPC를 찾고 `StartDialogue(npcID)`가 해당 NPC를 열게 한다. 기존 `StartDialogue()`(인자 없음)는 호환 래퍼로 유지.
4. **서비스 훅**: `NpcSpec.Services`의 `Kind`를 기존 화면/로직에 매핑한다.
   - `tavern`: `ScreenTavern`(음식/휴식/소문), `EnterTavern`/`tavernInterior`의 `K` 카운터와 연결. `drawTavern`의 `npc_innkeeper` 자리에 도시 `tavern_keeper` NPC의 생성 초상화와 `Name.Get(lang)`을 사용; 없으면 기존 정적 PNG/`tavern.greeting` 폴백.
   - `market`: `ScreenMarket`의 `npc_merchant` 자리(도시별 `market` 서비스 NPC). 시장 가격 로직(`RefreshMarket`, `BuyPrice` 등)은 그대로.
   - `chapel`: `ScreenChapel`의 `npc_priest` 자리. `ChapelPray`/`ChapelHeal` 로직은 그대로.
   - `quests`: `ScreenBoard`의 `npc_guildmaster` 자리. 퀘스트는 `quests.yaml`의 `city_id` + `CityQuests()`/`InteractQuest()` 그대로. P3에서 `QuestDef.GiverNPCID/TurnInNPCID`를 추가해 NPC 대화와 연결.
   - `travel`: `ScreenTravel`의 `npc_coachman` 자리.
   - `dialogue`: town/world 대화. `Services`가 비어 있으면 기본 대화형(기존 npcs.yaml 4명과 호환).
   - `rumor`/`shop`: `HearRumor`/미래 상점 화면에 연결(훅만 예약).
5. **초상화 일원화**: 시설 화면 `drawTavern`/`drawChapel`/`drawMarket`/`drawBoard`/`drawTravel`의 `a.assets.Portraits["npc_*"]` 직접 참조를 `a.npcPortrait(serviceKind, cityID, fallbackKey)` 같은 헬퍼로 감싼다. 정적 PNG가 있으면 폴백으로 유지하고, NPC 스펙이 있으면 생성 초상화/이름을 우선한다. 이렇게 하면 기존 HD 초상화를 한 장도 삭제하지 않고 점진적으로 교체 가능하다.
6. **대화/상태 저장**: `Engine`의 `Day`, `DayMinutes`, `Time`, `Quests`를 이용해 스케줄/상태는 결정론적으로 계산한다. 세이브(`game/save.go`)에는 NPC 외형(큰 데이터)을 저장하지 않고 `seed/presetVersion`만 저장하거나 아예 계산하므로 세이브 호환성이 유지된다. 대화 진행 플래그/호감도/퀘스트만 저장한다.
7. **이중언어**: 이름/역할/대사는 `LocalizedText` + `Get(lang)` 유지. 선술집 인사말 같은 하드코딩 i18n 문구는 NPC 대화가 있으면 대체하고, 없으면 기존 키를 폴백으로 둔다.

---

## 4. 검증·품질 계획 **[제안]**

### 4.1 자동 테스트

| 목적 | 테스트(제안) | 재사용/기준 |
|---|---|---|
| **결정론: seed→stable PNG** | `TestNpcSpecDeterminism`: 같은 `NpcSpec`을 2회/서로 다른 goroutine에서 `ResolveNpcSpec` → `AvatarSpec`/digest 동일. `TestNpcRosterStablePNG`: 대표 로스터(역할×도시×seed)를 `RenderAvatarCPU(spec, pose, 2)`로 2회 렌더해 `bytes.Equal`/SHA-256 동일, 동일 프로세스 재실행(`go test -count=2`)에서도 동일. 선택적으로 릴리스 게이트용 golden hash(아트 변경 시 의도적으로 갱신) | `hair_beard_generator_test.go`의 deterministic 테스트 패턴, `body_eye_test.go`의 bytes.Equal 패턴 |
| **눈/얼굴 가림 없음** | `TestNpcRosterEyesUncovered`: 모든 NPC 프리셋(4체형×4방향)에서 `DrawHead`/`RenderAvatarCPU` 전후 눈 픽셀 영역이 머리카락/수염/모자로 덮이지 않음. `TestHairNeverCoversEyes`, `TestBeardKeepsUpperFaceAndMouthClear`, `TestBeardKeepsUpperFaceAndMouthClear`를 NPC 로스터 조합으로 확장. `DirUp`은 눈/수염 레이어가 없어야 함 | `hair_beard_generator_test.go:156,193`, `body_eye_test.go` |
| **모자 클리핑** | `TestNpcRosterHatClipping`: `straw_hat/tricorn_hat/scholar_cap/wizard_hat` + 로스터 머리 스타일 조합에서 모자 위로 머리카락이 튀지 않고, 눈썹선 위 클리핑/쐐기 아래 머리선 유지. 4체형 모두에서 `FittingOffsetsFor` 적용 후 검증 | `hair_beard_generator_test.go:311,349`, `qa_test.go:225` |
| **4방향×4체형 매트릭스** | `TestNpcRoster4x4Matrix`: 역할 프리셋별 `balanced/compact/broad/tall` × `DirDown/DirRight/DirUp/DirLeft` 렌더, 128×160 bounds/최소 불투명 픽셀/발 정렬/캔버스 가장자리 미접촉. `DirLeft`는 `PaperDollRenderer` 경로와 `RenderAvatarCPU` 직접 경로의 미러 일관성 확인 | `TestFourBodyTypesDistinctAndGrounded`, `TestHairAndBeardCompositeAllBodyTypes` |
| **파츠 유효성** | `TestNpcCatalogSpecsValid`: `npcs.yaml` + 모든 프리셋의 `AvatarSpec`이 실제 존재하는 ID(outfit 레시피/PNG, headgear, weapon, hair, beard, skin, body_type)만 참조. `walking_cane`/`miller_tunic_bottom` 같은 누락을 즉시 실패로 검출. `Appearance()` 적용 후 결과가 안정적인지도 검증 | `TestAllPaperDollPNGPartsEmbedded`, `gear_generator_test.go` |
| **캐시/렌더 일관성** | `TestNpcCacheKeyAndMotion`: idle blink/호흡이 캐시에 갇히지 않음(또는 의도된 프레임 양자화), `PaperDollRenderer` vs `RenderAvatarCPU` 출력 일치, 캐시 상한 초과 시 LRU 동작. `go test -race` 가능 | paperdoll.go 캐시, preview_cpu.go |
| **데이터/상호작용** | `TestTownNPCsAndDialogueFlow` 확장: 도시별 다중 NPC/배치(`N`+좌표)/서비스 훅(`tavern/market/chapel/board/travel`)/결정론적 시간대 배치. `TestNpcScheduleDeterminism`: 같은 Day/DayMinutes+seed → 같은 위치/외형 | `engine_test.go:281-312` |
| **강단 배치/Y-sort** | `TestChapelPulpitNpcPlacement`: `chapel_pulpit` 위치에서 주교의 `groundY` 오프셋(`ElevationPx`)/뒤판·앞판 정렬 순서/플레이어 통행 불가/강단 접근 상호작용(`NearbyFacility`/`Interact`) 및 `ScreenChapel` 연결 검증 | `renderChapelWalkableScene`, `drawExplore` drawList, `tilemap.go` |
| **상수/스프라이트 규칙** | 새로 베이크/임베드하는 NPC PNG가 `TestZeroBlackOrSemiAlphaArtifactsOnAllSprites`/`TestZeroWhiteGrayEdgeFringeOnAllSprites`/`TestAllPaperDollPNGPartsEmbedded` 규칙을 통과하는지 | `qa_test.go:514,566,628` |

> 결정론 주의: Go map을 순회해 파츠를 고르거나 `math/rand` 전역 시드를 쓰면 실패한다. `AllHairStyles` 등 엔진 목록에 새 스타일을 추가해도 기존 NPC 외형이 바뀌지 않도록 역할별 고정 변형 목록/버전을 사용한다.

### 4.2 프루프 시트 (`cmd/previewproof` 확장) **[제안]**

- `cmd/previewproof/main.go`의 `PreviewCase`/`buildCases(preset)`(297)에 `Category: "npc"`를 추가하거나, 별도 `-npc-roster` 플래그/`cmd/npcproof`를 둔다. 권장은 기존 `previewproof`에 `-preset npc`(또는 `npc-full`)을 추가하고 `-out proof/npc`로 실행하는 것.
- 생성할 시트(예):
  1. `npc_roster_sheet.png`: 행 = NPC 로스터(역할/id/도시/seed digest), 열 = 72px 4방향 + 240px 카드 + 400px(상세) + 대화용 128px bust crop. 기존 `buildThreeStageComparisonSheet`/`buildCompactGridSheet`의 라벨/발 기준선/QA 배지 스타일 재사용.
  2. `npc_body_matrix.png`: 역할×4체형(balanced/compact/broad/tall) 실루엣 매트릭스(정면/측면).
  3. `npc_city_variants.png`: 도시별(alderbury/eisenberg/bruges/winchester) 변형 + 낮/밤 상태 변형.
  4. `npc_tavern_keeper_p0.png`: P0 승인용 — `broad` + `full/brown` 수염 + 베이지 멜빵 한벌옷(`tavern_overalls`)의 4방향/72px/240px/400px/초상화.
  5. `npc_bishop_p0.png`: P0 승인용 — 흰 `bishop_robe` + 흰 `bishop_mitre` 주교가 `chapel_pulpit` 강단 위에서 `DirDown`으로 선 장면(강단 앞판 Y-sort 포함)과 4방향/초상화.
- 기존 QA(`evaluateQAReport`: 해상도, bbox, 투명 여백, foot drift, clipping 등)에 NPC 케이스도 포함하고, `qa-report.json/md`에 NPC 섹션(또는 `category:"npc"`) 추가. `cmd/previewproof/README.md`의 3단계 표/명령어 예시도 갱신.
- `cmd/previewproof`는 GPU가 아닌 CPU `RenderAvatarCPU` 기반이므로, 추가로 `TestNpcPaperDollRendererParity`에서 `PaperDollRenderer.Render`(Ebiten 컨텍스트가 필요한 경우 별도 빌드 태그/테스트 전략) 또는 `RenderAvatarCPU`와 `composePaperDollCPU` 결과가 같은지 검증한다. Ebiten 테스트가 어려우면 `cmd/previewproof`가 `RenderAvatarCPU` 경로로 NPC를 검증하고, 게임 런타임은 `PaperDollRenderer`가 같은 CPU 합성 결과를 캐시하는지 단위 테스트로 확인한다.

### 4.3 시각 검토 체크리스트 **[제안]**

- **72px 탐험**: 32px 타일 위에서 발이 지면에 붙고 그림자/발 기준선이 어긋나지 않는가. 건물/나무/다른 NPC와 Y-sort가 자연스러운가. 4방향 실루엣이 구분되는가(DirUp에서 뒷머리/망토, DirLeft 미러가 비대칭 소품을 잘못 뒤집지 않는가).
- **역할 구분**: 72px에서도 역할(대장장이/사제/주교/경비병/농부/상인/바텐더)이 실루엣과 색으로 구분되는가. 같은 역할 군집에서도 seed 변형으로 개인차가 보이되 과하지 않은가.
- **주교/강단**: 흰 `bishop_robe`가 배경 성당의 밝은 대리석/스테인드글라스와 충분히 구분되고 금색 트림/십자 장식이 72px에서도 읽히는가. 흰 `bishop_mitre`가 흰 머리/후광과 뭉개지지 않고 챙 클리핑이 자연스러운가. 강단 위에서 `DirDown`으로 신도석/플레이어를 바라보며, 뒤판/앞 난간 Y-sort가 발·그림자와 정확히 맞고 플레이어가 단상에 올라가지 않는가.
- **얼굴/수염/모자**: 눈·눈썹이 머리카락/수염/모자 챙에 가리지 않는가. 수염이 입/코를 덮지 않는가. 모자 챙이 눈썹선 위에 있고 뒤/옆에서 머리카락이 튀지 않는가. `DirUp`에서 얼굴 파츠가 보이지 않는가.
- **의상 피팅**: 4체형(특히 broad/tall)에서 소매/어깨/허리/발이 뜨거나 파고들지 않는가. `miller_tunic`/`smith_apron`처럼 하의가 빠진 구간이 없는가. `tavern_overalls`의 멜빵끈/앞판이 어깨와 가슴에 자연스럽게 붙는가.
- **도구/무기**: 손 소켓(`HandX/Y=82/112`)에 망치·책·망원경·곡물자루 그립이 맞는가. DirLeft에서 무기가 반대로 가지 않는가. 후면(DirUp)에서 망토/무기 Z순서가 맞는가.
- **초상화**: 대화/시설 초상화가 128×128/160×160/64×64/56×56에서 왜곡되지 않는가(비율 유지). 이름·역할 텍스트가 ko/en 모두 넘치지 않는가.
- **도시/시간 변형**: 밤 틴트가 NPC/건물/플레이어에 일관되게 적용되는가. 도시별 팔레트가 배경(잔디/물/건물)과 과도하게 충돌하지 않는가.
- **성능**: 8~12명 동시 표시 + 이동/대화 중 60fps 유지, 존 전환 후 캐시 메모리 증가가 상한 내인가, 장시간 대기 시 CPU/GPU 메모리 누수가 없는가.
- **일관성**: 모든 NPC가 128×160 원본 좌표계·외곽선 규칙(`palette_consistency_test.go`)·nearest 필터를 따르는가.

---

## 5. 단계별 로드맵 **[제안]**

난이도: **S** ≈ 반나절~1일, **M** ≈ 2~4일, **L** ≈ 1주+. (혼자 구현 기준 대략치, 테스트/문서 포함)

| 단계 | 작업 | 산출물 | 의존 | 병렬 가능 | 위험 |
|---|---|---|---|---|---|
| **P0-1 (S)** | `NpcSpec` 스키마 확장(기존 호환), `ResolveNpcSpec` 결정론 resolver, 파츠 유효성 테스트, 역할 프리셋 표는 코드/데이터 테이블로 분리 | `internal/data/npc_spec.go`, 단위 테스트, `npcs.yaml` 무변경 로드 확인 | 없음 | `previewproof` NPC 시트 작업과 병렬 | 낮음. `Appearance()` 미적용/레거시 ID 처리 |
| **P0-2 (M)** | **선술집 주인/바텐더(오너 요구) 완성**: 베이지 멜빵 한벌옷 `tavern_overalls` 레시피+`Bib`/`Straps` 드로잉 또는 PNG, 갈색 수염(`full/brown`)·`broad` 프리셋, `GearRecipe`/`gear_generator`/`wearable` 매핑, 4방향×4체형/발/눈/모자 QA, P0 프루프 시트 | `equipment_recipes.yaml`+`recipes.go`+`gear_generator.go`(+`wearable.go`, 필요시 PNG), `cmd/previewproof` NPC 로스터(P0), P0 승인 이미지 | P0-1 | P0-3(주교 에셋)과 병렬 가능 | 중간. 절차적 멜빵 실루엣 완성도, 기존 레시피/캐시 회귀 |
| **P0-3 (M)** | **성당 주교(오너 요구) P0**: 흰색 한 벌옷 `bishop_robe` 레시피(full_body/robe 화이트 램프) + `bishop_mitre` PNG(흰 주교모자, Cap 클리핑 등록) + `chapel_pulpit` 강단 프랍/타일 + `ElevationPx` 배치/Y-sort(뒤판·앞판)·그림자 처리 + `ScreenChapel`/대화 연결, 주교 프루프 시트(강단 위 `DirDown`) | `equipment_recipes.yaml`+`gear_generator.go`+`wearable.go`+`appearance.go`, `sprites/paperdoll/head/bishop_mitre*.png`, `sprites/props/chapel_pulpit.png`, `chapelInteriorRows`/`mapview.go`/`tilemap.go` 배치, QA/프루프 | P0-1 | P0-2와 병렬 가능(둘 다 P0) | 중간~높음. 흰 로브/주교모자 실루엣, 강단 Y-sort/충돌, `app.go`/`mapview.go` 접점 |
| **P1-1 (M)** | NPC 런타임 파이프라인 통합: NPC별 `HumanoidMotion`/4방향 facing/개별 phase, `drawExplore` `case "npc"` 교체, 캐시 키 보강(누락 필드/Rig)+LRU, 야간 틴트 | `internal/gfx/npc_render.go`, `app.go` NPC 렌더, 캐시 테스트 | P0-2/P0-3(외형), P0-1 | P1-2(에셋)와 병렬 | 중간. `drawExplore`/캐시/shared motion 회귀 |
| **P1-2 (M)** | 생성 초상화 시스템: `RenderAvatarCPU(scale 5)` → bust crop → `NpcPortraitCache`; `drawDialogue` 및 시설 초상화 헬퍼를 NPC 스펙 우선/정적 PNG 폴백으로 연결 | `npc_render.go` 초상화, `app.go` drawDialogue/시설 5곳 연결, 초상화 테스트 | P1-1(또는 독립) | P1-3(데이터)와 병렬 | 중간. 텍스트/레이아웃 겹침, 비율 왜곡 |
| **P1-3 (M)** | 기존 NPC/시설 NPC 정리: `tavern_keeper`를 `ScreenTavern`에 우선 연결, `npcs.yaml` 4명의 누락 파츠 정리(`walking_cane` 추가 또는 명시 교체, `miller_tunic`/`smith_apron` bottom/shoes), `NpcSpec.Services` 스키마 | `npcs.yaml` 확장, `tavern/chapel/market/board/travel` 헬퍼, 데이터 테스트 | P0-1, P1-2 | P1-1과 부분 병렬 | 중간. 기존 HD 초상화/문구 호환 |
| **P2-1 (M)** | 역할 로스터 1차(대장장이/상인/사제/경비병/주민/농부/귀족/어부/거지) + 필요한 신규 의상/헤드/소품 에셋 배치(우선순위: 경비병 open helm/uniform, 공용 부츠, 멜빵 마감, 머그/지팡이/쟁기/낚싯대/그릇, 사제복, 주교 지팡이) | `equipment_recipes.yaml`/`gear_generator.go`, PNG 파츠, `npc_presets.go`, 프리셋 테스트 | P0-2, P0-3, P1-3 | 역할별 소규모 병렬 가능(에셋 제작자/에이전트 분할) | 높음. 에셋 수와 품질, 4체형 피팅 |
| **P2-2 (M)** | 다중 NPC 배치/스케줄/순찰 1차: `NPCsByCity` 다목록, 내부/도시 좌표 배치, `StepNPCs`, 시간대별 배치(`TimeOfDay`), `IdleAnim` 훅, Y-sort/충돌 | `internal/game/npc_runtime.go`, `tilemap.go`/`world.go` 확장, 엔진 테스트 | P1-1, P1-3 | P2-1 에셋과 병렬 | 중간~높음. 기존 `N` 타일/세이브/이동 충돌 |
| **P2-3 (S/M)** | 시설 스크린 연결 완성: `ScreenTavern`/`Market`/`Chapel`/`Board`/`Travel`의 이름·대사·초상화를 도시별 서비스 NPC로 주입(성당은 P0-3의 주교/사제 연결 위에), `DialogueSets`/시간대 변형 1차, NPC 로스터 프루프 시트 완성 | `app.go` 시설 5곳, `game` 훅, `cmd/previewproof` NPC 시트/README, QA 리포트 | P1-2, P2-1, P2-2 | P2-1과 병렬 | 중간. UI 텍스트/레이아웃 회귀 |
| **P3-1 (M/L)** | 도시/지역 변형 및 상태 변형 고도화: 도시별 레시피 팔레트, 밤/낮/퀘스트 상태 오버레이, 대화 세트, 퀘스트 NPC 마커/연결 | 도시 변형 데이터/레시피, `quests.yaml` 확장, 프루프 시트 | P2-1~P2-3 | 상태 로직과 에셋 병렬 | 중간 |
| **P3-2 (L)** | 프리베이크/아틀라스 파이프라인(고정 로스터) + 성능 측정 자동화, 프루프 CI 게이트(`-fail-on-anomaly`), 벤치마크 | 베이크 도구, `Assets.NpcSprites`, 성능 리포트 | P1-1, P2-1 | 독립 성능 작업 | 중간. 메모리/임베드 경로(`assets.go:15`) |
| **P3-3 (L)** | 아이 체형 연구(별도 `CharacterSpec`/소켓/모션/그림자) 및 고급 연출(작업 루프 클립, 순찰 경로 탐색, 일정 시각화) | 설계 스파이크+프로토타입 | P2-2 | 아이 체형은 독립 | 높음. 전신 애니메이션/비율/충돌 계약 |

**병렬화 메모**
- P0-1(데이터/resolver)과 `cmd/previewproof` NPC 시트 골격은 동시에 진행 가능.
- P1-1(렌더 통합)과 P1-2(초상화), P1-3(데이터 정리)은 파일 접점이 다르면 병렬 가능하나 `app.go`는 한 사람이 순차 편집 권장.
- P2-1의 역할별 에셋은 역할 단위로 병렬화하기 좋다(단, `equipment_recipes.yaml`/`gear_generator.go` 편집은 조정 필요).
- P2-2(스케줄/배치)는 P2-1 에셋 완료를 기다리지 않고 기존 `AvatarSpec`으로도 병렬 개발 가능.

---

## 6. 머지/충돌 리스크 (실제 git 기준 확인)

기준: 이 워크트리 `HEAD 9ceaf95` (`silverogic/npc-plan`).

### 6.1 이미 기준선에 포함된 작업
- `silverogic/hair-beard-v2` `506bf83`: `HEAD`의 조상(포함). `hair_beard_art.go` 신규/대폭 개편 + `hair_beard_generator.go` 축소.
- `silverogic/eye-round` `9ceaf95`: `HEAD` 자체. `body_pose.go` 눈 모서리 둥글게 + `body_eye_test.go`.
- `silverogic/hat-worn-fix`: `506bf83`과 같은 커밋을 가리킴(포함).
- `silverogic/wp7-motion` `fbfbdaf`: `HEAD`의 조상(포함).
- `feat/character-redesign-v2.5-pixel` `812df80`: `HEAD`의 조상(포함).
- 즉, 다른 워크트리가 `main 8d33c02` 기준으로 새로 브랜치해 머지하면 `body_pose.go`/`hair_beard_generator.go`/`hair_beard_art.go`/`preview_cpu.go`/`paperdoll.go`/`appearance.go`에서 대규모 충돌이 날 수 있다. NPC 작업은 이 기준선 위에서 시작하는 것이 맞다.

### 6.2 아직 머지되지 않은 관련 브랜치/워크트리

| 브랜치 (head) | base | 주요 접점 파일 | NPC 기획과의 관계/리스크 |
|---|---|---|---|
| `silverogic/hat-side-assets` (`bdf785f`) | `8d33c02` | `internal/gfx/paperdoll.go`, `preview_cpu.go`, `wearable.go`, 신규 `headgear_side.go`/`headgear_side_generator.go`/`headgear_side_test.go`, `assets/sprites/paperdoll/head/*_side.png`, 신규 `cmd/generate-hat-side`, `cmd/hatsideproof` | 측면 모자/후드/헬름 전용 PNG 도입. **NPC 렌더 경로가 `resolveDirectional`/`paperdoll.go`/`preview_cpu.go`/`wearable.go`를 공유하므로 충돌 위험 높음**. NPC 프리셋의 headgear(경비병 open helm, straw/tricorn/scholar)에도 직접 영향 |
| `silverogic/wp-1-optimize-render` (`a536c24`) | `8d33c02` | `internal/gfx/app.go`, `paperdoll.go`, `render_policy.go`, `shadow_engine.go`, `shadow_preview.go`, `ui_theme.go` | 필터/스케일 정책 변경. NPC 72px 렌더/캐시/그림자와 `app.go` 접점 충돌 가능 |
| `silverogic/wp-2-previewproof-render` (`1fbf42f`) | `8d33c02` | `cmd/previewproof/main.go`, `main_test.go`, `qa.go`, `sheet.go`, `README.md` | **NPC 로스터 시트를 `cmd/previewproof`에 추가하려면 이 브랜치와 파일 충돌이 거의 확실**. 먼저 머지/리베이스 후 얹는 순서 조정 필요 |
| `silverogic/wp-3-unify-palette` (`5bcb75d`) | `8d33c02` | `internal/ui/palette.go`, `palette_consistency_test.go` | NPC 신규 램프/색상의 팔레트 일관성 테스트 기준이 바뀔 수 있음. 낮은~중간 충돌 |
| `silverogic/knight-followup` (`ed253e4`) | `8d33c02` | `internal/data/items.yaml`, `internal/gfx/styling.go`, `internal/game/appearance_test.go`, 신규 `styling_test.go` | 플레이어 장비/스타일링 UI 변경. NPC 스타일링 노출/`items.yaml` 공유 시 중간 충돌 |
| `silverogic/knight-sword-fix` (`a32bff6`) | `8d33c02` | knight 무기/장착 테스트 관련 | 무기 소켓/렌더 테스트가 NPC 무기 QA와 겹칠 수 있음 |
| `silverogic/bristlemouth` (`b997750`) | `43e5b3a` | `internal/gfx/app.go`, `inventory_ui.go`, `ui_layout_test.go`, `ui_theme.go` | UI 레이아웃/인벤토리 개편. `app.go`/초상화 크기/인벤토리 표시와 충돌 가능. 기준선이 오래되어 대규모 차이 |
| `silverogic/interior-improve` (`3a933d9`) | `43e5b3a` | `internal/gfx/interior.go`, `interior_test.go`, `wall_door.go`, `app.go`, `tilemap.go`, `game/interior_test.go`, `building_meta.go`, 성(城) 관련 대규모 변경 | 선술집/예배당 내부에 NPC 배치/시설 연결을 하므로 **내부 맵/그리기 구조가 충돌**. 기준선이 `43e5b3a`라 현 `paperdoll`/`preview_cpu`/`hair_beard` 계열과도 큰 차이 |
| `silverogic/building-p1` (`15b4bda`) | `43e5b3a` | `internal/gfx/app.go`, `assets.go`, `building_art.go`, 건물 PNG, `cmd/proofgen` 등 | 건물/에셋 구조 변경. `app.go`/`assets.go` 임베드 목록과 충돌 가능 |
| `silverogic/building-p1`/`interior-improve` 공통 | — | `paperdoll.go`/`body_pose.go`/`preview_cpu.go`/`character_spec.go` 삭제 또는 대체(atelier/rig_v2 계열)로 보이는 큰 diff | 이 브랜치들이 현재 body 엔진을 대체하는 방향이면 NPC body 엔진 계획도 재검토 필요. **머지 전에 소유자/코디네이터와 아키텍처 합의 필요** |

**충돌 최소화 전략 [제안]**
1. NPC 기능은 **새 파일 우선**(`internal/data/npc_spec.go`, `internal/game/npc_runtime.go`, `internal/gfx/npc_render.go`, `cmd/previewproof/npc_*.go`)으로 구현하고, 공유 파일(`app.go`, `paperdoll.go`, `preview_cpu.go`, `wearable.go`, `gear_generator.go`, `equipment_recipes.yaml`, `npcs.yaml`, `assets.go`) 수정은 작은 PR/커밋으로 분리한다.
2. `paperdoll.go`/`preview_cpu.go`/`wearable.go`의 캐시 키·소켓 수정은 `hat-side-assets`/`wp-*`와 순서를 합의해 먼저 머지하거나, NPC 브랜치에서 공유 파일을 거의 건드리지 않고 NPC 전용 래퍼에서 처리한다(단, 캐시 버그 수정은 공용으로 해야 함).
3. `cmd/previewproof`는 `wp-2-previewproof-render`와 충돌하므로 NPC 시트는 `cmd/npcproof`로 분리하거나 `wp-2` 머지 후 추가한다.
4. `interior-improve`/`building-p1`/`bristlemouth`처럼 기준선이 오래된 대규모 브랜치는 이번 NPC 작업과 동시에 머지하지 말고, 담당자와 `app.go`/`assets.go`/`paperdoll` 계열의 편집 순서를 정한다.
5. 새 에셋 디렉터리를 만들 때 `internal/gfx/assets.go:15`의 `//go:embed assets/sprites/*/*.png` 패턴(한 단계만 임베드)과 `qa_test.go`의 하드코딩 목록을 확인한다. `assets/sprites/paperdoll/*/*.png`는 별도 패턴으로 이미 포함된다.

---

## 부록 A. P0 선술집 주인/바텐더 · 성당 주교 시드 고정 예시 **[제안]**

### A.1 YAML 예시

```yaml
- id: innkeeper_borin
  city_id: alderbury
  zone: tavern
  role_key: tavern_keeper
  preset: tavern_keeper
  seed: 424242
  name: { ko: "여관 주인 보린", en: "Innkeeper Borin" }
  role: { ko: "알더베리 백조 여관 주인", en: "Keeper of The White Swan" }
  avatar:
    body_type: broad        # 건장한 체격 (현재 지원)
    skin: warm              # 현재 지원
    hair_style: short       # 현재 지원
    hair_color: brown       # 현재 지원
    beard: full             # 현재 지원 (갈색 수염 표현)
    beard_color: brown      # 현재 지원
    expression: cheerful    # 현재 지원
    eyewear: none           # 현재 지원
    outfit: tavern_overalls # [갭/에셋 TODO] 신규 베이지색 멜빵 한벌옷
    headgear: none          # 현재 지원
    weapon: none
  placement:
    zone: tavern
    tile_symbol: "K"        # 기존 tavernInteriorRows 카운터 타일 호환 (x=8..12, y=1)
  facing: down
  idle_anim: work           # [제안] 바텐더 상체 기울임/작업 루프 훅
  services:
    - { kind: tavern }
  portrait:
    mode: auto              # [제안] 생성 초상화 사용, 정적 PNG는 폴백
    scale: 5
    crop: bust
  dialogues:
    - ko: "어서 오게! 갓 끓인 스튜와 시원한 에일이 준비돼 있지."
      en: "Welcome in! Hot stew and cold ale are ready for you."
    - ko: "백조 여관에서 하룻밤 쉬면 체력과 기력이 온전히 회복되네."
      en: "A night at The White Swan restores your health and stamina in full."
    - ko: "동쪽 숲으로 가기 전에 든든히 먹어 두게."
      en: "Eat well before you head out toward the eastern woods."
```

### A.2 Go 해석 예시 (개념)

```go
// 제안 예시 (아직 컴파일 대상 코드 아님)
def := data.NpcSpec{
    ID:      "innkeeper_borin",
    CityID:  "alderbury",
    Zone:    "tavern",
    RoleKey: "tavern_keeper",
    Preset:  "tavern_keeper",
    Seed:    424242,
    Avatar: data.AvatarSpec{
        BodyType:   "broad",
        Skin:       "warm",
        HairStyle:  "short",
        HairColor:  "brown",
        Beard:      "full",
        BeardColor: "brown",
        Expression: "cheerful",
        Eyewear:    "none",
        Outfit:     "tavern_overalls", // 신규 레시피/에셋 필요
        Headgear:   "none",
        Weapon:     "none",
    },
}

resolved, err := data.ResolveNpcSpec(def)
// resolved.Avatar == def.Avatar (Appearance 정규화 후)
// resolved.Avatar.BodyType == "broad"
// resolved.Avatar.Beard == "full" && resolved.Avatar.BeardColor == "brown"
// resolved.Avatar.Outfit == "tavern_overalls" (에셋 추가 전에는 validation error로 갭을 드러냄)

// 월드 스프라이트 (개념)
// visual := NewNpcVisual(resolved, paperdoll) // PaperDollRenderer 내부
// sprite := visual.Render(MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1})
// 초상화 (개념)
// portrait := RenderNpcPortrait(resolved, PortraitModeAuto, cropBust) // RenderAvatarCPU scale=5 -> 320x400 -> 128x128 bust
```

### A.3 에셋 TODO 목록 (선술집 주인 P0 한정)

1. `internal/data/recipes.go`: `GearRecipe`에 멜빵용 필드(예: `Bib bool`, `Straps bool`, `StrapRamp [3]uint32`) 추가(하위 호환: zero value는 false/없음).
2. `internal/data/equipment_recipes.yaml`: `tavern_overalls`(top 또는 full_body) + `tavern_overalls_bottom`(bottom) + 공용 `commoner_boots`(shoes) 추가. 베이지 램프 `primary_ramp: [0x8A745C, 0xC2A980, 0xEAD7B2]`, `trim_ramp`은 짙은 가죽/황동, `sleeve: short` 또는 `three_quarter`, `hem: tunic/coat`, `belt: true`.
3. `internal/gfx/gear_generator.go`: `drawGearTorso`(215+)에 bib(가슴 앞판)과 straps(어깨끈) 그리기. `resolveEquippedRecipes`(414-458)에서 `tavern_overalls`의 bottom/shoes(commoner_boots) 연결. 4방향(DirDown/DirRight/DirUp/DirLeft=미러)과 4체형에서 어깨끈/앞판이 소켓(`ShoulderScale`, `TorsoWidthScale`)에 맞도록 조정.
4. `internal/gfx/wearable.go`: `LookupOutfitSlot`(79-88)에 `tavern_overalls` 매핑(full_body로 갈 경우), `LookupOutfitWearable`(369-378)의 `HideUnderwear` 확인. 필요 시 `qa_test.go:TestAllPaperDollPNGPartsEmbedded`/임베드 목록에 반영.
5. 테스트: `gear_generator_test.go`에 `tavern_overalls` 128×160/4체형/4방향 렌더 검증, 신규 `TestNpcRosterHatClipping`/`TestNpcRosterEyesUncovered`/`TestNpcRoster4x4Matrix`에 P0 프리셋 포함, `cmd/previewproof` P0 프루프 시트.
6. (선택) 플레이어도 입을 수 있게 하려면 `internal/data/items.yaml`에 `armor` 아이템(예: `id: tavern_overalls`, `avatar_part: tavern_overalls`) 및 상점/월드 `gear_stock` 반영. NPC 전용이면 불필요.
7. (선택) 레거시/플레이어 PNG 경로용 `internal/gfx/assets/sprites/paperdoll/outfit/tavern_overalls.png`(+`_down`/`_up`) — 단, 1차 구현은 절차적 레시피를 우선한다.

### A.4 P0 성당 주교(bishop) 시드 고정 예시 **[제안]**

```yaml
# 예시: 성당 주교 (P0, winchester 대성당 기준 모델)
- id: bishop_oswin
  city_id: winchester
  zone: chapel
  role_key: bishop
  preset: bishop
  seed: 515151
  name: { ko: "주교 오스윈", en: "Bishop Oswin" }
  role: { ko: "윈체스터 대성당 주교", en: "Bishop of Winchester Cathedral" }
  avatar:
    body_type: tall         # 또는 balanced (현재 지원)
    skin: light             # 현재 지원
    hair_style: short       # 현재 지원
    hair_color: silver      # 현재 지원 (흰 머리 계열에 가장 가까운 지원 색)
    beard: white_beard      # 또는 long/none (현재 지원 수염 스타일)
    beard_color: silver     # 현재 지원
    expression: calm        # 현재 지원
    eyewear: none
    outfit: bishop_robe     # [갭/에셋 TODO] 신규 흰색 한 벌옷(alb/cassock, full_body)
    headgear: bishop_mitre  # [갭/에셋 TODO] 신규 흰색 주교모자(mitre, Cap 클리핑)
    weapon: none
  placement:
    zone: chapel
    x: 11
    y: 2                    # 제단 (11,1) 앞; 중앙 카펫/신도석 북쪽
    prop_id: chapel_pulpit  # [신규 프랍] 강단(뒤판+앞판)
    elevation_px: 3         # [제안] 월드 px ≈ 탐험 72px에서 12px 상승
  facing: down              # 신도석(남쪽) 방향
  idle_anim: preach         # [제안] 상체 미세 호흡/정적 설교 자세
  services:
    - { kind: chapel }
  portrait:
    mode: auto
    scale: 5
    crop: bust
  dialogues:
    - ko: "빛이 그대의 길을 비추기를, 여행자여. 이 성당은 언제나 열려 있네."
      en: "May the light guide your path, traveler. This cathedral is always open to you."
    - ko: "긴 여정에 지쳤거든 제단 앞에서 기도하거나 봉헌으로 온전한 축복을 받게."
      en: "When the road wearies you, pray at the altar or offer alms for a full blessing."
```

**주교 P0 에셋 TODO 체크리스트**
1. `internal/data/equipment_recipes.yaml`: `bishop_robe`(`slot: full_body`, 흰색/아이보리 `primary_ramp`, 금색 `trim_ramp`, `hem: robe`, `collar: high`, `sleeve: full`, `belt: true`) + 필요 시 `bishop_boots`/`bishop_gloves`(또는 기존 `mage_*` 재사용).
2. `internal/gfx/wearable.go`: `LookupOutfitSlot`(79-88)의 `SlotFullBody` 목록에 `bishop_robe` 추가, `LookupOutfitWearable`(369-378)의 Robe/HideUnderwear 목록에 추가. `LookupHeadWearable`(355-366)에 `bishop_mitre`를 `WearModeCap`(+`ClipHairAbove: LegacyWearableSockets.BrowLineY`)로 추가.
3. `internal/data/appearance.go`: 레거시 `head:` 호환을 위해 `Headgear` 매핑에 `bishop_mitre` 추가(새 `HairStyle/Headgear` 명시 경로는 없어도 동작).
4. `internal/gfx/assets/sprites/paperdoll/head/bishop_mitre.png` (+ `bishop_mitre_up.png`), `internal/gfx/assets/sprites/props/chapel_pulpit.png` 추가. `assets.go:15` embed 패턴은 이미 `paperdoll/*/*.png`를 포함하지만 props 목록(`assets.go:147-154`)과 `qa_test.go`의 임베드/치수/팔레트/클리핑 테스트 목록에 추가해야 한다.
5. `internal/game/tilemap.go` `chapelInteriorRows`(19-30)에 강단 타일(또는 좌표 배치) + `NearbyFacility`/`Interact`(296-361) + `isSolidTile`/충돌(105-122)에 강단 처리. `internal/ui/mapview.go` `renderChapelWalkableScene`(413-540)에 강단 뒤판/앞판 프랍 방출과 높낮이 반영. `internal/gfx/app.go` `drawExplore` NPC `drawEnt`에 `ElevationPx`/`PropID` 반영 및 Y-sort.
6. `internal/gfx/app.go` `drawChapel`(1718-1746)의 정적 `npc_priest`를 `bishop`/`priest` NPC 초상화·이름·대사로 교체(정적 PNG 폴백 유지), 주교 대화 후 `ScreenChapel` 서비스 연결.
7. 테스트/프루프: `TestNpcRosterHatClipping`/`TestNpcHatClippingCompositeNeverPokesAboveBrim`에 `bishop_mitre` 추가, `TestHatsNeverCoverEyes`/`TestAllPaperDollPNGPartsEmbedded` 갱신, 강단 Y-sort/발 기준선/충돌 테스트, `cmd/previewproof` `npc_bishop_p0.png` 및 4방향/4체형 매트릭스.
8. (선택) 플레이어 노출 시 `internal/data/items.yaml`에 `bishop_robe`/`bishop_mitre` 추가.

---

## 부록 B. 용어·핵심 파일 빠른 참조

| 용어/파일 | 설명 |
|---|---|
| `AvatarSpec` (`internal/data/loader.go:171-189`) | 외형 입력(체형/피부/머리/수염/표정/안경/의상/망토/무기/모자) |
| `AvatarSpec.Appearance()` (`internal/data/appearance.go:4-59`) | 레거시 `Face`/`Head` → 새 필드 정규화 |
| `CharacterSpec` (`internal/gfx/character_spec.go:5-47`) | 128×160 캔버스/체형/소켓의 단일 진실 |
| `GetSpecForBodyType` (`character_spec.go:199-210`) | `balanced/compact/broad/tall` → `CharacterSpec` |
| `FittingOffsetsFor` (`wearable.go:284-341`) | 레거시 파츠 → 2.7등신 소켓 피팅 오프셋 |
| `PaperDollComposer.ComposePose` (`paperdoll.go:154-420`) | GPU 이미지 캐시/통합 CPU/모듈러 합성 진입점 |
| `RenderAvatarCPU` (`preview_cpu.go:84-138`) | Ebiten 없는 CPU 렌더(128×160, scale 2; scale 5=320×400) |
| `HumanoidMotion` (`motion.go:237-417`) | 플레이어/NPC 공용 모션 컨트롤러(4방향, idle/walk/talk/sit...) |
| `drawExplore` (`app.go:1031-1450`) | 탐험 렌더 루프(72px, drawList Y-sort, NPC `case "npc"`) |
| `drawDialogue` (`app.go:1537-1585`) | 대화 UI(초상화 128×128 + 이름/역할 + 대화) |
| `npcs.yaml` (`internal/data/npcs.yaml`) | 현재 NPC 4명 + 대사 |
| `NPCDef` (`internal/data/loader.go:191-199`) | 현재 NPC 데이터 구조 |
| `NPCByCity` (`loader.go:215, 270`) | 도시당 1명 맵(다중 NPC 확장 필요) |
| `cmd/previewproof` | 72/240/400 3단계 프리뷰 + QA 리포트/시트 |
| `cmd/basemotionproof` | 베이스 바디 모션 프루프 |
| `assets/sprites/paperdoll/*` | 128×160 레거시/파츠 PNG(몸/얼굴/머리/의상/망토/무기) |
| `assets/sprites/portraits/*` | 정적 NPC HD 초상화 9종 + `tavern_interior` |
| `assets.go:15` embed | `assets/sprites/*/*.png`(1단계) + `assets/sprites/paperdoll/*/*.png` |

---

## 부록 C. 미해결/확인할 결정 (블로커 아님)

1. **기존 NPC 4명 처리**: 기존 `npcs.yaml` 4명을 새 `preset` 기반으로 재생성할지, 현재 외형을 `avatar` 명시 override로 보존할지. (계획서는 보존을 기본으로 가정하며, 신규 NPC부터 preset+seed를 적용한다.)
2. **정적 HD 초상화와 생성 초상화의 우선순위**: 기존 `npc_*` HD PNG를 유지할지, 새 NPC는 생성 초상화를 기본으로 하고 기존 PNG는 폴백으로만 둘지. (계획서 기본안: `portrait.mode:auto` + `PortraitID` 폴백, 신규 NPC는 생성 초상화 우선.)
3. **`tavern_overalls` 구현 방식**: 절차적 레시피(+bib/straps 필드) vs PNG 레이어. (권장: 레시피 우선, PNG는 폴백/플레이어 노출 시.)
4. **기존 참조 누락 파츠**: `walking_cane`(miller) — 에셋을 추가할지, 다른 소품으로 대체할지. `miller_tunic`/`smith_apron`의 하의/신발 누락도 함께 정리 필요.
5. **NPC-플레이어 충돌/통행**: 도시 NPC를 플레이어가 통과할 수 있는지(현재 `N` 타일은 고체). 계획서는 동적 NPC를 별도 엔티티로 두고 선택적 충돌을 제안한다.
6. **대규모 병렬 브랜치(`interior-improve`, `building-p1`, `bristlemouth`)와의 아키텍처 정렬**: 이 브랜치들이 추진하는 내부/에셋/캐릭터 스택 개편과 NPC body 엔진이 같은 `paperdoll`/`body_pose`/`app.go`를 공유하므로, 머지 순서와 기준선을 코디네이터가 결정해야 한다.
