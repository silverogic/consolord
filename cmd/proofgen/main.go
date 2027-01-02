// Command proofgen renders offline proof images for the HD wall autotiler,
// gatehouses, doorway swing frames, and building grounding shadows into proof/.
// Run from the repository root: go run ./cmd/proofgen
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
)

func loadPNG(path string) *image.RGBA {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}
	out := image.NewRGBA(im.Bounds())
	draw.Draw(out, im.Bounds(), im, image.Point{}, draw.Src)
	return out
}

func savePNG(path string, im *image.RGBA) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		panic(err)
	}
	fmt.Println("wrote", path)
}

// scaleNN nearest-neighbor scales src to w x h.
func scaleNN(src *image.RGBA, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	for y := 0; y < h; y++ {
		sy := sb.Min.Y + y*sb.Dy()/h
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sb.Dx()/w
			out.Set(x, y, src.At(sx, sy))
		}
	}
	return out
}

func blit(dst *image.RGBA, src *image.RGBA, x, y int) {
	draw.Draw(dst, image.Rect(x, y, x+src.Bounds().Dx(), y+src.Bounds().Dy()), src, src.Bounds().Min, draw.Over)
}

// hdBuildingHeight mirrors gfx's internal per-building display heights.
func hdBuildingHeight(id string) float64 {
	switch id {
	case "market":
		return 112
	case "cottage":
		return 156
	case "chapel":
		return 204
	case "watchtower":
		return 204
	default: // tavern, smithy, dock_warehouse
		return 188
	}
}

