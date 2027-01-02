# Blood 풀 포트 Wave 3C — 게임플레이 폴리시 (애니메이션·영속화·오디오·한글 아틀라스·UI·자체완결 데이터)

- 작성: 2027-01-02
- 브랜치: `silverogic/blood-integrate` (기준 `053998b` + `main e380cf8` wave2 스프라이트 병합 후 작업)
- 소유 파일: `blood/ui*.blood`, `blood/audio.blood`, `blood/audio_native.blood`, `blood/input.blood`,
  `blood/i18n*.blood`, `blood/main.blood` 통합 훅, `blood/package.blood`(Ffi), `blood/gen_embed.mjs`,
  `blood/embedded.blood`, `blood/web/**`, 신규 `blood/data_source/**`, `blood/testdata/**`
- 캐릭터/기어/월드 렌더 파일(`char_core`, `body_pose`, `motion`, `render_char`, `render_scene`,
  `render_sprites`, `render_tiles`, `sprite_entities`, `assets/**`)은 **수정하지 않았고** 기존 공개 API
  (`render_avatar`, `pose_for_action`, `attack_pose_at`, `HumanoidMotion`, `DoorTransition`,
  `MonsterMotion`, `AssetStore`, `render_outdoor_ui`/`render_interior_ui`, `door_frame_key`)를
  호출해 통합했다.
- Go 코드/테스트는 수정하지 않았으며 `go test ./...` 통과. Blood 빌드/테스트/런타임은 Go 없이 자기완결이다
  (`blood/GO_DEPENDENCY_REPORT.md`).

---

## 1. 애니메이션 게임플레이 루프

`blood/ui_anim.blood`가 절차적 캐릭터/모션 API를 감싸고, `UiState`(ui_screens)가 코어 상태/시간으로 구동한다.

| 대상 | 구현 | 타이밍/키 |
|---|---|---|
| 플레이어 이동 | `HumanoidMotion` + `trigger_move` (걷기/달리기), 코어 `step_move`와 동기 | 걷기 14t stride(8프레임, 28t 좌우 주기), 달리기 9t (`Shift`+이동) |
| 키 반복 이동 | 방향키를 누르고 있으면 자동 반복(걷기 14t 간격, 달리기 9t 간격) | 단타 press는 기존 1타일 이동 그대로 유지(테스트·패리티 보존) |
| 공격 | 전투 행동 1/2에서 `player_attack_timer=20t`, `motion.attack_pose_at(dir, phase)`로 4키 타임라인(240/470/600/820‰) 재생 | 20t, 4키 |
| 좌석 | `sit()`→`ACT_SIT`(6t 다운 전환 후 120t 착석 루프), `stand_up()`→`ACT_STAND`(6t) | 6t+120t / 6t |
| 대화 talk | 대화 중 활성 NPC가 `ACT_TALK`(18t) 반복, 플레이어/다른 NPC는 idle | 18t |
| NPC | 엔진 `npc_states` 위치 변화 감지 시 `ACT_WALK` 14t 글라이드, `idle_anim`(work=180t, hammer→attack, preach=240t, sit) 적용. 70t마다 `Engine.step_npcs()`로 순찰 이동 | 14t / 70t |
| 문 | 이동/시설 상호작용으로 zone 전환 시 `DoorTransition` 36t 시작, 12프레임 도어 스프라이트(`doors/<style>_<00..11>`)와 페이드(18t 스왑) | 12f / 36t |
| 몬스터 | 야생 맵의 몬스터 타일을 실제 `monsters/<id>(_move)` PNG로 렌더, 36t idle↔move 교대·플레이어 방향 미러. 전투 적은 36t 교대 + 공격/피격 시 move/돌진·넉백 | 36t / 14t lunge |
| 전투 히어로 | 절차적 아바타 214px, idle/attack pose, 기존 FX·로그 유지 | 20t |

