# Blood 풀 포트 Wave 1 — UI · 한글 텍스트 · 오디오 · 입력 · 웹 호스트 (workstream C)

- 작성: 2027-01-02
- 기준 작업 트리: `main@3612de6`에서 분기한 `blood-ui-audio` 워크트리 (Go 코드/테스트 미수정)
- 담당 파일: `blood/i18n.blood`, `blood/ui.blood`, `blood/ui_screens.blood`, `blood/audio.blood`, `blood/input.blood`, `blood/ui_atlas.blood`, `blood/ui_wasm.blood`, `blood/ui_tests.blood`, `blood/web/**`, `blood/serve.mjs`
- 공유 파일 최소 수정: `blood/package.blood`(`ffi: Ffi { symbols: ["bd_*"] }` 한 줄 추가, `entry`/`deps` 유지), `blood/i18n.blood`(locale 소스를 `i18n_catalog`로 전환), `blood/.gitignore`(`dist/` 추가)
- 산출물(증거): `proof/blood-ui/` (루트 `.gitignore`의 `/proof/` 규칙 때문에 커밋되지 않음 — 아래 명령으로 재생성)

---

## 1. 한글 + 영문 텍스트 렌더링

### 방식
- Go의 `internal/gfx/assets/font.otf`(4.99MB)에서 **오프라인 글리프 아틀라스**를 생성해 Blood/WASM에는 PNG 3장 + 계량 데이터만 넣는다. 런타임 폰트 파서/래스터라이저는 없다.
- 크기 버킷 3종: **16px / 22px / 30px** (`size <= 18`→16, `<= 25`→22, 그 외→30). 각 버킷은 별도 PNG(`blood/web/ui/atlas_16.png`, `atlas_22.png`, `atlas_30.png`)와 `blood/ui_atlas.blood`의 `Glyph` 테이블(`cp, x, y, w, h, xoff, yoff, adv`)을 가진다.
- 커버리지: **703 코드포인트** — `ko.yaml`/`en.yaml` 전체, `internal/data/*.yaml` + `catalog_export.json`, `blood/*.blood`의 한국어 UI 리터럴, ASCII 0x20~0x7E, 숫자/구두점/화살표/기호(`·—–…×÷←→↑↓▲▼◀▶◆◇●○★☆♪♥✓⚠` 등). 
- 아틀라스 크기: PNG 3장 합계 **216,674 B** (16px 23,394 B / 22px 80,343 B / 30px 112,937 B). WASM 내부 `image.decode_into` 디코드 실측 **약 24 ms**(16px 12.3ms + 22px 5.6ms + 30px 6.0ms, 첫 콜드 디코드 포함).
- 글리프 미존재 시 **`?`(U+003F)로 폴백**한다. `TextEngine.has_glyph`, `TextEngine.missing_count`로 검사 가능하며, `ui_tests.blood`가 ko/en 로케일 + 카탈로그 전체 문자열(클래스/스킬/아이템/도시/몬스터/퀘스트)에 대해 미존재 0을 단언한다.
- 알려진 한계: 703 코퍼스 밖의 임의 한글 음절(예: 사용자가 이름 입력에 쓰는 희귀 음절)은 `?`로 폴백한다. KS X 1001 2,350 음절로 확장하려면 `blood/web/tools/gen_atlas.go.txt`의 코드포인트 수집부에 KS X 1001 목록을 추가해 재생성하면 된다(현재 아틀라스/PNG/계량 파일은 이미 커밋되어 있어 Blood 빌드/테스트에는 Go 불필요).

