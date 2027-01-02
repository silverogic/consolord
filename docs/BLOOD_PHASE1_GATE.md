# Blood 포팅 Phase 1A 게이트 보고서 — 골든 패리티 하네스 + 한글 텍스트/오디오 프로브

- **작업일**: 2026-01-02 (KST)
- **기준 커밋**: 로컬 `main` `7aa9c22`에서 분기한 격리 워크트리(`silverogic/blood-phase1`)
- **프로젝트**: `blood-phase1/` (독립 Blood 0.0.30 패키지, Go 코드/테스트 무수정)
- **프루프 산출물**: `proof/blood-phase1/` (`.gitignore` 대상 — `build.ps1` + `run_browser_probe.mjs`로 재생성)
- **소유자 지침 반영**: Blood 빌드·테스트·실행은 **Go에 의존하지 않음**(모든 데이터·아틀라스·생성 결과를 `blood-phase1/`에 커밋). `tools/verify_golden.ps1`의 `go run`은 **임시 골든 oracle 검증 전용**(Go 제거 시 삭제).

---

## 1. 결론 요약

| 게이트 항목 | 결과 | 근거 |
|---|---|---|
| 이동/충돌 골든 패리티 | **11 / 11 통과 (0 failures)** | `blood_movement_results.json` + Go verifier 로그 (`golden_verifier_log.txt`, exit 0) |
| 카탈로그 규칙 골든 패리티 | **47 / 47 통과 (0 failures)** | `blood_catalog_results.json` + Go verifier 로그 (exit 0) |
| 한글 텍스트 렌더링 | **동작.** 게임 폰트(`font.otf`) 오프라인 비트맵 아틀라스 2종(16px/32px, 587 글리프) → Blood `image.decode_into` → 1600×900 프레임버퍼 blit. 헤드리스 Chrome 스크린샷에서 대화/역할/메뉴/HUD/72px·240px 컨텍스트 한글 모두 육안 판독 가능 | `korean_text_screenshot.png`, `metrics.json` |
| 오디오 | **동작.** Blood가 `sound.go` 공식으로 22050 Hz 16-bit stereo PCM 합성(선술집 BGM 8.16s + SFX 7종) → JS WebAudio `AudioBufferSourceNode(loop=true)` 재생 + 음소거 토글. 루프 경계 1회 통과, 무음 갭 없음 | `audio_probe_log.txt`, `audio_probe.html`, `metrics.json`, `audio/probe_*.wav` |
| Blood 품질 | `blood check` 통과, `blood test` **8/8**, `blood lint` **0 findings** | `build.ps1` 로그 |
| 빌드 | WASM cdylib **891,531 B** (import 0), 네이티브 exe **438,272 B** | `build.ps1` |
| Go 회귀 | `go test ./...` 그린 (Go 코드 무수정) | §6 |

**게이트 판정: Phase 1B 진행 권고(조건부).** 골든 패리티 100%, 한글·오디오 모두 실용적 대안이 실측으로 확인됐습니다. 단, 아래 §7의 데이터/렌더/오디오 범위는 Phase 1B에서 추가 이식이 필요합니다.

---

## 2. 이동/충돌 골든 패리티 (11/11)

### 2.1 구현 범위 (`blood-phase1/movement.blood`, `golden_move.blood`)

`docs/BLOOD_PORT_SPECS/golden/tavern_movement_cases.json`을 `assets/`에 원본 그대로 복사해 두고, Blood가 직접 파싱(`std.json.Value`)해 각 케이스의 `setup`/`start`/`steps`를 재생한 뒤 `results.json` 스키마로 출력합니다. (`expected`는 읽지 않고 계산만 합니다.)