func main() {
	shadow := flag.Bool("shadow", false, "also render the time-of-day shadow sheet (opens a brief Ebiten preview window)")
	flag.Parse()
	outDir := "proof"
	args := flag.Args()
	if len(args) > 0 {
		outDir = args[0]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	if *shadow {
		assets, err := gfx.LoadAssets()
		if err != nil {
			panic(err)
		}
		if err := gfx.WriteShadowPreview(filepath.Join(outDir, "shadows_dayphases.png"), assets); err != nil {
			panic(err)
		}
		fmt.Println("wrote", filepath.Join(outDir, "shadows_dayphases.png"))
	}

	grass := loadPNG("internal/gfx/assets/tiles/grass.png")
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")

	// --- 1. Wall autotiler + gatehouses -------------------------------------
	rows := []string{
		"#######1########",
		"#..............#",
		"#..#...........#",
		"#..#...........#",
		"#..#...........#",
		"#..#...........>",
		"#..#########...#",
		"#..............#",
		"################",
	}
	th, tw := len(rows), len(rows[0])
	tm := &game.TileMap{Width: tw, Height: th, Tiles: make([][]rune, th), BaseTiles: make([][]rune, th)}
	for y, r := range rows {
		tm.Tiles[y] = []rune(r)
		tm.BaseTiles[y] = []rune(r)
	}
	wallScene := image.NewRGBA(image.Rect(0, 0, tw*32, th*32))
	draw.Draw(wallScene, wallScene.Bounds(), image.NewUniform(color.RGBA{0x2E, 0x46, 0x22, 0xFF}), image.Point{}, draw.Src)
	for y := 0; y < th; y++ {
		for x := 0; x < tw; x++ {
			ch := tm.Tiles[y][x]
			var tile *image.RGBA
			switch {
			case ch == '#':
				tile = gfx.RenderHDWallRGBA(gfx.WallConnMask(tm, x, y), (x+y)%4)
			case ch == '>':
				tile = gfx.RenderHDGateTileRGBA(false)
			case ch == '1':
				tile = gfx.RenderHDGateTileRGBA(true)
			case (x+y)%3 == 0:
				tile = cobble
			default:
				tile = grass
			}
			blit(wallScene, tile, x*32, y*32)
		}
	}
	// Zoomed 2x crop of the NW interior corner + T junction for seam inspection.
	zoom := scaleNN(wallScene, tw*64, th*64)
	savePNG(filepath.Join(outDir, "walls_gates.png"), wallScene)
	savePNG(filepath.Join(outDir, "walls_gates_zoom.png"), zoom)

	// --- 2. Doorway swing frames --------------------------------------------
	styles := []gfx.DoorStyle{gfx.DoorStyleTavern, gfx.DoorStyleChapel, gfx.DoorStyleArch}
	progs := []float64{0, 0.34, 0.67, 1.0}
	dw, dh, gap := gfx.HDDoorW, gfx.HDDoorH, 26
	canvasW := len(styles)*(dw+gap) + gap
	canvasH := len(progs)*(dh+gap) + gap + 8
	doors := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))
	draw.Draw(doors, doors.Bounds(), image.NewUniform(color.RGBA{0x24, 0x1E, 0x18, 0xFF}), image.Point{}, draw.Src)
	glows := map[gfx.DoorStyle]color.RGBA{
		gfx.DoorStyleTavern: {0xF5, 0xB8, 0x52, 0xFF},
		gfx.DoorStyleChapel: {0x9C, 0xD8, 0xF5, 0xFF},
		gfx.DoorStyleArch:   {0xE8, 0xDC, 0xC0, 0xFF},
	}
	wallTile := gfx.RenderHDWallRGBA(gfx.WallConnN|gfx.WallConnS, 0)
	for r, p := range progs {
		for c, st := range styles {
			d := gfx.RenderHDDoorRGBA(st, p, glows[st])
			x := gap + c*(dw+gap)
			y := gap + r*(dh+gap)
			// Stone wall backdrop strip behind each door
			for wy := 0; wy < dh+8; wy++ {
				for wx := 0; wx < dw; wx++ {
					doors.Set(x+wx, y-6+wy, wallTile.RGBAAt(wx%32, (wy+6)%32))
				}
			}
			blit(doors, d, x, y)
		}
	}
	savePNG(filepath.Join(outDir, "doors.png"), doors)

	// --- 3. Building grounding shadows ---------------------------------------
	ids := []string{"tavern", "chapel", "cottage", "market", "smithy", "watchtower", "dock_warehouse"}
	const groundY = 240
	var sprites []*image.RGBA
	var scales []float64
	maxW := 0
	for _, id := range ids {
		sp := loadPNG(filepath.Join("internal/gfx/assets/sprites/buildings", id+".png"))
		sc := hdBuildingHeight(id) / float64(sp.Bounds().Dy())
		sprites = append(sprites, sp)
		scales = append(scales, sc)
		w := int(math.Ceil(float64(sp.Bounds().Dx()) * sc))
		if w > maxW {
			maxW = w
		}
	}
	cellW := maxW + 60
	bld := image.NewRGBA(image.Rect(0, 0, cellW*len(ids)+40, 330))
	draw.Draw(bld, bld.Bounds(), image.NewUniform(color.RGBA{0x3A, 0x52, 0x2A, 0xFF}), image.Point{}, draw.Src)
	// cobble ground strip
	for y := groundY - 26; y < groundY+90; y++ {
		for x := 0; x < bld.Bounds().Dx(); x++ {
			bld.Set(x, y, cobble.At(x%256, y%256))
		}
	}
	for i, id := range ids {
		sp := sprites[i]
		sc := scales[i]
		sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
		cx := float64(40 + i*cellW + cellW/2)
		anchorX := 0.5
		if meta, ok := gfx.BuildingMetaFor(id); ok {
			anchorX = meta.DoorAnchorX
		}
		// footX = cx + (0.5-anchorX)*scaledW so doorway anchor lands like the game
		scaledW := sw * sc
		footX := cx + (0.5-anchorX)*scaledW

		shadow := gfx.BakeBuildingShadowRGBA(sp)
		shW := int(math.Ceil(float64(shadow.Bounds().Dx()) * sc))
		shH := int(math.Ceil(float64(shadow.Bounds().Dy()) * sc))
		shadowScaled := scaleNN(shadow, shW, shH)
		// shadow image px (i,j) == sprite px (i-padX, j); sprite top-left at footX-sw*ax*sc
		left := int(math.Round(footX - sw*anchorX*sc - float64(gfx.BuildingShadowPadX)*sc))
		top := int(math.Round(float64(groundY) - sh*sc))
		blit(bld, shadowScaled, left, top)

		sprScaled := scaleNN(sp, int(math.Ceil(sw*sc)), int(math.Ceil(sh*sc)))
		blit(bld, sprScaled, int(math.Round(footX-sw*anchorX*sc)), int(math.Round(float64(groundY)-sh*sc)))

		// Mark the metadata door anchor: gold tick at the sprite point that
		// aligns with the door tile (footX), plus a faint vertical guide.
		if meta, ok := gfx.BuildingMetaFor(id); ok {
			doorSpriteX := footX - sw*anchorX*sc + meta.DoorAnchorX*sw*sc
			for gy := int(math.Round(float64(groundY) - sh*sc)); gy < groundY; gy += 4 {
				bld.Set(int(math.Round(doorSpriteX)), gy, color.RGBA{0xF5, 0xC8, 0x5A, 0x90})
			}
			for mx := -4; mx <= 4; mx++ {
				bld.Set(int(math.Round(footX))+mx, groundY-1, color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
			}
		}
	}
	savePNG(filepath.Join(outDir, "buildings_grounding.png"), bld)

	// --- 4. HD building interiors -------------------------------------------
	// When rendering to a fresh proof folder, preserve the previous proof
	// images as the "before" reference so the sheet is self-contained.
	var beforeTavern, beforeChapel *image.RGBA
	if outDir != "proof" {
		for _, item := range []struct {
			src string
			dst string
			im  **image.RGBA
		}{
			{"proof/interiors_tavern.png", "before_interiors_tavern.png", &beforeTavern},
			{"proof/interiors_chapel.png", "before_interiors_chapel.png", &beforeChapel},
		} {
			if _, err := os.Stat(item.src); err == nil {
				im := loadPNG(item.src)
				savePNG(filepath.Join(outDir, item.dst), im)
				*item.im = im
			}
		}
	}
	tavernMap := interiorMap(game.TavernInteriorRows())
	chapelMap := interiorMap(game.ChapelInteriorRows())
	tavern := gfx.RenderHDInteriorFurnishedRGBA(tavernMap, game.ZoneTavern)
	chapel := gfx.RenderHDInteriorFurnishedRGBA(chapelMap, game.ZoneChapel)
	savePNG(filepath.Join(outDir, "interiors_tavern.png"), tavern)
	savePNG(filepath.Join(outDir, "interiors_chapel.png"), chapel)
	// Side-by-side sheet.
	pad := 16
	sheet := sideBySide(tavern, chapel, pad)
	savePNG(filepath.Join(outDir, "interiors.png"), sheet)

	// Before/after comparison sheet (2x2).
	if beforeTavern != nil && beforeChapel != nil {
		ba := sideBySide(beforeTavern, beforeChapel, pad)
		afterRow := sideBySide(tavern, chapel, pad)
		comb := image.NewRGBA(image.Rect(0, 0, ba.Bounds().Dx(), ba.Bounds().Dy()+afterRow.Bounds().Dy()+pad))
		draw.Draw(comb, comb.Bounds(), image.NewUniform(color.RGBA{0x18, 0x14, 0x10, 0xFF}), image.Point{}, draw.Src)
		blit(comb, ba, 0, 0)
		blit(comb, afterRow, 0, ba.Bounds().Dy()+pad)
		savePNG(filepath.Join(outDir, "interiors_before_after.png"), comb)
	}

	// Composite scenes with the player character layered against furniture.
	playerImg := loadPNG("internal/gfx/assets/sprites/classes/knight.png")
	propSprites := map[string]*image.RGBA{}
	player := func(tx, ty int) *proofPlayer { return &proofPlayer{tileX: tx, tileY: ty, sprite: playerImg} }
	tavernFront := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(10, 6))
	chapelAltar := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(11, 2))
	savePNG(filepath.Join(outDir, "composite_player_tavern.png"), tavernFront)
	savePNG(filepath.Join(outDir, "composite_player_chapel.png"), chapelAltar)

	// Layering sheets: same room with the player behind vs in front of furniture.
	tavernBehind := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(10, 4))
	tavernInFront := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(10, 6))
	savePNG(filepath.Join(outDir, "layering_tavern.png"), sideBySide(tavernBehind, tavernInFront, pad))

	chapelBehind := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(5, 3))
	chapelInFront := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(5, 7))
	savePNG(filepath.Join(outDir, "layering_chapel.png"), sideBySide(chapelBehind, chapelInFront, pad))
}

