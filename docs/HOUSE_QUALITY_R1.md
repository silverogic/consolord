# House Quality R0+R1 구현 노트 (지붕·매스·PNG 아트 퀄리티 프로토타입)

구현 기준: 로컬 `main` `a357e8a` (chapel-p1/npc-p1/sit-p1/run-rules 포함).
계획 문서 `docs/HOUSE_QUALITY_PLAN.md`의 권장 기본값(A+ 하이브리드, 도시×건물 2변형,
1:1 네이티브 캔버스, 5×3 발자국 유지, 시즌 제외)을 그대로 적용했다.

## 1. 구현 범위 요약

| 영역 | 파일 | 내용 |
|---|---|---|
| R0 팔레트/페인트 | `internal/gfx/building_palette.go`, `building_paint.go` | `MatID`(17종) × 5단 램프, `Palette`(도시 4종), `PaintCtx{City,Variant,Seed,Pal}`, 재질/톤 추적 `paintBuf`(램프 다크닝/라이트닝, 베이어 디더, AO 밴드, 캐스트 섀도, 외곽선+림라이트, 메타 기록) |
| R0/R1 스탬프 아틀라스 | `building_stamps.go`, `assets/building_parts/atlas.png` | 손저작 ASCII 톤인덱스 스탬프 27종(창 7, 셔터 2, 화단, 통, 상자, 플랜터, 랜턴, 장작, 담쟁이, 장미덤불, 건초, 환기구, 종, 화분, 울타리, 빨랫줄, 자루, 간판) → 팔레트 독립 인덱스 PNG 아틀라스로 베이크 후 `//go:embed` |
| 재질/건축 프리미티브 | `building_material.go` | 석조(8px 코스)·벽돌(5px 코스)·회벽(균열/얼룩/탈락 패치), 반목조 프레임(니/십자/셰브론/측면 버팀), 창/란셋/장미창, 문(석/목조/벽돌 프레임+계단), 굴뚝(캡+점토 연통+그을음+연기 앵커), 퀸/버트레스, 창틀 AO, 벽 폴리곤 |
| 지붕 엔진 | `building_roof.go` | `RoofShape` 9종(GableFront/GableSide/Hip/HalfHip/Mansard/CrossGable/Pyramid/Shed/SteppedGable), `RoofMaterial` 5종(ClayTile/Slate/WoodShingle/Thatch/CopperPatina), 처마/서까래/홈통/박공, 용마루 캡·피니얼·십자가·풍향계·크레스팅, 지붕창(박공/눈썹), 굴뚝 투영그림자, 처마 AO, 계단식 박공 Stone Cap |
| 매스 문법 | `building_mass.go` | `MassSpec`/`WingSpec`/`PorchSpec`/`WindowLayout`/`MaterialZone`/`TimberStyle` 타입, 플린스/퀸/반목조/문/지붕 렌더 헬퍼, 벨코트/첨탑/핀나클/현수막/소품 배치 |
| R1 프로토타입 24종 | `building_proto.go`, `building_proto_chapel.go`, `building_proto_meta.go` | cottage·tavern·chapel × 4도시 × 2변형 = 24 curated 디자인(아래 표), 자동 생성 메타 테이블 |
| 런타임/메타 연결 | `building_meta.go`, `building_art.go`, `assets.go`, `app.go`, `landscape.go` | `BuildingMeta.Variants []VariantMeta`, `BuildingMetaForVariant(id, city, variant)`, `BuildingVariantForTile`, `BuildingAssetKey`, `App.buildingSprite(city,id,variant)`, 야간/상태 FX 변형 메타 사용 |
| 프루프/QA | `cmd/proofgen/quality.go`, `main.go`, `town.go`, `internal/gfx/building_quality_test.go` | `-bquality`, `-bmeta`, `-batlas`, `-bbefore` 플래그, QA 자동 테스트/지표 JSON·MD |

## 2. 1:1 네이티브 캔버스와 메타 계약

프로토타입 3종은 캔버스 높이를 기존 게임 표시 높이(`hdBuildingHeight`)와 정확히 일치시켜
런타임 NN 축소를 제거했다(표시 배율 `sc == 1.0`).

