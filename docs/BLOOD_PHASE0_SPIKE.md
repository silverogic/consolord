# Blood 포팅 Phase 0 스파이크 보고서

- **작업**: consolord Blood 언어 단계별 포팅 사전 검증 — Blood 툴체인 확인 + 최소 Blood/WASM 증명(타일맵 1개 로드 + 플레이어 이동 + 실내 1개 렌더)
- **기준 커밋**: `a9ca410` (로컬 `main`, 격리 워크트리 `silverogic/blood-phase0`)
- **프로젝트**: `blood-phase0/` (독립 Blood 패키지, 기존 Go 코드/테스트 무수정)
- **프루프 산출물**: `proof/blood-phase0/` (gitignore 대상)
- **날짜**: 2026-01-02 (KST)

---

## 1. 결론 요약

| 질문 | 답 |
|---|---|
| Windows에서 Blood 툴체인 동작? | **예.** Blood `0.0.30 (#29ac5249)` + LLVM `23.1.7`로 `blood check/test/lint`, **WASM (`wasm32-unknown-unknown` cdylib)**, **Windows 네이티브 exe** 모두 빌드/실행 성공. 단 Blood 공식 문서상 Windows는 experimental이며 LLVM(Clang + `lld-link` + `wasm-ld`)과 MSVC Build Tools가 별도로 필요. |
| 브라우저에서 Blood WASM 게임 루프 동작? | **예.** import 0개의 freestanding WASM이 자체 소프트웨어 프레임버퍼(1120×448 RGBA)에 선술집 실내를 그리고, JS는 키 입력/`dt` 전달과 `putImageData` blit만 담당. Headless Chrome에서 600프레임 실측 **120 fps(rAF 8.33ms), Blood tick 평균 5.23ms**로 60fps 예산 대비 약 11.4ms 여유. |
| PNG 디코드? | **예.** Blood 순수 패키지 `image`의 `image.decode_into`가 실제 저장소 PNG 7개(32×44 카운터, 112×67 테이블, 82×112 침대, 121×128 벽난로 등)를 WASM 안에서 RGBA8로 디코드. 첫 호출 7.7ms(웜업 포함), 이후 0.1~0.6ms/장. |
| 기존 Go 규칙 매핑? | 타일맵 파싱(`@`→`.`, 스폰 (13,11)), 충돌(`isSolidTile` + `isSolidTileInZone(ZoneTavern)`의 `K`), 110ms 그리드 스텝, 32px HD 타일 스케일이 그대로 대응. 단위 테스트 6개로 검증. |
| 치명적 블로커? | **없음.** 다만 ① 공식 브라우저 Canvas/WebGL 게임 바인딩은 없음(`pkg/ui`는 리테인드 UI용, 이번엔 얇은 커스텀 JS 호스트 263줄 작성), ② Windows는 experimental + pre-alpha로 호환성 보장 없음, ③ 한글 텍스트/오디오/전체 UI·YAML 데이터는 이번 스파이크에서 미검증. |
| Phase 1 진행 권고 | **조건부 계속 진행(Go 클라이언트를 골든 레퍼런스로 유지).** 선술집 수직 슬라이스 패리티 + 한글 텍스트/오디오/데이터 파이프라인을 Phase 1 게이트로 두고, 통과 시 본격 포팅. 상세는 §9. |

---

## 2. 툴체인 설치 · 버전

### 2.1 사전 상태

- `blood` 미설치 (`Get-Command blood` 없음, `%USERPROFILE%\.blood`, `%LOCALAPPDATA%\blood`, `%LOCALAPPDATA%\Programs\Blood` 없음).
- `clang`, `lld-link`, `wasm-ld` PATH에 없음. 설치된 VS 2022 Community에는 `clang-format`/`clang-tidy`만 있고 `clang.exe`/`lld-link.exe` 없음.
- VS 2022 Community MSVC `14.44.35207` + Windows SDK `10.0.22621.0`, `10.0.26100.0` 존재 → MSVC/SDK 요구사항은 충족.
- `pwsh` 없음 → 공식 `install.ps1`은 Windows PowerShell 5.1로 실행(문서상 지원).
- WSL2 Ubuntu 24.04는 존재하지만 clang 미설치 + sudo 비밀번호 필요 → 사용하지 않음. **Windows 네이티브 경로만으로 완료.**

### 2.2 설치한 것 (모두 사용자 로컬, 관리자 권한/시스템 PATH 변경 없음)

| 구성요소 | 버전 / 커밋 | 다운로드 | 설치 경로 | 소요 |
|---|---|---|---|---|
| Blood 릴리스 ZIP | `v0.0.30`, 배너 `blood 0.0.30 (#29ac5249, store vintage #0a10e4f8)` | `blood-0.0.30-windows-x86_64.zip` 117,221,685 B (SHA256 `cd2afe5a…fddbec` = `SHA256SUMS.txt` 일치) | `C:\Users\volta\AppData\Local\Programs\Blood` (`bin\blood.exe` 47,912,368 B, `bin\bdev.exe` 7,314,864 B, `share\blood\std-store-0.0.30-cd2afe5aeeb4`) | ZIP 다운로드 ~10초, 공식 `install.ps1` 검증+스테이징+스왑 **8.5초** (`-NoPathUpdate -SkipDoctor`, user PATH 미변경) |
| LLVM | `23.1.7` (`clang 23.1.7`, `LLD 23.1.7`, commit `6532c21545b7`) | `LLVM-23.1.7-win64.msi` 639,592,177 B | `C:\Users\volta\AppData\Local\Programs\LLVM-23.1.7\LLVM\bin` (`clang.exe`, `lld-link.exe`, `wasm-ld.exe`) | MSI 다운로드 36초, `msiexec /a … TARGETDIR=…` 추출 **47.6초** |
| 공식 설치 스크립트 | `tools/install/install.ps1` (v0.0.30 태그, 156,040 B) | raw.githubusercontent.com | `%LOCALAPPDATA%\Programs\blood-dl\install.ps1` | — |