- **스프라이트 캐시**: `UiState.anim_cache`에 128×160 `Canvas`를 포즈 키
  (아바타·방향·액션·양자화 phase)로 온디맨드 캐시(최대 256개). idle은 96t 주기 8t 버킷,
  프리뷰/카드/인벤토리는 16t×6 버킷으로 양자화해 캐시 미스를 분산했다.
- **렌더 최적화**: `ui_anim`의 `blit_canvas`/`blit_sprite`는 고정소수점 소스 좌표 + 정수 알파 블렌딩
  (`/255` → `(v+1+(v>>8))>>8`), 클리핑 사전 계산으로 픽셀당 나눗셈·분기를 제거했다.
  `ui.blood`의 `put_px`/`fill_rect`/`clear`/`blend_glyph`도 f64 블렌딩에서 정수 블렌딩으로 바꿔
  전체화면 딤/글리프 비용을 크게 줄였다(정적 explore 틱 12.3ms → **5.0ms**, creation 70ms대 → **11ms**).
- **코어 상태 연동**: 이동/문/좌석/전투/대화/저장·복원 시 모션 리셋/동기화. `UiState.reset_animation()`이
  시작/로드 시 캐시·NPC 모션·문 FX를 초기화한다.
- 9개 화면(`creation/explore/combat/inventory/tavern/market/chapel/board/pause` + `dialogue`) 모두
  실제 코어 상태로 동작하며 기존 `ui_tests` 흐름이 그대로 통과한다.

## 2. 저장/옵션 영속화

### WASM (브라우저)
- 신규 ABI(`blood/ui_wasm.blood`): `bd_save_len`, `bd_save_read`, `bd_save_import`, `bd_set_muted`,
  `bd_set_volumes`; `bd_state_int` 필드 20..32 확장(믹서 볼륨, 문 전환 elapsed/frame/open, 모션 state/timer,
  공격 타이머, NPC/캐시 카운트).
- `host.js`:
  - 세이브: `localStorage["consolord.save.v1"]`에 `Engine.save_to_json()` 전체 JSON 저장.
    F5/일시정지 저장/`bd_save_now` 후 6프레임 주기로 `bd_save_len`/`bd_save_read`를 읽어 변경 시 기록.
    새 세션 부팅 시 `localStorage`의 JSON을 `bd_save_import`로 스키마 검증 후 주입해 `has_save=1`,
    F9로 즉시 복원된다. `?fresh=1`은 복원을 건너뛴다(스크린샷용).
  - 옵션: `localStorage["consolord.options.v1"]`에 `{lang, muted, master, bgm, sfx}` 저장.
    F2/F8/믹서 변경 시 자동 저장, 새 세션 부팅 시 언어(`bd_new`), 음소거(`bd_set_muted`),
    볼륨(`bd_set_volumes`)으로 자동 복원. URL `?lang=`은 저장 옵션보다 우선한다.
  - 저장 스키마 키 검증: `lang, mute, player, day, day_minutes, time, city_id, zone, daily_prices,
    boom, quests, settings, world(...)` — `persistence_proof.json`에 기록.
- 네이티브 exe: `consolord.exe --save-roundtrip <file> [--name --class --lang --seed]`가 실제 상태를
  변이(이동·구매·퀘스트 수락·시간 90분 경과)한 뒤 파일로 쓰고, 디스크에서 다시 읽어
  `load_save_opt`로 로드 후 `save_to_json()` 동일성을 검증한다. 별도 프로세스
  `--load-save <file>`로 파일 영속 로드 확인(증명 로그 `native/native_save_roundtrip.log`,
  `native/native_load.log`).

## 3. 오디오 / 네이티브

- `blood/audio.blood`: `master_vol/bgm_vol/sfx_vol`(0..100) 믹서 상태와
  `set_*_volume` → `CMD_{BGM,SFX,MASTER}_VOL` 큐 명령, `bgm_gain`/`sfx_gain` 선형 게인 계산 추가.
  기존 `play_bgm`(동일 트랙 무시), `play_sfx`(뮤트 시 무시), `toggle_mute`(큐에 기록 후 해제 시 재개)
  시맨틱 유지.
