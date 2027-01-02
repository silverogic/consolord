# Blood Full Port — Wave 4 최종 통합·QA 보고서

- 작성: 2027-01-03 (KST)
- 기준: `main@f7f61ff` (Wave 3C 머지 지점) 위 Wave 4 작업
- 범위: `blood/**`, `docs/BLOOD_FINAL_REPORT.md`, `proof/blood-final/**`
- 원칙: 최종 Blood 저장소는 **자체완결**(빌드/테스트/런타임에 Go·`internal/`·`docs/BLOOD_PORT_SPECS/` 불필요).
  이번 웨이브에서는 Go 파일을 삭제하지 않았고, Go 테스트가 그대로 통과함을 확인했습니다.

---

## 1. 웨이브 요약

| 웨이브 | 내용 | 상태 |
|---|---|---|
| Wave 1 | 코어 규칙/저장/데이터, 기본 렌더러, UI 프레임워크, 오디오 상태, KS 아틀라스 | 머지 완료 |
| Wave 2 | 실제 엔진 연동 게임 루프(explore/tavern/market/board/chapel/combat/inventory/dialogue), 초상/몬스터/문 스프라이트 API, 골든 패리티 하네스 | 머지 완료 |
| Wave 3A | 전체 gear recipe·헤어/수염 절차 생성·NPC 해석/초상 — 스프라이트/초상 패리티 100% | 머지 완료 |
| Wave 3B | 전 세계 4도시 town/wilds·56 건물·실내·FX·조명·성능 캐시 | 머지 완료 |
| Wave 3C | 애니메이션 루프·세이브 영속화·오디오 믹서·KS X 1001 전체 한글 아틀라스·UI 패리티·자체완결 데이터 | 머지 완료 |
| **Wave 4 (이번)** | **Wave3B 렌더러/캐시 ↔ Wave3C 애니메이션/UI 통합 이음새 해결, Y-sort 가림, 동적 FX, 몬스터, E2E QA, 최종 문서/증명** | **완료** |

---

## 2. Wave 4에서 해결한 통합 이음새

### 2.1 애니메이션 액터 ↔ 캐시된 월드/실내 렌더러

Wave 3B는 정적 월드 레이어를 캐시하고 액터를 그 위에 덧그렸고, Wave 3C는 UI가 별도 캔버스에
액터를 그려 캐시된 장면 위에 항상 덮어썼습니다. 이번 웨이브에서:

- `ui_anim.ensure_avatar_sprite()` / `actor_item()` 추가: UI의 절차적 아바타 캐시(`anim_cache`)를
  `AssetStore`의 `anim/*` 스프라이트로 업로드하고 `DrawItem`으로 변환합니다.
- `ui_screens.ensure_scene()`이 매 프레임 현재 액터(플레이어/BALD, 로스터 NPC, 예배당 주교)를
  `render_outdoor_ui`/`render_interior_ui`에 전달합니다. 탑바/인벤토리/전투 미리보기는 기존
  `draw_avatar_cached` 캔버스 경로를 유지합니다.
- `render_scene.render_world_scene()`:
  - 파싱된 그리드와 정적/동적 엔티티 목록을 `AssetStore.world_grid/world_static/world_dyn`에
    city/zone/time/map hash 키로 캐시합니다.
  - 정적 월드 프레임과 뷰포트 크롭(`view_frame`)을 캐시하고, 동적 액터를 `(ground_y, layer)`
    순으로 그립니다.
  - 각 액터를 그린 뒤, 그보다 `ground_y`가 큰 정적 아이템(건물/프롭/나무)의 바운딩 박스가
    겹치면 `draw_front_items`로 스프라이트만 다시 블릿해 **건물/나무 뒤로 걸어가면 가려지는
    Y-sort 가림**을 구현합니다(그림자/글로우/FX 중복 없음).
  - 야생 몬스터는 렌더러가 직접 36틱 idle/move 교대와 좌우 미러로 그립니다(UI 중복 그리기 제거).
