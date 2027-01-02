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
	regen := flag.Bool("buildings", false, "regenerate procedural building sprites into internal/gfx/assets/sprites/buildings/")
	variants := flag.Bool("bvariants", false, "regenerate city facade variant sprites (<city>_<id>.png) into internal/gfx/assets/sprites/buildings/")
	before := flag.String("bcompare", "", "directory with 'before' building PNGs; renders <out>/buildings_p1_compare.png")
	citySheet := flag.Bool("bcities", false, "render <out>/buildings_cities.png (4 cities x 7 buildings facade sheet)")
	nightSheet := flag.Bool("bnight", false, "render <out>/buildings_night.png (day vs night window/forge/smoke/sign FX proof)")
	bench := flag.Bool("bench", false, "render only the Alderbury town bench proof sheets into the output dir (e.g. -bench proof/town-bench)")
	batlas := flag.Bool("batlas", false, "rebake the building material/detail stamp atlas PNG into internal/gfx/assets/building_parts/atlas.png")
	bquality := flag.Bool("bquality", false, "render R1 house-quality proof sheets + metrics into the output dir and exit (e.g. -bquality proof/house-quality-r1)")
	beforeDir := flag.String("bbefore", "", "directory with pre-R1 building PNGs for r1_roof_before_after.png")
	bmeta := flag.Bool("bmeta", false, "regenerate internal/gfx/building_proto_meta.go from measured prototype anchors and exit")
	diagwall := flag.Bool("diagwall", false, "render D1 diagonal wall proof sheets into the output dir and exit")
	mapvariety := flag.Bool("mapvariety", false, "render full-map variety proof sheets (current maps) into the output dir and exit")
	npcp2 := flag.Bool("npcp2", false, "render NPC P2 multi-NPC town/interior/schedule/facility proofs into outDir and exit")
	tavernbar := flag.Bool("tavernbar", false, "render the tavern-bar rework proofs (before/after, U counter, kegs/mugs, bald day/night, dialogue) into outDir and exit")
	refscenes := flag.Bool("refscenes", false, "render the Blood-port reference scenes (town day/night, tavern, chapel) + sidecars into outDir and exit")
	flag.Parse()
	outDir := "proof"
	args := flag.Args()
	if len(args) > 0 {
		outDir = args[0]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	if *batlas {
		raw, err := gfx.BuildBuildingStampAtlasPNG()
		if err != nil {
			panic(err)
		}
		p := "internal/gfx/assets/building_parts/atlas.png"
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			panic(err)
		}
		fmt.Println("wrote", p, len(raw), "bytes")
		savePNG(filepath.Join(outDir, "atlas_preview.png"), gfx.RenderBuildingStampAtlasPreview())
	}
	if *regen {
		for _, id := range gfx.BuildingArtIDs() {
			im := gfx.RenderBuildingArt(id)
			if im == nil {
				continue
			}
			p := filepath.Join("internal/gfx/assets/sprites/buildings", id+".png")
			savePNG(p, im)
		}
	}
	if *variants {
		for _, city := range gfx.ProtoBuildingCities() {
			for _, id := range gfx.BuildingArtIDs() {
				for v := 0; v < gfx.BuildingVariantCount(id); v++ {
					if v == 0 && city == "alderbury" {
						continue // base PNG written by -buildings
					}
					im := gfx.RenderBuildingArtVariant(id, city, v)
					if im == nil {
						continue
					}
					p := filepath.Join("internal/gfx/assets/sprites/buildings", gfx.BuildingAssetKey(city, id, v)+".png")
					savePNG(p, im)
				}
			}
		}
	}
	if *citySheet {
		renderCitySheet(filepath.Join(outDir, "buildings_cities.png"))
	}
	if *nightSheet {
		renderNightSheet(filepath.Join(outDir, "buildings_night.png"))
	}
	if *before != "" {
		renderBuildingCompare(filepath.Join(outDir, "buildings_p1_compare.png"), *before)
	}
	if *npcp2 {
		if err := renderNpcP2Proofs(outDir); err != nil {
			panic(err)
		}
		return
	}
	if *tavernbar {
		if err := renderTavernBarProofs(outDir); err != nil {
			panic(err)
		}
		return
	}
	if *refscenes {
		if err := renderRefScenes(outDir); err != nil {
			panic(err)
		}
		return
	}
	if *bench {
		if err := renderAlderburyBenchProof(outDir); err != nil {
			panic(err)
		}
		return
	}
	if *diagwall {
		renderDiagWallProof(outDir)
		return
	}
	if *mapvariety {
		if err := renderMapVarietyFull(outDir); err != nil {
			panic(err)
		}
		return
	}
	if *bmeta {
		generateProtoMetaGo("internal/gfx/building_proto_meta.go")
		return
	}
	if *bquality {
		renderQualityProofs(outDir, *beforeDir)
		return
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
	playerImg := gfx.RenderAvatarStillRGBA(gfx.DefaultClassAvatar("knight", "warm", "calm", "", "brown").Appearance(), gfx.DirDown)
	propSprites := map[string]*image.RGBA{}
	player := func(tx, ty int) *proofPlayer { return &proofPlayer{tileX: tx, tileY: ty, sprite: playerImg} }
	tavernFront := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(13, 8))
	tavernBedroom := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(30, 6))
	chapelSteps := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(14, 6))
	chapelFront := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(14, 8))
	chapelBehindBishop := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(14, 3))
	savePNG(filepath.Join(outDir, "composite_player_tavern.png"), tavernFront)
	savePNG(filepath.Join(outDir, "composite_player_tavern_bedroom.png"), tavernBedroom)
	savePNG(filepath.Join(outDir, "composite_player_chapel.png"), chapelSteps)
	savePNG(filepath.Join(outDir, "composite_player_chapel_front.png"), chapelFront)
	// Chapel P1: bishop on the dais behind the pulpit; player behind vs in front
	// proves the elevation/Y-sort occlusion order (bishop 146 < pulpit 190 < player).
	savePNG(filepath.Join(outDir, "layering_chapel_bishop.png"), sideBySide(chapelBehindBishop, chapelSteps, pad))
	// Bishop actor sheet (240px and 4x) + generated ScreenChapel portrait.
	// Row 1 = bishop preset (white robe + mitre), Row 2 = bald validation cut
	// (no hair, no beard, no headgear) per the owner rule.
	renderChapelBishopSheet(filepath.Join(outDir, "chapel_bishop_sheet_240.png"), 192, 240)
	renderChapelBishopSheet(filepath.Join(outDir, "chapel_bishop_sheet_4x.png"), 512, 640)
	savePNG(filepath.Join(outDir, "chapel_bishop_portrait.png"), gfx.RenderChapelBishopPortraitRGBA())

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
	savePNG(filepath.Join(outDir, "composite_player_chapel_bald_front.png"), renderProofInterior(chapelMap, game.ZoneChapel, propSprites, &proofPlayer{tileX: 14, tileY: 8, sprite: baldSprite}))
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
	tavernBehind := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(13, 4))
	tavernInFront := renderProofInterior(tavernMap, game.ZoneTavern, propSprites, player(13, 8))
	savePNG(filepath.Join(outDir, "layering_tavern.png"), sideBySide(tavernBehind, tavernInFront, pad))

	chapelBehind := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(10, 8))
	chapelInFront := renderProofInterior(chapelMap, game.ZoneChapel, propSprites, player(10, 10))
	savePNG(filepath.Join(outDir, "layering_chapel.png"), sideBySide(chapelBehind, chapelInFront, pad))

	// Sit P1 proofs: seated 4 directions (incl. bald), gear matrix, transition
	// strip, chair layer breakdown and full tavern Y-sort scene.
	renderSitP1Proof(outDir)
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
	layer   int
	player  bool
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
			layer:   0,
			player:  true,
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
			sp: scaleNN(sp, w, h), footX: prop.FootX, footY: prop.FootY, anchorX: ax, layer: prop.Layer,
		})
	}
	// Chapel P1: bishop actor on the dais (marker B), elevated by
	// ChapelBishopElevationPx and Y-sorted with props/player exactly like the
	// live explore drawList.
	if zone == game.ZoneChapel {
		if place, ok := gfx.ChapelBishopAt(tm); ok {
			if bsp := gfx.ChapelBishopStillRGBA(gfx.DirDown); bsp != nil {
				h := gfx.ChapelBishopTargetH
				w := int(math.Round(float64(bsp.Bounds().Dx()) * h / float64(bsp.Bounds().Dy())))
				layers = append(layers, proofLayer{
					sp: scaleNN(bsp, w, int(math.Round(h))), footX: place.FootX, footY: place.GroundY, anchorX: 0.5,
				})
			}
		}
	}
	sort.SliceStable(layers, func(i, j int) bool {
		if layers[i].footY != layers[j].footY {
			return layers[i].footY < layers[j].footY
		}
		return layers[i].layer < layers[j].layer
	})
	for _, l := range layers {
		x0 := int(math.Round(l.footX - float64(l.sp.Bounds().Dx())*l.anchorX))
		y0 := int(math.Round(l.footY - float64(l.sp.Bounds().Dy())))
		if l.player {
			// Mirror live bob: -4 screen px shift (box bottom 4 px below groundY).
			y0 += 4
		}
		blit(img, l.sp, x0, y0)
	}
	return img
}

