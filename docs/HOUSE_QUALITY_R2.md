# House Quality R2 구현 노트 (전체 7종 이식 · 도시/변형 확산 · WoodShingle/CopperPatina)

구현 기준: 로컬 `main` `5ccc4fc` (R0/R1 24종 + 대장간 마당 모루 `f75a794` 포함).
계획 문서 `docs/HOUSE_QUALITY_PLAN.md`의 R2(전체 건물 + 도시/시드 변형 확산)를 구현했다.
R1 프로토타입 3종(cottage/tavern/chapel)의 디자인/에셋은 그대로 유지하고, 레거시 4종
(smithy/market/dock_warehouse/watchtower)을 같은 `PaintCtx` 파이프라인으로 이식해
**7종 × 4도시 × 2변형 = 56 PNG**로 확장했다.

## 1. 구현 요약

| 영역 | 파일 | 내용 |
|---|---|---|
| R2 건물 디자인 | `internal/gfx/building_proto_smithy.go`, `building_proto_market.go`, `building_proto_dock.go`, `building_proto_watchtower.go` | 4종 × 4도시 × 2변형 = 32 curated 디자인. R1 roof/mass/material/stamp/paint 파이프라인 사용 |
| R2 공용 프리미티브 | `internal/gfx/building_proto_r2.go` | 용광로 화덕(`paintForgeHearth`), 줄무늬 차양+처마 프린지(`paintAwning`), 시장 카운터(`paintStallCounter`), 단조 물통(`paintQuenchTrough`), 공구걸이(`paintToolRack`), 지붕 큐폴라(`paintCupola`), 지붕 루버(`paintRoofLouver`), 항구 크레인(`paintCrane`), 깃발(`paintFlagpole`), 성곽 총안(`paintCrenellations`), 화살 구멍(`paintArrowSlit`), 목조 호딩(`paintTowerHoarding`) |
| 신규 스탬프 4종 | `internal/gfx/building_stamps.go`, `assets/building_parts/atlas.png` | `produce`, `fishcrate`, `rope_coil`, `brazier` 추가 (`-batlas` 재베이크) |
| 전 건물 등록 | `internal/gfx/building_proto.go` | `isProtoBuilding` 7종 확장, 캔버스/문 스타일/시드 분기, 56 디자인 roof 정보 테이블(`ProtoRoofInfo`) |
| 메타/변형 | `internal/gfx/building_meta.go`, `building_proto_meta.go` | 레거시 4종 수동 메타 제거, 56 디자인 자동 생성 메타(`-bmeta`), `BuildingMeta.Variants`/`BuildingMetaForVariant` 전 7종 지원 |
| 런타임 | `internal/gfx/assets.go`, `app.go`, `landscape.go` | 변경 없이 기존 변형 선택/야간/상태 FX 경로가 7종×2변형을 그대로 사용 (`isProtoBuilding` 확장으로 56 PNG 로드, 베벨 스킵 동일 처리) |
| QA/프루프 | `internal/gfx/building_quality_test.go`, `cmd/proofgen/quality.go` | 56종 전체 팔레트/알파/하이진/결정론/실루엣/메타/예산/문 정렬 검증, R2 프루프 시트·지표 생성 |

## 2. 레거시 4종 이식 요약

모든 신규 캔버스 높이는 `hdBuildingHeight` 표시 높이와 정확히 일치한다(런타임 NN 축소 없음,
`snapPixelScale == 1.0`). 폭은 기존 캔버스 폭을 유지해 문 앵커/타일 정렬을 보존했다.

| 건물 | 구 캔버스 | 신 캔버스 | 표시 높이 | DoorAnchorX | DoorAnchorY(Alderbury v0) | DoorStyle | Footprint |
|---|---:|---:|---:|---:|---:|---|---|
| smithy | 272×216 | **272×188** | 188 | 0.5 (cx=136) | 0.830 (cy=156) | `tavern` (목조 문틀) | 5×3 |
| market | 288×150 | **288×112** | 112 | 0.5 (cx=144) | 0.732 (cy=82) | `tavern` | 5×3 |
| dock_warehouse | 320×200 | **320×188** | 188 | 0.5 (cx=160) | 0.840 (cy=158) | `arch` (석조 아치) | 5×3 |
| watchtower | 150×240 | **150×204** | 204 | 0.5 (cx=75) | 0.853 (cy=174) | `arch` | 5×3 |