- 다운로드 캐시는 `C:\Users\volta\AppData\Local\Programs\blood-dl\` 에 남아 있음(약 757MB, 재설치/오프라인 재현용).
- **시스템/사용자 PATH 레지스트리는 수정하지 않음.** 각 셸에서 세션 한정으로 아래를 앞에 붙임:

```powershell
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
```

- `install.ps1`은 SHA-256 검증 → 스테이징 → `blood.exe --version` 스모크 → 원자적 교체 → 소유권 매니페스트 기록까지 수행. `-SkipDoctor`를 줬지만 LLVM이 PATH에 있으면 `-NoPathUpdate`만으로도 동작. `-NoPathUpdate`를 빼면 `HKCU\Environment\Path`에 `%LOCALAPPDATA%\Programs\Blood\bin`을 추가함(새 터미널 필요).

### 2.3 Blood 0.0.30 기능 조사 (문서/`blood guide`/`pkg search` 확인)

- **문서**: `blood guide` 토픽 19개(overview/std/language/ownership/effects/bytes/packages/concurrency/resilience/http/telemetry/testing/ui/perf/ffi/style/naming/traps/upgrading), 설치 시 `share\blood\guide\*.md` 로컬 사본 제공. 공식 skill `SKILL.md`·`docs/windows-bootstrap.md`·`docs/targets.md`·저장소 `bench/wasm` 예제 참고.
- **타깃**: `blood build [ENTRY] [--target TRIPLE] [--emit exe|dylib|cdylib|staticlib|ir] [-o OUT] [--dev|--release]`. `wasm32-unknown-unknown`(짧게 `wasm32-unknown`)은 `wasm-ld`만 있으면 되고 `--emit cdylib`에서 `--export-memory`가 붙음. `wasm32-wasip1`은 WASI Stdio만 지원.
- **패키지**: `package.blood` + `package.lock`, `blood pkg lock/fetch/add`, `deps: [Dep { name: "image", source: .Blood }]`, `caps: []`(호스트 접근 차단), `ffi: Ffi { symbols: ["bp0_*"] }`. 패키지는 `v0.0.30` 태그에서 고정.
- **WASM ABI**: `@export("name") pub fn …`; `[T]`/`mut [T]`는 `(ptr,len)` 두 인자; `u64`는 JS BigInt; `blood_alloc(n, 16)`/`blood_free(p,n)`은 프로그램이 실제로 할당할 때 export됨; `__wasm_call_ctors()` 1회 호출; freestanding `wasm32`는 스레드 1개.
- **표준 라이브러리**: `std.json`(`@derive(std.Json)` encode/decode, `std.json.Cursor`), `std.bytes`, `std.text`, `std.hot`(핸들 박스), `std.heap`/`std.mem`, `std.tasks`(구조적 동시성), `std.perf`(bench/profile), `std.sim`, `std.compress`(gzip/deflate/zstd), `std.enc`, `std.mime`, `std.ffi` 등.
- **1P 패키지(`blood pkg search`)**: `image`(순수 Blood, PNG/JPEG/GIF/WebP/BMP/QOI/PPM/TGA/TIFF 디코드·리사이즈·인코드, C/WASM 지원), `ui`(macOS/Linux/Windows/iOS/Android/web 네이티브 GPU UI; `ui.web`는 브라우저 호스트), `audio`, `sound` 계열/`flac`, `tui`, `terminal`, `gpu`, `shader`, `font`/`text.font`, `yaml`, `csv`, `toml`, `xml`, `sql`, `http` 등 카탈로그 존재. 이번 스파이크에서 실제 사용한 것은 `image` 하나.
- **UI/그래픽**: `std`에 2D 캔버스/DOM API는 없음. 공식 웹 UI 경로는 `pkg/ui` + `ui.web.Surface`(리테인드 UI + JS 호스트 `pkg/ui/web/js/host.js` 등 약 84KB+76KB). 게임 루프용 직접 Canvas/WebGL 바인딩은 없어서 **WASM export + 얇은 JS 호스트(Canvas 2D `putImageData`)** 방식으로 구현.
- **오디오**: `audio` 패키지가 카탈로그에 있으나 API/브라우저 재생은 미검증(§7.3).

---

## 3. 무엇을 만들었나 (`blood-phase0/`)

```
blood-phase0/
  package.blood       Package { name: "blood_phase0", entry: "blood_phase0.root", deps: [image], caps: [], ffi.symbols: ["bp0_*"] }
  package.lock        image 0.1.0, ref refs/tags/v0.0.30, commit c28f09053cb2fdabfd3bd6ee6aa8222ad3614309
  main.blood          547줄: 타일맵 파싱/충돌/이동/소프트웨어 렌더러/PNG 로드/WASM export/native main
  main_tests.blood    92줄: 테스트 6개
  assets/             실제 저장소 PNG 7개 (총 61,610 B)
  web/index.html      데모 UI + 600프레임 벤치마크/디코드 표
  web/host.js         263줄: WASM 로더, 키 입력, Canvas blit, 성능 계측
  serve.mjs           77줄: 의존성 없는 정적 서버
  build.ps1           54줄: check/test/lint + wasm/exe 빌드 + 프루프 사이트 조립
  README.md           빌드/실행/ABI/에셋 출처
  dist/               (gitignored) blood_phase0.wasm, blood_phase0.exe