이식한 Go 규칙:
- 타일맵: 픽스처 `map.rows` 동적 파싱(14×35, 후행 공백 유지), `@`→`.`/스폰 처리.
- 충돌: `isSolidTile` 전역 34문자 + `isSolidTileInZone`의 tavern `K`(및 chapel `B`/`T`), `isBlockedByBuildingWall`(town 5×3 건물 풋프린트, `T`/`A`/`F`/`D`/`H`), NPC 점유.
- 이동/트리거: 1칸 이동, `K`→`ScreenTavern`, `R`→`RestAtTavern`(20G, HP/기력 회복, day+1, 07:00), `<`→`ReturnToTown`(Alderbury town 28×60 맵 로드 후 `T` 문 아래 (16,9) 배치).
- NPC: `tavern_keeper_alderbury` 스케줄(06–18시 (10,2) 3줄 대사, 야간 (11,2) 2줄), Chebyshev 2 대화, 대화 중 이동 잠금/대화 진행/닫기.
- 상호작용 우선순위: NearbyNPC(Chebyshev≤2) → AdjacentFacility(≤1) → NearbyFacility(≤2) → NearbySeat 자동 앉기.
- 좌석: 맵의 `h`에서 `Seat` 파생(인접 `t`/`K` 방향), `CanSit`(Chebyshev≤2·비점유·explore), `Sit`/`StandUp`, `NearbySeat`(전방 우선, 점수·ID 타이브레이크), 앉은 중 이동/상호작용 시 `seated_stand`.
- 상태 스냅샷: x,y,zone,screen,sitting/seat_id,day,minutes,gold,hp,stamina,facing,moved,blocked,note(전체 note 어휘).
- `RestAtTavern`/대화 등은 케이스의 `class_id`(기사: HP120/기력90/골드60)로 초기화합니다.

### 2.2 검증 명령 · 결과

```sh
go run ./docs/BLOOD_PORT_SPECS/golden/verify \
  -fixture docs/BLOOD_PORT_SPECS/golden/tavern_movement_cases.json \
  -results proof/blood-phase1/blood_movement_results.json
```

```
ok   tavern_spawn_walk_open_floor
ok   tavern_table_chair_blocked
ok   tavern_bar_counter_K_solid
ok   tavern_keeper_dialogue_across_counter
ok   tavern_counter_screen_via_K
ok   tavern_sit_stand_chair
ok   tavern_side_room_and_bed_rest
ok   tavern_partition_wall_blocked
ok   tavern_exit_return_town
ok   tavern_planter_f_walkable
ok   tavern_props_blocked
tavern_movement_cases: 11 cases, 0 failures
```

전체 로그: `proof/blood-phase1/golden_verifier_log.txt` (movement/catalog 둘 다 `exit=0`).

---

## 3. 카탈로그 규칙 골든 패리티 (47/47)

### 3.1 구현 범위 (`rules_data.blood`, `golden_catalog.blood`, `go_rand.blood`)

- `classes.yaml` 5클래스: 스탯/기본 HP·기력/시작 골드, 무기·방어구 fit 표(누락 키 fallback), 스킬 정의(`stamina_cost`, `multiplier`, `ignore_def`, `def_boost`, `magic`).
- `items.yaml` 무기/방어구 11종: `atk`/`def`/`wclass`/`aclass`/`magic`.
- `PlayerATK()`/`PlayerDEF()`: 클래스 기본항(`STR`, mage `INT`, archer `(AGI+STR)/2`, `VIT/2`), 무기 ATK fit·방어구 DEF fit 반올림.
- 반올림: Go `math.Round`(half away from zero)를 `std.f64.floor(v+0.5)`로 구현 — Blood `std.f64.round`는 ties-to-even이라 골든과 불일치(수정 완료).
- `CombatSkill()` 게이트 순서: 마법 스킬 + 비마법 무기 → `magic_weapon_required`(스태미나/턴 소모 없음) → 스태미나 부족 → 성공.
- 스킬 효과: `effect_mult=(0.5+0.5·clamp01(wfit))·(0.75+0.25·clamp01(afit))`, `def_boost=round(def_boost·effect_mult)`, `raw=round(PlayerATK·multiplier·effect_mult)`, `dmg=max(2, raw-def)`, `misfit_logged`, `fx_kind`(`AttackFXKindFor`).
- 적 턴: dodge 확률(`0.04+AGI·0.012`) → `Float64()` → `Intn(3)` → `max(1, raw-PlayerDEF(temp_def_buff 포함))`.
- **Go `math/rand` 비트 단위 재현**: `go_rand.blood`에 `rngCooked[607]` 표와 `seedrand`/`rngSource`(tap/feed, `Int31n`/`Int63n`/`Float64`)를 이식. `NewEngine→RefreshMarket`이 소비하는 RNG(도시 4 × 아이템 43 + `Intn(4)`/`Intn(demands)`)도 재현해 `CombatSkill→enemyTurn` 난수가 Go와 동일합니다.

