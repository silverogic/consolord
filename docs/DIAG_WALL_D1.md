# 대각선 벽 D0 계약 + D1 구현 노트

기준 계획: `docs/HOUSE_ASSET_PLAN.md` §9. 이 문서는 §9의 D0(정의/계약)와 D1(직선 대각 타일
2방향 + 자유 종단 + 오토타일 + 충돌)의 구현 계약을 확정한다. D2(직교 벽/성문/탑 마이터 접속
캡, apex 전이 캡, 시간대 그림자)와 D3(도시 맵 통합)는 이 문서의 범위 밖이며, 프로덕션 맵
(`internal/data/world.yaml`)은 변경하지 않는다.

## 1. 마커 계약

| 문자 | 의미 | 격자 진행축 | 충돌 | YAML 작성 |
|---|---|---|---|---|
| `/` | SW→NE 상승 사선 벽 | `(x-1,y+1)` ↔ `(x+1,y-1)` | 셀 전체 고체 | 작은따옴표 문자열 권장: `- '..../...'` |
| `\` | NW→SE 하강 사선 벽 | `(x-1,y-1)` ↔ `(x+1,y+1)` | 셀 전체 고체 | 작은따옴표 문자열 필수 권장: `- '\....\..'` (이스케이프 없음). 이중따옴표에서는 `\\` 필요 |
| `#` | 직교 벽 | 4방향 | 고체 | 기존과 동일 |
| `>` `<` `1` `2` | 직교 성문 | 기존 통로 축 | 통과 | 대각 런의 종단 1타일로만 사용(D2 접속 캡) |

- 파서/로더: `LoadCurrentMap`의 지형 추론 스킵 목록에 `/`, `\`를 포함해 `Tiles`/`BaseTiles`가
  마커를 그대로 유지한다. 이동/도달성 판정은 `isSolidTile`이 두 문자를 고체로 취급한다.
- YAML 안전성: 두 마커 모두 작은따옴표 스칼라(`'...'`)를 사용한다. Go 테스트 픽스처는
  `world.yaml`을 건드리지 않고 `game` 패키지 테스트용 맵 문자열로 검증한다.

## 2. 1타일 계단식 모델

- 대각 벽은 **자기 셀 1칸만 점유**한다. 시각적 벽 띠는 셀 대각선(SW↔NE 또는 NW↔SE)을
  45°로 가로지르며, 띠 바깥의 두 모서리 삼각형(투명 영역)은 지면이 비쳐 보인다.
- 플레이어 이동은 기존 4방향 1타일 스텝(`Engine.Move`) 그대로이며, 대각 셀은 셀 전체가 고체다.
  따라서 계단형 발자국이 되지만 충돌/BFS/저장/맵 파서 구조는 변경하지 않는다.
- 기존 `WallDiagNE/SE/SW/NW`/`WallDiagMask`는 **직교 `#` 벽의 오목 모서리 90° 마이터** 전용이며
  이번 작업에서 의미/동작을 바꾸지 않는다. 신규 대각 벽 식별자는 모두 `DiagRun*` /
  `RenderHDDiagonal*` / `WallDiagRunMask` / `WallDoorCache.diagWalls`를 사용한다.

## 3. 오토타일 계약 (`WallDiagRunMask` / `DiagRunMask` 비트)

`WallDiagRunMask(tm, tx, ty)`는 해당 셀의 대각 방향과 양 끝 연결 상태를 비트마스크로 반환한다.
`WallDiagRunDir(tm, tx, ty)`는 `DiagDirSlash`/`DiagDirBackslash`를 반환한다.

