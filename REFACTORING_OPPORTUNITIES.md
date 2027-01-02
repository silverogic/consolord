# 에셋 파이프라인 리팩토링 기회

## 1. **에셋 생성/처리 로직 통합**
**현재 상태:**
- `cmd/rescale-base-character/` - 수동 리사이징 유틸
- `internal/gfx/asset_generator.go` - 프로시저럴 생성 (미사용)
- `internal/gfx/base_sheet.go` - 명명 규칙
- 여러 파일에서 스케일링 로직 산재

**제안:**
```go
// internal/gfx/asset_pipeline.go (신규)
type AssetProcessor interface {
  GenerateSilhouette(...) (*image.Image, error)
  RescaleByProportion(...) (*image.Image, error)
  ApplyMask(...) (*image.Image, error)
}

type PaletteConfig struct {
  HeadSize        int
  TorsoScale      float64 // 1.0 = 유지
  LowerBodyScale  float64 // 0.70 = 30% 축소
  SplitPoint      float64 // 골반 위치 (% of height)
}
```

**효과:**
- 부위별 비율 조정 일관화
- 프로시저럴 + 리사이징 방식 통합
- 테스트 가능한 구조

---

## 2. **모션 프레임 명명 규칙 표준화**
**현재 상태:**
```
base_walk1.png, base_walk_east_1.png  // 혼종
base_run_south_1.png
base_attack_west_2.png
```

**제안:**
```
base/motion/{TYPE}/{DIR}/{FRAME}.png
  type:  walk, run, sit, bow, pull, lie, idle, attack
  dir:   south, east, north, west (방향 없으면 default)
  frame: 1-8 (또는 명확한 번호)

→ base/motion/walk/south/1.png
  base/motion/run/all/1.png (방향통합)
  base/motion/attack/east/2.png
```

**현재 BaseSheetName() 간소화:**
```go
func BaseSheetName(pose MotionPose) string {
  // 현재: 140줄의 복잡한 switch
  // 제안: 단일 포맷 함수로 변환
  return fmt.Sprintf("base/motion/%s/%s/%d.png", 
    pose.Frame, dirToString(pose.Facing), pose.FrameIndex)
}
```

**효과:**
- 파일 검색 간단화
- 일관된 로딩 로직
- 새 모션 추가 편리

---

## 3. **스케일링 설정의 중앙화**
**현재 상태:**
```go
// cmd/rescale-base-character/main.go
splitPoint := int(float64(srcH) * 0.60)  // 하드코딩
newLowerHeight := int(math.Round(float64(lowerHeight) * 0.70))
```

**제안:**
```go
// internal/gfx/proportions.go (신규)
type CharacterProportions struct {
  Name        string
  HeadPixels  int    // 59
  BodyRatio   float64 // 3.4등신
  SplitY      float64 // 골반 위치 (% of height)
  LowerScale  float64 // 하체 축소
  UpperScale  float64 // 상체 유지/확대
}

var StandardProportions = map[string]CharacterProportions{
  "base_3.4": {
    Name: "기본 캐릭터 3.4등신",
    HeadPixels: 59,
    BodyRatio: 3.4,
    SplitY: 0.60,
    LowerScale: 0.70,
    UpperScale: 1.0,
  },
  "knight_3.4": {...},
  "merchant_3.4": {...},
}
```

**효과:**
- 비율 변경 시 단일 파일만 수정
- 버전 관리 용이 (3.4 vs 3.5등신 비교)
- 자동 검증 가능

---

## 4. **에셋 로딩 파이프라인 단순화**
**현재 상태:**
```go
// internal/gfx/assets.go (200줄)
// 수동으로 모든 PNG를 if문으로 로드
for _, id := range []string{"knight", "merchant", ...} {
  if im := loadOptionalPNG(...); im != nil {
    a.BaseSheet[id] = im
  }
}
```

**제안:**
```go
// 자동 디렉토리 스캔 기반
func loadAssetsFromFS(fs embed.FS) (*Assets, error) {
  a := &Assets{}
  
  // 1. sprites/classes/base_*.png 자동 스캔
  walkDir(fs, "assets/sprites/classes", func(path string) {
    if strings.HasPrefix(path, "base_") {
      a.BaseSheet[trimExt(path)] = loadPNG(fs, path)
    }
  })
  
  // 2. sprites/motion/{type}/{dir}/*.png 자동 로드
  loadMotionFrames(fs, a)
  
  return a, nil
}
```

