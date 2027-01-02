# 집/건물 에셋 개선 방안 (House & Building Asset Plan)

작성 기준: `silverogic/sprat` 브랜치, HD 벽·문·그라운딩 섀도 작업(커밋 `31922c9`) 이후 상태.
이 문서는 현재 건물 에셋/렌더링 상태를 평가하고, 새 HD 벽·문 스타일과의 정합성을 맞추기 위한
구체적인 개선 계획과 단계별 공수를 정리한다.

> **후속 고도화**: 지붕·매스 다양성, "PNG 아트 수준" 퀄리티 파이프라인, 변형/자동화 검증은
> [docs/HOUSE_QUALITY_PLAN.md](HOUSE_QUALITY_PLAN.md)에서 P1~P5를 확장해 다룬다.

---

## 1. 현재 상태 평가

### 1.1 건물 에셋 인벤토리

| 트리거 문자 | 건물 ID | 스프라이트 크기 | 표시 높이 (`hdBuildingHeight`) | 비고 |
|---|---|---|---|---|
| `T` | tavern | 160×137 | 188 | 문 앵커 0.325 (문 x=52/160 기준) |
| `A` | chapel | 115×160 | 204 | 앵커 0.5 가정 |
| `H` | cottage | 160×138 | 156 | 앵커 0.5 가정 |
| `F` | smithy | 160×153 | 188 | 앵커 0.5 가정 |
| `M` | market | 160×140 | 112 | `TileX>=29`이면 `stall` 프롭으로 대체 |
| `D` | dock_warehouse | 160×106 | 188 | 앵커 0.5 가정 |
| `V` | watchtower | 82×160 | 204 | 매우 좁은 폭, 앵커 0.5 |

- 위치: `internal/gfx/assets/sprites/buildings/*.png` (7종, 전부 단일 정지 PNG)
- 나머지 건물은 `internal/ui/buildings.go`의 프로시저럴 16-bit 폴백이 담당 (HD 미적재 시)
- props는 별도 40+ 종이 이미 HD PNG로 존재 (`assets/sprites/props/`)

### 1.2 렌더링 파이프라인

- `internal/ui/mapview.go` `emitOrDraw`가 건물 트리거 문자를 `WorldEntity{Kind:"building"}`로 발행
  (`ScreenX=px+4`, `ScreenY=py+7`, `internal/ui/mapview.go:101`).
- `internal/gfx/app.go` `drawExplore`가 Y-정렬 `drawList`로 그리며, 건물은
  `anchorX`(수평 앵커 비율)와 `groundY`(발 기준선)에 스프라이트 하단을 맞춘다.
- **문 위치**: `hdBuildingAnchorX`는 tavern만 실측(0.325), 나머지는 전부 0.5 가정
  (`internal/gfx/app.go:1567`). 문 FX(`doorFX`)는 트리거 타일 중심에 40×48 HD 문 스프라이트를
  고정 배치하므로, 건물 그림 속 문과 위치/크기가 건물마다 다르면 어긋난다.
- **충돌 발자국**: `isBlockedByBuildingWall`(`internal/game/tilemap.go:119`)은 보이지 않는
  근사 발자국 — `T`는 dx -3..+1, 나머지는 dx -2..+2, dy 0..2 (최대 5×3타일).
  스프라이트 실루엣과 발자국이 코드상 연결되어 있지 않다.
- **그라운딩 섀도**: `BakeBuildingShadowRGBA`(`internal/gfx/wall_door.go:818`)가 스프라이트
  알파 하단 윤곽을 따라 접촉선+부드러운 지면 그림자를 베이크하고, `buildingShadowImage`가
  스프라이트별 캐시한다(`internal/gfx/app.go:1541`). 건물 하단 28%만 지면으로 인정해
  처마/간판이 바닥선을 만들지 않는다.
- **창문 라이팅**: `lightWindows`(`internal/gfx/landscape.go:321`)가 건물 ID별 창문 좌표를
  코드에 하드코딩 — 스프라이트를 교체하면 창문 위치가 어긋날 수 있다.
- **시간/날씨**: 밤에는 `ColorScale` 푸른 틴트 + 창문 글로우만 적용. 낮/밤/계절 변형 베이크 없음.

### 1.3 방금 도입된 HD 벽·문 스타일 (비교 기준)

- 벽: `RenderHDWallRGBA` — 32×32, 석회암 팔레트(`colWall*`), 통일 8px 쌓기, 코핑/코너 퀴네
- 문: `RenderHDDoorRGBA` — 40×48, 오크 목재 + 단조 철물 + 석조 아치/팀버 프레임,
  `DoorStyle` 3종(tavern/chapel/arch), 8프레임 스윙
- 게이트: `RenderHDGateTileRGBA` — 석조 아치 + 오크 문짝
- 주조 패턴: 절차적 픽셀 렌더러 + `WallDoorCache`/`bldShadows` 지연 베이크 캐시 +
  `cmd/proofgen` 프루프 PNG 파이프라인 (`proof/`)

---

## 2. 시각적 괴리 (HD 벽·문 vs 건물)

1. **스타일 이질감**: 벽/문은 절차적 석회암+오크 픽셀 아트인데 건물은 별도 제작 PNG.
   팔레트(석회암 웜톤 `#7A7060` 계열, 오크 `#754B2C`, 잉크 `#231B17`)가 건물 스프라이트와
   얼마나 일치하는지 자산 메타데이터로는 검증 불가 — 실측 비교 필요.
2. **해상도/밀도**: 건물 스프라이트는 160px 내외를 화면 ~112–204px로 스케일(≈1.4–1.9배).
   nearest-neighbor 업스케일이라 벽 타일(32px=1타일)보다 픽셀이 커 보일 수 있다.
   반대로 watchtower는 82px 폭이라 같은 표시 높이에서 상대적으로 거칠다.
3. **문 정합성**: HD 문 FX는 모든 건물에 동일 40×48 아치/프레임을 타일 중심에 그린다.
   건물 그림 속 문이 중앙이 아니거나 크기가 다르면 "문이 건물 벽을 뚫고 떠 있는" 인상이 된다.
   특히 `A`(chapel)·`H`·`F`·`D`·`V`는 앵커 0.5 가정이라 문 위치 미검증.
4. **그라운딩 방향성**: 새 섀도는 수직 아래 방향 고정. main 브랜치의 shadow engine
   (`C:/consolord/internal/gfx/shadow_engine.go` — `DayLight`/`ProjectShadow`/`DrawGroundShadow`,
   `BevelSprite` 실루엣 베벨)은 시간대별 방위각·고도·연필식 penumbra를 지원하지만 이 브랜치에는 없다.
   아침/저녁/밤에 그림자 방향이 안 바뀌는 것이 눈에 띌 수 있다.