| 건물 | 구 캔버스 | 신 캔버스 | 표시 높이 | DoorAnchorX(고정) | 비고 |
|---|---:|---:|---:|---:|---|
| cottage | 256×176 | 256×156 | 156 | 0.5 (cx=128) | DoorStyleArch |
| tavern | 280×208 | 280×188 | 188 | **0.325** (cx=91/280) | DoorStyleTavern, 기존 앵커 보존 |
| chapel | 256×240 | 256×204 | 204 | 0.5 (cx=128) | DoorStyleChapel |

- `FootprintW=5`, `FootprintD=3` 유지. 문 개구부는 40×52 HD 도어 오버레이 위치
  (`Footprint` 기준 `groundY+1-52`)에 맞춰 그렸고 `r1_door_overlay.png`에서 24종 모두
  중앙 정렬(±1px)을 확인했다.
- 도어 앵커 **X**는 모든 도시/변형에서 동일(0.5/0.325/0.5)하도록 디자인했고,
  `DoorAnchorY`·`WindowPoints`·`SmokePoints`·`SignGlow`·`ForgeGlow`는 변형/도시별로
  다르므로 `BuildingMetaForVariant(id, city, variant)`로 조회한다.
- `BuildingMeta` API 확장(최소 변경):
  - `BuildingMeta.Variants []VariantMeta` (기본 Alderbury 2변형 목록)
  - `type VariantMeta struct { DoorAnchorX, DoorAnchorY float64; WindowPoints, SmokePoints []WindowPoint; ForgeGlow, SignGlow *WindowPoint }`
  - `BuildingMetaForVariant(id, city string, variant int) (BuildingMeta, bool)` — 프로토타입은
    도시·변형별 정적 테이블(`building_proto_meta.go`), 레거시 4종은 기존 `BuildingMetaFor(id)` 반환.
  - `building_proto_meta.go`는 `go run ./cmd/proofgen -bmeta`로 렌더 결과에서 자동 생성(커밋 대상).
- 로드 시 베벨: R1 프로토타입 PNG는 자체 P5 패스(웜 잉크 외곽선+림라이트)를 베이크하므로
  `BevelSprite` 로드 패스를 건너뛴다(기본/도시 PNG 동일 처리). 레거시 4종은 기존 그대로.
- `buildingArtSize`/옛 렌더러(`renderCottageArt` 등)는 호환용으로 남겨 두었다. `BuildingDoorAnchor`는
  프로토타입에 대해 새 메타 앵커를 반환한다.

## 3. 변형 PNG 매핑과 런타임 선택

| variant | alderbury | bruges / eisenberg / winchester |
|---:|---|---|
| 0 | `<id>.png` (기존 파일명) | `<city>_<id>.png` (기존 파일명) |
| 1 | `alderbury_<id>_v1.png` (신규) | `<city>_<id>_v1.png` (신규) |

- 대상 `id`는 프로토타입 `cottage`, `tavern`, `chapel` 3종이며 총 24 PNG(기존 12개 교체 + 신규 12개).
- 레거시 `smithy`, `market`, `dock_warehouse`, `watchtower`는 R1 범위 밖이라 기존 렌더러/기존 PNG/기존
  도시 변형(`<city>_<id>.png`, 전역 팔레트 스냅 경로)을 그대로 유지한다(28→40 PNG, 총 482,751 B).
- 런타임 선택: `BuildingVariantForTile(id, city, tileX, tileY)`가
  `tileHash(tileX*31+tileY*17+len(id)*11+cityIndex*29, tileX*3+tileY*5+len(city)*7) % 2`로 결정론
  선택 → `App.buildingSprite(city,id,variant)`가 해당 키의 임베드 PNG를 반환 → `drawEnt.variant`를
  통해 `lightWindowsMeta`/`buildingStateFXMeta`가 `BuildingMetaForVariant`를 사용.
- 같은 마을의 여러 cottage/tavern/chapel이 타일 위치에 따라 v0/v1을 섞어 표시된다.
- `cmd/proofgen/town.go` 프루프도 동일한 변형 선택/메타를 사용한다.

