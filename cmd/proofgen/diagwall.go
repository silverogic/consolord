package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
)

// diagProofHash mirrors gfx.tileHash so proof variants match the live renderer.
func diagProofHash(x, y int) int {
	v := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	v ^= v >> 16
	v *= 0x7feb352d
	return int((v ^ (v >> 15)) & 0x7fffffff)
}

func diagProofVariant(x, y int) int { return diagProofHash(x, y) % 4 }

func makeProofTM(w, h int) *game.TileMap {
	tm := &game.TileMap{Width: w, Height: h, Tiles: make([][]rune, h), BaseTiles: make([][]rune, h)}
	for y := 0; y < h; y++ {
		row := make([]rune, w)
		for x := range row {
			row[x] = '.'
		}
		tm.Tiles[y] = row
		tm.BaseTiles[y] = append([]rune(nil), row...)
	}
	return tm
}

func setTM(tm *game.TileMap, x, y int, ch rune) {
	if y < 0 || y >= tm.Height || x < 0 || x >= tm.Width {
		return
	}
	tm.Tiles[y][x] = ch
	tm.BaseTiles[y][x] = ch
}

func makeDiagTestMap() *game.TileMap {
	const w, h = 24, 14
	tm := makeProofTM(w, h)
	// 1. Long '/' straight run (x+y=12) with free caps at both ends.
	for i := 0; i < 6; i++ {
		setTM(tm, 3+i, 9-i, '/')
	}
	// 2. Long '\' straight run (x-y=13) with free caps at both ends.
	for i := 0; i < 6; i++ {
		setTM(tm, 15+i, 2+i, '\\')
	}
	// 3. Apex/corner transition: '/' run ending at vertex (15,8) where a '\' run starts.
	for i := 0; i < 3; i++ {
		setTM(tm, 12+i, 10-i, '/')
	}
	for i := 0; i < 4; i++ {
		setTM(tm, 15+i, 8+i, '\\')
	}
	// 4. Isolated single tiles (both ends free caps).
	setTM(tm, 2, 2, '/')
	setTM(tm, 21, 2, '\\')
	// 5. Orthogonal wall corner with a gate and a '/' flush against a '#' cell edge.
	for _, p := range [][2]int{{9, 0}, {10, 0}, {12, 0}, {13, 0}, {9, 1}, {9, 2}, {9, 3}, {13, 1}} {
		setTM(tm, p[0], p[1], '#')
	}
	setTM(tm, 11, 0, '1')
	setTM(tm, 8, 2, '/')
	return tm
}

func blitTile32(dst *image.RGBA, src *image.RGBA, tx, ty int) {
	blit(dst, src, tx*32, ty*32)
}

// drawDiagStructure overlays '#' walls, gates and '/' '\' diagonal walls onto
// an already-grounded scene image.
func drawDiagStructure(dst *image.RGBA, tm *game.TileMap) {
	for y := 0; y < tm.Height; y++ {
		for x := 0; x < tm.Width; x++ {
			ch := tm.Tiles[y][x]
			switch {
			case game.IsDiagWallTile(ch):
				dir := gfx.WallDiagRunDir(tm, x, y)
				mask := gfx.WallDiagRunMask(tm, x, y)
				layer := gfx.RenderHDDiagonalWallLayerRGBA(dir, mask, diagProofVariant(x, y))
				pad := gfx.DiagWallOverhangPad
				blit(dst, layer, x*32-pad, y*32-pad)
			case ch == '#':
				tile := gfx.RenderHDWallWithCornersRGBA(gfx.WallConnMask(tm, x, y), gfx.WallDiagMask(tm, x, y), diagProofVariant(x, y))
				blitTile32(dst, tile, x, y)
			case ch == '>' || ch == '<' || ch == '1' || ch == '2':
				horiz := gfx.WallConnMask(tm, x, y)&(gfx.WallConnE|gfx.WallConnW) != 0
				blitTile32(dst, gfx.RenderHDGateTileRGBA(horiz), x, y)
			}
		}
	}
	// Mirror RenderHDTilemapGPU grounded contact shadows from '#' walls onto ground.
	for y := 0; y < tm.Height; y++ {
		for x := 0; x < tm.Width; x++ {
			base := tm.BaseAt(x, y)
			if base == '#' || game.IsDiagWallTile(base) {
				continue
			}
			px, py := x*32, y*32
			if y > 0 && tm.BaseAt(x, y-1) == '#' {
				fillRectA(dst, px, py, 32, 2, color.RGBA{0x14, 0x0E, 0x0A, 0x6E})
				fillRectA(dst, px, py+2, 32, 3, color.RGBA{0x14, 0x0E, 0x0A, 0x3C})
				fillRectA(dst, px, py+5, 32, 3, color.RGBA{0x14, 0x0E, 0x0A, 0x1A})
			}
			if x > 0 && tm.BaseAt(x-1, y) == '#' {
				fillRectA(dst, px, py, 2, 32, color.RGBA{0x14, 0x0E, 0x0A, 0x48})
				fillRectA(dst, px+2, py, 2, 32, color.RGBA{0x14, 0x0E, 0x0A, 0x1E})
			}
		}
	}
}

