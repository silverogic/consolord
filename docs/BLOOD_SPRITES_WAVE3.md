# Blood 스프라이트/캐릭터 웨이브 3A — 절차적 장비·헤어/수염·NPC 초상 포팅

작업 브랜치: `silverogic/blood-sprites` (기준 `e380cf8`)
범위: Go `internal/gfx`·`internal/data`의 전체 절차적 gear recipe 파이프라인, 헤어/수염 직접 절차 생성, NPC 프리셋/시드/오버레이 해석, CPU 초상 생성 + 캐시를 Blood로 포팅하고 픽셀 패리티를 검증했다.
원칙: **Blood 빌드·런타임·테스트에 Go/YAML 불필요**. 정적 데이터는 Blood 소스(`*_data.blood`)로 커밋했으며, Go 오라클 도구(`cmd/wave3gen`, `cmd/wave3ref`, `cmd/wave3proof`)는 생성/검증 후 저장소에서 제거했다. 기존 Go 코드/테스트는 수정하지 않았다.

## 1. 구현 범위

### 1.1 전체 gear recipe 파이프라인 (`blood/gear.blood`, `blood/gear_char.blood`, `blood/gear_tokens.blood`, `blood/gear_data.blood`)
- Go `gear_mask.go` / `gear_shading.go` / `gear_material.go` / `gear_trim.go` / `gear_generator.go` / `recipes.go`를 포팅했다.
  - `GearCanvas` 논리 64×80 그리드(×2 → 128×160 RGBA), `GearCell(u/t/lit: f32)`로 Go float32 연산을 재현.
  - 의상 실루엣(`build_torso/sleeve/gloves/bottom/shoes/cape`), 마스크 트림(`apply_mask_trims`), 디테일 트림(`apply_detail_trims` — bib/straps/stole/lacing/accent/emblem), 재질/음영(`shade_cell`, `fold_field`, `ao_field`, `texture_delta`, `wear_delta`), 엣지 하이라이트(`apply_edge_highlights` — 대각선 이웃 조건 포함 Go와 동일), 외곽선(`apply_outline`).
  - `render_gear_layer(recipe, pose, spec)`가 Go `RenderGearLayerCPU`와 바이트 단위로 동일한 128×160 레이어를 생성한다.
- `gear_char.blood`: 착용 슬롯 해석(`resolve_loadout`, `resolve_equipped`, `lookup_outfit_binding`, `lookup_outfit_slot`)과 신체 합성(`render_equipped_body`, `draw_gear_*`)을 포팅했다. 11개 outfit 바인딩과 back/weapon 별칭을 지원한다.
- `gear_data.blood`: 정적 생성 데이터 — 48개 토큰(램프 팔레트/재질), **44개 확장 recipe(32 base + 12 variant)**, outfit/back/weapon 바인딩. YAML 파싱이나 Go 의존성 없이 런타임에 조회한다.
- `render_char.blood` 통합: 기존 팔레트 근사 의상 경로를 제거하고 `resolve_equipped` + `render_equipped_body`로 교체했다. 4개 체형(`balanced`/`compact`/`broad`/`tall`) × 4방향 × 128×160, BALD 레이어/캐릭터 합성 모두 Go와 100% 일치한다.

### 1.2 헤어/수염 직접 절차 생성 (`blood/hair_art.blood`, `blood/hair_generator.blood`)
- Go `hair_beard_art.go` + `hair_beard_generator.go`를 **테이블 없이 직접 포팅**했다.
  - `LogicalArt`(`Vec<i8>` 128×128, offset 64), `art_put/erase/has/tone`, 클립/블록 enum 기반 `art_clip`, `art_draw_flat`, `art_draw_outer_outline`, `hair_shade`/`beard_shade`.
  - 11개 스타일 ID(7 canonical: `short_spiky`, `short`, `long_wavy`, `curly_messy`, `slicked_back`, `parted`, `ponytail` + 별칭 `short_cut`/`short_brown`/`long_wave`/`curly`) × 4방향 × 4체형 × 5컬러(`brown`/`black`/`blonde`/`silver`/`auburn`) × clip on/off, 6개 수염(`mustache`, `brown_beard`, `white_beard`, `full`, `long`, `sideburns`) × 4방향 × 4체형 × 5컬러.
  - 모자 클립: 브림 위 제거 + 프린지/템플 유지, 잉크 밴드 없음. 뒤통수(`UP`) 수염은 숨김.
