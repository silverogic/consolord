# Blood Phase 0 스파이크 — 선술집 타일맵 · 이동 · 실내 렌더

Consolord Blood 포팅의 Phase 0 위험 검증용 독립 Blood 프로젝트입니다. 기존 Go 코드는 건드리지 않으며, 이 디렉터리만으로 Blood 0.0.30 → `wasm32-unknown-unknown` (브라우저) 및 Windows 네이티브 빌드가 가능합니다.

- 전체 조사/측정/권고: [`../docs/BLOOD_PHASE0_SPIKE.md`](../docs/BLOOD_PHASE0_SPIKE.md)
- 프루프 산출물: `../proof/blood-phase0/` (gitignored)

## 무엇을 증명하나

1. **타일맵 임베드/파싱**: `internal/game/tilemap.go`의 `tavernInteriorRows` 14행 × 35열을 소스에 그대로 임베드하고 `parse_tavern()`으로 row-major `Vec<u8>` 그리드를 만듭니다. `@`는 `.`로 바꾸고 스폰 `(13, 11)`으로 기록합니다.
2. **그리드 이동 + 충돌**: WASD/방향키 비트마스크(1=위, 2=아래, 4=왼쪽, 8=오른쪽), 110ms 스텝 쿨다운, Go `isSolidTile` + `isSolidTileInZone(ZoneTavern)` 규칙(`# | - space K O F t h` 등)으로 막힙니다. 이동 중에는 걷기 bob 애니메이션이 있습니다.
3. **실내 렌더**: 1120×448 RGBA 소프트웨어 프레임버퍼(32px 타일)에 바닥/벽/카운터/테이블/의자/통/벽난로/침대/화분/출구/플레이어를 그립니다. 실제 저장소 PNG 7개(`tavern_floor`, `wall`, `tavern_counter_h`, `tavern_table`, `tavern_bed`, `beer_keg`, `tavern_hearth`)를 Blood `image.decode_into`로 WASM 안에서 디코드해 알파 블렌딩으로 blit합니다.
4. **브라우저 실행**: `web/host.js`가 PNG 바이트를 WASM 메모리로 복사하고, 키 입력·`dt`를 넘기며, Blood가 그린 RGBA 프레임버퍼를 Canvas 2D에 `putImageData`로 출력합니다. 600프레임 실측 벤치마크와 PNG 디코드 시간을 화면에 표시합니다.

## 요구 도구 (이 환경에서 실제 사용한 버전)

| 도구 | 버전/경로 |
|---|---|
| Blood | `0.0.30 (#29ac5249, store vintage #0a10e4f8)` — `%LOCALAPPDATA%\Programs\Blood\bin\blood.exe` |
| LLVM | `23.1.7` (`clang.exe`, `lld-link.exe`, `wasm-ld.exe`) — `%LOCALAPPDATA%\Programs\LLVM-23.1.7\LLVM\bin` |
| MSVC / SDK | Visual Studio 2022 Community MSVC 14.44.35207 + Windows SDK 10.0.26100 (기 설치됨) |
| Node.js | v22.18.0 (데모 정적 서버용, 의존성 없음) |
| 브라우저 | Chrome (headless 120Hz rAF로 측정) |

이 환경에서는 시스템 PATH를 수정하지 않고 세션에서만 PATH를 앞에 붙였습니다.

```powershell
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
```

도구 설치 재현(관리자 권한 불필요, 사용자 로컬):

```powershell
# 1) Blood 0.0.30 ZIP + SHA256SUMS 다운로드 후 공식 install.ps1로 설치 (-NoPathUpdate: PATH 미변경)
powershell -NoProfile -ExecutionPolicy Bypass -File install.ps1 `
  -ArchivePath blood-0.0.30-windows-x86_64.zip -ChecksumsPath SHA256SUMS.txt `
  -InstallRoot "$env:LOCALAPPDATA\Programs\Blood" -NoPathUpdate -SkipDoctor
# 2) LLVM 23.1.7 MSI를 관리자 설치 없이 사용자 로컬로 추출
msiexec /a LLVM-23.1.7-win64.msi /qn TARGETDIR="$env:LOCALAPPDATA\Programs\LLVM-23.1.7"
```

## 빌드 · 테스트

