# 성당(예배당) 내부 형태 개편 기획서 — 강단 · 주교 NPC

작성 기준: `silverogic/chapel-plan` 브랜치(HEAD `89b78ea`, `silverogic/tavern-counter` + 선술집·예배당 HD interior v2 통합 상태).
이 문서는 **기획/설계 문서**이며 프로덕션 코드는 수정하지 않는다. 모든 구현 항목은 "제안"이다.

표기 규칙:
- **[현재 코드에 존재]** — 이 워크트리의 실제 코드에서 확인한 사실(경로·함수·라인 범위 인용).
- **[제안]** — 이 문서에서 새로 제안하는 맵·에셋·코드 변경.
- **조정 가능** — 오너가 값을 바꿀 수 있는 미관/설정 항목(블로커 아님).

용어 정리:
- **강단(講堂/壇)** = 제안하는 "raised dais(돌출한 단상) + 그 위의 단 하나의 설교단/강대(pulpit/lectern)" 조합. 현재 코드에는 강단 개념이 없고 `K` 마커 3칸 제단(`chapel_altar`)만 있다.
- **주교(Bishop)** = 성당 내부에 상주하는 새 NPC. 현재는 월드에 스프라이트/액터로 존재하지 않고, 성당 메뉴 화면(`ScreenChapel`)의 정적 초상화(`npc_priest`)와 하드코딩 라벨뿐이다.

---

## 1. 현재 성당 내부 진단

### 1.1 렌더 파이프라인과 화면 크기 — [현재 코드에 존재]

- **맵 데이터**: `internal/game/tilemap.go:19-31` `chapelInteriorRows` (22×11). 모든 도시가 같은 성당 내부를 공유한다(`LoadCurrentMap`, `tilemap.go:39-108`; `case ZoneChapel: rows = chapelInteriorRows`).
- **진입/이탈**: `internal/game/world.go:58-63` `EnterChapel()` → `ZoneChapel` + `ScreenExplore` + `LoadCurrentMap()`; `tilemap.go:224-234` `Move()`에서 `K` → `ScreenChapel`(플레이어는 접근 타일에서 이동하지 않음), `<` → `ReturnToTown()`.
- **탐험 화면**: `internal/gfx/app.go:983-984` `drawExplore`, interior 분기 `app.go:994-1046`.
  - 배경(바닥·벽·러그·조명)은 `RenderHDInteriorRGBA(e.Map, e.Zone)` (`internal/gfx/interior.go:218-263`)로 1회 베이크 → `a.interiorImg`.
  - 가구는 `InteriorProps(e.Map, e.Zone)` (`interior.go:133-211`) → `app.go:1259-1282`에서 `drawList`에 넣고 `groundY`(= `FootY`) 기준 `sort.SliceStable` (`app.go:1284`)로 플레이어와 Y-정렬.
  - 성당 전용 타일/벽/바닥/러그/출구: `drawChapelTile` (`interior.go:900-915`), `drawChapelNorthWall` (`923-982`), `drawChapelLancet` (`984-1031`), `drawChapelBanner` (`1033-1065`), `drawChapelNicheStatue` (`1067-1095`), `drawChapelSideWall` (`1097-1114`), `drawChapelFloor` (`1118-1198`), `drawChapelRunnerArea` (`1200-1263`), `drawChapelExit` (`1274-1356`).
  - 조명: `interiorSceneLighting` 성당 분기 (`interior.go:1404-1445`), `applyChapelFloorPools` (`1541-1556`), `applyInteriorBeams/Glows` (`1472-1539`), 그림자 `interiorPropShadowFootprint` (`1588-1613`), 비네트 `applyInteriorVignette` (`1652-1676`).
- **HD 미로드 폴백**: `internal/ui/mapview.go:410-548` `renderChapelWalkableScene` (픽셀 풀백, 창 `tx==4/11/18` 하드코딩 `449`, 제단 `tx==11` 하드코딩 `499-507`).
- **화면 크기**: `ScreenW×ScreenH = 1600×900` (`app.go:22-23`), 메인 패널 `mainW=1188`, `mainH=776` (`app.go:918-919`), 탐험 뷰포트 `innerW=1168`, `innerH=730` (`app.go:988-990`), `scale=4.0`, `HDTilePx=32` → **뷰포트에 약 36.5×22.8타일**이 보인다.
  - 현재 성당 22×11 = 704×352 HD px → 뷰포트의 약 60%×48%(면적 약 29%)만 차지하고 카메라가 맵 밖으로 못 나가 **맵 전체가 작은 섬처럼 중앙에 박혀** 보인다. 선술집도 22×11로 같은 한계를 공유한다.

### 1.2 현재 ASCII 맵 (22×11) — [현재 코드에 존재]

`internal/game/tilemap.go:19-31`:

```text
0123456789012345678901
######################  y=0   북벽(창 4,11,18 / 버팀벽 / 배너 / 성인 니치)
#....L....KKK....L...#  y=1   K: 제단 3칸 (x=10..12, 중심 11)
#........CCCCC.......#  y=2
#..f.....CCCCC.....f.#  y=3
#..p.p...CCCCC...p.p.#  y=4
#........CCCCC.......#  y=5
#..p.p...CCCCC...p.p.#  y=6
#........CCCCC.......#  y=7
#..L.....CCCCC.....L.#  y=8
#..........@.........#  y=9   스폰 @ (11,9)
#########<<<##########  y=10  출구 < (x=9..11) — 아치 중심은 tx=10
```

- 마커: `#` 벽(고체), `<` 출구(걸음 가능, 마을 복귀), `K` 시설(걸음 가능, 밟으면 `ScreenChapel`), `p` 좌석(고체), `L` 촛대(고체), `f` 성수반(걸음 가능), `C` 카펫(걸음 가능), `.` 바닥, `@` 스폰.
- 마커 수(`internal/game/interior_test.go:126-145`가 고정): `K=3, p=8, L=4, f=2, C=35, #=59`. 고체 `p, L`, 걸음 가능 `K, f, C, <, .`.
- 렌더 프롭(`interior_test.go:170-207`): `chapel_altar` 1 (`K` 3칸 run 중심 → `FootX=368`, `FootY=1*32+30=62`, `TargetH=98`), `chapel_pew` 8 (`TargetH=56`), `chapel_candelabra` 4 (`TargetH=72`), `chapel_font` 2 (`FootY=y*32+24`, `TargetH=60`).
- 벽 장식 하드코딩: 창 `isChapelWindow(tx)` = `tx==4||11||18` (`interior.go:918`), 버팀벽 `tx%3==0 && !window` (`944`), 배너 `tx==7,14` (`971-973`), 성인 니치 `tx==1,20` (`974-975`), 측벽 촛대 `ty==3||7` (`1111-1113`), 창 빛줄기/바닥 풀 `interior.go:1406-1421`, `1547-1555` (`y=82/84` 고정).
- 카펫: `C` 35칸은 x=9..13(5칸), y=2..8(7행)의 **제단 아래 사각 러그**다. 문에서 제단으로 이어지는 통로(runner)가 아니다(`interiorCarpetBounds`, `interior.go:322-355`가 `C` 전체의 bbox를 잡아 한 장으로 그림).

### 1.3 현재 성당 화면/상호작용 — [현재 코드에 존재]

- `ScreenChapel`은 `internal/gfx/app.go:1779-1809` `drawChapel`:
  - 타이틀 `chapel.title`, 인사말 `chapel.greeting` — ko/en 모두 **"신부(Priest)"** 문구(`internal/i18n/locales/ko.yaml:84`, `en.yaml:84`).
  - 초상화 `Portraits["npc_priest"]` (128×128 PNG, `app.go:1788-1792`), 라벨 **하드코딩** `Pick("성당 신부", "Chapel Priest")`, 모토 하드코딩.
  - 메뉴: `[1] 기도` → `ChapelPray()` (`world.go:65-72`), `[2] 봉헌 치유`(15G) → `ChapelHeal()` (`world.go:74-84`, 로그 문구 "사제의 축복"), `[3/Esc] 나가기`.
- 탐험 HUD 프롬프트: `app.go:1492-1497` `near == 'K'`일 때만 `prompt.near_altar`("성당 제단 앞입니다. [E] 신부님께 기도 및 치유 받기"). `NearbyFacility` 성당 분기는 `K, <`만 반환(`tilemap.go:331-335`), `Interact`는 `K` → `ScreenChapel` (`tilemap.go:366-371`).
- **성당 내부 NPC 액터 없음**: 마을 NPC는 `npcs.yaml`의 도시별 1명(`NPCByCity`, `data/loader.go:212-214, 267-270`; 현재 4명: miller/smith/captain/scholar)만 존재하고, 마을 맵 `N` 타일에서 스폰된다. 게다가 HD interior 경로에서는 `app.go:1144-1149`가 `cachedEntities` 루프를 즉시 `break`하므로 **interior 맵에 NPC 엔티티를 넣어도 그려지지 않는다**. 주교는 별도 액터 경로가 필요하다.

