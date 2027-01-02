# Consolord Blood Phase 1A — 골든 패리티 하네스 + 한글 텍스트/오디오 프로브

Blood `0.0.30` + LLVM `23.1.7` (Windows x86_64 experimental) 기반의 독립 Blood 프로젝트입니다.
기존 Go 코드/테스트는 수정하지 않았고, 빌드·테스트·실행에는 **Go가 필요 없습니다**(모든 데이터/에셋을 이 디렉터리에 커밋).

## 구성

| 파일 | 역할 |
|---|---|
| `package.blood` / `package.lock` | Blood 패키지 (`image` 의존성, `ffi.symbols: ["bp1_*"]`) |
| `go_rand.blood` | Go `math/rand` `rngSource`(607-entry `rngCooked`, `Int31n`/`Int63n`/`Float64`)의 정확한 Blood 이식 — 골든 전투 RNG 패리티용. `tools/gen_go_rand.mjs`로 생성(결과 커밋) |
| `rules_data.blood` | `internal/data/classes.yaml`(5클래스 fit/스탯/스킬) + `items.yaml`(무기/방어구 11종) 표와 `math.Round`(half away from zero) 이식 |
| `movement.blood` | `internal/game/{tilemap,npc_runtime,seat,tavern,world}.go`의 타일 충돌(`isSolidTileInZone`), 이동/트리거(`K/R/<`), NPC 스케줄/대화, 좌석(`Seat`/`NearbySeat`/`CanSit`/`Sit`/`StandUp`), `RestAtTavern`, `ReturnToTown`(Alderbury town 맵) 이식 |
| `embedded_maps.blood` | Alderbury `town_map` 28×60 (GENERATED, `tools/gen_embedded_maps.mjs`; 결과 커밋) |
| `golden_move.blood` | `assets/tavern_movement_cases.json` 파서 + 케이스 재생 + `results.json` 스키마 출력 |
| `golden_catalog.blood` | `assets/catalog_rules_cases.json` 파서 + fit/ATK/DEF/skill/CombatSkill/enemyTurn 결과 계산 + 출력 |
| `text.blood` | 한글 PNG 아틀라스(`image.decode_into`) + JSON 메트릭 파싱, 글리프 blit/줄바꿈, 1600×900 데모 씬, WASM export |
| `audio.blood` | `internal/gfx/sound.go` 합성 공식 이식: 선술집 BGM 1곡 + SFX 7종을 22050 Hz 16-bit stereo PCM으로 합성, WAV 출력, WASM export |
| `main.blood` | 네이티브 CLI: `movement`, `catalog`, `all`, `audio` |
| `main_tests.blood` | Blood 테스트 8개 (GoRng 값, 반올림, 엔진 이동/좌석/숙박/귀환, 하네스 인라인 케이스, 오디오 길이, UTF-8, 아틀라스 디코드) |
| `web/index.html`, `web/host.js` | 1600×900 Canvas 데모: 한글 씬 렌더, WebAudio BGM 루프/효과음, 음소거 토글, 실시간 지표 |
| `serve.mjs` | 의존성 없는 정적 서버 |
| `build.ps1` | check/test/lint + WASM cdylib + 네이티브 exe + 골든/오디오 실행 + proof 사이트 조립 (**Go 미사용**) |
| `tools/gen_font_atlas.mjs` | 오프라인 한글 아틀라스 생성기 (headless Chrome Canvas + `internal/gfx/assets/font.otf`; **생성 결과물은 커밋**, 빌드 시 실행 안 함) |
| `tools/run_browser_probe.mjs` | headless Chrome 스크린샷 + 텍스트/오디오 지표 수집 |
| `tools/verify_golden.ps1` | **임시** Go 골든 verifier 실행 스크립트 (Phase 1A 검증 전용, Go 제거 시 삭제) |
| `assets/` | `tavern_movement_cases.json`·`catalog_rules_cases.json` 읽기 전용 복사본, `ko_atlas_16/32.png/json`, `korean_corpus.txt` |

## 빌드 · 테스트

```powershell
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
cd blood-phase1
powershell -NoProfile -ExecutionPolicy Bypass -File .\build.ps1
```

`build.ps1`는 다음을 수행합니다:
1. `blood check` / `blood test` (8/8) / `blood lint` (0 findings)
2. `blood build blood_phase1.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_phase1.wasm` (import 0)
3. `blood build blood_phase1.main -o dist\blood_phase1.exe` (네이티브 CLI)
4. `dist\blood_phase1.exe all assets ..\proof\blood-phase1` → `blood_movement_results.json`, `blood_catalog_results.json`
5. `dist\blood_phase1.exe audio ..\proof\blood-phase1\audio` → WAV 8개
6. `..\proof\blood-phase1\web\` 자체 완결 데모 사이트 조립

골든 패리티 검증(임시 Go oracle):

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\tools\verify_golden.ps1
```

헤드리스 Chrome 증거 수집:

```powershell
node tools\run_browser_probe.mjs ..\proof\blood-phase1 9.2
```

## 데모 실행

```powershell
# 저장소 루트에서
node blood-phase1\serve.mjs --port 8766 --root proof\blood-phase1\web
# 브라우저에서 http://127.0.0.1:8766/
```

- `BGM 재생 (선술집)` / `정지` / `음소거: 꺼짐 (M)` / `효과음: 코인` / `텍스트 드로우 벤치 다시 측정` 버튼과 `M` 키.
- proof 사이트는 `index.html`, `host.js`, `blood_phase1.wasm`, `assets/ko_atlas_{16,32}.{png,json}`만으로 동작합니다.
- `proof/`는 저장소 `.gitignore` 대상이므로 `build.ps1` + `run_browser_probe.mjs`로 재생성합니다.

## 데이터 출처 / 자립성

- 골든 픽스처 JSON 2종은 `docs/BLOOD_PORT_SPECS/golden/` 원본을 수정 없이 복사한 것입니다.
- `rules_data.blood`, `embedded_maps.blood`, `go_rand.blood`의 값은 각각 `internal/data/{classes,items,world}.yaml`, `internal/game/tilemap.go`, Go 표준 라이브러리 `math/rand/rng.go`에서 유래했으며 **생성 결과를 커밋**해 두어 Blood 빌드/테스트/실행에 Go·Node·원본 YAML이 필요 없습니다.
- 한글 아틀라스는 게임 폰트(`internal/gfx/assets/font.otf`, 4.99MB)로 오프라인 렌더링한 PNG+JSON을 커밋합니다. 원본 폰트는 커밋하지 않으므로 아틀라스를 재생성할 때만 필요합니다(`node tools/gen_font_atlas.mjs <font.otf>`).
- `tools/verify_golden.ps1`, `docs/BLOOD_PORT_SPECS/golden/verify`의 `go run`은 **임시 검증 전용**이며 Blood 빌드/테스트/서브 경로에는 포함되지 않습니다. Go 제거 후 삭제하면 됩니다.