### 3.2 검증 명령 · 결과

```sh
go run ./docs/BLOOD_PORT_SPECS/golden/verify \
  -fixture docs/BLOOD_PORT_SPECS/golden/catalog_rules_cases.json \
  -results proof/blood-phase1/blood_catalog_results.json
```

```
... (47 cases all ok)
catalog_rules_cases: 47 cases, 0 failures
```

### 3.3 픽스처/스키마 관찰 (원본 수정 없음, Phase 1B 요청사항)

1. **`skill` 케이스 표지 필드 부재**: `catalog_rules_cases.json` 입력에는 fit 케이스와 skill 케이스를 구분하는 필드가 없고(`expected.skill` 유무만 존재). Blood는 `expected`를 읽지 않기 위해 생성기와 동일하게 `case_id`가 `skill_`로 시작하는지로 판별합니다. v2에서 `slot: "fits" | "skill"`(또는 `skill_case: true`) 필드를 추가하면 암묵적 규약을 제거할 수 있습니다.
2. **RefreshMarket RNG 소비 수 하드코딩**: Go `NewEngine`이 `RefreshMarket`에서 도시 4×아이템 43회 `Float64`를 소비하므로 현재 `advance_new_engine_rng`에 172회를 반영했습니다. `items.yaml`/도시 수/`demands`가 바뀌면 이 수가 달라집니다. v2 픽스처에 `rng_prefix: "refresh_market"` 같은 표지나 `engine_seed_after_init`을 넣거나, 생성기가 combat 직전 seed/state를 기록하면 안전합니다.
3. **`expected` 중복 포함**: 입력 픽스처에 정답 `expected`가 함께 들어 있어 하네스가 이를 읽지 않도록 주의해야 합니다(현재 Blood 결과는 계산값만 출력, verifier가 대조).
4. **`catalog_export.json` / `town_movement_cases.json`**: 작업 기준 `7aa9c22`에는 없었고, 작업 중 `main`에 머지된 것을 확인했습니다(`git ls-tree main docs/BLOOD_PORT_SPECS/golden/`). 본 Phase 1A는 v1 픽스처만 사용했으며 Phase 1B에서 소비해야 합니다.

---

## 4. 한글 텍스트 렌더링 프로브

### 4.1 접근

1. **오프라인 아틀라스 생성**(`tools/gen_font_atlas.mjs`): 게임 폰트 `internal/gfx/assets/font.otf`를 headless Chrome Canvas 2D에 로드해, 커밋된 코퍼스(`assets/korean_corpus.txt`: `ko/en.yaml`, `npc_roster/classes/items/world/monsters/quests.yaml` + 프로브 씬 문자열에서 추출한 **고유 코드포인트 587개**)를 16px·32px로 렌더링. 결과는 `assets/ko_atlas_{16,32}.png` + `.json` (글리프 코드포인트·atlas x/y·셀 w/h·advance, 정렬).
2. **Blood 로드**(`text.blood`): JS가 PNG/JSON 바이트를 WASM 메모리로 전달 → `image.decode_into`로 PNG 디코드(RGBA8) → `std.json.Value`로 메트릭 파싱 → State에 저장.
3. **Blood 렌더**: UTF-8 수동 디코드 → 코드포인트 이진 탐색 → 글리프 셀 알파를 색상과 straight-alpha 블렌딩해 1600×900 RGBA 소프트웨어 프레임버퍼에 직접 blit. 줄바꿈은 advance 누적 폭 기준, 미보유 코드포인트는 `?` 글리프로 폴백.
4. **데모 씬**: 대화 패널(여관 주인 보린/역할/대사 3줄/프롬프트), 선술집 메뉴, HUD, **72px 탐험 캐릭터 컨텍스트**(이름표·`[E] 대화`), **240px 전투 캐릭터 컨텍스트**(스킬명·설명·치명타 숫자), 아틀라스 정보 패널. 32px 제목 + 16px 본문(게임 UI 실제 크기대 12–22px와 동등/이상).

