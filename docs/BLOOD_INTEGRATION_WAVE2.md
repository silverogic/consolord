# Blood 풀 포트 Wave 2 — 통합 · 플레이 가능한 게임 루프

- 작성: 2027-01-02
- 기준: `main@0abe77f` (wave-1 Blood 코어/렌더/UI 병합본)에서 분기한 통합 워크트리
- 담당: `blood/ui_screens.blood`, `blood/ui_wasm.blood`, `blood/render_scene.blood`, `blood/web/**`,
  `blood/input.blood`, `blood/main.blood`, `blood/core_harness.blood`, `blood/rules_extended.blood`,
  `blood/save.blood`, `blood/game.blood`, `blood/core_tests.blood`, `blood/ui_tests.blood`, `blood/embedded.blood`
- Go 코드/테스트는 수정하지 않았고, Go는 포트 중 골든 검증 oracle로만 실행했다. Blood 빌드/테스트/런타임은 Go 없이 자기완결이다.

---

## 1. 무엇이 플레이 가능한가

브라우저(WASM)에서 **생성 → 마을 탐험 → 문으로 선술집/예배당 진입 → NPC 대화 → 좌석 앉기 → 시장 거래 → 퀘스트 →
야생 진입 → 몬스터 전투(공격/스킬/방어/회복/도주, 승리/레벨업) → 저장/불러오기**가 모두 실제 코어 엔진 상태와
실제 렌더러/UI로 동작한다.

- **상태 배선**: `UiState`가 `consolord.game.Engine`을 authoritative 상태로 보유한다. 기존 UI 모델 스텁(가짜 체력/골드/
  전투/퀘스트/시장/세이브)은 제거했고, 렌더러가 읽는 필드는 `UiState.sync_engine()`이 엔진에서 투영한다.
  - 생성: 직업/이름 선택 → `consolord.game.new_engine(cat, bundle, name, class_id, 42)`
  - 탐험: WASD/방향키 → `Engine.facing` 갱신 + `Engine.step_move`; 도어/시설/NPC/좌석 상호작용은
    `resolve_explore_interaction`(2타일 NPC > 인접 시설/문 > 2타일 시설) 후 `Engine.interact`/`nearby_seat`/`sit`/`stand_up`.
  - 대화: 실제 `Engine.active_npc_id`/`dialogue_idx`/`current_dialogues()`(시간대 스케줄 포함) 사용.
  - 전투: `Engine.combat_attack/combat_skill/combat_defend/combat_use_healing_item/combat_flee` 및 코어 로그.
  - 인벤토리/장비: `equip_from_inventory`/`unequip_slot`; 소비: `eat_item`.
  - 선술집: `eat_item(..., true)`, `rest_at_tavern`, `hear_rumor`.
  - 시장: `market_items`, `buy_price/sell_price/market_tag`, `buy_item/sell_item`.
  - 예배당: `chapel_pray`, `chapel_heal`.
  - 게시판: `city_quests`, `interact_quest`(수락/완료).
  - 세이브: `Engine.save_to_json` + `consolord.save.load_save_opt` (`F5` 저장 / `F9` 불러오기, ESC 메뉴 저장/불러오기).
  - F2 언어 토글은 UI 번들 + 엔진 번들을 함께 전환하고, F8 뮤트는 `AudioState`와 `engine.mute`를 함께 갱신한다.
- **화면**: `creation(0)`, `explore(1)`, `combat(2)`, `inventory(3)`, `tavern(4)`, `market(5)`,
  `chapel(6)`, `board(7)`, `pause(8)`, `dialogue(9)`.
- **편의 단축키**(실제 엔진 메서드를 호출): `T` 선술집 진입/메뉴, `C` 예배당 진입, `M` 시장(마을), `B` 게시판(마을),
  `F` 현재 마을 몬스터와 전투 시작, `G` 야생↔마을. 실제 도어/시설 앞 `E` 상호작용과 좌석 앉기는 별도로 동작한다.