### 1.4 현재 코드 진단 요약 (문제점)

| # | 영역 | 문제 | 근거 |
|---|---|---|---|
| D1 | 규모/형태 | 22×11이 36.5×22.8타일 뷰포트에 비해 너무 작아 "무대 상자"처럼 보임. 신랑(nave)이 짧고(문→제단 8칸) 후진(apse)이 없음. | `app.go:988-990`, `tilemap.go:19-31` |
| D2 | 대칭 | 문 아치 중심은 `tx=10`(출구 run x=9..11의 `role==width/2`, `drawChapelExit:1278-1290`)인데 제단·카펫·스폰은 `x=11` 축 → **문과 축이 1칸 어긋남**. | `tilemap.go:29-30`, `interior.go:1283-1285` |
| D3 | 조형 | 제단이 벽에 붙은 3칸 `K` 블록 하나뿐. 높이 단(daise)·계단·강대(pulpit)가 없어 "강단"으로 읽히지 않음. | `tilemap.go:21`, `interior.go:175-181` |
| D4 | 좌석 | 좌석 8개(각 2행×2열, x=3/5·17/19)가 중앙 러그(x=9..13)에 바짝 붙고, 좌석 스프라이트(128×75 PNG → TargetH 56에서 폭 ~96px=3타일)가 서로 2타일 간격이라 **스프라이트끼리 1타일씩 겹쳐** 뭉쳐 보임. | `interior.go:190-191`, `interior_test.go:170-207` |
| D5 | 카펫 | `C`가 문에서 이어지지 않는 5×7 사각 러그이고, 남쪽 1칸(y=9)은 맨바닥 → 동선이 시각적으로 안내되지 않음. | `tilemap.go:22-28` |
| D6 | 하드코딩 | 창 x(4/11/18), 배너(7/14), 니치(1/20), 측벽 촛대 행(3/7), 바닥 풀 y(82/84), 아치 중심 계산이 전부 22폭/11높이 전제. 맵만 키우면 장식이 깨짐. | `interior.go:918, 944-975, 1111, 1406-1441, 1547-1555` |
| D7 | 바닥 | `drawChapelTile`은 `ty==0`만 북벽으로 그림 → 후진(apse)처럼 여러 행에 걸친 둥근/뾰족한 끝단을 표현할 수 없음. | `interior.go:900-907` |
| D8 | NPC/데이터 | 성당 내 주교 액터·프리셋·전용 대사 없음. `drawChapel` 라벨/인사말이 "신부"로 고정. HD interior에서 `npc` 엔티티는 스킵됨. | `app.go:1144-1149, 1779-1809`, `npcs.yaml` |
| D9 | 에셋 | 흰색 로브/주교모(미트라) 아웃핏·헤드기어 없음(§4.1). | `atelier.go:291`, `features.go:247-266`, `wearable.go:71-95` |
| D10 | 테스트 결합 | `game/interior_test.go`와 `gfx/interior_test.go`가 22×11, 마커 수, 픽셀 좌표(tx=2/4 등), 프롭 수, `proofgen` 플레이어 좌표에 강하게 결합. | `interior_test.go`, `cmd/proofgen/main.go:370-409` |

### 1.5 "강단"의 정의 — [제안]

- **강단 = 단일 돌출 단상(`D`, raised dais) + 그 앞 중앙의 단 하나의 설교단/강대(`T`, pulpit) + 그 위에 서는 주교(`B`)**.
- 기존 3칸 `K` 제단(`chapel_altar`)은 기본 성당 배치에서 **제거**하고(강단 하나 원칙), `chapel_altar.png`는 P3 대성당 변형용으로만 보존한다.
- `K` 마커는 **강단 계단 앞 중앙의 기도/접근 타일**로 남겨 기존 `K → ScreenChapel` 의미(밟으면 메뉴 열림, 접근 타일 유지)를 그대로 보존한다.

---

## 2. 형태 개편안 — [제안]

### 2.1 설계 원칙

1. **한눈에 들어오는 단일 화면**: 29×19 타일(928×608 HD px) → 뷰포트 1168×730의 약 80%×83%를 채워 스크롤 없이 성당 전체가 보이게 한다(36.5×22.8타일 한계 내). 카메라가 맵 밖으로 못 나가는 기존 클램프(`app.go:1058-1069`)와도 잘 맞는다.
2. **축 정렬**: 폭 29(홀수) → 중심축 `x=14`. 출구 `<` run 3칸(x=13..15)의 아치 중심이 `tx=14`가 되어 축과 정확히 일치(현재 off-by-one 해소). 스폰 `@`(14,17), 카펫 x=13..15, 강단 x=11..17, 강대/주교 x=14 모두 같은 축.
3. **포인트-포칼**: 상단 후진(apse, 3단으로 좁아지는 폴리곤) + 중앙 로즈 창 + 좌우 란셋. 빛줄기 3~4개가 **강단과 주교 위로** 내려온다.
4. **강단 하나**: `D` 단상 1개(7×2칸, 12타일) + 계단 `S`(5칸, 1행) + 강대 `T` 1개 + 주교 `B` 1명. 제단/성체함 등 두 번째 단상 없음.
5. **대칭**: 좌석 블록·카펫·촛대·성수반·후진·창이 모두 `x=14` 축 기준 거울 대칭.
6. **기존 상호작용 보존**: `K`(걸음 가능 → `ScreenChapel`, 접근 타일 유지)와 `<`(마을 복귀)의 `Move`/`Interact`/`NearbyFacility` 의미를 유지하고, `B`/`T`를 추가 트리거로 확장한다.

### 2.2 제안 ASCII 맵 (29×19) — [제안]

```text
          1111111111222222222
01234567890123456789012345678
#############################  y=0   후진 크라운 벽 + 로즈 창(x=13..15)
###########.......###########  y=1   후진 바닥 x=11..17
#########...........#########  y=2   후진 바닥 x=9..19
#######...............#######  y=3   후진 바닥 x=7..21
#..........DDDBDDD..........#  y=4   강단 D(11..17) + 주교 B(14,4)
#..........DDDTDDD..........#  y=5   강단 D + 강대 T(14,5)
#.........L.SSSSS.L.........#  y=6   계단 S(12..16) + 촛대 L(10,18)
#............CKC............#  y=7   기도/접근 K(14,7) + 카펫 C(13,15)
#............CCC............#  y=8   신랑 통로
#......p.p.p.CCC.p.p.p......#  y=9   좌석 1행 (좌 7,9,11 / 우 17,19,21)
#............CCC............#  y=10
#......p.p.p.CCC.p.p.p......#  y=11  좌석 2행
#............CCC............#  y=12
#......p.p.p.CCC.p.p.p......#  y=13  좌석 3행
#............CCC............#  y=14
#.........f..CCC..f.........#  y=15  성수반 f(10,18)
#....L.......CCC.......L....#  y=16  촛대 L(5,23)
#............C@C............#  y=17  스폰 @(14,17)
#############<<<#############  y=18  출구 <(13..15), 아치 중심 tx=14
```

- 크기: **29×19** (928×608 HD px). 벽 `#` 두께 1타일, 후진은 상단 4행(0..3)에 걸쳐 7→11→15→19→(4행부터 27)칸으로 넓어진다.
- 마커 수(제안, `LoadCurrentMap`에서 `@`는 `.`로 치환되고 테스트는 원본 행 문자열 기준으로 셈): `#`, `D=12`, `B=1`, `T=1`, `S=5`, `K=1`, `p=18`, `L=4`, `f=2`, `C=31`, `< =3`, `@=1`. (정확한 수치는 구현 시 테스트로 고정.)

#### 마커 매핑 표