### 4.2 실측 (headless Chrome 159, `metrics.json`)

| 항목 | 16px 아틀라스 | 32px 아틀라스 |
|---|---:|---:|
| 글리프 수 | 587 | 587 |
| 아틀라스 크기 | 1008×198 px (셀 18×18) | 1020×680 px (셀 34×34) |
| PNG / JSON 크기 | 39,464 B / 29,245 B | 60,690 B / 29,613 B |
| Blood 디코드+파싱 | 13.20 ms (첫 호출 워밍업 포함) | 4.90 ms |
| 커밋된 아틀라스 자산 합계 | **159,012 B** (PNG+JSON 4파일) | |

| 런타임 항목 | 값 |
|---|---:|
| `bp1_tick` (1600×900 전체 씬: 배경 클리어+도형+한글 전체) | avg 9.00 · median **9.00** · p95 10.00 · max 12.20 ms (회차별 median 8.4~10.5 ms) |
| `draw_all_text` 벤치(패널/히어로 도형+한글 blit, 클리어 제외) | **9.31 ms / scene** (20회×3배치 중앙값; 회차별 8.2~10.5 ms) |
| Canvas `putImageData` blit (5.76 MB) | median 0.90 ms · p95 1.10 ms |
| rAF 간격 | median 16.7 ms (~60 fps; 회차별 p95 16.8~33.3 ms 간헐 스파이크) |
| 시작: WASM 모듈 / 아틀라스 2종 / 오디오 합성 8트랙 / AudioBuffer | 31.3 ms / 38.4 ms / 74.5 ms / 8.8 ms (첫 프레임까지 총 498.7 ms) |
| WASM 크기 | 891,531 B |

스크린샷: `proof/blood-phase1/korean_text_screenshot.png` (1600×900, headless Chrome Canvas 캡처). 16px 본문·32px 제목·72px/240px 컨텍스트 모두 글자 깨짐/`?` 폴백 없이 판독 가능.

### 4.3 한계 / 전체 i18n 권고

- **글리프 커버리지 고정**: 현재 아틀라스는 커밋된 코퍼스 587자만 포함합니다. 새로운 한글 음절·한자·이모지·신규 문자열은 재생성 전까지 `?`로 표시됩니다.
- **전체 i18n 권장안**: (a) KS X 1001 한글 2,350자 + ASCII/문장부호/가나다 외 게임 심볼을 16px/32px(또는 24px)로 아틀라스화(현재 587자 대비 약 4배 글리프 → PNG 대략 150~250KB/16px, 디코드 수 ms 수준 예상 — 실측 필요), 또는 (b) 모든 한글 음절 11,172자(16px 기준 셀 18×18 → 약 3.6M px, PNG 수백 KB~1MB, 디코드/메모리 증가). `font.otf`(4.99MB)를 Blood에 넣고 `text.font`로 런타임 래스터화하는 안은 파서만 있고 래스터라이저·힌팅 이식 부담이 커 비권장.
- **렌더 품질 한계**: 정수 advance(서브픽셀/커닝 없음), 2개 고정 크기(16/32)만 1:1 blit(임의 크기 스케일은 nearest), 굵기/이탤릭 없음, 그림자/외곽선은 별도 pass 필요(현재 미구현). 13~15px 실게임 소형 텍스트는 16px 아틀라스 축소 대신 14px 등 별도 아틀라스가 필요할 수 있음.
- **용량/비용**: 현재 1600×900 전체 씬이 60fps 예산(16.7ms) 안에 들어오지만 tick median 10.5ms로 Phase 0(1120×448, 5.2ms)보다 무겁습니다. 전체 UI를 매 프레임 다시 그리기보다 **정적 배경/UI 캐시 + 변경 텍스트만 blit** 또는 dirty-rect/WebGL 텍스처 업로드가 필요합니다.
- **문자열 소스**: 데모 문자열은 Blood 소스에 UTF-8 리터럴로 직접 포함했고, 향후 i18n 카탈로그는 커밋된 JSON/Blood 생성 데이터로 로드하면 됩니다.

