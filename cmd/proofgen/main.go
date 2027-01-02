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

	"github.com/silverogic/consolord/internal/data"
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

	// --- 1. Wall autotiler + gatehouses (horizontal, vertical, corners, T-junction, pillar) ---
	rows := []string{
		"#######1########",
		"#..............#",
		"#..#.....#..##.#",
		"#..#........##.#",
		"#..#...........#",
		"#..#...........>",
		"#..#########...#",
		"#......#.......#",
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
				tile = gfx.RenderHDWallWithCornersRGBA(gfx.WallConnMask(tm, x, y), gfx.WallDiagMask(tm, x, y), (x+y)%4)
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
			// Mirror RenderHDTilemapGPU wall ground contact shadow onto walkable ground
			if ch != '#' && ch != '>' && ch != '1' {
				if y > 0 && tm.BaseAt(x, y-1) == '#' {
					draw.Draw(wallScene, image.Rect(x*32, y*32, (x+1)*32, y*32+2), image.NewUniform(color.RGBA{0x14, 0x0E, 0x0A, 0x6E}), image.Point{}, draw.Over)
					draw.Draw(wallScene, image.Rect(x*32, y*32+2, (x+1)*32, y*32+5), image.NewUniform(color.RGBA{0x14, 0x0E, 0x0A, 0x3C}), image.Point{}, draw.Over)
					draw.Draw(wallScene, image.Rect(x*32, y*32+5, (x+1)*32, y*32+8), image.NewUniform(color.RGBA{0x14, 0x0E, 0x0A, 0x1A}), image.Point{}, draw.Over)
				}
				if x > 0 && tm.BaseAt(x-1, y) == '#' {
					draw.Draw(wallScene, image.Rect(x*32, y*32, x*32+2, (y+1)*32), image.NewUniform(color.RGBA{0x14, 0x0E, 0x0A, 0x48}), image.Point{}, draw.Over)
					draw.Draw(wallScene, image.Rect(x*32+2, y*32, x*32+4, (y+1)*32), image.NewUniform(color.RGBA{0x14, 0x0E, 0x0A, 0x1E}), image.Point{}, draw.Over)
				}
			}
		}
	}
	// Zoomed 2x view for pixel-level seam inspection.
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
	wallTile := gfx.RenderHDWallRGBA(gfx.WallConnE|gfx.WallConnW, 0)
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
	bld := image.NewRGBA(image.Rect(0, 0, cellW*len(ids)+40, 310))
	gb := grass.Bounds()
	cb := cobble.Bounds()
	for y := 0; y < bld.Bounds().Dy(); y++ {
		for x := 0; x < bld.Bounds().Dx(); x++ {
			if y >= groundY-28 {
				bld.Set(x, y, cobble.At(x%cb.Dx(), y%cb.Dy()))
			} else {
				bld.Set(x, y, grass.At(x%gb.Dx(), y%gb.Dy()))
			}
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

	// --- 4. Unified Wall + Door + Building Grounding Preview Sheet ----------
	// Combines 2x wall/corner/gate sheet, 2x door swing sheet, 2x Tavern & Chapel
	// closed-vs-open facade closeups, and all 7 grounded buildings in proof/wall_door_preview.png.
	doors2x := scaleNN(doors, doors.Bounds().Dx()*2, doors.Bounds().Dy()*2)

	// Build 2x Tavern & Chapel closed vs open facade comparison strip (fits beside doors2x)
	makeDoorCloseup := func(idx int, openP float64) *image.RGBA {
		id := ids[idx]
		sp := sprites[idx]
		sc := scales[idx]
		sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
		anchorX := 0.5
		style := gfx.DoorStyleArch
		if meta, ok := gfx.BuildingMetaFor(id); ok {
			anchorX = meta.DoorAnchorX
			style = meta.DoorStyle
		}
		cw, ch := 160, 150
		panel := image.NewRGBA(image.Rect(0, 0, cw, ch))
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				if y >= ch-38 {
					panel.Set(x, y, cobble.At(x%cb.Dx(), y%cb.Dy()))
				} else {
					panel.Set(x, y, grass.At(x%gb.Dx(), y%gb.Dy()))
				}
			}
		}
		footX := float64(cw) / 2.0
		gY := ch - 18
		shadow := gfx.BakeBuildingShadowRGBA(sp)
		shadowScaled := scaleNN(shadow, int(math.Ceil(float64(shadow.Bounds().Dx())*sc)), int(math.Ceil(float64(shadow.Bounds().Dy())*sc)))
		blit(panel, shadowScaled, int(math.Round(footX-sw*anchorX*sc-float64(gfx.BuildingShadowPadX)*sc)), int(math.Round(float64(gY)-sh*sc)))
		sprScaled := scaleNN(sp, int(math.Ceil(sw*sc)), int(math.Ceil(sh*sc)))
		blit(panel, sprScaled, int(math.Round(footX-sw*anchorX*sc)), int(math.Round(float64(gY)-sh*sc)))
		if openP >= 0 {
			dImg := gfx.RenderHDDoorRGBA(style, openP, glows[style])
			blit(panel, dImg, int(math.Round(footX-float64(dImg.Bounds().Dx())/2)), gY+1-dImg.Bounds().Dy())
		}
		return scaleNN(panel, cw*2, ch*2)
	}
	tavClosed := makeDoorCloseup(0, 0.0)
	tavOpen := makeDoorCloseup(0, 0.92)
	chpClosed := makeDoorCloseup(1, 0.0)
	chpOpen := makeDoorCloseup(1, 0.92)

	const pPad = 18
	closeupW := tavClosed.Bounds().Dx()*2 + pPad
	closeupH := tavClosed.Bounds().Dy()*2 + pPad
	topH := max(max(zoom.Bounds().Dy(), doors2x.Bounds().Dy()), closeupH)
	topW := zoom.Bounds().Dx() + pPad + doors2x.Bounds().Dx() + pPad + closeupW
	previewW := max(topW+pPad*2, bld.Bounds().Dx()+pPad*2)
	previewH := pPad + topH + pPad + bld.Bounds().Dy() + pPad
	preview := image.NewRGBA(image.Rect(0, 0, previewW, previewH))
	draw.Draw(preview, preview.Bounds(), image.NewUniform(color.RGBA{0x18, 0x14, 0x11, 0xFF}), image.Point{}, draw.Src)

	blit(preview, zoom, pPad, pPad)
	doorsX := pPad + zoom.Bounds().Dx() + pPad
	blit(preview, doors2x, doorsX, pPad)
	cuX := doorsX + doors2x.Bounds().Dx() + pPad
	blit(preview, tavClosed, cuX, pPad)
	blit(preview, tavOpen, cuX+tavClosed.Bounds().Dx()+pPad, pPad)
	blit(preview, chpClosed, cuX, pPad+tavClosed.Bounds().Dy()+pPad)
	blit(preview, chpOpen, cuX+chpClosed.Bounds().Dx()+pPad, pPad+tavClosed.Bounds().Dy()+pPad)

	// Bottom row: all 7 grounded buildings (with Tavern & Chapel doors wide open)
	bldOpen := image.NewRGBA(bld.Bounds())
	draw.Draw(bldOpen, bldOpen.Bounds(), bld, bld.Bounds().Min, draw.Src)
	for i, id := range ids {
		if id != "tavern" && id != "chapel" {
			continue
		}
		sp := sprites[i]
		sc := scales[i]
		sw := float64(sp.Bounds().Dx())
		cx := float64(40 + i*cellW + cellW/2)
		anchorX := 0.5
		style := gfx.DoorStyleArch
		if meta, ok := gfx.BuildingMetaFor(id); ok {
			anchorX = meta.DoorAnchorX
			style = meta.DoorStyle
		}
		footX := cx + (0.5-anchorX)*sw*sc
		dOpen := gfx.RenderHDDoorRGBA(style, 0.92, glows[style])
		blit(bldOpen, dOpen, int(math.Round(footX-float64(dOpen.Bounds().Dx())/2)), groundY+1-dOpen.Bounds().Dy())
	}
	blit(preview, bldOpen, pPad, pPad+topH+pPad)
	savePNG(filepath.Join(outDir, "wall_door_preview.png"), preview)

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
	tavernFront := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(13, 7))
	tavernBedroom := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(30, 6))
	chapelSteps := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(14, 6))
	savePNG(filepath.Join(outDir, "composite_player_tavern.png"), tavernFront)
	savePNG(filepath.Join(outDir, "composite_player_tavern_bedroom.png"), tavernBedroom)
	savePNG(filepath.Join(outDir, "composite_player_chapel.png"), chapelSteps)

	// Owner validation rule: always include a bald character (HairStyle "bald",
	// Headgear "none") in proof cuts so silhouette and face visibility are
	// checked without hair/hat coverage.
	baldSpec := data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Beard: "none", HairStyle: "bald", Headgear: "none",
		Skin: "warm", Outfit: "miller_tunic",
	}
	baldSprite := gfx.RenderAvatarStillRGBA(baldSpec, gfx.DirDown)
	if baldSprite == nil {
		panic("failed to render bald validation avatar")
	}
	savePNG(filepath.Join(outDir, "bald_idle_down.png"), baldSprite)
	chapelBald := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, &proofPlayer{tileX: 14, tileY: 6, sprite: baldSprite})
	savePNG(filepath.Join(outDir, "composite_player_chapel_bald.png"), chapelBald)
	// Four-direction bald sheet against the dark proof matte for silhouette checks.
	baldSheet := image.NewRGBA(image.Rect(0, 0, 4*128+pad*5, 160+pad*2))
	draw.Draw(baldSheet, baldSheet.Bounds(), image.NewUniform(color.RGBA{0x18, 0x14, 0x10, 0xFF}), image.Point{}, draw.Src)
	for i, dir := range []gfx.FacingDir{gfx.DirDown, gfx.DirLeft, gfx.DirRight, gfx.DirUp} {
		still := gfx.RenderAvatarStillRGBA(baldSpec, dir)
		if still == nil {
			panic("failed to render bald validation avatar direction")
		}
		blit(baldSheet, still, pad+i*(128+pad), pad)
	}
	savePNG(filepath.Join(outDir, "bald_character_sheet.png"), baldSheet)

	// Layering sheets: same room with the player behind vs in front of furniture.
	tavernBehind := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(13, 5))
	tavernInFront := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(13, 7))
	savePNG(filepath.Join(outDir, "layering_tavern.png"), sideBySide(tavernBehind, tavernInFront, pad))

	chapelBehind := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(10, 8))
	chapelInFront := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(10, 10))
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
