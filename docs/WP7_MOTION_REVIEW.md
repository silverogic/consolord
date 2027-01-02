# WP-7 모션 프레임 최적화 — 현황 검토 및 잔여 개발 제안

- 검토 기준: 로컬 `main` 커밋 `ed760e0` (worktree `silverogic/wp7-review`, 코드 변경 없음)
- 검토 방법: 정적 코드 분석 + 기존 모션 테스트 실행 + 현재 `main`의 공격/보조 모션을 CPU 렌더로 샘플링해 72px 환산 가독성 확인(임시 렌더는 커밋하지 않음)
- 관련 스펙: `docs/REFACTORING_WORKPLAN.md:183-198`
- 참고: `C:\Users\volta\orca\workspaces\consolord\wp7-motion` 워크트리는 read-only로만 확인함

> **핵심 결론 (요약)**
> WP-7의 3개 항목 중 **타이밍 정렬, Sit/Stand, Walk/Run/Idle/NPC 모션, blink, 머리 앵커, 장비 레이어**는 현재 `main`에 이미 충분히 들어와 있다. 정말 남은 실질 갭은 **① 공격 모션의 4단계 리듬과 무기 스윙(현재는 몸통 런지 3단계, 무기 PNG는 회전/그립 추적 없음)**, **② Hurt(피격) 모션이 게임플레이에서 전혀 트리거되지 않고 바디 솔버도 반응하지 않음**, **③ `cmd/basemotionproof`의 기본 출력 경로가 `C:\consolord`로 하드코딩되어 있고 검증 범위가 11개 정적 PNG(민머리 전용, 공격 1프레임)에 그침**이다. `wp7-motion` 미커밋 작업물은 이 3가지 중 공격 4키/무기 리그/proof 스위트를 이미 구현해 두었으나, **옛 조상(`fbfbdaf`) 기준이라 삭제된 레거시(`asset_generator.go`, `base_sheet.go`, `assets/sprites/classes/base_attack_*.png`)를 건드리는 부분은 폐기**하고 나머지만 현재 `main`에 수동 이식해야 한다.

---

## 1. WP-7 3개 항목별 현황

| WP-7 항목 | 판정 | 현재 `main` 구현 / 증거 | 실질 갭 |
| --- | --- | --- | --- |
| 1. 공격 4키포즈 정렬 및 타이밍 | **부분 구현** | 20틱 공격 클립(`internal/gfx/motion.go:160-179`), `meleeDisplacement` 임팩트 커브(`internal/gfx/landscape.go:312-323`), 전투 FX 타이머 20/22틱과 런지/넉백 동기화(`internal/gfx/app.go:750-770`, `app.go:2379-2397`), 타이밍 테스트(`internal/gfx/redesign_test.go:71-77`). 바디 솔버는 windup→strike/hold→recover 3단계(`internal/gfx/body_pose.go:226-230`, `body_pose.go:308-314`). | 명시적 4키 테이블/4번째 follow-through 포즈 없음. 무기 레이어는 `Rig.Weapon.DX/DY` 평행이동만 하고 `Angle`은 렌더러가 무시(`internal/gfx/preview_cpu.go:252-253`, `preview_cpu.go:360-364`). 손 그립/무기 회전 추적 없음. |
| 2. `cmd/basemotionproof`로 실시간 검증 | **부분 구현 / 미흡** | `cmd/basemotionproof/main.go:10-18` → `gfx.WriteBaseMotionProof`(`internal/gfx/base_proof.go:16-27`), 11개 정적 포즈 PNG + idle 대비 diff 검사(`base_proof.go:29-59`, `base_proof.go:70-106`). 인자로 출력 경로 override 가능. | 기본값이 `C:\consolord\proof\base02-motions`로 하드코딩(`cmd/basemotionproof/main.go:11`). 민머리 base 전용(`internal/gfx/base_model.go:51-73`), 공격은 tick 8 시점 `slash` 1장뿐(`base_proof.go:54`), 4방향/장비 착용/4키 타임라인/GIF/실시간 조작·스크럽 없음. 출력은 `.gitignore`의 `/proof/`로 커밋되지 않음. |
| 3. 추가 모션(상호작용, 피격 등) 검토 | **부분 구현** | **이미 충분**: Idle 호흡+주기적 blink(`motion.go:106-125`, `motion.go:462-475`), Walk/Run 8스트라이드+런 린/리듬(`motion.go:127-158`, `body_pose.go:206-225`, `body_pose.go:270-306`), Sit/Stand 6틱 전환·좌식 호흡/blink·의자 앵커·긴 무기 숨김(`motion.go:371-406`, `body_pose.go:143-183`, `preview_cpu.go:255-265`, `sit_p1_test.go:69-181`), NPC별 모션/4방향/2타일 시선(`npc_render.go:127-153`, `npc_render.go:203-214`), 머리 앵커 보정(`hair_beard_generator.go:44-60`), 달리기 소매/팔꿈치(`gear_generator.go:116`, `gear_generator.go:234-243`). **약함**: Hurt 클립은 있으나(`motion.go:198-214`) 바디 솔버 무반응이고 **트리거 호출 0회**(아래 2절). Talk은 NPC에게만 트리거되고 rig 오프셋만 움직임. Bow/Pull/Supine은 base 전용 샌드박스 키(`motion.go:606-613`, `app.go:483-495`)로만 존재. | Hurt(피격) 미연결/무반응, 플레이어 대화/상호작용 모션 없음, NPC Talk 바디 반응 없음, Bow는 사회적 절하기가 아니라 활시위 모션인데 전투에서는 `MotionAttack`+화살 FX만 사용(`app.go:2479-2540`). |