- `host.js` WebAudio 믹서: master gain = `muted ? 0 : master/100`, BGM 소스 gain =
  `perTrackVolume * bgm/100`, SFX gain = `0.45 * sfx/100`; `setMixer(master,bgm,sfx)` API/UI 상태 로그.
- 트랙 매핑(Go `syncBGM` 우선순위와 동일):
  creation=select(작성 중 `T`로 9종 순환) / combat=combat / wilds=wilds / tavern·tavern screen=tavern /
  chapel·chapel screen=chapel / city eisenberg·bruges·winchester=각 도시 트랙 / 그 외 town.
  야간 등 시간대(`day_minutes`, `time`)는 세이브 스키마·BGM 판정에 함께 반영되며, `winchester` 야간
  세이브에서도 도시 트랙이 유지됨을 증명했다. pause는 현재 트랙 유지, dialogue/inventory는 구역 유지.
- 발소리: 이동 성공 시 `step_stone_{l,r}` / 야생 `step_grass_{l,r}`가 스텝 카운터 홀짝으로 교대
  (증명: `step_stone_r, step_stone_l, step_stone_r, step_stone_l`).
- F8 뮤트: gain 0 + 소스 정지, 해제 시 master gain 복원(믹서 값 반영) 및 동일 트랙 재개.
- 네이티브 Windows 오디오 시도: `blood/audio_native.blood`가 winmm `PlaySoundW` FFI
  (`package.blood` `windows: Link { libs: ["winmm"] }`)로 WAV를 비동기 재생(BGM `SND_LOOP`,
  SFX `SND_NOSTOP`), `consolord.exe --audio-test`로 검증. `PlaySoundW`는 스트림별 게인/동시 다중 재생이
  없어 믹서 볼륨은 로그로만 남기고, 장치/파일이 없으면 `false` 반환 후 상태 로그 폴백이다.
  증명 로그: `proof/blood-play/native/native_audio.log` (BGM town/tavern, SFX click/coin `played=true`).

## 4. 한글/영문 아틀라스 및 UI 패리티

### 아틀라스 확장
- 기존 703 코드포인트(사용된 문자열만) → **KS X 1001 한글 2350음절 전체 + ASCII/기호/로케일·데이터
  문자열 = 2528 코드포인트 × 3 크기(16/22/30)**, 총 7584 글리프 엔트리.
- 생성기 `gen_atlas.go.txt`는 `blood/data_source/**`만 읽는다(글꼴 `blood/data_source/font.otf` 포함).
- 측정(커밋된 KS 안):
  - PNG 3개 합계 **726,782 B (727 KiB)** (16: 81,870 / 1024², 22: 262,985 / 1024×2048, 30: 381,927 / 1024×4096)
  - RGBA 텍스처 메모리 **29,360,128 B (28 MiB)**, 디코드 **~44 ms** (16: ~6ms, 22: ~14ms, 30: ~24ms)
  - `ui_atlas.blood` 727 KB 소스, 글리프 조회는 이진 탐색.
- 대안 측정(전체 Unicode Hangul U+AC00..U+D7A3, 11,345 코드포인트): PNG **3.03 MB**,
  RGBA **112 MiB**, `ui_atlas.blood` 3.29 MB → WASM 크기/메모리/디코드 부담이 커서 **KS X 1001 2350음절
  채택**(`atlas_metrics.json`에 대안 측정치 기록). KS 밖 음절(예: 힣 U+D7A3)은 기존처럼 `?` 폴백.
- 임의 KS 음절 문자열/로케일·카탈로그 전체 `missing_count == 0` 테스트 추가.

### UI 패리티 수정 (Go UI quirks)
- **creation 5-card overflow/footer**: 카드를 204..620(80px, 84px 피치)으로 재배치해 5개 카드가
  footer/BGM/시작 힌트와 겹치지 않게 수정. `app.class_label`을 ko/en 모두 `1-5`로 수정(5번째 마법사
  키 5 직접 선택 가능; 기존 핸들러는 이미 1..n 지원).
