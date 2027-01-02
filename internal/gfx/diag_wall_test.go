package gfx

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

func diagTestTM(rows ...string) *game.TileMap {
	h := len(rows)
	w := 0
	if h > 0 {
		w = len([]rune(rows[0]))
	}
	tm := &game.TileMap{Width: w, Height: h, Tiles: make([][]rune, h), BaseTiles: make([][]rune, h)}
	for y, r := range rows {
		rr := []rune(r)
		tm.Tiles[y] = append([]rune(nil), rr...)
		tm.BaseTiles[y] = append([]rune(nil), rr...)
	}
	return tm
}

func TestWallDiagRunMaskTruthTable(t *testing.T) {
	// ---- Slash '/' at center (1,1) ----
	slashCases := []struct {
		name string
		rows []string
		want int
	}{
		{"isolated", []string{"...", "./.", "..."}, 0},
		{"runA SW", []string{"...", "./.", "/.."}, DiagRunA},
		{"runB NE", []string{"../", "./.", "..."}, DiagRunB},
		{"straight A+B", []string{"../", "./.", "/.."}, DiagRunA | DiagRunB},
		{"ortho W -> A", []string{"...", "#/.", "..."}, DiagOrthoA},
		{"ortho S -> A", []string{"...", "./.", ".#."}, DiagOrthoA},
		{"ortho E -> B", []string{"...", "./#", "..."}, DiagOrthoB},
		{"ortho N -> B", []string{".#.", "./.", "..."}, DiagOrthoB},
		{"gate W -> A", []string{"...", ">/.", "..."}, DiagOrthoA},
		{"gate N -> B", []string{".1.", "./.", "..."}, DiagOrthoB},
		{"joinA west backslash", []string{"...", "\\/.", "..."}, DiagJoinA},
		{"joinA south backslash", []string{"...", "./.", ".\\.",}, DiagJoinA},
		{"joinB north backslash", []string{".\\.", "./.", "..."}, DiagJoinB},
		{"joinB east backslash", []string{"...", "./\\", "..."}, DiagJoinB},
	}
	for _, tc := range slashCases {
		if m := WallDiagRunMask(diagTestTM(tc.rows...), 1, 1); m != tc.want {
			t.Fatalf("slash %s: mask = %06b, want %06b", tc.name, m, tc.want)
		}
	}

	// ---- Backslash '\' at center (1,1) ----
	bsCases := []struct {
		name string
		rows []string
		want int
	}{
		{"isolated", []string{"...", ".\\", "..."}, 0},
		{"runA NW", []string{"\\..", ".\\", "..."}, DiagRunA},
		{"runB SE", []string{"...", ".\\", "..\\"}, DiagRunB},
		{"straight A+B", []string{"\\..", ".\\", "..\\"}, DiagRunA | DiagRunB},
		{"ortho W -> A", []string{"...", "#\\.", "..."}, DiagOrthoA},
		{"ortho N -> A", []string{".#.", ".\\", "..."}, DiagOrthoA},
		{"ortho E -> B", []string{"...", ".\\#", "..."}, DiagOrthoB},
		{"ortho S -> B", []string{"...", ".\\", ".#."}, DiagOrthoB},
		{"gate W -> A", []string{"...", ">\\.", "..."}, DiagOrthoA},
		{"gate S -> B", []string{"...", ".\\", ".1."}, DiagOrthoB},
		{"joinA west slash", []string{"...", "/\\.", "..."}, DiagJoinA},
		{"joinA north slash", []string{"./.", ".\\", "..."}, DiagJoinA},
		{"joinB south slash", []string{"...", ".\\", "./."}, DiagJoinB},
		{"joinB east slash", []string{"...", ".\\/", "..."}, DiagJoinB},
	}
	for _, tc := range bsCases {
		// Fix 2-char rows produced by Go string escapes above by padding to 3.
		rows := make([]string, len(tc.rows))
		for i, r := range tc.rows {
			rr := []rune(r)
			for len(rr) < 3 {
				rr = append(rr, '.')
			}
			rows[i] = string(rr[:3])
		}
		if m := WallDiagRunMask(diagTestTM(rows...), 1, 1); m != tc.want {
			t.Fatalf("backslash %s: mask = %06b, want %06b", tc.name, m, tc.want)
		}
	}

	if m := WallDiagRunMask(diagTestTM("###"), 1, 0); m != 0 {
		t.Fatalf("non-diagonal cell mask = %06b, want 0", m)
	}
}

