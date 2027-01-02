# 선술집 의자 앉기 모션 · 의자 에셋 분리 기획서

- 기준 브랜치/커밋: `silverogic/sit-plan` @ `89b78ea` (sprat `5906d04` + interior v2 `387919b` + proof `89b78ea`)
- 문서 성격: **기획/설계 문서** (프로덕션 코드 변경 없음)
- 표기 규칙: **[현존]** = 위 커밋에 실제로 존재하는 코드/에셋·수치, **[제안]** = 이 문서에서 새로 제안하는 설계
- 대상 요청: "의자에 앉는 모션 기획해주세요 선술집 의자에 앉는 걸로 아마 의자 에셋 별도로 그려야될 것 같고"

---

## 0. 한눈에 보는 요약

1. **[현존] `MotionSit`은 이 브랜치에 없다.** `MotionState`는 `MotionIdle/Walk/Attack/Talk/Hurt` 5종뿐이며(`internal/gfx/motion.go:13-19`), `cmd/basemotionproof`·`proof/base02-motions/sit`·`body_pose.go`·`FittingOffsetsFor`·`RenderAvatarCPU`도 없다. 앉기 모션은 "재사용"이 아니라 **신규 추가**다.
2. **[현존] 선술집 의자는 에셋이 아니라 `tavern_table.png`(112×67) 안에 픽셀로 박혀 있다.** 사각 탁자 + 등받이 없는 원형 스툴 6개(북 2·남 2·좌 1·우 1)가 한 장에 들어 있고, `t` 타일 1개당 `InteriorProp{ID:"tavern_table", TargetH:64}` 1개로만 배치된다(`interior.go:163-164`). 개별 의자를 선택·점유·정렬할 수 없다.
3. **[현존] 캐릭터는 `PaperDollComposer → atelier.compose`의 절차적 픽셀 렌더러가 그린다**(`paperdoll.go:142-145`, `atelier.go:293-454`). 64×80 아틀리에 캔버스(0.9 HD px/unit)에서 다리 길이가 매우 짧은 2.7등신 치비 리그라서, **기존 베이크된 스툴 좌면 높이(≈23 HD px)가 서 있는 엉덩이 높이(≈10 HD px)보다 높다.** 의자 에셋을 새로 그릴 때 좌면 높이를 낮춰야 앉은 자세가 성립한다(§3.2).
4. **[제안] 새 `tavern_chair` 에셋 세트**: 등받이 있는 오크 의자(+진홍 쿠션), 3방향(`down/up/side`, 좌향은 `Flip`) × 2레이어(`back`/`front`) = PNG 6장. 소스 56×56, `TargetH≈32`(좌면 10~11 px), 팔레트는 `interior.go:18-42`의 `colIntWood*/colIntCrimson/colIntGold` 재사용.
5. **[제안] `tavern_table.png`은 스툴을 제거한 테이블 단독으로 재출력**(캔버스 112×67 유지, `TargetH` 64→≈56, 폭 107→≈68 px). ASCII 맵에는 의자 타일 `'h'`를 추가한다(`'c'`는 마을 `crates`, `'s'`는 몬스터 슬라임 심볼이라 사용 불가).
6. **[제안] 좌석 데이터 단일 진실 원천**: `internal/game/seat.go`의 `Seat` + `SeatsForMap(tm, zone)`(마커 `'h'`와 인접 `t`/`K`로 방향 유도). `gfx.InteriorProps`와 `Engine`(상호작용/점유)이 같은 함수를 읽는다(`gfx → game` 단방향 임포트 유지). 방향·좌표 하드코딩이 없어 `tavern-expand`(방 확장)에 자동 적응한다.
7. **[제안] 레이어링**: `InteriorProp`에 `Layer`(back=-1/front=+1)를 추가하고 `drawExplore` 정렬을 `(groundY, layer)`로 확장. 앉은 플레이어의 draw 기준점은 의자 `FootY`와 동일 → `의자 back → 플레이어 → 의자 front` 순서가 자동 성립(등받이는 몸 뒤, 좌판·앞다리는 무릎 앞).
8. **[제안] 모션**: `MotionSit`(지속 상태: 6틱 앉기 전환 → 120틱 호흡/눈깜빡임 루프) + `MotionStand`(6틱 일어서기, 기존 타이머 상태 로직 재사용) 추가. `HumanoidMotion.Update`가 `MotionSit`을 자동 Idle로 리셋하지 않도록 예외 처리. 아틀리에 `paint()`에 `frame` 접두 `"sit"` 분기로 좌식 다리(허벅지-무릎-정강이)와 골반 들어올림/몸통 압축을 추가한다.
9. **[제안] 상호작용**: 기존 `E/Enter`(`app.go:540-562`) 재사용. 빈 좌석 근처에서 `E` → 앉기(방향은 좌석 방향), 앉은 상태에서 `E`/이동키 → 일어서기(그 프레임 이동은 소비). 앉은 동안 `Engine.Move`/`Interact`는 잠금. 프롬프트는 기존 하단 프롬프트(`app.go:1472-1513`) + i18n `prompt.near_seat` / `prompt.seated` 추가. 세이브 스키마 변경 없음(로드·존 전환 시 자동 일어서기).
10. **로드맵**: P0(에셋·수치 확정, S) → P1(선술집 12석 완성, M) → P2(예배당 `chapel_pew`·마을 벤치·카운터 스툴 공용화, M) → P3(저장/엔티티 NPC 착석·연출, S~M). 머지 핫스팟은 `interior.go`, `tilemap.go`, `app.go drawExplore`, `atelier.go`, `proof/*.png`.

---

## 1. 현재 상태 진단

### 1.1 브리프 전제 vs 실제 코드 (중요)

| 브리프 전제 | 이 브랜치(`89b78ea`) 실제 | 근거 |
|---|---|---|
| `MotionState`에 `MotionSit`/`Pull` 등이 이미 있음 | **없음.** `MotionIdle, MotionWalk, MotionAttack, MotionTalk, MotionHurt` 5종 | `internal/gfx/motion.go:13-19` |
| `cmd/basemotionproof`, `proof/base02-motions/sit` 존재 | **없음.** `cmd/`는 `consolord`, `proofgen` 2개. `proof/`는 인테리어/벽/문/그림자 PNG 9장뿐 | `cmd/`, `proof/` |
| `body_pose.go`, `FittingOffsetsFor`, `RenderAvatarCPU`, `composePaperDollCPU` | **없음.** 캐릭터 합성은 `PaperDollComposer.ComposePose` → `atelier.compose`(절차적), `paperdoll.go`의 모듈형 PNG 경로는 `atelier == nil`일 때만 도는 폴백 | `paperdoll.go:142-145,152-303`, `atelier.go:86-454` |
| 베이스 클래스 탐험 액션 키 `J/C/K/L/P` | **없음.** 탐험 입력은 WASD/방향키, `E/Enter`, `V`, `I`, `H`, `Tab`, `M`, `Esc` 뿐. 공격은 전투 화면 `1~4` | `app.go:464-579,692-725` |
| `mapview.go`가 `internal/gfx` | 실제로는 `internal/ui/mapview.go` (레거시 2D 경로, HD 인테리어에서는 미사용) | `internal/ui/mapview.go:254-408` |
| 마을 벤치(2인용) 존재 | **이 브랜치엔 없음** (다른 워커 작업 중) | `grep bench` = `internal/ui/buildings.go` 대장간 도구대뿐 |
| `MotionSit`이 "게임에서 안 쓰임" | **상태 자체가 없음.** 만약 enum만 추가하고 Pose 분기 없이 `Trigger(MotionSit)`를 호출하면 `Trigger`의 default 분기(`Timer=0`)로 즉시 Idle 루프와 동일하게 동작한다 | `motion.go:291-303,357-387` |

### 1.2 모션 시스템 **[현존]**

- `MotionClip`(`motion.go:44-49`): `Name/Duration/Loop/Evaluate(progress, stepIndex) RigPose`.
- `RigPose`(`motion.go:28-41`): 레이어별 `PartOffset{DX,DY,Angle}` + `RootBob/ScaleY/Blink`. 레이어 인덱스는 `atelier.poseKey`(`atelier.go:74-85`)에서 `[Head, Torso, LeftArm, RightArm, Back, Weapon, LeftLeg, RightLeg, FootShift]` 순으로 해시에 들어간다.
- `MotionPose`(`motion.go:52-62`): `Frame, FootShift, Rig, OffsetX/Y, Bob, ScaleY, Facing, FacingLeft`.
- `HumanoidMotion`(`motion.go:228-387`):
  - `Trigger`(`277-304`): dx/dy로 facing 추론. `MotionWalk`는 `Timer=dur-1`, `MotionAttack/Talk/Hurt`는 `Timer=dur`, 그 외(Idle 등)는 `Timer=0`.
  - `Update`(`267-275`): `Timer>0`이면 감소, 0이 되면 **무조건 `State=MotionIdle`**.
  - `Pose`(`327-387`): Walk만 `stride0..7` 프레임(`strideFrames`, `306`; `stridePhase`, `308`)과 `computeWalkTransform`/`footShift`(`312-326`)을 쓴다. 나머지 타이머 상태는 `Frame = clip.Name()`(Talk는 `"idle"`로 강제, `361-363`). Idle은 `tick` 기반 호흡(`IdleClip`, `84-108`: progress 0.35~0.78에서 −0.5유닛 → 아틀리에에서 정수 −1px) + 191틱 주기 눈깜빡임(`378`).
- `MonsterMotion`(`390-456`)은 별도 경량 구현(영향 없음).
- 사용처: `App.playerMotion`, `App.npcMotion`(`app.go:87-88,149-150`), `App.Update`에서 매 틱 `Update()`(`217-222`), 탐험 이동 시 `Trigger(MotionWalk,...)`(`528`), 상호작용/전환 시 `Trigger(MotionIdle,0,0)`(`230,367,521,560,569,684,1549`), 전투 시 `Trigger(MotionAttack,1,0)`(`694,704`).
- **앉기와 관련된 상태·클립·분기는 전무하다.**