| 마커 | 의미 | 걸음 가능 | 상호작용 / 렌더 | 현재 대비 |
|---|---|---|---|---|
| `#` | 벽(후진/신랑/측벽) | ✗ | 벽 페이스 종류별 렌더(§2.4) | 유지(분류 규칙 변경) |
| `.` | 바닥(대리석 체커) | ✓ | `drawChapelFloor` | 유지 |
| `C` | 카펫(중앙 러너) | ✓ | `drawChapelRunnerArea` (bbox) | 유지(배치 변경: 문→계단) |
| `<` | 출구 | ✓ | 밟으면/`E` → `ReturnToTown()` | 유지(3칸, 중심 tx=14) |
| `K` | 기도/접근 타일(강단 계단 앞) | ✓ | 밟으면 `ScreenChapel`(이동 안 함), `E` → `ScreenChapel` | 유지(3칸 블록 → 1칸) |
| `p` | 좌석(pew) | ✗ | `chapel_pew` 프롭 | 유지 개수 8→18, 대칭 3행 |
| `L` | 촛대 | ✗ | `chapel_candelabra` 프롭 + 글로우 | 유지 4개, 위치 변경 |
| `f` | 성수반(font) | ✓ | `chapel_font` 프롭 | 유지 2개, 입구 측면 |
| `D` | **강단 단상(dais)** | ✗ | 베이크 렌더(단상 상면 + 남쪽 앞면 리스/그림자). `isSolidTile`에 이미 포함. | 신규 |
| `S` | **강단 계단(steps)** | ✓ | 베이크 렌더(계단 디딤면/그림자). 걸을 수 있음. | 신규 |
| `T` | **강대/설교단(pulpit)** | ✗(성당 전용) | `chapel_pulpit` 프롭(Y-sort) + 글로우. `NearbyFacility`/`Interact` → `ScreenChapel`. | 신규 |
| `B` | **주교(bishop)** | ✗(성당 전용) | 액터(PaperDollRenderer, `DirDown` 고정, 강단 위 elevation). `NearbyFacility`/`Interact` → `ScreenChapel`. | 신규 |
| `@` | 스폰 | — | `(14,17)` → 파싱 후 `.` | 유지 |

**존(zone) 한정 고체 처리 주의**: `T`는 마을에서 선술집 트리거, `B`는 마을에서 게시판 트리거이므로 전역 `isSolidTile`에 추가하면 마을 입장이 막힌다. 제안: `internal/game/tilemap.go`에 `isSolidTileInZone(ch rune, zone ZoneType) bool`를 두어 `isSolidTile(ch) || (zone == ZoneChapel && (ch == 'B' || ch == 'T'))`를 반환하고, `Move()`의 충돌 검사와 테스트의 도달성 검사가 같은 함수를 쓰게 한다. `D`는 현재도 `isSolidTile`에 포함(`tilemap.go:112-113`)이라 그대로 동작한다.

### 2.3 현재 vs 제안 비교

```text
[현재 22×11]                         [제안 29×19]
######################               #############################
#....L....KKK....L...#               ###########.......###########   ← 후진(apse)
#........CCCCC.......#               #########...........#########
#..f.....CCCCC.....f.#               #######...............#######
#..p.p...CCCCC...p.p.#               #..........DDDBDDD..........#   ← 강단+주교
#........CCCCC.......#               #..........DDDTDDD..........#   ← 강대
#..p.p...CCCCC...p.p.#               #.........L.SSSSS.L.........#   ← 계단
#........CCCCC.......#               #............CKC............#   ← K(계단 앞)
#..L.....CCCCC.....L.#               #......p.p.p.CCC.p.p.p......#   ← 좌석 3행
#..........@.........#               #......p.p.p.CCC.p.p.p......#
#########<<<##########               #......p.p.p.CCC.p.p.p......#
  ↑ 문 아치 tx=10 (축 x=11과 어긋남)  #.........f..CCC..f.........#
                                     #....L.......CCC.......L....#
                                     #............C@C............#
                                     #############<<<#############
                                       ↑ 문 아치 tx=14 = 중심축
```

### 2.4 구역별 구성 — [제안]

1. **후진(apse, y=0..3)**
   - 벽 분류: `drawChapelTile`의 `if ty == 0` 하드코딩을 **인접 판정**으로 교체한다. 벽 타일 `#`에 대해
     - 남쪽(아래) 이웃이 벽이 아니면 → **북벽/후진 정면 페이스**(`drawChapelNorthWall` 계열),
     - 좌/우 이웃이 벽이 아니면 → **측벽 페이스**(`drawChapelSideWall`),
     - 양옆·아래가 모두 벽이면 → **벽 매스**(어두운 회랑/석재 채움).
   - 로즈 창: `(13..15, y=0)` 3타일 폭으로 베이크(중심 464px). 좌우 란셋은 후진 사면 벽 `(11,0)`·`(17,0)` 또는 `(9,1)`·`(19,1)` 페이스에 배치. 기존 `isChapelWindow(tx)` 상수는 제거/대체.
   - 배너·성인 니치는 후진 양옆 긴 벽 페이스(예: y=3의 x=2/26 니치, y=3의 x=5/23 배너)로 이동하거나 `drawChapelNorthWall`의 하드코딩 `switch tx`를 좌표 파라미터/마커 기반으로 바꾼다.
   - 후진 바닥은 신랑보다 한 톤 밝은 대리석 + 로즈 창 색 풀. 후진 뒤쪽으로 돌아갈 수 있는 **앰뷸러토리**(x=7..10, 18..21 경유)는 열어 둔다(주교 뒤쪽 시야 확보, `B`/`T`는 고체라 관통 불가).
2. **강단(dais, y=4..5, x=11..17) + 계단(y=6, x=12..16)**
   - `D`/`S`는 `drawChapelTile`에서 베이크(권장)한다.
     - `D`: 대리석 단상 상면(밝은 아이보리/웜그레이 체커 + 금색 테두리 2px), `D` 남쪽 경계(y=5)에 **단상 앞면 리스(높이 10~12px)**: 상단 하이라이트 라인, 중간 석재 블록, 하단 접지 그림자. 좌우 경계에는 1~2px 측면 음영.
     - `S`: 2~3단 디딤면을 가로로 그리고 각 단 사이에 1~2px 그림자. 좌우로 이어진 `S`는 이음매 없이 연속(이웃 검사). 계단은 걸을 수 있어 플레이어가 계단 위에서 `T`/`B`에 가까이 설 수 있다.
   - **왜 프롭이 아니라 베이크인가**: 단상/계단은 플레이어가 밟고 지나다니는 바닥 레이어이고, `RenderHDInteriorFurnishedRGBA`·`proofgen`·결정성 테스트가 바닥 베이크를 그대로 재사용하기 때문. 베이크면 Y-정렬 경합(플레이어가 계단에 설 때)이 생기지 않는다. Y-정렬이 필요한 것은 "세워진" 강대(`T`)와 주교(`B`)뿐이다.
3. **강대(pulpit, `T` at 14,5)**
   - 새 프롭 `chapel_pulpit` (PNG 96×144 원본 → `TargetH≈84`, `AnchorX 0.5`, `FootX=464`, `FootY=5*32+30=190`). 디자인: 팔각/원형 석재+참나무 설교단, 상단 책받침에 펼친 성서/촛불 1개, 금색 띠 장식. 주교(`B`) 바로 앞을 가려 **상반신만 보이는 설교 실루엣**을 만든다.
   - `InteriorProps`(`interior.go:174-199`)에 `case 'T'` 추가, `assets.go:128` 프롭 목록, `qa_test.go:289` 검증 목록, `interiorPropShadowFootprint`(`interior.go:1602-1609`)에 `chapel_pulpit` 발자국 추가, `interiorSceneLighting`에 작은 촛불 글로우 추가.
4. **주교(`B` at 14,4)**
   - 프롭이 아니라 **액터**로 그린다(§3.5, §4.2). `drawExplore`의 interior 분기에서 `interiorProps`를 넣은 뒤, 성당일 때만 `bishop` drawEnt를 추가해 같은 `drawList`에서 `groundY`로 정렬한다.
5. **좌석(pews, y=9/11/13, x=7·9·11 / 17·19·21)**
   - 3행 × 좌우 3칸 = 18개. 각 행의 스프라이트(폭 ~96px=3타일)가 2타일 간격 마커로 자연스럽게 이어져 **긴 벤치 행**을 이룬다. 좌우 블록 스프라이트 범위는 대략 x=6..13 / 16..23으로, 중앙 3타일(x=13..15) 러너와 정확히 맞닿고 바깥쪽은 5타일 폭 측랑을 남긴다. 좌석은 북쪽(강단)을 향해 배치.
   - 행 간격 2타일(64px) vs 스프라이트 높이 56px → 8px 통행 여백, 플레이어(72px)가 좌석 사이를 걸을 때 Y-정렬로 자연스럽게 가려짐.
6. **중앙 러너(carpet, x=13..15, y=7..17)**
   - 출구 문(18행) 안쪽 스폰(14,17)에서 시작해 `K`(14,7)와 계단 앞까지 이어지는 3타일 폭 크림슨 러너. `C` 31칸 + `K` + `@` 위치가 bbox 안에 들어가 `interiorCarpetBounds`가 3×11 직사각형으로 한 번에 그린다(중간에 `K`가 있어도 bbox 규칙 덕분에 끊기지 않음).
   - `drawChapelRunnerArea`의 로젠지 개수는 고정 5개 좌표(`ry0+34, +86, ...`, `interior.go:1243`)라 세로 길이 352px에서도 비율이 맞도록 **길이 비례 배치**로 바꾸는 것을 권장.