### 1-1. 공격 모션 상세 (현재 `main`)

현재 공격은 "별도 4키 프레임"이 아니라 **하나의 20틱 클립 안에서 solver/rig 오프셋을 연속 보간**하는 방식이다.

- 클립 길이 20틱(`motion.go:163`), `HumanoidMotion.Trigger`에서 `MaxTime=Timer=20`(`motion.go:339-341`).
- 바디:
  - `amount = ramp(t,0,.32)*(1-ramp(t,.68,1))` (`body_pose.go:208`)
  - windup: `amount`로 팔을 뒤/위로 당기고 lean `-0.12*amount`, shift `-1.8*amount`, hip `-1.8*amount` (`body_pose.go:226-230`, `body_pose.go:307-314`)
  - strike: `strike = ramp(t,.28,.52)*(1-ramp(t,.63,1))`, lean `+0.36*strike`, shift `+4.5*strike`, 팔을 몸 앞으로(`body_pose.go:227-230`, `body_pose.go:309-314`)
  - hold: `t≈.52-.63` 구간은 동일 포즈(약 2틱), 이후 `.63-1` 복귀
- rig: `arc = meleeDisplacement(progress)/150`로 `Rig.Weapon.DX/DY/Angle` 설정(`motion.go:165-178`). 그러나 `preview_cpu.go`는 `Rig.Weapon.DX/DY`만 읽고 **`Angle`은 사용하지 않는다**(`preview_cpu.go:253`, `preview_cpu.go:360-364`). 무기 PNG는 정적 소켓 위치 + 소량 평행이동만 한다.
- 결과적으로 현재 구현은 **windup / strike+hold / recover의 3단계**이며, WP-7이 말하는 windup→strike→follow-through→recover의 **4키(특히 follow-through)는 없다**. 타이밍은 FX와 이미 정렬되어 있다.

### 1-2. `cmd/basemotionproof` 상세

- `WriteBaseMotionProof(dir)`는 Ebiten 16x16 창을 띄워 `baseRenderer`로 11개 PNG를 한 번 쓰고 종료한다(`base_proof.go:16-27`, `base_proof.go:70-106`). "실시간"이라기보다 **원샷 정적 프루프 생성기**다.
- 포즈 목록(`base_proof.go:43-58`): idle, walk-a/b, walk-south, run-a/b, sit(tick 32), slash(tick 8), shoot(tick 32), pull(tick 32), lie(tick 32).
  - 공격은 `slash` 1장(progress 0.4, 즉 strike 근처)뿐이라 windup/follow/recover 검증 불가.
  - 위 11개 포즈 외 talk/hurt 없음, 장비 착용 아바타 없음, 4방향 공격 없음, 72px 축소 뷰 없음.
  - diff 검사는 idle과 40px 이상 다르면 통과하는 완만한 수준(`base_proof.go:88-103`)으로, 4단계 구분·방향별 구분·무기 추적을 보증하지 못한다.
- 기본 경로 `C:\consolord\proof\base02-motions`는 다른 worktree/저장소 밖에 산출물을 쓰므로 주의 필요(`cmd/basemotionproof/main.go:11`). 인자를 주면 회피 가능하지만 기본값 자체가 legacy 환경 종속이다.

---

## 2. 게임플레이 트리거 위치와 72px 가독성

### 2-1. 모션별 실제 트리거 위치