### 24종 디자인 표 (지붕 형태/재질)

| 건물 | 도시 | v0 | v1 |
|---|---|---|---|
| cottage | alderbury | GableSide / Thatch (초가+오른쪽 외쪽 윙+눈썹 지붕창+풍향기둥) | CrossGable / ClayTile (석조+중앙 박공+박공 포치+풍향계·건초) |
| cottage | bruges | SteppedGable / ClayTile (벽돌 계단식 박공+호이스트 빔+다락 원창) | Mansard / ClayTile (넓은 맨사드+아이언 크레스팅+박공 지붕창 2) |
| cottage | eisenberg | GableSide / Slate (저층 석조+반목조+3연통 큰 굴뚝+왼쪽 외쪽 윙) | CrossGable / Slate (석조+회벽 반목조+오른쪽 박공 윙) |
| cottage | winchester | GableFront / Slate (급경사 박공+석재 코핑+핀리얼+란셋 지붕창+버트레스) | Hip / Slate (넓은 우진각+풍향계+고딕 지붕창+박공 포치) |
| tavern | alderbury | GableSide / ClayTile (3층 젯티+반목조+2굴뚝+지붕창+현수간판) | CrossGable / Thatch (초가 십자박공+왼쪽 외쪽 윙+2굴뚝) |
| tavern | bruges | SteppedGable / ClayTile (3층 벽돌 계단식 박공+호이스트 빔+현수간판) | Mansard / ClayTile (넓은 2층 맨사드+지붕창 3+크레스팅+2굴뚝) |
| tavern | eisenberg | GableSide / Slate (젯티 상층+거대 3연통 굴뚝+오른쪽 외쪽 윙) | CrossGable / Slate (왼쪽 박공 윙+십자박공+2굴뚝) |
| tavern | winchester | GableFront / Slate (3층 석조+석재 코핑+고딕 지붕창+2굴뚝) | GableSide / Slate (오른쪽 돌출 박공 윙+장미창+지붕창 2+풍향계) |
| chapel | alderbury | GableFront / ClayTile (벨코트+십자가+장미창+란셋) | GableSide / ClayTile (왼쪽 측랑+용마루 벨코트+장미창+현수막) |
| chapel | bruges | SteppedGable / ClayTile (벽돌 계단식 박공+십자가+장미창) | GableFront / ClayTile (구리 첨탑 플레슈+박공면 장미창+오른쪽 측랑) |
| chapel | eisenberg | GableSide / Slate + 서쪽 석조 타워·구리 첨탑 (종+십자가) | GableFront / Slate (벨코트+오른쪽 측랑) |
| chapel | winchester | GableFront / Slate (모서리 핀나클 2+십자가+박공면 고딕 창+장미창) | GableSide / Slate + 중앙 석조 타워·구리 첨탑 (종루 루버·장미창·핀나클) |

지붕 재질 구현: ClayTile(엇쌓기 6px 행·기와 곡면 하이라이트·깨진 기와·이끼·원통 용마루),
Slate(7px 계단 코스·겹침 그림자·보수 슬레이트·빗물 얼룩), Thatch(7px 단·대각 짚결·처마 프린지·
밧줄 용마루 롤), WoodShingle·CopperPatina(스탠딩심·녹청)도 엔진에 구현되어 있다(프로토타입 주 지붕은
Clay/Slate/Thatch 사용, 동판은 첨탑에 사용).

## 4. 퀄리티 파이프라인 (A+ 하이브리드)

1. **P0 매스**: 각 디자인이 벽/플린스/윙/포치/반목조/창·문 소켓을 픽셀 좌표로 배치.
2. **P1 재질**: `fillAshlar`(8px HD 벽 코스 정렬, 블록별 명암/치핑/이끼), `fillBrick`(5px 코스
   러닝본드, 헤더/그을음), `fillPlaster`(큰 얼룩, 균열, 하단 습기, 탈락→벽돌 노출),
   지붕 재질 패턴, 스탬프 아틀라스 합성.