### API (`consolord.ui`)
```blood
TextEngine.new() -> TextEngine
TextEngine.load_face(idx, png_bytes) -> bool         // 0=16px, 1=22px, 2=30px
TextEngine.width(text, size) -> i64
TextEngine.has_glyph(cp) / TextEngine.missing_count(text) -> i64
text(engine, fb, s, x, y, size, color) -> i64        // 좌상단 기준, advance 반환
text_clip(engine, fb, s, x, y, max_w, size, color)
text_align(engine, fb, s, x, y, width, size, color, align) // 0=left 1=center 2=right
text_shadow(...), text_wrap(...), text_wrap_height(...)
```
- 렌더러는 `Vec<u8>` 1280×720 straight RGBA 프레임버퍼에 직접 쓰며(호스트가 WASM 메모리 슬라이스 전달), 블렌딩은 Go `Framebuffer.SetPixel`과 동일한 straight-alpha 공식이다.
- 캔버스/위젯 API: `clear`, `put_px`, `fill_rect`, `stroke_rect`, `box`, `fill_ellipse`, `line_h`, `panel`(Go `drawMedievalPanel` 더블 베벨/리벳), `bar`, `decode_image`/`blit`/`blit_fit`, `key_hint`/`key_badge`/`hint_row`, `selected_row`, `divider`. 팔레트는 `internal/gfx/app.go`의 `colGold/colCream/...` 값을 그대로 사용.

---

## 2. 오디오 (BGM 9 + SFX 12)

### 방식
- `internal/gfx/sound.go`의 순수 합성 레시피(22050Hz, 16-bit PCM)를 **자체 완결 Node 생성기** `blood/web/tools/gen_audio.mjs`로 이식해 WAV를 오프라인 프리베이크했다. Go 런타임/빌드 의존 없음.
- Go 엔진은 동일한 모노 샘플을 좌우 스테레오에 복제하므로, 자산 크기를 절반으로 줄이기 위해 **모노 WAV**로 기록했다(중앙 재생 시 음향 동일).
- 자산: `blood/web/audio/bgm_*.wav` 9개 **3,856,498 B (3.68 MiB)**, `sfx_*.wav` 12개 **123,568 B (120.7 KiB)**, 합계 **3,980,066 B (3.80 MiB)** + `audio_manifest.json`.
  - BGM: town 13.44s / eisenberg 8.32s / bruges 9.60s / winchester 8.00s / tavern 8.16s / chapel 12.80s / wilds 10.88s / combat 5.44s / select 10.80s.
  - SFX: step_stone_l/r, step_grass_l/r, click, coin, eat, attack, skill, hit, victory, door.
- Blood 쪽 제어는 `consolord.audio.AudioState`가 담당하고, WASM ABI로 호스트에 **숫자 명령 큐**만 넘긴다(import 0 유지):
  - `play_bgm(track_id)` — 현재 트랙과 같으면 무시(Go `PlayBGM` 동일), 변경 시 BGM 명령 큐잉. 뮤트 중에도 원하는 트랙은 기록되어 언뮤트 때 재개.
  - `play_sfx(sfx_id)` — 뮤트 중이면 무시(Go `PlaySFX` 동일), 최대 12종.
  - `toggle_mute()` — 뮤트 명령 큐잉 + 반환. F8.
  - `pop()` -> packed `(kind<<8)|id` (kind 1=BGM, 2=SFX, 3=MUTE).
- 웹 호스트 `blood/web/host.js`가 매 프레임 `bd_audio_pop`을 드레인해 WebAudio로 재생한다:
  - BGM은 `AudioBufferSourceNode(loop=true)` + 트랙별 gain(0.26~0.30, Go `registerBGM` 볼륨표) → master gain → AnalyserNode → destination. 트랙 전환 시 이전 소스 stop 후 새 소스 시작(Go는 pause/rewind; 크로스페이드 없음).
  - SFX는 gain 0.45(Go `PlaySFX` 동일).
  - F8 뮤트: master gain 0 + 현재 BGM 소스 stop, 해제 시 gain 1 + 현재 트랙 재시작.
  - 첫 키 입력/클릭/`Enable audio` 버튼에서 `AudioContext.resume()`.
- 네이티브 한계: 네이티브 빌드에는 오디오 장치 백엔드가 없다. `AudioState`/명령 큐와 모든 로직은 네이티브에서도 동작하지만 출력은 호스트가 드레인하지 않으면 폐기된다. 추후 `pkg/audio`/OS 백엔드 연동 필요.