### 1.3 렌더러·레이어링 **[현존]**

- 캐릭터: `App.playerRenderer()`(`app.go:163-176`) → `PaperDollRenderer.Render(pose)` → `PaperDollComposer.ComposePose`(`paperdoll.go:142`) → `atelier.compose(spec, pose)`(`atelier.go:86-88`) → `poseKey` 캐시 키로 `paint()`(`293-454`).
  - `paint()`는 스프라이트 PNG를 조립하는 방식이 아니라 **절차적 페인터**다: `builds`(`103-108`, 64×80 아틀리에 단위: `neck/shoulders/waist/hand/stance/head`) 기준으로 `legs()`(`234-289`)가 허리→발까지 선 2개 + 부츠 스탬프, `paint()`가 코트/셔츠 스탬프 + 팔 선 + 무기(`weapon()`, `456-520`) + 주먹, `face()`(`features.go:17-267`)가 머리·눈·수염·머리카락·모자 스탬프.
  - `face()`는 `chin := b.neck + 1 + k.offsets[0].Y`(`features.go:25`)와 `cx := 32 + k.offsets[0].X`를 기준으로 눈·수염·머리·모자까지 전부 파생한다 → **머리 오프셋만 주면 모자·수염·긴머리·망토가 통째로 따라온다.**
  - `rig_v2.go`는 미사용 스캐폴드(`applyRigV2`가 `return false`, `181-186`; `buildsV2`, `98-159`).
  - 모듈형 PNG 경로(`paperdoll.go:152-303`, `base_idle_down.png` 등)는 `atelier != nil`이라 현재 비활성. `assets/sprites/paperdoll/body/base_*.png`는 존재하지만 렌더에 쓰이지 않는다.
- 탐험 드로잉(`app.go:983-1514 drawExplore`):
  - 인테리어 판정: `e.Zone == ZoneTavern || ZoneChapel`(`994`). 배경은 `RenderHDInteriorRGBA`를 맵당 1회 굽고(`1027-1031`), `a.interiorProps = InteriorProps(e.Map, e.Zone)`도 **맵 포인터가 바뀔 때만** 갱신·캐시된다(점유 상태 변경 시 재계산 필요 없음 → 동적 레이어는 drawList에서 처리해야 함).
  - 플레이어: `pPose := a.playerMotion.Pose(a.tick)`(`1049`), 월드 좌표 `PlayerX*TileSize+4+OffsetX`, `PlayerY*TileSize+7+OffsetY`(`1050-1051`, `TileSize=8`), drawList에 `targetH:72, anchorX:0.5, flip:pPose.FacingLeft, groundY:innerY+(pWorldFootY-camY)*scale+2, bob:Bob*scale-footBaseline(pPose)-4`로 추가(`1113-1141`).
  - HD 인테리어에서는 `cachedEntities`(NPC/레거시 prop 엔티티)를 **아예 건너뛴다**(`1145-1149`) → 인테리어 안에는 플레이어 + `interiorProps`만 그려진다. (NPC를 의자에 앉히려면 별도 작업 필요 — §4.4)
  - 가구: `a.interiorProps`를 `footX=innerX+FootX-camX*ratio`, `groundY=innerY+FootY-camY*ratio`(ratio=`HDTilePx/8=4`)로 drawList에 추가(`1259-1282`), `interiorProp`은 접지 그림자를 스킵(굽힘 단계에서 이미 `applyInteriorPropShadows`로 처리, `interior.go:260,1615-1620`).
  - 정렬: `sort.SliceStable(drawList, groundY)`(`1284`). 동점이면 삽입 순서 유지 → 플레이어(`1113`)가 가구(`1259`)보다 먼저 → **같은 groundY면 플레이어가 가구 뒤에 그려진다.**
  - 플레이어의 HD 좌표 환산: `groundY = innerY + (PlayerY*8+7)*4 - camY*4 + 2 = PlayerY*32+30 - camY*4` → **타일 기준선 `ty*32+30`은 `InteriorProp.FootY`와 정확히 같은 값**이다(플레이어가 탄 타일의 `FootY = ty*32+30`).

### 1.4 선술집 의자 실태 **[현존]**

- 맵: `internal/game/tilemap.go:5-17 tavernInteriorRows` 22×11.
  ```
  row1: #..F....KKKKK.....R..#     (K 바: x=8..12)
  row4: #......CCCCCCC.......#     (C 러그: x=7..13, y=4..7)
  row5: #..t...CC.t.CC...t...#     (t 탁자: (3,5), (10,5), (17,5); (9,5)와 (11,5)는 러그 구멍의 바닥)
  row9: #.........@..........#     (@ 시작점 (10,9))
  ```
- 마커 해석: `interior.go:133-211 InteriorProps`. `'t'` → `InteriorProp{ID:"tavern_table", TileX:x, TileY:y, FootX:x*32+16, FootY:y*32+30, TargetH:64, AnchorX:0.5}`(`163-164`). `t`는 고체 타일(`tilemap.go:112`), `isSolidTile`이므로 밟고 지나갈 수 없다.
- 에셋: `internal/gfx/assets/sprites/props/tavern_table.png` **112×67 px**. 실측 구도: 원형 목재 스툴 **6개가 탁자와 한 이미지에 픽셀로 포함** — 북쪽(탁자 뒤) 2개, 남쪽(앞) 2개, 좌/우 측면 각 1개. `TargetH=64`로 그리면 107×64 HD px. 스툴 좌면 높이는 대략 22~23 HD px, 탁자 상판 높이는 ~46 HD px. **등받이 없는 스툴**이라 의자라기보다 걸터앉는 좌석이다.
- 그림자는 굽힘 단계에서 `interiorPropShadowFootprint("tavern_table")`(44,10,−2,0.42, `interior.go:1594-1595`)로 한 번만, 조명은 `interiorSceneLighting`의 `case "tavern_table"`(러그 위 촛불 글로우, `1390-1391`).
- 현재 가능한 "앉기"는 없다. `t` 타일에 부딪히면 멈추고, `NearbyFacility`(`tilemap.go:305-344`)는 선술집에서 `K/R/<`만 감지하며, `Interact`(`347-375`)는 `K`(주점 메뉴), `R`(숙박), `<`(나가기)만 처리한다.
- 전체 18개 스툴(3테이블×6)이 시각적으로만 존재. 충돌체·점유·방향·앉기 기준점 데이터 없음.

### 1.5 상호작용·상태·저장 **[현존]**

- 탐험 입력(`app.go:464-579`): WASD/방향키는 `!a.playerMotion.IsMoving()`일 때 1타일 `engine.Move` → 성공 시 `Trigger(MotionWalk, dx, dy)`. `E/Enter`는 `NearbyFacility()` 확인 후 `T/A/<`는 도어 전환, `N`은 대화, 그 외 `engine.Interact()`. 키 입력은 `inpututil.IsKeyJustPressed` 기반.
- 엔진(`internal/game`): `TileMap{Width,Height,Tiles,BaseTiles,PlayerX,PlayerY}`(`state.go`), `Engine{Zone,Screen,Map,...}`. `Move`(`tilemap.go:170-279`)은 고체 타일 검사(`180`) → 마을/구역 상호작용 → 좌표 갱신(`266`). `NearbyFacility` 반경 2타일(`310`). `Interact`(`347-375`).
- 존 전환 퍼널: `EnterTavern/EnterChapel/EnterWilds/ReturnToTown`(`world.go:50-130`), `TravelTo`(`world.go` 하단), 전투 종료(`combat.go:206-219`), `LoadFromFile`(`save.go:50-90`)이 모두 `LoadCurrentMap()`(`tilemap.go:39-108`)을 호출한다 → **좌석 상태 초기화 훅은 `LoadCurrentMap()` 진입부 1곳으로 충분**.
- 저장: `SaveSnapshot`(`save.go:11-21`)은 Lang/Player/Day/Time/CityID/Zone/가격/호황/퀘스트만 저장. 플레이어 좌표·앉기 상태 저장 없음. 로드 시 `Screen=ScreenExplore` + `LoadCurrentMap()` → 시작점 `@`.
- 명령어: `ExecuteCommand`(`command.go:11-174`)에 `tavern`, `travel`, `rest`, `save/load` 등. (선택: `sit`/`stand` 명령 추가 가능)

### 1.6 다른 좌석 후보 **[현존 상태]**

| 후보 | 현존 구현 | 앉기 재사용 관점 |
|---|---|---|
| 선술집 바(`K`, x=8..12) | `tavern_bar` 1개(5타일 run 중앙), `TargetH:92`, 고체 아님(밟으면 주점 메뉴) | P2에서 바 앞 스툴(`tavern_stool`) 3~4개 추가 가능 |
| 침대(`R`) | `tavern_bed` 1개(2타일 세로 run), `TargetH:76`; 밟으면 `RestAtTavern`(숙박) | "눕기"는 별개 모션(범위 밖). 앉기 대상 아님, 현행 유지 |
| 예배당 좌석(`chapel_pew`) | `p` 8개(2×4배치, chapel rows 22×11), `chapel_pew.png` 128×75 → `TargetH:56`, 시각 폭 ~95px(≈3타일) | P2: 한 `p` 스프라이트에 2~3 좌석(서브타일 오프셋) + 좌석 방향 위(제단 쪽). `Seat`의 멀티시트 지원 필요 |
| 마을 벤치(알더베리) | 이 브랜치엔 없음(다른 워커 추가 중) | P2: 벤치 prop에 다중 `Seat` 메타로 합류 권장 |
| 기타 의자류 | 없음 | — |

### 1.7 베이스라인 테스트 상태 **[현존]**