- 문 개구부는 40×52 HD 도어 오버레이와 정렬되도록 폭 37px(`ow=18`/`19`)·높이 42~45px로
  설계했고, `paintDoorway`가 기록한 문 중심 X는 캔버스 폭의 정확한 정수 픽셀 컬럼이다
  (도어 오버레이 수평 오차 **0.000px**, 목표 ±1px). 문 앞 2단 석조 계단과 문 위 랜턴으로
  입구를 강조했다.
- **대장간 입구/화덕 분리(오너 피드백 반영)**: 이전 레거시 smithy는 문 개구부 자체가
  용광로 불구멍으로 덮여 있어 입구 문이 보이지 않았다. R2 smithy는 ① 중앙의 어두운
  아치 출입구(목조 문틀 + 계단 + HD 도어 오버레이 정렬)와 ② 왼쪽 벽면의 별도 용광로
  화덕(석조 아치/선반/철제 화격자/숯불·불꽃, `ForgeGlow` 앵커)을 분리해 그렸다.
  `TestBuildingQualityMetaAndScaleContract`가 8개 smithy 변형 모두에서 문 앵커 중심이
  어두운 불투명 개구부이고 `ForgeGlow`가 문과 분리되어 따뜻한 불빛 픽셀 위에 있음을 검증한다.
  - 프루프: `r2_smithy_door_frames.png`(대기/문 닫힘/여닫힘/열림 4프레임 + 72px 대머리 캐릭터),
    `r2_smithy_town_context.png`(Alderbury/Eisenberg/Winchester 실제 마을 컨텍스트에서
    smithy + 마당 모루 prop + 플레이어).
- **마당 모루 보존(f75a794)**: smithy 스프라이트에는 모루를 다시 베이크하지 않았다(공구걸이·
  물통·숯/장작·화덕만). `anvil.png` prop과 타일 `a`, Alderbury(38,18)/Eisenberg(11,18)/
  Winchester(18,17) 배치, 문/접근 경로/충돌 테스트(`internal/{game,gfx,ui}/smithy_anvil_test.go`)는
  모두 그대로 통과한다. 문 앵커 X=0.5, 발자국 5×3, 표시 높이 188도 유지했다.

### 건물별 정체성/소품

- **smithy**: 석조 기단 + 회벽/반목조 상부 또는 벽돌(브뤼허), 큰 굴뚝(2~3연통, 연기 앵커),
  별도 용광로 화덕(`ForgeGlow`), 공구걸이, 단조 물통, 장작·자루·통. 도시별 지붕 재질
  (알더버리 WoodShingle/Clay, 브뤼허 SteppedGable/Mansard Clay, 아이젠베르크 Slate/HalfHip
  WoodShingle+루버, 윈체스터 GableFront/GableSide Slate+첨두 지붕창·핀나클·버트레스).
- **market**: 낮고 긴 시장 홀. 2개의 줄무늬 차양 + 목조 카운터(과일·생선 상자, 항아리, 자루,
  통), 처마 프린지, 상단 원형 창, 지붕의 눈썹/박공 지붕창·지붕 루버·큐폴라. 도시별로
  Clay/SteppedGable/Mansard/Hip/GableSide(알더버리·브뤼허), Slate/HalfHip WoodShingle +
  루버(아이젠베르크), GableFront/Hip Slate + 첨두 지붕창·구리 플레슈(윈체스터).
- **dock_warehouse**: 넓은 화물 창고. 큰 아치 화물문, 상단 창·원형 창, 지붕 모니터/루버,
  **WoodShingle 주 지붕**, 목조 크레인(마스트·지브·도르래·밧줄·매달린 상자) 또는 호이스트 빔,
  선창 화물(통·상자·생선 상자·자루·밧줄 코일), 좌측 하역 캐논피. 도시별 WoodShingle/Slate/
  SteppedGable·Mansard Clay, 윈체스터는 Slate 고딕 지붕창·구리 플레슈.