```powershell
cd blood-phase0
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path

blood check
blood test                       # 6개 테스트 (타일맵 파싱/충돌/이동/키 매핑/렌더/틱)
blood lint

# 1) 브라우저용 WASM (freestanding, import 0개)
blood build blood_phase0.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_phase0.wasm

# 2) Windows 네이티브 하네스 (파싱+이동+프레임 렌더, 콘솔 출력은 --dev 빌드에서만)
blood build blood_phase0.main -o dist\blood_phase0.exe

# 또는 체크+빌드+프루프 사이트 조립 한 번에
powershell -NoProfile -ExecutionPolicy Bypass -File build.ps1
```

## 데모 실행

```powershell
# 소스 트리에서 (web/index.html + dist/blood_phase0.wasm + assets/*.png 매핑)
node serve.mjs --port 8765

# 또는 프루프의 자체 완결 사이트(wasm/assets가 함께 복사됨)에서
node serve.mjs --port 8765 --root ..\proof\blood-phase0\web
```

브라우저에서 `http://127.0.0.1:8765/` 를 엽니다. (WASM fetch 때문에 `file://`가 아니라 HTTP 서버 필요)

- `W/A/S/D` 또는 방향키: 1칸씩 이동(고체 타일 충돌)
- `R`: 시작 위치 `(13, 11)`로 리셋
- 상단 오버레이: 실시간 FPS · Blood tick ms · 플레이어 좌표/방향/걸음 수
- 하단: 600프레임 벤치마크 표, PNG 디코드/시작 시간 표, `600프레임 벤치 다시 측정` 버튼

## 디렉터리

```
blood-phase0/
  package.blood        Package { name: blood_phase0, entry: blood_phase0.root, deps: [image] }
  package.lock         image 패키지 v0.0.30 태그 커밋 c28f09053cb2 고정
  main.blood           타일맵/충돌/이동/소프트웨어 렌더러/PNG 로드/WASM export/native main
  main_tests.blood     6개 단위 테스트
  assets/*.png         internal/gfx/assets 에서 복사한 실제 PNG 7개
  web/index.html       데모 UI + 600프레임 벤치마크 표
  web/host.js          WASM 로더, 키 입력, Canvas blit, 성능 계측
  serve.mjs            의존성 없는 정적 서버
  build.ps1            체크/빌드/프루프 조립
  dist/                (gitignored) 빌드 산출물
```

## WASM ABI 메모

`[u8]` 파라미터는 wasm C ABI에서 `(ptr: u32, len: u32)` 두 인자로 전달됩니다. `u64`는 JS BigInt입니다.

| export | JS 호출 | 반환 |
|---|---|---|
| `bp0_new` | `bp0_new()` | `u64` state 핸들 (std.hot box) |
| `bp0_load_sprite` | `bp0_load_sprite(handle, ptr, len)` | `(w << 16) \| h`, 실패 시 0 |
| `bp0_tick` | `bp0_tick(handle, fbPtr, fbLen, keys, dtMs)` | `(px << 16) \| (py << 8) \| facing` |
| `bp0_reset` | `bp0_reset(handle)` | 1 |
| `bp0_steps` | `bp0_steps(handle)` | `u64` 걸음 수 |
| `blood_alloc` / `blood_free` | 컴파일러가 내보내는 freestanding 할당자 | `ptr` |
| `bp0_root` | `cdylib` keep-alive anchor (모든 export를 닿게 함) | `0x42503030` |

- 입력 비트: `1`=위(W/↑), `2`=아래(S/↓), `4`=왼쪽(A/←), `8`=오른쪽(D/→)
- 프레임버퍼: `1120 × 448 × 4` = `2,007,040` 바이트 RGBA8, `blood_alloc`으로 JS가 할당하고 매 틱 `bp0_tick`에 슬라이스로 전달
- facing: `0`=위, `1`=아래, `2`=왼쪽, `3`=오른쪽, `4`=유휴
- WASM import는 0개입니다(호스트 함수 없음).

## 에셋 출처

`assets/*.png`는 이 저장소의 `internal/gfx/assets/`에서 그대로 복사했습니다: `tiles/tavern_floor.png`, `tiles/wall.png`, `sprites/props/tavern_counter_h.png`, `sprites/props/tavern_table.png`, `sprites/props/tavern_bed.png`, `sprites/props/beer_keg.png`, `sprites/props/tavern_hearth.png`.