- `go test ./internal/game` → **PASS**.
- `go test ./internal/gfx` → **FAIL (기존 실패)**: `TestHatsNeverCoverEyes` (`qa_test.go:75`: `scholar_cap at 46,33`, `straw_hat at 34,33`, `tricorn_hat at 46,33`, `wizard_hat at 34,33`). 모자/머리 작업(`hat-worn-fix` 등)과 겹치는 선행 실패이며 앉기 작업과 무관. 이 문서의 검증은 이 실패를 회귀 기준에서 제외하되, 머지 시점 기준으로 삼지 않는다.
- 관련 기존 테스트: `gfx/interior_test.go:115-168`(props 개수·좌표·Y정렬 불변식), `222-269`(마커별 가구 픽셀 존재·결정성), `game/interior_test.go:62-168`(타일 개수 고정 맵 + 도달성 + 상호작용).

---

## 2. 의자 에셋 분리 및 좌석 데이터 설계

### 2.1 `tavern_chair` 에셋 세트 **[제안]**

새 prop ID(모두 `assets/sprites/props/`):

| 파일 | 방향 | 내용 |
|---|---|---|
| `tavern_chair_down_back.png` / `_front.png` | 앉은 사람이 남쪽(카메라)을 봄 | back=등받이 기둥·상단 가로대·뒷다리 / front=좌판 앞단·앞다리·쿠션 앞면 |
| `tavern_chair_up_back.png` / `_front.png` | 북쪽(등 돌림) | back=비움(또는 좌판 아래 원경 그림자) / front=등받이 전체+좌판+다리(사람 뒤에 그려져 등받이가 등을 가림) |
| `tavern_chair_side_back.png` / `_front.png` | 동쪽(오른쪽) | back=좌측(뒤) 등받이+뒷다리 / front=좌판+앞다리. 서쪽은 `Flip:true` |

- **동일 캔버스 56×56 px, 투명 배경**, 두 레이어 모두 같은 캔버스/같은 `TargetH`·`FootX`·`FootY`·`AnchorX(0.5)`로 출력 → 레이어를 쪼개도 정렬이 자동으로 일치한다.
- `TargetH = 32` HD px(좌면 높이 10~11 px, 등받이 상단 32 px). 폭 ≈ 22~24 px. (P0에서 proof로 확정 — §3.2 근거)
- 팔레트는 `interior.go:18-42`의 HD 인테리어 팔레트를 그대로 사용: `colIntWoodDark(3A2418)/Mid(6E452A)/Light(A87446)/Hi(D4A56A)` + `colIntWoodHi` 하이라이트, `colIntWoodDark`/`colIntInk(231B17)` 외곽, 쿠션 `colIntCrimson(B63E42)/colIntCrimsonDk(74222A)`, 장식 못/테두리 `colIntGold(F5C85A)/GoldDark(C28A28)`. `tavern_table.png`과 같은 1px 하이라이트/그림자 규칙(밝은 좌상, 어두운 우하)으로 그려야 이질감이 없다.
- **생성기**: 저장소에는 현재 prop 생성 스크립트가 없다(모든 prop PNG가 결과물만 커밋됨). **[제안]** `cmd/chairgen/main.go`(순수 Go `image/png` 절차 페인터, 표준 라이브러리만 사용, 팔레트 상수는 `interior.go`와 동일 값으로 복제/주석 동기화)로 6장과 테이블 단독 PNG를 재현 가능하게 생성하고, 생성된 PNG만 커밋한다. 아티스트가 Aseprite로 그리는 경우에도 "56×56, 방향/레이어 파일명, 좌면 높이 10~11px, 팔레트" 계약만 지키면 동일하게 동작한다.
- 신규 prop ID는 `assets.go:124-133` 목록과 `qa_test.go:286-292` 스프라이트 검증 목록에 **같은 커밋에서** 추가해야 한다(현재 `TestSpritesValid`는 목록에 있는 것만 검사).

### 2.2 탁자 재구성 (`tavern_table` 단독) **[제안]**

- `tavern_table.png`을 **스툴 없는 탁자 단독**으로 재출력한다. 캔버스는 기존 112×67을 유지하되(또는 내용 기준 84×56 크롭), 내용 폭은 ≈68~72 HD px로 줄인다(스툴이 양옆 ±46 px를 차지하던 것을 제거). `TargetH`는 64→**56 내외**로 조정(탁자 상판 높이 ≈ 40~42 px, 상판 폭 ≈ 68 px).
- 유지할 것: `TileX/TileY`, `FootX = tx*32+16`, `FootY = ty*32+30`, `AnchorX 0.5` → `interior_test.go:149-167`의 Y정렬 불변식(테이블 (10,5) `FootY = 5*32+30`)은 그대로 통과한다. `interiorPropShadowFootprint("tavern_table")`는 44→약 30~32 폭으로 축소, `interiorSceneLighting`의 `tavern_table` 글로우는 유지.
- 결과: 탁자 시각 폭 ≈ 2타일(±34 px) → 좌우 인접 타일(x±1) 중심(±32 px)에 놓인 의자가 상판 가장자리에 자연스럽게 걸터앉는 구도가 된다.
- `interior_test.go:233`의 테이블 픽셀 영역 검증(rect 60..164 × 120..192)은 새 스프라이트에 맞춰 minChanged 조정 + 의자 영역 검증 추가.

### 2.3 타일 마커 `'h'`와 방향 유도 **[제안]**

- 마커 문자는 **`'h'`** (chair). `'c'`는 마을 `crates`(`internal/ui/mapview.go:198-199`, `tilemap.go:113`), `'s'`는 몬스터 슬라임 심볼(`internal/data/monsters.yaml`)이라 쓸 수 없다. `'h'`는 현재 타일맵/몬스터/엔티티 어디에도 쓰이지 않는다(확인됨).
- `'h'`는 **고체 타일**로 `isSolidTile`(`tilemap.go:110-118`)에 추가한다. 플레이어는 의자에 걸어 들어가지 않고, 옆 타일에서 `E`로 앉는다.
- **방향 유도 규칙**(`SeatsForMap`): 의자 `'h'`의 4-이웃 중 상호작용 대상(`'t'` 탁자, 선술집 `'K'` 바, 예배당 `'K'` 제단)을 찾아 그 타일을 바라보는 방향으로 facing을 정한다.
  - 남쪽 이웃이 탁자 → `down`(남향, 카메라 쪽)
  - 북쪽 이웃이 탁자 → `up`(북향)
  - 동쪽 이웃이 탁자 → `right`(동향, `side` + `Flip:false`)
  - 서쪽 이웃이 탁자 → `left`(`side` + `Flip:true`)
  - 이웃에 대상이 없으면 기본 `down`(단독 의자/벤치용).
- 선술집 기본 배치(기존 22×11 맵 기준): 탁자 3개 각각 N/S/E/W 4개 → `'h'` 12개. 예시(row5 기준):
  ```
  row4: #..h...CCChCCC...h...#   ← 북쪽 의자 N=down  (3,4) (10,4) (17,4)
  row5: #.hth..CChthCC..hth..#   ← 서/동 의자 W=right, E=left  (2,5)/(4,5), (9,5)/(11,5), (16,5)/(18,5)
  row6: #..h...CCChCCC...h...#   ← 남쪽 의자 S=up    (3,6) (10,6) (17,6)
  ```
  (탁자(10,5)의 S 의자 (10,6)은 러그 `C` 위, W/E 의자 (9,5)/(11,5)는 러그 구멍 바닥 위 — 모두 기존에 걸을 수 있던 타일이라 도달성 테스트는 유지된다. 다만 `h`가 고체가 되므로 `game/interior_test.go:70`의 기대 타일 수 맵에 `'h': 12`를 추가해야 한다.)
- 맵이 커지는 `tavern-expand`에서도 `'h'`만 배치하면 되고, 좌표 하드코딩은 없다. `'h'`를 선술집 밖(예배당/마을)에 써도 규칙이 동일하게 동작한다(§4.4).

### 2.4 좌석 메타: `game.Seat` + `SeatsForMap` **[제안]**

`internal/game/seat.go` 신규(임포트 방향 유지: `gfx → game`만 존재. `game`은 `gfx`의 `FacingDir`를 쓸 수 없으므로 문자열/자체 enum 사용):

```go
type SeatKind string
const (
    SeatChair SeatKind = "chair" // tavern_chair (등받이)
    SeatStool SeatKind = "stool" // 백리스 스툴(향후)
    SeatPew   SeatKind = "pew"   // chapel_pew (멀티시트)
    SeatBench SeatKind = "bench" // 마을 벤치 (멀티시트)
    SeatBed   SeatKind = "bed"   // 향후 눕기/앉기
)

type Seat struct {
    ID       string  // "<zone>:<tileX>,<tileY>" 예: "tavern:10,6" (맵 변경에도 안정적)
    Zone     ZoneType
    TileX    int
    TileY    int     // 마커 타일 (고체, 논리적 좌석 타일)
    FootX    float64 // HD px 의자 기준점 (기본 TileX*32+16)
    FootY    float64 // HD px 기준선 (기본 TileY*32+30)
    SitFootX float64 // 앉은 캐릭터의 draw foot X (기본 = FootX)
    SitFootY float64 // 앉은 캐릭터의 draw foot Y (기본 = FootY, 의자와 동점 → 레이어 규칙으로 순서 결정)
    Facing   string  // "down"|"up"|"right"|"left" — 앉은 사람이 바라보는 방향
    Kind     SeatKind
    Prop     string  // 아트 키 접두: "tavern_chair" / "chapel_pew" / ""(베이크)
    Variant  string  // "down"|"up"|"side"
    Flip     bool    // side 좌향
    // 멀티시트(벤치/예배당)용 서브 오프셋 — P2
    SlotIndex int
    AnchorDX  float64
    AnchorDY  float64
}

func SeatsForMap(tm *TileMap, zone ZoneType) []Seat
```