- **watchtower**: 좁고 높은 석조/벽돌 탑신 + 목조 호딩/성곽 총안/계단탑, 화살 구멍(야간 창
  메타 기록), 깃발, 화로(`brazier`), 사다리. **윈체스터는 CopperPatina 피라미드 첨탑 +
  십자가 + 핀나클**(2변형 모두 주 지붕 CopperPatina), 알더버리 WoodShingle/Clay, 브뤼허
  벽돌 SteppedGable/Mansard Clay + 현수막, 아이젠베르크 Slate Pyramid/HalfHip+화로/사다리.

## 3. 도시 시그니처 · 변형 매트릭스 (7종 × 4도시 × 2변형 = 56 PNG)

파일명 규칙(R1과 동일): Alderbury v0 = `<id>.png`, v1 = `alderbury_<id>_v1.png`,
그 외 도시 v0/v1 = `<city>_<id>.png` / `<city>_<id>_v1.png`.
`BuildingMetaForVariant(id, city, variant)`와 `BuildingVariantForTile`(타일 해시+도시+건물
ID)이 56종 전부에 대해 동작하며, `go run ./cmd/proofgen -bmeta`로
`internal/gfx/building_proto_meta.go`를 재생성했다.

| 건물 | 도시 | v0 | v1 |
|---|---|---|---|
| smithy | alderbury | GableSide / WoodShingle — 석조+회벽 반목조, 우측 외쪽 증축, 2연통 굴뚝, 둥근 지붕창 | CrossGable / ClayTile — 중앙 박공 용광로 베이, 좌측 외쪽 증축, 굴뚝 2기 |
| smithy | bruges | SteppedGable / ClayTile — 벽돌 계단식 박공, 호이스트 빔, 벽돌 굴뚝 | Mansard / ClayTile — 벽돌 맨사드+크레스팅+지붕창 2 |
| smithy | eisenberg | GableSide / Slate — 거친 석조+어두운 반목조, 3연통 대굴뚝, 지붕 루버, 우측 증축 | HalfHip / WoodShingle — 좌측 박공 윙, 3연통 굴뚝, 루버 |
| smithy | winchester | GableFront / Slate — 급경사 박공, 고딕 지붕창, 모서리 핀나클, 버트레스 | GableSide / Slate — 고딕 지붕창 2, 끝 핀나클, 우측 증축 |
| market | alderbury | GableSide / ClayTile — 반목조, 눈썹 지붕창, 양측 차양·진열대 | Hip / ClayTile — 좌측 외쪽 증축, 능선 큐폴라, 차양 2 |
| market | bruges | SteppedGable / ClayTile — 벽돌 계단식 박공, 호이스트 빔 | Mansard / ClayTile — 벽돌 맨사드+크레스팅+지붕창 2 |
| market | eisenberg | GableSide / Slate — 어두운 반목조, 지붕 루버 2, 어두운 차양 | HalfHip / WoodShingle — 좌측 외쪽 증축, 루버 2 |
| market | winchester | GableFront / Slate — 첨두 포털, 고딕 지붕창, 핀나클, 버트레스 | Hip / Slate — 고딕 지붕창 2, 구리 큐폴라 플레슈 |
| dock_warehouse | alderbury | GableSide / WoodShingle — 반목조, 루버 지붕창 2, 우측 크레인 | HalfHip / WoodShingle — 좌측 하역 캐논피, 호이스트 빔+매달린 상자 |
| dock_warehouse | bruges | SteppedGable / ClayTile — 벽돌 계단식 박공, 크레인 | Mansard / ClayTile — 좌측 보관 증축, 크레스팅+지붕창 2, 호이스트 빔 |
| dock_warehouse | eisenberg | HalfHip / WoodShingle — 석조+어두운 반목조, 루버, 크레인 | GableSide / Slate — 좌측 하역 캐논피, 루버 지붕창 2, 호이스트 빔 |
| dock_warehouse | winchester | GableSide / Slate — 고딕 지붕창 2, 핀나클, 버트레스, 크레인 | GableFront / Slate — 고딕 지붕창, 구리 플레슈, 핀나클, 크레인 |
| watchtower | alderbury | Pyramid / WoodShingle — 목조 호딩, 깃발, 화살 구멍 2 | GableSide / ClayTile — 성곽 총안, 우측 계단탑, 깃발 |
| watchtower | bruges | SteppedGable / ClayTile — 벽돌 탑, 현수막, 핀리얼 | Mansard / ClayTile — 목조 호딩, 크레스팅, 지붕창, 깃발 |
| watchtower | eisenberg | Pyramid / Slate — 목조 호딩, 화로, 깃발 | GableSide / Slate — 반목조 전망실, 루버, 외부 사다리, 깃발 |
| watchtower | winchester | Pyramid / **CopperPatina** — 고딕 탑, 장미/란셋 창, 핀나클, 십자가 | Pyramid / **CopperPatina** — 높은 구리 첨탑, 루카른, 핀나클, 십자가 |

