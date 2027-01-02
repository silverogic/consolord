package gfx

import (
	"bytes"
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
)

func countColor(im *image.RGBA, want interface{ RGBA() (uint32, uint32, uint32, uint32) }) int {
	n := 0
	b := im.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := im.RGBAAt(x, y).RGBA()
			wr, wg, wb, wa := want.RGBA()
			if r == wr && g == wg && bl == wb && a == wa {
				n++
			}
		}
	}
	return n
}

// TestHDDiagonalWallD2OrthoJoinCaps verifies the D2 transition caps where a
// diagonal run terminates against an orthogonal wall/gate/tower.
func TestHDDiagonalWallD2OrthoJoinCaps(t *testing.T) {
	cases := []struct {
		name      string
		dir       DiagDir
		mask      int
		capCorner [2]int
		farCorner [2]int
	}{
		{"slash ortho A -> run B", DiagDirSlash, DiagOrthoA | DiagRunB, [2]int{0, 31}, [2]int{31, 0}},
		{"slash run A -> ortho B", DiagDirSlash, DiagRunA | DiagOrthoB, [2]int{31, 0}, [2]int{0, 31}},
		{"backslash ortho A -> run B", DiagDirBackslash, DiagOrthoA | DiagRunB, [2]int{0, 0}, [2]int{31, 31}},
		{"backslash run A -> ortho B", DiagDirBackslash, DiagRunA | DiagOrthoB, [2]int{31, 31}, [2]int{0, 0}},
	}
	for _, tc := range cases {
		for v := 0; v < 4; v++ {
			im := RenderHDDiagonalWallRGBA(tc.dir, tc.mask, v)
			if im.RGBAAt(tc.capCorner[0], tc.capCorner[1]).A != 255 {
				t.Fatalf("%s v=%d: ortho-join corner %v must stay opaque/flush", tc.name, v, tc.capCorner)
			}
			if im.RGBAAt(tc.farCorner[0], tc.farCorner[1]).A != 255 {
				t.Fatalf("%s v=%d: run-connected corner %v must reach wall end", tc.name, v, tc.farCorner)
			}
			// D2 caps use the dressed capstone colors, which never appear in the
			// plain ashlar band of a straight run.
			if got := countColor(im, colWallCap); got == 0 {
				t.Fatalf("%s v=%d: expected D2 capstone pixels at ortho join", tc.name, v)
			}
			plain := RenderHDDiagonalWallRGBA(tc.dir, DiagRunA|DiagRunB, v)
			if bytes.Equal(im.Pix, plain.Pix) {
				t.Fatalf("%s v=%d: D2 ortho-join cap render identical to plain straight run", tc.name, v)
			}
			layer := RenderHDDiagonalWallLayerRGBA(tc.dir, tc.mask, v)
			if !bytes.Equal(layer.Pix, RenderHDDiagonalWallLayerRGBA(tc.dir, tc.mask, v).Pix) {
				t.Fatalf("%s v=%d: D2 layer render non-deterministic", tc.name, v)
			}
		}
	}
}

// TestWorldMapDiagonalWallsConnectOrthogonalWalls checks every diagonal wall
// placed in the shipped town/wilds maps: both ends must connect to a
// same-direction diagonal run or an orthogonal wall/gate/tower (no stray
// free-floating thin diagonal segments), and each map uses D2 ortho joins.
func TestWorldMapDiagonalWallsConnectOrthogonalWalls(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	allowed := map[[3]uint8]bool{}
	for _, c := range DiagWallPalette() {
		allowed[[3]uint8{c.R, c.G, c.B}] = true
	}
	for _, city := range cat.Cities {
		for _, zone := range []string{"town", "wilds"} {
			rows := city.TownMap
			if zone == "wilds" {
				rows = city.WildsMap
			}
			h := len(rows)
			w := len([]rune(rows[0]))
			tm := &game.TileMap{Width: w, Height: h, Tiles: make([][]rune, h), BaseTiles: make([][]rune, h)}
			for y, row := range rows {
				tm.Tiles[y] = []rune(row)
				tm.BaseTiles[y] = []rune(row)
			}
			diagCount, orthoJoinCells := 0, 0
			slashCount, backslashCount := 0, 0
			for y := 0; y < tm.Height; y++ {
				for x := 0; x < len(tm.Tiles[y]); x++ {
					ch := tm.Tiles[y][x]
					if !game.IsDiagWallTile(ch) {
						continue
					}
					diagCount++
					if ch == game.TileDiagSlash {
						slashCount++
					} else {
						backslashCount++
					}
					mask := WallDiagRunMask(tm, x, y)
					connectedA := mask&(DiagRunA|DiagOrthoA) != 0
					connectedB := mask&(DiagRunB|DiagOrthoB) != 0
					if !connectedA || !connectedB {
						t.Errorf("%s/%s diagonal %c at (%d,%d) has a free-floating end (mask=%06b); must join orthogonal wall or diagonal run",
							city.ID, zone, ch, x, y, mask)
					}
					if mask&(DiagOrthoA|DiagOrthoB) != 0 {
						orthoJoinCells++
					}
					dir, m, variant, ok := diagWallCellParams(tm, x, y)
					if !ok {
						t.Errorf("%s/%s diagonal at (%d,%d) params not resolved", city.ID, zone, x, y)
						continue
					}
					// Only sample-render a few variants per direction/mask for speed
					// while still validating every distinct state used on maps.
					im := RenderHDDiagonalWallRGBA(dir, m, variant)
					if im.Bounds().Dx() != HDTilePx || im.Bounds().Dy() != HDTilePx {
						t.Fatalf("%s/%s diagonal tile bounds = %v", city.ID, zone, im.Bounds())
					}
					opaque := 0
					for py := 0; py < HDTilePx; py++ {
						for px := 0; px < HDTilePx; px++ {
							c := im.RGBAAt(px, py)
							if c.A == 0 {
								continue
							}
							if c.A != 255 || !allowed[[3]uint8{c.R, c.G, c.B}] {
								t.Fatalf("%s/%s diag (%d,%d) bad pixel %v", city.ID, zone, x, y, c)
							}
							opaque++
						}
					}
					if opaque < 220 {
						t.Errorf("%s/%s diag (%d,%d) opaque px = %d, want >=220", city.ID, zone, x, y, opaque)
					}
				}
			}
			if diagCount == 0 || slashCount == 0 || backslashCount == 0 {
				t.Errorf("%s/%s diagonals = %d (/: %d, \\: %d), want both directions present", city.ID, zone, diagCount, slashCount, backslashCount)
			}
			if orthoJoinCells == 0 {
				t.Errorf("%s/%s has no diagonal-to-orthogonal wall joins", city.ID, zone)
			}
		}
	}
}