7. **성수반/촛대**
   - `f`: 입구 좌우 (10,15), (18,15) — 기존처럼 걸음 가능, `FootY=y*32+24`.
   - `L`: 계단 좌우 (10,6), (18,6) + 입구 뒤쪽 (5,16), (23,16). 글로우는 기존 `chapel_candelabra` 로직 재사용.
8. **조명(빛줄기·바닥 풀)**
   - 로즈 창(중심 x=464)에서 강단/주교 위로 3색(코발트/골드/크림슨) 빔: `interiorBeam{x0≈448/464/480, y0=34, y1≈170, halfW 8~10, slant 0}`, 강단 위 바닥 풀 타원 중심 `(464, 150)` 부근.
   - 후진 란셋 2개에서 강단 좌우로 사선 빔 2개.
   - 측벽 촛대 글로우 행을 `ty in {6, 11, 16}` 등 새 행으로 이동(하드코딩 `[3,7]` 제거).
   - 제안: `K`/계단 앞은 약간 어둡고 강단과 주교가 가장 밝아 시선이 위로 모이게 한다.

### 2.5 `K` → `ScreenChapel` 상호작용 보존 및 확장 — [제안]

- `Move()` (`tilemap.go:224-234`): 성당에서 `K` 밟기 → `e.Screen = ScreenChapel; return`(플레이어 좌표 유지) **그대로**. `<` → `ReturnToTown()` **그대로**.
- `B`/`T`는 고체(존 한정)라 `Move`로는 진입 불가. 대신:
  - `NearbyFacility()` 성당 분기(`tilemap.go:331-335`)에 `B`, `T` 추가. 2타일 반경 내 `K`/`B`/`T`/`<` 중 먼저 잡히는 마커 반환(모두 `ScreenChapel` 또는 `<`로 귀결).
  - `Interact()` (`tilemap.go:347-375`): `case 'B'`: `if e.Zone == ZoneChapel { e.Screen = ScreenChapel } else { e.Screen = ScreenBoard }`; `case 'T'`: `if e.Zone == ZoneChapel { e.Screen = ScreenChapel }`.
  - `app.go:1492-1497` 프롬프트 분기: 성당에서 `K`/`B`/`T` 모두 `prompt.near_bishop`(새 키: "성당 강단 앞입니다. [E] 주교님께 기도 및 치유 받기" / "Before the pulpit. Press [E] to pray or receive the Bishop's blessing."). 기존 `prompt.near_altar` 키는 호환용으로 남기거나 함께 갱신.
- 접근성: 플레이어가 (14,8)에서 위로 이동 → `K`(14,7)에서 멈추고 메뉴 열림. 계단 `S`로 우회해 (14,6)에 서면 `T`(14,5)가 1칸 거리, `B`(14,4)가 2칸 거리 → `E`로도 열림. 기존 테스트의 "K 밟으면 접근 타일 유지" 시나리오는 좌표만 (14,8)→(14,7)로 바꿔 유지.

### 2.6 Y-정렬/높이 규칙 — [제안]

- 기준식(기존): 모든 프롭/액터 `groundY = FootY = tileY*32 + 30` (HD px). `drawList`는 `groundY` 오름차순.
- 강단 위 주교: `groundY_bishop = 4*32 + 30 - 12 = 146` (elevation 12px). 주교 스프라이트는 `targetH=72`(플레이어와 동일) → 화면상 발이 약 3.5타일에 해당하는 위치에 뜨고, 강단 앞면 리스(y≈170~192)보다 위에 서므로 "단상 위"로 읽힌다.
- 강대 `T`: `groundY = 5*32 + 30 = 190` → 주교(146)보다 크므로 **강대가 주교 앞을 가림**(상반신 노출). 플레이어가 계단(6행)에 서면 `groundY = 6*32+30 = 222` (계단 위 elevation은 시각적 보정 없이 바닥 기준; 필요 시 `S` 위에 있을 때 -4px 보정 옵션) → 플레이어가 강대/주교보다 앞. `K`(7행)는 254.
- 주교 뒤(후진 y=3)로 돌아간 플레이어는 `groundY = 3*32+30 = 126` < 주교 → 주교 뒤에 그려짐(자연스러움).
- 주교 그림자: 별도 소프트 타원(발밑 146)을 베이크 단상 위에 그리거나 `noGroundShadow` 예외 후 `drawList`에서 소프트 섀도 1개. 강단 바닥의 다른 그림자와 겹치지 않게 낮은 강도(0.28).

---

## 3. 주교(Bishop) NPC 디자인 — [제안]

### 3.1 정체성 / i18n

| 항목 | 제안 값 | 비고 |
|---|---|---|
| 내부 ID | `chapel_bishop` (액터/프리셋), 프리셋 함수 `BishopAvatarSpec()` | 도시별 NPC ID와 분리 |
| 표시 이름 | ko "성당 주교" / en "Chapel Bishop" | `drawChapel` 하드코딩 라벨 교체, i18n 키 `chapel.bishop_name` |
| (선택) 고유명 | ko "주교 세베리누스" / en "Bishop Severinus" | 조정 가능. 기본은 직함 "주교"로 단순하게 |
| 역할/모토 | ko "빛의 축복이 모험가의 앞길을 비추기를." / en "May the light guide your footsteps." | 기존 하드코딩 문자열을 `chapel.bishop_motto` 키로 이동 |
| 인사말 | ko `주교: "평화가 함께하길, 여행자여. 지친 몸과 영혼을 쉬어가시게."` / en `Bishop: "Peace be with you, traveler. Rest your weary spirit before the pulpit."` | `chapel.greeting` 갱신 ("신부"→"주교", "제단"→"강단") |
| 치유 로그 | ko "성당에 15G를 봉헌하고 주교의 축복으로…" | `world.go:82` "사제"→"주교" |
| 초상화 | `npc_bishop` (128×128 PNG) 신규, 없으면 `npc_priest`로 폴백 | `app.go:1788-1792` |

- 주교는 **도시별 마을 NPC(`NPCByCity`)가 아니라 성당 전용 프리셋**이다. 모든 도시 성당이 같은 맵을 공유하므로 주교도 공용 1명으로 충분하다. 병렬 `npc-plan` 브랜치의 NPC 바디 엔진 문서(`docs/NPC_BODY_ENGINE_PLAN.md`, 이 워크트리에는 아직 없음)와 합칠 때는 동일 필드를 가진 `NpcSpec`/프리셋 레지스트리 항목(예: `scene: chapel`)으로 옮겨 적으면 된다. 이 워크트리 기준 대응 타입은 `data.AvatarSpec` (`internal/data/loader.go:169-188`)이다.

### 3.2 `AvatarSpec` 프리셋 (이 워크트리의 실제 구조 기준)

```yaml
# [제안] data.AvatarSpec 프리셋 (내부 ID: chapel_bishop)
body_type: tall        # 조정 가능: balanced (기본 체형)
face_shape: oval
eyes: normal
brows: normal
expression: calm
beard: long            # 조정 가능: full / mustache / none
beard_color: silver    # 백발/백수염
eyewear: none
hair_style: short_cut  # 조정 가능: parted / bald (미트라 밑 옆머리만 노출)
headgear: bishop_mitre # 신규 헤드기어
skin: light            # 조정 가능: warm
outfit: bishop_robe    # 신규 원피스형 흰 로브
back: ""               # 망토/코프 없음 (한 벌옷 원칙)
weapon: ""             # 빈손 (P3에서 선택적 금장 주교지팡이)
```

- `builds["tall"] = {neck:40, shoulders:30, waist:61, hand:55, stance:5, head:29}` (`atelier.go:103-108`) → 강단 위에서 약간 크고 단정한 실루엣. `balanced`도 무방.
- `silver` 모발 팔레트는 `hairTones("silver") = (0x817987, 0xd1c9c1, 0xfff4df)` (`atelier.go:161-162`) — 거의 흰색. 수염은 `BeardColor: silver`로 별도 지정 가능(`features.go:162-188`).
- `calm` 표정 + `long/full` 수염은 기존 `face()` 분기에서 정상 렌더됨(`features.go:168-187`). 수염이 흰 로브와 뭉개질 경우 로브를 웜 아이보리, 수염을 쿨 실버로 분리(§3.3 팔레트).
- `AvatarSpec.Appearance()` (`internal/data/appearance.go:4-53`)는 `HairStyle`/`Headgear`가 명시되면 그대로 사용하므로 `Head`/`Face` 레거시 필드 없이도 동작. 단, `npcs.yaml`에 넣어 `qa_test.go:333`의 "NPC는 `Outfit/Head/Face` 비어 있지 않음" 검사를 타게 되면 `head`/`face` 호환 필드도 함께 채우거나 해당 테스트를 새 규칙으로 갱신해야 한다.