---

## 5. 오디오 프로브

### 5.1 접근

- Blood `std`/1P 패키지 조사: `pkg/audio`는 순수 DSP/악보/효과음 합성 패키지이고 **브라우저/OS 오디오 출력 장치 바인딩은 없음**(Phase 0 조사와 동일). 따라서 **Blood가 PCM을 합성하고 JS 호스트가 WebAudio로 재생**하는 브리지를 구현했습니다.
- `audio.blood`: `internal/gfx/sound.go`의 22050 Hz 16-bit stereo 합성 공식을 그대로 이식 — `addLuteNote`, `addFluteNote`, `addDrumThump`, `addHarpsichordNote`, `mixToPCM16Stereo`. 포팅 트랙: **선술집 BGM 1곡**(`synthTavernBGM`, 48음×0.17s=8.16s) + **SFX 7종**(click, coin, attack, skill, hit, door, victory; attack/door의 노이즈는 Go `math/rand` 이식으로 동일 시퀀스).
- WASM export: `bp1_audio_frames(track)`, `bp1_audio_synth(out_bytes, track)`. JS가 WASM 메모리의 Int16LE 스테레오 PCM을 복사해 `AudioContext.createBuffer(2, frames, 22050)`로 변환, `AudioBufferSourceNode(loop=true)`로 BGM 재생, SFX는 one-shot 재생. **음소거 토글**(`GainNode.gain` 0/1, 버튼 + `M` 키) 구현.
- 네이티브: `blood_phase1.exe audio <dir>`가 동일 PCM을 RIFF/WAVE 헤더(44B)와 함께 WAV 파일로 출력(장치 재생 없음 — 아래 한계 참고).

### 5.2 실측 (WASM/WebAudio, `metrics.json` · `audio_probe_log.txt`)

| 트랙 | 길이 | PCM 바이트 | Blood 합성 | AudioBuffer 생성 | peak / RMS |
|---|---:|---:|---:|---:|---:|
| `tavern_bgm` | 179,928 frames (8.160 s) | 719,712 | **62.00 ms** (회차별 62~82 ms) | 4.60 ms | 17,588 / 4,633.4 |
| `sfx_click` | 1,543 (0.070 s) | 6,172 | 0.10 ms | 0.20 ms | 11,145 / 5,550.7 |
| `sfx_coin` | 6,174 (0.280 s) | 24,696 | 0.50 ms | 0.50 ms | 18,033 / 5,293.5 |
| `sfx_attack` | 3,087 (0.140 s) | 12,348 | 0.20 ms | 0.30 ms | 15,249 / 2,992.0 |
| `sfx_skill` | 7,056 (0.320 s) | 28,224 | 0.30 ms | 1.60 ms | 13,085 / 3,544.3 |
| `sfx_hit` | 3,528 (0.160 s) | 14,112 | 0.20 ms | 0.40 ms | 22,845 / 6,664.6 |
| `sfx_door` | 7,056 (0.320 s) | 28,224 | 0.50 ms | 0.40 ms | 13,103 / 3,076.3 |
| `sfx_victory` | 14,994 (0.680 s) | 59,976 | 2.00 ms | 0.40 ms | 24,353 / 6,951.5 |