| 모션 | 트리거 위치/조건 | 대상 | 비고 |
| --- | --- | --- | --- |
| Idle | 생성 직후(`app.go:381`), 이동 종료/화면 전환/문 전환(`app.go:243`, `app.go:565`, `app.go:626`, `app.go:1883`), 전투 FX 취소(`app.go:742`) | 플레이어/NPC/몬스터 | NPC는 seed 위상 분산(`npc_render.go:95-98`, `npc_render.go:139`) |
| Walk / Run | 이동 키 입력 시 `playerMoveState(zone, F)` (`app.go:533-583`, `run_rules.go:21-27`) | 플레이어 | 실내(선술집/예배당)는 Run 불가. 4방향. |
| Attack | 전투 화면에서 `1` 공격 / `2` 스킬 (`app.go:750-770`), 탐색 화면 base 클래스 `J` (`app.go:483-495`), 생성/스타일리스트 미리보기(`styling.go:136-146`) | 전투는 모든 클래스, 탐색/생성은 base 또는 전 클래스 미리보기 | 전투는 `dx=1`로 항상 `DirRight` 고정(`app.go:752`, `app.go:762`, `battlePose` `app.go:808`) |
| Sit / Stand | 좌석 근처 `E`/`Enter` (`app.go:610-617`), base 클래스 `C` (`app.go:483-495`), 기상 `E`/이동키/명령(`app.go:517-530`, `app.go:1828-1847`) | 플레이어 전 클래스 | 6틱 전환 + 좌식 유지(`motion.go:292-305`, `motion.go:371-406`) |
| Talk (NPC) | 탐색 `E` 상호작용(`app.go:602-607`), 대화 진행(`app.go:634-643`) | NPC만 | 18틱, rig 고개 오프셋만; 플레이어는 Idle 유지(`app.go:608`) |
| Hurt | **호출 없음** | — | `MotionHurt`는 `motion.go:198-214` 정의와 테스트 참조만 있고 `app.go`/`game` 어디서도 Trigger하지 않음. 전투 피해는 `enemyTurn`에서 즉시 HP만 차감(`internal/game/combat.go:146-163`) |
| Bow / Pull / Supine | 탐색 base 클래스 `K`/`L`/`P` (`app.go:483-495`, `motion.go:606-613`) | base 전용 | 전투 궁수는 `MotionAttack`+화살 FX(`app.go:2479-2540`). 사회적 상호작용/절하기 용도로는 미사용 |
| Monster Walk/Idle | 54틱마다 `StepMonsters()`→`MotionWalk` (`app.go:263-275`) | 몬스터 | 2프레임(`move`/`idle`) 교대(`motion.go:576-604`) |
| NPC Turn/Idle | 플레이어 2타일 이내 시 바라보기(`npc_render.go:145-153`, `npc_render.go:203-214`) | NPC | 4방향, nightFx는 `app.go:1431` |

### 2-2. 72px 가독성 평가

전제: 탐색 화면 캐릭터는 `targetH: 72`(`app.go:1361`), `FilterNearest`(`render_policy.go:11-15`)로 그려진다. 128×160 캔버스 기준 1논리 px = 2캔버스 px ≈ **0.9 화면 px**(72/160×2), 즉 논리 10px 이동 ≈ 화면 9px. 전투 화면은 상세 렌더 240px(`app.go:2408`), 생성 미리보기는 최대 2.5배(`app.go:859-877`)라 72px보다 여유롭다.

현재 `main` 공격 solver를 임시 렌더/수치로 확인한 결과(부록 표):