- `Seat`는 **순수 파생 데이터(상태 없음)**. 점유는 `Engine`이 별도 맵으로 관리한다(§2.6).
- `Engine`에 `Seats []Seat`(맵 로드 시 1회 계산)와 `seatOccupant map[string]string`을 두고, `gfx.InteriorProps`는 `game.SeatsForMap(tm, zone)`를 호출해 `Kind==SeatChair`인 좌석마다 chair prop 2개(back/front)를 생성한다 → **엔진·렌더·proof가 같은 좌석 목록을 본다.**
- 좌석 ID는 타일 좌표 기반이라 `tavern-expand`로 방이 커져도 다른 의자와 충돌하지 않으며, 세이브에 저장하지 않는다(P1).

### 2.5 `InteriorProp` 확장 & 레이어링 **[제안]**

`interior.go:67-76`의 `InteriorProp`에 필드 추가:

```go
type InteriorProp struct {
    ID      string
    TileX, TileY int
    FootX, FootY float64
    TargetH float64
    AnchorX float64
    Flip    bool

    // [제안]
    Layer   int   // -1 = back(플레이어 뒤), 0 = 단일/일반, +1 = front(플레이어 앞)
    SeatID  string // 비어있지 않으면 이 prop은 해당 좌석의 일부 (proof/디버그/점유 표시용)
}
```

- `InteriorProps`에서 `Seat` 순회 → `tavern_chair_<variant>_back`(Layer −1) / `_front`(Layer +1) 두 항목을 **같은 FootX/FootY/TargetH/Flip/AnchorX**로 추가. 정렬은 기존 `(FootY, FootX, ID)`(`interior.go:201-209`)를 유지하되 `Layer`를 마지막 키로 추가하면 back→front 순서가 보장된다.
- `applyInteriorPropShadows`(`interior.go:1615-1620`): `Layer < 0` 항목은 스킵(그림자 중복 방지). `interiorPropShadowFootprint`에 `"tavern_chair": (10, 4, -1, 0.36)` 추가.
- `drawExplore`:
  - `drawEnt`에 `layer int` 추가, 정렬 비교를 `groundY` → `if equal { layer }` 2단계로(`app.go:1284`).
  - `interiorProps` 루프에서 `layer: ip.Layer` 전달(`1270-1280`).
  - 플레이어 drawList 항목: 앉은 상태(`e.IsSitting()`)이면 `footX/footY`를 `seat.SitFootX/SitFootY`에서 역산(`SitFootX/4` 등 ratio 환산)하고 `flip`은 `pPose.FacingLeft` 유지, groundY는 의자 `FootY`와 동일하게 만든다.
  - **레이어 순서(핵심)**:
    ```
    [의자 back  Layer=-1, groundY=FootY]   ← 등받이(남향일 때 몸 뒤)
    [플레이어   Layer= 0, groundY=FootY]   ← 앉은 몸통/머리/팔
    [의자 front Layer=+1, groundY=FootY]   ← 좌판·앞다리(허벅지·무릎 앞을 덮음)
    ```
    `sort.SliceStable`에서 groundY가 같으므로 layer가 순서를 결정한다. 빈 의자는 back→front만 그려져 완성된 의자 한 짝으로 보인다. 옆 타일을 지나는 플레이어(다른 groundY)는 기존 Y정렬대로 앞/뒤가 갈린다.
  - `interiorProp`은 `d.interiorProp` 접지 그림자 스킵(`1350`) → 의자도 그림자 스킵(굽힘 단계에서 그림자 처리).
- `RenderHDInteriorFurnishedRGBA`(`interior.go:269-295`, proof/테스트용): `Layer` 순서대로 두 레이어를 같은 좌표에 그려 의자 완성본을 만든다(빈 의자 기준; 점유/플레이어 합성은 proof 전용 별도 함수).
- 레거시(비-HD) 경로 `internal/ui/mapview.go`의 선술집 장면(`375-381`)은 `'h'` fallback(작은 목재 사각형)을 추가하거나 무시한다(HD 미로딩 환경 전용).

### 2.6 점유(Occupancy)와 생명주기 **[제안]**

- `Engine` 내부 상태:
  ```go
  type SittingState struct {
      SeatID string
  }
  // Engine 필드(비직렬화)
  seats        []Seat
  seatByID     map[string]int
  seatOccupant map[string]string // SeatID -> "player" | NPC ID (P1은 "player"만)
  sitting      *SittingState
  ```
- API: `Seats() []Seat`, `IsSitting() bool`, `SittingSeat() (Seat, bool)`, `SeatOccupant(id string) string`, `CanSit(id string) bool`, `Sit(id string) bool`, `StandUp() bool`.
- `Sit(id)`: 좌석 존재 + 미점유 + `Seat.Kind` 허용 + 플레이어가 그 좌석과 인접(맨해튼/체비셰프 거리 ≤ 1 또는 2)일 때만 성공. **`Map.PlayerX/PlayerY`는 그대로 둔다**(접근 타일 유지 — 충돌/좌표 복원 문제 원천 차단). 앉은 동안 렌더·카메라는 `Seat.SitFootX/Y` 기준.
- `StandUp()`: 점유 해제, `sitting=nil`. 플레이어 타일은 이미 접근 타일이므로 복원 불필요(항상 유효).
- `Move()`(`tilemap.go:170`) 첫 줄: `if e.sitting != nil { return }` — 앉은 동안 걸음/타일 상호작용(`K`,`R`,`<`) 불가.
- `NearbyFacility()`: 앉은 상태면 `0` 반환(프롬프트/상호작용 잠금). `Interact()`도 앉은 상태면 no-op.
- `LoadCurrentMap()`(`tilemap.go:39`) 시작 시 `ClearSitting()` 호출 + `Seats`/`seatOccupant` 재구성(점유는 맵 로드마다 초기화). 존 전환·세이브 로드·여행 모두 이 퍼널을 지나므로 누락이 없다.
- 세이브: `SaveSnapshot` 변경 없음. `LoadFromFile` 뒤 `LoadCurrentMap`에서 자동으로 서 있는 상태가 된다. (P3 옵션: `SittingSeatID` 저장은 로드 시 스폰이 `@`로 리셋되는 현 구조상 의미가 없어 보류.)

---

## 3. 앉기 모션 · 포즈 설계

### 3.1 `MotionState` 확장 **[제안]**

`motion.go:13-19` 끝에 추가(기존 값 유지):

```go
const (
    MotionIdle MotionState = iota
    MotionWalk
    MotionAttack
    MotionTalk
    MotionHurt
    MotionSit    // 지속 상태: 앉기 전환 → 앉은 idle 루프
    MotionStand  // 일시 상태: 일어서기 클립 후 자동 Idle
)
```

- `SitClip` (등록 `MotionRegistry`): `Duration() 120`, `Loop() true`. 평가식은 `IdleClip` 호흡을 앉기용 진폭으로 조정:
  - `progress 0.30~0.78`: `Head/Face/Torso −0.5유닛`(≈−1 HD px), `Weapon/Back 동반`; 팔은 테이블/무릎에 고정(`LeftArm/RightArm` 0).
  - `Blink`: 앉은 idle 루프에서도 191틱 주기 유지(PhaseShift 반영).
  - (P2) 고개 돌림: 120틱 중 24틱 구간에서 `Head.DX ±1, Face.DX ±1` — 모자·수염·머리카락은 `face()`가 `cx` 기준으로 파생하므로 자동 추종.
- `StandClip`: `Duration() 6`, `Loop() false`. `Trigger(MotionStand, 0, 0)`은 기존 타이머 상태 분기(`motion.go:297-299`)를 그대로 타서 6틱 후 `Update()`가 Idle로 복귀한다.
- `HumanoidMotion` 수정점:
  - `Trigger`: `case MotionSit:` → facing은 dx/dy가 0이면 기존 facing 유지(현재 로직상 dx=dy=0이면 어떤 분기도 안 타므로 유지됨). `State=MotionSit, Timer=sitDownFrames(=6), MaxTime=6`. `case MotionStand:`는 기존 `MotionAttack/Talk/Hurt` 분기에 합류.
  - `Update`: `if m.State == MotionSit { if m.Timer > 0 { m.Timer-- }; return }` — **Idle로 자동 리셋하지 않음**.
  - `IsMoving()`: 기존 `State == MotionWalk && Timer > 0` 그대로 → 앉은 상태 false. `Reset()`은 Idle로 되돌림(존 전환 시 App이 `StandUp` 후 `Trigger(MotionIdle)` 호출).
  - `Pose(tick)`: `case MotionSit:` 분기 신설 → `Facing`은 좌석 방향(좌석별로 `SetFacing` 후 Trigger), `FacingLeft = facing==DirLeft`, `Frame = "sit"`, `Rig`:
    - 앉기 전환 중(`Timer>0`): `prog = 1 - Timer/MaxTime`. 앞 2틱은 `Frame="idle"` + `Torso/Head DY +1`(살짝 웅크림), 나머지 4틱은 `Frame="sit"` + `Torso/Head DY` `+2,+1,0,0`(착석 안정).
    - 앉은 idle(`Timer==0`): `SitClip.Evaluate` + blink + 120틱 루프.
  - `case MotionStand:`(타이머 분기 `357-372`) → `Pose`에서 앞 2틱 `Frame="sit"`(`Torso DY −1` 기립), 뒤 2틱 `Frame="idle"`(`Torso DY −1→0`), 마지막 2틱 `"idle"` — 타임드 분기의 `Frame=clip.Name()`을 쓰지 않고 `standFrames(elapsed)` 헬퍼로 결정.
- **인터페이스 변경 없음**: `MotionController`(`motion.go:65-75`)에 Sit/Stand 전용 메서드를 넣지 않는다. `App`이 `e.IsSitting()`을 알고 `Trigger(MotionSit/MotionStand, 0, 0)`를 호출한다. `MonsterMotion`은 상태를 무시(안전).
- 앉기 전환 시간: 60틱/초 기준 `6틱 ≈ 100ms` — 스냅에 가깝되 1px 계단으로 부드럽게. proof 스트립으로 확인 후 필요 시 8틱으로 조정.