- **BALD/base 미리보기**: creation 카드/우측 프리뷰, 인벤토리 피팅룸, 전투 히어로, 상단 메달리온을
  커스텀 사각형 `draw_hero` 대신 실제 절차적 `render_avatar`(클래스 아바타, `base`=민머리·회색 반바지·
  맨발)로 교체. BALD 선택 시 "민머리 기본 몸체" 캡션 표시.
- **하드코딩 영어 제거**: 스탯/전투/장비 약어(`STR/AGI/VIT/INT/CHA`, `ATK/DEF/HP/STM/BAG/GOLD`,
  `Lv./DAY`)와 전투 적 체력/상태, 인벤토리 스탯, 성당 상태, 게시판 보상 EXP를 로케일 키
  (`ui.*`, ko `stat.day`=`%d일차 [%s]`, `stat.level`=`레벨 %d`, `combat.*` 등)로 현지화.
- **시장 키 힌트 일치**: `hint.market`의 판매 키를 실제 동작에 맞게 `[S]`→`[X]`로 수정(ko/en),
  시장 화면 하단 힌트와 일치. 선술집 힌트도 실제 키(`[R] 숙박`, `[5] 소문`)에 맞춤.
- **1600×900 / 1280×720 스케일링**: 1280×720 논리 레이아웃(Go 1600×900×0.8 비율)을 유지하고
  `?embed=1`에서 뷰포트에 맞춰 nearest 스케일/레터박스. 1600×900 뷰포트에서 캔버스 CSS 1600×900,
  내부 1280×720, 틱 4.99ms, 스크린샷 `screens/scale_1600x900_explore_ko.png` 검증.
- 대화/전투/인벤토리/선술집/예배당/게시판/시장/일시정지 등 9개 화면 ko/en + BALD 스크린샷 확보.

## 5. 자체완결 데이터/소스

- `blood/data_source/data/*.yaml`, `blood/data_source/locales/{ko,en}.yaml`,
  `blood/data_source/hangul_ksx1001.txt`, `blood/data_source/font.otf` 커밋.
- 골든 패리티 픽스처 JSON은 Go 오라클 임시물이지만 Blood 테스트가 읽어야 하므로
  `blood/testdata/golden/*.json`에 정적 사본으로 커밋(테스트는 `embedded.blood`로 임베드된 사본만 사용).
- `gen_embed.mjs`는 `blood/data_source/**` + `blood/testdata/golden/**`만, `gen_i18n_embed.mjs`는
  `blood/data_source/locales/**`만, `gen_atlas.go.txt`는 `blood/data_source/**` +
  `blood/testdata/golden/catalog_export.json`만 읽는다. `internal/`·`docs/` 참조 없음.
- `blood/GO_DEPENDENCY_REPORT.md`에 빌드/테스트/런타임 Go 의존 0건과 외부 오라클 도구를 정리.
- `blood check`, `blood test --engine vm|native` 모두 **60/60 통과**, `blood build` 네이티브/WASM 성공,
  `go test ./...` 통과.

## 6. 검증/증명

### 빌드/테스트
```powershell
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
cd blood
blood check                                             # ok
blood test --engine vm                                  # 60/60
blood test --engine native                              # 60/60
blood build -o dist\consolord.exe                       # 5,500,416 B
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm  # 5,228,849 B
cd ..
go test ./...                                           # 전체 통과 (Go 미수정)
```
로그: `proof/blood-play/logs/{check,test_vm,test_native,build_native,build_wasm,go_test}.log`

### 헤드리스 Chrome 증명 (`proof/blood-play/`)
```powershell
node blood/web/tools/proof_play.mjs --out proof/blood-play
node blood/web/tools/proof_integrate.mjs --out proof/blood-integrate
```
- `screens/` 27장: 13종 화면 × ko/en + `scale_1600x900_explore_ko.png` (creation/title, BALD creation,
  BALD explore, explore, inventory, market, board, chapel, tavern, dialogue, wilds, pause, combat).
