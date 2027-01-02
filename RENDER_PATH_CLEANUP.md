# 렌더 경로 정리 체크리스트

## 현재 상황 진단

### 동작 중인 렌더 경로
- ✅ `motion.go` PNG 시트 재생 (현재 사용 중)
- ✅ `styling.go` 선택 화면 프리뷰 (walk 모션 재생)
- ✅ `app.go` base 클래스 자동 감지

### 미사용/레거시 렌더 경로 (제거 대상)
- ❌ `atelier.go` 프로시저럴 페인터 (구 방식, 코드만 존재)
  - `legs()`, `torso()`, `arms()` 프로시저럴 드로우
  - 단색 막대, 명암 없음 → 품질 낮음
  - 실제 게임에서 사용되지 않음 (motion.go의 PNG 우선)
  
- ❌ `internal/gfx/assets/sprites/atelier/base0-11.png` (데드 에셋)
  - 레거시 프로시저럴 테스트용 이미지
  - 로드되지만 렌더에 미사용
  
- ❌ `internal/gfx/assets/sprites/atelier/face0-11.png` (데드 에셋)
  - 레거시 얼굴 에셋
  
- ❌ `internal/gfx/assets/sprites/paperdoll/body/base_stride0-7.png` (데드 에셋)
  - 구 파이프라인 걷기 프레임
  
- ❌ `asset_generator.go` 프로시저럴 생성기 (완성되었지만 미사용)
  - 원래 목표: 모든 변형 자동 생성
  - 실제: PNG 수동 드로우로 대체
  - 향후 참조용으로 남겨둔 상태

---

## 제거 계획

### Phase 1: 레거시 에셋 제거
```
rm -r internal/gfx/assets/sprites/atelier/base*.png
rm -r internal/gfx/assets/sprites/atelier/face*.png
rm -r internal/gfx/assets/sprites/paperdoll/body/base_stride*.png
```

### Phase 2: atelier.go 코드 제거/정리
```go
// atelier.go 에서 다음 함수 제거:
- compose()
- GenerateBodySilhouette()
- allFrames()
- legs(), arms(), face(), clothes() 기타 프로시저럴 함수

// 유지할 것:
- 타입 정의 (BodySilhouetteConfig, ShadingPalette 등)
  → asset_generator.go에 이미 존재, 중복 제거
```

### Phase 3: asset_generator.go 상태 명확화
```go
// 현재 상태: 완성되었으나 미사용 (PNG 수동 드로우로 대체)
// 제안:
// 1. 옵션 1: 완전 제거 (현재 필요 없음)
// 2. 옵션 2: cmd/generate-assets 에만 보존 (실험용)
// 3. 옵션 3: 유지 + 주석으로 "향후 변형 생성용" 표기

// Copilot 추천: 옵션 2 또는 3
// - 완전히 제거하기보다는 참고용 코드로 보존
// - 향후 3.5등신, 다른 체형 자동 생성할 때 재활성화 가능
```

### Phase 4: 레거시 로드 코드 제거
```go
// internal/gfx/assets.go 에서:
// 불필요한 ClassAttack, ClassSit, ClassBow, ClassPull, 
// ClassProne, ClassLying 로드 최소화
// (base 클래스만 남김, 타 클래스는 기존 방식 유지)
```

### Phase 5: QA 테스트 정리
```go
// internal/gfx/qa_test.go, atelier_test.go 에서:
// - atelier 프로시저럴 테스트 제거
// - base 캐릭터 PNG 비율/팔레트 검증만 유지
```

---

## 최종 구조 (정리 후)

```
motion.go (애니메이션 상태 머신)
  ↓
base_sheet.go (PNG 파일 명명 규칙)
  ↓
assets.go (PNG 로드, BaseSheet[id] 맵)
  ↓
app.go / styling.go (렌더 호출)
  ↓
ebiten 화면 출력

단일 경로: PNG 시트 재생만 남음
```

---

## 삭제 대상 파일/코드 요약

| 항목 | 파일 | 줄 수 | 삭제 이유 |
|------|------|------|---------|
| atelier 프로시저럴 | atelier.go | ~400 | 미사용, PNG로 대체 |
| 레거시 atelier 에셋 | assets/sprites/atelier/ | 12 PNG | 로드만 하고 미사용 |
| 레거시 paperdoll | assets/sprites/paperdoll/body/ | 8 PNG | 구 파이프라인 |
| asset_generator | asset_generator.go | ~400 | (검토: 제거 또는 비활성화) |
| 레거시 로드 코드 | assets.go | ~50 | 불필요한 ClassX 로드 |
| 레거시 테스트 | *_test.go | ~100 | atelier 테스트만 제거 |

---

## 절차

1. **현재 코드 테스트** → 선택 화면 + 게임 실행 확인
2. **Phase 1-2 실행** → 에셋 + 코드 제거
3. **빌드 및 검증** → 선택 화면 정상 동작 확인
4. **Phase 3-5 실행** → 코드 최적화
5. **최종 테스트** → 모든 모션 재생 확인
6. **커밋** → "refactor: 단일 렌더 경로로 정리"