func drawGroundByFn(dst *image.RGBA, tm *game.TileMap, ground func(x, y int) *image.RGBA) {
	for y := 0; y < tm.Height; y++ {
		for x := 0; x < tm.Width; x++ {
			gt := ground(x, y)
			if gt == nil {
				continue
			}
			gw, gh := gt.Bounds().Dx(), gt.Bounds().Dy()
			px, py := x*32, y*32
			for yy := 0; yy < 32; yy++ {
				for xx := 0; xx < 32; xx++ {
					dst.SetRGBA(px+xx, py+yy, gt.RGBAAt(xx%gw, yy%gh))
				}
			}
		}
	}
}

func renderDiagTestScene(tm *game.TileMap, grass, cobble *image.RGBA) *image.RGBA {
	scene := image.NewRGBA(image.Rect(0, 0, tm.Width*32, tm.Height*32))
	drawGroundByFn(scene, tm, func(x, y int) *image.RGBA {
		if (x/4+y/4)%2 == 0 {
			return grass
		}
		return cobble
	})
	drawDiagStructure(scene, tm)
	return scene
}

func diagBaldSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Beard: "none", HairStyle: "bald", Headgear: "none",
		Skin: "warm", Outfit: "miller_tunic",
	}
}

func scaledAvatar(spec data.AvatarSpec, facing gfx.FacingDir, targetH int) *image.RGBA {
	still := gfx.RenderAvatarStillRGBA(spec, facing)
	if still == nil {
		panic("failed to render avatar still")
	}
	w := int(math.Round(float64(still.Bounds().Dx()) * float64(targetH) / float64(still.Bounds().Dy())))
	return scaleNN(still, w, targetH)
}

func blitFoot(dst *image.RGBA, sp *image.RGBA, footX, footY float64) {
	x := int(math.Round(footX - float64(sp.Bounds().Dx())/2))
	y := int(math.Round(footY - float64(sp.Bounds().Dy())))
	blit(dst, sp, x, y)
}

func renderDiagScaleBaldScene(grass, cobble *image.RGBA, slash bool) *image.RGBA {
	const w, h = 8, 6
	tm := makeProofTM(w, h)
	if slash {
		for i := 0; i < 4; i++ {
			setTM(tm, 2+i, 4-i, '/')
		}
	} else {
		for i := 0; i < 4; i++ {
			setTM(tm, 2+i, 1+i, '\\')
		}
	}
	scene := renderDiagTestScene(tm, grass, cobble)
	bald := scaledAvatar(diagBaldSpec(), gfx.DirDown, 72)
	// Stand on a walkable tile directly beside the diagonal wall.
	var fx, fy float64
	if slash {
		fx, fy = 4*32+16, 4*32+28
	} else {
		fx, fy = 4*32+16, 2*32+28
	}
	blitFoot(scene, bald, fx, fy)
	return scene
}