5. **발자국-스프라이트 불일치**: 충돌 발자국(최대 5×3)과 보이는 건물 실루엣이 별개라
   건물 가장자리에 서면 스프라이트가 이상해 보일 수 있다. 특히 `V`(watchtower)는 폭이 좁아
   발자국 대비 실루엣 비율이 다르다.
6. **지역 변형 없음**: `regionalProp`은 props만 도시별 치환한다. 건물은 전 도시 공용 —
   브뤼헤(벽돌/북유럽), 아이젠베르크(목조/광산), 윈체스터(고딕 석조) 특색이 건물에 반영 안 됨.
7. **상태 변화 없음**: 창문은 밤에만 글로우, 대장간 연기/용광로, 여관 간판 점등 등
   건물별 상호작용 상태 비주얼이 없다.

---

## 3. 제안 에셋 업그레이드

### 3.1 해상도 및 스타일 규격 (신규 제작 기준)

- **기준 해상도**: 건물 스프라이트를 **256px 폭급(최대 변 ~256–320px)**으로 상향.
  현재 160px 대비 약 1.6배 — 표시 시 스케일 ~1.0–1.3배로 내려가 선명도가 올라간다.
  (타일 32px=1타일 격자와의 비율: 4타일 폭 건물 ≈ 128 HD px → 스프라이트 256px면 2px/HDpx.)
- **팔레트 통일**: `wall_door.go`의 `colWall*`(석회암), `colOak*`(오크), `colIron*`,
  `colBrass`를 건물 제작 팔레트로 채택. 외곽선은 `colWallInk #231B17` 계열 웜 잉크
  (순수 검정 금지 — 기존 컨벤션).
- **실루엣 차별화**: 건물별 고유 파사드 언어 유지하되 공통 요소 추가 —
  석조 코너 퀴네(벽 코너와 같은 디테일 언어), 목조 대들보/처마 그림자,
  실제 **아치형 문 개구부**(HD 문 FX가 들어갈 수 있는 크기/위치 명시).
- **문 개구부 규격**: HD 문 스프라이트 40×48 ≈ 화면 1.25×1.5타일.
  건물 문 그림은 이 영역에 맞춰 아치형으로 그리거나, 문 FX가 덮을 수 있게 어두운 개구부로 처리.
- **QA 규격**: `qa_test.go`의 기존 규칙 유지 — 최소 32px, 좌상단 투명, white/gray fringe 0.
  추가로 "문 개구부 중심 x좌표"를 메타데이터로 기록할 것(아래 3.3).

### 3.2 건물별 개선 방향

| 건물 | 제안 |
|---|---|
| tavern | 3층 목조 처마 + 걸이 간판, 넓은 아치 문(기존 anchorX 0.325 유지·재측정), 굴뚝 연기 슬롯 |
| chapel | 첨탑/로즈 창 실루엣 강화, 양쪽 날개 대칭, 문을 chapel 아치 스타일과 정합 |
| cottage | 소박한 1.5층, 장미 덩굴/연통 — "집" 컨셉의 기준 에셋으로 가장 먼저 개선 권장 |
| smithy | 용광로 불빛 슬롯, 모루 그림자, 철물 장식 — 밤 발광 포인트 |
| market | 노점 행과 통합: 건물보다 `stall` 프롭 확장(가판대 변형 2–3종)이 우선 |
| dock_warehouse | 부두 크레인/화물 실루엣, 너른 매스 — 폭을 160→200+로 확장해 창고감 확보 |
| watchtower | 82px 폭 확대(120–140px), 전망대 난간/깃발 — 발자국 비율 재검토 |

### 3.3 문/창문 메타데이터 데이터화

현재 `hdBuildingAnchorX`(문 중심 비율)와 `lightWindows`(창문 좌표)가 코드에 흩어져 있다.
건물 ID → `{doorAnchorX, doorAnchorY, doorStyle, footprintW, footprintD, windowPoints[]}`
구조체(신규 `internal/gfx/building_meta.go` 또는 `internal/data` YAML)를 두고:

- 문 FX 스프라이트를 건물 그림의 실제 문 위치에 정렬 (위치 오차 ≤ 4px 목표)
- `lightWindows` 좌표를 스프라이트 메타에서 읽도록 리팩터 — 스프라이트 교체 시 창문이 안 깨짐
- 충돌 발자국(`isBlockedByBuildingWall`)과 표시 실루엣의 관계를 문서화

---

## 4. 그라운딩/섀도 일관성

1. **즉시 적용 가능**: 현행 `BakeBuildingShadowRGBA` 유지 — 이미 윤곽 추종 + 접촉선.
   단, 그림자가 스프라이트 "하단 28%"에만 생기므로 건물 측면(동쪽)으로 길게 뻗지 않는다.
2. **시간대 연동 (권장, 중기)**: main 브랜치 `shadow_engine.go`의
   `ShadowLight`/`ProjectShadow`/`DrawGroundShadow`를 이 브랜치에 포팅해
   아침(길고 옅음)·정오(짧고 진함)·저녁(서쪽으로 김)·밤(짧고 푸름)별로
   건물 그림자 방향/길이를 변경. 캐릭터/몬스터 발밑 섀도와 엔진을 공유하면 일관성↑.
   포팅 시 `DayLight(night, evening)` 시그니처 그대로 차용 권장.
3. **실루엣 베벨 (선택)**: `BevelSprite`(알파 마스크 기반 3톤 셀 베벨)를 건물 PNG에
   베이크 타임에 적용하면 가장자리 입체감이 올라가 새 벽 타일의 코너 퀴네와 질감이 맞는다.
   베이크 결과를 에셋으로 저장하거나 로드 시 1회 적용.
4. **props 확장 (낮은 우선순위)**: 나무/바위 등 대형 props도 같은 베이크 섀도를
   받을 수 있으나, 현재 props는 개별 타원 섀도로 충분해 보임 — 건물만 우선.

---

## 5. 단계별 구현 순서와 공수

공수 기준: S ≈ 반나절, M ≈ 1–2일, L ≈ 3일+ (에셋 외주/제작 시간 제외한 코드+통합 기준;
PNG 자체 제작은 별도 외주/생성 파이프라인 소요).

| 단계 | 내용 | 공수 | 선행 조건 |
|---|---|---|---|
| **P0** | 건물 메타데이터 테이블 도입 (`doorAnchorX/Y`, `doorStyle`, 창문 좌표). 문 FX를 실측 문 위치에 정렬. `lightWindows`를 메타 기반으로 리팩터 | **S** | 없음 — 코드만 |
| **P1** | cottage + tavern 2종 리드로우 (256px급, 팔레트 통일, 아치 문 개구부). 메타 좌표 실측 후 반영 | **M** (코드 S + 에셋 M) | P0 |
| **P2** | 나머지 5종 건물 리드로우 (chapel/smithy/market/dock_warehouse/watchtower) + watchtower 폭/발자국 비율 재검토 | **L** | P1 |
| **P3** | 시간대별 그림자 엔진 포팅 (`shadow_engine.go` → sprat) + 건물/캐릭터 섀도 통합 | **M** | 없음 (P0~P2와 병렬 가능) |
| **P4** | 지역/도시별 파사드 변형 (브뤼헤 벽돌, 아이젠베르크 목조, 윈체스터 고딕) — 변형 규칙을 메타에 추가 | **M~L** | P2 |
| **P5** | 건물 상태 비주얼: 밤 창문 베이크/점등 패턴, 대장간 연기, 여관 간판 — 기존 `glow`/`drawGlow`/`combatFX` 패턴 재사용 | **M** | P1 |

