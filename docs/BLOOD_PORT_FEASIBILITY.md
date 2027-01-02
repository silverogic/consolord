# Consolord → Blood 언어 전면 포팅 가능성 검토 보고서

- 작성일: 2027-01-02 (KST)
- 기준 Go 스냅샷: `a9ca410` (로컬 `main`), 보존 브랜치 `golang-final`
- 검토 대상: Consolord(Go 1.27.5 + Ebitengine v2.10.7) 전체 코드베이스 → [Blood](https://blood-lang.org) (`anomalyco/blood`) 완전 포팅
- 검토 방식: 저장소 실측 + Blood 0.0.30 공식 문서/릴리스/패키지 조사 + Windows 로컬 툴체인 실동작 검증 + 소규모 수직 슬라이스 PoC 구현
- 관련 산출물:
  - `blood/` — 이번 작업에서 만든 Blood 수직 슬라이스 PoC (데이터·규칙·i18n·CPU 렌더·PNG·CLI, 테스트 12개)
  - `docs/blood-poc/` — PoC 실행 증거(타운 맵 PNG, 영/한 실행 로그 설명)
  - `docs/BLOOD_PORT_SPECS/` — 포팅 대상 세부 스펙 01~06 (main `18553aa`)
  - `docs/BLOOD_PHASE0_SPIKE.md`, `blood-phase0/` — 별도 Phase 0 스파이크 (main `c10b75b`)

> **한 줄 결론:** 기술적으로는 **조건부 가능**하지만, **지금 전면 포팅은 권장하지 않는다.** Blood는 2026-12-12 공개된 pre-alpha(1.0 전 하위 호환 없음)이며 Windows는 experimental, 60fps CPU/WASM 게임 루프와 PNG 디코드는 이미 실측으로 통과했으나 한글 폰트 렌더링·오디오 재생·Ebiten급 게임 프레임워크·전체 에셋 파이프라인은 아직 검증되지 않았다. 56k LOC 중 58%가 Ebiten 의존 절차적 픽셀 렌더러(`internal/gfx`)이고 318개 Go 테스트가 골든 레퍼런스 역할을 하므로, **Go를 골든 레퍼런스로 유지한 채 Phase 1 수직 슬라이스 게이트를 통과한 뒤 단계적으로 이전**하는 것이 안전하다.

---

## 1. Consolord 코드 실측

### 1.1 규모 (2027-01-02, 작업 트리 기준)

| 구분 | 파일 수 | 원시 라인 | 공백 제외 | 주석 제외 |
|---|---:|---:|---:|---:|
| 비테스트 `.go` | 129 | 56,070 | 52,633 | 48,306 |
| 테스트 `*_test.go` | 79 | 16,506 | 15,701 | 14,999 |
| **전체** | **208** | **72,576** | **68,334** | **63,305** |

- Go 테스트 함수(`^func Test`) **318개** (gfx 213, game 58, data 16, ui 10, previewproof 7, i18n 4, chairgen 4, generate-gear 4, tavernbargen 2).
- `go build ./...` 성공(Go 1.27.5 windows/amd64), 기존 Go 코드는 무수정.

### 1.2 패키지별 비테스트 LOC

| 패키지 | 파일 | LOC | 비중 | 성격 |
|---|---:|---:|---:|---|
| `internal/gfx` | 60 | 32,511 | 58.0% | Ebiten 앱/입력/오디오 + CPU 픽셀 렌더러/생성기 |
| `internal/game` | 13 | 3,335 | 5.9% | 전투·경제·인벤·지도·퀘스트·저장 로직 |
| `internal/ui` | 7 | 2,739 | 4.9% | RGBA 프레임버퍼·타일맵·팔레트 드로잉 |
| `internal/data` | 8 | 2,494 | 4.4% | YAML 카탈로그 구조체·로더·NPC 스펙 |
| `internal/i18n` | 2 | 144 | 0.3% | ko/en YAML 번들, OS 로케일 감지 |
| `cmd/consolord` | 1 | 57 | 0.1% | 엔트리포인트(윈도우/아이콘/실행) |
| **런타임 합계** | **91** | **41,280** | **73.6%** | |
| `internal/{chairgen,pewgen,tavernbargen}` | 3 | 1,280 | 2.3% | 생성기 라이브러리 |
| `cmd/*` 도구 18개 | 35 | 13,510 | 24.1% | proof/생성/검증 도구 |
| **비테스트 합계** | **129** | **56,070** | **100%** | |

`cmd/*` 도구 LOC 상위: `proofgen` 4,379 · `previewproof` 2,322 · `npctrimproof` 1,478 · `basemotionproof` 935 · `chapelpewsproof` 763 · `hatsiderunproof` 742 · `hairproof` 691 · `hatsidefinishproof` 661 · `hatsideproof` 416 · `sitproof` 354 · `hatshadowproof` 317 · `generate-gear` 297 · `npcproof` 286 · `verify-assets` 97 · `chairgen` 84 · `generate-assets` 62 · `pewgen` 53 · `tavernbargen` 46 · `generate-hat-side` 21. 총 18개 도구 명령(`cmd/consolord` 제외).

### 1.3 의존성·API 사용면

| 항목 | 실측 | 포팅 관점 |
|---|---|---|
| `github.com/hajimehoshi/ebiten/v2` | 33개 파일 언급(테스트 포함), 비테스트 20개 파일 9,447 LOC, 309회 사용 | `RunGame`, `NewImage`/`NewImageFromImage`, `DrawImageOptions`/`GeoM`/`FilterNearest`, `AppendInputChars`, `IsKeyPressed` + Key 상수 약 50개, `SetWindow*`, `SetFullscreen`, `SetWindowIcon`, `Termination`, `FinalScreen` |
| `ebiten/v2/text/v2`, `vector` | `gfx/app.go`, `assets.go`, `inventory_ui.go`, `landscape.go`, `tileset.go`, `ui_theme.go` | 한글 UI·수치·부제 렌더링은 `font.otf` + go-text/typesetting 경로 → Blood에서 **한글 폰트 렌더링 미검증** |
| `ebiten/v2/audio` (내부 oto/purego) | `internal/gfx/sound.go` 741 LOC, 1개 파일 | 22050Hz 16-bit 스테레오 PCM을 순수 Go로 합성(9 BGM + 12 SFX) 후 Ebiten 오디오로 재생. Blood `pkg/audio`는 오프라인 DSP/WAV만 문서화, 재생 장치 연동 없음 |
| `gopkg.in/yaml.v3` | 5개 파일 (data 3, i18n 1, 테스트 1) | 구조체 태그 언마샬. Blood `pkg/yaml`은 DOM API만 제공(구조체 derive 없음) → 수동 매핑 필요 |
| `github.com/jeandeaual/go-locale` | 1개 파일 (`internal/i18n/detect.go`) | OS 로케일 조회 1곳. Blood에서 명시적 `--lang`/환경변수로 대체 용이 |
| `image/png` (+`embed`) | 비테스트 29개 파일 14,503 LOC가 PNG 언급 | 220개 내장 PNG + `font.otf`(4.99MB). `go:embed` 5곳. Blood `pkg/image` PNG 디코드/인코드 확인됨, `go:embed` 대응 없음 → 코드젠으로 대체(이번 PoC에서 `gen_embed.mjs`로 검증) |
| `encoding/json` | 5개 파일 | 저장/로드(`save.go`) 및 도구 출력. Blood `std.json` + `@derive(std.Json)` 대응 가능 |
| 순수 표준 라이브러리 로직 | 비테스트 77개 파일 30,959 LOC는 ebiten/png/yaml/embed/json을 직접 import하지 않음 | 단, 상당수는 gfx 내부의 CPU 드로잉/생성 코드로 `image` 버퍼를 사용 |

- **에셋:** PNG 229개(총 7,046,333 B = 6.72MiB). 이 중 `internal/gfx/assets` 내장 PNG 220개(스프라이트 202 · 타일 16 · 건물 아틀라스 1 · 아이콘 1, 약 4.99MB) + 나머지 9개는 `proof/` 산출물(1.94MB). `font.otf` 4.99MB 별도. 내장 에셋 합계 약 9.7MB.
- **데이터:** YAML 11개(데이터 9 + 로케일 2). 주요 데이터: `world.yaml` 299줄(4개 도시, town/wilds ASCII 맵 54열×28행), `items.yaml` 427줄(43개), `classes.yaml` 225줄(5개), `monsters.yaml` 121줄(9개), `quests.yaml` 79줄(8개), `npc_roster.yaml` 465줄, `equipment_recipes.yaml` 567줄. 로케일 ko/en 각 161줄.
- **아키텍처:** Ebiten은 창·GPU 프레젠테이션·입력·오디오 재생 담당이고, 게임 세계/캐릭터/건물/타일 렌더링 상당 부분은 CPU에서 RGBA `image` 버퍼에 그린 뒤 Ebiten 이미지로 올리는 구조. 즉 "Ebiten 의존"과 "순수 CPU 렌더 로직"이 `gfx` 안에 뒤섞여 있어 기계적 분리·이식이 어렵다.
- **빌드/테스트:** Windows 데스크톱 타깃, `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H=windowsgui"`, `go test ./internal/...`.

---

## 2. Blood 언어 조사 (2027-01-02 기준, 공식 문서·릴리스 확인)

### 2.1 상태·성숙도

| 항목 | 확인 내용 | 출처 |
|---|---|---|
| 버전 | 최신 안정 태그 `v0.0.30` (2027-01-01 게시), 로컬 배너 `blood 0.0.30 (#29ac5249, store vintage #0a10e4f8)` | GitHub Releases |
| 릴리스 속도 | 버전 태그 12개: `v0.0.19`(2026-12-22) → `v0.0.30`(2027-01-01), **약 10일간 12회** | GitHub Releases API |
| 성숙도 경고 | README 원문: "early pre-alpha and will change a lot, **with no backward compatibility before 1.0**" / llms.txt: "early pre-alpha, with no backward compatibility before 1.0. Cryptography and TLS are unaudited" | README, llms.txt |
| 저장소 | 2026-12-12 생성, 기본 브랜치 `dev`, MIT 라이선스, 약 36.7k stars / 1,940 forks / 3,927 open issues (2027-01-02 조회) | GitHub API |
| 자기호스팅 | `compiler/`가 Blood 자체로 작성된 self-hosting 컴파일러, 자체 코드 360만 줄 규모라고 README에 기재 | README |
| 소유권 검사 | 컴파일 타임 소유권/빌림/`linear`/`move`/`view` 검사 존재. 단, pre-alpha로 규칙·진단·문법이 릴리스마다 변경(예: `let mut` 제거, `to-0.0.30.blood` 마이그레이션 문서) | `blood guide ownership`, `skills/blood/SKILL.md` |
| 도구 | `blood check/test/lint/build/run/bench/profile/pkg/lsp/toolchain/rewrite`, VS Code/Zed/Neovim/Sublime 지원, `blood lsp` | README, SKILL.md |
| 하위 호환 | 릴리스마다 `UPGRADE.md`/`api-diff.txt` 제공, 구문·API 변경 빈번. Windows는 `blood toolchain install` 미지원 | `docs/guide/packages.md`, `docs/guide/upgrading.md` |

### 2.2 타깃·플랫폼

공식 `docs/targets.md` 기준:

| 타깃 | 상태 | 비고 |
|---|---|---|
| `macos-arm64` | CI 테스트, 릴리스 바이너리 | macOS 15+ |
| `linux-x64`, `linux-arm64` | CI/릴리스 | glibc 2.27+, Clang 16+/18+ |
| **`windows-x64`** | **Experimental, CI 테스트** | Clang 16+ & `lld-link.exe`, MSVC Build Tools + Windows SDK, PowerShell 7(설치 스크립트) |
| `windows-arm64` | Experimental, 교차 컴파일만 | ABI 검사만 |
| `wasm32-unknown-unknown` | CI 테스트(`ui-preview`) | `wasm-ld` 필요, freestanding, 단일 스레드 |
| `wasm32-wasip1` | 교차 컴파일 | WASI Stdio만 |
| iOS/tvOS/watchOS/visionOS/Android | 교차 컴파일(일부 staticlib만) | 데스크톱 게임 범위 밖 |

- Windows 네이티브 exe 빌드·실행은 이번 작업에서 **실제 성공**(§4). 단 Windows 가이드는 "0.x에서 experimental"이며 데스크톱 `pkg/ui` 전체 스위트는 저장소 개편 이후 재검증되지 않았다고 명시.
- WebAssembly는 게임 루프에 충분한 성능(§4.3 Phase 0 실측)이지만 공식 Canvas/WebGL 게임 바인딩은 없음.

### 2.3 그래픽·UI·게임 루프

| 질문 | 확인 결과 | 판정 |
|---|---|---|
| 네이티브 UI (`pkg/ui`) | `ui.app.run`/`ui.app.Runner`. Windows는 Direct3D 12 + DirectWrite + 접근성(`pkg/ui/win/`). 위젯/레이아웃/텍스트/애니메이션 제공. FFI(`allow_ffi: true`, `allow_callbacks`) 필요. `pkg/ui` 전체 스위트는 Windows 전면 재검증 안 됨 | 위젯 UI는 존재, **게임용 Ebiten 대체는 아님** |
| 웹 UI (`pkg/ui/web`) | `ui.App`용 브라우저 호스트. WebGPU(`navigator.gpu`, WGSL) + Canvas 2D 폴백 + JS 호스트. 리테인드 UI용이며 스프라이트 배치/Y-sort 게임 루프 라이브러리가 아님 | UI 어댑터 존재, 게임 엔진 아님 |
| 커스텀 픽셀 프레임버퍼 | `ui`에 `v.canvas`/`canvas_static` 리프 존재(문서상). 게임 루프는 Phase 0에서 **WASM `@export` + JS Canvas 2D `putImageData`**로 1120×448 RGBA 소프트웨어 렌더 60fps+ 검증. WebGL2/WebGPU 텍스처 업로드 게임 렌더러는 **미검증** | CPU 프레임버퍼 방식 **검증**, GPU 게임 렌더러 **미검증** |
| PNG·이미지 | `pkg/image`: PNG/JPEG/GIF/WebP/BMP/QOI/PPM/TGA/TIFF 디코드·인코드, straight RGBA8, 순수 Blood. Phase 0에서 7개 에셋 PNG 디코드(WASM) 및 이번 PoC에서 PNG 인코드 검증 | **가능** |
| 폰트/텍스트 | `std`에 2D 캔버스/DOM 없음. `pkg/ui` 텍스트·`pkg/font`/`text.font` 카탈로그 존재. Phase 0에서 **한글 텍스트 렌더링 미검증**(가장 중요한 미확인 리스크) | **미검증** |
| 입력 | Phase 0에서 JS 키보드→비트마스크 전달로 이동 검증. 마우스·게임패드는 `pkg/ui` 밖에서는 직접 브리지 필요 | 키보드 **검증**, 마우스/패드 **미검증** |
| 오디오 재생·합성 | `pkg/audio`: 순수 Blood DSP, 신스, WAV 인코드/디코드(메모리). **재생 장치/브라우저 출력 API는 문서에 없음**. PCM 합성 자체는 이식 가능하나 Windows 재생·WASM WebAudio 브리지는 C FFI/JS 브리지 작업 필요 | 합성 **가능**, 재생 **미검증·추가작업** |
| 게임 루프/타이밍 | Phase 0: rAF 120Hz, Blood tick 평균 5.23ms/p95 7.10ms(1120×448 RGBA 소프트웨어 렌더+PNG 7개 디코드 포함), 60fps 예산 대비 평균 11.4ms 여유. `dt` 클램프·애니메이션 직접 구현 | **가능**, 렌더러 고도화 시 재측정 필요 |

### 2.4 표준 라이브러리·생태계

| 영역 | Blood 현황 | Consolord 포팅 영향 |
|---|---|---|
| YAML | `pkg/yaml` (순수 Blood YAML 1.2.2, DOM `Doc`, 버퍼 재사용 API). **구조체 언마샬/derive 없음** | 11개 YAML을 수동 DOM 매핑하거나 빌드 시 JSON 변환 필요. 이번 PoC에서 클래스/아이템/몬스터/도시/퀘스트+로케일 파싱·테스트 성공(나머지 NPC/레시피/바인딩 4개 파일은 미이식) |
| JSON | `std.json` + `@derive(std.Json)`, `Cursor`, pretty print | 저장/로드·도구 출력 이식 용이 |
| 컴파일 타임 임베드 | `go:embed` 대응 기능을 std/문서에서 찾지 못함. 이번 PoC는 Node 스크립트로 YAML을 Blood 문자열 상수로 생성 | 에셋 220 PNG + 5MB 폰트 임베드 정책 별도 설계 필요(런타임 로드/코드젠/패키지 리소스) |
| 압축/인코딩 | `std.compress`(gzip/deflate/zstd), `std.enc`(hex/base64), `pkg/image`, `pkg/yaml`, `pkg/csv`, `pkg/toml`, `pkg/zip`, `pkg/flac` 등 1P 카탈로그 | 대부분 대응 |
| 동시성 | `std.tasks` 구조적 동시성(scope/fork/race/all), `PoolTasks`, `Mutex`/`Atomic`/`Channel`, `std.sync`. WASM은 단일 스레드 | Go goroutine 의존은 크지 않음(Ebiten Update/Draw 중심). WASM 단일 스레드 제약 유의 |
| FFI | `extern service`, `@export`/`@c_fn`, `@repr(C)`, `abi.C`, `Link { c_sources, libs, ... }`, `--emit cdylib/staticlib`, `allow_ffi`/`ffi.symbols`. Windows `SUBSYSTEM:WINDOWS` ld_flags 가능 | C 라이브러리 연동·Go 하이브리드 경로 가능하나 CGO 없는 현재 빌드(`CGO_ENABLED=0`)와 상충 |
| 패키지 관리 | `package.blood`/`package.lock`, `blood pkg add/lock/fetch`, 1P 카탈로그를 컴파일러 릴리스 태그(`refs/tags/v0.0.30`)에 고정, Git 직접 의존 | 첫 파티 패키지(|image|,|yaml|,|audio|,|ui|) 의존은 쉬움. 외부 생태계/서드파티 라이브러리는 거의 없음 |
| 테스트 | `blood test` VM 엔진(Clang 없이 실행 가능) + native 엔진(Clang 필요), `assert`, 프로퍼티 기반 테스트+shrinking, `verify` 모델 검사, `MemFs`/가상时钟, `@budget(max_heap_allocs)` | 이번 PoC 12개 테스트 VM/native 모두 통과. Go 318개 테스트 이식은 상당한 수작업 |
| LSP/디버거 | `blood lsp` + 편집기 플러그인. 소스 레벨 디버거·프로파일러는 `blood profile`/`blood bench` 수준(브레이크포인트 디버거는 문서에서 확인 안 됨) | 디버깅 생산성 리스크 |
| 표준 라이브러리 규모 | std 시그니처 문서(`std.sig` 0.5MB), 가이드 19종, 1P 패키지 다수(UI/TUI/SQL/HTTP/YAML/JSON/압축/이미지/오디오/GPU/셰이더/폰트 등) | 문서는 충실하나 릴리스마다 API 변경 |

### 2.5 이 Windows 머신의 툴체인 현황

| 항목 | 초기 상태 | 이번 작업 조치·결과 |
|---|---|---|
| `blood` 명령 | PATH에 없음 | 공식 릴리스 `blood-0.0.30-windows-x86_64.zip`(117,221,685 B)을 임시 폴더에 다운로드·압축 해제해 로컬 실행 확인. **시스템 PATH/전역 설치 변경 없음** |
| Clang/`lld-link`/`wasm-ld` | PATH에 없음. VS 2022 Community의 `VC\Tools\Llvm`에는 `clang-format`/`clang-tidy`만 존재 | LLVM 23.1.7 `clang+llvm-23.1.7-x86_64-pc-windows-msvc.tar.xz`(901,266,728 B)를 임시 폴더에 추출. `BLOOD_CC`/PATH를 프로세스 한정으로 지정 |
| MSVC/Windows SDK | VS 2022 Community + Windows SDK 존재 | 링크에 활용됨 |
| `blood check` / `blood test --engine vm` | Clang 없이 동작 | PoC에서 `ok: check`, 테스트 12/12 통과 |
| `blood build` (native exe) | 최초 `could not start clang.exe` 거부 | LLVM 추출 후 **성공**: `consolord.exe` 787,456 B 생성·실행 확인 |
| `blood test --engine native` | Clang 필요 | **12/12 통과** |
| `pkg add yaml/image` | 오프라인 카탈로그 등록 | `package.lock`에 `yaml 0.1.0`, `image 0.1.0` (`refs/tags/v0.0.30`, commit `c28f0905…`) 고정 |

> 참고: 공식 `install.ps1`/LLVM MSI 설치는 관리자 권한이나 사용자 PATH 변경을 수반하므로 이번 검토에서는 임시 폴더 실행으로 한정했다. 다른 Phase 0 스파이크(main `c10b75b`)에서는 사용자 로컬(`%LOCALAPPDATA%\Programs`)에 설치해 동일하게 동작함을 확인했다.

---

## 3. Go → Blood 이식 관점 정리

| Go 관용구 | Blood 대응 | 난이도·주의 |
|---|---|---|
| `struct` + YAML/JSON 태그 | `struct` + 수동 DOM 매핑(JSON은 `@derive(std.Json)`) | YAML 구조체 언마샬 부재로 보일러플레이트 증가. 필드 누락 시 Go처럼 0값 기본 처리 직접 구현 |
| `interface{}`/인터페이스 | `trait`, 제네릭, `enum`+`match`. `dyn`/연관 타입/제네릭 트레이트 메서드 없음 | 동적 다형성은 enum 태그/서비스 레이어로 재설계 |
| goroutine/`go`/채널 | `scope`/`fork`/`all`/`race`, `Channel`, `PoolTasks`. WASM은 1스레드 | 런타임은 대부분 단일 루프라 영향 작음. 생성기 병렬화 시 제약 |
| GC/포인터 공유 | 소유권/빌림/`mut`/`move`, `Box`, `Shared`, `Vec`, `Map`. 수명 파라미터 없음 | Ebiten식 "전역 캐시/공유 이미지 포인터" 패턴을 인덱스/아레나/명시적 소유로 재설계해야 함 |
| `error` 반환 | `fails { E }`와 `?`/`catch`/`??` | 테스트에서 `?` 사용 가능. 에러 열거 설계 필요 |
| 슬라이스/맵/문자열 | `Vec<T>`, `Map<K,V>`, `str`(UTF-8, 소유/`view str` 구분), `Bytes` | 문자열 연결 `+` 없음(`push`/포맷 리터럴). UTF-8 바이트 인덱싱 주의 |
| `image.RGBA`/`draw` | `Vec<u8>` RGBA 버퍼 + `pkg/image` `Image { w, h, pixels }` | CPU 렌더는 거의 1:1 이식 가능(이번 PoC에서 블렌딩·타일 렌더·PNG 인코드 검증) |
| `math/rand` | 직접 구현(xorshift 등) 또는 `std.rand` | Go 시드 시퀀스와 달라 테스트 기대값은 알고리즘 기준으로 재작성 필요 |
| `go:embed` | 공식 대응 없음 → 코드젠 상수/런타임 로드/패키지 리소스 | 220 PNG+폰트 임베드 정책 필요 |
| `go test` | `test "..."`, `*_tests.blood`, VM/native 엔진 | 318개 테스트 이식·골든 비교 전략 필요 |
| `fmt.Sprintf` | `"$x ${expr}"` 포맷 리터럴, `std.text.show` | 로케일 `%s/%d/%%` 템플릿은 포매터 직접 구현(이번 PoC 구현·테스트) |
| 제네릭/컬렉션 | 제네릭 있음. 단 `Vec[i]`는 범위 밖 트랩, `get`은 `NotFound` failure | 방어적 접근 API로 변환 |
| `switch`/상수 | `match`, `enum`, `const` | 흐름 제어는 유사하나 `goto` 없음(`world.go`의 `goto doneDoor` 등은 헬퍼로 분해) |
| 클로저/콜백 | 클로저 있음. 단 저장 클로저는 캡처 불가, 콜백 내부 `mut` 캡처 제약(Phase 0 `block_expand` 이슈) | 콜백 많은 Ebiten UI 코드는 구조 변경 필요 |

---

## 4. 이번 작업에서 실제로 검증한 것 (PoC)

### 4.1 만든 것 — `blood/` (독립 Blood 패키지, Go 빌드 무영향)

| 파일 | LOC(대략) | 내용 |
|---|---:|---|
| `blood/data.blood` | ~530 | YAML DOM 파싱으로 `Catalog` 구성: 클래스 5·아이템 43·도시 4(town/wilds 맵 포함)·몬스터 9·퀘스트 8, `weapon_fit_for`/`armor_fit_for` 규칙 포함 |
| `blood/game.blood` | ~900 | `Rng`, `Player`/인벤토리, 장착/해제, 무기·방어구 fit, `player_atk/def`, 상점가/판매가/`market_tag`(일일 시세·붐), 전투(공격·스킬·방어·도주·적 턴·승리/패배), 경험치/레벨업, `new_engine` |
| `blood/i18n.blood` | ~120 | ko/en 로케일 로드, `t`/`t_args`(`%s/%d/%%`), `pick`, 언어 정규화·파싱 |
| `blood/render.blood` | ~200 | RGBA `Frame`(straight-alpha 블렌딩·사각형·타원·nearest 확대), 팔레트 부분집합, ASCII 맵 8px 타일 렌더, PNG 인코드(`pkg/image`) |
| `blood/main.blood` | ~80 | CLI(`--lang/--class/--name/--seed/--out`): 데이터 로드→전투 데모→로그 출력→타운 맵 2배 PNG 저장 |
| `blood/embedded.blood` | 생성물(60KB) | `gen_embed.mjs`가 `internal/data` 5개 YAML + 로케일 2개를 문자열 상수로 코드젠(`go:embed` 대체) |
| `blood/port_tests.blood` | ~250 | **12개 테스트**: 카탈로그 수/스키마, i18n 포맷·정규화, 기사 기본 스탯/ATK/DEF/캐리, 장비 스왑, 시세 공식, 무게 제한, 전투 스킬 데미지·방어 버프, 시드 결정성, 매직 무기 게이트, 레벨업 성장표, 프레임버퍼 블렌딩·PNG 시그니처, ASCII 맵 렌더·확대 |

- Go 쪽 동작과 대조한 기대값: 기사 HP 120/STM 90/Gold 60, ATK 15/DEF 15/Carry 12, Shield Bash 데미지 25(슬라임 HP 28→3), 방어 버프 +5, 레벨업 시 STR 11/VIT 11/MaxHP 137/MaxSTM 98/NextEXP 73, 시세 `rye_bread` 구매 5·판매 4, `iron_sword` 구매 53·판매 31 등 — **모두 Go 규칙과 일치**.
- 결과: `blood check` 통과, `blood test --engine vm` 12/12 통과, `blood build -o consolord.exe` 성공(787,456 B), `blood test --engine native` 12/12 통과, 네이티브 실행으로 영/한 전투 로그 출력 및 `docs/blood-poc/town.png`(864×448, 4,028 B)·`town-ko.png` 생성.
- 이번 PoC가 **하지 않은 것**: NPC/스케줄/대화 데이터(`npcs.yaml`, `npc_roster.yaml`), 장비 레시피/바인딩, 지도 로딩/충돌/NPC 시야, 퀘스트 수락/완료 흐름, 저장/로드, 전체 gfx 렌더러 32k LOC, Ebiten UI 화면/입력/텍스트, 오디오 합성/재생, 도구 18개, Go 테스트 79파일 이식, 이미지 에셋 로딩.

### 4.2 별도 Phase 0 스파이크로 확인된 것 (main `c10b75b`, `docs/BLOOD_PHASE0_SPIKE.md`)

- Blood 0.0.30 + LLVM 23.1.7로 Windows 네이티브 exe(94.7KB)·WASM(799KB, gzip 292KB) 빌드·실행 성공.
- 선술집 ASCII 맵(35×14) 파싱·충돌(`isSolidTile`+술집 `K`)·이동·110ms 스텝·좌석/출구 규칙 일부와 32px HD 타일 PNG 7개 디코드를 WASM/네이티브에서 검증.
- Headless Chrome 1280×1080, 600프레임 측정: rAF 120fps, **Blood tick 평균 5.23ms / p95 7.10ms**(1120×448 RGBA 소프트웨어 렌더+에셋 디코드), PNG 디코드 합계 약 10.2ms, 시작→첫 프레임 205ms, WASM 재빌드 1.7~2.8s, 네이티브 재빌드 1.2s.
- WASM ABI: `[u8]`=ptr+len, `u64`=BigInt, `blood_alloc/free`, import 0개. 공식 Canvas/WebGL 게임 바인딩은 없어 JS 호스트(263줄)로 `putImageData` blit.
- 알려진 마찰: `let mut` 제거, `image.Error` try/catch 필요, `try_with_box_mut` 콜백 내 `mut` 캡처 제약(`block_expand`), `dbg` 릴리스 제거.

### 4.3 아직 검증되지 않은 리스크 (전면 포팅 전 반드시 확인)

1. **한글 텍스트 렌더링**: `font.otf`(5MB)로 한글 UI/수치/부제/전투 로그를 Blood에서 어떻게 그릴지 미검증. 선택지: `pkg/ui` + `ui.web` 사용, WASM에서 글리프 아틀라스 생성 후 blit, 또는 JS 캔버스에 텍스트 위임. **가장 큰 미지수.**
2. **오디오 재생**: `pkg/audio`의 합성 결과를 Windows(네이티브)와 브라우저(WASM)에서 실제 출력하는 경로 미검증. BGM 9곡+SFX 12개의 합성 파라미터 이식은 순수 계산이라 가능하나 재생 브리지 비용 산정 필요.
3. **YAML 전체 데이터/에셋 파이프라인**: NPC 로스터·스케줄·레시피·바인딩(4개 YAML, 약 1,100줄)과 220 PNG + 폰트 임베드/로딩/캐시 전략 미검증.
4. **렌더링 충실도/성능**: Y-sort, 그림자·발광·조명, 건물/캐릭터/장비 절차적 렌더러(32.5k LOC), 카메라·스케일링, 전체 씬에서 60fps 유지. Phase 0은 정적 선술집 1개 씬 기준.
5. **UI/입력**: 타이틀·캐릭터 생성·상점·전투·인벤토리 등 Ebiten 화면 20여 개와 마우스/키보드 입력, 한글 IME/텍스트 필드.
6. **디버깅·생산성**: 소스 레벨 디버거 부재, pre-alpha API/문법 변경 빈도, Windows experimental. 318개 Go 테스트를 어떤 기준으로 이식·유지할지.
7. **도구 18개**: proof/생성 도구들은 Go `image/png`와 `internal/gfx` CPU 렌더러에 의존. 이들을 Blood로 옮길지, Go에 남길지(하이브리드) 결정 필요. 전면 포팅이면 13.5k LOC 추가 이식.

---

## 5. 공수 매트릭스 (러프 추정)

전제: 숙련 Go 개발자 1명(Blood 학습 포함), 기존 Go 코드/테스트를 골든 레퍼런스로 활용, AI 보조 활용. Blood pre-alpha API 변동으로 인한 **재작업 20~40%** 별도 리스크.

| 전략 | 내용 | 예상 공수(1인) | 리스크 | 비고 |
|---|---|---:|---|---|
| **A. 전면 재작성 (Blood 네이티브/웹)** | 데이터·게임 규칙·전투·NPC·저장 + gfx 32.5k LOC 렌더러 재구축 + UI 화면/한글 폰트 + 오디오 + 도구 18개 + 테스트 이식 | **약 20~40 인주 (5~10개월)** — 낙관 16주, 현실 24~32주, pre-alpha 재작업 시 +30% | **매우 높음** | 그래픽/오디오/한글/전체 에셋이 병목. Windows experimental·1.0 전 호환성 없음 |
| **B. 하이브리드 (Go/Ebiten 런타임 유지 + Blood 코어)** | Blood를 `cdylib`/CLI/`wasm`으로 빌드해 Go에서 FFI/서브프로세스 호출, 또는 Blood가 Go 로직을 호출. 데이터/전투/경제/맵 규칙 이전 | PoC 3~6주, 프로덕션 10~16주 | 높음 | 현재 Go는 `CGO_ENABLED=0` 단일 exe라 C FFI 도입 시 빌드·배포·안티바이러스/서명 복잡도 증가. 경계면 데이터 동기화·이중 런타임 유지비. 권장하지 않음 |
| **C. 점진적 strangler (순수 모듈부터 Blood 이전, Go가 UI/렌더 유지)** | ① 데이터/전투/경제/무기 fit/지도 규칙 등 순수 로직(약 6~9k LOC) Blood 이식 + Go와 동일 골든 테스트 → ② 렌더 서브시스템(팔레트/타일/건물/캐릭터) → ③ UI/오디오/도구 | 순수 로직 4~8주, 렌더 포함 12~24주 | 중간 | Go가 계속 출시 가능. 단 장기간 이중 코드베이스 유지. **Blood 1.0/Windows 안정화 이후 재개**가 전제 |
| **D. 대기 + PoC/게이트** | 지금은 Go 유지, Phase 1 수직 슬라이스(선술집+마을, 한글/오디오/데이터 패리티)만 검증하고 전면 포팅 결정 보류 | **1~2주 게이트 검증** (이번 Phase 0는 완료) | 낮음 | **현 시점 권장안.** Blood 릴리스 안정화·1.0 로드맵·Windows GA·에코시스템 성숙 확인 후 A/C 재평가 |

### 5.1 모듈별 난이도 세분화 (A 기준)

| 영역 | 기존 LOC | Blood 이식 난이도 | 비고 |
|---|---:|---|---|
| 데이터 스키마/YAML 로더 | ~2.5k | 중 | DOM 매핑 보일러플레이트, 스키마 03 문서 활용. 이번 PoC로 절반 검증 |
| 게임 규칙/전투/경제/인벤/퀘스트 | ~3.3k | 낮음~중 | 순수 로직, 이번 PoC로 핵심 검증. 테스트 이식 용이 |
| i18n | 0.15k | 낮음 | 로케일 감지만 대체. 포매터 구현됨 |
| CPU 렌더러/타일/건물/캐릭터/장비 (`gfx`+`ui`) | ~35k | **매우 높음** | 58%+ 비중, 220 PNG+절차적 아트, 픽셀 동일성 요구, Ebiten 드로잉(텍스트/벡터/이미지) 대체 |
| Ebiten 앱/화면/입력/텍스트/오디오 | 앱 2.9k + sound 0.7k + 기타 | 높음 | 한글 폰트, UI 20여 화면, 입력, BGM/SFX 재생 |
| 생성기·proof 도구 18개 | ~14.8k | 중~높음 | headless PNG/검증 파이프라인, 렌더러 의존 |
| 테스트 318개 | 16.5k | 중 | 골든/패리티 테스트 재작성 + CI 이중화 |
| 에셋/임베드/패키징 | 220 PNG+폰트 9.7MB | 중 | 코드젠/런타임 로드/압축 전략 |

---

## 6. 권장 단계 계획

### Phase 0 (완료) — 기반·수평 슬라이스 검증
- (완료, 이번 작업) Blood 0.0.30 + LLVM 23.1.7 Windows 빌드/테스트, 데이터 카탈로그 5종+로케일 파싱, 핵심 규칙(전투/경제/장비/레벨업) 12테스트, CPU 프레임버퍼→PNG, 네이티브 CLI.
- (완료, 별도 스파이크 main `c10b75b`) 선술집 맵/충돌/이동, 1120×448 소프트웨어 렌더, PNG 7개 디코드, WASM 브라우저 60fps+ 및 빌드/시작 지표.

### Phase 1 (권장 게이트, 1~2주) — 전면 포팅 `go/no-go` 기준
1. **한글 텍스트 렌더링 스파이크 (2~3일)**: `font.otf` 또는 한글 글리프 아틀라스로 제목/수치/전투 로그/대화를 Blood 네이티브+WASM에서 표시. 선술집+마을/전투 HUD 수준까지.
2. **오디오 스파이크 (1~2일)**: BGM 1곡+SFX 1개를 PCM 합성→네이티브 출력 및 WASM WebAudio 출력까지.
3. **데이터·에셋 패리티 (2~3일)**: YAML 4개 추가(NPC/레시피/바인딩) 파싱 및 220 PNG 로딩/캐시 메모리·로딩 시간 측정(현재 7개 61KB 기준 10ms).
4. **수직 슬라이스 (3~5일)**: 선술집+마을 1개를 Blood로 이동·상호작용·전투·상점·저장까지, Go 골든 테스트 대비 동일 입력→동일 출력(로그/수치) 검증.
5. **렌더 성능 재측정**: Y-sort/그림자/카메라 포함 전체 씬에서 tick p95 < 10ms(60Hz 기준), WASM gzip < 1.5MB(에셋 별도).

**게이트 통과 조건:** 한글 렌더링·오디오 재생·전체 데이터/에셋 로드·수직 슬라이스 규칙 패리티가 모두 동작하고, 60fps 성능과 빌드 재현성(`build.ps1`/CI)이 확인될 것.
**중단 조건:** 한글 렌더링 또는 오디오가 실용적 품질로 불가능하거나, 60fps를 못 지키거나, Blood pre-alpha 변경으로 2주 이상 일정이 흔들리면 — Go 유지 + (선택) 렌더/입력만 웹 기술로 분리, 또는 Blood 1.0까지 대기.

### Phase 2 이후 (게이트 통과 시에만)
- 2A: 데이터+규칙 완전 이식 및 Go와 병행 골든 테스트(2~4주).
- 2B: 렌더 파이프라인·UI·오디오·도구 순차 이전(8~16주+).
- 2C: Go 제거 및 릴리스 파이프라인 교체(1~2주).
- 전 기간 Blood 버전을 `toolchain`으로 고정하고 릴리스마다 `blood check/test/lint` + Go 테스트 병행.

---

## 7. 소규모 PoC 제안 (실행 완료분 포함)

- **최소 제안(1~3일, 이미 이번에 대부분 수행):** Blood 프로그램이 YAML 카탈로그를 파싱하고 전투 데미지/드롭/상점가를 계산하며 RGBA 픽셀 버퍼를 PNG와 창/웹에 출력. 종료 기준: `blood test` 통과, 네이티브 exe 실행, PNG 산출물 확인, Go 규칙과 수치 일치.
- **실행 결과:** `blood/`에서 위 최소 제안 달성(12 테스트 VM/native 통과, 네이티브 exe 787KB, 타운 맵 PNG 864×448 생성, 한/영 로그 출력). 재현:
  - `node blood/gen_embed.mjs` (임베드 문자열 재생성)
  - `blood check && blood test --engine vm`
  - `blood build -o consolord.exe && ./consolord.exe --out ../docs/blood-poc/town.png`
  - (LLVM 필요) `blood test --engine native`
- **확장 PoC(Phase 1 게이트, 1~2주):** 위 §6의 한글 폰트·오디오·전체 YAML/에셋·수직 슬라이스. 상세 스펙은 기존 `docs/BLOOD_PORT_SPECS/01~06`과 `docs/BLOOD_PHASE0_SPIKE.md`의 Phase 1 권고를 따른다.

---

## 8. 최종 권고 및 결정 체크리스트

### 8.1 "완전 포팅 가능한가?"에 대한 답

- **기술적 가능성: 조건부 YES.** Blood 0.0.30은 Windows 네이티브 exe와 WASM 빌드가 실제로 동작하고, YAML·PNG·전투/경제 규칙·CPU 픽셀 버퍼·60fps 소프트웨어 렌더까지 실측으로 확인됐다. 메모리 안전·GC 없음·구조적 동시성·FFI 등 언어 기능도 게임 로직 이식에 충분하다.
- **지금 전면 포팅: NO (권장하지 않음).** 이유: ① pre-alpha, 1.0 전 하위 호환 없음, 10일간 12 릴리스, Windows experimental ② 56k LOC 중 58%가 Ebiten 의존 절차적 렌더러이고 이를 대체할 게임 프레임워크/GPU 스프라이트/텍스트/오디오 재생 계층이 없음 ③ 한글 폰트·오디오 재생·전체 에셋/데이터 파이프라인 미검증 ④ 318개 Go 테스트·18개 도구·에셋 생태계를 통째로 재구축해야 함 ⑤ 디버거/에코시스템 성숙도 부족.
- **권장:** `golang-final`(Go 스냅샷)을 골든 레퍼런스로 고정하고, **Phase 1 수직 슬라이스 게이트(1~2주)를 먼저 통과**시킨 뒤 결과에 따라 A(전면 재작성) 또는 Blood 1.0까지 대기(D)를 결정. 단기적으로는 Blood를 "코어 로직 프로토타입/검증"에만 사용하고 출시 빌드는 Go 유지.

### 8.2 오너 결정 체크리스트

- [ ] 한글 UI/로그 렌더링을 Blood에서 네이티브·웹 모두 만족스러운 품질로 구현할 수 있는가? (미검증 → Phase 1 1순위)
- [ ] BGM 9곡+SFX 12곡을 Blood 네이티브/WASM에서 재생할 수 있는가? (미검증)
- [ ] 220 PNG+5MB 폰트+전체 YAML의 로딩 시간/메모리/배포 크기가 허용 범위인가? (부분 검증)
- [ ] 전체 씬(Y-sort/그림자/조명/카메라/UI)에서 60fps p95 예산을 지킬 수 있는가? (부분 검증: 정적 선술집 1씬)
- [ ] Blood pre-alpha API 변경으로 인한 재작업(릴리스마다 마이그레이션)을 감수할 수 있는가?
- [ ] Windows를 계속 주 타깃으로 할 것인가, 웹(WASM)을 주 타깃으로 할 것인가? (웹은 게임 루프 검증됨, Windows는 experimental)
- [ ] Go 골든 테스트 318개와 도구 18개를 Blood로 이식할지, Go에 남길지 정했는가?
- [ ] 전면 전환 시점: 지금 / Phase 1 게이트 통과 후 / Blood 1.0 이후 — 어느 쪽인가?
- [ ] 실패 시 롤백 기준(한글·오디오·성능 중 하나라도 게이트 실패 시 Go 유지)에 합의했는가?

---

## 9. 출처 (2027-01-02 조회)

**Blood 공식**
- https://blood-lang.org/llms.txt
- https://github.com/anomalyco/blood (README, LICENSE MIT, releases v0.0.19~v0.0.30)
- https://github.com/anomalyco/blood/blob/dev/docs/windows-bootstrap.md (Windows 실험적 지원, Clang 16+/lld-link/MSVC/Windows SDK, D3D12/DirectWrite)
- https://github.com/anomalyco/blood/blob/dev/docs/targets.md (지원 타깃·상태·wasm-ld)
- https://github.com/anomalyco/blood/blob/dev/docs/guide/README.md 및 `language.md`/`ownership.md`/`effects.md`/`concurrency.md`/`testing.md`/`ui.md`/`ffi.md`/`traps.md`/`packages.md`
- https://github.com/anomalyco/blood/blob/dev/skills/blood/SKILL.md
- https://github.com/anomalyco/blood/blob/dev/pkg/yaml/README.md
- https://github.com/anomalyco/blood/blob/dev/pkg/image/README.md
- https://github.com/anomalyco/blood/blob/dev/pkg/audio/README.md
- https://github.com/anomalyco/blood/blob/dev/pkg/ui/web/README.md
- GitHub REST API: `repos/anomalyco/blood`, `releases` (v0.0.30 `blood-0.0.30-windows-x86_64.zip` 117,221,685 B), `contents/pkg/...`

**저장소 내부 근거**
- `docs/BLOOD_PORT_SPECS/01~06` (main `18553aa`)
- `docs/BLOOD_PHASE0_SPIKE.md`, `blood-phase0/` (main `c10b75b`) — WASM/네이티브 지표·마찰·Phase 1 게이트
- `internal/data/*.yaml`, `internal/i18n/locales/*.yaml`, `internal/gfx/sound.go`, `internal/gfx/assets/`, `go.mod`
- 이번 PoC: `blood/`, `docs/blood-poc/`

> 검증 구분: **검증됨** = 이번 세션에서 직접 실행(툴체인 다운로드·VM/native 빌드·테스트·PNG 생성) 또는 공식 릴리스/문서에서 확인. **미검증** = 문서상 존재하나 이번에 직접 실행하지 않은 항목(한글 폰트 렌더, 오디오 재생, 전체 에셋/씬 성능, `pkg/ui` Windows 전면 스위트, 마우스/게임패드 입력, 디버거).