- **공격 바디 런지 자체는 72px에서도 읽힌다.** 머리 투영 x가 32→42(논리 10px, 화면 약 9px)로 이동하고 lean이 -0.10→+0.24 rad까지 기울어 "앞으로 찔러 넣는" 실루엣 변화가 보인다.
- **하지만 무기 스윙은 72px에서 거의 읽히지 않는다.** 장비 캐릭터(기사/상인/궁수/마법사)의 무기 PNG는 소켓 기준 캔버스 약 9px(화면 약 4px) 평행이동만 하고 회전하지 않는다. 손은 solver에서 크게 이동하는데 무기는 손을 따라가지 않아, 남/북 방향에서는 무기가 몸통과 겹쳐 "몸을 숙였다 회복하는 동작"처럼 보인다. 실제로 기사 동쪽/남쪽 타임라인을 72px로 축소해 보면 windup/후속/복귀 구분이 흐릿하다.
- **전투 FX가 무기 스윙의 부재를 상당 부분 보완한다.** 검/단검/화살/화염구 궤적은 `drawCombatWeaponFX`가 별도로 그리므로(`app.go:2479-2595`) 타격감 자체는 전달된다. 그래서 공격 모션 갭은 P0가 아니라 P1이다.
- **무기 없는 base 클래스**는 주먹/팔 런지가 보여 72px에서도 공격 의도가 읽힌다. 다만 3단계라 "명확한 4단계" 기준에는 못 미친다.
- **Hurt**: 트리거도 없고 솔버도 `MotionHurt`에서 idle과 동일한 포즈를 반환한다(부록 표). 지금 상태로 호출해도 rig 오프셋 2px 정도(화면 약 0.9px)만 흔들려 72px에서 사실상 보이지 않는다.
- **Talk (NPC)**: rig 고개 오프셋 1논리px(화면 0.9px) + 얼굴/머리 레이어 소폭 이동. 72px에서 "대화 중"이라는 적극적 신호는 약하지만, NPC 상시 blink/호흡과 함께 ambient 수준으로는 수용 가능하다.
- **Sit/Stand**: 좌식 실루엣/높이 변화와 의자 앞뒤 레이어 정렬이 뚜렷해 72px에서도 잘 읽힌다. 긴 무기 숨김 처리도 자연스럽다.
- **Walk/Run**: 8프레임 스트라이드 + `footShift` + 런 린/헤드 앵커 보정이 이미 적용되어 있고 `TestWalkStepIsVisible`, `TestSideHatTracksHeadInRunAndWalk` 등으로 보호된다. 충분하다.

---

## 3. `wp7-motion` 워크트리 미커밋 작업물 분석

### 3-1. 상태

- 워크트리: `C:\Users\volta\orca\workspaces\consolord\wp7-motion`, 브랜치 `silverogic/wp7-motion`, HEAD `fbfbdaf`.
- `git merge-base --is-ancestor fbfbdaf HEAD` = 0 → **`fbfbdaf`는 현재 로컬 `main`의 조상**이다. 즉 이 브랜치에 `main`보다 앞선 커밋은 없고, WP-7 작업물은 **전부 uncommitted**다(수정 21 + 미추적 9 = 30개).
- 같은 워크트리의 `docs/REFACTORING_WORKPLAN.md` diff는 WP-7을 `[x] 완료`, "`silverogic/wp7-motion` 커밋"이라고 적고 있으나 실제 커밋은 없다. 이 문서 변경은 폐기하는 것이 맞다.
- 해당 워크트리의 `proof/wp7-motion/`, `proof/base02-motions/`에는 옛 트리 기준으로 생성된 산출물이 남아 있다(read-only 확인). 공격 매트릭스/GIF는 시각적 참고자료로는 유효하지만 현재 `main` 기준 재생성이 필요하다.

### 3-2. 파일별 판정 (살릴 것 vs 폐기할 것)