### 3.2 앉은 자세 신체 비율 — 실측 기반 수치 **[현존 측정 + 제안]**

**[현존] 아틀리에 좌표계**(`atelier.go:101-108`, 64×80 캔버스, `scale=max(2,k.scale)` → 128×160 렌더, 월드 `targetH=72` HD px):
- 1 아틀리에 unit = 72/80 = **0.9 HD px**.
- `builds["balanced"]`: `neck=43, waist=63, hand=57, stance=6, head=30`, shoulders=33.
- `legs()`: 고관절 `(32±6, waist-3=60)` → 발 `(x, 73)`까지 선, 부츠 스탬프 y=66..77.
- 결과: **보이는 캐릭터 높이 ≈ (77−16)×0.9 ≈ 55 HD px** (72px 박스 안에 상하 여백 포함), **엉덩이 높이 ≈ (77−66)×0.9 ≈ 10 HD px**, 몸통(neck→waist) ≈ 18 px, 머리 ≈ 26 px. 즉 다리 비율이 18%인 2.7등신 치비.
- `face()`(`features.go:17-267`): `chin = b.neck+1+offsets[0].Y`, `eye = chin-10`, 머리 스탬프 `chin-h+1`, 수염 `eye+4` 기준, 모자 `bottom=eye-7`, `cx = 32+offsets[0].X`(측면 +2).
- `paint()`(`atelier.go:293-454`): `torso := k.offsets[1]`로 코트/셔츠 `y += torso.Y`, 팔/주먹 `hand := (32+w/2-3, b.hand) + offsets[3]`, `left := (32-w/2+3, b.hand)+offsets[2]`, 코트 소매는 `offsets[2]/[3]`로 휘어짐(`406-413`), 무기는 `hand` 기준(`456-520`), 망토/가방은 `b.neck` 기준(`319-353`).

**핵심 문제**: 기존 `tavern_table.png` 안의 스툴 좌면은 ≈22~23 HD px로, 서 있는 엉덩이(≈10 px)보다 **2배 이상 높다**. 그대로 앉히면 다리가 좌면에 닿지 않아 "공중에 걸터앉은" 그림이 된다.

**해결 방향(제안)**: 의자를 치비 비율에 맞게 낮게 그린다.
| 항목 | 시작값(HD px) | 아틀리에 unit 환산 | 비고 |
|---|---|---|---|
| 의자 전체 높이 (`TargetH`) | 32 | — | 좌면 10~11 px + 등받이 21~22 px |
| 좌면 상단 높이 | 10~11 | — | 서 있는 엉덩이 높이와 동일 → **골반을 거의 들어올리지 않음** |
| 골반/좌판 접점 (`sitLift`) | +1~2 | +1~2 unit 위로 | `waist` 63→61~62 수준 |
| 몸통 압축/숙임 (`sitHunch`) | −3~−4 | `Torso/Head DY −3~−4` | 무릎 위 손, 고개 살짝 앞으로 — 앉은 키 ≈ 47~49 px (서 있는 55 대비 −11~15%) |
| 측면 무릎 전진 | +7~8 | — | 허벅지: 허리(61) → 무릎(63, x±8) → 정강이 수직 → 부츠(72~76) |
| 정면 무릎 | ±5~6 | — | 양 무릎 벌리고 정강이·부츠를 좌면 아래로 |
| 좌석 기준점 | `SitFootY = FootY` | — | 의자와 Y정렬 동점 → 레이어 규칙(§2.5) |

- 모든 수치는 **P0 proof(`sit_chair_4dir.png`)로 확정하는 시작값**이다. 조정 변수는 `sitLift`, `sitHunch`, 의자 좌면 높이 3개뿐이며, `atelier`의 `builds` 테이블은 건드리지 않고 `paint()`의 sit 분기에서 로컬 변수로 적용한다(기존 서기/걷기/공격 픽셀 무변경 → 회귀 위험 최소).

### 3.3 `atelier` sit 포즈 구현 **[제안]**

`atelier.go`:
- `func isSitFrame(frame string) bool { return strings.HasPrefix(frame, "sit") }` — `strideNumber`(`219-233`)는 `"sit"`이면 −1(서기 기본값)을 반환하므로 기존 로직과 충돌하지 않는다.
- `paint(k lookKey)` 시작부: `sit := isSitFrame(k.frame)`이면 `b`의 파생 로컬 값(`neck/waist/hand/head`)에 `sitLift`, `sitHunch`를 적용하고 `legs()`에 `sit`을 전달.
- `legs(k, b, side)`에 `sit` 분기 추가(서기 경로 무변경):
  - **side(우향, 좌향은 렌더 시 flip)**: 먼 다리(i=1)를 어둡게(`*3/4` 기존 규칙 재사용) 무릎 약간 뒤에, 가까운 다리(i=0)를 앞에. 허벅지는 허리→무릎까지 굵게(기존 `line(...,3,outline)` + `2,shoe[1]` 재사용), 정강이·부츠는 기존 `bootS`/`kitN`/`plateBoot` 스탬프를 무릎 아래에 배치. 정강이 길이는 서기보다 짧게(부츠가 좌면 아래 바닥에 닿음).
  - **down/up(정면/후면)**: 좌우 대칭으로 허벅지→무릎(바깥쪽 ±5~6) → 정강이·부츠가 좌면 아래로 내려옴. 후면(`DirUp`)에서는 좌판·등받이가 `front` 레이어로 몸 앞(카메라 쪽)을 덮으므로 다리는 상반신 아래 짧게만 보여도 자연스럽다.
- `paint()`의 팔/무기/코트/망토: `hand`/`left` 계산에 `Torso` 오프셋(앉기 시 `sitHunch + arm offsets`)이 이미 반영되므로, `SitClip`의 `Rig.LeftArm/RightArm`에 무릎/테이블 위 손 위치 오프셋(예 side: `RightArm{DX:+3, DY:+5}`, `LeftArm{DX:+1, DY:+4}`)을 주면 코트 소매(`406-413`)가 그대로 따라와 뻣뻣한 어깨가 되지 않는다.
- `face(k, b)`는 **수정하지 않는다**(`features.go` 머지 리스크 회피). `b.neck`만 낮춰 전달하면 머리·눈·수염·긴머리·모자·후드·투구가 전부 같이 내려오고, `k.offsets[0]`(고개 끄덕임/호흡)도 기존 그대로 동작한다.
- 캐시: `poseKey`(`74-85`)가 `frame`과 오프셋 9종을 모두 키에 포함 → `"sit"` 프레임/전환 오프셋별로 자동 분리 캐시된다. 캐시 상한 192(`93-95`)는 앉기 변형 추가 후에도 충분하지만, 필요 시 256으로 올린다.

### 3.4 장비·의상·모자·수염·망토 처리 **[제안]**

| 레이어 | 현존 동작 | 앉기에서의 처리 |
|---|---|---|
| 머리/얼굴/눈/수염/머리카락/모자/투구/후드 | 전부 `face()`에서 `chin/cx/eye` 파생 (`features.go`) | `b.neck`·`offsets[0]`만 전달 → **자동 추종, 코드 수정 없음**. 단 `long_wave`(h=33)·`ponytail`·`full/long` 수염이 등받이/좌판과 겹칠 수 있어 레이어 규칙(§2.5)과 proof로 확인. `DirUp`에선 얼굴/수염이 원래 숨겨짐(`rear` 분기) |
| 코트/로브/판금 | `coats0..15`, `silver*`, `elderCoat` 스탬프 `h = waist-neck+4`, 로브는 +3 (`atelier.go:383-386`) | `b.neck/waist`를 sit 값으로 넘기므로 길이 유지. 로브 하단은 좌판 앞 레이어(뒤)에 덮여 자연스러움. `mage_robe/scholar_robe` 앉은 자세 proof 필수 |
| 망토/가방(`Back`) | `back()`: `kit4/5/6` 망토 스탬프 `(b.neck-1, waist-neck+3)`, 가방 `kit8/9` (`319-353`) | `b.neck` 기준이라 자동으로 내려옴. 망토가 등받이 위로 덮이는지 proof 확인. `DirUp`에서는 `back()`이 몸 뒤→앞(카메라 쪽) 그리기 순서가 유지됨 |
| 무기(`Weapon`) | `weapon(k, hand)`가 `hand` 기준, `attack`일 때만 각도 보정 (`456-520`) | 앉기 중 공격 불가 → `Angle=0`. 긴 무기(`walking_cane` 78px 세로, `mage_staff`, `archer_bow`)는 손 옆에 세워두면 테이블/의자와 관통 → **P1 규칙: 앉기 프레임에서 긴 무기(`walking_cane`, `mage_staff`, `archer_bow`)는 손에 들지 않고 몸 뒤(또는 의자 옆)에 기대어 그리기**(현재 `rear` 분기처럼 몸 뒤 레이어로 이동, `weapon()`에 `sit` 인자). 단검/검은 손에 든 채 무릎 위 각도 0. (오너 결정 §8-6) |
| 주먹/장갑 | `fist(left/hand)` (`427-452`) | 손 위치가 오프셋을 따르므로 자동 |

### 3.5 타이밍 표 (60틱/초) **[제안]**

**A. 앉기 (`Trigger(MotionSit)` — 6틱 ≈ 0.10s, 이후 지속)**
| 틱 | Frame | Rig 오프셋(아틀리에 unit) | 설명 |
|---|---|---|---|
| 0 | `idle` | Torso+Head `DY +1`, 팔 +1 | 살짝 웅크리는 예비 동작 |
| 1 | `idle` | Torso+Head `DY +1`, 팔 +2 | 무릎 굽힘 시작 |
| 2 | `sit` | Torso+Head `DY +2` (착석 직전) | 좌식 다리로 전환 |
| 3 | `sit` | `DY +1` | 좌면에 닿음 |
| 4 | `sit` | `DY 0` | 안정 |
| 5~ | `sit` | SitClip 호흡 루프 | 지속 |

