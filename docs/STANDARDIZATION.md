# 캐릭터/에셋 표준화 기록 (레거시 정리는 2027-01 커밋에서 완료)

> 참고: 구 sset_generator.go, ase_sheet.go, ssets/sprites/classes/*.png(108장), paperdoll/{body,face,outfit,back} PNG 및 헤어 PNG 레이어는 제거되었습니다. 현재 캐릭터 파이프라인은 CharacterSpec + AvatarSpec + RenderAvatarCPU(body_pose·hair/beard·GearRecipe) 와 모자/무기 PNG 레이어만 사용합니다.

# 캐릭터 렌더링 표준화 진행 (완료)

## 목표
- **단일 스펙 소스 (Single Source of Truth)**: 모든 렌더러, 테스트, 에셋 생성기가 `CharacterSpec` (`128×160` 단일 규격)만 참조
- **레거시 코드 단계적 제거**: `atelier` 프로시저럴 렌더러 및 데드 에셋/필드 제거
- **엔진/CLI 자동화 파이프라인**: 일회성 수동 변환 없이 `go run` 명령 한 번으로 128×160 에셋 정규화·생성·검증

## Step 1: CharacterSpec 128×160 단일 규격 확정 ✅

`internal/gfx/character_spec.go` 및 `internal/gfx/wearable.go`:
- `BaseCharacterSpec()` — 128×160 단일 표준, 3.4등신 비율 (`Head: 32, Torso: 42, Legs: 54`)
- `CompactCharacterSpec()` / `TallCharacterSpec()` / `GetSpecForClass(classID)`
- `CanonicalSockets = BaseCharacterSpec().Sockets`:
  `TopY=22, BrowLineY=32, NeckY=61, HipY=109, HandX=85, HandY=98`

## Step 2: 단일 렌더 경로 및 128×160 전면 통일 ✅

- `internal/gfx/paperdoll.go`: `atelier` 분기 제거, `ComposePose`가 `GetSpecForClass`의 `CanvasWidth`/`CanvasHeight`/`Sockets` 참조
- `internal/gfx/base_model.go` & `internal/gfx/body_pose.go`: `BaseCharacterSpec()` 기반으로 네이티브 128×160 출력 (`scale=2`)
- `internal/gfx/assets/sprites/classes/base*.png` (88개): 128×160 규격 정규화 완료
- 리스케일링 우회 로직 제거: `base_sheet.go`, `ui_theme.go`, `inventory_ui.go`, `app.go`

### Step 3: 레거시 `atelier` 코드 및 구형 CLI/데드 참조 제거 ✅

- 삭제 (코드): `internal/gfx/atelier.go`, `internal/gfx/features.go`, `internal/gfx/rig_v2.go`, `internal/gfx/atelier_test.go`
- 삭제 (구형 CLI): `cmd/rescale-base-character/` (128×160 정규화 파이프라인으로 대체), `cmd/genbasebody/` (구형 96×72 2.5등신 생성기, 128×160 표준과 충돌)
- `internal/gfx/assets.go`: 미사용 `ClassSit`, `ClassBow`, `ClassPull`, `ClassProne`, `ClassLying` 필드 제거
- `body_pose.go`에 필요한 최소 픽셀 캔버스 헬퍼(`portrait`, `shade`, `palette`, `rgb`, `colors`, `absPixel`)만 유지

## Step 4: 엔진/CLI 파이프라인 연결 및 QA 테스트 통합 ✅

- `internal/gfx/asset_generator.go`: `CharacterSpec` 연결 + `NormalizeHumanSprite(src, spec)` 추가
- `cmd/generate-assets`: `-normalize-dir` / `-prefix` 플래그로 128×160 자동 정규화 지원
- `cmd/verify-assets`: `CharacterSpec` 및 128×160 규격 자동 검증
- `internal/gfx/qa_test.go`, `walk_check_test.go`, `redesign_test.go`: `BaseCharacterSpec()` 기반 단일 규격 검증 통합 (`TestCharacterSpecUnified128x160` 추가)

## 표준 엔진/CLI 자동화 명령

```powershell
# 1. 휴먼 PNG 에셋을 CharacterSpec(128x160) 규격으로 자동 정규화
go run ./cmd/generate-assets -normalize-dir internal/gfx/assets/sprites/classes -prefix base

# 2. 프로시저럴 테스트 에셋 생성 (CharacterSpec 128x160 기반)
go run ./cmd/generate-assets -output ./test-assets

# 3. CharacterSpec 및 생성기/정규화 CLI 검증
go run ./cmd/verify-assets

# 4. 전체 QA 테스트 및 빌드 검증
go test -count=1 ./...
go build ./...
go build -o Consolord-Base-03-Playable.exe ./cmd/consolord
```
