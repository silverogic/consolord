# Blood web host (Wave 4 final integration)

브라우저용 Blood WASM 호스트(`index.html` + `host.js`)입니다.
단일 `blood_ui.wasm` 모듈이 실제 코어 엔진, HD 장면 렌더러, 1280×720 UI, 절차적
캐릭터/모션 애니메이션, 오디오 명령 큐, localStorage 영속화를 모두 실행합니다.
내부 프레임버퍼는 1280×720이며 호스트가 뷰포트에 맞춰 letterbox/nearest 스케일합니다
(1600×900 증명 포함, 1280×720 논리 레이아웃 = Go 1600×900 레이아웃의 0.8 비율).

## 실행

```powershell
# blood/ 에서 freestanding wasm 빌드
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm
# 저장소 루트에서 정적 서버
node blood/serve.mjs --port 8765
# 또는
node blood/web/serve.mjs --port 8765
```

`http://127.0.0.1:8765/?screen=creation&lang=ko` 를 여세요
(`explore|dialogue|combat|inventory|tavern|market|chapel|board|pause`).
`?embed=1`은 데모 크롬을 숨기고 캔버스를 뷰포트에 맞추며, `?fresh=1`은 저장된
옵션/세이브 복원을 건너뜁니다.

## 조작

- `WASD`/방향키 이동(누르고 있으면 14틱 간격 걷기, `Shift`와 함께 9틱 달리기),
  `E`/`Enter` 상호작용/확인, `Esc` 메뉴/뒤로
- `1-5` 직업/전투 액션, `I`/`Tab` 인벤토리, `Q`/`E` 미리보기 회전
- `M` 시장, `T` 선술집, `C` 예배당, `B` 게시판, `F` 전투, `G` wilds/town,
  `N` 이름(생성), `T` BGM 순환(생성)
- `F2` KO/EN, `F8` 뮤트, `F5`/`F9` 저장/불러오기
- 세이브는 `localStorage["consolord.save.v1"]`에 전체 엔진 저장 JSON으로 기록되고,
  옵션(언어/뮤트/마스터·BGM·SFX 볼륨)은 `consolord.options.v1`에 저장되어 새 세션에서
  자동 복원됩니다.
- 믹서 API: `window.__blood.setMixer(master, bgm, sfx)`, `getMixer()`. 호스트 BGM/SFX
  게인은 `trackVolume * bgm%`, `0.45 * sfx%`, 마스터 게인은 `master%`(뮤트 시 0)입니다.

## 구현 메모

- **장면/가림**: `ui_screens`가 플레이어/NPC의 절차적 아바타 캔버스를 `AssetStore`의
  `anim/*` 스프라이트로 업로드하고, 매 프레임 `render_outdoor_ui`/`render_interior_ui`에
  `DrawItem`으로 전달합니다. 월드 렌더러는 `(ground_y, layer)` Y-sort로 액터를 그리고,
  액터보다 앞선(`ground_y`가 큰) 정적 건물/프롭/나무를 스프라이트 패스로 다시 합성해
  가림을 구현합니다. 야생 몬스터도 렌더러가 직접 애니메이션합니다.
- **캐시**: 파싱된 그리드/정적·동적 엔티티 목록/정적 월드 프레임/뷰포트 크롭을
  `AssetStore`에 캐시합니다(`world_items_key`, `static_frame`, `view_frame`, `interior_frame`).
  실내는 셸을 맵 공간에 1회 굽고, 프롭+액터를 캐시된 뷰포트 크롭 위에서 직접 Y-sort합니다.
- **FX**: 건물 창문/글로우/연기/용광로/간판, 캠프파이어/동상, 모트가 tick에 따라 매 프레임
  갱신됩니다. creation/inventory/combat/market/board 같은 모달 화면은 마지막 장면 이미지를
  재사용해 비용을 줄입니다.