| 재생/지연/루프 지표 | 값 |
|---|---|
| AudioContext | 48,000 Hz (PCM 22,050 Hz는 브라우저가 리샘플), state `running`, `baseLatency` 0.01 s, `outputLatency` 0.04 s |
| SFX 시작 호출 | `source.start()` 자체 <0.1 ms, 첫 ScriptProcessor 콜백/비영 신호 **1.6~15.2 ms** (512프레임 블록 10.7 ms 포함, 회차 변동) |
| BGM 루프 관측 | 9.208 s 관측, `buffer.duration` 8.16 s **경계 1회 통과** |
| 루프 연속성 | 캡처 프레임/기대 프레임 비 **0.9962** (관측 440,320 / 기대 441,984, 2048프레임 블록 경계 오차), 콜백 간격 avg 42.74 ms·p95 52.3 ms(이상 42.67 ms), 최대 연속 무음 **0.0208 ms**, 경계 구간 최소 RMS **0.0686**(갭 없음), peak 0.536 |
| BGM 첫 신호 콜백 | 48.9 ms (2048프레임 블록 42.7 ms 포함) |
| 음소거 토글 | gain 1↔0 전환 0.2 ms / 0 ms, 2회 토글 정상 |
| 네이티브 WAV | 8개 모두 RIFF/WAVE·stereo·22050 Hz·16-bit·dataLen=file−44 검증(`valid:true`) |

### 5.3 한계 / 전체 오디오 포팅 블로커

- **커버리지**: Go는 BGM 9트랙(Town/Eisenberg/Bruges/Winchester/Tavern/Chapel/Wilds/Combat/Select) + SFX 12종(step_stone_l/r, step_grass_l/r, click, coin, eat, attack, skill, hit, victory, door)을 합성합니다. 이번 프로브는 **선술집 BGM 1곡 + SFX 7종**을 포팅했고, 나머지 8 BGM(`add_organ`, `add_anvil_clink` 등 포함)과 `eat`, 발소리 4종(노이즈+GoRng)은 동일 헬퍼 재사용으로 기계적 추가가 가능합니다(약 0.5일).
- **재생/믹서**: 브라우저는 WebAudio 브리지로 재생 가능하지만, Go의 `PlayBGM` 크로스페이드·트랙 전환·SFX 동시 재생/볼륨(0.26~0.30, SFX 0.45)을 JS 호스트에서 관리해야 합니다(현재는 BGM 1개 루프 + SFX one-shot + 마스터 gain). BGM 루프는 Go와 동일하게 버퍼 전체를 반복하므로 트랙 경계 값이 0이 아닐 경우 클릭 가능성은 Go/Ebiten과 동일 조건입니다(실기기 청취 검증은 미실시).
- **네이티브 출력**: Blood std에는 오디오 장치 API가 없습니다. 현재 네이티브는 WAV 파일 출력까지만 검증했고, 실제 재생은 Windows `winmm`(waveOut/PlaySound) 등 OS 오디오 FFI(`extern service` + `ffi`)를 별도로 작성해야 합니다(다른 OS도 각자 백엔드 필요). 물리 장치 지연/CPU 점유 실측은 미검증.
- **CPU**: WASM BGM 합성 81.8ms는 1회성 시작 비용이며(전체 8트랙 시작 시 현재 98.6ms, 풀 트랙 약 400~500ms 예상), 재생 중 CPU는 브라우저 AudioThread가 담당해 Blood tick과 무관합니다. 루프 재생 중 Blood CPU는 0에 가깝습니다(합성은 시작 시 1회).

---

## 6. 재현 명령 · 산출물