| 비트 | 이름 | `/` 기준 | `\` 기준 | 의미 |
|---|---|---|---|---|
| `1<<0` | `DiagRunA` | SW `(x-1,y+1)` | NW `(x-1,y-1)` | 같은 방향 대각 타일이 축 방향으로 이어짐(본체) |
| `1<<1` | `DiagRunB` | NE `(x+1,y-1)` | SE `(x+1,y+1)` | 같은 방향 대각 타일이 축 방향으로 이어짐(본체) |
| `1<<2` | `DiagOrthoA` | W `(x-1,y)` 또는 S `(x,y+1)` | W `(x-1,y)` 또는 N `(x,y-1)` | A 끝 모서리에 직교 `#`/성문이 인접 |
| `1<<3` | `DiagOrthoB` | E `(x+1,y)` 또는 N `(x,y-1)` | E `(x+1,y)` 또는 S `(x,y+1)` | B 끝 모서리에 직교 `#`/성문이 인접 |
| `1<<4` | `DiagJoinA` | SW 모서리에 `\`의 끝이 접함 | NW 모서리에 `/`의 끝이 접함 | 반대 사선 apex/전이 후보(D2 전용 캡) |
| `1<<5` | `DiagJoinB` | NE 모서리에 `\`의 끝이 접함 | SE 모서리에 `/`의 끝이 접함 | 반대 사선 apex/전이 후보(D2 전용 캡) |

진리표(D1 렌더 상태는 A/B 연결 + 자유 종단만 사용, Ortho/Join은 D2 캡 입력):

| 셀 | A 끝 연결 | B 끝 연결 | 상태 | D1 렌더 |
|---|---|---|---|---|
| `/` | `DiagRunA` 또는 `DiagOrthoA` | `DiagRunB` 또는 `DiagOrthoB` | 연속 본체 | 양 끝 flush(캡 없음) |
| `/` | 없음 | 연결 | 시작 캡(A 자유 종단) | A 끝 캡스톤 |
| `/` | 연결 | 없음 | 종료 캡(B 자유 종단) | B 끝 캡스톤 |
| `/` | 없음 | 없음 | 단독 세그먼트 | 양 끝 캡스톤 |
| `\` | `DiagRunA` 또는 `DiagOrthoA` | `DiagRunB` 또는 `DiagOrthoB` | 연속 본체 | 위와 대칭 |
| `\` | 없음 | 연결 | 시작 캡(NW 자유 종단) | A 끝 캡스톤 |
| `\` | 연결 | 없음 | 종료 캡(SE 자유 종단) | B 끝 캡스톤 |
| any | `DiagJoinA/B` | — | apex/전이 후보 | D1은 자유 종단 캡으로 근사, D2에서 전용 전이 캡 |

- 맵 경계 밖 이웃은 연결 없음(자유 종단)으로 취급한다.
- 변형(variant 0..3)은 `tileHash(tx,ty)%4`로 결정하며 캐시 키는
  `dir(1bit) | endMask(6bit)<<1 | variant(2bit)`를 `WallDoorCache.diagWalls` 별도 맵에 저장해
  기존 `walls` 키(`(diagMask<<6)|(mask<<2)|variant`)와 충돌하지 않는다.
- D1에서 `isWallOrGateTile`/`WallConnMask`/`WallDiagMask`는 변경하지 않는다(기존 직교 마이터 무회귀).
  D2에서 직교 접속 비트(`DiagOrtho*`)를 이용한 마이터 캡을 추가한다.

## 4. 팔레트/알파/그림자 규칙

- 사용 색은 기존 HD 벽 팔레트(`colWallInk`, `colWallMortar`, `colWallDeep`, `colWallShadow`,
  `colWallMid`, `colWallMidWarm`, `colWallLight`, `colWallHi`, `colWallCap`, `colWallMossDark`,
  `colWallMossMid`) + 완전 투명(`A=0`)으로 한정한다. 순수 검정(`#000000`) 금지, 잉크는
  `colWallInk #231B17`.
- 반투명 픽셀(0 < alpha < 255) 없음: 외곽 삼각형은 완전 투명, 벽 띠/캡은 완전 불투명(fringe 없음).
- 벽 띠 폭은 수직 두께 약 12~14px(`|x+y-31|<=9` 또는 `|x-y|<=9`, 19px 수평 슬라이스).
- 8px 아셜러 코스는 세계 y 기준(`y%8==7` 모르타르 관절 행)을 유지해 직교 벽과 코스가 일치한다.
- 상단(북/북서) 노출면: 1px 잉크 외곽 + 코핑 하이라이트 레일(약 4px) → 중앙 아셜러 블록 →
  하단(남/남동) 노출면: `colWallDeep`/`colWallShadow` + 1px 잉크 외곽. 이끼는 홀수 variant에만 소량.