### 3.3 흰색 한 벌옷 — `bishop_robe` [제안]

- **컨셉**: 발목까지 내려오는 **한 벌(one-piece) 흰 장백의(alb/cassock)**. 코프·망토·오버코트 없음. 허리에는 금실 띠(cingulum) 1줄, 소매 끝과 옷단에 금색 띠 장식, 가슴 중앙에 작은 금십자(선택).
- **팔레트(제안)**:
  - 하이라이트 `#FFFDF7` (웜 화이트)
  - 기본 `#F1ECE0` (아이보리)
  - 중간 음영 `#D9D2C2`
  - 깊은 주름 `#B3AA96`
  - 금 장식 `#E7C466`, 금 음영 `#B4882F`
  - 외곽선은 기존 `outline`(`#311F27`, `atelier.go:119`) 또는 로브 전용 저채도 `#5A5148` 중 택1(기존 캐릭터와 톤 통일을 위해 `outline` 권장).
- **형태(정면/측면/후면)**:
  - 정면: 목선에서 발목까지 이어지는 A자 실루엣, 소매는 손목까지, 허리 띠, 옷단에 금테 두름. 발끝엔 어두운 가죽/흰 단화가 살짝 보임.
  - 측면: 앞뒤로 완만한 주름 2~3줄, 걸을 때 밑단이 다리와 함께 1~2px 흔들림(선택).
  - 후면: 등 중앙 세로 주름 + 금테 옷단, 후두부 아래로 미트라의 늘어진 끈(infulae)이 보임.
- **렌더링 경로(이 워크트리 실제 구조)**:
  - 활성 경로는 `PaperDollComposer.ComposePose`가 `p.atelier != nil`일 때 `atelier.compose`로 가는 경로다(`paperdoll.go:142-145`). 즉 **`internal/gfx/atelier.go`의 `paint()`**가 실질 렌더러.
  - `atelier.paint`의 기존 로브 처리(`mage_robe`, `scholar_robe`는 `h += 3`, `atelier.go:384-386`)로는 발목 길이 로브가 안 된다. `knight_plate`가 `silverFront/Side/Back` 전용 파츠를 쓰는 특례(`atelier.go:388-395`)를 본떠 **`bishop_robe`도 전용 파츠**로 넣는 것을 권장:
    - `assets/sprites/atelier/bishopFront.png`, `bishopSide.png`, `bishopBack.png` (기존 `silverFront/Side/Back`이 249×101, 37×21(스탬프용), 229×162 크기인 점 참고 — 파츠는 `portrait.layer`가 요청한 w×h로 리샘플링됨).
    - `paint()`에서 `if s.Outfit == "bishop_robe" { name = "bishopFront" / side → "bishopSide" / rear → "bishopBack"; h = b.waist - b.neck + 14 }` (값은 구현 시 튜닝). `legs()`는 `bishop_robe`일 때 발끝만 보이도록 `kit3`(로브 신발) 재사용 또는 밑단에 가리게 처리.
    - `costumeIndex`(`atelier.go:291`)는 0..15 16슬롯이 이미 모두 쓰이고 `loadAtelier`가 `coats0..15`·`hats0..15`를 검증하므로(`atelier.go:55-64`) 새 인덱스 추가보다 **전용 파츠**가 충돌이 적다.
  - 폴백 경로(atelier 로드 실패 시 `PaperDollComposer` 모듈러 PNG 경로): `assets/sprites/paperdoll/outfit/bishop_robe.png`, `bishop_robe_down.png`, `bishop_robe_up.png` (128×160) 추가 + `LookupOutfitWearable("bishop_robe")` → `WearModeRobe, HideUnderwear: true` (`wearable.go:86-94`). 좌향은 기존처럼 `DirRight` 미러링.
  - **플레이어 장비로는 노출하지 않음(권장)**: `items.yaml` 장비 목록·`styling.go` 생성 선택지에 넣지 않는다(성직 예복은 NPC 전용). 노출 시 `styling.values [12]int`/행 인덱스 하드코딩(`styling.go:31-52`)을 함께 손봐야 하므로 P3 이후 별건.

### 3.4 흰색 주교모 — `bishop_mitre` [제안]

- **컨셉**: 앞뒤 두 장이 위로 솟은 **두 봉우리(two-peaked) 흰 미트라**. 정면 중앙에 V자 홈(cleft), 이마 둘레에 금색 띠, 정면 중앙에 작은 금십자, 뒤쪽에는 금테 두른 흰 끈(lappets/infulae) 두 줄이 어깨 위로 늘어짐.
- **팔레트**: 로브와 동일 화이트/아이보리 + 금띠 `#E7C466`/`#B4882F`, 띠 사이 음영 `#C9C2B2`.
- **크기**: 기존 모자(마법사 모자 높이 21 레이아웃 px, `features.go:250-253`)보다 높게 **약 24~26 레이아웃 px**(×2 = 48~52 실픽셀), 폭은 `w+10` 내외. 눈/눈썹을 절대 가리지 않음.
- **렌더링 경로**:
  - atelier: `assets/sprites/atelier/mitreFront.png`, `mitreSide.png`, `mitreBack.png` 추가(기존 `visorFront/Side/Back` 패턴, `features.go:46-59` 참고). `features.go`의 `face()`에 `if gear == "bishop_mitre"` 특례 추가:
    - 얼굴/수염/안경은 기존 로직 그대로 그린 뒤, 맨 끝(모자 스탬프 위치)에서 `bottom := eye - 7` 기준으로 `mitreFront`(정면)·`mitreSide`(측면)·`mitreBack`(후면, `backIndex=4`에 해당하는 후면 파츠) 스탬프.
    - **머리카락 클리핑**: 현재 코드는 `gear != "none" && y < 7`만 잘라냄(`features.go:235-237`). 미트라는 모자보다 높으므로 `bishop_mitre`일 때 `y < 11` 정도로 클리핑을 강화하거나 헤드기어별 `clipHairY` 표를 도입해 옆머리만 남긴다.
  - `wearable.go:71-83` `LookupHeadWearable`: `"bishop_mitre"` → `WearableDef{ID: id, Mode: WearModeCap, ClipHairAbove: CanonicalSockets.BrowLineY}` 추가(=32).
  - 폴백 PNG: `assets/sprites/paperdoll/head/bishop_mitre.png`, `bishop_mitre_up.png` (128×160). 기존 QA 제약을 반드시 지킬 것:
    - `qa_test.go:17-39` — `paperdoll/head/*.png` 전부 128×160.
    - `qa_test.go:63-81` `TestHatsNeverCoverEyes` — `WearModeCap` 헤드기어는 `ClipHairAbove == 32`이고 `y >= 33 - OffsetY` 구간이 완전 투명해야 함(미트라 봉우리는 y<32 안에서 위로 솟는 형태로 그림).
    - `qa_test.go:42-62` `TestBackViewHeadgearDomeCentered` — `_up` 파츠 실루엣 중심이 x=64 ±2.
  - `data/appearance.go`의 레거시 매핑 목록(`Head`→`Headgear`: iron_helm, ranger_hood, tricorn_hat, wizard_hat, straw_hat, scholar_cap)에는 **추가하지 않아도 됨**(NPC는 새 필드 `headgear`로 직접 지정). 추가 시 `Head` 레거시 호환만 갱신.
  - 생성 UI(`styling.go:27` `appearanceChoices` "머리 장비")에는 P1에서 노출하지 않음(플레이어 예복 아님). 노출한다면 `customHeads`/라벨 배열과 `[12]int` 확장 필요.

### 3.5 자세·배치·레이어·초상화 — [제안]