R1 3종(cottage/tavern/chapel)은 기존 R1 변형 매트릭스를 그대로 유지한다(R1 문서 §3 참조).

### 지붕 문법/재질 커버리지 (56종 주 지붕)

- 형태: GableSide 18, GableFront 9, SteppedGable 7, Mansard 6, CrossGable 5, HalfHip 4,
  Pyramid 4, Hip 3 (+ 보조 지붕으로 Shed).
- 재질: Slate 23, ClayTile 22, WoodShingle 7 (smithy/dock/market), Thatch 2 (R1),
  **CopperPatina 2 (watchtower/winchester v0·v1)**. 구리 녹청은 R1 chapel 첨탑·R2 윈체스터
  dock/market 플레슈·watchtower 주 지붕에 사용된다.
- `RoofShingle`/`RoofCopper`는 `RoofMaterial`→`MatShingle`/`MatCopper` 램프로 등록되어
  roof 엔진(`roofTexDelta`, `paintRidgeCap`, `paintEaveDetail` 거터 등)과 QA 재질 커버리지
  검사에 포함된다.

## 4. 메타/runtime 변경

- `BuildingMetaForVariant(id, city, variant)`가 56종 정적 테이블(`protoBuildingMetaTable`)을
  조회한다. `BuildingMetaFor(id)`는 Alderbury v0 + `Variants` 목록(2개)을 반환한다.
- `building_meta.go`의 레거시 4종 수동 메타 표는 제거하고 생성 테이블 `init()`이 7종 전부를
  채운다. `hdBuildingAnchorX`, `lightWindowsMeta`, `buildingStateFXMeta`, `buildingSprite`는
  기존 코드 그대로 변형 메타/에셋 키를 사용한다.
- `BuildingAssetKey`/`BuildingAssetKeysFor`/`BuildingVariantForTile`이 7종×2변형에 대해
  동작한다. `assets.go`의 베벨 스킵(`isProtoBuilding`)이 7종 모두 적용되어 기본/도시/변형 PNG
  처리가 통일됐다.
- `Game`/`UI` 라우트·맵·충돌·문 진입 로직은 변경하지 않았다.

## 5. QA · 지표 결과

자동 테스트(`go test -count=1 ./...`)와 R2 프루프 지표(`proof/house-quality-r2/r2_metrics.{json,md}`)
기준:

- 건물 PNG **56장(7종×4도시×2변형)**, 총 **791,322 B (772.8 KB)** — 2MB 예산의 37.7%.
  최대 장당 21,479 B (32KB 상한 이내).
- 전 56종 **off-palette 0 / semi-alpha 0 / pure-black 0 / pale-fringe 0**, 2회 렌더 바이트 동일.
- 고유색 **36~64색** (`alderbury/watchtower/v0` 36 최소, `eisenberg/tavern/v0` 64 최대).
  R1 문서의 tavern 61~64 아웃라이어는 복수 재질(석/목/기와/동/유리/천)을 쓰는 tavern
  2종이 원인이며, R2 QA는 합리적 목표를 **32~64색**으로 문서화·테스트한다(램프 밖 색 0은 유지).
- 동일 도시 v0/v1 실루엣 IoU **0.555~0.863** (전부 ≤0.90, 최대 dock_warehouse/eisenberg 0.863;
  색만 다른 변형 없음, 마스크 차이 최소 8% 이상).
- 타입 간 실루엣 IoU(4개 도시 v0 전체 쌍): **최대 0.793** (`alderbury: tavern_vs_smithy`),
  전 쌍 <0.80.
- 도어 오버레이: 문 중심 X 정수 픽셀 정렬, 최대 수평 오프셋 **0.000px**(±1px 목표 충족);
  `r2_door_overlay.png`에서 56종 HD 도어 프레임 정합 확인.
