# Blood 전면 포팅 Wave 1 — Workstream A (Core: Data/World/NPC/Combat/Quests/Save)

기준 worktree: `blood-core` (로컬 main `3612de6`에서 분기, Go 코드/테스트 무수정)

## 1. 모듈/파일

신규:
- `blood/world.blood` — ASCII 타일맵 파싱(4개 도시 town/wilds + tavern/chapel), base terrain 추론, solid/zone solid, 5x3 건물 footprint, 이동/계단/문/출구/도시 간 이동, day/clock/hunger tick, 좌석(Seat) 파생/점유/Sit/Stand/NearbySeat, 시설 스캔, 여관 휴식/식사, Chapel 기도/치료.
- `blood/npc.blood` — NPC 스케줄 시간 파서/범위 매칭/time-of-day/dialogue set 선택, 로스터 런타임 배치·시그니처 동기화·patrol, 2타일 Chebyshev NPC 탐지(카운터 건너 대화 포함), interaction 우선순위(NPC > 인접 시설 > 2타일 시설 > 좌석), 대화 진행/종료, 시설 서비스 resolver + canonical fallback(tavern/market/chapel/quests/board/travel).
- `blood/quests.blood` — 도시 퀘스트 목록, 수락/완료 진행, hunt/deliver 판정, 보상 지급.
- `blood/save.blood` — JSON 저장/불러오기(문서 06 SaveSnapshot 스키마 호환 + additive `settings`/`world` 섹션으로 위치/방향/화면/대화/좌석 점유/NPC 상태/lang/mute 보존), legacy save 관용 처리(day_minutes fallback, head_id backfill, city id migration).
- `blood/core_harness.blood` — golden fixture 실행 하네스(이동 2종 + rules 47), 결과 JSON 생성, CLI `--simulate` 시나리오.
- `blood/core_tests.blood` — 신규 Blood 테스트 11개(데이터/지도/좌석/헝거/휴식/NPC/대화/시설/퀘스트/전투/경제/저장/golden).

수정:
- `blood/data.blood` — `npcs.yaml`, `npc_roster.yaml`, `equipment_bindings.yaml`, `equipment_recipes.yaml` 파서 추가. NPC 타입/스케줄/서비스/대화/대화세트, 바인딩(outfits/aliases), 레시피(base+variant 44개 확장) 파싱.
- `blood/game.blood` — Go `math/rand` `rngSource` 동일 스트림 구현(607-word cooked table 포함, Int31n/Int63n/Float64/Perm), Engine에 월드/NPC/좌석/대화/save 상태 필드 추가, buy/sell/eat/equip/hear_rumor/전투 치유/전투 맵 복원/패배 맵 재로드/new_engine 맵 로드.
- `blood/embedded.blood`, `blood/gen_embed.mjs` — 전체 data YAML 9개 + locale 2개 + committed golden JSON 4개(tavern/town/catalog_rules/catalog_export) 임베드. 기존 export 함수 유지.
- `blood/main.blood` — additive flag `--golden-out <dir>` (3종 결과 JSON 생성), `--simulate` (상태 시뮬레이션 출력). 기존 기본 CLI 동작 유지.
- `blood/port_tests.blood` — 현재 맵 크기(60x28)에 맞게 오래된 2개 단언만 수정(54x28→60x28, 864x448→960x448).

## 2. 데이터 경로 선택

- `catalog_export.json` 대신 **YAML 직접 임베드** 선택: `gen_embed.mjs`가 `internal/data/*.yaml`(classes/items/monsters/world/quests/npcs/npc_roster/equipment_bindings/equipment_recipes)와 `internal/i18n/locales/{ko,en}.yaml`을 `blood/embedded.blood` 문자열로 코드젠.
- `catalog_export.json`은 테스트에서 ground truth로 파싱해 모든 ID/개수 비교(items 43, classes 5, cities 4, monsters 9, quests 8, npcs 4, roster 12, recipes 44, bindings outfits 11/back aliases 3/weapon alias 1).
- golden fixture JSON도 정적 임베드하여 Blood 테스트는 Go 호출 없이 자립 실행. Go verifier는 증거 생성 시에만 외부 실행(임시 oracle).
- `gen_embed.mjs`는 Go가 아니라 저장소 내 커밋된 정적 YAML/JSON만 읽음(결정적). 런타임/빌드/테스트에 Go 의존 없음.

## 3. Golden Parity 결과

- `tavern_movement_cases`: **11/11**, 0 failures
- `town_movement_cases`: **1/1**, 0 failures
- `catalog_rules_cases`: **47/47**, 0 failures
- Go verifier 로그: `proof/blood-core/verify.log` (각 exit=0), 결과 JSON: `proof/blood-core/golden/`.
- RNG 패리티: Go `math/rand.NewSource(seed)` 스트림을 Blood에서 동일 재현(전투 스킬/적 턴/시세 갱신/floating loot 포함) → catalog rules 47케이스 exact match.

## 4. 테스트/검증

- `blood check` → ok (`proof/blood-core/check.log`)
- `blood test --engine vm` → **23/23** (`proof/blood-core/test_vm.log`)
- `blood test --engine native` → **23/23** (`proof/blood-core/test_native.log`)
- `blood build -o consolord.exe` → ok (`proof/blood-core/build.log`)
- `consolord.exe --golden-out proof/blood-core/golden --out proof/blood-core/town.png` (`golden_run.log`)
- `consolord.exe --simulate` (`simulate.log`)
- `go test ./...` → green (`go_test.log`)
- 신규 테스트: 데이터(카탈로그/export 비교), 지도/충돌/footprint, 좌석(20 chairs/24 pews) Sit/Stand, hunger tick 14/8 step + rest/eat, NPC 로스터/스케줄/patrol/대화세트, 상호작용 우선순위/카운터 건너 대화/legacy N/시설 resolver, 퀘스트 hunt/deliver, 전투 defend/heal/defeat/map victory/drop/shop, save roundtrip+determinism+legacy tolerance, golden harness 결과 11/1/47.

## 5. 알려진 갭 (다음 wave)

- 장비 레시피의 gear token ramp 해석(`internal/data/gear_tokens.go`, 토큰→3색 ramp)은 미이식: 레시피의 토큰 문자열/명시적 ramp/메타데이터/material/pattern/folds/wear/trims/variant는 파싱하나 토큰 lookup으로 ramp를 채우지는 않음(렌더/에셋 wave에서 필요).
- NPC 외형/초상/override/variants/avatar preset 해석(`NpcAvatarOverride`, `NpcPortraitSpec`, `NpcPresets`, `ResolveNpcSpec`)과 플레이어 Avatar 저장은 미구현: save JSON은 스키마 호환용 빈 avatar 객체를 쓰고 load는 avatar 필드를 무시(시각 상태는 render/UI worker 소유).
- `StepMonsters` 야생 몬스터 AI 이동 및 in-game 실시간 시간/입력 루프, UI 화면/렌더/애니메이션/오디오는 본 workstream 범위 밖.
- `catalog_rules_cases`/movement 외 확장 fixture(`town_interaction_cases`, `rules_cases_extended`)는 본 worktree 기준 main에 아직 없어 미포함(다음 wave에서 하네스 확장 필요).
- `port_tests.blood`의 기존 맵 크기 단언 2개만 현재 데이터에 맞게 수정(공유 파일 최소 수정).
- 공유 파일(`embedded.blood`, `main.blood`, `port_tests.blood`)은 다른 worker와 merge 충돌 가능: `embedded.blood`는 `node blood/gen_embed.mjs`로 재생성, `main.blood`는 `--golden-out`/`--simulate` additive 블록만 유지.
