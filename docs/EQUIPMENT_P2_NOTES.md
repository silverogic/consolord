# Consolord 장비 에셋 엔진 P2 구현 메모

기준: `docs/EQUIPMENT_ASSET_ENGINE_PLAN.md` §3.4/§3.6/§4 P2-1~P2-5.
베이스: `main ef62f93` (equip P1 포함).

## P2-1 변형 매트릭스

- `GearVariant`에 `emblem`/`wear_amount`를 추가하고, `ParseGearRecipes`가 **명시 선언된 변형만** 결정론적으로 확장한다.
  - ID 규칙: `<base>_<variant>` (예: `guard_uniform_winchester`, `knight_plate_gold`, `tavern_overalls_worn`, `pack_traveler`).
  - 예산: 레시피당 변형 ≤12 (`MaxGearVariantsPerRecipe`), 전체 레시피 인스턴스 ≤300 (`MaxGearRecipeInstances`). 위반 시 파싱 실패, `TestGearVariantBudget`가 고정.
  - 토큰 오버라이드(`primary_token`/`trim_token`/`accent_token`/`pattern_token`)는 변형에서 램프를 비우고 토큰 램프로 재해석한다.
- 선언된 변형 12개 (총 레시피 인스턴스 44 = 기본 32 + 변형 12):
  - tier: `knight_plate_gold`, `knight_plate_iron`
  - wear: `knight_plate_worn`, `tavern_overalls_worn`
  - emblem: `knight_plate_heraldic`, `tavern_overalls_festivity`
  - region/city: `guard_uniform_alderbury`, `guard_uniform_eisenberg`, `guard_uniform_bruges`, `guard_uniform_winchester`
  - back/bag: `pack_traveler`, `pack_merchant`
- 변형은 기본 레시피와 동일한 QA 바(팔레트/프린지/재질/방향/소켓/핏/고아 픽셀)를 통과한다. 기본(무변형) 레시피 ID/출력은 그대로 유지했다.
- 바인딩: 변형 outfit ID는 기본 레시피의 `equipment_bindings.yaml` 동반 슬롯(하의/장갑/신발)을 상속한다. `traveler_pack`/`merchant_pack` 별칭은 각각 `pack_traveler`/`pack_merchant`로 해석한다.
- `sheets/gear_variants.png`는 각 변형 그룹을 **bald(머리/수염/머리장식 없음)** 캐릭터로 렌더링한다.

## P2-2 자동화 파이프라인

- `generate-gear` 옵션: `-all`(전체 매트릭스 원샷), `-variants all|canonical|<id목록>`, `-check`(QA + 2회 렌더 결정론 비교 + 골든 비교).
- QA 코드(§3.4.2): `resolution_mismatch`, `coverage_empty`, `coverage_low`, `pure_black_or_alpha`, `palette_violation`, `fringe_detected`, `material_missing`, `direction_too_similar`, `socket_misaligned`, `body_fit_gap`, `orphan_pixels`, `determinism_mismatch`.
- 컨택트 시트 7장: `gear_directions`, `gear_bodytypes`, `gear_bald_verify`, `gear_npc_p0_bald`, `gear_materials`, `gear_variants`, `gear_icons`. 모든 시트에 bald 캐릭터 기준이 포함된다.
- `catalog.md`/`catalog.json`(schema v3): 기본/변형 수, QA 체크리스트, 변형 표(토큰/마모/문양/태그), 레시피·바디 메트릭, 토큰, 아이콘 목록.
- 골든: `testdata/gear_manifest.sha256` **557줄** = 레이어 528(44 레시피 × 4체형 × 3방향) + 시트 7 + 카탈로그 2 + 아이콘 20.
- `generate-assets -generate-gear`는 `gfx.BakeGearMatrix`로 위임하고, `verify-assets`는 에셋 정책 + 파이프라인 QA + 골든을 검증한다.
- 240/400px 스케일 정책은 `cmd/previewproof/README.md`에 문서화했다(단일 `320×400` 상세 소스, `viewport_scale_inconsistency`로 72/400 정규화 일관성 검증; 진짜 1px 디테일 캔버스는 P3).

## P2-3 레거시 PNG 정리

- 레거시 outfit PNG 8종과 back PNG는 베이스에서 이미 임베드에서 제거되어 있었고, 8종 모두 레시피 대체를 확인했다.
- `TestGearLegacyPNGMigrationPolicy`/`VerifyGearAssetPolicy`가 임베드 paperdoll 디렉터리가 `head`/`weapon`만 존재하는지, 8개 레시피 대체, `walking_cane.png` 임베드(128×160), back/가방 별칭이 cape 변형 레시피인지 검증한다.
- `internal/gfx/qa_test.go`의 임베드 목록 테스트는 `head`/`weapon` 정책과 일치한다.

## P2-4 CI 게이트

- `.github/workflows/release.yml`: `actions/setup-go`를 `go-version-file: go.mod`로 맞추고 `generate-gear -check` + `previewproof -preset gear -fail-on-anomaly` 게이트 추가.
- `.github/workflows/asset-gate.yml`: PR/main push용 경량 게이트(장비 테스트/vet + 골든/결정론 + previewproof gear).
- 로컬에서 동일 명령을 실행해 통과를 확인했고, 두 YAML은 `gopkg.in/yaml.v3`로 파싱 검증했다.

## P2-5 인벤토리 아이콘 프로토타입

- `internal/gfx/gear_icons.go`: `RenderGearIcon`(레이어 bbox 크롭 → 32×32 nearest), `RenderItemIcon`(장비 레시피/임베드 head·weapon PNG 매핑).
- 아이콘 없는 아이템(소모품, 액세서리, `chainmail` 매핑 누락)은 `ok=false`를 반환해 기존 텍스트 태그 폴백을 유지한다.
- 파이프라인이 `icons/<item>.png` 20개와 `sheets/gear_icons.png`(첫 셀 bald 캐릭터 기준)를 생성한다. 인벤토리 UI 배선은 프로토타입 범위 밖으로 남겼다.

## 증명 산출물

- `C:\Users\volta\orca\workspaces\consolord\equip-p2\proof\gear-p2\sheets\gear_variants.png`
- `C:\Users\volta\orca\workspaces\consolord\equip-p2\proof\gear-p2\sheets\gear_icons.png`
- `C:\Users\volta\orca\workspaces\consolord\equip-p2\proof\gear-p2\catalog.md`
- `C:\Users\volta\orca\workspaces\consolord\equip-p2\proof\gear-p2\previewproof\qa-report.md`
- `C:\Users\volta\orca\workspaces\consolord\equip-p2\dist\Consolord-Equip-P2.exe`