// drawBldCell renders one building variant (sprite + baked ground shadow +
// door-anchor guide + optional closed HD door FX) into dst at column ox.
// axPos is the screen x where the metadata door anchor lands; the cell must
// be at least scaledW+90 wide. Returns nothing.
func drawBldCell(dst *image.RGBA, ox, groundY int, sp *image.RGBA, id string, doorFX bool, cobble *image.RGBA, cellW int) {
	meta, _ := gfx.BuildingMetaFor(id)
	ax := meta.DoorAnchorX
	sc := hdBuildingHeight(id) / float64(sp.Bounds().Dy())
	sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
	scaledW := sw * sc
	// Anchor the door point so the sprite is centred inside the cell.
	axPos := float64(ox) + float64(cellW)/2 + (ax-0.5)*scaledW
	footX := axPos

	// Ground strip.
	for y := groundY - 20; y < groundY+40 && y < dst.Bounds().Dy(); y++ {
		for x := ox; x < ox+cellW && x < dst.Bounds().Dx(); x++ {
			if y >= 0 {
				dst.Set(x, y, cobble.At(x%256, y%256))
			}
		}
	}

	shadow := gfx.BakeBuildingShadowRGBA(sp)
	shW := int(math.Ceil(float64(shadow.Bounds().Dx()) * sc))
	shH := int(math.Ceil(float64(shadow.Bounds().Dy()) * sc))
	shadowScaled := scaleNN(shadow, shW, shH)
	left := int(math.Round(footX - (sw*ax+float64(gfx.BuildingShadowPadX))*sc))
	top := int(math.Round(float64(groundY) - sh*sc))
	blit(dst, shadowScaled, left, top)

	sprScaled := scaleNN(sp, int(math.Ceil(sw*sc)), int(math.Ceil(sh*sc)))
	blit(dst, sprScaled, int(math.Round(footX-sw*ax*sc)), int(math.Round(float64(groundY)-sh*sc)))

	// Door-anchor guide: gold tick at the anchor column on the ground line.
	for mx := -4; mx <= 4; mx++ {
		x := int(math.Round(footX)) + mx
		if x >= 0 && x < dst.Bounds().Dx() {
			dst.Set(x, groundY-1, color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
		}
	}
	for gy := int(math.Round(float64(groundY) - sh*sc)); gy < groundY; gy += 5 {
		x := int(math.Round(footX))
		if gy >= 0 && gy < dst.Bounds().Dy() && x >= 0 && x < dst.Bounds().Dx() {
			dst.Set(x, gy, color.RGBA{0xF5, 0xC8, 0x5A, 0x80})
		}
	}

	// Closed HD door FX at the door tile, exactly as the game draws it.
	if doorFX {
		glows := map[gfx.DoorStyle]color.RGBA{
			gfx.DoorStyleTavern: {0xF5, 0xB8, 0x52, 0xFF},
			gfx.DoorStyleChapel: {0x9C, 0xD8, 0xF5, 0xFF},
			gfx.DoorStyleArch:   {0xE8, 0xDC, 0xC0, 0xFF},
		}
		style := meta.DoorStyle
		if style == "" {
			style = gfx.DoorStyleArch
		}
		d := gfx.RenderHDDoorRGBA(style, 0, glows[style])
		dw, dh := float64(d.Bounds().Dx()), float64(d.Bounds().Dy())
		dx := int(math.Round(footX - dw/2))
		dy := groundY + 4 - int(dh)
		blit(dst, d, dx, dy)
	}
}

// renderBuildingCompare writes a before/after proof sheet for the
// procedurally redrawn buildings: old PNG (left) vs new art (right), each
// with baked ground shadow, door-anchor guide and the closed HD door FX.
func renderBuildingCompare(path, beforeDir string) {
	ids := gfx.BuildingArtIDs()
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")

	// Per-building cell width = widest scaled sprite + margins.
	cellW := map[string]int{}
	rowH := map[string]int{}
	maxCW := 0
	for _, id := range ids {
		before := loadPNG(filepath.Join(beforeDir, id+".png"))
		after := gfx.RenderBuildingArt(id)
		w := 0
		for _, sp := range []*image.RGBA{before, after} {
			sc := hdBuildingHeight(id) / float64(sp.Bounds().Dy())
			if int(math.Ceil(float64(sp.Bounds().Dx())*sc))+100 > w {
				w = int(math.Ceil(float64(sp.Bounds().Dx())*sc)) + 100
			}
		}
		cellW[id] = w
		rowH[id] = int(hdBuildingHeight(id)) + 70
		if w > maxCW {
			maxCW = w
		}
	}

	canvasW := maxCW*2 + 60
	canvasH := 20
	for _, id := range ids {
		canvasH += rowH[id] + 10
	}
	sheet := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x3A, 0x52, 0x2A, 0xFF}), image.Point{}, draw.Src)

	y := 10
	for _, id := range ids {
		rowTop := y
		groundY := rowTop + int(hdBuildingHeight(id)) + 34
		cw := cellW[id]
		// Column headers: coloured ticks (before = clay red, after = moss green).
		for x := 30; x < 30+cw; x++ {
			for yy := rowTop; yy < rowTop+4 && yy < canvasH; yy++ {
				sheet.Set(x, yy, color.RGBA{0x8A, 0x4A, 0x3C, 0xFF})
			}
		}
		for x := 30 + cw + 20; x < 30+cw*2+20 && x < canvasW; x++ {
			for yy := rowTop; yy < rowTop+4 && yy < canvasH; yy++ {
				sheet.Set(x, yy, color.RGBA{0x3C, 0x7A, 0x4A, 0xFF})
			}
		}

		before := loadPNG(filepath.Join(beforeDir, id+".png"))
		after := gfx.RenderBuildingArt(id)
		drawBldCell(sheet, 30, groundY, before, id, true, cobble, cw)
		drawBldCell(sheet, 30+cw+20, groundY, after, id, true, cobble, cw)
		y += rowH[id] + 10
	}
	savePNG(path, sheet)
}