3. **P2 광원**: 좌상단 고정. 벽/지붕 그라데이션 + 베이어 4×4 순서 디더로 5단 램프 스텝 전환.
4. **P3 AO/그림자**: 처마 밴드(2열 솔리드+디더 페이드), 젯티 하부 AO+코벨, 창틀/문 주변 AO,
   지붕 위 굴뚝/지붕창/돌출 박공 투영 그림자(오른쪽 아래).
5. **P4 스탬프/소품**: 아틀라스 27종(창 7종, 셔터, 화단, 장미덤불, 담쟁이, 통/상자/자루/장작/건초,
   화분, 랜턴, 종, 간판 등)을 팔레트 리맵 합성. 간판·등·문 계단·담쟁이·배너는 프리미티브.
6. **P5 마감**: 실루엣 바깥 1px 웜 잉크 `#231B17` 외곽선(내부 디테일 보존), 상/좌 실루엣 1px 림라이트
   (+1 램프), 2진 알파(0/255). 모든 픽셀은 활성 `PaintCtx` 램프 색만 사용(오프팔레트 0).

### 스탬프 아틀라스 규약

- `internal/gfx/assets/building_parts/atlas.png` = 팔레트 독립 **톤 인덱스 아틀라스**.
  - 픽셀 인코딩: `R = MatID+1`(0=투명), `G = tone(0..4)`, `B = 0`, `A = 255`.
  - 단일 행 1px 간격으로 스탬프를 배치하며 배치/크기는 `stampDefs`에서 결정론 계산.
- 소스는 `building_stamps.go`의 ASCII 픽셀맵(`.` 투명, `x` 잉크, `0-4` 주재질 톤,
  `a-e` 보조재질 톤, `A-E` 3차 재질 톤). 도시 팔레트로 렌더 시 자동 리컬러.
- 재베이크: `go run ./cmd/proofgen -batlas <outdir>` → `atlas.png` + `<outdir>/atlas_preview.png`.
- 테스트(`TestBuildingQualityStampAtlasCommittedAndUsed`)가 커밋된 atlas.png와 정의의 픽셀 일치를 검증.

## 5. 프루프/QA 명령과 산출물

```sh
# 1) 메타 테이블 재생성(디자인 변경 시)
go run ./cmd/proofgen -bmeta
# 2) 아틀라스/에셋 PNG 재베이크
go run ./cmd/proofgen -batlas -buildings -bvariants proof/house-quality-r1
# 3) 전체 프루프 + R1 프루프/지표 (flag는 위치 인자보다 먼저!)
go run ./cmd/proofgen -buildings -bvariants -bcities -bnight -batlas \
  -bquality -bbefore proof/house-quality-r1/before proof/house-quality-r1
# 4) 마을 컨텍스트(변형 선택 반영)
go run ./cmd/proofgen -bench proof/house-quality-r1/bench
```

`proof/house-quality-r1/` 산출물(모두 gitignore, 미커밋):

| 파일 | 내용 |
|---|---|
| `r1_roof_before_after.png` | 3종 before(구 PNG) vs after v0/v1, 1:1 + 72px 대머리 캐릭터 동반 |
| `r1_cities_variants.png` | 4도시 × 3종 × 2변형 그리드(1:1, 그림자 포함) |
| `r1_scale_72px_bald.png` | 72px 대머리 캐릭터 기준 1:1 마을 스케일 씬(alderbury/bruges 12종) |
| `r1_scale_72px_bald_4x.png` | 위 씬 대표 3종 4× NN 확대(디테일/픽셀 검수) |
| `r1_night.png` | 4도시 × 3종 주/야간(야간 틴트+창 발광+연기+간판 램프, 변형 메타 앵커) |
| `r1_silhouette.png` | 4도시 × 3종 변형 실루엣 마스크(v0 빨강/v1 시안/겹침 pale) |
| `r1_door_overlay.png` | 24종에 닫힌 40×52 HD 도어 FX 합성(앵커 정렬 검수, 2× 확대) |
| `r1_metrics.json` / `r1_metrics.md` | 자동 QA 지표(팔레트/하이진/불투명도/엣지/PNG 크기/해시/실루엣 IoU/메타) |
| `atlas_preview.png` | 스탬프 아틀라스 아트 프리뷰(3×) |
| `buildings_cities.png`, `buildings_night.png`, `wall_door_preview.png`, `buildings_grounding.png`, … | 기존 프루프도 새 에셋으로 재생성 |