- `render_hair_layer` / `render_beard_layer`가 런타임 레이어 API이며, `render_char.render_avatar`는 직접 절차 포트를 호출한다. 기존 `hair_art_data.blood`(웨이브 2 테이블)는 하위 테스트 호환용으로만 남아 있고 렌더러에서는 사용하지 않는다.

### 1.3 NPC 해석 + 생성 초상 (`blood/npc_resolve.blood`, `blood/npc_presets_data.blood`, `blood/npc_extras_data.blood`, `blood/sprite_entities.blood`)
- `resolve_npc_spec(spec) -> ResolvedNpc`: Go `ResolveNpcSpec`의 프리셋 적용 → 시드 기반 vary 필드 스트림 → 명시적 avatar override → `Appearance()` 정규화 → SHA-256 digest(순수 Blood SHA-256 구현, `abc` 벡터 검증) → `preset_version=1`. 시드가 0이면 `role_key/city_id/id`로 FNV-1a 파생.
- 정적 데이터: 12개 로스터 프리셋 + vary 옵션(`npc_presets_data.blood`), 레거시/로스터/주교 등 명시적 `avatar:` override(`npc_extras_data.blood`).
- `npc_avatar_at(avatar, spec, day_minutes)`: 활성 스케줄 엔트리의 `overlay_headgear` 적용 후 재정규화(낮/밤 `straw_hat`/`none`/`ranger_hood` 검증).
- `render_npc_portrait(avatar, size, crop, scale, ca)`:
  - 논리 128×160을 `scale=5`(320×400) nearest 확대 후:
    - `bust`: 실루엣 최상단 기준 76 unit 정사각 크롭(위 여백 4 unit, 상단 보정 clamp).
    - `full`: 정사각 박스에 종횡비 유지 contain, 투명 레터박스.
  - 128×128 bust/full, 64×64 bust 해시까지 Go `RenderNpcPortraitRGBA`와 바이트 단위 일치.
- `npc_portrait_key`, `PortraitCache`(64개 도달 시 clear), `npc_portrait_cached`, `portrait_cache_new/get/put` 제공.
- `sprite_entities.blood`: `npc_avatar_for`, `npc_avatar_for_at`, `npc_phase_for`(해석된 시드 사용), `render_npc_portrait_for`, `render_npc_portrait_at`, `draw_npc_portrait`, `draw_npc_portrait_at`, 호환용 `draw_portrait`. 기존 `draw_npc`는 해석된 외형/시드를 사용하도록 확장했다.

### 1.4 공개 API 시그니처 (통합용)
```blood
// consolord.render_char (blood/render_char.blood)
draw_character(f: Frame, ca: CharAssets, spec: AvatarSpec, dir: u32, action: u32, tick: i64, x: i64, y: i64, target_h: f64)
render_avatar(spec: AvatarSpec, pose: MotionPose, ca: CharAssets) -> Canvas           // 128x160
resolve_npc_spec(spec: data.NpcSpec) -> ResolvedNpc
npc_avatar_at(avatar: AvatarSpec, spec: data.NpcSpec, day_minutes: i64) -> AvatarSpec
render_npc_portrait(avatar: AvatarSpec, size: i64, crop: str, scale: i64, ca: CharAssets) -> Canvas
npc_portrait_key(res: ResolvedNpc, size: i64, crop: str, scale: i64) -> str
npc_portrait_cached(cache: PortraitCache, spec: data.NpcSpec, size: i64, crop: str, ca: CharAssets) -> (Canvas, str)

// consolord.gear
render_gear_layer(recipe: data.RecipeDef, pose: MotionPose, spec: CharSpec) -> Canvas // 128x160
resolve_equipped(back, outfit, boots, head, headgear, weapon: str) -> EquippedRecipes
render_equipped_body(back, outfit, boots, head, headgear, weapon: str, pose, spec, hide_head_base, atlas) -> Canvas

// consolord.hair_port
render_hair_layer(style_id, hair_color: str, pose, spec: CharSpec, clip_for_hat: bool) -> Canvas
render_beard_layer(beard_id, beard_color: str, pose, spec: CharSpec) -> Canvas

// consolord.sprite_entities (blood/sprite_entities.blood)
draw_npc(f: Frame, ca: CharAssets, spec: data.NpcSpec, dir: u32, action: u32, tick: i64, x: i64, y: i64, target_h: f64)
draw_portrait(f: Frame, ca: CharAssets, spec: data.NpcSpec, size: i64, crop: str, x: i64, y: i64)
draw_npc_portrait(f: Frame, ca: CharAssets, spec: data.NpcSpec, size: i64, crop: str, x: i64, y: i64)
draw_npc_portrait_at(f: Frame, ca: CharAssets, spec: data.NpcSpec, day_minutes: i64, size: i64, crop: str, x: i64, y: i64)
render_npc_portrait_for(spec: data.NpcSpec, size: i64, crop: str, ca: CharAssets) -> Canvas  // scale=5 고정
render_npc_portrait_at(spec: data.NpcSpec, day_minutes: i64, size: i64, crop: str, ca: CharAssets) -> Canvas
npc_avatar_for(spec: data.NpcSpec) -> AvatarSpec
npc_avatar_for_at(spec: data.NpcSpec, day_minutes: i64) -> AvatarSpec
npc_phase_for(spec: data.NpcSpec) -> f64
```
기존 정적 초상 PNG 키 API `npc_portrait_key(preset) -> str`(10개 임베디드 PNG)도 유지된다.