// ---------------------------------------------------------------------------
// P4/P5 proof sheets: city facade comparison + night state FX.
// ---------------------------------------------------------------------------

// blendPx alpha-composites c over dst at (x,y) (src-over, opaque dst).
func blendPx(dst *image.RGBA, x, y int, c color.RGBA) {
	b := dst.Bounds()
	if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
		return
	}
	d := dst.RGBAAt(x, y)
	a := int(c.A)
	ia := 255 - a
	dst.SetRGBA(x, y, color.RGBA{
		uint8((int(c.R)*a + int(d.R)*ia + 127) / 255),
		uint8((int(c.G)*a + int(d.G)*ia + 127) / 255),
		uint8((int(c.B)*a + int(d.B)*ia + 127) / 255),
		255,
	})
}

func fillCircleA(dst *image.RGBA, cx, cy, r float64, c color.RGBA) {
	for y := int(cy - r); y <= int(cy+r); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			if dx*dx+dy*dy <= r*r {
				blendPx(dst, x, y, c)
			}
		}
	}
}

func fillRectA(dst *image.RGBA, x, y, w, h int, c color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			blendPx(dst, xx, yy, c)
		}
	}
}

// spritePlacement returns the on-sheet top-left for a building sprite drawn
// with the same anchor rule the game uses (footX = door-tile anchor column).
func spritePlacement(sp *image.RGBA, id string, footX, groundY float64) (left, top float64) {
	meta, _ := gfx.BuildingMetaFor(id)
	sc := hdBuildingHeight(id) / float64(sp.Bounds().Dy())
	sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
	return footX - sw*meta.DoorAnchorX*sc, groundY - sh*sc
}