```powershell
# 1) Blood 자립 빌드 + 골든/오디오 네이티브 실행 + proof 사이트 조립 (Go 미사용)
cd blood-phase1
powershell -NoProfile -ExecutionPolicy Bypass -File .\build.ps1

# 2) (임시) Go 골든 verifier — Phase 1A 검증 전용, Go 제거 후 삭제
powershell -NoProfile -ExecutionPolicy Bypass -File .\tools\verify_golden.ps1

# 3) headless Chrome 스크린샷 + 텍스트/오디오 지표
node tools\run_browser_probe.mjs ..\proof\blood-phase1 9.2

# 4) 데모 서버 (proof 사이트는 자체 완결)
cd ..
node blood-phase1\serve.mjs --port 8766 --root proof\blood-phase1\web
# http://127.0.0.1:8766/  (버튼/M 키로 BGM·효과음·음소거·벤치 조작)

# 5) 기존 Go 테스트 (무수정 확인)
go test ./...
```

절대 경로(이 워크트리):
- 프로젝트: `C:\Users\volta\orca\workspaces\consolord\blood-phase1\blood-phase1\`
- 이 보고서: `C:\Users\volta\orca\workspaces\consolord\blood-phase1\docs\BLOOD_PHASE1_GATE.md`
- 프루프: `C:\Users\volta\orca\workspaces\consolord\blood-phase1\proof\blood-phase1\`
  - `blood_movement_results.json`, `blood_catalog_results.json`, `golden_verifier_log.txt`
  - `korean_text_screenshot.png`, `demo_page.png`, `metrics.json`
  - `audio_probe_log.txt`, `audio_probe.html`, `audio/probe_*.wav`
  - `web\` (index.html, host.js, blood_phase1.wasm, assets/ko_atlas_*)

커밋되는 것(Blood 자립): `.blood` 소스, `package.blood/lock`, `assets/`(픽스처 복사본, `korean_corpus.txt` 95KB, `ko_atlas_{16,32}.png/json` 합 159KB), `web/`, `tools/`(생성·검증 스크립트), `build.ps1`, `serve.mjs`, `README.md`. `dist/`와 `proof/`는 gitignore됩니다(프루프는 스크립트로 재생성).

---

## 7. Phase 1B 남은 과제 · 권고

### 7.1 남은 격차

1. **데이터 파이프라인**: 현재 `rules_data.blood`/`embedded_maps.blood`는 골든 픽스처에 필요한 클래스 5개·무기/방어구 11종·Alderbury town 맵만 포함합니다. Phase 1B에서 `world.yaml`(4도시 town/wilds), `items.yaml` 전체, `npc_roster.yaml` 12 NPC(스케줄/대사/서비스), `monsters.yaml`, `quests.yaml`, `equipment_*`, i18n `ko/en.yaml`을 커밋된 JSON/Blood 생성 데이터로 변환하고 로드해야 합니다(빌드 타임 Go 불필요).
2. **골든 픽스처 확장**: `main`에 추가된 `catalog_export.json`(221 에셋 매니페스트 + 건물/문/창/좌석/캐릭터 메타), `town_movement_cases.json`, 그리고 이후 머지된 `town_interaction_cases.json`(35케이스: 도시 스폰/존 왕복/대각 벽/NPC 대화/좌석/상호작용 우선순위)과 `rules_cases_extended.json`(17케이스: 멀티턴 전투/스태미나·마법·도주 게이트/레벨업/상점/퀘스트/세이브)을 Phase 1B 브랜치에서 소비해야 합니다(본 워크트리 기준 `7aa9c22`에는 v1 픽스처만 존재). `catalog_rules_cases.json`에는 §3.3의 `skill` 표지·RNG prefix 필드를 v2로 요청 권장.
3. **렌더 파이프라인**: Phase 0/1A는 소프트웨어 프레임버퍼에 텍스트/도형만 그렸습니다. Phase 1B는 Y-sort, `tavern_counter_arm/corner/h` 분류, 그림자/글로우/조명, 카메라(72px 탐험/240px 전투), PNG 220종 임베드/디코드 전략, `export/ref/` 레퍼런스 렌더 패리티가 필요합니다(스펙 02/07, `export/ref/*.png`).
4. **게임 로직 전체**: 상점/시설 화면, 퀘스트, 인벤토리/장비, 저장/로드, 시간/날씨, 전투 UI, NPC 서비스/대화 UI, chapel/market/board, wilds 몬스터 AI 등. 이동/충돌/카탈로그 골든 100%는 시작점입니다.
5. **한글 i18n**: 전체 코퍼스용 아틀라스 확장(KS X 1001 권장), 13~15px 등 추가 크기, 정렬/줄바꿈/강조/그림자, 텍스트 캐시.
6. **오디오**: 나머지 BGM 8곡 + SFX 5종 포팅, WebAudio 크로스페이드/믹서/BGM 상태 머신, 네이티브 OS 오디오 FFI(선택), 실기기 지연/끊김 검증.
7. **성능/CI**: 1600×900 풀 씬 tick 10.5ms(p95 12.4ms)는 60fps 예산에 여유가 적으므로 배경 캐시/dirty-rect/WebGL 텍스처 경로 검토. Blood 0.0.30 고정 툴체인 CI + 골든 회귀 자동화(Go oracle은 패리티 완료까지 임시 유지).

### 7.2 다음 단계 권고 · 대략 공수 (1명 기준)

- **권고: Phase 1B 진행(조건부).** 한글 텍스트·오디오 모두 차단 요소 없음. 단, 전체 포팅 확정은 "선술집+Alderbury 마을 수직 슬라이스"가 Go 레퍼런스와 시각·규칙 패리티를 통과한 뒤로 유보.
- 공수 추정:
  - 데이터 파이프라인 + `catalog_export`/`town` 픽스처 소비: **2~3일**
  - UI/게임 로직(시설·대화·상점·퀘스트·저장·전투 UI·NPC 스케줄): **4~6일**
  - 렌더 파이프라인 충실도(Y-sort/스프라이트/그림자/카메라/레퍼런스 패리티): **5~8일**
  - 한글 아틀라스 확장 + 텍스트 레이아웃/캐시: **1~2일**
  - 오디오 나머지 트랙 포팅 + WebAudio 믹서/전환 + (선택) 네이티브 FFI: **2~3일**
  - 호스트 ABI/성능 최적화/CI·프루프 자동화: **1~2일**
  - **합계 대략 15~24일**. 이후 Phase 1C(야생/전투/예배당/4도시)는 별도 추정.

### 7.3 임시 Go 의존성 (Go 제거 시 삭제)

| 항목 | 용도 | 삭제 시점 |
|---|---|---|
| `tools/verify_golden.ps1` + 저장소 `docs/BLOOD_PORT_SPECS/golden/verify`(`go run`) | Blood 결과 vs 골든 픽스처 대조 검증 | 골든 패리티 회귀가 Blood 테스트로 대체된 뒤 |
| `tools/gen_go_rand.mjs`의 입력 `GOROOT/src/math/rand/rng.go` | `go_rand.blood` 생성(생성 결과는 이미 커밋, 런타임 의존 없음) | 선택(재생성 필요 시에만) |
| `tools/gen_embedded_maps.mjs`의 입력 `internal/data/world.yaml`, `tools/extract`류 원본 YAML | `embedded_maps.blood`/아틀라스 생성(생성 결과 커밋) | 원본 YAML 제거 후에는 커밋된 결과만 사용 |
| `assets/tavern_movement_cases.json`, `catalog_rules_cases.json` | Blood 하네스 입력(원본 골든 픽스처 복사본) | 골든 픽스처 자체가 Blood 테스트 벡터로 대체될 때까지 유지 |

Blood 빌드(`build.ps1`), 테스트(`main_tests.blood`), 데모(`serve.mjs`/`web/`)에는 Go 호출이 전혀 없습니다.

---

## 8. 커밋

- `feat(blood-phase1): Blood 골든 패리티 하네스 + 한글 텍스트·오디오 프로브` — `blood-phase1/` 전체 소스/에셋/스크립트 (이 워크트리)
- `docs: Blood Phase 1A 게이트 보고서` — `docs/BLOOD_PHASE1_GATE.md`

`docs/BLOOD_PORT_SPECS/golden/*`와 기존 Go 코드는 수정하지 않았습니다.