---

## 3. UI 화면 (1280×720)

`consolord.ui_screens.UiState`가 자체 뷰 모델(플레이어/인벤토리/전투/퀘스트/시장/여관/성당/일시정지)을 가지고 `consolord.data.load_catalog()` + `consolord.i18n.load_bundle(lang)`의 실제 데이터·YAML 문자열로 바인딩한다. 1280×720 논리 프레임을 꽉 채우며, 호스트가 CSS/캔버스로 스케일·레터박스한다.

| 화면 | 내용 | 키 |
|---|---|---|
| `creation` (0) | 타이틀/캐릭터 생성: 5개 클래스 카드(base+기사/상인/궁수/마법사), 오른쪽 대형 미리보기+스탯+스킬, 이름 입력, BGM 트랙 선택(9종), 언어 토글, [Enter] 시작 | ↑↓/W S, 1-5, N 이름편집(+문자 입력/Backspace), T BGM 순환, F2 KO/EN, F8, Enter |
| `explore` (1) | 상단 HUD(초상/이름·클래스·레벨·DAY/시간·도시/구역, HP/포만/기력/EXP 게이지, 골드), 54×28 타운/야생 ASCII 맵(실제 `town_map`/`wilds_map`, 플레이어 마커 이동), 프롬프트 라인, 대화 상자(초상/이름/역할/페이지 1-3/계속 힌트), 사이드 범례+모험 일지 | WASD/방향키 이동, E/Enter/Space 대화 페이지, I/Tab 인벤토리, M 시장, T 선술집, C 성당, B 퀘스트, F 전투, G town↔wilds(맵/BGM 전환), H 사이드 토글, Esc 일시정지 |
| `combat` (2) | 아레나(적 이미지/플레이스홀더, 아군, FX 훅: sword/skill/heal/defend + 데미지 플로팅), 적 HP 바/스탯, 아군 상태, 행동 메뉴 1 공격/2 스킬/3 방어/4 회복/5 도주, 스킬 설명, 전투 로그 패널 | 1-5, ↑↓+Enter, Esc |
| `inventory` (3) | 장비/인벤토리 피팅룸: 4방향 프리뷰(Q/E 회전), ATK/DEF/무게, 6 장비 슬롯, 4 카테고리 탭(전체/장비/소비/교역·전리품), 목록, 상세 툴팁(스탯/설명/사용·장착 힌트) | Tab 포커스, ↑↓, 1-4/←→ 탭, Q/E 회전, Enter 장착/사용, U 해제, I/Esc 닫기 |
| `tavern` (4) | 여관 내부 이미지, 여관 주인 초상/인사말, 음식 4종+가격/설명, 숙박(R), 소문(5), 나가기(6/Esc), 최근 메시지 | ↑↓+Enter, 1-4, R, 5, 6/Esc |
| `market` (5) | 시장: 상인 초상, 실제 도시 특산/수요/gear_stock+소지품 목록, 구매가/판매가/보유/시세 태그(특산↓/수요↑/보통), 상세 설명+메시지 | ↑↓, B 구매, X 판매, E/Enter 장착/구매, Esc/M 닫기 |
| `chapel` (6) | 성당: 주교 초상/모토/인사말, 기도(무료 HP+20%·기력+25%·15분), 헌금 치유(15G 전체 회복), 나가기, 상태/메시지 | ↑↓/1-3, Enter, Esc |
| `board` (7) | 퀘스트 게시판: 도시 퀘스트 카드(수락/완료 상태, 설명, 보상 G/EXP), 수락→완료 보고 | ↑↓/1-3, Enter, Esc/B |
| `pause` (8) | explore 위에 딤+모달: 저장/불러오기/언어(F2)/소리(F8)/타이틀/계속, 단축키 힌트 | ↑↓/1-6, Enter, Esc |