func TestRenderHDDiagonalWallPaletteAlphaAndDeterminism(t *testing.T) {
	allowed := map[color.RGBA]bool{color.RGBA{0, 0, 0, 0}: true}
	for _, c := range DiagWallPalette() {
		allowed[c] = true
	}
	masks := []int{0, DiagRunA, DiagRunB, DiagRunA | DiagRunB, DiagOrthoA, DiagOrthoB, DiagRunA | DiagRunB | DiagJoinA | DiagJoinB}
	for _, dir := range []DiagDir{DiagDirSlash, DiagDirBackslash} {
		for _, mask := range masks {
			for v := 0; v < 4; v++ {
				im := RenderHDDiagonalWallRGBA(dir, mask, v)
				if im.Bounds().Dx() != HDTilePx || im.Bounds().Dy() != HDTilePx {
					t.Fatalf("dir=%d mask=%02x v=%d bad size %v", dir, mask, v, im.Bounds())
				}
				again := RenderHDDiagonalWallRGBA(dir, mask, v)
				if !bytes.Equal(im.Pix, again.Pix) {
					t.Fatalf("dir=%d mask=%02x v=%d non-deterministic", dir, mask, v)
				}
				opaque := 0
				for y := 0; y < HDTilePx; y++ {
					for x := 0; x < HDTilePx; x++ {
						c := im.RGBAAt(x, y)
						if c.A != 0 && c.A != 255 {
							t.Fatalf("dir=%d mask=%02x v=%d semi-alpha %d at (%d,%d)", dir, mask, v, c.A, x, y)
						}
						if !allowed[c] {
							t.Fatalf("dir=%d mask=%02x v=%d off-palette color %v at (%d,%d)", dir, mask, v, c, x, y)
						}
						if c.A == 255 && c.R == 0 && c.G == 0 && c.B == 0 {
							t.Fatalf("pure black at (%d,%d)", x, y)
						}
						if c.A == 255 {
							opaque++
						}
					}
				}
				if opaque < 220 {
					t.Fatalf("dir=%d mask=%02x v=%d only %d opaque px", dir, mask, v, opaque)
				}
			}
		}
	}
}

func TestHDDiagonalWallCornersCapsAndCourses(t *testing.T) {
	// Transparent corner triangles and free-end caps vs connected corners.
	slashFree := RenderHDDiagonalWallRGBA(DiagDirSlash, 0, 0)
	if slashFree.RGBAAt(0, 0).A != 0 || slashFree.RGBAAt(31, 31).A != 0 {
		t.Fatalf("slash free tile corner wedges must be fully transparent")
	}
	if slashFree.RGBAAt(0, 31).A != 0 || slashFree.RGBAAt(31, 0).A != 0 {
		t.Fatalf("slash free ends must be capped before cell corners")
	}
	slashA := RenderHDDiagonalWallRGBA(DiagDirSlash, DiagRunA, 0)
	if slashA.RGBAAt(0, 31).A != 255 {
		t.Fatalf("slash RunA connected SW end must reach cell corner")
	}
	if slashA.RGBAAt(31, 0).A != 0 {
		t.Fatalf("slash RunA free NE end must be capped")
	}
	slashB := RenderHDDiagonalWallRGBA(DiagDirSlash, DiagRunB, 0)
	if slashB.RGBAAt(31, 0).A != 255 || slashB.RGBAAt(0, 31).A != 0 {
		t.Fatalf("slash RunB corners wrong")
	}
	slashBoth := RenderHDDiagonalWallRGBA(DiagDirSlash, DiagRunA|DiagRunB, 0)
	if slashBoth.RGBAAt(0, 31).A != 255 || slashBoth.RGBAAt(31, 0).A != 255 {
		t.Fatalf("slash RunA|RunB straight tile must reach both corners")
	}

	bsFree := RenderHDDiagonalWallRGBA(DiagDirBackslash, 0, 0)
	if bsFree.RGBAAt(31, 0).A != 0 || bsFree.RGBAAt(0, 31).A != 0 {
		t.Fatalf("backslash free tile corner wedges must be fully transparent")
	}
	if bsFree.RGBAAt(0, 0).A != 0 || bsFree.RGBAAt(31, 31).A != 0 {
		t.Fatalf("backslash free ends must be capped before cell corners")
	}
	bsA := RenderHDDiagonalWallRGBA(DiagDirBackslash, DiagRunA, 0)
	if bsA.RGBAAt(0, 0).A != 255 || bsA.RGBAAt(31, 31).A != 0 {
		t.Fatalf("backslash RunA corners wrong")
	}
	bsBoth := RenderHDDiagonalWallRGBA(DiagDirBackslash, DiagRunA|DiagRunB, 0)
	if bsBoth.RGBAAt(0, 0).A != 255 || bsBoth.RGBAAt(31, 31).A != 255 {
		t.Fatalf("backslash straight tile must reach both corners")
	}

	// World-Y aligned 8px courses: joint rows y=7,15,23,31 must be mortar in the body band.
	for _, im := range []*image.RGBA{slashBoth, bsBoth} {
		for _, y := range []int{7, 15, 23, 31} {
			joint := 0
			for x := 0; x < HDTilePx; x++ {
				if im.RGBAAt(x, y) == colWallMortar {
					joint++
				}
			}
			if joint < 5 {
				t.Fatalf("course joint row y=%d has only %d mortar px", y, joint)
			}
		}
	}
}

