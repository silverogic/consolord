package gfx

import (
	"image"
)

// RigV2 defines 2.5등신 신규 리그 (2.5-head proportion)
// 고해상도 2D pixel art 기반
// 기존 2.7등신 리그와는 별도로, 파츠 전면 재제작과 함께 사용
type RigV2 struct {
	// 체형별 기본 비율
	bodyType string

	// 주요 관절 위치 (64x80 캔버스 기준)
	head      image.Point // 머리 중심
	neck      int         // 목 Y좌표
	shoulders image.Point // 어깨 중심
	waist     int         // 허리 Y좌표
	hip       int         // 골반 Y좌표

	// 팔 관절 (체형×방향별)
	shoulder image.Point // 어깨(상완 근점)
	elbow    image.Point // 팔꿈치
	wrist    image.Point // 손목

	// 다리 관절 (체형×방향별)
	hipPos   image.Point // 골반
	knee     image.Point // 무릎
	ankle    image.Point // 발목
}

// RigAnchors는 체형×방향×포즈별 관절 좌표를 저장
// 포즈는 "idle", "stride0"~"stride7", "attack" 등
type RigAnchors map[string]map[string]map[string]image.Point

// NewRigV2Anchors는 2.5등신 신규 리그 앵커 테이블을 생성합니다.
// 목표: 고해상도 2D pixel (128×160 → 240px 전투, 400px 생성)
// 귀여움과 진지함의 밸런스: 2.5등신 기준
func NewRigV2Anchors() RigAnchors {
	anchors := make(RigAnchors)

	// 체형: balanced, compact, broad, tall
	bodyTypes := []string{"balanced", "compact", "broad", "tall"}

	for _, bt := range bodyTypes {
		anchors[bt] = make(map[string]map[string]image.Point)

		// 방향: F (정면), S (측면), B (후면)
		for _, dir := range []string{"F", "S", "B"} {
			anchors[bt][dir] = make(map[string]image.Point)

			// 포즈: idle, stride0~7, attack
			poses := []string{"idle"}
			for i := 0; i < 8; i++ {
				poses = append(poses, "stride"+string(rune('0'+i)))
			}
			poses = append(poses, "attack")

			for _, pose := range poses {
				// 체형×방향×포즈별 관절 좌표 테이블
				// 기초: 기존 builds 테이블 + 새 리그 비율
				anchors[bt][dir][pose] = rigAnchorForPose(bt, dir, pose)
			}
		}
	}

	return anchors
}

// BuildV2 defines 2.5등신 (신규) 체형별 기본 파라미터
// 고해상도 2D pixel 기반
// 기존 builds (2.7등신)에서 업데이트:
// - 머리 비율 조정 (2.5등신 기준)
// - 허리 위치 조정
// - 어깨 폭 조정
type BuildV2 struct {
	// 주요 Y좌표 (64x80 캔버스)
	head   int // 머리 top Y
	neck   int // 목 Y
	bust   int // 흉부 Y (어깨 기준)
	waist  int // 허리 Y
	hip    int // 골반 Y
	legTop int // 다리 시작 Y

	// X좌표 (중심 32 기준 +/-)
	shoulderW int // 어깨 폭
	neckW     int // 목 폭
	wristX    int // 손목 X offset
	hipW      int // 골반 폭
	kneeW     int // 무릎 폭

	// 동작 파라미터
	stance int // 보행 때 좌우 이동 폭
}

// buildsV2 is 2.5등신 신규 체형 테이블
// 귀여움과 진지함 균형: 2.5등신 (고해상도 최적화)
var buildsV2 = map[string]BuildV2{
	"balanced": {
		head:   16,  // 80/5 = 16px (2.5등신)
		neck:   38,  // 2.5등신 목 위치
		bust:   40,  // 흉부
		waist:  57,  // 허리
		hip:    62,  // 골반
		legTop: 63,  // 다리 시작

		shoulderW: 34,
		neckW:     6,
		wristX:    8,
		hipW:      16,
		kneeW:     14,
		stance:    7,
	},
	"compact": {
		head:   16,
		neck:   42,
		bust:   44,
		waist:  59,
		hip:    64,
		legTop: 65,

		shoulderW: 32,
		neckW:     5,
		wristX:    7,
		hipW:      14,
		kneeW:     12,
		stance:    6,
	},
	"broad": {
		head:   17,
		neck:   37,
		bust:   39,
		waist:  57,
		hip:    62,
		legTop: 63,

		shoulderW: 40,
		neckW:     7,
		wristX:    9,
		hipW:      18,
		kneeW:     16,
		stance:    8,
	},
	"tall": {
		head:   16,
		neck:   35,
		bust:   37,
		waist:  55,
		hip:    60,
		legTop: 61,

		shoulderW: 30,
		neckW:     5,
		wristX:    7,
		hipW:      14,
		kneeW:     12,
		stance:    5,
	},
}

// rigAnchorForPose는 단일 포즈의 관절 좌표를 계산합니다.
// 2.5등신 리그: 고해상도 2D pixel 기반
func rigAnchorForPose(bodyType, dir, pose string) image.Point {
	b, ok := buildsV2[bodyType]
	if !ok {
		b = buildsV2["balanced"]
	}

	// 기본 좌표: 방향에 따른 좌표 조정
	// 정면(F), 측면(S), 후면(B)
	// 포즈에 따른 Y 좌표 변화 (보행, 공격 등)

	// 임시 구현: 목 Y좌표 기준
	// 추후 방향과 포즈별로 세부 조정 필요
	return image.Pt(32, b.neck)
}

// ApplyRigV2 applies the new 2.5-head proportion rig to character rendering.
// This replaces the procedural arm/leg drawing in the atelier.
// TODO: 구현
func (a *atelier) applyRigV2(k lookKey) bool {
	// 토글: 새 리그 사용 여부
	// 임시로 false → 기존 코드 사용
	// 파츠 전면 재제작 완료 후 true로 변경
	return false
}

// MigrationStrategy defines how to handle v1→v2 rig transition
// 기존 저장 데이터와의 호환성 유지 필요
type MigrationStrategy struct {
	// UseV2 if true, use new 2.5-head rig; else use legacy 2.7-head
	UseV2 bool

	// V1BuildToV2Build maps old build names to new ones (if needed)
	V1BuildToV2Build map[string]string
}

// DefaultMigration keeps v1 until explicitly migrated
func DefaultMigration() MigrationStrategy {
	return MigrationStrategy{
		UseV2: false,
		V1BuildToV2Build: map[string]string{
			"balanced": "balanced",
			"compact":  "compact",
			"broad":    "broad",
			"tall":     "tall",
		},
	}
}


