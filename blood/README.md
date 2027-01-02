# Blood Full Port (Consolord) — Wave 4 Final

Consolord를 **Blood 언어**로 전체 이식한 최종 패키지입니다. 이 디렉터리(`blood/`)는
**빌드·테스트·런타임 모두 자체완결**이며 Go(`internal/`, `docs/BLOOD_PORT_SPECS/`,
Go 툴체인)에 의존하지 않습니다. Go 참조 구현은 최종 삭제 예정이며, 현재 저장소에는
오라클 비교용으로만 남아 있습니다.

- 4도시 town/wilds, 56개 건물 변형, 실내(술집·예배당), FX/조명, 절차적 캐릭터/기어/헤어/NPC 초상
- 1280×720 UI 10종 화면 + 대화, 실제 코어 엔진 상태/전투/경제/퀘스트/세이브
- 애니메이션 게임 루프(걷기/달리기/공격/앉기/서기/대화/문), Y-sort 가림 처리, 몬스터
- WebAudio 믹서 + localStorage 영속화, KS X 1001 전체 한글 아틀라스(3크기)
- 네이티브 CLI(장면 렌더/UI 화면/세이브 라운드트립/오디오/골든 결과)

최종 검증 결과·패리티 지표·성능·남은 격차는 [`docs/BLOOD_FINAL_REPORT.md`](../docs/BLOOD_FINAL_REPORT.md),
웹 호스트 세부는 [`blood/web/README.md`](web/README.md)를 참고하세요.

## 1. Blood 툴체인 (최소 설치/실행)

이 저장소에는 Blood 컴파일러가 포함되지 않습니다. Windows 기준:

```powershell
# Blood 0.0.30 + LLVM 23.1.7 (이미 설치된 경로)
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
blood --version   # blood 0.0.30
```

Go는 필요 없습니다. Node.js는 웹 서버/증명 스크립트/자산 재생성에만 선택적으로 사용합니다.

## 2. 빌드

```powershell
cd blood
blood check
blood test --engine vm
blood test --engine native

# 네이티브 CLI exe (장면/UI/세이브/오디오/골든 모드 포함)
blood build -o dist\consolord.exe

# 웹 UI WASM cdylib (freestanding, 0 imports)
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm

# 웹/네이티브 공용 HD 장면 렌더 WASM cdylib
blood build consolord.render_wasm.cr_root --target wasm32-unknown-unknown --emit cdylib -o dist\consolord_render.wasm
```

웹 실행:

```powershell
# 저장소 루트에서
node blood/serve.mjs --port 8765
# 브라우저: http://127.0.0.1:8765/?screen=creation&lang=ko
```

`?screen=creation|explore|combat|inventory|tavern|market|chapel|board|pause|dialogue`,
`?lang=ko|en`, `?embed=1`(데모 UI 숨김/뷰포트 맞춤), `?fresh=1`(저장 옵션/세이브 무시)를 지원합니다.

## 3. 조작법

| 키 | 동작 |
|---|---|
| `WASD` / 방향키 | 이동(누르고 있으면 14틱 간격 걷기, `Shift`와 함께면 9틱 달리기), 메뉴 커서 |
| `E` / `Enter` / `Space` | 상호작용(NPC→시설→좌석), 대화 진행, 확인 |
| `Esc` | 뒤로/닫기, explore에서 일시정지 메뉴 |
| `1-5` | 생성 직업 선택(1=base BALD), 전투 공격/스킬/방어/회복/도주, 시설 선택 |
| `I` / `Tab` | 인벤토리/장비(Tab 슬롯↔가방, Enter 착용/사용, `U` 해제, `Q`/`E` 회전) |
| `M` / `T` / `C` / `B` | 시장 / 선술집 / 예배당 / 게시판 |
| `F` / `G` | 현재 마을 몬스터와 전투 / town↔wilds 전환 |
| `N` / `T` (생성) | 이름 편집 / BGM 트랙 순환 |
| `F2` / `F8` | KO↔EN / 뮤트 |
| `F5` / `F9` | 빠른 저장 / 불러오기(웹은 localStorage `consolord.save.v1`) |
| `1-6` | 일시정지 메뉴(저장/불러오기/언어/사운드/타이틀/계속) |

