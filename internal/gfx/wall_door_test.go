package gfx

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func TestHDWallAllMasksRender(t *testing.T) {
	for mask := 0; mask < 16; mask++ {
		for v := 0; v < 4; v++ {
			im := RenderHDWallRGBA(mask, v)
			if im.Bounds().Dx() != HDTilePx || im.Bounds().Dy() != HDTilePx {
				t.Fatalf("mask %d variant %d: bad size %v", mask, v, im.Bounds())
			}
			op := 0
			for y := 0; y < HDTilePx; y++ {
				for x := 0; x < HDTilePx; x++ {
					if _, _, _, a := im.At(x, y).RGBA(); a > 0 {
						op++
					}
				}
			}
			if op < 500 {
				t.Fatalf("mask %d variant %d: only %d opaque px", mask, v, op)
			}
		}
	}
}

// Every wall orientation shares the same horizontal mortar course rows
// (y = 7, 15, 23, 31) so vertical runs, horizontal runs, and corners join
// without a course break. Those rows must be joint colors (mortar/ink shadow),
// never bright block faces.
func TestHDWallUnifiedCourses(t *testing.T) {
	joints := map[color.RGBA]bool{
		colWallMortar: true, colWallInk: true, colWallShadow: true, colWallDeep: true,
	}
	for mask := 0; mask < 16; mask++ {
		im := RenderHDWallRGBA(mask, 0)
		for _, y := range []int{7, 15, 23, 31} {
			joint := 0
			for x := 0; x < HDTilePx; x++ {
				if joints[im.RGBAAt(x, y)] {
					joint++
				}
			}
			if joint < 28 {
				t.Fatalf("mask %04b row y=%d: only %d joint px", mask, y, joint)
			}
		}
	}
}

func TestWallConnMaskCountsGates(t *testing.T) {
	tm := &game.TileMap{
		Width: 3, Height: 3,
		Tiles:     [][]rune{{'#', '>', '#'}, {'#', '.', '.'}, {'#', '<', '#'}},
		BaseTiles: [][]rune{{'#', '>', '#'}, {'#', '.', '.'}, {'#', '<', '#'}},
	}
	if m := WallConnMask(tm, 1, 0); m != WallConnW|WallConnE {
		t.Fatalf("gate mask = %d, want E|W", m)
	}
	if m := WallConnMask(tm, 0, 0); m != WallConnS|WallConnE {
		t.Fatalf("corner mask = %d, want S|E", m)
	}
	if d := WallDiagMask(tm, 0, 0); d != 0 {
		t.Fatalf("NW corner diag mask = %d, want 0 (open SE diagonal)", d)
	}
	if d := WallDiagMask(tm, 1, 1); d != WallDiagNW|WallDiagNE|WallDiagSW|WallDiagSE {
		t.Fatalf("center diag mask = %04b, want all 4 corners", d)
	}
}

func TestHDWallInnerCornerMiterAndVerticalGate(t *testing.T) {
	// L-corner (hasN|hasE, open NE diagonal) must miter the top parapet ink across x=26..31 at y=7
	// and connect vertical right ink at (31,0) so coping never breaks at corners.
	lCorner := RenderHDWallWithCornersRGBA(WallConnN|WallConnE, 0, 0)
	if got := lCorner.RGBAAt(31, 0); got != colWallInk {
		t.Fatalf("L-corner inner NE pixel (31,0) = %v, want ink", got)
	}
	if got := lCorner.RGBAAt(26, 7); got != colWallInk {
		t.Fatalf("L-corner inner lip (26,7) = %v, want ink", got)
	}

	// Horizontal and vertical gates must render distinct orientations matching wall passage direction.
	gH := RenderHDGateTileRGBA(true)
	gV := RenderHDGateTileRGBA(false)
	diff := 0
	for y := 0; y < HDTilePx; y++ {
		for x := 0; x < HDTilePx; x++ {
			if gH.RGBAAt(x, y) != gV.RGBAAt(x, y) {
				diff++
			}
		}
	}
	if diff < 250 {
		t.Fatalf("horizontal and vertical gates differ by only %d px", diff)
	}
}

func TestHDDoorStylesAndProgress(t *testing.T) {
	glow := color.RGBA{0xF5, 0xB8, 0x52, 0xFF}
	for _, style := range []DoorStyle{DoorStyleTavern, DoorStyleChapel, DoorStyleArch} {
		for i := 0; i <= 8; i++ {
			p := float64(i) / 8
			d := RenderHDDoorRGBA(style, p, glow)
			if d.Bounds().Dx() != HDDoorW || d.Bounds().Dy() != HDDoorH {
				t.Fatalf("%s: bad door size %v", style, d.Bounds())
			}
			op := 0
			for y := 0; y < HDDoorH; y++ {
				for x := 0; x < HDDoorW; x++ {
					if _, _, _, a := d.At(x, y).RGBA(); a > 0 {
						op++
					}
				}
			}
			if op < 400 {
				t.Fatalf("%s p=%.2f: only %d opaque px", style, p, op)
			}
		}
	}
	// Fully open door exposes noticeably more dark passage than fully closed.
	closed := RenderHDDoorRGBA(DoorStyleTavern, 0, glow)
	open := RenderHDDoorRGBA(DoorStyleTavern, 1, glow)
	darkCount := func(im *image.RGBA) int {
		n := 0
		for y := 10; y < HDDoorH-6; y++ {
			for x := 8; x < HDDoorW-8; x++ {
				r, g, b, _ := im.At(x, y).RGBA()
				if r < 0x3000 && g < 0x3000 && b < 0x3000 {
					n++
				}
			}
		}
		return n
	}
	if darkCount(open) <= darkCount(closed) {
		t.Fatalf("open door dark px %d <= closed %d", darkCount(open), darkCount(closed))
	}
}

func TestBakeBuildingShadow(t *testing.T) {
	f, err := os.Open("assets/sprites/buildings/tavern.png")
	if err != nil {
		t.Skip("building sprite not present:", err)
	}
	defer f.Close()
	im, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	sh := BakeBuildingShadowRGBA(im)
	b := sh.Bounds()
	if b.Dx() != im.Bounds().Dx()+BuildingShadowPadX*2 || b.Dy() != im.Bounds().Dy()+BuildingShadowPadB {
		t.Fatalf("shadow size %v, want padded %v", b, im.Bounds())
	}
	alpha := 0
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			if _, _, _, a := sh.At(x, y).RGBA(); a > 0 {
				alpha++
			}
		}
	}
	if alpha < 100 {
		t.Fatalf("shadow has only %d px", alpha)
	}
}