## 2. 렌더링 통합

- 새 브리지: `render_scene.render_outdoor_ui(...)` / `render_scene.render_interior_ui(...)`.
  - 실외: 타일/대각선 벽/건물/소품/tree + Y-sort + 시간대 틴트(아침/낮/저녁/밤) + NPC/플레이어 액터 + 모트.
  - 실내: 선술집/예배당 셸 + 가구 Y-sort + 플레이어/주인/주교 액터. 카메라는 엔진 플레이어 타일을 중심으로 `camera_center`.
  - 표시용 도시 에셋은 현재 Alderbury 서브셋을 사용하되, 다른 도시(Eisenberg/Bruges/Winchester)의 실제 맵 행도 렌더링된다.
  - 야생은 실제 `Engine.zone == "wilds"` 맵을 렌더링한다.
- `UiState.ensure_scene()`이 화면/구역/도시/플레이어 좌표/방향/직업/시간대 키로 1280×720 RGBA 씬 프레임을 캐시한다.
  이동/문 전환/화면 전환/시간 변화 시에만 재렌더링하고, 매 틱은 불투명 1:1 복사 후 UI를 오버레이한다.
- 모든 화면이 실제 RGBA 배경(씬) 위에 그려진다: creation/explore/dialogue/combat/inventory/market/board/chapel/tavern/pause.
  던전/전투/인벤토리는 씬 + 딤 오버레이, 선술집/예배당은 실내 씬을 좌측에 노출하는 패널 레이아웃.
- 플레이어 스프라이트: `player_knight_down` 및 **BALD 변형**(클래스 `base` = "Bald, grey shorts, barefoot":
  `characters/player_bald_down`). 생성 화면의 `1`번 클래스/모험가 미리보기와 탐험 씬 모두 벌드 외형으로 표시된다.
- NPC 스프라이트: 엔진 `npc_states`(시간대 스케줄 위치/방향)에서 선술집 주인/상인/농부/주교를 방출한다.

## 3. 오디오 · 입력

- 화면/구역별 BGM: creation(선택 트랙, T로 9종 순환), 마을(도시별 town/eisenberg/bruges/winchester),
  tavern, chapel, wilds, combat, inventory/dialogue/pause는 현재 구역 유지.
- SFX: 발걸음(석재/풀, 좌우 교대), 문, 클릭, 코인, 식사, 공격, 스킬, 피격, 승리, 방어. F8 뮤트는 호스트 WebAudio gain=0 + 소스 정지,
  해제 시 동일 트랙 재개.
- 키보드: `input.blood`에 `K_F5`/`K_F9` 비트 추가, `host.js` KEYMAP에 F5/F9 매핑. 실제 CDP 키 이벤트 38단계 증명.
- WASM ABI 추가: `bd_state_int(handle, field)`(좌표/구역/골드/HP/레벨/전투/좌석/세이브 등 증명용),
  `bd_save_now`, `bd_load_now`; 기존 `bd_new/bd_set_lang/bd_set_screen/bd_tick/bd_audio_pop/...` 유지.

## 4. 실행 방법

```powershell
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
cd blood
blood check
blood test --engine vm          # 48/48
blood test --engine native      # 48/48
blood build -o dist\consolord.exe
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm
cd ..
node blood/serve.mjs --port 8765   # 또는 node blood/web/serve.mjs --port 8765
# 브라우저: http://127.0.0.1:8765/?screen=creation&lang=ko
```

증명 재생성(Chrome headless + Node):

```powershell
node blood/web/tools/proof_integrate.mjs --out proof/blood-integrate
```

골든 결과 재생성(네이티브 하네스) 및 Go verifier(oracle, 포트 중에만):

```powershell
cd blood; .\dist\consolord.exe --golden-out ..\proof\blood-integrate\golden; cd ..
go run ./docs/BLOOD_PORT_SPECS/golden/verify -fixture docs/BLOOD_PORT_SPECS/golden/rules_cases_extended.json -results proof/blood-integrate/golden/blood_rules_extended_results.json
```