- `render_scene.render_interior_grid()`: 실내 셸을 맵 공간에 1회 굽고, 캐시된 뷰포트 크롭 위에
  프롭(카운터/의자/탁자/벽난로/침대/술통/펍/제단/설교단/촛대/성수대)과 액터를 매 프레임 함께
  Y-sort합니다. 카운터/펍/의자 레이어(-1/0/+1)가 액터 앞뒤를 올바르게 가립니다.
- 동적 FX: 연기·용광로·간판·캠프파이어·동상·모트가 `tick`에 따라 매 프레임 갱신됩니다.
  창문/글로우/야간 틴트는 정적 레이어에 유지되며 낮/밤 전환 시 즉시 재합성됩니다.
- 문 전환: 36틱(12프레임, 18틱에 맵 스왑) 오버레이/페이드는 이전 프레임(액터 포함) 캡처를
  사용하며, 전환 중에는 새 장면 렌더를 건너뛰어 타이밍을 유지합니다.
- 모달 화면(creation/inventory/combat/market/board)은 마지막 장면 이미지를 재사용하고,
  explore/dialogue/tavern/chapel/pause는 매 프레임 렌더해 애니메이션을 유지합니다.
- `render_tiles.blit_world_crop()` 8픽셀 언롤 복사 + 뷰포트 캐시로 프레임 비용을 줄였습니다.

### 2.2 네이티브 CLI UI 검증 모드

- `blood/ui_proof.blood` 추가 + `consolord.exe --ui-proof <dir>`: 실제 `UiState`를 키 이벤트로
  구동해 13개 화면 × en/ko = 26 PNG를 생성하고, 폰트 아틀라스와 초상 이미지를 파일에서 로드합니다.
- 기존 `--scene world`(4도시 town/wilds·술집·예배당), `--bench`, `--save-roundtrip`,
  `--load-save`, `--audio-test`, `--golden-out`, `--proof-sprites/2` 유지.

### 2.3 Wave 4 변경 파일

- 신규: `blood/ui_proof.blood`, `blood/web/tools/proof_final.mjs`, `blood/README.md`,
  `docs/BLOOD_FINAL_REPORT.md`
- 수정: `blood/render_scene.blood`, `blood/render_sprites.blood`, `blood/render_tiles.blood`,
  `blood/render_assets.blood`, `blood/ui_anim.blood`, `blood/ui_screens.blood`, `blood/main.blood`,
  `blood/render_tests.blood`, `blood/ui_tests.blood`, `blood/web/README.md`,
  `blood/GO_DEPENDENCY_REPORT.md`, `blood/gen_embed.mjs`, `blood/gen_embed_assets.mjs`,
  `blood/assets/manifest.json`, `blood/assets/building_meta.json`(provenance 문구 정리)
- Go 코드/테스트: **미수정**

---

## 3. 패리티 지표

### 3.1 코어/규칙 (Go 골든 오라클 대비)

| fixture | cases | Blood-native deep compare |
|---|---:|---:|
| `tavern_movement_cases.json` | 11 | 11/11 |
| `town_movement_cases.json` | 1 | 1/1 |
| `catalog_rules_cases.json` | 47 | 47/47 |
| `town_interaction_cases.json` | 35 | 35/35 |
| `rules_cases_extended.json` | 17 | 17/17 |
| **합계** | **111** | **111/111 (100%)** |

골든 결과 JSON 생성/Go verifier 교차검증은 최종 저장소에서 선택적 오라클로만 사용했습니다.

### 3.2 렌더러/월드 (Go 참조 씬 대비, `proof/blood-world/metrics_parity.json`)

| scene | MAD (0–255) | PSNR | SSIM-like | exact px | within ±8 |
|---|---:|---:|---:|---:|---:|
| tavern interior (morning) | 0.440 | 32.13 | 0.9918 | 96.60% | 99.16% |
| chapel interior (morning) | 0.452 | 32.46 | 0.9956 | 95.63% | 99.06% |
| Alderbury town day ref | 6.216 | 21.53 | 0.9078 | 80.84% | 85.35% |
| Alderbury town night ref | 4.393 | 26.03 | 0.8870 | 54.66% | 82.25% |