| 파일/변경 | 내용 | 현재 `main` 적용성 | 판정 |
| --- | --- | --- | --- |
| `internal/gfx/attack_motion.go` (미추적, 신규) | `AttackDurationTicks=20`, 4키 phase 테이블 `{240,470,600,820}`(windup/strike/follow/recover), 키프레임 solver 목표(`attackMotionKeys`), 무기 각도/그립/헤드 델타 헬퍼, `AttackPoseAt` | 대부분 이식 가능. 단 `clamp01`이 현재 `body_pose.go:123`에 이미 있어 중복 정의 제거 필요. solver 구조는 현재 `solveBodySeated`에 맞춰 수동 병합 | **살림 (핵심)** |
| `internal/gfx/weapon_rig.go` (미추적, 신규) | `blitWeaponLayer`: grip 피벗 기준 nearest 회전/스케일/틴트 블릿. `LegacyWearableSockets`/`spec.Sockets`는 현재 `main`에도 존재(`wearable.go:269-281`, `character_spec.go:89-92`) | 거의 그대로 사용 가능 | **살림** |
| `internal/gfx/body_pose.go` diff | 공격 4키 solver, Hurt 전신 반동, Talk 머리 끄덕임을 solver에 추가 | 현재 `main`은 그 사이 Sit P1(`solveBodyForPose`/`solveBodySeated`/`sitFootY`/좌식 호흡)이 들어와 구조가 달라 문맥 충돌. `solveBodySeated`와 `solveBodyForPose`에 수동 이식 필요. Talk은 `TalkClip.Rig.Head`와 중복 가산 주의 | **부분 살림 (수동 이식)** |
| `internal/gfx/motion.go` diff | `AttackClip.Duration()`→`AttackDurationTicks`, `AttackClip` 무기 Angle을 `attackBladeAngle`로, 공백 정리 | 거의 그대로 적용 가능(현재 렌더러가 Angle을 무시하므로 weapon_rig 이식 후 의미 있음) | **살림 (소)** |
| `internal/gfx/preview_cpu.go` diff | (구버전 기준) head delta 교체 `headDX,headDY = skeletonHeadDelta(...)`, `drawWeapon`/무기 회전·그립, 북쪽 공격 시 무기 상단 렌더 | **현재 `main`은 hybrid gear 파이프라인으로 재작성되어 구문맥이 없음.** 또한 현재 `main`은 얼굴/수염/머리카락 레이어를 `headCenterForPose(pose)`로 pose별 재생성하고 정적 모자만 `HeadAnchorDeltaForPose`를 더하므로(`preview_cpu.go:288-333`, `hair_beard_generator.go:44-60`), `skeletonHeadDelta`로 치환하면 **이중 이동**이 된다. 무기 grip/rotation과 북쪽 공격 상단 렌더 부분만 수동 재구현 | **부분 살림 (수동 재작성)** |
| `internal/gfx/styling.go` diff | 하드코딩 20 → `AttackDurationTicks`(값 동일 20) | 적용 가능하나 동작 변화 없음 | 선택 (무해한 정리) |
| `internal/gfx/app.go` diff | 전투 FX `Timer/MaxTime: 20` → `AttackDurationTicks`(값 동일 20) | 적용 가능하나 동작 변화 없음. Hurt 트리거는 추가하지 않음 | 선택 (무해한 정리) |
| `internal/gfx/asset_generator.go` (수정) | `base_attack_*_1..4` 베이크 | **현재 `main`에 파일 없음(삭제됨)** | **폐기 (레거시)** |
| `internal/gfx/base_sheet.go` (수정) | `BaseSheetName`/`slashIndex` 제거, 4키 선택 | **현재 `main`에 파일 없음(삭제됨)**. base는 이제 `base_model.go`의 procedural `baseFrame`으로 렌더(`preview_cpu.go:116-119`) | **폐기 (레거시)** |
| `internal/gfx/assets/sprites/classes/base_attack_{east,north,south,west}_{1..3}.png` (수정 12개) + `_4.png` (미추적 4개) | 베이크 공격 시트 | 현재 `main` 스프라이트 디렉터리에 `classes/` 없음(`buildings/model/monsters/paperdoll/portraits/props/scenery`만 존재) | **폐기 (레거시, 커밋 금지)** |
| `cmd/basemotionproof/main.go` diff | `flag`로 `-suite-dir`/`-classic-dir`, 기본값을 상대경로 `proof/...`로 변경, suite+classic 실행 | 현재 `main` 파일에 잘 적용 가능. 하드코딩 `C:\consolord` 문제 해결 | **살림** |
| `cmd/basemotionproof/suite.go`, `font.go` (미추적, 신규) | 4방향×4키 매트릭스(기사/민머리/4체형/4클래스), 타임라인 스트립, 키별 PNG, 공격 GIF, 보조 모션 리뷰 시트/GIF, 5x7 비트맵 폰트 | `attack_motion.go` 이식 후 공개 API(`RenderAvatarCPU`, `BaseMotionImageForBody`, `AttackPoseAt`)만 사용하므로 대부분 동작. 단 README/재생성 안내가 삭제된 `generate-assets -generate-base-sheets`와 `classes/`를 참조하므로 그 부분 삭제 필요 | **대부분 살림** |
| `internal/gfx/attack_wp7_test.go` (미추적, 신규) | 키 테이블/키 구분 렌더/베이크 시트 존재/무기 리그/Hurt·Talk solver/클래스 렌더 테스트 | `TestWP7AttackBakedSheetsExist`는 삭제된 `BaseSheetName`·`assets/sprites/classes`를 참조해 **컴파일 불가** → 삭제. 나머지는 이식 후 유효 | **부분 살림** |
| `docs/REFACTORING_WORKPLAN.md` diff | WP-7 완료 처리 및 커밋 주장 | 사실과 다름(미커밋·레거시 전제) | **폐기/재작성** |

### 3-3. `main` 수동 이식 시 필요한 작업