## 5. 컨트롤

| 키 | 동작 |
|---|---|
| `WASD` / 방향키 | 이동(코어 `step_move`, 벽/건물/NPC 충돌, 도어 전환), 메뉴 커서 |
| `E` / `Enter` / `Space` | 상호작용(NPC 대화 > 시설/문 > 좌석), 대화 진행, 확인, 전투 승리 후 탐험 복귀 |
| `Esc` | 대화 닫기, 메뉴/시설 화면 닫기, 탐험에서 일시정지 메뉴, 좌석에서 일어나기(E) |
| `1-5` | 생성 직업 선택, 전투 행동(공격/스킬/방어/회복/도주), 선술집 음식, 예배당 기도/치유 |
| `I`/`Tab` | 인벤토리/장비 (Tab 슬롯↔가방, Q/E 회전, Enter 장착/사용, U 해제) |
| `M` / `T` / `C` / `B` | 시장 / 선술집 / 예배당 / 게시판 |
| `F` / `G` | 전투 시작(디버그 편의) / 야생↔마을 |
| `F2` / `F8` | KO↔EN / 뮤트 |
| `F5` / `F9` | 빠른 저장 / 불러오기 (WASM은 세션 내 메모리 저장, 네이티브는 동일 로직) |

## 6. 패리티 결과

| fixture | cases | Go verifier | Blood-native deep compare |
|---|---:|---:|---|
| `tavern_movement_cases.json` | 11 | 0 failures | pass |
| `town_movement_cases.json` | 1 | 0 failures | pass |
| `catalog_rules_cases.json` | 47 | 0 failures | pass |
| `town_interaction_cases.json` (v2) | 35 | 0 failures | pass |
| `rules_cases_extended.json` (v2) | 17 | 0 failures | pass |
| **합계** | **111** | **111/111** | **111/111** |

- v2로 추가된 `town_interaction_cases`(다도시 이동/문/대화/좌석/시설/대각선 벽 35)와
  `rules_cases_extended`(전투 스크립트 9, 슬라임 그라인드 레벨업, 시장 가격 2, 거래 2, 퀘스트 2, 세이브 왕복 1 = 17)를
  `blood/embedded.blood`에 임베드하고 `core_harness.run_town_interaction_results` + `rules_extended.run_rules_extended_results`로 실행한다.
- Go `fmt`의 `msg.skill_hit` 인자 타입 불일치 출력(`%!d(string=...)`)까지 oracle과 동일하게 재현했다(영어 한정; 한국어 템플릿은 타입이 맞음).
- Go `rules_cases_extended`의 그라인드 `post.inventory` 맵 공유(마지막 인벤토리가 모든 전투 스냅샷에 반영)와 빈 로그 `null`도 픽스처 형태에 맞췄다.
- Blood-native 검증: `core_tests.blood`의 `json_nodes_equal`/`verify_golden_results`가 5개 픽스처 111 케이스의 `expected`와
  결과 JSON을 필드 단위로 전수 비교한다(Go 없이 `blood test`에서 실행).
- `blood test --engine vm` 48/48, `--engine native` 48/48.
- Go 코드/테스트는 미수정.

## 7. 증명 산출물 (`proof/blood-integrate/`)

- `screens/` 26장 (1280×720 PNG):
  - 필수 8종 × ko/en: `creation`, `explore_town`, `tavern`, `dialogue`, `combat`, `inventory`, `market`, `chapel`
  - 추가: `board`, `pause`, `wilds` (ko/en), `creation_bald`/`explore_bald` (ko/en) — BALD 캐릭터 변형 증명
- `input_proof.json`: 실제 CDP 키 이벤트 38/38 단계 통과(이름 편집/타이핑/백스페이스, 벌드 클래스 선택, 시작,
  마을→선술집 문 이동, 카운터 건너 주인 대화/페이지/닫기, 선술집 메뉴, 야생, 전투 방어/회복/스킬/공격/승리, 시장 구매/판매,
  예배당 기도/치유/출구, 게시판, 인벤토리, 일시정지 저장, 이동 후 F9 복원, F2/F8).