- FX 훅: `CombatUi.fx_kind/fx_timer/fx_max/fx_text/fx_target` — 이후 렌더/애니메이션 워커가 같은 필드를 구동하거나 `draw_combat_fx`를 교체하면 된다.
- BGM 자동 전환: creation=`bgm_pick`(select로 시작, T로 9종 순환), explore/market/inventory/board=도시 트랙(alderbury→town, eisenberg, bruges, winchester) 또는 wilds, tavern=tavern, chapel=chapel, combat=combat, pause=유지.

---

## 4. 입력 + 웹 호스트

- `blood/input.blood`: 64비트 키 마스크(2×u32) + press edge. 매핑: WASD/방향키, E/Enter/Space/Esc/Tab/Backspace, F1/F2/F8, 1-9, I/M/T/C/B/F/Q/U/R/N/X/H/L/P/G/J/K/V.
- `blood/web/host.js`:
  - WASM 로드 → 아틀라스 3장/이미지 7장(선택적 PNG, 실패 시 절차적 폴백) 로드 → WAV 21개 디코드 → 프레임버퍼(3,686,400 B) 할당 → rAF 루프에서 `bd_tick` + `putImageData`.
  - 키보드 `KeyboardEvent.code`를 비트로 변환해 Blood에 전달, 인쇄 가능 문자는 `bd_text_input(codepoint)`로 전달(이름 입력). blur 시 키 상태 초기화.
  - WebAudio 브리지(위 참조), 오디오 이벤트/RMS 로그를 `window.__bloodMetrics.audio`와 페이지에 표시.
  - 리사이즈/레터박스: 일반 모드에서는 CSS 16:9 반응형, `?embed=1`에서는 뷰포트에 맞춰 레터박스 계산.
  - 데모 페이지: 상단 화면 버튼(9개), 언어/소리 버튼, 상태/메트릭/오디오 로그 패널. 쿼리 `?screen=creation|explore|combat|inventory|tavern|market|chapel|board|pause`, `?lang=ko|en`, `?embed=1`.
  - `window.__blood` 훅: `setScreen`, `trigger/release`(키 코드), `metrics`, `audio`.
- `blood/serve.mjs`: 의존성 없는 정적 서버. `node blood/serve.mjs [--port 8765] [--root blood/web|proof/blood-ui/web]`. `/blood_ui.wasm`은 루트에 있으면 그 파일, 없으면 `blood/dist/blood_ui.wasm`으로 폴백.
- WASM ABI (`blood/ui_wasm.blood`, freestanding `wasm32-unknown-unknown`, import 0):
  `bd_new(ko) -> u64`, `bd_set_lang`, `bd_set_screen`, `bd_tick(handle, fbPtr, fbLen, downLo, downHi, pressLo, pressHi, dtMs) -> status`, `bd_load_face`, `bd_load_image`, `bd_audio_pop`, `bd_audio_status`, `bd_status`, `bd_toggle_mute`, `bd_toggle_lang`, `bd_text_input`, `bd_root`(keep-alive), `blood_alloc`/`blood_free`.
  - `status` 하위 8비트: 화면 id, bit8=KO, bit9=뮤트, bit10=이름 편집 중.

---

## 5. 검증 결과