// drawProofGlow approximates gfx.drawGlow on an image.RGBA: concentric warm
// circles with falling alpha.
func drawProofGlow(dst *image.RGBA, cx, cy float64, tick int, dark bool) {
	a := 6
	if dark {
		a = 15
	}
	for i := 1; i <= 6; i++ {
		r := float64(i) * 4.2
		fillCircleA(dst, cx, cy, r, color.RGBA{uint8(a), uint8(a * 2 / 3), uint8(a / 4), uint8(a * 2)})
	}
}

// proofNightFX mirrors App.buildingStateFX + lightWindows for the night
// proof sheet: lit window panes + glow, chimney smoke, forge fire and the
// tavern sign lamp, all anchored via building_meta.go.
func proofNightFX(dst *image.RGBA, id string, left, top, w, h float64, tick int) {
	m, ok := gfx.BuildingMetaFor(id)
	if !ok {
		return
	}
	pt := func(p gfx.WindowPoint) (float64, float64) {
		return left + p.U*w, top + p.V*h
	}
	for _, p := range m.WindowPoints {
		cx, cy := pt(p)
		pw, ph := p.W*w, p.H*h
		if pw <= 0 {
			pw = w * 0.07
		}
		if ph <= 0 {
			ph = h * 0.09
		}
		fillRectA(dst, int(cx-pw/2), int(cy-ph/2), int(pw), int(ph), color.RGBA{0xF2, 0xB4, 0x5C, 190})
		drawProofGlow(dst, cx, cy, tick, true)
	}
	for _, s := range m.SmokePoints {
		sx, sy := pt(s)
		for i := 0; i < 3; i++ {
			age := (tick/5 + i*11) % 33
			px := sx + math.Sin(float64(age)*0.45+float64(i)*2.1)*5 + float64(age)*0.35
			py := sy - 4 - float64(age)*1.15
			r := 2.5 + float64(age)*0.22
			alpha := uint8(max(0, 96-age*3))
			fillCircleA(dst, px, py, r, color.RGBA{150, 138, 124, alpha})
		}
	}
	if m.ForgeGlow != nil {
		fx, fy := pt(*m.ForgeGlow)
		fillCircleA(dst, fx, fy, 15, color.RGBA{255, 130, 46, 90})
		fillCircleA(dst, fx, fy, 8, color.RGBA{255, 196, 92, 140})
	}
	if m.SignGlow != nil {
		sx, sy := pt(*m.SignGlow)
		fillCircleA(dst, sx, sy, 9, color.RGBA{255, 186, 92, 46})
		fillCircleA(dst, sx, sy, 4.5, color.RGBA{255, 220, 140, 70})
	}
}