- `audio_proof.json`: BGM 전환 12회(select→town→eisenberg→town→wilds→town→tavern→chapel→town→combat→town→tavern),
  21개 파일 디코드, SFX 8종(click/door/eat/skill/victory/coin/attack/hit) 21회, F8 뮤트(gain 0/소스 정지)→해제(gain 1/재개), RMS 샘플 59.
- `metrics.json`: WASM 3,283,949 B, 네이티브 exe 4,165,120 B, 첫 프레임 212.6 ms(모듈 21.3, 아틀라스 24.8, 이미지 26.9,
  오디오 디코드 58.4 ms), 틱 평균 12.33 ms / p95 13.4 ms / max 44 ms(1280×720 헤드리스), 아틀라스 3 faces 216,674 B(decode ~10 ms),
  오디오 21 파일 3,980,066 B, 스크린샷 26장.
- `golden/`: 5개 결과 JSON + Go verifier 로그(`verify_*.log`, 모두 0 failures), `golden_run.log`.
- 빌드/테스트 로그: `check.log`, `test_vm.log`, `test_native.log`, `build_native.log`, `build_wasm.log`.

## 8. 남은 격차

- 캐릭터 걷기/달리기/facing 모션(29 strips)과 종이인형 장비 조합 렌더링은 아직 정지 스틸(72px) 기반이다.
- 야생 맵의 몬스터 기호는 렌더러가 맵 엔티티로 그리지 않는다(전투 진입/코어 상태는 정상 동작).
- Alderbury 외 도시는 실제 맵/충돌/전환/경제가 동작하지만 건물/소품 스프라이트는 Alderbury 에셋 서브셋을 재사용한다.
- 전투/인벤토리 배경은 실제 씬 + 딤 오버레이이며 전투 전용 아레나 배경/스프라이트 애니메이션은 아니다.
- WASM 세이브는 세션 메모리(`saved_json`)에 보관된다(브라우저 재시작 후 영속화는 localStorage/OPFS 연동 필요).
- 네이티브 빌드는 오디오 출력 장치 백엔드가 없어 `AudioState`/명령 큐만 동작한다.
- 아틀라스 밖 임의 한글 음절은 `?` 폴백(기존 wave-1 한계 유지).
- UI 레이아웃은 1280×720 재배치이며 Go 1600×900 픽셀 동등성은 아니다.
- Go verifier는 proof 재생성 시에만 사용했고 Blood 빌드/테스트/런타임 의존은 없다.

## 9. 변경 파일 요약

- 통합: `blood/ui_screens.blood`(엔진 권위 상태, 화면 로직, 씬 캐시/배경, 대화 UI), `blood/ui_wasm.blood`(state/debug/quick save exports)
- 렌더: `blood/render_scene.blood`(`render_outdoor_ui`, `render_interior_ui`)
- 코어/하네스: `blood/game.blood`(Go 호환 스킬 로그), `blood/save.blood`(`load_save_opt`), `blood/input.blood`(F5/F9),
  `blood/core_harness.blood`(city 필드 + town_interaction), `blood/rules_extended.blood`(신규 v2 러너), `blood/main.blood`(golden-out 확장),
  `blood/gen_embed.mjs` + `blood/embedded.blood`(v2 픽스처 임베드)
- 테스트: `blood/core_tests.blood`(111 케이스 Blood-native 전수 비교), `blood/ui_tests.blood`(엔진 연동 통합 흐름)
- 웹: `blood/web/host.js`(F5/F9, dialogue, state 헬퍼), `blood/web/index.html`, `blood/web/serve.mjs`, `blood/web/README.md`,
  `blood/web/tools/proof_integrate.mjs`
- 문서/증명: `docs/BLOOD_INTEGRATION_WAVE2.md`, `proof/blood-integrate/**`