type proofPlayer struct {
	tileX, tileY int
	sprite       *image.RGBA
}

type proofLayer struct {
	sp      *image.RGBA
	footX   float64
	footY   float64
	anchorX float64
}

func sideBySide(a, b *image.RGBA, pad int) *image.RGBA {
	sheet := image.NewRGBA(image.Rect(0, 0, a.Bounds().Dx()+b.Bounds().Dx()+pad*3, a.Bounds().Dy()+pad*2))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x18, 0x14, 0x10, 0xFF}), image.Point{}, draw.Src)
	blit(sheet, a, pad, pad)
	blit(sheet, b, pad+a.Bounds().Dx()+pad, pad)
	return sheet
}

// renderProofInterior replicates the live explore Y-sort: baked interior shell
// first, then props + player ordered by HD foot baseline (FootY).
func renderProofInterior(tm *game.TileMap, zone game.ZoneType, propCache map[string]*image.RGBA, p *proofPlayer) *image.RGBA {
	img := gfx.RenderHDInteriorRGBA(tm, zone)
	var layers []proofLayer
	if p != nil && p.sprite != nil {
		ph := 72.0
		pw := int(math.Round(float64(p.sprite.Bounds().Dx()) * ph / float64(p.sprite.Bounds().Dy())))
		ps := scaleNN(p.sprite, pw, int(ph))
		layers = append(layers, proofLayer{
			sp:      ps,
			footX:   float64(p.tileX*32 + 16),
			footY:   float64(p.tileY*32 + 30),
			anchorX: 0.5,
		})
	}
	for _, prop := range gfx.InteriorProps(tm, zone) {
		sp := propCache[prop.ID]
		if sp == nil {
			sp = loadPNG(filepath.Join("internal/gfx/assets/sprites/props", prop.ID+".png"))
			propCache[prop.ID] = sp
		}
		h := int(math.Round(prop.TargetH))
		w := int(math.Round(float64(sp.Bounds().Dx()) * prop.TargetH / float64(sp.Bounds().Dy())))
		ax := prop.AnchorX
		if ax <= 0 {
			ax = 0.5
		}
		layers = append(layers, proofLayer{
			sp: scaleNN(sp, w, h), footX: prop.FootX, footY: prop.FootY, anchorX: ax,
		})
	}
	sort.SliceStable(layers, func(i, j int) bool { return layers[i].footY < layers[j].footY })
	for _, l := range layers {
		x0 := int(math.Round(l.footX - float64(l.sp.Bounds().Dx())*l.anchorX))
		y0 := int(math.Round(l.footY - float64(l.sp.Bounds().Dy())))
		blit(img, l.sp, x0, y0)
	}
	return img
}

// interiorMap parses ASCII interior rows into a TileMap for proof rendering.
func interiorMap(rows []string) *game.TileMap {
	th := len(rows)
	tw := len([]rune(rows[0]))
	tm := &game.TileMap{Width: tw, Height: th, Tiles: make([][]rune, th), BaseTiles: make([][]rune, th)}
	for y, r := range rows {
		runes := []rune(r)
		tm.Tiles[y] = runes
		tm.BaseTiles[y] = append([]rune(nil), runes...)
	}
	return tm
}