**B. 앉은 idle 루프 (`SitClip`, 120틱 = 2.0s 반복)**
| 구간(progress) | 내용 |
|---|---|
| 0.00~0.30 | 정지 (호흡 정점 아래) |
| 0.30~0.78 | `Head/Face/Torso/Back/Weapon DY −0.5` → 아틀리에 정수 −1 HD px 상승(들숨) |
| 0.78~1.00 | 내쉬며 복귀 |
| 매 틱 | `(tick + phaseShift*31) % 191 ∈ [185,191)` → 눈깜빡임 (`motion.go:378` 규칙 동일) |
| (P2) 0.20~0.35 | `Head/Face DX ±1` 시선/고개 돌림 (모자·수염·머리 자동 추종) |

**C. 일어서기 (`Trigger(MotionStand)` — 6틱 ≈ 0.10s → 자동 Idle)**
| 틱 | Frame | Rig 오프셋 | 설명 |
|---|---|---|---|
| 0 | `sit` | Torso+Head `DY −1` | 좌면에서 엉덩이 분리 |
| 1 | `sit` | Torso+Head `DY −1`, 팔 +1 | 상체 전진(측면은 `DX +1`) |
| 2 | `idle` | Torso+Head `DY −1` | 다리 펴기 |
| 3 | `idle` | `DY 0` | 기립 완료 |
| 4~5 | `idle` | 0 | (타이머 종료 후 Idle 상태) |

**D. 입력-상태 규칙**
| 입력/상황 | 처리 |
|---|---|
| 빈 좌석 근처에서 `E`/`Enter` (`NearbyFacility==0`일 때) | `Sit(seatID)` 성공 → facing을 좌석 facing으로 설정 → `Trigger(MotionSit,0,0)` → SFX `click`(또는 `sit` 사운드 추가) |
| 앉은 상태에서 `E`/`Enter` | `StandUp()` → `Trigger(MotionStand,0,0)` |
| 앉은 상태에서 이동키(WASD/방향) | 그 프레임 시작 시 `StandUp()` + `Trigger(MotionStand,0,0)` 후 **이동은 소비**(걷지 않음). 키를 계속 누르고 있으면 다음 프레임(`IsMoving()==false`)에 정상 이동 → `Trigger(MotionWalk)`가 Stand 클립을 덮어씀(탭: 스탠드 모션 보임 / 홀드: 즉시 걷기) |
| 앉은 상태에서 `I`, `Tab`, `V`, `M`, `Esc`, `:` | 허용(앉은 상태 유지 — Engine 상태라 인벤토리 닫고 돌아와도 그대로). 단 `H`(wilds), `M`→도시 이동, 도어 전환, `travel`/`tavern`/`town` 명령은 존 전환 → `LoadCurrentMap`에서 자동 기립 |
| 앉은 상태에서 공격/전투 진입 | 불가(존·화면 자체가 다름). 앉은 중 `Move`/`Interact`/`StepThroughExit` 잠금 |
| 다른 좌석·점유 좌석에 시도 | 실패(점유 중이면 `prompt.seat_occupied` 선택 표시), 아무 일도 없음 |
| 앉기 중 `V`(무기 표시) 등 외형 변경 | `sit` 프레임 캐시 키(spec)가 달라지므로 자동 반영 |

### 3.6 4방향 포즈 규칙 **[제안]**

| 좌석 방향 | 자세 | 레이어 | 비고 |
|---|---|---|---|
| `down` (남향, 탁자 북측 의자) | 정면 앉기: 양 무릎 벌림, 손은 무릎/테이블, 정면 얼굴 | back=등받이(머리 뒤), front=좌판·앞다리(허벅지 가림) | `DirDown` 얼굴·눈·수염 정상 |
| `up` (북향, 탁자 남측 의자) | 후면 앉기: 등·망토·머리 뒤통수, 팔은 테이블 쪽으로 | front=등받이 전체(등을 가림) | `face()` rear 분기 재사용(얼굴/수염 숨김) |
| `side` 우향 (`DirRight`, 탁자 서측 의자) | 측면 앉기: 허벅지 전진·정강이 수직, 먼팔은 테이블 위 | back=뒤쪽 등받이·뒷다리, front=좌판·앞다리 | `faces` 측면 눈 하나, `cx+2` |
| `side` 좌향 (`DirLeft`, 탁자 동측 의자) | 우향 자세의 좌우 반전 | 의자 prop `Flip:true`, 플레이어 `FacingLeft:true` | `DirLeft`는 `DirRight` 에셋 미러(`wearable.go:13-24` 규칙과 동일) |

---

## 4. 상호작용 · 상태 머신

### 4.1 입력·프롬프트 **[제안]**

- 키: **`E` / `Enter` 토글**(기존 상호작용 키 재사용, `app.go:540`), 이동키는 자동 일어서기. 새 키 바인딩 없음.
- `App.Update` 탐험 분기 수정 순서:
  1. `I`/`V`/`Esc` 처리(기존) — 앉아 있어도 동작.
  2. `if a.engine.IsSitting()`이면: 이동키 just-pressed/held 감지 시 `StandUp + Trigger(MotionStand)` 후 이동 블록 스킵. (그 외 `H`도 존 전환이므로 그대로 기존 처리 → `LoadCurrentMap`이 기립)
  3. 기존 이동 블록(`489-512`)은 앉은 상태가 아니므로 그대로.
  4. `E/Enter` 블록(`540-562`): 맨 앞에 `if a.engine.IsSitting() { StandUp; MotionStand; SFX; return }` 추가. 그 다음 기존 `NearbyFacility` 처리, 그 다음 `else if seat, ok := a.engine.NearbySeat(a.playerMotion.Facing()); ok { Sit }` 추가.
- `Engine.NearbySeat(facing string) (Seat, bool)`: 반경 2타일 이내(기존 `NearbyFacility`와 동일 범위, `tilemap.go:310`) 미점유 좌석 중 (1) 거리 제곱 최소, (2) 동점이면 플레이어 facing 방향의 좌석 우선, (3) 좌석 ID 사전순. 좌석 facing은 좌석→탁자 방향이므로 "탁자 쪽을 바라보고 `E`" 자연스러운 UX가 된다.
- 프롬프트(`app.go:1472-1513`):
  - 앉은 상태: `a.i18n.T("prompt.seated")` (gold)
  - 좌석 근처(`NearbyFacility()==0`): `a.i18n.T("prompt.near_seat")` (green)
  - 우선순위: 출구 `<` > `N` > `K/R/T/A` > 좌석. (탁자 옆 의자는 `t`가 NearbyFacility 대상이 아니므로 충돌 없음)
  - (P2) 좌석 위에 `[E]` 말풍선 키캡: 기존 NPC 말풍선(`1417-1432`) 렌더 코드를 좌석 좌표로 재사용.
- i18n(`internal/i18n/locales/ko.yaml`, `en.yaml`, 기존 `prompt.near_bed` 인근):
  - `prompt.near_seat`: "의자에 앉기 [E]" / "Sit on the chair [E]"
  - `prompt.seated`: "의자에 앉아 있습니다. [E] 또는 이동키로 일어서기" / "Seated. [E] or move to stand up"
  - `prompt.seat_occupied`(선택): "누군가 앉아 있는 의자입니다" / "Someone is already sitting here"
  - `hint.explore`(`ko.yaml:53`, `en.yaml:53`, `app.go:970-971` 하드코딩 폴백)에 "앉기" 항목 추가 여부는 P1에서 결정(문구 길이 제약).
- SFX: 기존 `click` 재사용(P1), 나무 삐걱 사운드는 P3.

### 4.2 Engine 상태 & API **[제안]** (요약)

```go
// internal/game/seat.go
func SeatsForMap(tm *TileMap, zone ZoneType) []Seat
func (e *Engine) Seats() []Seat
func (e *Engine) IsSitting() bool
func (e *Engine) SittingSeat() (Seat, bool)
func (e *Engine) NearbySeat(facing string) (Seat, bool)
func (e *Engine) SeatOccupant(seatID string) string
func (e *Engine) Sit(seatID string) bool
func (e *Engine) StandUp() bool
func (e *Engine) ClearSitting()
```

- `LoadCurrentMap()`(`tilemap.go:39`) 최상단: `e.ClearSitting(); e.seats = SeatsForMap(...)` (맵 생성 후).
- `Move()` 최상단: `if e.sitting != nil { return }`.
- `NearbyFacility()` 최상단: `if e.sitting != nil { return 0 }`.
- `Interact()` 최상단: `if e.sitting != nil { return }`.
- `SaveToFile`/`LoadFromFile`: 변경 없음(로드 시 `LoadCurrentMap`이 초기화).

### 4.3 존 전환·전투·명령 **[제안]**

- 존/화면 전환은 전부 `LoadCurrentMap` 경유(`world.go:50-130`, `TravelTo`, `combat.go:206-219`, `save.go:88`) → 자동 기립.
- `StartCombat` 직전에도 `ClearSitting()`(안전 이중화).
- 명령어(선택, P2): `sit`/`앉기`(근처 빈 좌석에 앉기), `stand`/`일어서기` — `command.go:11` 표에 추가. `sit` 중 `travel`/`tavern`/`town`은 `LoadCurrentMap`에서 기립.
- App 쪽 `a.playerMotion`이 Idle/Walk로 강제 전환되는 기존 호출들(`app.go:230,367,521,560,569,684,1549`)은 모두 "이동/전환/상호작용" 직후이므로 앉아 있지 않는 시점이다. 단 `doorFX` 전환 시작(`1549`)·세이브 로드(`367-369`) 시에는 확실히 `StandUp` 후 `Trigger(MotionIdle)`를 보장하도록 App에서 `a.engine.IsSitting()`일 때만 `StandUp()` 호출.

