package gfx

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/game"
)

// DiagDir is the grid diagonal direction of a D1 diagonal wall tile.
type DiagDir int

const (
	DiagDirSlash     DiagDir = iota // '/' rises SW -> NE ((x-1,y+1) <-> (x+1,y-1))
	DiagDirBackslash                // '\' falls NW -> SE ((x-1,y-1) <-> (x+1,y+1))
)

// DiagRunMask bits returned by WallDiagRunMask. See docs/DIAG_WALL_D1.md.
// DiagRunA/B drive the D1 straight-run/free-end renderer; the remaining bits
// are computed now for the D2 miter/apex caps and truth-table tests.
const (
	DiagRunA   = 1 << 0 // negative-axis continuation: '/' SW (x-1,y+1)  | '\' NW (x-1,y-1)
	DiagRunB   = 1 << 1 // positive-axis continuation: '/' NE (x+1,y-1)  | '\' SE (x+1,y+1)
	DiagOrthoA = 1 << 2 // orthogonal wall/gate at A-end corner
	DiagOrthoB = 1 << 3 // orthogonal wall/gate at B-end corner
	DiagJoinA  = 1 << 4 // opposite diagonal run meets A-end corner (apex/transition, D2)
	DiagJoinB  = 1 << 5 // opposite diagonal run meets B-end corner (apex/transition, D2)
)

func diagTileAt(tm *game.TileMap, tx, ty int) rune {
	if tm == nil || ty < 0 || ty >= tm.Height || ty >= len(tm.Tiles) || tx < 0 || tx >= len(tm.Tiles[ty]) {
		return 0
	}
	return tm.Tiles[ty][tx]
}

// WallDiagRunDir returns the diagonal direction at (tx, ty). Non-diagonal
// cells default to DiagDirSlash; callers check game.IsDiagWallTile first.
func WallDiagRunDir(tm *game.TileMap, tx, ty int) DiagDir {
	if diagTileAt(tm, tx, ty) == game.TileDiagBackslash {
		return DiagDirBackslash
	}
	return DiagDirSlash
}

// WallDiagRunMask returns the D1 diagonal-wall run/end connection mask for
// (tx, ty), distinguishing same-direction continuations, free ends, orthogonal
// wall/gate adjacency and opposite-diagonal apex contacts.
func WallDiagRunMask(tm *game.TileMap, tx, ty int) int {
	ch := diagTileAt(tm, tx, ty)
	if !game.IsDiagWallTile(ch) {
		return 0
	}
	mask := 0
	if ch == game.TileDiagSlash {
		if diagTileAt(tm, tx-1, ty+1) == game.TileDiagSlash {
			mask |= DiagRunA
		}
		if diagTileAt(tm, tx+1, ty-1) == game.TileDiagSlash {
			mask |= DiagRunB
		}
		if isWallOrGateTile(tm, tx-1, ty) || isWallOrGateTile(tm, tx, ty+1) {
			mask |= DiagOrthoA
		}
		if isWallOrGateTile(tm, tx+1, ty) || isWallOrGateTile(tm, tx, ty-1) {
			mask |= DiagOrthoB
		}
		if diagTileAt(tm, tx-1, ty) == game.TileDiagBackslash || diagTileAt(tm, tx, ty+1) == game.TileDiagBackslash {
			mask |= DiagJoinA
		}
		if diagTileAt(tm, tx, ty-1) == game.TileDiagBackslash || diagTileAt(tm, tx+1, ty) == game.TileDiagBackslash {
			mask |= DiagJoinB
		}
		return mask
	}
	// Backslash '\' (NW -> SE)
	if diagTileAt(tm, tx-1, ty-1) == game.TileDiagBackslash {
		mask |= DiagRunA
	}
	if diagTileAt(tm, tx+1, ty+1) == game.TileDiagBackslash {
		mask |= DiagRunB
	}
	if isWallOrGateTile(tm, tx-1, ty) || isWallOrGateTile(tm, tx, ty-1) {
		mask |= DiagOrthoA
	}
	if isWallOrGateTile(tm, tx+1, ty) || isWallOrGateTile(tm, tx, ty+1) {
		mask |= DiagOrthoB
	}
	if diagTileAt(tm, tx-1, ty) == game.TileDiagSlash || diagTileAt(tm, tx, ty-1) == game.TileDiagSlash {
		mask |= DiagJoinA
	}
	if diagTileAt(tm, tx, ty+1) == game.TileDiagSlash || diagTileAt(tm, tx+1, ty) == game.TileDiagSlash {
		mask |= DiagJoinB
	}
	return mask
}