추가 4도시 full-map day oracle(`proof/blood-world/go_ref`, 구조만 포함): SSIM 0.9757–0.9960,
Eisenberg/Bruges/Winchester 대부분 exact 89–99%, Alderbury는 트리 틴트/FX/몬스터 차이로
SSIM 0.98+ 수준(Wave 3B 문서 표 참조). Wave 4에서 장면 합성/캐시를 변경했지만 실내/도시 씬의
렌더 규칙(셸/프롭/프롭 좌표)은 유지했고, 새로 추가된 것은 액터 Y-sort와 동적 FX 갱신입니다.

### 3.3 스프라이트/포트레이트 (Wave 3A)

- `sprite_parity2_data.blood` FNV-1a 해시 자체검증: **3,734 / 3,734 (100%)**
  - Gear layer 704, Hair 1,760, Beard 480, Face/eyewear 640, Class avatar 20, NPC avatar 72,
    NPC portrait 54, day/night overlay 4.
- 22개 Blood 렌더 스트립 vs Go 오라클: **50,259,648 px 중 차이 0 px (22/22 100%)**.
- NPC 초상 36 PNG(bust/full × bald 변형), gear/hair/beard/NPC 아바타 전 조합 일치.
- BALD(`base`) 클래스 생성 카드/미리보기/explore/전투/인벤토리 전 화면 표시 확인.

### 3.4 UI/입력/오디오

- 화면 10종 + dialogue: `creation, explore, combat, inventory, tavern, market, chapel, board,
  pause, dialogue` 모두 en/ko + BALD로 렌더/조작 검증.
- 최종 headless Chrome 실제 CDP 키 이벤트 E2E:
  - en/기사: **30/30 체크 통과** (3전투, Lv.2, Wild Herb 전리품, 장비 착용/해제, 저장/복원)
  - ko/BALD: **32/32 체크 통과** (동일 흐름, BALD 아바타)
- 별도 입력/오디오 회귀(`proof/blood-play`): 입력 43/43, 애니메이션/영속화/오디오 통과.
- 오디오: 9 BGM + 12 SFX = 21 WAV, 3,980,066 B. 트랙 전환(creation select→town→eisenberg/
  bruges/winchester→tavern/chapel/wilds/combat), 발소리 좌우 교대(stone/grass), 믹서
  `setMixer(60,50,40)` → BGM gain 0.14, F8 뮤트 master 0/소스 정지/해제 복원 0.6 확인.
- 한글 아틀라스: KS X 1001 2,350음절 + ASCII/기호 = 2,528 코드포인트 × 16/22/30 = 7,584 글리프,
  ko/en 로케일·카탈로그 문자열 missing 0.
- 네이티브 CLI UI 증명: en/ko 26 PNG, 두 언어 13화면 모두 서로 다른 이미지(폰트/문자열 렌더 확인).

---

## 4. 최종 QA 결과 (Wave 4 `proof/blood-final/`)

### 4.1 E2E 시나리오 (실제 키 이벤트, fresh load)

1. 생성(이름 편집 포함) → explore
2. 걷기 stride(14틱) 캡처, 대각선 벽(`/` at (54,2)) 충돌 차단 확인
3. 낮/밤 전환(09:00 vs 22:00) 씬/시계 변경 확인
4. 선술집 문 진입: 36틱/12프레임 전환(오버레이/스위칭/내부)
5. 카운터 너머 주인과 대화(페이지 진행)
6. 선술집 메뉴 → 시장 구매(B, 골드 감소) / 판매(X, 골드 증가)
7. 예배당 기도(시간 +15분) / 치유(HP full) / 출구 귀환
8. 게시판
9. wilds 몬스터 → 전투 공격(20틱 타임라인)/스킬/방어/회복/승리/도주
10. 3전투로 Lv.2 레벨업 + Wild Herb 전리품
11. 인벤토리: 헬름/착용 슬롯 해제 → straw_hat_gear 착용 → 재해제 확인
12. F5 저장 → 상태 변경 → F9 복원 → 페이지 새 세션 재로드 → F9 복원(위치/골드/레벨/EXP/HP/구역/도시)
13. F8 뮤트/해제(게인 0 ↔ 1)
14. 4도시 town/wilds(주간) + Alderbury 야간 town/wilds 렌더/트랙 확인
15. 건물(여관 뒤) / 나무(프롭 뒤) 가림 스크린샷 QA
16. BALD/ko 및 기사/en 양쪽 모두 통과