## 4. 화면

`creation`(5직업 카드/BALD 미리보기/이름/BGM), `explore`(실시간 HD 씬+HUD+사이드 패널),
`dialogue`(NPC 초상/페이지), `combat`(214px 절차적 주인공+몬스터+FX+로그),
`inventory`(장비 슬롯/가방/미리보기), `tavern`(실내 씬+메뉴), `market`(시세/구매/판매),
`chapel`(실내 씬+기도/치유), `board`(퀘스트), `pause`(오버레이).

## 5. 네이티브 CLI 모드

```powershell
.\dist\consolord.exe --scene world --city alderbury --zone town --time noon --width 1280 --height 720 --out town.png --bench 10
.\dist\consolord.exe --scene doors --out doors.png
.\dist\consolord.exe --ui-proof proof\ui            # 모든 화면 en/ko 26 PNG + 텍스트 렌더/이미지 로드
.\dist\consolord.exe --save-roundtrip save.json --name Test --class knight
.\dist\consolord.exe --load-save save.json
.\dist\consolord.exe --audio-test                   # winmm PlaySoundW 프로브
.\dist\consolord.exe --golden-out proof\golden       # 골든 결과 JSON 생성
.\dist\consolord.exe --proof-sprites out --proof-sprites2 out2
```

`--scene world`는 `--city alderbury|eisenberg|bruges|winchester`,
`--zone town|wilds|tavern|chapel`, `--time morning|noon|evening|night`,
`--player-x/--player-y/--facing/--class/--bald`, `--tick`, `--door-style/--door-open` 등을 지원합니다.

## 6. 테스트/증명

```powershell
cd blood
blood check                    # ok
blood test --engine vm         # 69/69
blood test --engine native     # 69/69

# 저장소 루트에서 (headless Chrome + Node 필요)
node blood/web/tools/proof_final.mjs --out proof/blood-final
node blood/web/tools/proof_play.mjs --out proof/blood-play
node blood/web/tools/proof_integrate.mjs --out proof/blood-integrate
```

`proof_final.mjs`는 최종 통합 증명입니다:
- 13개 화면 × ko/en + BALD + 1600×900 = 29장 스크린샷, 도시 4개 town/wilds(주/야간 포함), 가림/실내 QA
- en/기사, ko/BALD 실제 키 이벤트 E2E: 생성→이름→explore(걷기/대각선 충돌/낮·밤)→술집 문(36t/12프레임)→
  주인 대화→시장 구매/판매→예배당→게시판→wilds 전투(공격/스킬/방어/회복/도주)→레벨업/전리품→
  인벤토리 착용/해제→F5 저장→페이지 재로드→F9 복원→F8 뮤트
- 오디오(트랙 전환/발소리/믹서/뮤트), 영속화, WASM/네이티브 프레임 ms, 아틀라스/오디오 로드 계측
- 네이티브 CLI UI 26 PNG + 4도시 town/wilds·술집·예배당 장면 렌더/벤치 + 세이브/오디오 프로브

## 7. 프로젝트 구조