// DiagRunMask is a convenience alias for WallDiagRunMask.
func DiagRunMask(tm *game.TileMap, tx, ty int) int {
	return WallDiagRunMask(tm, tx, ty)
}

// diagWallKey derives the deterministic variant from the world cell and packs
// the renderer/cache key. Kept pure so key separation is unit-testable.
func diagWallKey(tx, ty int) (variant int) {
	return tileHash(tx, ty) % 4
}

func diagWallCacheKey(dir DiagDir, endMask, variant int) int {
	return ((int(dir) & 1) << 10) | ((endMask & 0x3F) << 2) | (variant & 3)
}

// diagWallCellParams resolves the renderer inputs for a diagonal map cell.
func diagWallCellParams(tm *game.TileMap, tx, ty int) (dir DiagDir, endMask, variant int, ok bool) {
	ch := diagTileAt(tm, tx, ty)
	if !game.IsDiagWallTile(ch) {
		return DiagDirSlash, 0, 0, false
	}
	return WallDiagRunDir(tm, tx, ty), WallDiagRunMask(tm, tx, ty), diagWallKey(tx, ty), true
}

const (
	diagCapThick = 6  // cap slab thickness along the diagonal axis (t units)
	diagCapExt   = 2  // cap overhang beyond the band on each cross-section side
	diagCapInset = 11 // inset of the free cap edge from the cell corner (full-width fit)
)

// diagBandColor returns the deterministic cross-section color at wall pixel
// (x, y) with cross-section coordinate t in [0, 18] (0 = upper/NW coping edge,
// 18 = lower/SE ink edge). All colors come from the existing HD wall palette.
func diagBandColor(x, y, t, dirMask, variant int) color.RGBA {
	// Normalize coordinates to one 32px tile so course/joint patterns stay
	// aligned across connected tiles and overhang pixels.
	xn := ((x % HDTilePx) + HDTilePx) % HDTilePx
	yn := ((y % HDTilePx) + HDTilePx) % HDTilePx
	switch {
	case t == 0:
		return colWallInk
	case t == 1:
		return colWallCap
	case t == 2:
		return colWallHi
	case t == 3:
		if tileHash(variant*31+yn/8, xn/6)%5 == 0 {
			return colWallLight
		}
		return colWallHi
	case t == 4:
		return colWallLight
	case t == 5:
		return colWallMortar
	case t >= 6 && t <= 14:
		// Unified world-Y 8px ashlar courses (joints at y=7,15,23,31).
		rely := yn % 8
		if rely == 7 {
			return colWallMortar
		}
		course := yn / 8
		var splits []int
		if course%2 == 0 {
			splits = []int{0, 11, 22, 32}
		} else {
			splits = []int{0, 6, 17, 27, 32}
		}
		bi := 0
		for i := 0; i < len(splits)-1; i++ {
			if xn >= splits[i] && xn < splits[i+1] {
				bi = i
				break
			}
		}
		bx := splits[bi]
		bw := splits[bi+1] - bx
		if bi < len(splits)-2 {
			bw--
		}
		if xn >= bx+bw {
			return colWallMortar
		}
		relx := xn - bx
		seed := variant*97 + course*29 + bi*11
		base := colWallMid
		switch tileHash(seed, xn*7+yn*13) % 5 {
		case 0:
			base = colWallMidWarm
		case 1:
			base = colWallLight
		case 2:
			base = colWallShadow
		}
		if course == 3 {
			base = colWallShadow
			if tileHash(seed+3, xn*5+yn*11)%3 == 0 {
				base = colWallDeep
			}
		}
		// Deterministic limestone grain speckle.
		if v := tileHash(seed+relx*19, yn*23+rely*31) % 17; v == 0 {
			return colWallHi
		} else if v == 1 {
			return colWallShadow
		}
		// Block bevels matching drawStoneBlock.
		if rely == 0 {
			if course == 3 {
				return colWallMid
			}
			return colWallHi
		}
		if relx == 0 {
			if course == 3 {
				return colWallLight
			}
			return colWallHi
		}
		if rely == 6 || relx == bw-1 {
			return colWallShadow
		}
		if variant%2 == 1 && t >= 11 && t <= 13 && tileHash(variant*17+xn, t*13+yn)%23 == 0 {
			if tileHash(variant, xn+yn)%2 == 0 {
				return colWallMossDark
			}
			return colWallMossMid
		}
		_ = dirMask
		return base
	case t == 15 || t == 16:
		return colWallShadow
	case t == 17:
		return colWallDeep
	default:
		return colWallInk
	}
}