**진행 상황**: P0 완료 — `internal/gfx/building_meta.go`에 `BuildingMeta` 테이블 도입.
문 앵커는 스프라이트 실측값 반영(tavern 0.325 유지, chapel 0.491, cottage 0.497,
watchtower 0.488, smithy/market/dock_warehouse 0.5). `hdBuildingAnchorX`·`lightWindows`가
메타를 읽도록 리팩터링됐고, 충돌 발자국과 실루엣의 관계는 `building_meta.go` 및
`tilemap.go` 주석에 문서화. 정합 테스트 `internal/gfx/building_meta_test.go`,
proofgen 건물 시트에 문 앵커 마커 추가(`proof/buildings_grounding.png`).

P3 완료 — `internal/gfx/shadow_engine.go`에 시간대별 투영 그림자 엔진 포팅
(`ShadowLight`/`DayLight`/`ProjectShadow`/`DrawGroundShadow`). `DayLight`는
4시점(아침 긴/부드러운, 정오 짧고 진한, 저녁 서쪽으로 긴, 밤 짧고 푸른) 지원.
건물은 기존 `BakeBuildingShadowRGBA` 콘택트 섀도를 유지하고 `DrawCastShadow`로
방향성 캐스트 섀도만 추가(이중 드로잉 방지), 캐릭터/NPC/몬스터/소품은 기존 평면
타원을 `DrawGroundShadow`(콘택트 드롭 + 투영 실루엣)로 대체. 라이트성/평면 소품은
`noGroundShadow`로 제외. 프리뷰는 `gfx.WriteShadowPreview` + `go run ./cmd/proofgen -shadow`로
`proof/shadows_dayphases.png` 생성(실시간 렌더 경로와 동일).

**권장 순서**: P0 → P3(병렬 가능) → P1 → P2 → P4 → P5.
P0은 다른 모든 단계의 좌표계 기반이므로 최우선. P3는 에셋과 무관해 바로 착수 가능.

---

## 6. 검증 방법

- `cmd/proofgen`에 건물 시트 출력 추가: 건물별 `원본 / +섀도 / +베벨 / +밤틴트` 4단 비교,
  문 FX 프레임과 건물 문 개구부의 위치 정렬 확인 → `proof/buildings_*.png`로 출력.
- `internal/gfx/wall_door_test.go`에 건물 메타 정합 테스트 추가:
  모든 건물 ID에 대해 doorAnchor가 스프라이트 범위(0..1) 내, windowPoints가
  실루엣 내부에 위치하는지 검증.
- 기존 QA 유지: `go test -count=1 ./...`, `go vet ./...`,
  `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui" -o dist/consolord-windows-amd64.exe ./cmd/consolord`.
- 주의: `TestHatsNeverCoverEyes`는 현재 HEAD에서 이미 실패 중인 선행 이슈
  (캐릭터 장비 트랙 소유) — 본 계획 범위 밖.

---

## 7. 리스크/고려사항

- 건물 스프라이트를 교체하면 `lightWindows`·`hdBuildingAnchorX`·발자국 근사가
  동시에 무효화된다 → P0 메타화가 선행되지 않으면 회귀 위험.
- 256px급 스프라이트 × 7종은 에셋 용량 증가 — `embed.FS` 임베드 특성상 exe 크기 증가.
  PNG 최적화(pngquant 등) 또는 선택적 로딩 검토.
- 발자국 확장/축소는 이동 충돌에 영향 — 스프라이트 실루엣과 발자국을 맞추더라도
  `isBlockedByBuildingWall` 변경은 게임플레이 밸런스(문 앞 대기 위치)에 영향.
  변경 시 routes_test 회귀 확인 필요.

---

## 8. Interior improvement (선술집·예배당 내부 HD 인테리어)

작성 기준: `silverogic/interior-improve` (base `b79258f`, P3 포함).
기존 `proof/interiors*.png`는 `RenderHDInteriorRGBA`의 베이크 배경만 담고 있어 방이 비어 보였지만,
실제 런타임은 `internal/ui/mapview.go`의 2.5D 워커블 씬이 `Assets.Props`의 HD 가구 PNG를
`WorldEntity{Kind:"prop"}`로 내보내 `drawExplore`의 Y정렬 `drawList`에 겹쳐 그리는 구조였다.
이번 작업은 (1) 베이크 배경의 바닥·벽·러그·조명 품질을 끌어올리고, (2) 가구 레이아웃을
`gfx.InteriorProps` 단일 소스로 옮겨 런타임과 proof가 같은 Y정렬 레이어를 쓰도록 정리했다.

### 8.1 마커 어휘 (ASCII 맵 = `internal/game/tilemap.go`)

| 구역 | 문자 | 의미 | 충돌/상호작용 |
|---|---|---|---|
| 공통 | `#` | 벽 (북벽/측벽) | 고체 |
| 공통 | `<` | 마을 출구 문 (3타일 런) | 밟으면 `ReturnToTown()` |
| 공통 | `.` | 바닥 | 이동 가능 |
| 공통 | `@` | 플레이어 스폰 (파싱 시 `.`로 치환) | — |
| 선술집 | `F` | 돌 벽난로/하스 (북벽 앞) | 고체, 화덕 발광 |
| 선술집 | `K` | 여관 주인 바 카운터 (5타일 런) | 이동 가능, 밟으면 `ScreenTavern` |
| 선술집 | `R` | 여관 침대 (세로 2타일 런) | 이동 가능, 밟으면 `RestAtTavern` (20G, 다음날) |
| 선술집 | `t` | 원목 식탁+의자+머그/촛불 | 고체 |
| 선술집 | `O` | 맥주 통 | 고체 |
| 선술집 | `f` | 꽃 화분 (장식) | 이동 가능 |
| 선술집 | `C` | 진홍·금장 대형 카펫 영역 | 이동 가능, 바운딩 박스 전체를 하나의 러그로 렌더 |
| 예배당 | `#` | 아셀러 석벽 + 부벽 + 창/현수막/성인 니치 | 고체 |
| 예배당 | `<` | 석조 아치 출구 문 | 밟으면 `ReturnToTown()` |
| 예배당 | `K` | 제단 (3타일 런) | 이동 가능, 밟으면 `ScreenChapel` |
| 예배당 | `p` | 참나무 긴 의자 (총 8개) | 고체 |
| 예배당 | `L` | 촛대 (총 4개) | 고체, 촛불 발광 |
| 예배당 | `f` | 성수반 | 이동 가능 |
| 예배당 | `C` | 진홍 네이브 러너 카펫 영역 | 이동 가능, 연속 러너로 렌더 |

