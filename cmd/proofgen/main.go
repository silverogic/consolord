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
	flag.Parse()
	outDir := "proof"
	args := flag.Args()
	if len(args) > 0 {
		outDir = args[0]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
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
		for _, city := range gfx.BuildingVariantCities() {
			for _, id := range gfx.BuildingArtIDs() {
				im := gfx.RenderBuildingArtFor(id, city)
				if im == nil {
					continue
				}
				p := filepath.Join("internal/gfx/assets/sprites/buildings", city+"_"+id+".png")
				savePNG(p, im)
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
	tavern := gfx.RenderHDInteriorRGBA(interiorMap(game.TavernInteriorRows()), game.ZoneTavern)
	chapel := gfx.RenderHDInteriorRGBA(interiorMap(game.ChapelInteriorRows()), game.ZoneChapel)
	savePNG(filepath.Join(outDir, "interiors_tavern.png"), tavern)
	savePNG(filepath.Join(outDir, "interiors_chapel.png"), chapel)
	// Side-by-side sheet
	pad := 16
	sheet := image.NewRGBA(image.Rect(0, 0, tavern.Bounds().Dx()+chapel.Bounds().Dx()+pad*3, tavern.Bounds().Dy()+pad*2))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x18, 0x14, 0x10, 0xFF}), image.Point{}, draw.Src)
	blit(sheet, tavern, pad, pad)
	blit(sheet, chapel, pad+tavern.Bounds().Dx()+pad, pad)
	savePNG(filepath.Join(outDir, "interiors.png"), sheet)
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