func renderDiagPaletteQA(grass, cobble *image.RGBA) *image.RGBA {
	dirs := []gfx.DiagDir{gfx.DiagDirSlash, gfx.DiagDirBackslash}
	states := []int{
		gfx.DiagRunA | gfx.DiagRunB, // straight body
		gfx.DiagRunA,                // free B end cap
		gfx.DiagRunB,                // free A end cap
		0,                           // both ends free
	}
	const cell = 32 * 3
	cols := len(dirs) * len(states)
	rows := 4
	const pad = 12
	const swatchH = 44
	cw := pad + cols*(cell+8) + pad
	ch := pad + rows*(cell+8) + pad + swatchH
	sheet := image.NewRGBA(image.Rect(0, 0, cw, ch))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x2A, 0x26, 0x22, 0xFF}), image.Point{}, draw.Src)
	for di, dir := range dirs {
		for si, mask := range states {
			col := di*len(states) + si
			for v := 0; v < 4; v++ {
				x := pad + col*(cell+8)
				y := pad + v*(cell+8)
				// Checker backdrop under the transparent wedges.
				for yy := 0; yy < cell; yy++ {
					for xx := 0; xx < cell; xx++ {
						tx, ty := xx/3, yy/3
						var bg *image.RGBA
						if (tx/4+ty/4)%2 == 0 {
							bg = grass
						} else {
							bg = cobble
						}
						sheet.SetRGBA(x+xx, y+yy, bg.RGBAAt(tx%bg.Bounds().Dx(), ty%bg.Bounds().Dy()))
					}
				}
				tile := gfx.RenderHDDiagonalWallRGBA(dir, mask, v)
				scaled := scaleNN(tile, cell, cell)
				blit(sheet, scaled, x, y)
			}
		}
	}
	// Palette swatch strip (exact allowed colWall* tokens).
	sw := gfx.DiagWallPalette()
	sy := pad + rows*(cell+8) + 4
	for i, c := range sw {
		x := pad + i*28
		fillRectA(sheet, x, sy, 24, 24, c)
		fillRectA(sheet, x, sy, 24, 1, color.RGBA{0xF2, 0xEA, 0xD8, 0xFF})
	}
	return sheet
}

func tintRGBA(src *image.RGBA, r, g, b float64) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			c := src.RGBAAt(x, y)
			out.SetRGBA(x, y, color.RGBA{
				uint8(min(255, float64(c.R)*r)),
				uint8(min(255, float64(c.G)*g)),
				uint8(min(255, float64(c.B)*b)),
				c.A,
			})
		}
	}
	return out
}

func renderDiagIngameScene(grass, cobble *image.RGBA, tavern *image.RGBA, night bool) *image.RGBA {
	const w, h = 20, 12
	tm := makeProofTM(w, h)
	// Orthogonal castle wall along the north with a gatehouse.
	for x := 2; x <= 12; x++ {
		setTM(tm, x, 1, '#')
	}
	setTM(tm, 7, 1, '1')
	for y := 2; y <= 4; y++ {
		setTM(tm, 12, y, '#')
	}
	// Diagonal ramparts: '/' run and '\' run with free end caps, plus singles.
	for i := 0; i < 5; i++ {
		setTM(tm, 9+i, 10-i, '/')
	}
	for i := 0; i < 5; i++ {
		setTM(tm, 14+i, 4+i, '\\')
	}
	setTM(tm, 4, 3, '/')
	setTM(tm, 18, 2, '\\')

	scene := image.NewRGBA(image.Rect(0, 0, w*32, h*32))
	drawGroundByFn(scene, tm, func(x, y int) *image.RGBA {
		if y >= 8 && y <= 10 && x >= 1 && x <= 18 {
			return cobble
		}
		if x >= 1 && x <= 6 && y >= 5 && y <= 9 {
			return cobble
		}
		return grass
	})
	drawDiagStructure(scene, tm)

	// Building sprite (tavern, 188px display height) anchored on the plaza edge.
	if tavern != nil {
		sc := 188.0 / float64(tavern.Bounds().Dy())
		sw := int(math.Round(float64(tavern.Bounds().Dx()) * sc))
		sp := scaleNN(tavern, sw, 188)
		blit(scene, sp, 24, 9*32-188+58)
	}
	// 72px bald player next to the diagonal wall.
	bald := scaledAvatar(diagBaldSpec(), gfx.DirDown, 72)
	blitFoot(scene, bald, 13*32+16, 9*32+12)
	out := scene
	if night {
		out = tintRGBA(scene, 0.42, 0.53, 0.78)
	}
	return out
}