- **배치**: `B` 타일 `(14,4)` = 강단 2행 중 뒤쪽 중앙. 강대 `T`는 `(14,5)` 바로 앞. `DirDown`(신랑/플레이어 쪽) 고정, 좌우 반전 없음.
- **모션**: `IdleClip` 기반 정지 자세(호흡 1px, 주기적 눈 깜빡임, `motion.go:84-108`). `HumanoidMotion`을 전용 인스턴스로 두거나 `NewHumanoidMotion(1.3)` + `SetFacing(DirDown)` 후 `Pose(tick)` 사용. 마을 NPC처럼 `pose.Facing = DirRight`로 덮어쓰지 말 것(`app.go:1176-1177`).
- **그리기**: `PaperDollRenderer{Composer: a.paperdoll, Spec: bishopSpec}.Render(pose)` → `targetH 72`, `footX = (14*32+16 - camX*ratio)`, `groundY = (4*32+30-12 - camY*ratio)`(=146) 로 `drawList`에 추가. `drawExplore`의 `if useHDTiles && interior { break }` 블록(`app.go:1144-1149`)과 별개로 성당 전용 액터 추가.
- **초상화**: `npc_bishop.png`(128×128). 제작 방법 제안: atelier의 상세 렌더 `renderDetail`(스케일 5 → 320×400, `atelier.go:522-530`)로 같은 프리셋을 렌더한 뒤 상반신 크롭/다운스케일하거나, `npc_priest` 화풍에 맞춘 2D 도트 초상화를 새로 그림. P1에서는 `npc_bishop`이 없으면 `npc_priest`로 자동 폴백.
- **대사/상호작용**: 전용 `ScreenDialogue` 분기 대신 기존 `ScreenChapel` 메뉴(기도/봉헌 치유)를 유지하는 것을 권장(기능 회귀 없음, `ChapelPray`/`ChapelHeal`/`ChapelHealCost` 그대로). 인사말과 라벨만 주교로 교체. P2에서 첫 방문 시 주교 대사 2~3줄(`ScreenDialogue` 재사용 + `chapel_bishop` NPCDef 프리셋)을 보여주는 선택 옵션을 둘 수 있다(조정 가능).

---

## 4. 에셋/기술 갭 · 구현 항목

### 4.1 현재 존재 vs 부재 요약 — [현재 코드에 존재]

| 항목 | 현재 상태 | 근거 |
|---|---|---|
| 성당 맵 | 22×11, `# < K p L f C @` 마커 | `tilemap.go:19-31` |
| 성당 프롭 PNG | `chapel_altar.png`(128×128), `chapel_pew.png`(128×75), `chapel_candelabra.png`(51×112), `chapel_font.png`(64×96) | `assets/sprites/props/`, `assets.go:128` |
| 강단/계단/강대 프롭 | **없음** (`chapel_pulpit`, 계단/단상 에셋 없음) | — |
| 성당 NPC 액터 | **없음** (프롭만 Y-sort, interior에서 `npc` 엔티티 스킵) | `app.go:1144-1149` |
| 주교 프리셋/대사 | **없음** (`npc_priest` 초상화 + "신부" 하드코딩만) | `app.go:1779-1809`, `ko.yaml:84` |
| 아웃핏 목록 | `knight_plate, archer_tunic, merchant_coat, mage_robe, miller_tunic, smith_apron, captain_coat, scholar_robe` + atelier `coats0..15` PNG 16장 | `atelier.go:291`, `paperdoll/outfit/*.png` |
| 흰 로브 아웃핏 | **없음** (`mage_robe`/`scholar_robe`는 색·길이 모두 다름, `bishop_robe` 없음) | `atelier.go:361-416` |
| 헤드기어 목록 | `wizard_hat, straw_hat, tricorn_hat, scholar_cap, iron_helm, ranger_hood` + `hats0..15.png` | `features.go:46-79, 247-266`, `wearable.go:71-83`, `paperdoll/head/*.png` |
| 흰 주교모(미트라) | **없음** (미트라/티아라/베일 계열 파츠·PNG·등록 전무) | 동일 |
| 헤드기어 PNG 제약 QA | 128×160, Cap은 `ClipHairAbove==32` + y≥33 투명, `_up` 돔 중심 x=64 | `qa_test.go:17-81` |
| NPC 바디 엔진(`CharacterSpec`/`NpcSpec`/`RenderAvatarCPU`/`hair_beard_generator.go`) | **이 워크트리에 없음**. 활성 렌더러는 `atelier` + `data.AvatarSpec` | `paperdoll.go:142-145`, `atelier.go` |
| 성당 테스트 | `game/interior_test.go:122-167`, `gfx/interior_test.go:57-78, 170-207, 244-268` | 동일 |
| 프루프 | `proof/interiors_chapel.png`, `interiors.png`, `interiors_tavern.png` 등 (`proofgen` 4번 섹션) | `cmd/proofgen/main.go:350-409` |

### 4.2 파일별 구현 항목 (P0~P3 공통 목록)

**A. 맵/게임 로직 (`internal/game`)**
1. `tilemap.go:19-31` `chapelInteriorRows` → 29×19 제안 맵(§2.2).
2. `tilemap.go:77` `LoadCurrentMap` base 추론 스킵 목록에 새 걸음 마커(`S` 등) 필요 시 추가(현재도 기본 `.`로 무해하지만 명시 권장).
3. `isSolidTileInZone(ch, zone)` 신설(§2.2): `B`,`T`는 `ZoneChapel`에서만 고체. `Move()` 충돌 검사(`tilemap.go:180`)에 적용.
4. `Move()` 성당 분기(`tilemap.go:224-234`): 기존 `K`/`<` 유지.
5. `NearbyFacility()` 성당 분기(`tilemap.go:331-335`): `K, <` + `B, T` 추가.
6. `Interact()` (`tilemap.go:347-375`): `B`(성당→`ScreenChapel`, 마을→`ScreenBoard`), `T`(성당→`ScreenChapel`) 분기.
7. `world.go:58-63` `EnterChapel` 로그는 유지 가능(문구 선택), `world.go:82` "사제"→"주교".
8. 주교 프리셋: `internal/data`에 `BishopAvatarSpec()`(또는 `npcs.yaml` + `scene: chapel` 확장) 추가. `NPCByCity` 맵(1도시 1NPC)을 건드리지 말 것.

**B. 성당 내부 렌더 (`internal/gfx/interior.go`)**
1. `drawChapelTile` (`900-915`): `#` 벽 페이스 인접 판정으로 교체, `D`(단상), `S`(계단) 베이크 렌더 추가. `K`/`T`/`B` 타일은 바닥(러너/석재)으로 그림.
2. `isChapelWindow(tx)` (`918`) 제거 → 후진 로즈/란셋 좌표(중심 464px 기준) 또는 맵 유도.
3. `drawChapelNorthWall` (`923-982`): 하드코딩 `tx%3`, `switch tx {7,14}`, `{1,20}` 제거/파라미터화. 후진 벽용 `drawChapelApseWall`(또는 동일 함수의 좌표 인자화) 추가: 로즈 창(3타일) + 사면 란셋 + 버팀벽/배너/니치 재배치.
4. `drawChapelSideWall` (`1097-1114`): 촛대 행 하드코딩 `ty==3||7` → 새 행(`6, 11, 16` 등) 또는 맵 기반.
5. `drawChapelRunnerArea` (`1200-1263`): 세로 길이 가변에 맞춰 로젠지 개수/위치 비례 배치(고정 5개 좌표 제거).
6. `drawChapelExit` (`1274-1356`): 현 로직이 3칸 run 중심(x=14)에서 아치를 그리므로 그대로 동작. 확인 테스트만 추가.
7. `InteriorProps` 성당 분기(`174-199`): `K` 제단 run 제거, `case 'T'` → `chapel_pulpit` (`FootX=464, FootY=190, TargetH≈84, AnchorX=0.5`), 기존 `p/L/f` 유지.
8. `interiorSceneLighting` (`1404-1445`): 창/빔/풀/글로우를 후진·강단 기준으로 재작성. `chapel_pulpit` 촛불 글로우 추가, 측벽 촛대 행 갱신. `applyChapelFloorPools` (`1541-1556`)의 고정 `y=82/84` 제거, 강단 중심 `y≈150` + 계단/신랑 풀.
9. `interiorPropShadowFootprint` (`1588-1613`): `chapel_pulpit` 발자국(예: `rx=26, ry=8, cyOff=-2, strength=0.40`) 추가.
10. `RenderHDInteriorRGBA`/`RenderHDInteriorFurnishedRGBA`: 구조 변경 없음(베이크 단상/계단이 자동 포함). 결정성 유지.