// tintBuilding returns a copy of sp with RGB scaled by (r,g,b) — mirrors the
// game's night ColorScale(.48,.59,.81) on the facade.
func tintBuilding(sp *image.RGBA, r, g, b float64) *image.RGBA {
	out := image.NewRGBA(sp.Bounds())
	for y := 0; y < sp.Bounds().Dy(); y++ {
		for x := 0; x < sp.Bounds().Dx(); x++ {
			c := sp.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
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

// renderCitySheet writes buildings_cities.png: rows are cities
// (alderbury base + the three P4 variants), columns the seven buildings,
// each on a cobble strip with the door-anchor tick.
func renderCitySheet(path string) {
	ids := gfx.BuildingArtIDs()
	cities := append([]string{"alderbury"}, gfx.BuildingVariantCities()...)
	cityCols := []color.RGBA{
		{0x3C, 0x7A, 0x4A, 0xFF}, // alderbury moss
		{0xA8, 0x4A, 0x3C, 0xFF}, // bruges brick
		{0xB0, 0x72, 0x2E, 0xFF}, // eisenberg ore
		{0x5A, 0x6A, 0xB8, 0xFF}, // winchester royal
	}
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")

	// Column widths = widest scaled sprite per building + margins.
	colW := map[string]int{}
	maxRowH := 0
	for _, id := range ids {
		w := 0
		for _, city := range cities {
			sp := gfx.RenderBuildingArtFor(id, city)
			sc := hdBuildingHeight(id) / float64(sp.Bounds().Dy())
			if int(math.Ceil(float64(sp.Bounds().Dx())*sc))+44 > w {
				w = int(math.Ceil(float64(sp.Bounds().Dx())*sc)) + 44
			}
		}
		colW[id] = w
		if int(hdBuildingHeight(id))+56 > maxRowH {
			maxRowH = int(hdBuildingHeight(id)) + 56
		}
	}
	canvasW := 90
	for _, id := range ids {
		canvasW += colW[id]
	}
	rowH := maxRowH + 26 // + city colour bar
	canvasH := 20 + len(cities)*rowH
	sheet := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x2E, 0x46, 0x2A, 0xFF}), image.Point{}, draw.Src)

	for ry, city := range cities {
		rowTop := 14 + ry*rowH
		// City colour bar.
		fillRectA(sheet, 8, rowTop, canvasW-16, 6, cityCols[ry])
		x := 90
		for _, id := range ids {
			sp := gfx.RenderBuildingArtFor(id, city)
			groundY := float64(rowTop + 20 + maxRowH - 40)
			footX := float64(x) + float64(colW[id])/2
			// Cobble ground strip.
			for gy := int(groundY) - 16; gy < int(groundY)+30; gy++ {
				for gx := x; gx < x+colW[id]; gx++ {
					if gy >= 0 && gy < sheet.Bounds().Dy() && gx >= 0 && gx < sheet.Bounds().Dx() {
						sheet.Set(gx, gy, cobble.At(gx%256, gy%256))
					}
				}
			}
			left, top := spritePlacement(sp, id, footX, groundY)
			sc := hdBuildingHeight(id) / float64(sp.Bounds().Dy())
			sprScaled := scaleNN(sp, int(math.Ceil(float64(sp.Bounds().Dx())*sc)), int(math.Ceil(float64(sp.Bounds().Dy())*sc)))
			blit(sheet, sprScaled, int(math.Round(left)), int(math.Round(top)))
			// Door anchor tick.
			for mx := -4; mx <= 4; mx++ {
				tx := int(math.Round(footX)) + mx
				if tx >= 0 && tx < sheet.Bounds().Dx() {
					sheet.Set(tx, int(groundY)-1, color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
				}
			}
			x += colW[id]
		}
	}
	savePNG(path, sheet)
}

// renderNightSheet writes buildings_night.png: for each building a day cell
// and a night cell (blue-tinted facade + lit windows + smoke/forge/sign FX)
// proving the P5 state visuals land on the facade anchors.
func renderNightSheet(path string) {
	ids := gfx.BuildingArtIDs()
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")

	cellW := map[string]int{}
	maxH := 0
	for _, id := range ids {
		sp := gfx.RenderBuildingArt(id)
		sc := hdBuildingHeight(id) / float64(sp.Bounds().Dy())
		w := int(math.Ceil(float64(sp.Bounds().Dx())*sc)) + 40
		cellW[id] = w
		if int(hdBuildingHeight(id))+60 > maxH {
			maxH = int(hdBuildingHeight(id)) + 60
		}
	}
	canvasW := 0
	for _, id := range ids {
		canvasW += cellW[id] * 2 // day + night
	}
	canvasH := maxH + 30
	sheet := image.NewRGBA(image.Rect(0, 0, canvasW, canvasH))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x24, 0x2E, 0x4A, 0xFF}), image.Point{}, draw.Src)

	x := 0
	for _, id := range ids {
		sp := gfx.RenderBuildingArt(id)
		sc := hdBuildingHeight(id) / float64(sp.Bounds().Dy())
		sprW := int(math.Ceil(float64(sp.Bounds().Dx()) * sc))
		sprH := int(math.Ceil(float64(sp.Bounds().Dy()) * sc))
		groundY := float64(maxH - 36)
		for night := 0; night < 2; night++ {
			cx := x + cellW[id]/2 + (night*cellW[id])/2
			footX := float64(cx)
			// Cobble strip under each cell.
			for gy := int(groundY) - 14; gy < int(groundY)+26; gy++ {
				for gx := x + night*cellW[id]; gx < x+(night+1)*cellW[id]; gx++ {
					if gy >= 0 && gy < sheet.Bounds().Dy() && gx < sheet.Bounds().Dx() {
						sheet.Set(gx, gy, cobble.At(gx%256, gy%256))
					}
				}
			}
			draw := sp
			if night == 1 {
				draw = tintBuilding(sp, 0.48, 0.59, 0.81)
			}
			sprScaled := scaleNN(draw, sprW, sprH)
			left, top := spritePlacement(sp, id, footX, groundY)
			blit(sheet, sprScaled, int(math.Round(left)), int(math.Round(top)))
			if night == 1 {
				// Night FX anchored exactly like the game does.
				proofNightFX(sheet, id, left, top, float64(sprW), float64(sprH), 40)
			}
		}
		x += cellW[id] * 2
	}
	savePNG(path, sheet)
}