1. `attack_motion.go` 추가 시 중복 `clamp01` 제거, `solveBodyForSpec` 호출부는 현재 시그니처(`solveBodyForSpec(action,t,spec)`)와 호환됨을 확인.
2. `body_pose.go` 현재 `solveBodySeated`의 `MotionAttack` 블록에 `attackMotionAt(t)` 키프레임 적용. `MotionHurt`/`MotionTalk` 케이스는 현재 좌식 분기 구조를 깨지 않게 추가. Talk의 경우 solver head nod와 `TalkClip.Rig.Head` 오프셋이 합산되지 않도록 한쪽을 조정할지 결정.
3. `preview_cpu.go`의 현재 `composePaperDollCPU`에서:
   - 무기 블릿을 `drawWeapon` 헬퍼로 감싸고, 공격 + `weaponIsSwing` 계열(검/단검/해머)일 때 `attackWeaponGrip`/`attackBladeAngle`/`AttackWeaponScaleAt` + `blitWeaponLayer` 사용.
   - `DirUp` 공격은 몸/망토 위에 그려지도록 뒤쪽 사전 블릿(`preview_cpu.go:272-280`)과 최종 블릿(`preview_cpu.go:360-364`) 조건을 조정.
   - 좌식 무기 숨김/하강 로직(`preview_cpu.go:255-265`)과 `HeadAnchorDeltaForPose`는 유지. **`skeletonHeadDelta` 치환 훅은 이식하지 말 것.**
   - 얼굴/수염/머리카락은 pose별 solver 위치로 이미 렌더되므로, Hurt/Talk solver 반응을 추가하면 자동으로 따라온다. 정적 헤드기어만 `HeadAnchorDeltaForPose`가 solver 델타를 반영한다.
4. `motion.go`의 `AttackClip` duration/각도 변경 반영.
5. `attack_wp7_test.go`에서 베이크 시트 테스트 제거 후 나머지 테스트 이식. 기존 테스트(`TestImpactTiming`, `TestMotionClipsAndAllClassPaperDolls`, `TestKnightDefaultLoadoutRendersSwordOnSelectExploreAndCombat`)와 충돌 없는지 확인.
6. `cmd/basemotionproof`의 `main.go` flag/상대경로 이식, `suite.go`/`font.go`에서 삭제된 베이크 안내 제거. 산출물은 `.gitignore`의 `/proof/`라 커밋되지 않음.
7. 공수: **M (반나절~1일)** — 신규 코드 자체는 작지만 `preview_cpu.go` 재작성분에 대한 수동 통합과 시각 QA가 대부분.

---

## 4. 개발할 만한 것 vs 이미 충분한 것

### 4-1. 이미 충분한 것 (건드리지 말 것)

- Idle 호흡/blink, Walk/Run 8프레임 리듬·발 접지·런 린·`footShift`·머리 앵커 보정.
- Sit/Stand 전환(6틱)·좌식 idle 호흡/blink·의자 앵커 정렬·긴 무기 숨김·관련 테스트.
- NPC별 위상 분산 모션, 2타일 시선/4방향, nightFx, NPC 대화 시 Talk 트리거.
- 장비 레이어(6종 YAML recipe)의 달리기 소매/팔꿈치 처리, 4체형 비율/소켓.
- 전투 공격 타이밍(20틱 클립 vs `meleeDisplacement`/FX/런지/넉백 시점 동기화)과 `TestImpactTiming`.
- 생성/스타일리스트의 Idle/Walk/Attack/Run 미리보기.
- 기존 모션 테스트: `walk_check_test.go`, `sit_p1_test.go`, `redesign_test.go`, `qa_test.go`, `headgear_side_run_test.go`, `npc_p1_test.go` 등. 이번 검토에서 관련 테스트와 `go build ./...`는 통과했다.

### 4-2. 개발 우선순위