**C. 주교 액터 드로우 (`internal/gfx/app.go`)**
1. `drawExplore`: `useHDTiles && interior` 분기에서 성당일 때 주교 drawEnt를 `interiorProps` 뒤에 추가(공유 `drawList` → `groundY` 정렬). `npcMotion` 재사용 대신 전용 idle 위상 또는 `MotionPose{Facing: DirDown, Frame:"idle"}` + `IdleClip` 호흡.
2. `app.go:1492-1497` 프롬프트: 성당 `K/B/T` → `prompt.near_bishop`(신규). 마을 `B`는 기존 게시판 프롬프트 유지.
3. `drawChapel` (`1779-1809`): `Portraits["npc_bishop"]` 우선, 없으면 `npc_priest`; 라벨/모토를 i18n 키(`chapel.bishop_name`, `chapel.bishop_motto`)로 이동; 메뉴 문구의 "제단"→"강단" 정리(선택).
4. `app.go:1417-1432` 마을 NPC 말풍선은 `ZoneTown` 한정이므로 성당에서는 필요 시 별도 "[E]" 표시를 `K`/`B`/`T` 근접 시 그리도록 확장(선택, P2).

**D. 캐릭터 파츠/등록 (`internal/gfx`)**
0. **레지스트리 명칭 주의**: 이 워크트리에는 `AllOutfits` 같은 단일 목록 심볼이 없다. 아웃핏/헤드기어 등록 지점은 `atelier.go:291` `costumeIndex`(아웃핏 → `coatsN` 인덱스), `paperdoll.go:392-442` `DefaultClassAvatar`(직업 기본값), `wearable.go:71-95` `LookupHeadWearable`/`LookupOutfitWearable`, `styling.go:15-28` `appearanceChoices`(플레이어 생성 UI), `data/items.yaml:290-342`(장비 `avatar_part`), `data/appearance.go:44-51`(레거시 `Head`→`Headgear` 매핑), `assets/sprites/paperdoll/{outfit,head}/*.png`, `assets/sprites/atelier/*.png`이다. `AllOutfits`/`CharacterSpec`/`NpcSpec`/`RenderAvatarCPU`/`composePaperDollCPU`/`hair_beard_generator.go`/`hair_beard_art.go`는 병렬 NPC 바디 엔진·모발 브랜치에서 도입되는 이름이며 이 워크트리에는 없다.
1. 아웃핏 `bishop_robe`: `atelier.go` `paint()` 특례 + 전용 파츠 PNG(권장) 또는 `costumeIndex`/`coats` 확장. `paperdoll/outfit/bishop_robe{,_down,_up}.png` 폴백. `wearable.go` `LookupOutfitWearable`.
2. 헤드기어 `bishop_mitre`: `features.go` `face()` 특례 + 헤어 클리핑 강화 + `mitreFront/Side/Back.png`. `wearable.go` `LookupHeadWearable`(`WearModeCap`, `ClipHairAbove: 32`). `paperdoll/head/bishop_mitre{,_up}.png` 폴백(128×160, y≥33 투명, `_up` 중심 x=64).
3. `DefaultClassAvatar`/`fallbackHDSprite`(`paperdoll.go:308-345`)는 NPC 전용이므로 변경 불필요(폴백 시 `bishop_robe`가 기본 `archer` 스프라이트로 가는 것은 atelier 정상 로드 전제. 필요 시 `scholar_robe`/`mage` 매핑에 `bishop_robe` 추가).
4. `assets.go` 목록 갱신: 프롭 `chapel_pulpit`(`assets.go:128`), 포트레이트 `npc_bishop`(`134-141`).
5. `qa_test.go` 목록 갱신: `289` 프롭 검증, `294` 포트레이트 검증. atelier 테스트(`atelier_test.go`)에 주교 프리셋 4방향/idle/portrait 스냅샷 추가.

**E. 레거시 UI 폴백 (`internal/ui/mapview.go`)**
1. `renderChapelWalkableScene` (`410-548`): `D`, `S`, `T`, `B` 케이스 추가(픽셀 폴백: 단상/계단 사각형, 강대 픽셀 블록, 주교 1~2색 도트). 하드코딩 창 `tx==4||11||18`(`449`)과 제단 `tx==11`(`499-507`)을 새 좌표/마커 기반으로 수정. `C` 테두리 `tx==9/13` (`474-479`)도 새 러너 경계(x=13..15)에 맞춤.
2. `hdLoaded["prop:chapel_pulpit"]` 자동 처리(기존 `emitChapelProp` 패턴).

**F. i18n (`internal/i18n/locales/ko.yaml`, `en.yaml`)**
- `chapel.greeting`: 신부→주교.
- 신규: `chapel.bishop_name`, `chapel.bishop_motto`, `prompt.near_bishop`(또는 `prompt.near_altar` 갱신).
- `prompt.chapel_walk`: "북쪽 제단"→"북쪽 강단/주교" 문구 정리.
- `chapel.pray` 설명 "제단 앞에서"→"강단 앞에서"(선택).

**G. 프루프 (`cmd/proofgen/main.go`)**
- `interiorMap(game.ChapelInteriorRows())` 자동으로 새 크기 반영(928×608).
- `renderProofInterior` 플레이어 좌표(`397, 406-407`)를 새 맵에 맞게 갱신: 예) 강단 앞 `player(14,7)`(K 타일), 좌석 뒤/앞 레이어링 `player(10,10)` vs `player(10,12)` 등.
- 주교 합성: `renderProofInterior`는 `InteriorProps` PNG만 합성하므로 **주교 액터를 프루프에 넣는 선택 인자**를 추가하거나 별도 `composite_bishop_chapel.png`를 생성.
- 신규 프루프 제안: `proof/chapel_redesign_before_after.png`(기존 `interiors_chapel.png` vs 신규), `proof/chapel_bishop_sheet.png`(주교 4방향 × idle/walk + 초상화).
- 기존 `before_interiors_chapel.png` 비교 로직(`354-368, 382-390`)은 그대로 활용 가능.

### 4.3 신규 에셋 규격 요약

| 에셋 | 경로 | 규격/앵커 | 비고 |
|---|---|---|---|
| 강대 | `internal/gfx/assets/sprites/props/chapel_pulpit.png` | 원본 자유(예 96×144, alpha), `TargetH=84`, `AnchorX=0.5`, `FootY=5*32+30` | Y-sort 프롭, 촛불/성서 디테일 |
| 주교 로브 | `internal/gfx/assets/sprites/atelier/bishopFront.png`, `bishopSide.png`, `bishopBack.png` | `silver*` 파츠 크기 관례(스탬프 시 리샘플) | atelier 활성 경로 |
| 주교 미트라 | `internal/gfx/assets/sprites/atelier/mitreFront.png`, `mitreSide.png`, `mitreBack.png` | 위와 동일 | `features.go` 특례 |
| 폴백 로브(선택) | `paperdoll/outfit/bishop_robe{,_down,_up}.png` | 128×160 | paperdoll/WearableEngine 경로 |
| 폴백 미트라(선택) | `paperdoll/head/bishop_mitre{,_up}.png` | 128×160, y≥33 투명, `_up` 중심 x=64 | QA 테스트 제약 준수 |
| 주교 초상화 | `assets/sprites/portraits/npc_bishop.png` | 128×128 | 없으면 `npc_priest` 폴백 |

- 신규 아웃핏/헤드기어 ID는 **NPC 전용**으로 두고 `items.yaml`/상점/생성 UI에는 넣지 않는다(권장).

### 4.4 테스트/검증 목록

- `go test ./internal/game ./internal/gfx ./internal/ui ./internal/data`, `go vet ./...`, `go build ./...`.
- `internal/game/interior_test.go` 갱신: 성당 크기 **29×19**, 마커 수(§2.2), 고체/걸음 구분(`B`,`T`,`D`,`p`,`L` 고체; `K`,`S`,`f`,`C`,`<`,`.` 걸음), 전 걸음 타일 도달성(`isSolidTileInZone` 사용), `K` 밟기 → `ScreenChapel` + 접근 타일 유지(좌표 (14,8)→(14,7)), `E` 근접(`B`/`T`/`K`) → `ScreenChapel`, `<`(14,18) → 마을 복귀, 마을 `B`/`T` 의미 불변(게시판/선술집) 회귀 테스트.
- `internal/gfx/interior_test.go` 갱신: 새 크기(928×608) 렌더, 후진 벽/로즈 픽셀 프로브, 단상/계단 픽셀 프로브, `InteriorProps` 수(`chapel_pew=18, chapel_candelabra=4, chapel_font=2, chapel_pulpit=1`, `chapel_altar=0`), Y-정렬 불변식(주교 146 < 강대 190 < 계단 플레이어 222), 결정성, 알파 255(투명 구멍 없음).
- 주교 렌더 테스트: `BishopAvatarSpec()` 4방향 × idle에서 128×160, 비어 있지 않음, 실루엣 대비(흰 로브+금띠) 샘플링, 미트라 상단이 머리 윗선보다 높음, 눈/수염 미가림.
- `qa_test.go`: 신규 헤드/아웃핏 PNG 규격, `TestHatsNeverCoverEyes`/`TestBackViewHeadgearDomeCentered` 통과, 프롭/포트레이트 목록.
- 프루프: `go run ./cmd/proofgen proof_chapel` 후 `interiors_chapel.png`, `composite_player_chapel.png`, `layering_chapel.png`, `chapel_bishop_sheet.png` 육안 검토(강단/주교/그림자/조명), `proofchk` 성격의 픽셀 회귀.