### 4.4 NPC 및 공용 Seating 확장 **[제안]**

- `Seat.Occupant`는 문자열 ID(`"player"`, NPC ID)로 설계 → P1은 `"player"`만 사용하지만 점유 API는 처음부터 일반화한다.
- **향후 NPC 착석 선행 조건**: 현재 HD 인테리어에서는 `cachedEntities`를 그리지 않으므로(`app.go:1145-1149`) 인테리어 NPC 엔티티(선술집 주인/예배당 사제/단골)를 그리는 작업이 먼저 필요하다(NPC plan 접점, §7). 착석 NPC는 `Seat.SitFootX/Y` 기준으로 drawList에 `layer` 0으로 추가하고 `npcMotion`에 같은 `MotionSit`을 Trigger하면 동일 포즈가 재사용된다.
- 멀티시트(예배당 `chapel_pew`, 마을 벤치): 한 prop에 여러 `Seat`(`SlotIndex`, `AnchorDX` 서브타일 오프셋, 예: pew 한 줄에 2~3석). `SeatsForMap`이 `'p'`/벤치 메타에서 좌석을 파생하고, 각 좌석은 같은 prop을 공유하되 `SitFootX = propFootX + AnchorDX`로 분리. `InteriorProp` 레이어링은 동일(pew back/front 분리 필요: `chapel_pew.png`를 등받이/좌판+다리 레이어로 분리하거나 `Layer` 한 장 + `BackSplitY` 크롭 — P2에서 결정).
- `SeatKind`별 모션 차이: `chair/stool` = `MotionSit`(다리 굽힘), `pew` = `MotionSit` 변형(등받이 높음·정면/후면만), `bench` = `MotionSit`(다리 늘어뜨림/측면), `bed` = 별도(범위 밖).

---

## 5. 에셋·기술 작업 목록 (체크리스트)

### 5.1 에셋
- [ ] `cmd/chairgen/main.go` [제안] — 56×56 절차 페인터, 팔레트는 `interior.go:18-42`와 동일 값.
- [ ] `assets/sprites/props/tavern_chair_down_back.png`, `tavern_chair_down_front.png`
- [ ] `assets/sprites/props/tavern_chair_up_back.png`, `tavern_chair_up_front.png`
- [ ] `assets/sprites/props/tavern_chair_side_back.png`, `tavern_chair_side_front.png`
- [ ] `assets/sprites/props/tavern_table.png` 재출력(스툴 제거, 탁자 단독, `TargetH≈56`, 폭 ≈68~72 HD px)
- [ ] `assets.go:124-133` prop ID 목록 + `qa_test.go:286-292` 스프라이트 검증 목록에 chair 6장 추가
- [ ] (P2) `tavern_stool`(백리스), `chapel_pew` 레이어 분리 or `BackSplitY` 메타, 마을 벤치용 레이어 계약

### 5.2 게임 데이터/엔진 (`internal/game`)
- [ ] `seat.go`: `Seat`, `SeatsForMap`(마커 `'h'` + 이웃 `t`/`K` 방향 유도), `SeatOcc…` API
- [ ] `tilemap.go`: `isSolidTile`에 `'h'` 추가, `tavernInteriorRows`에 `'h'` 12개 배치(좌표는 §2.3 예시 기준으로 확정), `LoadCurrentMap`에서 좌석/기립 초기화, `Move`/`NearbyFacility`/`Interact` 잠금, `NearbySeat`
- [ ] `world.go`/`combat.go`: 필요 시 `ClearSitting` 이중 호출
- [ ] `README`급 상수 문서화: 마커 규칙(`'h'`=의자, 방향은 이웃 대상 타일로 유도)

### 5.3 렌더/모션 (`internal/gfx`)
- [ ] `interior.go`: `InteriorProp{Layer, SeatID}`, `InteriorProps`에서 `SeatsForMap` 순회로 chair back/front 생성, 정렬에 `Layer`, `interiorPropShadowFootprint("tavern_chair")`, `RenderHDInteriorFurnishedRGBA` 레이어 순서
- [ ] `app.go`: `drawEnt.layer`, 정렬 `(groundY, layer)`, 앉은 플레이어 anchor(`SitFootX/Y`), 내부 프롬프트/`[E]` 처리, i18n 분기, 탐험 입력(앉기/일어서기/자동 기립)
- [ ] `motion.go`: `MotionSit`/`MotionStand` enum, `SitClip`/`StandClip`, `HumanoidMotion.Trigger/Update/Pose` 분기, 등록
- [ ] `atelier.go`: `isSitFrame`, `paint()` sit 분기(`sitLift`/`sitHunch`, 팔 오프셋), `legs()` sit 분기(4방향), 긴 무기 sit 처리, `renderDetail` 동작 확인
- [ ] `features.go`: **수정 없음**(머지 리스크 최소화) — 단 `hat-worn-fix`/`hair-beard-v2` 머지 결과와 `face()` 계약(`face(k, b)`)만 재확인
- [ ] `internal/i18n/locales/{ko,en}.yaml`: `prompt.near_seat`, `prompt.seated`, (`prompt.seat_occupied`), `hint.explore` 검토
- [ ] `internal/ui/mapview.go`(레거시): `'h'` fallback(선택)

### 5.4 테스트
- [ ] `game`: `TestSeatsForMapTavernLayout` (12석, 방향 N→down/S→up/W→right/E→left, ID 안정), `TestSitStandState` (Sit→IsSitting→Move 무시→Interact 무시→StandUp→Move 가능), `TestSeatOccupancy` (점유 중 Sit 실패), `TestSittingClearedOnZoneChange` (`EnterTavern`→Sit→`ReturnToTown`→미착석; `LoadFromFile`), `TestInteriorMarkerWalkabilityAndInteractionsUnchanged` 갱신(`'h':12` 고체, 도달성 유지)
- [ ] `gfx`: `TestInteriorPropsTavernChairs` (chair back/front 쌍, FootY 동일, Layer −1/+1, 정렬 불변식), `TestSitPoseAllDirections` (down/up/left/right `Frame:"sit"` 렌더 비어있지 않음·결정적, 착석 키가 서기보다 낮음/작음 등 픽셀 불변식), `TestMotionSitTimeline` (Trigger 후 6틱 `sit` 전환, Update가 Idle로 리셋하지 않음, 120틱 호흡·blink, MotionStand 6틱 후 Idle, `SetFacing` 유지), `TestSitGearMatrix` (모자/투구/수염/긴머리/망토/로브/긴 무기 조합 스모크), `TestInteriorFurniturePresentAtMarkers` 테이블/의자 영역 갱신, `TestPaperDollAndMotionController` 영향 없음 확인
- [ ] 기존 `TestHatsNeverCoverEyes` 선행 실패는 별도 브랜치 소관(회귀 판정 제외)

### 5.5 Proof (`cmd/proofgen`)
- [ ] `gfx.RenderPoseRGBA(spec, pose) *image.RGBA` [제안] — CPU 전용 export(atelier `paint()` 결과를 RGBA로) → proofgen이 Ebiten 없이/일관되게 포즈를 합성
- [ ] `proof/sit_chair_4dir.png` — down/up/left/right 앉은 모습 + 서기 비교(같은 스케일, 의자 back/front 포함)
- [ ] `proof/sit_transition.png` — 앉기 6프레임 + 앉은 idle 호흡/blink + 일어서기 6프레임 스트립
- [ ] `proof/sit_tavern_ysort.png` — 선술집 전경: 3테이블 12의자 + 4방향 착석 플레이어들 + 행인(의자 앞/뒤 통과), `renderProofInterior`를 `(groundY, layer)` 정렬 + `InteriorProp.Layer` 반영하도록 확장(`main.go:433-470`)
- [ ] `proof/sit_tavern_zoom.png` — 의자 1개 확대: back → player → front 레이어 분해 컷
- [ ] `proof/sit_gear_matrix.png` — 의상 8종 × 모자/수염/긴머리/무기 조합 착석 그리드
- [ ] `proof/interiors_tavern.png`, `composite_player_tavern.png`, `layering_tavern.png` 재생성(테이블 축소·의자 반영)
- [ ] `cmd/proofgen` 실행: `go run ./cmd/proofgen` (기존 4종 프루프와 함께 생성)

---

## 6. 단계별 로드맵

| 단계 | 내용 | 공수 | 의존성 | 주요 리스크 | 검증 |
|---|---|---|---|---|---|
| **P0** 스펙·에셋 확정 | `cmd/chairgen` 초안 + `tavern_chair_*` 6장 v0 + `tavern_table` 단독 v0; `sitLift/sitHunch/좌면 높이` 3변수 튜닝 컷 시트 | **S** (0.5~1일) | 오너 결정 §8(스타일/좌석수/탁자 축소/무기) | 치비 비율상 좌면 10~11px가 낮아 보일 수 있음 → proof로 합의 | `sit_chair_4dir.png` v0, 오너 승인 |
| **P1** 선술집 12석 핵심 | `Seat/SeatsForMap`, `'h'` 마커, `InteriorProp.Layer`, `drawExplore` 레이어링, `MotionSit/MotionStand`, atelier sit(3방향+flip), 입력/프롬프트/i18n, 테스트·proof | **M** (2~3일) | P0 | 아틀리에 sit 픽셀 품질(로브·긴머리 겹침), 레이어 순서 버그, 기존 테스트 갱신 누락, `tavern-expand` 맵 차이 | `go test ./internal/game ./internal/gfx`(선행 실패 제외), `go run ./cmd/proofgen` 5종, 수동 플레이(앉기/일어서기/자동기립/점유) |
| **P2** 좌석 공용화 | `chapel_pew` 멀티시트(2~3석/펜), 마을 벤치 접점, 바 카운터 스툴(`tavern_stool`), `[E]` 월드 키캡, `sit/stand` 명령, 레거시 경로 fallback | **M** (1.5~2.5일) | P1, chapel-plan/벤치 브랜치 | pew 스프라이트 레이어 분리(기존 에셋 수정), 멀티시트 오프셋 튜닝, 벤치 에셋 계약 불일치 | `SeatsForMap` 확장 테스트, chapel proof, 각 좌석 4방향/후면 앉기 proof |
| **P3** 연출·NPC·저장(선택) | 앉은 대화(`TalkClip`을 `sit` 프레임에 합성, 고개 끄덕임), 머그컵 소품, 고개 돌림/시선, 인테리어 NPC 엔티티 착석, (필요 시) 세이브에 좌석 저장 | **S~M** (1~2일) | P1, NPC plan(NPC 엔티티 렌더) | `talk`/`sit` 프레임 합성 시 캐시 키 폭증, NPC AI 점유 충돌 | proof, 대화 상태 전환 테스트 |