- `blood check` → `ok: check`
- `blood test --engine vm` → `19/19 passed` (기존 12 + 신규 UI/오디오/입력 7)
- `blood test --engine native` → `19/19 passed`
- `blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist/blood_ui.wasm` → **1,600,733 B**
- `blood build -o dist/consolord.exe` (기존 main.blood 네이티브 CLI) → 정상 빌드(787,456 B), 기존 PoC 유지
- `go test ./...` → 전 패키지 ok (Go 코드/테스트 미수정)
- Headless Chrome 증거 (`node blood/web/tools/proof.mjs` → `proof/blood-ui/`):
  - 스크린샷 20장: `proof/blood-ui/screens/{creation,explore,combat,inventory,tavern,market,chapel,board,pause}_{ko,en}.png` + `explore_dialogue2_ko.png` + `combat_fx_ko.png`, 데모 페이지 `demo_explore_ko.png`, `demo_creation_en.png`.
  - `proof/blood-ui/metrics.json`: 부팅 fetch+instantiate 25.7ms, 아틀라스 로드+디코드 56.5ms, 이미지 47.3ms, 오디오 디코드 98.7ms, 첫 프레임 583ms, WASM 1,600,733 B, 아틀라스 216,674 B / 3 faces, tick 평균 14.0ms p95 16.4ms(1280×720 headless 120Hz rAF; 60fps 예산 내).
  - `proof/blood-ui/audio_proof.json`: 21개 파일 디코드(실제 재생 샘플레이트 48k 리샘플, 지속시간 원본과 일치), BGM 전환 11회, SFX 15회, RMS 샘플 41개(max 0.218), F8 뮤트 테스트(뮤트 시 gain=0·소스 중지, 해제 시 gain=1·동일 트랙 재개), 모든 BGM 이벤트에 loop=true·duration·contextState=running 기록.
  - `proof/blood-ui/input_proof.json`: 실제 CDP 키 이벤트 37/37 단계 통과(이름 편집/타이핑/백스페이스, 클래스 선택, Enter 시작, 인벤토리/시장/여관/성당/퀘스트/전투/일시정지 화면 전환, F2 언어, F8 뮤트, G 야생/마을, H 사이드 토글).
  - `proof/blood-ui/audio_manifest.json`은 `blood/web/audio/audio_manifest.json` 참조.

증거 재생성:
```powershell
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
cd blood
blood check
blood test --engine vm
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm
cd ..
node blood/web/tools/proof.mjs        # proof/blood-ui/ 생성 (Chrome 필요)
node blood/serve.mjs --port 8765      # http://127.0.0.1:8765/?screen=creation&lang=ko
```

---

## 6. 통합 API / 다음 웨이브에서 연결할 지점

- **코어 상태 연동**: 현재 `UiState`는 데모용 자체 모델(카탈로그/로케일 실데이터 바인딩)을 사용한다. 다음 웨이브에서 `consolord.game.Engine`/`world`/`npc`/`quests`/`save`를 어댑터로 주입하려면 `ui_screens.blood`의 `UiState` 필드(플레이어/인벤토리/전투/퀘스트/도시/시간/로그)를 읽고 쓰는 얇은 어댑터 계층을 두면 된다. 렌더 함수들은 `UiState`만 읽으며 데이터 소스가 `Engine`인지 데모 모델인지 모른다.
- **UI 위젯/텍스트**: `consolord.ui.*`는 순수 함수라 렌더 워커의 씬 위에 오버레이 HUD로 그대로 사용 가능(프레임버퍼 슬라이스만 전달).
- **오디오**: `consolord.audio.AudioState` + `play_bgm/play_sfx/toggle_mute/pop`. 호스트가 이미 `bd_audio_pop`을 드레인하므로 코어/월드가 화면·구역 전환 시 `AudioState`만 갱신하면 된다.
- **입력**: `consolord.input.InputFrame.new(down_lo, down_hi, press_lo, press_hi)`와 `K_*` 상수. 호스트 키 매핑은 `host.js`의 `KEYMAP` 한 곳.
- **WASM 호스트**: `host.js`는 `blood/web`에 있고 `proof.mjs`가 재사용한다. 다음 웨이브에서 씬 렌더워커의 WASM을 같은 호스트에 얹거나, `bd_tick`을 씬/UI 합성 엔트리로 교체하면 된다.

## 7. 남은 격차 / 다음 웨이브