**효과:**
- assets.go에서 200줄 제거
- 새 모션 추가 시 코드 변경 불필요
- 에셋 구조와 코드 동기화

---

## 5. **테스트 기반 에셋 검증**
**현재 상태:**
- 수동 확인만 가능
- 비율 계산 검증 불가

**제안:**
```go
// internal/gfx/asset_generator_test.go 확장
func TestProportions(t *testing.T) {
  cfg := StandardProportions["base_3.4"]
  
  // 원본 이미지 로드
  src := loadTestImage("base_4.5.png")
  
  // 리사이징
  dst := adjustBodyProportion(src, cfg)
  
  // 검증
  headHeight := measureHead(dst)  // 59px 확인
  bodyHeight := measureBody(dst)
  ratio := bodyHeight / float64(headHeight)
  
  if ratio < 3.3 || ratio > 3.5 {
    t.Errorf("Proportion mismatch: %.1f (want 3.4)", ratio)
  }
}

func TestPalletteConsistency(t *testing.T) {
  // 모든 PNG 파일의 색상 팔레트 일관성 확인
  for _, path := range findAllMotionPNGs() {
    img := loadImage(path)
    colors := extractPalette(img)
    validatePalette(t, colors)
  }
}
```

**효과:**
- CI/CD에서 자동 검증
- 비율 변경 시 회귀 테스트
- 팬티 복잡도 측정 가능

---

## 6. **리소스 임베드 최적화**
**현재 상태:**
```go
//go:embed assets/font.otf assets/icon.png assets/tiles/*.png assets/sprites/*/*.png
var assetsFS embed.FS
```

**제안:**
```go
// cmd/bundle-assets/main.go (신규)
// PNG 파일들을 Go 바이너리로 프리컴파일
// - 로딩 시간 단축
// - 파일 변조 방지
// - 버전 일관성

func BundleAssets(srcDir string) error {
  // 1. PNG 스캔
  // 2. 메타데이터 추출 (크기, 팔레트, 체크섬)
  // 3. Go 파일 생성
  // 4. 테스트 (크기 확인, 팔레트 검증)
  return nil
}
```

**효과:**
- 런타임 에셋 로딩 거의 0으로
- 에셋 변조 감지
- 배포 일관성

---

## 7. **프로시저럴 vs 핸드메이드 선택 명확화**
**현재 상태:**
```go
// asset_generator.go는 완성됐지만 미사용
// motion.go의 atelier는 프로시저럴 (미사용, 레거시)
// PNG 시트는 핸드메이드 (현재 활용)
```

**제안:**
```go
// internal/gfx/render_strategy.go (신규)
type CharacterRender interface {
  Render(pose MotionPose) (*ebiten.Image, error)
}

type ProcedualRender struct { /* atelier 로직 */ }
type PNGSheetRender struct { /* 현재 방식 */ }

// 선택: 특성 또는 설정 기반
func NewCharacterRenderer(classID string) (CharacterRender, error) {
  if classID == "base" {
    return &PNGSheetRender{sheets: loadBaseSheets()}, nil
  }
  if isProceduralClass(classID) {
    return &ProceduralRender{atelier: newAtelier()}, nil
  }
  return nil, fmt.Errorf("unknown class: %s", classID)
}
```

**효과:**
- 두 경로의 명확한 구분
- 필요시 프로시저럴 재활성화 가능
- 성능/품질 트레이드오프 명시

---

## 우선순위

1. **High** - 에셋 로딩 자동화 (3 & 4) → assets.go 단순화, 새 모션 추가 편리
2. **High** - 비율 설정 중앙화 (3) → 3.5/3.6 등신 추가 변경 쉬워짐
3. **Medium** - 명명 규칙 표준화 (2) → 파일 검색/관리 편리
4. **Medium** - 테스트 기반 검증 (5) → 버그 방지
5. **Low** - 프로시저럴/핸드메이드 분리 (7) → 장기 유지보수
6. **Low** - 리소스 번들링 (6) → 최적화 (현재는 불필요)

---

## 예상 효과

| 항목 | 현재 | 리팩토링 후 |
|------|------|----------|
| 에셋 파일 추가 시 코드 수정 | 3개 파일 | 자동 또는 설정만 |
| 비율 변경 시 수정 범위 | ~10개 파일 | 1개 파일 |
| 테스트 커버리지 | 0% (수동) | 80%+ (자동) |
| assets.go 라인 수 | 200+ | 80-100 |
| 새 모션 추가 시간 | 30분 (파일+코드) | 5분 (파일만) |