func renderDiagWallProof(outDir string) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	grass := loadPNG("internal/gfx/assets/tiles/grass.png")
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	tavern := loadPNG("internal/gfx/assets/sprites/buildings/tavern.png")

	// 1. Test map scene at 1x / 2x / 4x NN zoom.
	tm := makeDiagTestMap()
	scene1 := renderDiagTestScene(tm, grass, cobble)
	savePNG(filepath.Join(outDir, "diag_walls_1x.png"), scene1)
	savePNG(filepath.Join(outDir, "diag_walls_2x.png"), scaleNN(scene1, scene1.Bounds().Dx()*2, scene1.Bounds().Dy()*2))
	savePNG(filepath.Join(outDir, "diag_walls_4x.png"), scaleNN(scene1, scene1.Bounds().Dx()*4, scene1.Bounds().Dy()*4))

	// Close-up 6x crop of clean caps + straight run + apex transition.
	closeTM := makeProofTM(8, 5)
	for i := 0; i < 4; i++ {
		setTM(closeTM, 1+i, 3-i, '/')
	}
	for i := 0; i < 3; i++ {
		setTM(closeTM, 5+i, 1+i, '\\')
	}
	closeScene := renderDiagTestScene(closeTM, grass, cobble)
	savePNG(filepath.Join(outDir, "diag_caps_closeup_6x.png"), scaleNN(closeScene, closeScene.Bounds().Dx()*6, closeScene.Bounds().Dy()*6))

	// 2. Palette / QA sheet.
	qa := renderDiagPaletteQA(grass, cobble)
	savePNG(filepath.Join(outDir, "diag_palette_qa.png"), qa)

	// 3. 72px BALD scale sheets next to '/' and '\' diagonal walls.
	baldSlash := renderDiagScaleBaldScene(grass, cobble, true)
	baldBack := renderDiagScaleBaldScene(grass, cobble, false)
	baldSheet := sideBySide(baldSlash, baldBack, 12)
	savePNG(filepath.Join(outDir, "diag_scale_72px_bald.png"), baldSheet)
	savePNG(filepath.Join(outDir, "diag_scale_72px_bald_2x.png"), scaleNN(baldSheet, baldSheet.Bounds().Dx()*2, baldSheet.Bounds().Dy()*2))

	// 4. In-game-like day / night scene with building, gate, walls and 72px bald player.
	ingameDay := renderDiagIngameScene(grass, cobble, tavern, false)
	ingameNight := renderDiagIngameScene(grass, cobble, tavern, true)
	savePNG(filepath.Join(outDir, "diag_ingame_scene_day.png"), ingameDay)
	savePNG(filepath.Join(outDir, "diag_ingame_scene_night.png"), ingameNight)
	savePNG(filepath.Join(outDir, "diag_ingame_scene_day_2x.png"), scaleNN(ingameDay, ingameDay.Bounds().Dx()*2, ingameDay.Bounds().Dy()*2))
	ingameSheet := sideBySide(ingameDay, ingameNight, 12)
	savePNG(filepath.Join(outDir, "diag_ingame_scene_day_night.png"), ingameSheet)

	// 5. Automated palette/alpha QA report for the generated tiles.
	var report strings.Builder
	report.WriteString("diag-wall-d1 palette/alpha QA\n")
	report.WriteString(fmt.Sprintf("tiles_checked: %d\n", 2*4*4))
	allowed := map[color.RGBA]bool{{0, 0, 0, 0}: true}
	for _, c := range gfx.DiagWallPalette() {
		allowed[c] = true
	}
	bad := 0
	for _, dir := range []gfx.DiagDir{gfx.DiagDirSlash, gfx.DiagDirBackslash} {
		for _, mask := range []int{gfx.DiagRunA | gfx.DiagRunB, gfx.DiagRunA, gfx.DiagRunB, 0} {
			for v := 0; v < 4; v++ {
				im := gfx.RenderHDDiagonalWallRGBA(dir, mask, v)
				for y := 0; y < 32; y++ {
					for x := 0; x < 32; x++ {
						c := im.RGBAAt(x, y)
						if (c.A != 0 && c.A != 255) || !allowed[c] || (c.A == 255 && c.R == 0 && c.G == 0 && c.B == 0) {
							bad++
						}
					}
				}
			}
		}
	}
	report.WriteString(fmt.Sprintf("off_palette_or_semi_alpha_px: %d\n", bad))
	report.WriteString(fmt.Sprintf("palette_tokens: %d\n", len(gfx.DiagWallPalette())))
	if err := os.WriteFile(filepath.Join(outDir, "diag_palette_qa.txt"), []byte(report.String()), 0o644); err != nil {
		panic(err)
	}
	fmt.Print(report.String())
}