- 화면 레이아웃은 Go 1600×900 UI 의도를 1280×720으로 재배치한 것 — 픽셀 단위 스타일 동등성은 아직 아님(폰트 3버킷, 색/간격 근사).
- 코어 연동 전: 전투/시장/여관/성당/퀘스트 효과는 결정적 UI 모델 스텁(예: 도주 항상 성공, 시장 일일가 단순화, 세이브/로드는 `has_save` 플래그). 실제 규칙/세이브/월드/NPC는 `game.blood`/`world.blood`/`npc.blood`/`save.blood`로 교체 필요.
- 애니메이션/FX: 전투 FX 4종(sword/skill/heal/defend)과 데미지 플로팅만 구현. 스프라이트/파티클/문 전환/낮밤 조명은 렌더 워커 담당.
- 마우스/터치 UI 없음(키보드 전용), 텍스트 입력은 ASCII/유니코드 키 이벤트 기반(브라우저 IME 조합 입력 미지원).
- 임의 한글 음절(코퍼스 밖)은 `?` 폴백 — KS X 1001 확장 권장.
- 오디오: 네이티브 출력 백엔드 없음, BGM 크로스페이드 없음, 뮤트는 gain 0 + 소스 stop(재개 시 처음부터; Go pause/resume과 유사하지만 위치 유지 아님).
- 성능: 1280×720 소프트웨어 프레임 렌더 tick 평균 ~14ms(헤드리스). 60fps는 충족하지만 120Hz 여유는 없음 — 더티 렉트/캐시/HTML 캔버스 레이어 최적화 여지.
- `proof/`는 루트 `.gitignore`로 커밋되지 않으므로 병합 후 `node blood/web/tools/proof.mjs`로 재생성.

## 8. 머지 노트 / 재생성

- **새 파일**: `blood/audio.blood`, `blood/input.blood`, `blood/i18n_catalog.blood`, `blood/ui.blood`, `blood/ui_atlas.blood`, `blood/ui_screens.blood`, `blood/ui_tests.blood`, `blood/ui_wasm.blood`, `blood/serve.mjs`, `blood/web/{index.html,host.js}`, `blood/web/ui/atlas_{16,22,30}.png`+`atlas_manifest.json`, `blood/web/assets/*.png`(7개, internal에서 복사), `blood/web/audio/*.wav`(21)+`audio_manifest.json`, `blood/web/data/locales/{ko,en}.yaml`, `blood/web/tools/{gen_audio.mjs,gen_i18n_embed.mjs,proof.mjs,gen_atlas.go.txt}`, `docs/BLOOD_UI_AUDIO_WAVE1.md`.
- **공유 파일 수정(최소)**:
  - `blood/package.blood`: `ffi: Ffi { symbols: ["bd_*"] }` 추가. `caps`는 추가하지 않음(main의 std.sys 사용과 충돌). 코어 워커가 package.blood를 바꿨다면 `ffi` 줄만 유지하면 된다.
  - `blood/i18n.blood`: `load_bundle`이 `embedded.locale_*_yaml()` 대신 `i18n_catalog.locale_*_yaml()`을 읽도록 변경(자기완결 로케일 복사본). 코어가 `embedded.blood`를 갱신해도 무관; `gen_embed.mjs`에서 locale을 빼도 된다.
  - `blood/.gitignore`: `dist/` 추가.
  - `blood/main.blood`, `blood/embedded.blood`, `blood/data.blood`, `blood/game.blood` 등은 미수정.
- **자기완결성**: 런타임/빌드/테스트는 Go가 필요 없다. 로케일은 `blood/web/data/locales`에 복사했고, 아틀라스 PNG+계량(`ui_atlas.blood`), WAV, 선택 이미지, WASM 호스트가 모두 `blood/` 안에 커밋된다. `gen_atlas.go.txt`는 원출처 기록용(빌드/테스트 미참여, Go 파일 확장자 아님). Go 삭제 후 `gen_atlas`를 다시 돌리려면 원본 `internal/data`/`font.otf`가 필요하지만 산출물은 이미 커밋되어 재생성 없이 동작한다.
- **재생성 명령**:
  - `node blood/web/tools/gen_i18n_embed.mjs` → `blood/i18n_catalog.blood`
  - `node blood/web/tools/gen_audio.mjs` → `blood/web/audio/*.wav` + manifest (Node만 사용)
  - `node blood/web/tools/proof.mjs` → `proof/blood-ui/` (Chrome + 빌드된 `blood/dist/blood_ui.wasm` 필요)