권장 착수 순서: **P0 → P1을 한 PR 성격으로 묶고(에셋+코드+proof), P2는 별도 커밋/작업**. P1이 끝나면 오너가 요청한 "선술집 의자에 앉기"가 완결된다.

---

## 7. 머지 리스크 & 동시 작업 접점

| 동시 작업 | 접촉 파일/심볼 | 위험 | 완화 |
|---|---|---|---|
| **tavern-expand** (더 큰 방 + 침실 확장) | `internal/game/tilemap.go:5-17 tavernInteriorRows`, `game/interior_test.go:70` 타일 수, `gfx/interior_test.go:115-168,222-269` 고정 좌표/영역, `proof/interiors_tavern.png` 등 | ASCII 맵·테스트 기대값·proof가 양쪽에서 바뀌어 충돌. 좌석 수/위치가 방 크기에 따라 달라짐 | `Seat`는 `'h'`/`'t'` 마커 파생(좌표 하드코딩 0) → 리베이스 시 새 맵에 `'h'`만 재배치. 테스트 기대값은 맵에서 계산하거나 최소 수정. proof PNG는 바이너리 머지 대신 머지 후 재생성 |
| **chapel-plan** (강단·주교·예배당 확장) | `tilemap.go:19-31 chapelInteriorRows`, `interior.go:174-199` chapel 분기, `chapel_pew` 에셋 | chapel `'h'`/pew 좌석의 방향(제단 향) 규칙 충돌, `chapel_pew` 레이어 분리와 강단 아트 충돌 | `Seat` 방향 유도가 "이웃한 `K`"를 향하는 일반 규칙이라 강단 이동 시 자동 적응. `interior.go` chapel 분기는 P1에서 건드리지 않고 P2에서 최소 수정 |
| **NPC plan** | `interior.go`, `app.go:1145-1149`(인테리어 엔티티 스킵), `Seat.Occupant`, `NearbySeat` vs `N` 대화 우선순위 | 인테리어 NPC 엔티티 렌더가 없으면 NPC 착석 불가. 좌석 `[E]`와 NPC 대화 `[E]` 충돌 | P1은 플레이어 전용, `Seat.Occupant`/점유 API는 P1부터 일반화. 우선순위: 대화 > 좌석. NPC 엔티티 렌더는 NPC plan 선행 |
| **hat-worn-fix / hair-beard-v2 / eye-round** | `internal/gfx/features.go` `face()`, `qa_test.go` `TestHatsNeverCoverEyes`(현재 선행 실패) | 앉기에서 `face()`를 수정하면 머지 충돌 多. 머리 앵커(`chin/cx/eye`) 계약이 바뀌면 앉기 머리 높이 재튜닝 필요 | **`face()` 무수정** 원칙(§3.3). `b.neck`/`offsets[0]` 계약 유지 확인. `TestHatsNeverCoverEyes` 실패는 앉기 작업 회귀와 분리 기록 |
| **sprites/paperdoll 모듈형 파이프라인** | `paperdoll.go:152-303`, `assets/sprites/paperdoll/body/base_*` | `atelier`가 비활성이 되는 날(또는 새 rig v2) sit 프레임 PNG가 필요 | 이 문서는 `atelier` 경로 기준. `rig_v2.go` 전환 시 `base_sit_*` 프레임 세트 추가를 별도 항목으로 남김 |
| **마을 벤치(알더베리) 작업** | `assets.go` prop 목록, `qa_test.go` 목록, `SeatKind=SeatBench` | 벤치 prop ID/스프라이트 계약이 다르면 P2에서 재작업 | P2 착수 전 벤치 작업자와 "prop ID + 캔버스/레이어 계약" 합의. `Seat` 멀티시트 필드(`SlotIndex/AnchorDX`)는 P1 데이터 모델에 미리 확보 |
| **공통 핫스팟** | `internal/gfx/interior.go`(props/lighting/shadow switch), `internal/gfx/app.go drawExplore`, `internal/gfx/atelier.go paint`, `internal/gfx/qa_test.go` 목록 | 3개 이상 브랜치가 같은 파일 수정 | 추가는 함수/케이스 단위로 최소 diff, 기존 분기 재작성 금지. proof/테스트 갱신은 마지막 커밋에 몰지 말고 P1 커밋에 포함 |

---

## 8. 오너 결정 필요 사항 (P0 착수 전)

1. **의자 스타일**: 등받이 있는 오크 의자 + 진홍 쿠션(권장 — "의자" 느낌, 등받이 뒤/좌판 앞 레이어 활용) vs 기존 등받이 없는 원형 스툴 유지.
2. **탁자당 의자 수**: 4개(N/S/E/W, 권장 — ASCII `'h'` 1타일=1석과 1:1) vs 기존 그림의 6개 배치(6석을 쓰려면 좌우에 2석씩 서브타일 좌석 필요).
3. **탁자 축소 동의**: 스툴 제거 후 테이블 단독 재출력(`TargetH` 64→≈56, 폭 107→≈68~72 px). 방 인상이 약간 달라짐.
4. **앉기 조작**: `E` 토글 + 이동키 자동 일어서기(권장) vs 별도 키(예: `Z`).
5. **치비 비율 좌면 높이**: 좌면 10~11 px로 낮춘 의자 수용 여부(기존 베이크 스툴은 ~23 px로 다리보다 높아 앉은 자세가 불가능).
6. **앉은 동안 무기 처리**: 긴 무기(지팡이/활/목발)를 몸 뒤로 기대어 두기(권장) vs 손에 든 채 고정 vs 숨김. 짧은 검/단검은 무릎 위 유지.

---

## 부록 A. 근거 인용 (경로:라인)

- `internal/gfx/motion.go:13-19` MotionState 5종 · `:44-49` MotionClip · `:65-75` MotionController · `:204-214` MotionRegistry · `:228-304` HumanoidMotion(Update/Trigger) · `:327-387` Pose(Idle 호흡/blink)
- `internal/gfx/atelier.go:31-71` 파츠 로드 · `:74-88` poseKey/compose · `:101-108` builds · `:219-233` strideNumber · `:234-289` legs() · `:293-454` paint() · `:456-520` weapon()
- `internal/gfx/features.go:17-267` face()(chin/cx/eye 파생, 수염·머리·모자)
- `internal/gfx/paperdoll.go:94-99` Render · `:142-145` atelier 분기 · `:152-303` 모듈형 경로(비활성)
- `internal/gfx/wearable.go:3-24` FacingDir/DirSuffix · `:42-58` BodySockets/CanonicalSockets
- `internal/gfx/rig_v2.go:181-186` applyRigV2=false
- `internal/gfx/interior.go:18-42` HD 팔레트 · `:67-76` InteriorProp · `:133-211` InteriorProps · `:218-295` RenderHDInteriorRGBA/Furnished · `:1362-1448` interiorSceneLighting · `:1588-1620` shadow footprint/apply
- `internal/gfx/app.go:80-129` App struct · `:203-249` Update · `:464-579` 탐험 입력 · `:983-1514` drawExplore(`:1023-1033` interior 캐시, `:1115-1141` 플레이어 drawList, `:1145-1149` 엔티티 스킵, `:1259-1284` props+정렬, `:1303-1411` 드로잉, `:1472-1513` 프롬프트)
- `internal/gfx/assets.go:124-133` prop ID 목록 · `internal/gfx/qa_test.go:263-303` 스프라이트 검증 · `:75` TestHatsNeverCoverEyes 실패 지점
- `internal/gfx/interior_test.go:115-168` tavern props 테스트 · `:222-269` 마커 가구 테스트
- `internal/gfx/assets/sprites/props/tavern_table.png` (112×67, 스툴 6개 포함) · `chapel_pew.png` (128×75)
- `internal/game/tilemap.go:5-31` 인테리어 rows · `:39-108` LoadCurrentMap · `:110-118` isSolidTile · `:170-279` Move · `:305-344` NearbyFacility · `:347-375` Interact
- `internal/game/world.go:50-130` EnterTavern/EnterChapel/ReturnToTown · `internal/game/save.go:11-21,50-90` SaveSnapshot/LoadFromFile · `internal/game/command.go:11-174` ExecuteCommand
- `internal/game/interior_test.go:62-168` 마커/도달성/상호작용 테스트 · `internal/ui/mapview.go:198-199` `'c'`=crates · `:375-381` 레거시 tavern_table
- `cmd/proofgen/main.go:350-409` 인테리어 proof · `:433-470` renderProofInterior

## 부록 B. 검증 명령 (P1 구현 시)

```powershell
go test ./internal/game ./internal/gfx          # TestHatsNeverCoverEyes 선행 실패 제외하고 통과 확인
go run ./cmd/consolord                          # 수동: 선술집에서 의자 4방향 앉기/일어서기/자동기립/점유
go run ./cmd/proofgen                           # proof/*.png 재생성 (sit_* 추가분 포함)
go run ./cmd/proofgen proof_check               # 새 폴더에 'before' 비교 시트와 함께 생성
```