| 파일/디렉터리 | 역할 |
|---|---|
| `core_tests.blood`, `port_tests.blood`, `rules_extended.blood`, `core_harness.blood` | 코어 규칙/골든 패리티 테스트, 골든 결과 생성 |
| `game.blood`, `world.blood`, `data.blood`, `save.blood`, `quests.blood` | 엔진 상태/전투/경제/맵/이동/저장/퀘스트 |
| `char_core.blood`, `body_pose.blood`, `motion.blood`, `render_char.blood` | 절차적 캐릭터/포즈/모션/공격/초상 |
| `gear*.blood`, `hair_*.blood`, `npc_resolve.blood`, `npc.blood`, `sprite_entities.blood` | 기어 레시피/헤어·수염/NPC 해석/몬스터·문 스프라이트 API |
| `render.blood`, `render_assets.blood`, `render_tiles.blood`, `render_sprites.blood`, `render_scene.blood` | RGBA 프레임/PNG, 에셋 캐시, 타일/건물/프롭/FX, 실내 셸, Y-sort 장면 합성 |
| `render_wasm.blood`, `assets_gen.blood`, `maps_gen.blood` | 렌더 WASM 엔트리, 임베드 PNG/맵/건물 메타 |
| `ui.blood`, `ui_screens.blood`, `ui_anim.blood`, `ui_atlas.blood`, `ui_wasm.blood`, `i18n*.blood`, `input.blood`, `audio*.blood` | 1280×720 UI/텍스트/아틀라스/애니메이션/입력/오디오/ABI |
| `main.blood`, `ui_proof.blood` | 네이티브 CLI(장면/UI/세이브/오디오/골든/증명) |
| `embedded.blood`, `i18n_catalog.blood` | 자체완결 임베드 데이터(생성물) |
| `data_source/**`, `assets/**`, `testdata/golden/**` | 커밋된 데이터·PNG·정적 골든 픽스처 |
| `web/**` | 브라우저 호스트(`index.html`, `host.js`), 아틀라스 PNG, WAV, 증명 스크립트 |
| `gen_embed.mjs`, `gen_embed_assets.mjs`, `web/tools/*.mjs` | Node 자산/임베드 재생성기(Go 불필요) |
| `web/tools/gen_atlas.go.txt` | 오프라인 아틀라스 생성 오라클(실행 불필요, 출력물 커밋됨) |
| `*_tests.blood`, `testdata/golden/*.json` | Blood VM/네이티브 테스트 |

## 8. 자체완결 데이터/에셋 재생성

모두 `blood/` 내부 파일만 읽습니다(Go/외부 경로 없음):

```powershell
cd blood
node gen_embed.mjs                              # data_source/** + testdata/golden/** -> embedded.blood
node web/tools/gen_i18n_embed.mjs               # data_source/locales/*.yaml -> i18n_catalog.blood
node gen_embed_assets.mjs                       # assets/** + maps/world.yaml + building_meta.json -> assets_gen.blood, maps_gen.blood
node web/tools/gen_audio.mjs                    # -> web/audio/*.wav + audio_manifest.json
```

- 한글 아틀라스(`web/ui/atlas_*.png`, `ui_atlas.blood`)는 `web/tools/gen_atlas.go.txt`(오프라인
  오라클, Go + `golang.org/x/image`)의 커밋된 출력물입니다. 빌드/테스트/런타임은 이 파일을
  컴파일하지 않으며, 결과물은 `data_source/**` + `testdata/golden/catalog_export.json`만으로 생성됩니다.
- `testdata/golden/*.json`은 Go 오라클에서 추출된 정적 픽스처(메타데이터에 출처 문자열 포함)이며
  Blood 테스트/런타임은 임베드된 사본만 사용합니다.
- `web/assets/*.png`는 초상/전투 몬스터용 선택 이미지(없어도 WASM 내장 렌더가 폴백).

## 9. 알려진 제한

- 폰트 아틀라스는 KS X 1001 한글 2,350자 + ASCII/기호(총 2,528 코드포인트 × 3크기)만 포함합니다.
  KS 범위 밖 한글/이모지는 `?`로 폴백합니다(전체 유니코드는 112 MiB RGBA라 제외).
- 웹 호스트는 1280×720 논리 프레임버퍼를 뷰포트에 nearest 스케일링합니다(1600×900도 동일 비용).
- 네이티브 오디오는 Windows `winmm.PlaySoundW` 단일 트랙 루프 + `SND_NOSTOP` SFX로,
  트랙별 믹서 게인은 상태/로그만 반영됩니다. 웹은 WebAudio 믹서(마스터/BGM/SFX)를 완전 지원합니다.
- 전투 스킬/공격 모션은 클래스 공통 4키 20틱 타임라인이며 무기/스킬별 별도 아트는 없습니다.
- 정적 배경/실내 셸/뷰포트 크롭은 캐시되지만, 애니메이션 액션/가림 재합성·동적 FX·모트는
  매 프레임 CPU 소프트웨어 렌더입니다(WebGL 미사용).
- 네이티브 세이브는 파일, 웹 세이브는 `localStorage`이며 형식은 동일한 스키마입니다.
- Go 참조 렌더와의 미세한 차이(절차적 아바타 still, 일부 FX/타일 근사)는 최종 보고서에 정리되어 있습니다.