### 8.2 개선 내용

- **바닥**: 선술집은 8px 오크 널 + 스태거 이음/옹이/방향성 결 + 벽 기저 AO로 정리해 픽셀 노이즈를 제거.
  예배당은 대리석 체크보드에 베벨·대각 베인·미네랄 클라우드·스커프·벽 기저 AO를 추가.
- **러그**: 개별 타일 테두리 방식(붉은 타일 링)을 폐기하고 `C` 바운딩 박스를 하나의 면으로 처리.
  선술집은 금장 테두리·중앙 메달리온·코너 장식, 예배당은 연속 러너 + 로젠지 체인. 테이블이 러그 중앙에
  놓여도 메달리온이 가려지지 않도록 하단 배치.
- **선술집 벽/가구**: 반목조 상부 빔·기둥, 석조 웨인스코트, 오크 베이스보드, 리드선 창문.
  `K` 뒤 북벽에 좌우 1타일까지 확장한 백바 선반(병·탱커드·걸이 레일)을 베이크하고,
  바/하스/식탁/촛불/측벽 스콘의 따뜻한 광원과 벽난로 불빛 풀, 차가운 코너 비네트를 적용.
- **예배당 벽/가구**: 아셀러 + 부벽(캐피털/베이스/플루팅), 스테인드글라스 란셋(코발트/금/진홍),
  현수막(`tx=7,14`), 성인 니치(`tx=1,20`), 측벽 스콘, 석조 아치 출구.
  창문에서 바닥으로 3색 광선(빔)과 부드러운 색 유리 광풀을 투사하고, 촛대/제단 촛불 풀 + 차가운 석재 앰비언트.
- **플레이어-가구 레이어링**: `RenderHDInteriorRGBA`는 바닥/벽/러그/조명/가구 접촉 그림자만 베이크한다.
  `InteriorProps(tm, zone)`가 가구 스프라이트 ID·`FootX/FootY`(HD px)·`TargetH`를 결정론적으로 반환하고,
  `drawExplore`가 이를 `drawList`에 넣어 플레이어와 `groundY`로 Y정렬한다. HD 내부에서는 레거시
  `cachedEntities`의 prop 엔티티를 건너뛰어 중복 드로잉을 막고, `interiorMap` 변경 시 `interiorImg`와
  `interiorProps`를 함께 갱신한다. 가구는 베이크 접촉 그림자를 사용하고 외부 시간대 투영 그림자는 생략.
- **증거(비커밋)**: `go run ./cmd/proofgen proof/interiors_v2`로
  `before_interiors_*.png`, `interiors_*.png`, `interiors_before_after.png`,
  `composite_player_tavern/chapel.png`, `layering_tavern/chapel.png` 생성. 레이어링 시트는 같은 방에서
  플레이어가 식탁/긴 의자 뒤와 앞에 섰을 때의 Y정렬 결과를 나란히 보여준다.
- **테스트**: 기존 `TestRenderHDInterior*` 유지 + `InteriorProps` 레이아웃/Y정렬 불변식, 마커 영역 가구
  픽셀 존재, 전 구역 불투명(alpha=255), 결정론, `internal/game`의 마커 충돌/도달성/상호작용 불변 테스트 추가.

### 8.3 다른 건물 내부 확장 단계별 계획

추가 건물 내부는 nice-to-have였으나 `ZoneType`·맵·문 트리거·저장/로드·`NearbyFacility`·테스트를
동시에 건드리는 범위라 이번 브랜치에서는 구현하지 않고 계획만 남긴다. 공통 선행 작업은 다음과 같다.

- **I0 (공통, S)**: `ZoneType` 확장 + `LoadCurrentMap` 분기 + `EnterX/ReturnToTown` 문 심볼 매핑 +
  `drawExplore` 내부 판정을 `gfx.IsInteriorZone(zone)` 헬퍼로 통합 + 저장/로드·라우팅 회귀 테스트.
- **I1 (대장간, M)**: 도시 `F`(smithy) 트리거에 내부 `ZoneSmithy` 연결. 마커 예: `F` 용광로(화염 발광·연기),
  `A` 모루, `T` 공구 선반, `Q` 담금통, `W` 무기 걸이, `<` 출구. 기존 `blacksmith` 상호작용과 충돌하지 않게
  서비스 UI 범위 결정 필요. 리스크: 대장간 전용 가구/불꽃 글로우 에셋 추가, 주황 광원 과다 시 muddiness.
- **I2 (부두 창고, M)**: 도시 `D`(dock_warehouse)에 `ZoneDockWarehouse`. 기존 `barrel`/`crates`/`nets`/
  `chest` props 재사용 + 새 `dock_crate_stack`/`crane_hook`/`harbor_lantern` 후보. 찬란한 항만 창광 + 등불.
  리스크: 넓은 방의 빈 공간, 도시별 배치 차이, 기능(보관/거래) 없으면 장식에 그칠 수 있음.
- **I3 (시장 상점/감시탑, M~L)**: `M`은 현재 즉시 `ScreenMarket`을 열므로 내부 상점으로 바꾸면 UX/테스트
  회귀 위험 — 소유자 결정 필요. `V`(watchtower)는 작은 전망실(계단/화로/깃발/현수막)로 만들기 쉬우나
  맵 크기 가변화와 상호작용 가치 설계가 필요. 리스크: 상점 플로우 변경, 좁은 방 스케일.
- **I4 (오두막, L)**: `H`는 도시마다 여러 채라 전부 같은 내부로 들어가면 반복감이 큼. 도시/타일 해시별
  변형 2~3종 또는 일부만 입장 가능하게 하는 규칙 필요. 리스크: 콘텐츠 대비 공수 과다, 저장 호환.
- 각 단계 완료 기준: `cmd/proofgen` 시트 추가, `InteriorProps` 레이아웃/픽셀/불투명/결정론 테스트,
  게임 측 도달성·상호작용 테스트, `go test -count=1 ./...` + `go vet ./...` + Windows exe 빌드.

---

## 9. 대각선 벽(사선 성벽) 개발 기획

작성 기준: `silverogic/chapel-p0` 계열 최신 통합 지점(`8568323`, sprat `5906d04` 벽/문/수직 성문 포함).
대상 범위: HD 벽 타일 시스템(`RenderHDWallWithCornersRGBA`)에 45° 대각선 벽 세그먼트를 추가하기 위한
개발 기획. **이 절은 계획 문서이며 프로덕션 코드/맵/에셋은 아직 변경하지 않는다.**