## 2. 패리티 결과 (Go 오라클 대비)

증명 산출물: `proof/blood-sprites2/`
- 22개 Blood 렌더 스트립 PNG (128×160 셀, BALD 검증 행 포함)
- `go_refs/` 22개 Go 오라클 레퍼런스 스트립 PNG
- `portraits/` 36개 NPC 초상 PNG (18 NPC × bust/bust-bald/full/full-bald)
- `compare/` 22개 side-by-side 이미지 (좌: Go 오라클, 우: Blood)
- `parity_vs_go_refs.json`, `parity_selfcheck.txt`, `blood_sprites2_metrics.txt`

### 2.1 스트립 픽셀 비교
- **22/22 스트립 100.000000% 픽셀 일치** (side-by-side 비교 기준)
- 전체 비교 픽셀: 50,259,648 px, **차이 0 px**
- 스트립 목록:
  - gear: `gear_layers_{balanced,compact,broad,tall}` (45행×4방향), `gear_bald_outfits_4dir`, `gear_outfit_bodytypes`, `gear_variants_bald`, `gear_classes_4dir`, `gear_npcs_4dir`, `gear_npcs_bald_4dir`
  - NPC: `npc_portraits`, `npc_daynight_overlays`
  - hair/beard: `hair_layers_{4 bodies}`, `beards_{4 bodies}`, `hair_beard_colors`, `hair_hat_clip`

### 2.2 임베디드 해시 자체검증 (`--proof-sprites2`)
`parity_selfcheck passed=3734 failed=0` — Go 오라클 FNV-1a 해시 3,734개 전부 일치:

| 구분 | 샘플 수 | 일치 |
|---|---:|---:|
| Gear layer (44 recipes × 4 bodies × 4 dirs) | 704 | 704 |
| Hair (11 ids × 5 colors × clip 2 × 4 bodies × 4 dirs) | 1,760 | 1,760 |
| Beard (6 × 5 × 4 bodies × 4 dirs) | 480 | 480 |
| Face/eyewear (4 × 2 × 5 colors × 4 bodies × 4 dirs) | 640 | 640 |
| Class avatars (5 × 4 dirs) | 20 | 20 |
| NPC avatars (18 × 4 dirs) | 72 | 72 |
| NPC portraits (18 × bust/full/64) | 54 | 54 |
| Day/night overlays (2 NPCs × 2 times) | 4 | 4 |
| **합계** | **3,734** | **3,734 (100%)** |

### 2.3 성능 (release, 이 머신)
- 증명 하네스 22 스트립 + 36 초상 + 3,734 해시 검증: `total_ms=6820` (약 6.8초).
- 해시 데이터: `blood/sprite_parity2_data.blood`, 하네스: `blood/sprite_proof2.blood`, 진입점: `blood/main.blood --proof-sprites2 <dir>`.

## 3. 테스트 / 검증 명령 및 결과
```sh
# 혈액 패키지 (blood/ 디렉터리)
blood check
blood test --engine vm
blood test --engine native
blood build -o consolord-blood.exe
blood run --release -- --proof-sprites2 ../proof/blood-sprites2
# 저장소 루트
go test ./...
```
- `blood check`: **ok**
- `blood test --engine vm`: **60/60 통과** (신규 `gear_tests.blood` 4개 포함; 전체 약 272–320 s)
- `blood test --engine native`: **60/60 통과** (~12 s)
- `blood build -o <out>`: **ok** (네이티브 바이너리 생성 확인)
- `blood run --release -- --proof-sprites2 <dir>`: 22 스트립 + 36 초상 PNG, `parity_selfcheck passed=3734 failed=0`, `total_ms=6820`
- `go test ./...`: **전체 통과** (임시 오라클 도구 제거 후 실행; Go 코드/테스트 수정 없음)
- 별도 Go 비교 도구로 각 스트립을 Go 오라클과 픽셀 비교: 22/22 exact, diff 0.