- `walkthrough/en/*.jpg` (기사) 및 `walkthrough/ko_bald/*.jpg` (BALD): creation → explore walk(실제 키
  이동) → tavern door(전환 프레임) → 대화 → 선술집 메뉴 → 시장 구매 → 야생 몬스터 → 전투 공격/승리 →
  F5 저장 → 이동 → F9 복원 → **새 세션 reload 후 F9 복원**까지 각 29프레임.
- `anim/*.jpg` 57프레임: 걷기 stride(14t), Shift 달리기(9t), 문 12프레임/36t(elapsed 1..34, frame 1..11,
  fade 스왑), sit 6t+착석 루프+stand 6t, 대화 talk, 몬스터 idle/move, 전투 4키 20t(타이머 20→2).
  결정론적 증명을 위해 host에 `freeze()/step(n)` 훅을 추가해 정확한 틱 프레임을 캡처했다(실제 CDP 키 이벤트).
- `animation_proof.json`, `audio_proof.json`, `persistence_proof.json`, `native_proof.json`,
  `input_proof.json`(43/43 실제 CDP 키 단계), `atlas_metrics.json`, `metrics.json`.
- `proof/blood-integrate/`도 최신 빌드로 재생성(스크린 26장, 입력 38/38, 오디오 12 BGM 전환·21 SFX,
  정적 explore 틱 평균 **4.94ms**).

### 성능 (헤드리스 Chrome 1280×720, WASM, 60fps 예산 16.6ms)
| 화면/모드 | 평균 tick | p95 | 비고 |
|---|---:|---:|---|
| explore (정적, ko) | **5.0–5.1 ms** | 11.8–14.4 ms | 3 액터 오버레이 + 텍스트 |
| creation (한글 5카드) | 11.1 ms | 32.8 ms | 텍스트/아바타 밀집, 캐시 미스 스파이크 |
| inventory | 9.3 ms | 15.8 ms | 214px 아바타 프리뷰 |
| combat | 9.6 ms | 16.6 ms | 214px 히어로 + 176px 몬스터 + FX |
| tavern / chapel | 4.5 ms | ~10 ms | 실내 씬 + 액터 |
| wilds (몬스터 다수) | 10.9 ms | 33.1 ms | 몬스터 스프라이트 오버레이 |
| 걷기 hold / 달리기 hold | 5.6 / 4.0 ms | 26.9 / 11.6 ms | 타일 이동 시 씬 재렌더 스파이크 |
| 1600×900 뷰포트 | 5.0 ms | 11.8 ms | 내부 1280×720 동일 비용 |
- 첫 프레임 ~288ms(모듈 35, 아틀라스 64, 이미지 33, 오디오 디코드 66ms), 오디오 디코드 21파일 66ms.
- 아틀라스: PNG 726,782 B, RGBA 29,360,128 B, 디코드 44ms.

## 7. 남은 격차 / 후속

- 캐릭터 기어 레시피/종이인형 정밀도, NPC 초상 생성, HD 씬의 문/스프라이트 통합은 다른 wave3 워커
  소유 파일(`char_*`, `render_*`) 영역이다. 본 워크는 공개 API 호출과 UI 오버레이로 애니메이션을
  구현했으며, 씬 내부 Y-정렬(건물 뒤 가림)은 배우 오버레이 방식이라 완전한 씬 레이어 정렬은 렌더 워커
  병합 후 개선 여지가 있다.
- 문 전환 시 첫 18t는 이전 씬 스냅샷+도어 스프라이트, 이후 18t는 새 씬 페이드다. 코어 맵 스왑은
  기존 즉시 전환을 유지해 테스트/패리티를 보존했다(Go의 18t 지연 스왑과는 시각 연출만 다름).
- 1600×900은 1280×720 프레임버퍼의 nearest 업스케일이며 1600×900 전용 폰트 래스터/레이아웃 재계산은
  아니다(Go 1600 레이아웃의 0.8 비율을 그대로 사용).
- 아틀라스는 KS X 1001 2350음절까지 커버하며 KS 밖 Hangul/이모지는 `?` 폴백이다. 전체 Unicode Hangul
  아틀라스는 112MiB 텍스처로 측정되어 채택하지 않았다.