### 9.1 개념과 목표

현재 HD 벽은 32×32 타일(`HDTilePx`) 단위의 **직교(수평/수직) 4방향 연결**만 지원한다.

- 연결 마스크: `WallConnN/E/S/W`(`internal/gfx/wall_door.go:13-18`), `WallConnMask`(`:88-103`)
- 대각선 마스크 `WallDiagNE/SE/SW/NW`(`:20-26`, `WallDiagMask` `:108-123`)는 **대각선 벽이 아니라**
  직교 벽끼리 만나는 오목 안쪽 모서리의 90° 마이터 처리를 위한 보조 마스크다. 이름이 비슷하므로
  신규 대각선 벽 마스크/함수는 반드시 다른 이름(`DiagRun*`, `DiagEnd*` 등)을 쓴다.
- 벽 타일 렌더: `RenderHDWallRGBA`(`:217-219`) → `RenderHDWallWithCornersRGBA`(`:226-461`).
  통일 8px 아셜러 코스(y=0,8,16,24), 노출면 4px 수직 코핑 레일, 상부 파라펫/총안, 오목 모서리
  마이터, 하부 플린스, 이끼 디테일을 절차적으로 그린다.
- 성문: `RenderHDGateTileRGBA(horizontal bool)`(`:467-`), 수평/수직 두 방향 지원. 수직 벽을
  가로지르는 `>`/`<`는 수평 통로, 수평 벽을 뚫는 `1`/`2`는 수직 통로로 그려진다
  (`internal/gfx/tileset.go:259-267`). 수직 성문은 `5906d04`에서 추가됐다.
- 건물 문: `RenderHDDoorRGBA(style, openProgress, glowCol)`(`:633-1005`) + `DoorStyle` 3종.

**정의**: 본 계획에서 "대각선 벽"은 격자 위에서 45° 방향으로 이어지는 벽 런(성벽/담장/울타리)을
뜻한다. 플레이어 이동은 4방향 1타일 스텝(`Engine.Move(dx, dy)`, `internal/game/tilemap.go:203-313`)이고
맵도 ASCII 타일 그리드이므로, **타일 자체를 회전시키는 방식이 아니라 대각선 면을 가진 전용 타일을
계단식(1스텝 = 가로 1칸 + 세로 1칸)으로 배치**하는 절충안을 채택한다.

| 후보 | 표현 | 장점 | 단점 | 판단 |
|---|---|---|---|---|
| A. 계단식 타일 (채택) | `/` `\` 전용 32×32 타일을 격자에 1칸씩 계단 배치, 타일 내부의 벽 띠가 45° | 기존 `TileMap`/`Move`/BFS/저장 구조 무변경, 충돌=셀 단위, 직교 벽과 동일 레이어 | 계단 실루엣이 보임(2x 줌에서 띠 폭/외곽선으로 완화) | **D1 기준안** |
| B. 진짜 대각 세그먼트 | 타일 경계를 비스듬히 가로지르는 2셀 점유 세그먼트 | 완전한 직선 45° | 충돌/시야/맵 문자/Y정렬/저장 전면 개편, 맵 파서 파괴 | 기각 |
| C. 2×2 블록 프리팹 | 대각 성벽 코너를 사전 조합 블록으로 | 미관 통제 쉬움 | 맵 작성 유연성 상실, 직교 벽 연결마다 별도 에셋 | D2 보조(코너/탑 연결 캡) 용도로만 |

**주요 사용처**

1. **성벽 모서리/대각 성벽**: 아이젠베르크 성벽(`internal/data/world.yaml:98-126`)은 현재 `#######` 축소/확장
   행으로 계단형 성벽을 만들고 있다(4~5행, 20~22행). 윈체스터 성벽(`:254-282`)도 외곽/내곽 사각 성벽의
   모서리가 계단형이다. 대각 타일로 교체하면 같은 충돌 면적을 유지하면서 시각만 사선 성벽이 된다.
2. **대각 담장/울타리**: 알더베리/브뤼허의 밭·목초지 경계(`:20-48`, `:176-204`)에 놓을 수 있는
   사선 목책/돌담. 단, 1차 범위는 석조 성벽(`#` 계열)만, 나무 울타리(`I`, `internal/ui/tileset.go:556-574`)는
   후속 확장으로 둔다.
3. **성문/탑 연결**: 대각 성벽 런의 끝을 직교 1타일 성문(기존 `>` `<` `1` `2`) 또는 감시탑(`V`,
   HD 스프라이트 및 `isBlockedByBuildingWall` 발자국 `internal/game/tilemap.go:153-190`)에 접속.
   플레이어 이동이 4방향이므로 **대각 통로 게이트는 만들지 않고**, 성문은 항상 직교 1타일 게이트하우스로
   두고 양옆에 대각 전이 캡 타일을 붙인다.

### 9.2 타일/에셋 설계

#### 9.2.1 문자/마커 계약

| 문자 | 의미 | 이동 방향(격자) | 충돌 | 비고 |
|---|---|---|---|---|
| `/` | SW→NE 상승 사선 벽 | `(x-1,y+1)` ↔ `(x+1,y-1)` | 고체 | YAML에서는 작은따옴표 단일 인용 권장 |
| `\` | NW→SE 하강 사선 벽 | `(x-1,y-1)` ↔ `(x+1,y+1)` | 고체 | YAML 작은따옴표 단일 인용 사용(예: `- '\../..'`, 백슬래시 이스케이프 없음). 이중 인용 시 `\\` 필요 |
| `#` | 기존 직교 벽 | 4방향 | 고체 | 변경 없음 |
| `>` `<` `1` `2` | 기존 직교 성문 | 통로 축 유지 | 통과/화면 전환 | 대각 런의 종단 1타일로만 사용 |

- 대각 타일은 **자기 셀 1칸만 점유**한다. 격자 외형상 계단이지만, 시각적 벽 띠가 셀 대각선을
  가로지르도록 그려 45°를 읽게 한다.