- 자유 종단 캡은 벽 축에 수직인 5~6px 두께 캡스톤 슬래브로, 띠 폭보다 좌우 2px 넓게 그려
  기둥/코핑 캡으로 읽히게 한다. 캡 외곽은 잉크로 닫는다.
- 접지/시간대 반투명 AO 스트립은 D1 타일 자체에 굽지 않는다(팔레트/불투명 계약 유지).
  D2에서 접촉/시간대 그림자를 별도 규칙으로 추가한다.

## 5. 렌더링/캐시/폴백 계약

- 신규 CPU 렌더러: `RenderHDDiagonalWallRGBA(dir DiagDir, endMask int, variant int) *image.RGBA`
  (`internal/gfx/diag_wall.go`), 32×32 RGBA, 결정론적.
- 연속 코너 처짐 방지: 대각 체인의 셀은 모서리만 맞닿으므로 32×32 타일만으로는 셀 경계마다 띠가
  모서리에서 1px로 조여 보인다. `RenderHDDiagonalWallLayerRGBA`가 32×32 타일을
  `DiagWallOverhangPad(10px)` 패딩 레이어에 넣고, 연결된 `DiagRunA/B` 끝의 **비대각 인접 두 셀**
  모서리 삼각형(오프셋 스트립)에만 띠를 확장해 45° 띠가 셀 경계를 넘어 연속으로 보이게 한다.
  대각 연속 셀 자체는 각자 타일을 그리며, 자유 종단 캡은 셀 내부에 머문다. `RenderHDDiagonalWallRGBA`
  32×32 계약/테스트는 그대로 유지한다.
- 캐시: `WallDoorCache.diagWalls map[int]*ebiten.Image` + `diagWallTile(dir, endMask, variant)`
  (패딩 레이어 이미지 캐시, 그리기 오프셋 `(-DiagWallOverhangPad, -DiagWallOverhangPad)`).
- GPU 경로: `RenderHDTilemapGPU` 1차 타일 루프에서 `base == '/' || base == '\\'`를 `#`보다 먼저
  처리해 지면/층 바닥만 깔고(지면 베이크 `land`가 있으면 생략), 지면·직교 벽·성문·접촉 그림자 뒤
  2차 패스에서 대각 레이어를 `Over` 합성하며 기존 시간대 틴트(`cr,cg,cb`)를 동일하게 적용한다.
  대각 타일은 지형 레이어(`worldImg`)에 베이크되어 플레이어/엔티티 아래에 그려진다
  (기존 직교 벽과 동일한 z 순서). 오버행은 셀 지면/바닥 위에만 올라가며 나중 타일 바닥에 덮이지 않는다.
- 레거시 폴백: `internal/ui/mapview.go`의 base 스위치에 `/`, `\` 분기를 추가하고
  `internal/ui/tileset.go`의 `DrawDiagonalWallTile`이 8×8 평면 대각 벽을 그린다(HD 미로드 시에도
  이동/도달성 동일, 크래시 없음).

## 6. 테스트 스켈레톤

- `internal/game/diag_wall_test.go`: 마커 로드(`LoadCurrentMap`, `BaseTiles` 유지), `isSolidTile`,
  테스트 맵에서 `Move` 차단/통과, 4방향 BFS 도달성(양 방향 + 자유 종단), YAML 단일따옴표
  픽스처 파싱.
- `internal/gfx/diag_wall_test.go`: `WallDiagRunMask` 진리표 조합(연속/시작/종료/단독/직교 인접/
  apex 후보), `RenderHDDiagonalWallRGBA` 방향×마스크×variant 크기/결정론/불투명 띠/투명 삼각형/
  팔레트 한정/8px 코스/캡 존재, 캐시 키 분리 및 동일 입력 동일 이미지, `RenderHDTilemapGPU`
  스모크(비어있지 않은 픽셀, 대각 타일 존재).
- 기존 `wall_door_test.go`/`walls_gates`/`routes_test.go` 무회귀.
- 프루프: `cmd/proofgen -diagwall proof/diag-wall-d1`가 테스트 맵 씬(1x/2x/4x NN), 팔레트/QA 시트,
  72px BALD 캐릭터 스케일 씬, 인게임 유사 씬을 생성한다. (proof/, dist/는 커밋하지 않음)