// renderChapelBishopSheet renders the chapel bishop actor in all 4 directions
// at cellW x cellH (240px and 4x proof cuts), with a second row showing the
// bald validation cut (no hair, no beard, no headgear).
func renderChapelBishopSheet(path string, cellW, cellH int) {
	dirs := []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp, gfx.DirLeft}
	const pad, gap = 12, 8
	w := pad*2 + len(dirs)*cellW + (len(dirs)-1)*gap
	h := pad*2 + 2*cellH + gap
	sheet := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x2A, 0x26, 0x22, 0xFF}), image.Point{}, draw.Src)
	rows := []struct {
		spec data.AvatarSpec
		bg   color.RGBA
	}{
		{gfx.ChapelBishopAvatar(), color.RGBA{0x36, 0x31, 0x2B, 0xFF}},
		{gfx.ChapelBishopBaldAvatar(), color.RGBA{0x33, 0x2E, 0x36, 0xFF}},
	}
	for ri, row := range rows {
		for ci, dir := range dirs {
			still := gfx.RenderAvatarStillRGBA(row.spec, dir)
			if still == nil {
				panic("failed to render chapel bishop proof sprite")
			}
			scaled := scaleNN(still, cellW, cellH)
			x := pad + ci*(cellW+gap)
			y := pad + ri*(cellH+gap)
			draw.Draw(sheet, image.Rect(x, y, x+cellW, y+cellH), image.NewUniform(row.bg), image.Point{}, draw.Src)
			blit(sheet, scaled, x, y)
		}
	}
	savePNG(path, sheet)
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