```

### 3.1 타일맵

- `TAVERN_ROWS: [str; 14]`에 `internal/game/tilemap.go`의 `tavernInteriorRows`를 **문자 단위 그대로**(각 35자, 후행 공백 포함) 임베드.
- `parse_tavern()`이 row-major `Vec<u8>`(35×14=490칸)로 파싱. `@`(64)는 `.`(46)로 바꾸고 `spawn_x=13, spawn_y=11` 기록 — Go `LoadCurrentMap`과 동일. 그리드 폭은 `W=35`, 높이 `H=14`(본관 28열 + 사이드룸 7열).
- 심볼 의미(참고 문서 `docs/BLOOD_PORT_SPECS/01_tilemaps_collision.md`와 `interior.go` 기준): `#` 외벽, `|`/`-` 파티션 벽, ` ` 건물 밖 void, `.` 마루, `C` 러그(바 영역), `K` ㄷ자 카운터(고체), `F` 벽난로, `O` 통, `t` 테이블, `h` 의자, `f` 화분(걸을 수 있음), `R` 침대(걸을 수 있음), `<` 출구, `@` 스폰.

### 3.2 이동 · 충돌

- `is_solid(ch)`는 Go `isSolidTile`의 34개 문자(`# space ~ ^ + - | : W L H O F t h D V U c x y P I r u X E Z p N b a / \`) + tavern 전용 `K`를 그대로 옮김. `C`, `R`, `<`, `f`, `.`는 통행 가능.
- `try_step(g, px, py, dx, dy) -> Option<(u32,u32)>`: 경계 검사 → 대상 타일 `is_solid` 검사. 고체면 `None`.
- `dir_from_keys(keys)`: 비트 `1`=위, `2`=아래, `4`=왼쪽, `8`=오른쪽. 우선순위 위→아래→왼쪽→오른쪽.
- `tick_state`: 110ms(`STEP_MS`) 쿨다운마다 1칸 이동. 키를 누르지 않으면 `move_acc = STEP_MS`로 리셋해 다음 입력이 즉시 반응. 이동 성공 시 `steps += 1`, `walk_anim = 6`(걷기 bob).
- `R` 키 → `bp0_reset` → `(13, 11)` 복귀. 실측: `D` 1.2초 유지 시 `(13,11)→(24,11)` 11스텝 후 `(25,11)` 통(`O`)에 막혀 정지. 이어 `W` 0.7초에 위로 이동(스크린샷 `screenshot-after-move.png`: `(24,4)`, 18스텝).

### 3.3 렌더러

- 프레임버퍼: `FB_W=1120`, `FB_H=448` (35×14타일 × 32px), RGBA8 `2,007,040` 바이트. JS가 `blood_alloc`으로 할당하고 매 틱 `mut fb: [u8]` 슬라이스로 넘김. 렌더 중 추가 할당 없음.
- 매 프레임: void 배경 `#0f0d0c` 채움 → 490타일 순회 → 플레이어.
- 타일 매핑(스파이크 단순화, `internal/gfx/tileset.go`/`interior.go` 대응):
  - `#` → `wall.png` 32×32 + 하단 그림자 띠
  - `|`, `-` → 절차적 목재 파티션 벽(상단 하이라이트/수직 판재선)
  - 그 외 전부 → `tavern_floor.png` 32×32 바닥
  - `C` → 바닥 위에 반투명 적갈색 러그 오버레이(alpha 78)
  - `K` → `tavern_counter_h.png`(32×44)를 32×32로 근접 리샘플 blit
  - `t` → `tavern_table.png`(112×67), `h` → 절차적 의자, `O` → `beer_keg.png`(32×64), `F` → `tavern_hearth.png`(121×128), `R` → `tavern_bed.png`(82×112), `f` → 절차적 화분, `<` → 절차적 출구 매트
  - `@`/`.` → 바닥만
- PNG는 모두 `image.decode_into(data, image.Caps.default(), mut pixels)`로 WASM 안에서 RGBA8로 디코드 후 `State.sprites: Vec<Sprite>`에 보관. blit은 nearest-neighbour + straight-alpha 블렌딩(`(src*a + dst*(255-a) + 127)/255`).
- 플레이어는 절차적 32×32 픽셀 캐릭터(그림자, 부츠, 튜닉, 벨트, 팔, 얼굴/머리; facing 0=뒤통수, 1/2/3=정면·좌·우 눈 위치 이동; 이동 시 2px bob).
- three.js 등 없음. 외부 런타임 의존성 0.

### 3.4 WASM 호스트 (`web/host.js`)

1. `fetch('blood_phase0.wasm')` → `WebAssembly.instantiate(bytes, {})` → `__wasm_call_ctors()`.
2. `bp0_new()` → `std.hot` 박스 핸들(BigInt).
3. PNG 7개를 fetch → `blood_alloc` → WASM 메모리 복사 → `bp0_load_sprite(handle, ptr, len)`로 디코드, 디코드 시간 기록 → `blood_free`.
4. `blood_alloc(FB_BYTES, 16)`으로 프레임버퍼 할당, `new ImageData(new Uint8ClampedArray(memory.buffer, fbPtr, FB_BYTES), 1120, 448)`.
5. `requestAnimationFrame`: `bp0_tick(handle, fbPtr, FB_BYTES, keys, dt)` 호출(`performance.now()`로 tick 시간 측정) → `ctx.putImageData(imageData, 0, 0)` (blit 시간 측정) → 오버레이 갱신.
6. 벤치마크: 첫 프레임 후 워밍업 30프레임 → 본측정 600프레임의 rAF 간격, tick ms, blit ms, tick+blit ms를 수집해 평균/중앙값/p95/최대/FPS를 표로 표시하고 `window.__phase0Metrics`에 노출. `600프레임 벤치 다시 측정` 버튼으로 재실행.
7. 키 입력: `keydown/keyup`로 비트마스크, `blur` 시 0, `R`은 리셋. WASM import가 없으므로 호스트 함수 바인딩/`--allow-undefined` 불필요.

### 3.5 네이티브 하네스

- `pub fn main() -> u8` (`blood build blood_phase0.main -o dist\blood_phase0.exe`): 타일맵 파싱 → 위쪽 1틱 이동 → 프레임버퍼에 1프레임 렌더 → `dbg(...)`로 스폰/좌표/스텝/프레임버퍼 길이 출력. 릴리스 빌드에서 `dbg`는 제거되므로(경고 `dbg_in_release`) 출력은 `--dev` 빌드에서 확인.
- `--dev` 실행 출력: `13, 11, 13, 10, 1, 2007040` (스폰 (13,11) → 위 이동 (13,10), steps=1, fb 2,007,040B). 릴리스 exe 실행 종료코드 0.
- 네이티브는 PNG 에셋을 로드하지 않는 스프라이트 없는 경로(절차적 폴백)라 `image` 디코더가 링크되지 않아 exe가 작음(94,720 B). WASM은 PNG 디코더 포함 799KB.

---

## 4. 실측 지표

### 4.1 빌드 · 산출물 크기

| 항목 | 값 | 비고 |
|---|---|---|
| Blood 버전 | `0.0.30 (#29ac5249, store vintage #0a10e4f8)` | Windows x86_64 experimental |
| `blood check` / `blood test` / `blood lint` | 모두 통과 (테스트 6/6, lint 0 findings) | — |
| WASM 첫 빌드(콜드) | **16.7초** | `image` 의존성 포함 첫 컴파일. 이전 최소 probe는 5초 |
| WASM 재빌드(출력 삭제 후) | 2.75초 | 캐시 유지 |
| WASM 재빌드(소스 touch 후) | 1.74초 | `build.ps1` 최종 1.83초 |
| 네이티브 exe 첫 빌드 | 5.54초 | — |
| 네이티브 exe 재빌드 | 1.21~1.34초 | — |
| WASM 크기 | **799,233 B** (gzip 292,023 B) | import 0, `image` 디코더 포함 |
| 네이티브 exe 크기 | **94,720 B** | PNG 디코더 미링크(하네스) |
| `web/host.js` / `web/index.html` | 9,136 B / 3,913 B | 263줄 / 62줄 |
| PNG 에셋 7개 | 61,610 B | 저장소 원본 그대로 |
| 프루프 스크린샷 | 187,440 B / 187,446 B | 1280×1080 PNG |
| WASM SHA-256 | `d4bed52a2da3b0cdf6a1dd26b272bfd0152ea593d3cc6cd37bfa1cd578606769` | `dist`와 `proof/web` 동일 |

### 4.2 런타임 (Headless Chrome, 1280×1080, rAF 120Hz, 600프레임)

측정 위치: `proof/blood-phase0/metrics.json`, `metrics-after-input.json` (페이지가 실제로 수집한 값)

| 지표 | 값 |
|---|---|
| 측정 프레임 | 600 (워밍업 30 제외) |
| 경과 시간 | 5,000.0 ms |
| rAF FPS / 프레임 간격 | **120.00 fps**, avg 8.33 · med 8.30 · p95 8.50 · max 10.70 ms |
| **Blood tick (로직+렌더)** | **avg 5.23 · med 5.20 · p95 7.10 · max 8.30 ms** |
| JS blit (`putImageData`, 2MB) | avg 0.23 · med 0.20 · p95 0.30 · max 0.50 ms |
| tick + blit | avg 5.45 · p95 7.30 · max 8.70 ms |
| 60fps(16.67ms) 대비 여유 | 평균 tick 기준 약 **11.4 ms**; p95 7.1ms에서도 약 9.6ms 여유 |
| 시작: 모듈 fetch+instantiate | 106.3 ms |
| 시작: PNG 7개 fetch+Blood 디코드 | 62.2 ms |
| 시작: 내비게이션→첫 프레임 blit | **205 ms** |
| 입력 e2e (Headless CDP 키 이벤트) | `D` 1.2s: (13,11)→(24,11) 11스텝 후 통에 막힘; 이어 `W` 0.7s: 위로 이동(18스텝, `screenshot-after-move.png`는 (24,4)) |

> 참고: Headless Chrome의 rAF가 120Hz로 돌아 120fps가 나왔습니다. 실제 60Hz 모니터에서는 rAF가 16.67ms로 제한되지만 Blood tick이 5.2ms이므로 60fps를 충분히 유지합니다. (측정 머신: Windows, 16 vCPU WSL 환경의 호스트, Chrome headless new.)

### 4.3 PNG 디코드 시간 (Blood `image.decode_into`, WASM 내부)

| 에셋 | 크기 | PNG 바이트 | RGBA 바이트 | 디코드 ms |
|---|---|---|---|---|
| `tavern_floor.png` | 32×32 | 2,040 | 4,096 | 7.70 (첫 호출, 콜드) |
| `wall.png` | 32×32 | 2,664 | 4,096 | 0.10 |
| `tavern_counter_h.png` | 32×44 | 608 | 5,632 | 0.50 |
| `tavern_table.png` | 112×67 | 10,983 | 30,016 | 0.60 |
| `tavern_bed.png` | 82×112 | 15,415 | 36,736 | 0.50 |
| `beer_keg.png` | 32×64 | 685 | 8,192 | 0.30 |
| `tavern_hearth.png` | 121×128 | 29,215 | 61,952 | 0.50 |
| 합계 | — | 61,610 | 150,720 | 약 10.2 ms (첫 호출 포함; 웜업 제외 시 약 2.5ms) |

- Node v22 스모크 테스트에서도 동일 WASM이 7개 PNG를 모두 디코드(치수 일치), `bp0_tick` 200회 중앙값 7.31ms(헤드리스 Chrome보다 느림; V8 최적화/JIT 차이).
- `image.decode_into`는 straight RGBA8, 좌상단 원점, 알파 보존. 투명 픽셀은 blit 시 스킵, 반투명은 알파 블렌딩.

### 4.4 코드 규모 (LOC)

| 파일 | 줄 | 바이트 |
|---|---|---|
| `blood-phase0/main.blood` | 547 | 18,845 |
| `blood-phase0/main_tests.blood` | 92 | 3,997 |
| `blood-phase0/package.blood` + `package.lock` | 8 + 13 | 188 + 338 |
| `blood-phase0/web/host.js` | 263 | 9,136 |
| `blood-phase0/web/index.html` | 62 | 3,913 |
| `blood-phase0/serve.mjs` | 77 | 2,609 |
| `blood-phase0/build.ps1` | 54 | 2,269 |
| 합계(Blood .blood) | **647줄** | 23,030 B |
| 합계(JS/HTML/서버/스크립트) | **456줄** | 17,927 B |

---

## 5. Go → Blood 매핑 노트

| 영역 | 기존 Go | Blood 스파이크 구현 | 비고 / 필요한 것 |
|---|---|---|---|
| 타일맵 저장 | `tavernInteriorRows []string` (`tilemap.go`) | `const TAVERN_ROWS: [str; 14]` + `parse_tavern()` → `Vec<u8>` | 동일 35×14, 후행 공백 유지. `@`→`.`, 스폰 (13,11). 다른 맵(4개 도시 town/wilds 28×54, chapel 29×19)도 같은 방식 가능; 데이터가 커지면 JSON/파일 로드로 전환. |
| 맵 로딩 | `Engine.LoadCurrentMap` + `BaseTiles` 지형 추론 | 스파이크는 tavern 단일 맵이라 `BaseTiles` 추론 생략 | Phase 1에서 지형 추론(이웃 기반 `,`/`.` 판정) 이식 필요. |
| 충돌 | `isSolidTile` + `isSolidTileInZone` + `isBlockedByBuildingWall` + NPC 점유 | `is_solid(ch)`에 전역 고체 표 + tavern `K`; 경계/음수 좌표 검사 | `isBlockedByBuildingWall`은 town 전용(5×3 건물 풋프린트)이라 tavern에선 불필요. NPC 점유/시설 트리거는 Phase 1. |
| 이동 | `Engine.Move(dx,dy)`: 1칸 이동, `ZoneTavern`에서 `K`→ScreenTavern, `R`→RestAtTavern, `<`→ReturnToTown, 좌석 앉기 | 110ms 쿨다운 1칸 이동, `<`/`R`는 단순 통행(트리거 미구현) | 트리거/좌석/퀘스트/전투 연동은 Phase 1+ |
| 입력/루프 | Ebiten `Update` (60 TPS) + `Draw` | JS rAF → `dt_ms` → `bp0_tick` (WASM) | `dt` 상한 50ms, 이동 쿨다운 누적. VSync는 rAF가 담당. |
| 타일 렌더 | Ebiten GPU, HD 32px 타일, `tavern_floor`/`wall` PNG, 절차적 셸 + Y-sort props | 1120×448 소프트웨어 RGBA 프레임버퍼, 32px 타일, PNG 7개 blit + 절차적 폴백 | 스파이크는 Y-sort/그림자/조명/베이크 셸 없이 타일 순서 고정. Phase 1에서 Y-sort(발/FootY, Layer -1/0/+1), `tavern_counter_arm/corner` 분류, beer_keg/mug 오버레이, 그림자·글로우 추가 필요. |
| 텍스트/HUD | Ebiten text (`font.otf`, 한글) | DOM 오버레이(JS)로 FPS/좌표 표시 | **Blood 내부 한글 텍스트 렌더링 미검증** — Phase 1 최우선 스파이크. `pkg/ui` 텍스트/`text.font`/`font.otf` 사용 가능성 조사 필요. |
| PNG | Go `image/png` + embed 에셋 | `pkg/image` `image.decode_into` (순수 Blood) | WASM 동작 확인. 전체 에셋(수백 PNG, 일부 1MB+) 디코드 시간/메모리/아틀라스 캐시 전략 필요. |
| JSON/YAML | `internal/data` YAML → Go 구조체 | 미구현 (`std.json` `@derive(std.Json)` 존재, `yaml` 패키지 카탈로그 존재) | Go 빌드 스텝에서 YAML→JSON 변환 후 `std.json.decode`가 저위험. 또는 `yaml` 패키지 검증. 스펙 문서 03 스키마 참고. |
| 오디오 | Go 오디오/사운드 합성 | 미구현 | `audio` 패키지/WebAudio 브리지 조사 필요(§7.3). |
| 저장/세이브 | JSON 파일 (`save.go`) | 미구현 | `std.json` + `std.sys.Fs`(네이티브) / IndexedDB·localStorage JS 브리지(WASM). |
| 동시성/성능 | Go goroutine/Ebiten | 단일 스레드 WASM(`Tasks.width()==1`), `std.perf` 벤치 유틸 | WASM은 스레드 1개. 네이티브는 구조적 동시성 사용 가능. |

### 5.1 Blood에 이미 있는 것 / 없는 것

- **있음**: `std.json`(+derive), `std.compress`, `std.crypto`, `std.bytes`/`std.text`(UTF-8), `std.hot`(핸들 박스), `std.perf` 벤치/프로파일, `std.tasks`, `std.ffi`(`extern service`, `@export`, `@c_fn`, C ABI), `pkg/image`(PNG 등), `pkg/ui`/`tui`/`terminal`, `pkg/audio`, `pkg/yaml`, `pkg/csv`, `pkg/sql`, `pkg/http`, `pkg/gpu`, `pkg/shader`, `pkg/font`/`text.font`(카탈로그 확인).
- **없음(직접 작성 필요)**:
  - 브라우저 Canvas 2D/WebGL/DOM/WebAudio/IndexedDB용 공식 게임 지향 바인딩. `pkg/ui`는 리테인드 UI 호스트이고, 게임 루프는 이번처럼 `@export` + JS 호스트(프레임버퍼/텍스처 브리지)로 직접 연결하는 것이 단순.
  - Ebiten 동등 게임 엔진(스프라이트 배치/Y-sort/카메라/애니메이션/타일맵 유틸) — 전부 커스텀.
  - WASM용 파일 시스템/에셋 로딩: `std.sys.Fs`는 WASI/Host 전용. 브라우저에선 JS가 `fetch`→`blood_alloc`→슬라이스 전달(이번 방식)로 해결.
- **FFI/C 라이브러리**: `extern service` + `ffi.symbols`, `Link { c_sources, include_dirs, libs, ... }`, `--allow-undefined`(wasm) 존재. 이번 스파이크는 FFI 없이 import 0개로 해결. 향후 WebGL/WebAudio를 Blood에서 직접 호출하려면 `extern service`로 JS import를 선언하고 `--allow-undefined`(`Link.ld_flags`)를 쓰는 선택지가 있으나, 호스트 브리지가 더 단순하고 디버깅이 쉬움.

---

## 6. 실제 Friction / 컴파일 오류 로그

| # | 현상 (실제 메시지) | 원인 | 해결/우회 |
|---|---|---|---|
| 1 | `blood` 미설치, `clang`/`wasm-ld`/`lld-link` 없음 | Windows experimental은 LLVM+MSVC 별도 필요 | 공식 `install.ps1`(-NoPathUpdate) + LLVM MSI `msiexec /a` 사용자 로컬 추출, 세션 PATH |
| 2 | `pwsh` 명령 없음 | 설치 스크립트가 PowerShell 7 예시 | Windows PowerShell 5.1 `powershell.exe -File`로 실행 성공 |
| 3 | `pkg: manifest missing: package.lock` / `external dependency 'image' … needs blood pkg lock` | `.Blood` 의존성은 lock 필요 | `blood pkg lock` → `blood pkg fetch` 순서로 해결 |
| 4 | `[load] rejected old_syntax: let mut was removed; write let instead` | Blood 로컬은 기본 mutable (`let`) | `let mut` 전부 `let`으로 치환 |
| 5 | `type_mismatch: expected u8, found u64` (리터럴 2곳) | 수기 입력 실수 | `90u64`→`90u8`, `30u64`→`30u8` |
| 6 | `unhandled_failure: image.decode_into raises image.Error` | `Result` 반환 함수는 `match`만으로 부족 | `try { image.decode_into(...)? } catch { image.Error.Malformed \| … => return 0u32 }` (catch는 `match`와 문법이 다름: 바깥 `match` 없음, 마지막 arm 뒤 쉼표 없음) |
| 7 | `[access] rejected block_expand: a block that changes the caller's locals is blocked from expanding by the callee's callback escape ceiling (from { ... })` (`bp0_tick`의 `try_with_box_mut` 클로저에서 `mut fb` 캡처) | 클로저가 호출자 로컬 `mut fb: [u8]`을 변경하는 캡처를 소유권/효과 검사기가 거부 | 클로저 대신 `std.hot.box_take<State>` → 일반 함수 `tick_state(mut s, mut fb, …)` → `box_put(handle, move s)`. 호출당 State 이동은 포인터/값 이동이라 비용 미미(측정 tick 5.2ms에 포함). |
| 8 | 최소 probe에서 `blood_alloc`/`blood_free` export 안 됨 | freestanding 런타임이 실제 할당을 쓰는 프로그램에서만 할당자 export | 게임 코드가 `Vec`/`String`을 할당하므로 자연스럽게 export됨. 최소 모듈 테스트 시 주의. |
| 9 | Node 스모크에서 `bp0_tick(h, fbPtr, keys, dt)`로 호출하니 이동/렌더가 이상 | `[u8]` 슬라이스가 `(ptr,len)` **두 인자**로 확장됨 | `bp0_tick(h, fbPtr, fbLen, keys, dt)`로 호출. host.js/README에 ABI 명시 |
| 10 | `warning[dbg_in_release]: dbg is stripped in release builds` | 릴리스 exe에서 `dbg` 제거 | 하네스 출력은 `--dev` 빌드로 확인. 릴리스는 종료코드로만 검증 |
| 11 | `blood test`가 `query-v2 test scope=workspace`를 stderr에 출력 | CLI 진단 잡음 | 무시. 테스트 결과는 `ok … passed=6 failed=0` |
| 12 | 첫 `tavern_floor.png` 디코드만 7.7ms, 나머지 0.1~0.6ms | 첫 호출 JIT/런타임 워밍업 | 실측값 그대로 보고(합계 10.2ms로 시작 시간에 영향 미미) |
| 13 | 스크린샷 오버레이의 방향 화살표가 CDP `innerText`에서 `??`로 보임 | 콘솔/셸 코드페이지 인코딩 표시 문제(스크린샷에는 정상 표시) | 코드 문제 아님 |

문서/예제 격차:
- Blood 사이트 `llms.txt`가 링크한 `./orbit.blood.txt` 등은 사이트에서 404였고, 실제 예제는 저장소 `examples/` 및 `bench/wasm/`에 있었음(저장소 sparse clone으로 확인).
- `blood guide ffi`의 WebAssembly 절이 `@export`/`[u8]` ABI/`blood_alloc`/`blood_free`/`__wasm_call_ctors`/`--allow-undefined`를 모두 문서화하고 있어 도움이 됨. 다만 `[u8]`이 JS 인자 2개로 확장된다는 점은 예제 코드(`bench/wasm/run.mjs`)를 봐야 명확.
- `pkg/image`는 `Image` 필드가 `pub` 표시 없이 노출되어(언어 규칙상 기본 공개) `Header.w/h` 접근이 그대로 컴파일됨. API 문서만으론 다소 모호.
- Windows에서 `blood toolchain install`은 미지원(문서 명시) — 버전 전환은 재설치 필요.

---

## 7. 검증 범위와 남은 리스크

### 7.1 이번에 검증한 것

- Blood 0.0.30 Windows 툴체인 설치/버전/빌드/테스트/린트/WASM/네이티브.
- tavern ASCII 35×14 파싱과 `@`→`.`/스폰 처리, 고체 타일 규칙, 이동/충돌 (단위 테스트 6개 + 브라우저 실제 키 입력 e2e).
- 1120×448 RGBA 소프트웨어 렌더, PNG 7개 Blood 디코드+알파 blit, 플레이어 스프라이트/걷기 bob, 60fps 이상 루프, 600프레임 벤치마크/시작/디코드 계측.
- 재현 가능한 빌드 스크립트(`build.ps1`)와 자체 완결 프루프 사이트(`proof/blood-phase0/web/`).

### 7.2 미검증 / Phase 1에서 풀어야 할 리스크

1. **한글 텍스트 렌더링**: `font.otf`(저장소 보유)와 한글 UI(대화/상점/퀘스트/로그)를 Blood에서 어떻게 그릴지 미검증. `pkg/ui`/`text.font`/커스텀 비트맵 폰트 중 선택 필요. **가장 큰 미지수.**
2. **오디오**: 합성음/효과음 재생. `pkg/audio`의 브라우저 WASM 지원 여부, 또는 JS WebAudio 브리지 비용 미검증.
3. **YAML 데이터 파이프라인**: `world.yaml`/카탈로그 → Blood 구조체. Go 빌드 타임 YAML→JSON 변환 + `std.json` 파생이 가장 현실적. 스펙 문서 03의 스키마 규모/재귀 구조 검증 필요.
4. **전체 에셋 규모**: 수백 PNG(일부 100KB~1MB) 디코드/메모리/아틀라스/캐시. 시작 시 전부 디코드할지 지연 로드할지, 2MB 프레임버퍼 + 에셋 상주 메모리 예산 측정 필요.
5. **렌더링 충실도**: Y-sort, 그림자/글로우/조명, 카운터 모듈 분류(arm/corner/h), beer 오버레이, 카메라 스케일(현재는 전체 맵 고정 1120×448, 카메라 없음), 8px 레거시 경로는 미이식.
6. **게임 규칙 전체**: NPC, 대화, 상점/시설, 전투, 퀘스트, 좌석, 저장/로드, 시간/날씨 등. 스파이크는 이동/충돌만.
7. **플랫폼 안정성**: Blood는 pre-alpha(1.0 전 하위 호환 없음), Windows experimental, 3.6M줄 자체 호스팅 컴파일러의 릴리스마다 문법/API 변경 가능. 버전 고정(`toolchain`)과 회귀 테스트 필수.
8. **디버깅**: WASM 트랩/스택트레이스 가독성, 브라우저 DevTools에서 Blood 소스 매핑은 미검증(스파이크 중 트랩 없음).
9. **네이티브 UI**: `pkg/ui` Windows 데스크톱은 문서상 "이전 컴파일러에서 통과, 스토어 개편 후 재검증 안 됨". 이번엔 미사용/미검증.

### 7.3 명확한 블로커

- **없음.** 툴체인 설치·빌드·실행·측정 모두 완료. 위 항목은 블로커가 아니라 Phase 1 게이트/리스크.

---

## 8. 산출물 경로 (절대 경로)

| 산출물 | 절대 경로 |
|---|---|
| 소스 프로젝트 | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\blood-phase0\` |
| 프로젝트 README | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\blood-phase0\README.md` |
| 이 보고서 | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\docs\BLOOD_PHASE0_SPIKE.md` |
| 자체 완결 데모 사이트 | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\proof\blood-phase0\web\index.html` |
| 빌드된 WASM | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\proof\blood-phase0\web\blood_phase0.wasm` |
| 데모 호스트 JS | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\proof\blood-phase0\web\host.js` |
| 네이티브 exe | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\proof\blood-phase0\blood_phase0.exe` |
| 스크린샷 (시작 상태) | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\proof\blood-phase0\screenshot.png` |
| 스크린샷 (이동 후) | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\proof\blood-phase0\screenshot-after-move.png` |
| 600프레임 측정 JSON | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\proof\blood-phase0\metrics.json` |
| 입력 후 측정 JSON | `C:\Users\volta\orca\workspaces\consolord\blood-phase0\proof\blood-phase0\metrics-after-input.json` |
| 툴체인 설치 위치 | `C:\Users\volta\AppData\Local\Programs\Blood\bin\blood.exe`, `C:\Users\volta\AppData\Local\Programs\LLVM-23.1.7\LLVM\bin\` |
| 다운로드 캐시 | `C:\Users\volta\AppData\Local\Programs\blood-dl\` |

데모 재실행:

```powershell
cd C:\Users\volta\orca\workspaces\consolord\blood-phase0\blood-phase0
node serve.mjs --port 8765 --root ..\proof\blood-phase0\web
# 브라우저에서 http://127.0.0.1:8765/
```

프루프 사이트는 `index.html`·`host.js`·`blood_phase0.wasm`·`assets/*.png`만으로 자체 완결되므로 어떤 정적 서버로도 열 수 있습니다 (WASM fetch 때문에 `file://` 직접 열기는 불가).

---

## 9. Phase 1 권고

**권고: Blood 포팅을 조건부로 계속 진행한다.** Phase 0 기준으로 Blood 0.0.30 + WASM은 “선술집 1개 실내를 60fps 이상으로 그리며 키보드로 걷는” 수준을 안정적으로 통과했고, PNG 디코드·JSON·구조적 동시성·네이티브 exe까지 도구는 갖춰져 있습니다. 다만 pre-alpha/experimental 리스크와 한글 UI·오디오·데이터 파이프라인 미검증을 감안해, **전체 포팅 확정은 Phase 1 게이트 통과 후로 미루는 것이 안전합니다.**

### Phase 1 (권장 범위: “선술집 + 마을 1개 수직 슬라이스”)

1. **렌더 파이프라인 정식화 (2~3일)**: Y-sort(FootY + Layer -1/0/+1), `tavern_counter_arm/corner` 분류, beer 오버레이, 그림자/글로우/조명, 카메라(또는 배경 베이크 + 엔티티만 재렌더). 성능이 부족하면 프레임버퍼 전체 blit 대신 배경 캐시 + dirty-rect, 또는 WebGL 텍스처 업로드(`texSubImage2D`)로 전환. 목표: 마을/선술집/예배당 각 1씬에서 tick p95 < 10ms.
2. **데이터 파이프라인 (1~2일)**: Go 빌드 타임에 `world.yaml`/카탈로그 → JSON 변환, Blood `@derive(std.Json)`로 로드. 스펙 `docs/BLOOD_PORT_SPECS/03_data_schemas.md` 기준으로 필드 누락/타입 패리티 골든 테스트. 또는 `pkg/yaml` 직접 사용 비교.
3. **게임 로직 패리티 (3~5일)**: `LoadCurrentMap`(베이스 지형 추론 포함), `isSolidTileInZone`, `Move`(트리거: `K`/`R`/`<`, 시설/상점/대화), 좌석/BFS/NPC 근접 판정을 Blood로 이식하고, Go 테스트 벡터를 그대로 Blood `test`로 옮겨 **동일 입력 → 동일 출력** 패리티 확보. Go `go test ./...`와 Blood 테스트를 CI에서 병행.
4. **한글 텍스트/UI 스파이크 (게이트, 2~3일)**: `font.otf`로 한글 대화/상점/퀘스트/로그를 그릴 수 있는지 확인. 선택지: (a) `pkg/ui` + `ui.web` 호스트 사용, (b) Blood WASM에서 글리프 아틀라스를 만들어 프레임버퍼에 blit + JS는 blit만, (c) 캔버스 텍스트는 JS에 위임. **한글 렌더링이 불가능하거나 과도하게 비싸면 전체 포팅 전략 재검토.**
5. **오디오 스파이크 (게이트, 1~2일)**: `pkg/audio` WASM 지원 또는 JS WebAudio 브리지로 BGM/효과음 1개씩 재생 성공 확인. 스펙 `05_audio_i18n.md`의 합성 파라미터 이식 가능성 확인.
6. **호스트 ABI/저장 표준화 (1일)**: `bp0_*` 스타일 ABI 문서화/래퍼화(`[u8]`=ptr+len, `u64`=BigInt, memory.grow 시 뷰 재생성), 세이브는 IndexedDB/localStorage 브리지 또는 `std.json`+파일(네이티브). 입력은 키 비트마스크 + 포인터(마우스) 확장.

### Phase 1 통과 기준 (Go 조건)

- 선술집/마을/예배당 3씬 렌더 + 이동/상호작용이 Go 클라이언트와 시각·규칙 패리티(골든 테스트).
- 60Hz 기준 tick p95 < 10ms 유지, WASM gzip < 1.5MB(에셋 별도).
- 한글 텍스트 렌더 + 오디오 재생 + YAML→Blood 데이터 로드가 모두 동작.
- Blood 0.0.30 고정 툴체인으로 클린 빌드 재현(`build.ps1`/CI) 및 `go test ./...` 그린 유지.

### 최종 포팅 판단

- **지금 시점의 전체 포팅 가능성**: 기술적으로 **가능** (WASM 2D 게임 루프/이미지/데이터/네이티브 모두 실증). 단 “전체 Consolord(마을 4개, 야생, 예배당, 전투, 대화, 상점, 인벤토리, 저장, 한글 UI, 오디오)”를 한 번에 옮기기엔 Blood 생태계가 아직 얇고 pre-alpha라, **단계적 포팅 + Go 레퍼런스 유지**가 맞습니다.
- **중단 기준**: Phase 1에서 한글 텍스트 렌더링 또는 오디오가 Blood에서 실용적 대안 없이 막히거나, WASM 성능이 tick p95 > 16ms로 60fps를 못 지키면, 그 시점에 (a) 렌더/호스트만 JS/TS로 분리하고 Blood는 로직만, 또는 (b) Go 클라이언트 유지로 회귀 결정.