- 기존 `#` 벽과 같은 성격의 정적 구조물이므로 `isWallOrGateTile`(`internal/gfx/wall_door.go:75-85`)에
  `base == '/' || base == '\\'`를 추가하고, `isSolidTile`(`internal/game/tilemap.go:131-139`)에 두 문자를
  추가한다. `LoadCurrentMap`의 지형 추론 스킵 목록(`:98`)에도 `/`, `\`를 넣어 `BaseTiles`가 마커를
  유지하게 한다.

#### 9.2.2 대각 세그먼트 타일 세트

- **방향 2종 × 종단 상태(endMask) × 변형(variant 0..3)**.
  - `diagDir`: slash(`/`) / backslash(`\`)
  - `endMask`(4비트): 각 끝이 직교 벽/성문/탑과 접속하는지, 같은 사선이 이어지는지, 반대 사선과
    꼭짓점(apex)을 이루는지, 자유 종단인지 구분. 최소 구현은 `{연결, 자유}` 2비트로 시작하고
    D2에서 apex/전이 캡을 추가한다.
- **타일 내부 구도(32×32)**:
  - 벽 띠는 셀의 대각선을 따라 폭 **12~14px**로 그리고, 띠 바깥 두 모서리 삼각형은 **완전 투명**으로
    두어 지면(잔디/자갈)이 비쳐 보이게 한다(직교 벽 타일이 32×32 전면 불투명인 것과 다른 점).
  - 상단(북서쪽) 노출면: 3~4px 코핑 하이라이트 레일, 중앙: 아셜러 블록 면, 하단(남동쪽) 노출면:
    `colWallDeep`/`colWallShadow` + 1px `colWallInk` 외곽선. 45° 띠 내부에서도 블록 이음매는
    **세계 좌표 기준 수평 8px 코스(y=0,8,16,24)**를 유지해 직교 벽과 접속 시 코스가 어긋나지 않게
    한다(기존 `RenderHDWallWithCornersRGBA:245-285`의 코스 규칙과 동일).
  - 블록 면/베벨은 `drawStoneBlock`(`:156-212`)과 `colWall*` 팔레트(`:47-60`)만 사용한다. 순수 검정 금지,
    잉크는 `colWallInk #231B17`. 이끼는 `colWallMossDark/Mid`를 variant 홀수에서만 소량.
  - 종단 캡: 직교 벽/성문에 닿는 끝은 4×4 코핑 캡스톤을 45°로 마이터해 기존 수직 코핑 레일
    (`x=1..4` 또는 `x=27..30`)에 flush로 연결한다. 자유 종단은 1타일 폭의 기둥/코핑 캡으로 마감한다.

#### 9.2.3 오토타일 규칙

신규 `DiagRunMask`(이웃 8방향 중 같은 사선 방향 두 곳 + 직교 접속) 개념으로 렌더 상태를 결정한다.

| 셀 `(tx,ty)` | 왼쪽/위쪽 이웃 | 오른쪽/아래쪽 이웃 | 타일 상태 |
|---|---|---|---|
| `/` | SW `(x-1,y+1)`에 `/` 또는 직교 벽/문 | NE `(x+1,y-1)`에 `/` 또는 직교 벽/문 | 연속 사선(body) |
| `/` | 연결 없음/자유 | NE 연결 | 시작 캡(SW cap) |
| `/` | SW 연결 | 연결 없음/자유 | 종료 캡(NE cap) |
| `/` | SW가 `\` 또는 직교 벽 | NE가 같은 계열 | apex/전이 캡 |
| `\` | NW `(x-1,y-1)` | SE `(x+1,y+1)` | 위와 대칭 |
| `/` 또는 `\` | 인접 4방향에 `#`/성문/탑 | — | 직교 접속 캡(코스/코핑 정렬) |

- **직교 벽 쪽 처리**: `WallConnMask`가 대각 접속을 인식하도록 `isWallOrGateTile` 확장만으로는
  부족하다(대각 셀은 카디널 이웃이 아님). 직교 `#` 타일은 `WallDiagJoinNE/SE/SW/NW` 같은 별도 비트를
  계산해 `RenderHDWallWithCornersRGBA`의 접속면 코핑을 대각 띠 방향으로 1~2px 연장/마이터한다.
  기존 `WallDiagMask`(오목 모서리 마이터) 의미는 건드리지 않는다.
- **성문/탑 접속**: 성문 타일(`RenderHDGateTileRGBA`)은 `WallConnMask`로 가로/세로 방향이 정해지므로
  인접 대각 셀도 벽 연결로 세는 확장이 필요하다. 성문 양옆 대각 셀에는 접속 캡 변형을 강제한다.
  탑(`V`)은 5×3 발자국(`isBlockedByBuildingWall`)이라 대각 런이 탑 타일을 감싸지 않도록 맵 규칙상
  탑 바로 옆 1칸은 직교 `#` 또는 자유 종단으로 둔다.
- **결정론**: 변형 선택은 기존 `tileHash(tx,ty)%4`(`tileset.go:207`)와 동일. 캐시 키는
  `WallDoorCache.walls`(`wall_door.go:1156`)와 충돌하지 않게 별도 맵 `diagWalls`로 분리하거나
  키 상위 비트에 종류를 추가한다.

### 9.3 충돌/게임플레이

- **충돌 모델**: 대각 타일은 해당 셀 전체를 고체로 취급한다(계단형 발자국). 셀 내부 띠의 바깥 삼각형은
  시각적으로 투명하지만 충돌은 셀 단위로 유지해 4방향 `Move`(1셀 스텝)와 BFS/저장 모델을 그대로 쓴다.
  즉 플레이어는 계단 모서리에 부딪히며, 벽 띠를 뚫고 지나갈 수 없다.
- **`isBlockedByBuildingWall` 호환**: 대각 벽은 건물 발자국과 무관하며 기존 건물 5×3 규칙
  (`tilemap.go:153-190`, `building_meta.go:9-19`)은 변경하지 않는다. 맵 저작 규칙: 건물 트리거(`T/A/H/F/D/V/M`)
  반경 dx -3..+2, dy 0..2 안에는 대각 벽을 두지 않는다(문 앞 대기 공간 침범 금지).
- **통행성(코리도)**: 계단식 대각 벽은 모서리에서 대각선으로 1칸 폭이 좁아질 수 있으므로,
  **성문/탑/건물 문 앞 최소 2타일 폭 통로**를 보장한다. `routes_test.go`의 BFS(`:5-46`)가 모든 시설/출구
  도달성을 검사하므로 대각 벽을 넣은 맵은 이 테스트를 통과해야 한다. 테스트 BFS는 4방향이므로
  대각 통과를 가정하지 않는다.
- **NPC/몬스터**: 마을 NPC는 `N` 정적 마커(`mapview.go:180-183`)라 경로 탐색이 없다. 와일드 몬스터
  `StepMonsters`(`tilemap.go:429-508`)는 `.`/`,`만 밟으므로 대각 벽(고체)을 자동으로 피한다. 대각 벽을
  와일드에 쓸 경우에도 추가 변경 불필요.