- **문 전환**: 36틱(12프레임) 오버레이, 18틱에 맵 스왑, 페이드 인/아웃.

## 자산/데이터 (모두 `blood/` 내부, 자체완결)

| 경로 | 내용 | 재생성 |
|---|---|---|
| `ui/atlas_{16,22,30}.png` + `atlas_manifest.json` | KS X 1001 한글 2,350자 + ASCII/기호 = 2,528 코드포인트 × 3크기; 727 KiB PNG / 28 MiB RGBA / ~42 ms 디코드 | `web/tools/gen_atlas.go.txt` (오프라인 오라클, 출력물 커밋됨) |
| `audio/bgm_*.wav`, `audio/sfx_*.wav` + `audio_manifest.json` | BGM 9 + SFX 12, 모노 16-bit PCM, 총 3.98 MB | `node blood/web/tools/gen_audio.mjs` |
| `assets/*.png` | 초상/몬스터/장면 선택 이미지(없으면 절차적 폴백) | `blood/web/assets` 커밋 사본 |
| `../data_source/{data,locales}/**`, `font.otf`, `hangul_ksx1001.txt` | 카탈로그/로케일/폰트/KS 목록 | `node blood/gen_embed.mjs`, `node blood/web/tools/gen_i18n_embed.mjs` |
| `../testdata/golden/*.json` | Blood 패리티 테스트용 정적 골든 픽스처 | 커밋 사본(Go 런타임 불필요) |

## 네이티브 CLI (`blood/dist/consolord.exe`)

`--ui-proof <dir>`(모든 UI 화면 en/ko 26 PNG + 텍스트/이미지 로드),
`--scene world`(4도시 town/wilds·술집·예배당, `--bench`),
`--save-roundtrip <file>`, `--load-save <file>`, `--audio-test`(winmm `PlaySoundW`),
`--golden-out <dir>`, `--proof-sprites <dir>`, `--proof-sprites2 <dir>`.

## 증명

```powershell
node blood/web/tools/proof_final.mjs --out proof/blood-final     # Wave 4 최종 통합/QA/성능/네이티브
node blood/web/tools/proof_play.mjs --out proof/blood-play       # Wave 3 게임플레이 회귀
node blood/web/tools/proof_integrate.mjs --out proof/blood-integrate  # Wave 2 회귀
```

`proof/blood-final/` 산출물:
- `screens/` 13화면 × ko/en + BALD + 1600×900 (29장)
- `walkthrough/en/`(기사)와 `walkthrough/ko_bald/`(BALD) 43단계 실제 키 E2E:
  생성/이름 → explore(걷기 stride, 대각선 벽 충돌, 낮/밤) → 술집 문 36t/12프레임 →
  주인 대화 → 선술집 메뉴 → 시장 구매/판매 → 예배당 기도/치유 → 게시판 →
  wilds 몬스터 → 전투(공격/스킬/방어/회복/승리/도주) → 레벨업/전리품 →
  인벤토리 착용/해제 → F5 저장 → F9 복원 → 새 세션 재로드 복원 → F8 뮤트
- `qa/cities/` 4도시 town/wilds 주·야간, `qa/occlusion_*` 가림 스크린샷, 실내 QA
- `audio_proof.json`, `persistence_proof.json`, `native_proof.json`,
  `atlas_metrics.json`, `screenshots.json`, `metrics.json`
- `native/ui/` en/ko 26 PNG, `native/world/` 4도시 town/wilds·술집·예배당 PNG/로그

## 성능 메모 (headless Chrome 1280×720, WASM)

최종 수치는 `proof/blood-final/metrics.json`이 기준입니다. 직접 `bd_tick` 24회 측정 기준
explore ~6 ms, 실내 ~6–7 ms, wilds ~9 ms, creation ~9 ms 수준이며, rAF 호스트 평균은
스크린샷/헤드리스 스케줄링 영향을 포함해 explore ~11 ms, 달리기 ~6 ms입니다.