// diagCapColor colors a perpendicular free-end capstone slab. t spans
// [-diagCapExt, 18+diagCapExt]; a0..a1 are the slab's axis bounds.
func diagCapColor(t, a, a0, a1, variant int) color.RGBA {
	if t <= -diagCapExt || t >= 18+diagCapExt || a == a0 || a == a1 {
		return colWallInk
	}
	switch {
	case t <= 0:
		return colWallCap
	case t <= 2:
		return colWallHi
	case t <= 4:
		return colWallLight
	case t == 5:
		return colWallMortar
	case t <= 13:
		base := colWallMid
		switch tileHash(variant*67+a*3, t*11) % 6 {
		case 0:
			base = colWallMidWarm
		case 1:
			base = colWallLight
		case 2:
			base = colWallShadow
		}
		if t <= 7 {
			base = colWallLight
			if tileHash(variant*67+a, t) % 4 == 0 {
				base = colWallHi
			}
		} else if t >= 11 {
			base = colWallShadow
		}
		return base
	case t <= 16:
		return colWallShadow
	case t <= 18:
		return colWallDeep
	default:
		return colWallDeep
	}
}

// RenderHDDiagonalWallRGBA renders a 32x32 D1 diagonal wall tile for the given
// direction, run/end mask (WallDiagRunMask bits) and deterministic variant.
// Pixels outside the 45-degree band and free-end caps stay fully transparent
// (alpha 0); wall pixels are fully opaque and restricted to the colWall*
// palette (no semi-alpha, no pure black).
func RenderHDDiagonalWallRGBA(dir DiagDir, endMask int, variant int) *image.RGBA {
	variant &= 3
	img := image.NewRGBA(image.Rect(0, 0, HDTilePx, HDTilePx))

	connectedA := endMask&(DiagRunA|DiagOrthoA) != 0
	connectedB := endMask&(DiagRunB|DiagOrthoB) != 0
	freeA := !connectedA
	freeB := !connectedB
	// D2 transition caps: when a diagonal run terminates against an
	// orthogonal wall/gate/tower (Ortho bit without a same-direction run bit),
	// dress the end as a perpendicular capstone quoin flush with the wall face
	// instead of letting raw ashlar butt into the junction.
	orthoCapA := endMask&DiagOrthoA != 0 && endMask&DiagRunA == 0
	orthoCapB := endMask&DiagOrthoB != 0 && endMask&DiagRunB == 0

	// Axis coordinate a spans -31..31 for '/' (x-y) and 0..62 for '\' (x+y).
	var aMin, aMax int
	if dir == DiagDirSlash {
		aMin, aMax = -31, 31
	} else {
		aMin, aMax = 0, 62
	}
	cutMin := aMin + diagCapInset
	capA0, capA1 := cutMin, cutMin+diagCapThick-1
	cutMax := aMax - diagCapInset
	capB0, capB1 := cutMax-diagCapThick+1, cutMax

	for y := 0; y < HDTilePx; y++ {
		for x := 0; x < HDTilePx; x++ {
			var d, t, a int
			if dir == DiagDirSlash {
				// '/' band: |x + y - 31| <= 9, upper (NW) edge at t=0.
				d = x + y - 31
				t = d + 9
				a = x - y
			} else {
				// '\' band: |x - y| <= 9, upper (NE) edge at t=0.
				d = x - y
				t = 9 - d
				a = x + y
			}
			inCapA := freeA && a >= capA0 && a <= capA1
			inCapB := freeB && a >= capB0 && a <= capB1
			if inCapA || inCapB {
				// Caps extend diagCapExt pixels beyond the band on both sides.
				if t >= -diagCapExt && t <= 18+diagCapExt {
					if inCapA {
						setPx(img, x, y, diagCapColor(t, a, capA0, capA1, variant))
					} else {
						setPx(img, x, y, diagCapColor(t, a, capB0, capB1, variant))
					}
				}
				continue
			}
			if d < -9 || d > 9 {
				continue
			}
			if freeA && a < cutMin {
				continue
			}
			if freeB && a > cutMax {
				continue
			}
			if orthoCapA && a >= aMin && a <= aMin+diagCapThick-1 {
				setPx(img, x, y, diagCapColor(t, a, aMin, aMin+diagCapThick-1, variant))
				continue
			}
			if orthoCapB && a >= aMax-(diagCapThick-1) && a <= aMax {
				setPx(img, x, y, diagCapColor(t, a, aMax-(diagCapThick-1), aMax, variant))
				continue
			}
			setPx(img, x, y, diagBandColor(x, y, t, endMask, variant))
		}
	}
	return img
}