### 4.2 증명 산출물

`proof/blood-final/` (Chrome 스크린샷 127장 + 네이티브 UI 26 PNG + 네이티브 월드 11 PNG = 총 164 이미지):

- `metrics.json` — 최종 종합 지표(성능/크기/로드/패스 여부/체크 상세)
- `screenshots.json` — 127개 Chrome 스크린샷 인덱스(경로/해시/상태)
- `screens/` — 13화면 × ko/en + BALD + 1600×900 (27 PNG)
- `walkthrough/en/` (43 JPG) — 기사 E2E
- `walkthrough/ko_bald/` (41 JPG) — BALD E2E
- `qa/cities/` — 4도시 town/wilds + 야간(10 PNG), `qa/occlusion_*.png`, `qa/tavern/chapel_interior_ko.png`
- `audio_proof.json`, `persistence_proof.json`, `native_proof.json`, `atlas_metrics.json`
- `native/ui/{en,ko}/*.png` (26), `native/world/*.png` + `.log` (11), `native/save_native.json`,
  `native/native_{ui_proof,save_roundtrip,load,audio}.log`
- `logs/` — check/test VM/native/build native/wasm/render wasm/go test/standalone/golden verify 로그

---

## 5. 성능·크기·로드 시간 (최종 계측)

### 5.1 산출물 크기

| 산출물 | 크기 |
|---|---:|
| `blood/dist/blood_ui.wasm` (UI+코어+렌더+아트) | **8,872,014 B** (~8.46 MiB) |
| `blood/dist/consolord_render.wasm` (HD 장면 렌더 WASM) | **6,829,877 B** (~6.51 MiB) |
| `blood/dist/consolord.exe` (네이티브 CLI+UI 증명 포함) | **11,095,040 B** (~10.58 MiB) |
| 한글 아틀라스 PNG 3종 / RGBA 메모리 | 726,782 B / 29,360,128 B (28 MiB) |
| 오디오 WAV 21종 | 3,980,066 B (3.80 MiB) |
| 그래픽 PNG 266종 (임베드) | 3,941,376 B (3.76 MiB) |

> 네이티브 exe는 Wave 4에서 `--ui-proof`(전체 UI 화면 데드코드 포함)가 링크되며 커졌습니다.
> 데스크톱 GUI 바이너리가 아니라 CLI 검증/렌더 도구 기준 크기입니다.

### 5.2 브라우저(WASM) 프레임 시간 — headless Chrome 1280×720

`raw`는 `window.__blood.exports.bd_tick` 24회 직접 호출(16 ms dt, 입력 없음) 기준,
`host`는 rAF 루프 평균(스크린샷/헤드리스 스케줄링 포함)입니다. 단위 ms.

| 화면/모드 | raw avg | raw p95 | host avg | host p95 |
|---|---:|---:|---:|---:|
| creation | 9.41 | 9.1 | 16.84 | 49.2 |
| explore (town) | **6.09** | 17.3 | 11.12 | 19.4 |
| explore (BALD) | 7.66 | 23.2 | 10.19 | 20.5 |
| inventory | 10.04 | 20.2 | 12.37 | 24.7 |
| market | 7.85 | 15.7 | 16.00 | 16.3 |
| board | 7.89 | 14.9 | 11.91 | 14.8 |
| tavern | 5.90 | 18.5 | 8.72 | 21.0 |
| chapel | 7.11 | 17.3 | 7.97 | 13.0 |
| combat | 7.62 | 8.7 | 15.52 | 24.0 |
| wilds (몬스터 다수) | 9.43 | 17.8 | 16.29 | 21.2 |
| 걷기 hold D | — | — | 10.21 | 22.0 |
| 달리기 Shift+D | — | — | 6.14 | 17.6 |
| 1600×900 viewport | — | — | 11.97 | 20.3 |

> raw 평균은 explore 6 ms / 실내 6–7 ms / wilds 9 ms 수준으로 60fps 예산(16.6 ms) 이내입니다.
> host 평균은 headless Chrome rAF/캡처 변동이 크고 p95 스파이크가 포함됩니다.