### 자동 QA 결과 요약 (최종 실행 기준)

- 24종 전부: **off-palette 0**, **semi-alpha 0**, **pure-black 0**, **pale fringe 0**, 결정론(2회 렌더 바이트 동일).
- 고유색 수: 39~64색(램프 기반 제한 팔레트; 다재질 tavern 2종이 61~64로 계획 목표 32~56을 소폭 상회).
- 프로토타입 24 PNG 합계 **368,774 B (360.1 KB)** — 2MB 예산 대비 18%, 장당 최대 21,479 B (<32KB).
- 전체 건물 PNG 40장 합계 **482,751 B** (기존 28장 230,109 B → R1 프로토타입 교체/추가 포함).
- 실루엣 다양성(동일 도시 v0 vs v1): IoU **0.555~0.829** (전부 ≤0.90, 브뤼허 cottage 44.5% 마스크 차이).
- 건물 종류 간 IoU(Alderbury v0): cottage-chapel 0.519, cottage-tavern 0.584, tavern-chapel 0.641 (<0.80).
- 지붕 문법: 형태 6종 사용(GableFront/GableSide/Hip/Mansard/CrossGable/SteppedGable + 내부적으로
  Shed/HalfHip/Pyramid 지원), 재질 3종 이상(ClayTile/Slate/Thatch + 첨탑 CopperPatina) 사용.
- 엣지 밀도 85.9~90.8%: 구조적 텍스처(코스/기와 행/짚결/창살)로 인한 높은 밀도이나, 1:1 및 4× 육안
  검수에서 노이즈가 아니라 재질 패턴으로 읽힘.
- 메타 계약: 24종 정적 메타 == 렌더 측정 메타, 창/연기/간판 앵커 아트 위 착지, 도어 앵커 X 고정
  (0.5/0.325/0.5), 런타임 스케일 1.0. 기존 `TestBuildingMeta*`/`TestBuildingVariant*` 그대로 통과.
- `go test -count=1 ./...`, `go vet ./...`, `go build ./...`, `go run ./cmd/verify-assets` 통과.
- Windows exe: `dist/Consolord-House-R1.exe` (gitignore).

## 6. 남은 과제 (R2/R3/R4)

- **R2**: `smithy`, `market`, `dock_warehouse`, `watchtower` 4종은 여전히 레거시 렌더러/구 캔버스(비정수 NN
  축소 0.75~0.94)다. 동일 파이프라인으로 이식 + `WoodShingle`/`CopperPatina` 주 지붕 활용, 도시별 시그니처
  (브뤼허 계단식 박공, 윈체스터 첨탑, 아이젠베르크 갱도 지붕) 전면 확산 + 변형 2종 PNG 베이크가 필요하다.
  `building_meta.go`의 레거시 4종 메타는 아직 수동 표.
- **R3**: 야간 `lightWindows`는 여전히 메타 창 영역에 단색 사각 발광을 덮어 창살을 가린다(현재 유리
  영역 크기로 축소했고 장미창은 내부 트레이서리 안쪽으로 제한). 유리 마스크 기반 발광, 상태 FX(연기/불빛/
  간판) 픽셀 스타일 정합, HD 벽/대각 성벽과의 8px 코스·잉크 정밀 비교는 R3 범위.
- **R4**: 접지/투영 그림자(`BakeBuildingShadowRGBA`) 재보정, Y정렬/5×3 발자국 vs 표시 폭 문서화,
  팔레트 PNG/지연 로드 최적화, 시즌 변형(선택), `HOUSE_ASSET_PLAN.md` 갱신.
- **선택 개선**: tavern 2종 고유색 61~64 → 56 이하로 줄이려면 소품 재질 사용 최적화 필요. `HalfHip`/`Pyramid`
  전용 디자인은 아직 프로토타입에 배치하지 않음(엔진 지원만). 문 뒤 어두운 개구부는 기존 규약 유지
  (게임 중 HD 도어 오버레이는 진입 시에만 표시).