- 상태 FX 계약: smithy 전 변형 `ForgeGlow`+연기 앵커, tavern 연기+간판, cottage 연기,
  market/dock/watchtower/chapel은 연기·간판·용광로 앵커 없음(기존 테스트 유지).
- `go test -count=1 ./...`, `go vet ./...`, `go build ./...`, `go run ./cmd/verify-assets`,
  `go run ./cmd/generate-gear -check` 통과.
- Windows exe: `dist/Consolord-House-R2.exe` (gitignore 대상).

### 프루프 (`proof/house-quality-r2/`, gitignore)

생성 명령:

```sh
go run ./cmd/proofgen -bmeta
go run ./cmd/proofgen -batlas -buildings -bvariants proof/house-quality-r2
go run ./cmd/proofgen -bquality -bbefore proof/house-quality-r2/before proof/house-quality-r2
```

| 파일 | 내용 |
|---|---|
| `r2_roof_before_after.png` | 레거시 4종 before(구 PNG) vs after Alderbury v0/v1, 72px 대머리 캐릭터 동반 |
| `r2_cities_variants.png` | 4도시 × 7종 × 2변형 = 56 전체 컨택트 시트(1:1, 접지 그림자) |
| `r2_scale_72px_bald.png` | 72px 대머리 캐릭터 기준 1:1 마을 스케일 씬(56종 전체) |
| `r2_scale_72px_bald_4x.png` | 위 씬 중 R2 4종 대표(대머리 포함) 4× NN 확대 |
| `r2_night.png` | 56종 야간(틴트+창 발광+연기+화덕/간판 글로우, 변형 메타 앵커) |
| `r2_silhouette.png` | 4도시 × 7종 v0/v1 실루엣(빨강 v0 / 시안 v1 / 겹침 pale) |
| `r2_door_overlay.png` | 56종 닫힌 40×52 HD 도어 FX 합성(2×, 앵커 가이드) |
| `r2_smithy_town_context.png` | Alderbury/Eisenberg/Winchester 실제 마을 컨텍스트(smithy+마당 모루+플레이어) |
| `r2_smithy_door_frames.png` | smithy 입구: 대기(어두운 개구부)/문 닫힘/여닫힘/열림 HD 도어 프레임(72px 대머리) |
| `r2_metrics.json` / `r2_metrics.md` | 56종 자동 QA 지표·지붕 커버리지·IoU·예산 |

## 6. 남은 과제 (R3/R4) 및 병합 리스크

- **R3**: 야간 창 발광은 여전히 메타 `WindowPoints`의 유리 영역 사각형을 덮는 방식이라
  창살을 완전히 보존하는 유리 마스크 기반 발광은 미구현(현재 R2는 창 유리 크기로 축소).
  상태 FX(연기/화덕/간판) 픽셀 스타일 정합, HD 벽/대각 성벽과 8px 코스·잉크 정밀 비교,
  문 주변/소품 추가 확장은 R3 범위.
- **R4**: 접지/투영 그림자(`BakeBuildingShadowRGBA`) 새 캔버스 기준 재보정, Y정렬/5×3
  발자국 vs 표시 폭 문서화, 팔레트 PNG 최적화/지연 로드, 시즌 변형, `HOUSE_ASSET_PLAN.md` 갱신.
- **병합 리스크**: `app.go`/`tilemap.go`/`landscape.go`는 수정하지 않았으나, R2가
  `building_proto.go`/`building_meta.go`/`assets.go`(isProtoBuilding 경유)를 건드리므로
  동시 작업 `npc-p2`(app.go/tilemap), `diag-wall-d1`(tiles/walls/tilemap), `equip-p2`
  (gear/recipes/CI/previewproof)와 겹칠 수 있는 파일은 `cmd/proofgen/quality.go`(proofgen
  공유)와 `internal/gfx/building_*` 정도다. `cmd/proofgen/main.go`의 `-bquality` 출력
  파일명이 `r1_*`→`r2_*`로 바뀌었으므로 다른 브랜치의 proofgen 충돌 시 이 점을 확인할 것.
  `preview_cpu.go`/gear/hat 파일은 건드리지 않았다.