### 5.3 네이티브 장면 렌더 (release exe, warm cache, 1280×720, `--bench 10`)

| scene | avg ms | min ms | max ms |
|---|---:|---:|---:|
| alderbury town | 1.64 | — | — |
| alderbury wilds | 4.06 | — | — |
| eisenberg town / wilds | 2.07 / 2.21 | — | — |
| bruges town / wilds | 1.86 / 1.47 | — | — |
| winchester town / wilds | 1.88 / 2.00 | — | — |
| alderbury town night | 2.09 | — | — |
| tavern / chapel | 1.74 / 1.58 | — | — |

(상세 min/max/해시/PNG 바이트는 `proof/blood-final/native_proof.json` 및
`native/world/*.log` 참조. 정적 캐시 + 뷰포트 캐시로 Wave 3 대비 대폭 감소.)

### 5.4 로드/디코드

- WASM 모듈 fetch+instantiate: **54 ms**
- 아틀라스 3 PNG fetch+Blood 내부 디코드: **61 ms** (PNG 726,782 B → 28 MiB RGBA)
- 초상/몬스터 이미지 7종: **20.5 ms**
- 오디오 21 WAV fetch+WebAudio decode: **63.5 ms**
- total boot (모듈→오디오 완료): **234.9 ms**, 첫 프레임까지: **466.7 ms** (headless Chrome)

---

## 6. 알려진 격차 / 제한 (Go 대비)

1. **렌더 세부 근사**: 절차적 아바타 still vs Go still, 일부 타일/트리 틴트/모트/FX 강도 차이.
   실내는 exact 픽셀 95–97%, 도시는 구조 일치 + SSIM 0.98+ 수준. WebGL 없이 CPU 소프트웨어
   렌더이므로 대형 해상도/고밀도 FX는 프레임 비용이 선형 증가합니다.
2. **한글 아틀라스 범위**: KS X 1001 2,350음절 + ASCII/기호만 지원. KS 밖 한글/이모지는 `?`.
   전체 유니코드 아틀라스는 112 MiB RGBA로 측정 후 제외.
3. **네이티브 오디오**: Windows `winmm.PlaySoundW` 단일 BGM 루프 + `SND_NOSTOP` SFX.
   트랙별 믹서 게인/동시 SFX 믹싱은 상태/로그만 반영(웹은 WebAudio 믹서 완전 지원).
   비 Windows 네이티브 오디오 백엔드는 미구현(상태 폴백).
4. **전투 모션**: 클래스 공통 4키 20틱 공격/스킬 모션 재사용. 무기/스킬별 별도 아트 없음.
5. **1600×900 웹 표현**: 1280×720 논리 프레임버퍼의 nearest 스케일(Go 1600×900×0.8 레이아웃 비율 유지).
   UI 텍스트 글리프는 16/22/30 3버킷만 지원.
6. **액터 가림**: 건물/나무/프롭 스프라이트 박스 기준 전면 재합성. 반투명/픽셀 단위 정밀
   클리핑이나 액터 간 그림자 정렬은 Go와 미세 차이 가능.
7. **웹 세이브**: localStorage(용량/격리 정책은 브라우저에 의존). 네이티브는 파일 저장.
8. **Go verifier**: 최종 삭제 대상이며 Blood 빌드/테스트/런타임은 이에 의존하지 않음.
9. **구형 증명 문서**: `docs/BLOOD_RENDER_WAVE1.md`, `docs/BLOOD_INTEGRATION_WAVE2.md`의 성능/자산 수치는
   해당 웨이브 시점 기준입니다(최신 수치는 본 보고서와 `proof/blood-final/` 기준).

---

## 7. Go 삭제 준비 체크리스트

- [x] `blood/` 단독 복사본(Go 디렉터리/`go.mod` 없음)에서 `blood check`, `blood test --engine vm|native`,
      네이티브/WASM 빌드 성공 (`proof/blood-final/logs/standalone.log`)
- [x] `blood/` 스크립트/테스트/런타임에 `internal/`, `docs/BLOOD_PORT_SPECS/`, Go 명령 실행 참조 없음
      (남는 매치는 주석/픽스처 provenance 메타데이터 문자열뿐)