| 우선순위 | 항목 | 이유 | 구체적 변경 포인트 | 공수 |
| --- | --- | --- | --- | --- |
| **P0** | 없음 | 현재 게임 기능/진행을 막는 모션 버그는 없음. 전투 타격감은 FX가 보완. | — | — |
| **P1** | 공격 4키 포즈 보강 + 무기 그립/회전 | 72px에서 "베기"가 아니라 "몸 숙임"으로 읽히는 유일한 핵심 가독성 갭. 다만 전투는 동쪽(`DirRight`)만 보이므로 4방향 전체보다 **전투 east + 탐색 4방향** 순으로 보면 됨. | `internal/gfx/attack_motion.go`(신규 또는 `body_pose.go` 내 phase 테이블), `body_pose.go:solveBodySeated`의 `MotionAttack`, `preview_cpu.go:composePaperDollCPU` 무기 블릿, `internal/gfx/weapon_rig.go`(신규), `motion.go:AttackClip` | **M** (바디만 S, 무기 리그 포함 M) |
| **P1** | `cmd/basemotionproof` 정리 | P1 공격 변경을 검증할 수단. 기본 경로가 `C:\consolord`로 나가고 공격 1프레임/민머리만 검증하는 현 상태는 개선 가치가 큼. | `cmd/basemotionproof/main.go` 기본값 상대경로 `proof/base02-motions`(또는 명시 플래그 필수화), `base_proof.go:proofPoses`에 공격 4키/방향 또는 `suite.go` 이식, 72px 축소 행 추가(선택) | **S** (경로만 S, 매트릭스/GIF 포함 S~M) |
| **P2** | Hurt(피격) 모션 연결 | 현재 Hurt는 클립만 있고 solver 무반응 + 트리거 0 → 죽은 코드. 다만 전투가 `CombatAttack()` 안에서 `enemyTurn`까지 동기 처리(`internal/game/combat.go:35-63`, `146-163`)라 피격 연출을 넣으려면 공격/피격 연출 순서 설계가 필요. | `body_pose.go`에 `MotionHurt` 반동 추가(wp7 diff 이식), `app.go` 전투 입력 블록(`app.go:738-793`)에서 플레이어 HP 감소 감지 후 Hurt 트리거(또는 `enemyTurn` 이벤트화). 공격 모션과 겹치지 않게 지연/큐 필요 | **M** (솔버 S + 트리거/턴 연출 S~M) |
| **P2** | 플레이어 Talk/상호작용 모션, NPC Talk 바디 반응 | 분위기 개선용. NPC Talk은 rig만으로도 ambient 수준은 됨. 플레이어는 대화 시 Idle 유지가 어색하지 않음. | `body_pose.go` Talk head nod(단, `TalkClip.Rig.Head`와 중복 주의), `app.go:602-608`/`634-643`에서 플레이어도 짧은 Talk 트리거(선택), 상호작용(문/좌석/제작) 전용 모션은 별도 스펙 필요 | **S~M** |
| **P2** | Bow/Pull/Supine의 게임플레이 활용 | 현재 base 전용 샌드박스. 궁수 전투에 활시위 모션을 넣는 것은 전투 FX/클래스 설계와 얽혀 범위가 커짐. | `app.go:2479-2540` 궁수 FX와 `MotionBow` 연동(선택), 기존 base 키 유지 | **M~L** (권장 보류) |

### 4-3. 하지 말아도 되는 것

- `internal/gfx/assets/sprites/classes/base_attack_*.png` 재도입, `base_sheet.go`/`asset_generator.go` 부활 — 현재 base는 procedural 렌더(`base_model.go`, `preview_cpu.go:116-119`)이며 디렉터리 자체가 없다.
- `wp7-motion` 워크트리를 통째로 merge/cherry-pick — 미커밋이고 옛 조상 기준이며 30개 중 상당수가 레거시 파일이다.
- `preview_cpu.go`의 `skeletonHeadDelta` 치환 훅 이식 — 현재 main은 pose별 레이어 재렌더 + `HeadAnchorDeltaForPose` 구조라 이중 이동 위험.
- Walk/Run/Idle/Sit/NPC 모션 재작성, 새 `MotionState` 추가, 전신 골격 애니메이션 시스템 도입.
- 새 무기/방패 PNG 제작 — 기존 `paperdoll/weapon/*.png`를 `weapon_rig.go`로 회전/이동하면 충분.
- `MotionHurt` 트리거 없이 solver만 먼저 이식해 "구현 완료"로 표기 — 죽은 코드가 된다.
- `docs/REFACTORING_WORKPLAN.md`의 WP-7 완료 체크를 지금 시점에 `[x]`로 바꾸기 — 실제 이식 후로 미루고, 이 문서를 근거로 상태를 정직하게 갱신.
- proof PNG/GIF 산출물 커밋(`/proof/`는 `.gitignore` 대상).

---

## 5. 권장 다음 액션 (오너 결정용)

1. **(권장, P1) 공격 모션만 경량 개발 — "재개발"이 아니라 "무기 스윙 + follow 키 보강"**
   - 타이밍(20틱/FX 정렬)과 3단계 바디 런지는 이미 있으므로 유지하고, `attack_motion.go`의 4키 phase(240/470/600/820)와 `weapon_rig.go`의 grip/rotation만 현재 `main` 구조에 수동 이식.
   - 결과물: 기사/상인 무기가 손을 따라 회전·스윙하고, windup→strike→follow→recover 4단계가 72px에서도 읽힘. 예상 **M (반나절~1일)**.
   - 결정 포인트: 4방향 전부 vs 전투에서 실제로 보이는 동쪽(`DirRight`) 우선. `attack_motion.go`는 이미 4방향을 다루므로 이식 자체는 동일 비용.