- **상호작용**: `NearbyFacility`/`Interact`(`tilemap.go:338-416`)는 시설 문자만 보므로 영향 없음.
- **저장 호환**: 세이브는 `CityID`/`Zone`과 플레이어 상태만 저장하고 맵은 `world.yaml`/내장 맵에서
  재로드한다(`internal/game/save.go:16-17,37-38,68-69`). 따라서 맵에 `/` `\`를 추가해도 기존 세이브
  로드가 깨지지 않는다. 단, 구버전 exe로 신맵을 열면 대각 문자가 미지 문자로 취급될 수 있으므로
  릴리스 노트에 명시한다(세이브 스키마 버전 증가 불필요).

### 9.4 렌더링 통합

- **신규 함수(초안)** — `internal/gfx/wall_door.go`:
  - `RenderHDDiagonalWallRGBA(dir DiagDir, endMask int, variant int) *image.RGBA`
  - `RenderHDDiagonalJoinCapRGBA(...)`(D2, 직교 벽/성문/탑 접속 캡)
  - `WallDiagRunMask(tm *game.TileMap, tx, ty int) int` (신규 이름; 기존 `WallDiagMask`와 구분)
  - `WallDoorCache.diagWallTile(dir, endMask, variant)` (`WallDoorCache` `:1154-1188`에 `diagWalls map[int]*ebiten.Image` 추가)
- **GPU 타일맵 경로**: `RenderHDTilemapGPU`(`internal/gfx/tileset.go:108-270`)의 타일 루프에서
  `ch == '/' || ch == '\\'` 분기를 `base == '#'` 처리보다 먼저 두고, 대각 타일을 그린 뒤 기존
  시간대 틴트 `cr,cg,cb`(`:120-131`)를 **동일하게** `ColorScale`로 적용한다(밤 푸른 틴트/아침·저녁 웜틴트
  자동 일치). 대각 타일은 반투명 모서리를 가지므로 지면 타일/`ground` 베이크 위에 `Over` 합성된다.
- **그림자**:
  - 접지 접촉 그림자: 기존 직교 벽의 남/서 접지 스트립(`tileset.go:234-246`)을 대각 타일에도 적용한다.
    대각 띠의 노출 남동쪽 면을 따라 1~3px 어두운 스트립 + 2~3px 반투명 AO를 베이크하거나 타일 자체에
    포함한다(다른 타일과 겹침 순서 주의 — 타일 내부에 굽는 편이 캐시/정렬이 단순).
  - 시간대 투영 그림자(P3): `shadow_engine.go`의 `DayLight`(`:41-52`)와 `ProjectShadow`/`DrawCastShadow`
    (`:179-`)는 현재 Y정렬 건물 스프라이트에만 적용된다(`app.go:1342-1349`). 벽은 지형 레이어에
    베이크되어 있으므로 D1에서는 정적 접촉 그림자만 사용하고, D2 선택 과제로 `worldCacheKey`가
    이미 `tod`를 포함하므로(`app.go:56-62, 998-1004`) `RenderHDTilemapGPU`에서 `DayLight(e.Time)` 기반의
    대각 벽 캐스트 밴드를 지형에 베이크하는 방안을 검토한다(캐시 재생성 비용은 맵 크기 1회).
- **Y정렬/깊이**: D1은 직교 벽과 동일하게 지형 레이어(`worldImg`)에 베이크해 플레이어/엔티티가 항상
  위에 그려지게 한다(기존 직교 벽과 일관). D2에서 파라펫을 8~12px 북쪽으로 돌출시키는 2.5D 버전을
  도입할 경우, 지형 베이크를 유지하면 플레이어가 벽 뒤(북쪽)로 갈 때 가려져야 하는데 지형은 항상
  아래 레이어이므로 어색하다. 이 경우에만 대각 벽을 Y정렬 `drawOp`/`WorldEntity`로 승격하고
  발 기준선(`sortY` = 셀 하단 `ty*32+31`, 또는 기존 `mapview.go:101-106`의 +7 계약과 별도 HD 경로)
  으로 정렬한다. 컴포짓은 `app.go` `drawList` 정렬(`:1310-1359`) 경로를 재사용한다. **D1/D2 기본은
  평면 베이크 유지**.
- **레거시 폴백 경로**: `RenderHDTilemapGPU` 비사용 시 `internal/ui/mapview.go:135-136`이
  `DrawWallTile`(`internal/ui/tileset.go:280-`)을 호출한다. 대각 문자는 `DrawWallTile`이 `#`과 동일하게
  처리하도록 `tileAt == '#'` 체크를 "벽/대각" 판정으로 확장하거나 `DrawDiagonalWallTile` 폴백을 추가한다.
  HD 미로드 시에도 이동/도달성은 동일해야 한다.
- **캐시 무효화**: `worldImg`는 `worldCacheKey{cityID, zone, tod, animFrame, monRev}`와 `terrainMap`
  포인터 변경 시 재렌더된다(`app.go:1006-1046`). 대각 타일 추가로 새 캐시 키 필드는 필요 없으며,
  `defaultWallDoorCache`의 `diagWalls`는 정적이므로 프로세스 수명 동안 유지한다. 맵 런타임 변형이
  생기면 기존처럼 `e.Map` 포인터 교체 규칙을 따른다.
- **문/게이트**: 건물 문(`RenderHDDoorRGBA`)은 건물 메타(`building_meta.go:20-87`)의 앵커에만 붙으므로
  변경 없음. 대각 성벽의 출입구는 직교 성문 타일(`RenderHDGateTileRGBA`)로만 두고, 성문 좌우에
  대각 접속 캡을 배치한다.

### 9.5 코드/에셋 작업 목록

| 구분 | 작업 | 파일/함수 |
|---|---|---|
| 게임 | 대각 마커 2종 상수/헬퍼, `isSolidTile` 추가, `LoadCurrentMap` 지형 추론 스킵, 대각 벽 판정 헬퍼 | `internal/game/tilemap.go:98,131-139`, `state.go` 필요 시 |
| gfx | `DiagDir`/마스크, `RenderHDDiagonalWallRGBA`, 종단/전이 캡( D2 ), `WallDiagRunMask` | `internal/gfx/wall_door.go` (`:13-26` 상수군, `:467-` 게이트 인근) |
| gfx | `WallDoorCache.diagWalls` + `diagWallTile` | `internal/gfx/wall_door.go:1154-1188` |
| gfx | `RenderHDTilemapGPU` 대각 분기 + 접촉 그림자 + 틴트 | `internal/gfx/tileset.go:204-214` 인근 |
| gfx | 직교 벽-대각 접속 마이터 비트( D2 ) | `RenderHDWallWithCornersRGBA:385-439` 확장 또는 래퍼 |
| ui | 레거시 폴백 `DrawWallTile` 대각 처리(평면 근사) | `internal/ui/tileset.go:280-`, `mapview.go:135-136` |
| proof | 대각 성벽 전용 프루프 씬 추가(4방향/코너/성문/탑/주야) | `cmd/proofgen/main.go:109-163` 인근에 `walls_diagonal.png`, `walls_diagonal_zoom.png` |
| 맵 | (D3) 아이젠베르크/윈체스터 계단 성벽 모서리 대각 교체, 알더베리/브뤼허 사선 담장 후보 | `internal/data/world.yaml:98-126,254-282` |
| 문서 | 완료 후 9.6 진행 상황 및 `docs/HOUSE_ASSET_PLAN.md` 상단 기준 커밋 갱신 | 본 문서 |