---

## 5. 단계별 로드맵

| 단계 | 내용 | 공수 | 의존성 | 주요 산출물 | 완료 기준 |
|---|---|---|---|---|---|
| **P0** | 맵 확장 + 강단/계단/강대/좌석 재배치 (NPC 없음) | **M** | 없음 | `tilemap.go` 29×19, `isSolidTileInZone`, `D/S/T` 렌더·프롭, 후진 벽/로즈 창, 조명 재배치, `mapview` 폴백, 테스트/프루프 갱신 | `K`→`ScreenChapel`, `<`→마을, 도달성/결정성/픽셀 테스트 통과, `composite_player_chapel.png`에서 강단·계단·강대가 자연스럽고 플레이어 Y-정렬 정상 |
| **P1** | 주교 프리셋 + `bishop_robe` + `bishop_mitre` + 강단 위 액터 | **M~L** | P0 | atelier/폴백 파츠, `features.go`·`wearable.go` 등록, `BishopAvatarSpec()`, `drawExplore` 주교 액터, `npc_bishop` 초상화(또는 폴백), i18n "주교" | 주교가 `(14,4)` 강단 위 `DirDown` idle로 표시, 강대 뒤 상반신 노출, 흰 로브+금띠·흰 미트라가 72px에서 명확, 4방향/QA 테스트 통과 |
| **P2** | 상호작용/대사 + 성당 연출(빛줄기·촛불·배너) | **S~M** | P1 | `NearbyFacility`/`Interact` `B`/`T`, `prompt.near_bishop`, `chapel` 인사말/라벨 i18n, `[E]` 표시(선택), 로즈 빔/바닥 풀/촛대 글로우 튜닝, (선택) 첫 방문 주교 대사 | `E`/`K` 어느 경로로도 `ScreenChapel` 진입, 프롬프트·초상화·라벨 모두 주교로 통일, 조명이 강단에 집중 |
| **P3** | 폴리시·변형 | **S~M** | P2 | (선택) 주교지팡이(crozier)/흰 코프 변형, 도시별 성당 변형(대성당 로즈 창 확대, 배너 문장), 플레이어 예복 노출 여부 결정, 서비스 연출(촛불 애니메이션, 향 연기) | 오너 미관 승인, 성능/프레임 영향 없음, 프루프 세트 완비 |

- **P0 리스크**: 하드코딩 좌표가 `interior.go`·`ui/mapview.go`·`proofgen`·테스트에 넓게 퍼져 있어(§4.2) 단순 맵 교체만으로 다수 테스트가 깨진다 → P0에서 렌더 상수를 "중심 x / 맵 파생"으로 정리하며 테스트를 함께 갱신.
- **P1 리스크**: atelier 파츠 슬롯(16개) 포화, 흰 로브/수염 대비 부족, 미트라 QA 제약(y<33 등). → 전용 파츠(`bishop*`/`mitre*`) 사용, `silver` 수염+웜 아이보리 로브+골드 트림으로 분리, 128×160 규격 준수.
- **P2 리스크**: `T`/`B` 마을 마커와의 의미 충돌(`isSolidTile` 전역 확장 금지), `NearbyFacility` 스캔 순서로 프롬프트가 K/B 사이에서 바뀔 수 있음 → 동일 문구/동일 결과로 통일.

---

## 6. 머지/충돌 리스크

현재 워크트리 기준 베이스는 `silverogic/tavern-counter` 계열(`89b78ea`)이며, 병렬 브랜치들이 같은 파일을 건드릴 수 있다.

| 브랜치/라인 | 겹치는 영역 | 충돌 지점 | 대응 |
|---|---|---|---|
| `tavern-counter` / 선술집 내부 라인 | `interior.go`(공용 헬퍼, `InteriorProps`, `RenderHDInteriorRGBA`, `interiorSceneLighting`, `interiorPropShadowFootprint`), `app.go` `drawExplore`, `interior_test.go`, `proofgen` | 같은 함수 안 다른 분기라도 헝크가 인접하면 충돌. 공용 심볼(`isChapelWindow` 제거, `isSolidTileInZone` 추가) | 성당 전용 함수/케이스로 최대한 격리, 공용 헬퍼 변경은 최소 diff. `interior_test.go`는 성당/선술집 테스트가 같은 파일 → 후속 병합 시 테스트 블록 분리 정렬 |
| `interior-improve` | `interior.go` 전반(벽/바닥/조명/프롭), `interior_test.go`, `cmd/proofgen`, `proof/*` | 성당 창/벽/바닥 렌더·조명·프롭 좌표·프루프 파일이 직접 충돌 | 성당 개편을 후행 적용하거나, `interior-improve` 병합 후 좌표/하드코딩 제거 리팩터를 리베이스. 프루프 PNG는 재생성 |
| `hat-worn-fix` / `hair-beard-v2` / `eye-round` (모발·수염·모자 착용) | `features.go`(`face()`, 모자 스탬프/클리핑), `wearable.go`, `atelier.go`(파츠), `paperdoll.go`, `paperdoll/head/*`, `qa_test.go`(모자/눈 테스트) | 미트라 헤드기어 분기·클리핑(`clipHairY`)·`LookupHeadWearable` 등록이 이들 브랜치의 헤드기어/헤어 테이블 리팩터와 직접 충돌. 수염 `long`/`silver` 표현도 변경 가능 | 이들 브랜치 병합 후 **헤드기어 테이블/클리핑 규칙에 미트라를 재등록**(기능은 동일), QA 제약(128×160/y≥33/돔 중심)을 그대로 따름 |
| `npc-plan` (`docs/NPC_BODY_ENGINE_PLAN.md`, NPC 바디 엔진) | 신규 `NpcSpec`/`CharacterSpec`, `data/loader.go`, `npcs.yaml`, `paperdoll`/CPU 렌더러, `styling.go` | 이 워크트리에는 아직 해당 문서/코드 없음. 주교 프리셋 위치(`AvatarSpec` vs `NpcSpec`), `npcs.yaml` 스키마, CPU 렌더러의 아웃핏/헤드기어 등록 방식이 갈릴 수 있음 | P1에서 주교 프리셋을 **`data.AvatarSpec` 호환 필드**로 먼저 두고, NPC 엔진 병합 시 `NpcSpec` 프리셋 항목으로 1:1 매핑. 성당 전용 `scene`/`location` 필드는 그 브랜치 스키마를 따름. `docs/NPC_BODY_ENGINE_PLAN.md`와 본 문서 §3이 같은 ID(`bishop_robe`, `bishop_mitre`, `chapel_bishop`)를 쓰도록 맞춤 |
| `building-p1` / `sprat` (벽·문·건물 메타) | `wall_door.go`, 공용 벽 팔레트/`colWall*`(interior.go가 참조), `interior_test.go` 픽셀 프로브 | 벽 팔레트/석재 텍스처가 바뀌면 성당 픽셀 테스트의 명도/색 프로브가 흔들릴 수 있음 | 픽셀 프로브는 특정 RGB 절대값보다 상대 비교(밝기 차/색상 우세) 위주로 유지 |
| `feat/character-redesign-v2.5-pixel` / `knight-*` 등 캐릭터 라인 | `atelier.go` `paint()`/파츠, `paperdoll.go`, `features.go` | `paint()` 아웃핏 분기(전용 파츠 특례) 주변 충돌 가능 | `bishop_robe` 특례를 기존 `silver*`/`elderCoat` 분기 옆에 최소 단위로 추가 |

---

## 7. 조정 가능(오너 확인) 항목 — 블로커 아님

1. 주교 호칭: 직함만 "주교"(기본 제안) vs 고유명 "주교 세베리누스".
2. 주교 수염/머리: `long + silver`(기본 제안) vs `full`, `mustache`, 깔끔한 면도; `short_cut` vs `parted`/`bald`.
3. 체형: `tall`(기본 제안) vs `balanced`.
4. 대사 방식: 기존 `ScreenChapel` 메뉴 + 주교 인사말(기본 제안) vs 첫 방문 전용 대사 2~3줄 추가.
5. 기존 `chapel_altar.png`: 기본 배치에서 제거(기본 제안) vs 후진 배경 장식으로 유지.
6. 플레이어 예복 착용 가능 여부: NPC 전용(기본 제안) vs P3에서 상점/생성 UI 노출.