2. **(권장, P1) `cmd/basemotionproof` 정리**
   - 기본 출력 경로를 `C:\consolord` 하드코딩에서 상대경로 `proof/base02-motions`(또는 `-out` 필수)로 변경.
   - 공격 4키 스트립(최소 east/south, 가능하면 4방향), Hurt/Talk 행, 72px 축소 행을 추가하거나 `wp7-motion`의 `suite.go`/`font.go`를 이식(베이크 안내 제거). 예상 **S~M**.
   - 결정 포인트: "실시간" 검증을 대화형 뷰어로 만들지, 정적 매트릭스/GIF로 충분한지. 현재 요구 수준이면 정적 매트릭스+GIF로 충분.
3. **(선택, P2) Hurt/상호작용은 설계 결정 후 진행**
   - Hurt를 살리려면 ① `body_pose.go`에 반동 solver 추가 + ② 전투 턴 연출에서 플레이어 피격 시점을 정의(공격 FX 20틱 후 피격 모션? 현재는 `CombatAttack` 내부에서 `enemyTurn`이 즉시 끝남)해야 한다. 턴 연출 변경이 부담되면 Hurt는 **보류**하고 WP-7 문서에 "검토 완료·보류"로 남기는 것을 권장.
   - 플레이어 Talk/상호작용 모션은 우선순위 낮음(현재 NPC Talk/Idle만으로 분위기 유지). 필요 시 P2에서 S~M.

---

## 부록: 현재 `main` 공격/Hurt/Talk solver 측정값

임시 테스트(커밋 안 함)로 `solveBody`/`project`를 직접 호출해 얻은 값. 좌표는 64×80 논리 캔버스 기준이며 캔버스 px = 논리×2, 72px 화면 px ≈ 논리×0.9.

### 공격 (`MotionAttack`, DirRight 기준)

| phase(‰) | tick(≈) | tilt(rad) | hip.z | head(x,y) | fist1(x,y) | 해석 |
| ---: | ---: | ---: | ---: | ---: | ---: | --- |
| 0 | 0 | +0.000 | 0.00 | (32,26) | (33,57) | rest |
| 80 | 1.6 | -0.019 | -0.28 | (31,27) | (32,54) | windup 시작 |
| 160 | 3.2 | -0.060 | -0.90 | (29,27) | (29,48) | windup |
| 240 | 4.8 | -0.101 | -1.52 | (27,28) | (26,41) | windup 정점 |
| 320 | 6.4 | -0.093 | -1.47 | (28,28) | (26,39) | hold |
| 400 | 8.0 | +0.060 | +0.45 | (34,28) | (35,42) | strike 전환 |
| 470 | 9.4 | +0.200 | +2.20 | (40,29) | (44,46) | strike |
| 540 | 10.8 | +0.240 | +2.70 | (42,29) | (48,48) | strike 정점 |
| 600 | 12.0 | +0.240 | +2.70 | (42,29) | (48,48) | hold(동일 포즈) |
| 680 | 13.6 | +0.222 | +2.48 | (41,29) | (47,48) | recover 시작 |
| 760 | 15.2 | +0.157 | +1.71 | (38,28) | (44,49) | recover |
| 820 | 16.4 | +0.102 | +1.09 | (36,28) | (41,52) | recover |
| 920 | 18.4 | +0.024 | +0.26 | (33,27) | (35,56) | 거의 복귀 |
| 1000 | 20 | +0.000 | 0.00 | (32,26) | (33,57) | rest |

- windup(`0~320‰`) → strike+hold(`320~630‰`) → recover(`630~1000‰`)의 3단계. follow-through 전용 키와 그 이후의 별도 포즈는 없다.
- 좌우(동/서) 기준 머리 이동은 논리 10px(화면 약 9px)로 72px에서도 보이지만, 무기 레이어는 `Rig.Weapon` 기준 캔버스 9px(화면 약 4px) 평행이동뿐이고 회전하지 않는다.

### Hurt / Talk (현재 `main`)

| 상태 | phase | tilt | hip | head(x,y) | 비고 |
| --- | ---: | ---: | --- | ---: | --- |
| MotionHurt | 0/250/500/750 | +0.000 | (0,16.5,0) | (32,26) | idle과 완전 동일(바디 무반응) |
| MotionTalk | 0/250/500/750 | +0.000 | (0,16.5,0) | (32,26) | idle과 완전 동일(바디 무반응) |
| MotionIdle | 0 | +0.000 | (0,16.5,0) | (32,26) | 기준 |

- `MotionHurt`/`MotionTalk`는 클립의 rig 오프셋(`motion.go:181-214`)만 Paper-Doll 오버레이에 전달되고, base procedural 바디(`baseFrame`)는 전혀 변하지 않는다.