에셋은 절차적 렌더러(`colWall*` + `drawStoneBlock`)로 생성하므로 별도 PNG 외주는 없다.
(선택) 성벽 대각 타일을 PNG로 굽는 경우에도 기존 팔레트/알파 QA 규칙을 따른다.

### 9.6 테스트/검증

- **단위 테스트(gfx)**:
  - `DiagRunMask` 진리표: `/`,`\` × 연속/시작/종료/apex/직교 접속/성문 접속/탑 인접 조합.
  - `RenderHDDiagonalWallRGBA` 전 방향 × 종단 × variant: 32×32 크기, 결정론, 띠 영역 불투명(alpha=255),
    모서리 삼각형 완전 투명, 사용 색이 `colWall*` 팔레트(+투명)로 한정, 블록 코스 y=0,8,16,24 정렬.
  - `WallDoorCache` 키 충돌 없음(대각/직교/성문 캐시 분리), 동일 입력 동일 이미지.
- **단위 테스트(game)**:
  - 대각 맵에서 `Move`가 대각 셀을 막고 인접 통로는 통과하는지.
  - 대각 성벽이 포함된 테스트 맵의 BFS 도달성(성문/탑/건물 문), `routes_test.go:5-46` 형식 확장.
  - 기존 `world.yaml` 4개 도시/와일드 라우트 테스트 무회귀.
  - 기존 세이브 로드 후 대각 맵 재로드 정상 동작.
- **proofgen**: 기존 `go run ./cmd/proofgen proof` 산출물(`walls_gates.png`, `walls_gates_zoom.png`,
  `wall_door_preview.png` — `cmd/proofgen/main.go:109-163,262-349`)에 더해 **대각 성벽 씬**을 추가한다.
  구성: `/` `\` 직선 런, 사각 성벽의 4 모서리 대각 교체, 자유 종단 기둥, 직교 `#`와의 접속,
  apex(`/\`), 동서/남북 성문(`>`/`1`) 연결, 감시탑(`V`) 인접, 주간/야간 틴트 비교, 2x NN 줌.
- **QA/성능**: 팔레트/알파 자동 검사, 대각 타일 신규 캐시 항목 수(방향2 × 종단≤8 × 변형4 = 64 내외)와
  맵 로드/재렌더 시간 확인. `go test -count=1 ./...`, `go vet ./...`,
  `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui" -o dist/consolord-windows-amd64.exe ./cmd/consolord`.
  (기존 선행 실패 `TestHatsNeverCoverEyes`는 본 계획 범위 밖.)

### 9.7 단계별 로드맵

공수 기준은 5절과 동일(S ≈ 반나절, M ≈ 1~2일, L ≈ 3일+; 코드+검증 기준, 에셋 외주 없음).

| 단계 | 내용 | 공수 | 선행 조건 | 완료 기준 |
|---|---|---|---|---|
| **D0** | 정의/계약 확정: `/` `\` 마커, 1타일 계단식 모델, 오토타일 진리표, 팔레트/투명 규칙, 테스트 스켈레톤 | **S** | 없음 | 문서/테이블 합의, 이름 충돌(`WallDiag*` 기존 용도) 정리 |
| **D1** | 직선 대각 타일 2방향 + 자유 종단 + `DiagRunMask`, `isSolidTile`/`LoadCurrentMap`, `RenderHDTilemapGPU` 분기, 레거시 폴백, 캐시, 단위 테스트 | **M** | D0 | 대각 테스트 맵 통행/차단/도달성 테스트, `walls_diagonal` 1차 프루프 |
| **D2** | 직교 벽/코너 마이터 접속 캡, apex, 직교 성문/탑 연결, 접촉/시간대 그림자, (선택) 2.5D 돌출 Y정렬 | **M** | D1 | 접속 진리표 전 조합 테스트, 성문+탑 조합 프루프, palette/alpha QA |
| **D3** | 도시 맵 통합: 아이젠베르크/윈체스터 성벽 모서리 교체, (선택) 알더베리/브뤼허 사선 담장, proof/라우트/성능 최종 검증 | **M~L** | D2, 맵 변경 승인 | 기존 라우트 테스트+신규 대각 도달성 통과, proof 시트/문서 갱신, Windows 빌드 |

**권장 순서**: D0 → D1 → D2 → D3. D1 산출물만으로도 “직선 대각 성벽”이 동작하며, D3 맵 적용은
시각 QA가 끝난 뒤 별도 커밋으로 분리한다.

### 9.8 리스크와 완화

| 리스크 | 영향 | 완화 |
|---|---|---|
| 32px 계단 타일이 45°로 읽히지 않음 | 시각 품질 저하 | 띠 폭 12~14px 고정, 2x NN 줌 프루프로 검수, 수평 8px 코스 유지, D2 apex/전이 캡 |
| 시각 띠와 셀 충돌의 미세 불일치(투명 삼각형에 걸침) | "벽에 막힌 듯" 느껴짐 | 셀 전체 고체 계약 유지, 4방향 이동 특성상 체감 최소, 맵 저작 시 여유 통로 확보 |
| 기존 `WallDiagMask`와 신규 대각 이름 혼동 | 오목 모서리 마이터 회귀 | 신규 식별자 `DiagRun*`/`RenderHDDiagonal*`로 분리, 기존 테스트 유지 |
| 오토타일 조합 폭발/캐시 증가 | 메모리/렌더 비용 | D1은 방향2×연속/캡×variant4로 최소화, endMask 상한·키 분리 테스트 |
| 대각 성문 통로가 4방향 이동과 불일치 | 플레이어 통과 불가/어색 | 대각 게이트 미도입, 기존 직교 성문 1타일 + 전이 캡만 사용 |
| 성문 방향 판정(`WallConnMask`)이 대각 인접을 놓침 | 성문/벽 접속 단절 | `isWallOrGateTile` 확장 + 성문 인접 캡 강제, D2 테스트 |
| 맵 YAML 백슬래시 이스케이프 실수 | 파싱 오류/맵 깨짐 | `/` `\` 모두 단일 인용 문자열 사용, 파서 테스트에 실제 맵 로드 포함 |
| 2.5D 돌출 시 Y정렬 복잡도 | 플레이어 가림 오류 | D1/D2 기본은 지형 베이크(평면), 돌출은 D2 선택 과제로 격리 |
| 시간대 그림자 캐시 비용 | 맵 전환/시간 경과 시 재렌더 증가 | `worldCacheKey.tod` 기존 구조 활용, 대각 접촉 그림자는 타일 내 베이크 |
| 맵 교체로 기존 통행로/도달성 회귀 | 진행 불가 | D3에서 `routes_test` BFS + 수동 플레이 체크, 충돌 셀 동일 유지 원칙(시각만 교체) |