func TestHDDiagonalWallLayerOverhang(t *testing.T) {
	pad := DiagWallOverhangPad
	size := HDTilePx + pad*2
	allowed := map[color.RGBA]bool{color.RGBA{0, 0, 0, 0}: true}
	for _, c := range DiagWallPalette() {
		allowed[c] = true
	}
	for _, dir := range []DiagDir{DiagDirSlash, DiagDirBackslash} {
		for _, mask := range []int{0, DiagRunA, DiagRunB, DiagRunA | DiagRunB} {
			base := RenderHDDiagonalWallRGBA(dir, mask, 0)
			layer := RenderHDDiagonalWallLayerRGBA(dir, mask, 0)
			if layer.Bounds().Dx() != size || layer.Bounds().Dy() != size {
				t.Fatalf("layer size %v, want %d", layer.Bounds(), size)
			}
			if !bytes.Equal(layer.Pix, RenderHDDiagonalWallLayerRGBA(dir, mask, 0).Pix) {
				t.Fatalf("layer dir=%d mask=%02x non-deterministic", dir, mask)
			}
			overhang := 0
			for y := 0; y < size; y++ {
				for x := 0; x < size; x++ {
					c := layer.RGBAAt(x, y)
					if !allowed[c] {
						t.Fatalf("layer off-palette/semi-alpha %v at (%d,%d)", c, x, y)
					}
					inCentral := x >= pad && x < pad+HDTilePx && y >= pad && y < pad+HDTilePx
					if inCentral {
						if c != base.RGBAAt(x-pad, y-pad) {
							t.Fatalf("layer dir=%d mask=%02x central pixel mismatch at (%d,%d)", dir, mask, x, y)
						}
					} else if c.A == 255 {
						overhang++
					}
				}
			}
			if mask == 0 && overhang != 0 {
				t.Fatalf("dir=%d free mask must not draw overhang, got %d px", dir, overhang)
			}
			if mask == DiagRunA|DiagRunB && overhang < 40 {
				t.Fatalf("dir=%d straight mask overhang too small: %d px", dir, overhang)
			}
			// Diagonal corner pads belong to other tiles and must stay empty.
			for _, pt := range [][2]int{{0, 0}, {size - 1, 0}, {0, size - 1}, {size - 1, size - 1}} {
				if layer.RGBAAt(pt[0], pt[1]).A != 0 {
					t.Fatalf("dir=%d mask=%02x diagonal pad %v must be transparent", dir, mask, pt)
				}
			}
		}
	}
}

func TestDiagWallCacheKeySeparationAndParams(t *testing.T) {
	seen := map[int]bool{}
	for dir := 0; dir < 2; dir++ {
		for mask := 0; mask < 64; mask++ {
			for v := 0; v < 4; v++ {
				k := diagWallCacheKey(DiagDir(dir), mask, v)
				if seen[k] {
					t.Fatalf("diag cache key collision at dir=%d mask=%d v=%d", dir, mask, v)
				}
				seen[k] = true
			}
		}
	}
	if len(seen) != 2*64*4 {
		t.Fatalf("expected 512 distinct diagonal cache keys, got %d", len(seen))
	}
	tm := diagTestTM("...", "./\\", "...")
	dir, mask, variant, ok := diagWallCellParams(tm, 1, 1)
	if !ok || dir != DiagDirSlash {
		t.Fatalf("slash cell params = %v %v %v %v", dir, mask, variant, ok)
	}
	if variant != diagWallKey(1, 1) || variant < 0 || variant > 3 {
		t.Fatalf("variant = %d, want tileHash%%4", variant)
	}
	if _, _, _, ok := diagWallCellParams(tm, 0, 0); ok {
		t.Fatalf("non-diagonal cell must not resolve diag params")
	}
}
