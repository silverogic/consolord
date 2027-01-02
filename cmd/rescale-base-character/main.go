package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
)

func main() {
	// 부위별 리사이징으로 3.4등신 정확한 비율 조정
	// - 상체(머리~골반): 유지 또는 확대
	// - 하체(골반~발): 축소 (현재 너무 길다)
	// 최종 비율: 3.4등신 (현재 4.5등신에서 수정)

	const (
		sourceDir = "internal/gfx/assets/sprites/classes"
	)

	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		fmt.Printf("Error reading directory: %v\n", err)
		os.Exit(1)
	}

	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "base_") || !strings.HasSuffix(name, ".png") {
			continue
		}

		srcPath := filepath.Join(sourceDir, name)
		fmt.Printf("Processing %s...\n", name)

		if err := adjustBodyProportion(srcPath); err != nil {
			fmt.Printf("  ERROR: %v\n", err)
			continue
		}
		fmt.Printf("  Done ✓\n")
		count++
	}

	// base.png도 처리
	if err := adjustBodyProportion(filepath.Join(sourceDir, "base.png")); err != nil {
		fmt.Printf("base.png: ERROR: %v\n", err)
	} else {
		fmt.Printf("base.png: Done ✓\n")
		count++
	}

	fmt.Printf("\nAdjusted %d PNG files\n", count)
	fmt.Printf("Method: 부위별 비율 조정 (상체 유지, 하체 30%% 축소)\n")
	fmt.Printf("Expected result: 3.4등신 비율\n")
}


// adjustBodyProportion 상체는 유지하고 하체는 축소하여 부위별 비율 조정
func adjustBodyProportion(filepath string) error {
	// 1. 원본 이미지 로드
	srcFile, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer srcFile.Close()

	srcImg, err := png.Decode(srcFile)
	if err != nil {
		return fmt.Errorf("decode: %w", err)
	}

	srcBounds := srcImg.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	// 2. 상체/하체 분리점 계산
	// 일반적으로 골반은 전체 높이의 약 55~60% 위치
	// 여기서는 60% 위치를 기준으로 함
	splitPoint := int(float64(srcH) * 0.60)

	// 3. 상체 (0 ~ splitPoint): 그대로 유지
	upperPart := image.NewRGBA(image.Rect(0, 0, srcW, splitPoint))
	draw.Draw(upperPart, upperPart.Bounds(), srcImg, image.Point{0, 0}, draw.Src)

	// 4. 하체 (splitPoint ~ srcH): 수직 축소 (30% 축소 = 0.70x)
	lowerHeight := srcH - splitPoint
	newLowerHeight := int(math.Round(float64(lowerHeight) * 0.70))

	lowerPart := image.NewRGBA(image.Rect(0, 0, srcW, newLowerHeight))
	lowerSrcBounds := image.Rect(0, splitPoint, srcW, srcH)
	xdraw.NearestNeighbor.Scale(lowerPart, lowerPart.Bounds(), srcImg, lowerSrcBounds, draw.Over, nil)

	// 5. 상체 + 하체 합치기
	newH := splitPoint + newLowerHeight
	finalImg := image.NewRGBA(image.Rect(0, 0, srcW, newH))

	// 상체 복사
	draw.Draw(finalImg, image.Rect(0, 0, srcW, splitPoint), upperPart, image.Point{0, 0}, draw.Src)

	// 하체 복사 (상체 아래에 붙이기)
	draw.Draw(finalImg, image.Rect(0, splitPoint, srcW, newH), lowerPart, image.Point{0, 0}, draw.Src)

	// 6. 하체와 상체 경계 부분 부드럽게 처리 (선택)
	// 팬티 부분이 복잡하면 경계 부분의 투명도 조정
	smoothBoundary(finalImg, splitPoint, 2)

	// 7. 저장
	outFile, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	defer outFile.Close()

	if err := png.Encode(outFile, finalImg); err != nil {
		return fmt.Errorf("encode: %w", err)
	}

	return nil
}

// smoothBoundary 상체와 하체 경계 부분의 픽셀을 부드럽게 처리
func smoothBoundary(img *image.RGBA, splitY int, range_ int) {
	bounds := img.Bounds()
	for y := splitY - range_; y <= splitY+range_; y++ {
		if y < bounds.Min.Y || y >= bounds.Max.Y {
			continue
		}
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// 경계 부분은 유지 (손그림이라 자르지 않는 것이 나음)
			// 필요하면 alpha 채널 조정
			c := img.At(x, y)
			r, g, b, a := c.RGBA()

			// 투명 픽셀은 그대로 두기
			if a == 0 {
				continue
			}

			// 경계 근처 픽셀 약간 강화
			if y == splitY || y == splitY+1 {
				r = (r * 255) / 256
				g = (g * 255) / 256
				b = (b * 255) / 256
				a = (a * 255) / 256
			}

			img.SetRGBA(x, y, color.RGBA{
				R: uint8(r >> 8),
				G: uint8(g >> 8),
				B: uint8(b >> 8),
				A: uint8(a >> 8),
			})
		}
	}
}