### 신규 테스트 (`blood/gear_tests.blood`)
1. `gear recipes load all base recipes and variants with exact layer hashes` — 44 recipe/48 token/11 outfit 검증, Go 해시 스팟체크, loadout 바인딩/별칭/명시 boots override.
2. `direct procedural hair and beard port matches Go hashes and quality rules` — 헤어/수염 해시, 크라운 커버리지·경계·연결성·핀홀·방향 구분·클립 밴드, 수염 길이 순서/후면 숨김.
3. `npc preset seed resolution overlays and portrait keys match Go` — 프리셋/시드/vary/override/스케줄 오버레이/day-night 키 변별, SHA-256 벡터.
4. `npc portrait cache and key mechanics` — 캐시 miss/put/hit, 64 capacity clear, 키 결정성.

## 4. 남은 격차 / 참고
- `NpcSpec`의 `Portrait` 서브스펙(Mode/Crop/Scale)은 기존 Blood `data.NpcSpec`에 없어, 생성 초상 API는 size/crop/scale 인자와 `npc_portrait_cached` 기본 bust/scale=5를 사용한다. 정적 PNG 모드 선택(`NpcPortraitKind`)은 PNG 에셋 키 매핑(`npc_portrait_key(preset)`)으로 유지된다.
- 스케줄 오버레이 변형은 커밋된 YAML에 존재하는 `overlay_headgear`만 적용한다(다른 오버레이 필드 데이터 없음).
- `hair_art_data.blood`(웨이브 2 테이블)는 옛 테이블 테스트 호환용으로 남아 있으며 렌더 경로에서는 사용되지 않는다.
- `draw_character`/`draw_npc`는 여전히 매 호출 렌더한다(씬 통합 시 캐시 권장). 초상은 `PortraitCache` API로 캐시할 수 있다.
- `draw_portrait`는 `draw_npc_portrait`의 공개 호환 별칭이다.

## 5. 머지 노트
- 기준 `e380cf8`, 브랜치 `silverogic/blood-sprites`에 커밋했다(push/merge 없음).
- 수정된 공유 파일은 4개: `blood/main.blood` (`--proof-sprites2` 분기 추가), `blood/render_char.blood` (gear 합성/직접 헤어 호출/초상 API), `blood/sprite_entities.blood` (NPC 해석/초상 API 확장), `blood/sprite_proof.blood` (시트 헬퍼 `pub` 공개).
- 신규 파일은 독립 모듈: `gear.blood`, `gear_char.blood`, `gear_tokens.blood`, `gear_data.blood`, `hair_art.blood`, `hair_generator.blood`, `npc_resolve.blood`, `npc_presets_data.blood`, `npc_extras_data.blood`, `sprite_proof2.blood`, `sprite_parity2_data.blood`, `gear_tests.blood`.
- `blood/render_tests.blood` 에셋 수 기대값(210)은 변경하지 않았다(신규 PNG 에셋 없음). `hair_art_data.blood`·`npc_avatars_data.blood` 기존 데이터/테스트는 유지했다.
- 통합 워커는 `sprite_entities.draw_portrait`/`draw_npc_portrait` 및 `render_char.render_npc_portrait` API를 바로 사용할 수 있다.

## 6. 주요 파일
- `blood/gear.blood`, `blood/gear_char.blood`, `blood/gear_tokens.blood`, `blood/gear_data.blood`
- `blood/hair_art.blood`, `blood/hair_generator.blood`
- `blood/npc_resolve.blood`, `blood/npc_presets_data.blood`, `blood/npc_extras_data.blood`
- `blood/render_char.blood`, `blood/sprite_entities.blood`, `blood/sprite_proof.blood`, `blood/main.blood`
- `blood/sprite_proof2.blood`, `blood/sprite_parity2_data.blood`, `blood/gear_tests.blood`
- `proof/blood-sprites2/**` (22 strips, `go_refs/` 22 Go references, `portraits/` 36 PNG, `compare/` 22 side-by-side, `parity_vs_go_refs.json`, `parity_selfcheck.txt`, `blood_sprites2_metrics.txt`)