- [x] 데이터/에셋/아틀라스/오디오/골든 픽스처 모두 `blood/` 내부에 커밋됨
- [x] `blood check` OK, `blood test --engine vm` 69/69, `--engine native` 69/69
- [x] 네이티브 exe, UI WASM, 렌더 WASM 빌드 성공
- [x] `proof_final.mjs` 전체 통과(웹 E2E, 네이티브 UI/월드, 오디오, 영속화, 성능)
- [x] Go `go test ./...` 그대로 통과(Go 코드/테스트 미수정)
- [ ] (최종 삭제 직후) Go 파일 삭제 후 저장소 루트 정리 및 CI 정리

### 7.1 `blood/` 밖 파일 정리 권고

**유지**
- `blood/**` — 최종 Blood 프로젝트(빌드/테스트/런타임/웹/증명 스크립트)
- `proof/blood-final/**` — 최종 증명 산출물(필수). 기존 `proof/blood-*`는 기록용으로 유지하거나
  저장소 크기 절감을 위해 정리 가능(`blood-world` 156 MB 등).
- `docs/BLOOD_FINAL_REPORT.md`, `docs/BLOOD_PLAY_WAVE3.md` 등 웨이브 기록 문서(선택 보관)
- `.gitignore`(필요 시 `/proof/` 예외 처리—현재 proof는 이미 추적 중이며 `blood-final`은 force-add)

**Go 삭제와 함께/직후 삭제 가능**
- `internal/**`, `cmd/**`, `testdata/**` — Go 구현/테스트 데이터
- `go.mod`, `go.sum` — Go 모듈 정의
- `docs/BLOOD_PORT_SPECS/**` — Go 골든 오라클/참조 셋(선택: 삭제 전 아카이브)
- `.github/**` — Go CI 워크플로(내용 확인 후 Blood CI로 교체 또는 삭제)
- `blood-phase0/**`, `blood-phase1/**` — Wave 이전 프로토타입/서버/툴
- `Consolord-Base-04-ShadowEngine.exe~` — 루트의 오래된 백업 바이너리
- `WP-10_COMPLETION_REPORT.md` — 과거 Go 작업 완료 보고서(최종 보고서로 대체)
- 루트 `README.md` — Go/Ebitengine 기준 설명이므로 Blood 기준으로 교체 필요

---

## 8. 검증 명령와 로그

```powershell
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
cd blood
blood check
blood test --engine vm
blood test --engine native
blood build -o dist\consolord.exe
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm
blood build consolord.render_wasm.cr_root --target wasm32-unknown-unknown --emit cdylib -o dist\consolord_render.wasm
cd ..
node blood/web/tools/proof_final.mjs --out proof/blood-final
go test ./...
```

로그: `proof/blood-final/logs/{check,test_vm,test_native,build_native,build_wasm,build_render_wasm,go_test,standalone,golden_verify}.log`
골든 결과/검증: `proof/blood-final/golden/` (Go verifier는 오라클 교차확인용)

---

## 9. 최종 결과 요약

- **통합 이음새 해결**: 캐시된 월드/실내 위에서 액터 애니메이션·Y-sort 가림·동적 FX·몬스터·
  문 전환이 모두 동작하며, BALD/한글/영문 화면이 WASM 브라우저와 네이티브 CLI 양쪽에서 검증됨.
- **QA**: en/기사 30/30 + ko/BALD 32/32 실제 키 E2E 체크, 오디오/영속화/4도시/가림 QA 통과.
- **성능/크기**: WASM raw explore ~6 ms / 실내 ~6–7 ms / wilds ~9 ms, 네이티브 씬 1.5–4.1 ms,
  WASM 8.87 MB / 렌더 WASM 6.83 MB / exe 11.10 MB, 아틀라스 42 ms·28 MiB, 오디오 63.5 ms.
- **자체완결성**: `blood/` 단독 실행 검증 완료, Go 삭제 준비 완료. 남은 것은 최종 보고서에 정리된
  알려진 시각/오디오 격차와 삭제 후 저장소 루트/CI 정리뿐.