- 네이티브 오디오는 `PlaySoundW` 단일 스트림(루프 BGM + NOSTOP SFX)이며 스트림별 믹서 볼륨/동시 다중
  SFX는 WebAudio 호스트 전용이다. 사운드 장치가 없는 환경에서는 상태 로그로 폴백한다.
- 전투 스킬/공격 모션은 동일한 4키 20t 클립을 사용한다(무기/스킬별 별도 클립은 없음).
- 다른 워커가 수정 중인 파일(`render_scene`/`render_sprites`/`char_*`/`sprite_*`)과의 최종 머지 시
  `ui_screens.blood`의 오버레이 호출부와 `main.blood` 통합 훅만 재확인하면 된다.

## 8. 머지 노트 / 변경 파일

- **신규 파일**: `blood/ui_anim.blood`, `blood/audio_native.blood`, `blood/data_source/**`,
  `blood/testdata/golden/**`, `blood/web/tools/proof_play.mjs`, `blood/GO_DEPENDENCY_REPORT.md`,
  `docs/BLOOD_PLAY_WAVE3.md`, `proof/blood-play/**`.
- **수정 파일**:
  - `blood/ui_screens.blood` — 파생 상태 모션/문/NPC/캐시, 입력 루프(hold/Shift run), 절차 아바타/몬스터/문
    오버레이, creation/inventory/combat 프리뷰 교체, 현지화/레이아웃 수정, 저장/옵션 헬퍼.
  - `blood/ui_wasm.blood` — 저장/옵션/믹서/상태 ABI 확장.
  - `blood/ui.blood` — 정수 알파 블렌딩(put_px/fill_rect/clear/blend_glyph) 최적화.
  - `blood/audio.blood` — 믹서 볼륨 상태/명령/게인. `blood/input.blood` — `K_SHIFT`.
  - `blood/main.blood` — 네이티브 `--save-roundtrip`/`--load-save`/`--audio-test` 훅, Winmm provide.
  - `blood/package.blood` — `PlaySoundW` ffi 심볼 + windows winmm 링크.
  - `blood/gen_embed.mjs`, `blood/web/tools/gen_i18n_embed.mjs`, `blood/web/tools/gen_atlas.go.txt`,
    `blood/web/tools/gen_audio.mjs`(주석/매니페스트 문구) — 자체완결 입력 경로.
  - `blood/embedded.blood`, `blood/i18n_catalog.blood`, `blood/ui_atlas.blood`, `blood/ui_tests.blood`,
    `blood/web/ui/atlas_*.png` + `atlas_manifest.json`, `blood/web/audio/audio_manifest.json`,
    `blood/web/host.js`, `blood/web/index.html`, `blood/web/README.md`.
- **건드리지 않은 파일**: Go 코드/테스트, `char_core/body_pose/motion/render_char/render_scene/
  render_sprites/render_tiles/sprite_entities/assets/**`.
- 본 브랜치는 `e380cf8`에서 분기했고, 작업 중 `main`은 다른 워커들의 wave3A(장비/NPC)/wave3B(월드/렌더) 머지로
  `13c3a71`까지 전진했다. `e380cf8..main`에서 우리 소유 파일과 겹치는 곳은 `blood/main.blood` 하나뿐이다
  (다른 워커가 증명 CLI 분기를 추가). 최종 통합 시 `main.blood`의 양쪽 인자 파싱/분기만 합치면 되고,
  `ui_screens`/`ui_anim`/`audio`/`web`/`data_source`는 충돌 없이 합쳐질 수 있다. 단 main의 wave3B가
  `render_scene`/`render_sprites`/`char_*`를 갱신하면 본 워크의 오버레이 호출(액터/몬스터/문)을 그 위에서
  한 번 더 시각 확인하는 것이 좋다.
- 커밋은 데이터/아틀라스, 게임플레이/영속화/오디오/UI, 증명/문서 3개 논리 커밋으로 분리했다.