// DiagWallPalette returns the exact colWall* tokens allowed in diagonal wall
// tiles (plus fully transparent alpha 0) for palette QA/proof sheets.
func DiagWallPalette() []color.RGBA {
	return []color.RGBA{
		colWallInk, colWallMortar, colWallDeep, colWallShadow, colWallMid,
		colWallMidWarm, colWallLight, colWallHi, colWallCap,
		colWallMossDark, colWallMossMid,
	}
}

// DiagWallOverhangPad is the transparent padding added around a diagonal wall
// layer so connected ends can bleed into the two off-diagonal corner wedges of
// neighbouring cells and keep the 45-degree band continuous across the corner.
const DiagWallOverhangPad = 10

// RenderHDDiagonalWallLayerRGBA renders the 32x32 diagonal tile placed inside
// a (32+2*DiagWallOverhangPad) square layer, plus corner overhang triangles on
// connected run ends. The overhang only fills the off-diagonal neighbour cells
// around the shared vertex (never the diagonal continuation cell, which draws
// its own band), removing the corner pinch without changing the 32x32 tile
// contract of RenderHDDiagonalWallRGBA.
func RenderHDDiagonalWallLayerRGBA(dir DiagDir, endMask, variant int) *image.RGBA {
	variant &= 3
	pad := DiagWallOverhangPad
	size := HDTilePx + pad*2
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	base := RenderHDDiagonalWallRGBA(dir, endMask, variant)
	drawInto(img, base, pad, pad)

	runA := endMask&DiagRunA != 0
	runB := endMask&DiagRunB != 0
	if !runA && !runB {
		return img
	}
	for ly := 0; ly < size; ly++ {
		for lx := 0; lx < size; lx++ {
			x, y := lx-pad, ly-pad
			if x >= 0 && x < HDTilePx && y >= 0 && y < HDTilePx {
				continue // central tile already copied
			}
			inH := x >= 0 && x < HDTilePx
			inV := y >= 0 && y < HDTilePx
			if !inH && !inV {
				continue // diagonal corner pads belong to other tiles
			}
			allow := false
			if dir == DiagDirSlash {
				if runA && ((inH && y >= HDTilePx) || (inV && x < 0)) {
					allow = true
				}
				if runB && ((inH && y < 0) || (inV && x >= HDTilePx)) {
					allow = true
				}
			} else {
				if runA && ((inH && y < 0) || (inV && x < 0)) {
					allow = true
				}
				if runB && ((inH && y >= HDTilePx) || (inV && x >= HDTilePx)) {
					allow = true
				}
			}
			if !allow {
				continue
			}
			var d, t int
			if dir == DiagDirSlash {
				d = x + y - 31
				t = d + 9
			} else {
				d = x - y
				t = 9 - d
			}
			if d < -9 || d > 9 {
				continue
			}
			setPx(img, lx, ly, diagBandColor(x, y, t, endMask, variant))
		}
	}
	return img
}

// drawInto copies an opaque 32x32 RGBA tile into dst at (ox, oy).
func drawInto(dst, src *image.RGBA, ox, oy int) {
	sb := src.Bounds()
	for y := 0; y < sb.Dy(); y++ {
		for x := 0; x < sb.Dx(); x++ {
			c := src.RGBAAt(sb.Min.X+x, sb.Min.Y+y)
			if c.A == 0 {
				continue
			}
			dst.SetRGBA(ox+x, oy+y, c)
		}
	}
}

// diagWallTile returns the cached GPU image for a diagonal wall state.
// Kept in a separate cache map from orthogonal walls so keys never collide.
func (c *WallDoorCache) diagWallTile(dir DiagDir, endMask, variant int) *ebiten.Image {
	if c.diagWalls == nil {
		c.diagWalls = make(map[int]*ebiten.Image)
	}
	k := diagWallCacheKey(dir, endMask, variant)
	if im := c.diagWalls[k]; im != nil {
		return im
	}
	im := ebiten.NewImageFromImage(RenderHDDiagonalWallLayerRGBA(dir, endMask, variant))
	c.diagWalls[k] = im
	return im
}
