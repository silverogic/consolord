package main

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
	"github.com/silverogic/consolord/internal/i18n"
	"github.com/silverogic/consolord/internal/ui"
)

// renderAlderburyBenchProof renders offline Alderbury town explore-view proof
// sheets around the new 2-tile wooden bench without opening an Ebiten window.
// The compositing mirrors gfx.App.drawExplore: HD ground bake, static ground
// dressing, the same WorldEntity anchors from ui.RenderFullMapRGBAWithHD,
// drawExplore's uniform sprite scaling, and its FootY Y-sort ordering.
func renderAlderburyBenchProof(outDir string) error {
	cat, err := data.LoadCatalog()
	if err != nil {
		return err
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		return err
	}
	e, err := game.NewEngine(cat, bundle, "Aldric", "knight", 42)
	if err != nil {
		return err
	}
	e.CityID = "alderbury"
	e.Zone = game.ZoneTown
	e.Time = game.TimeNoon
	e.Screen = game.ScreenExplore
	e.LoadCurrentMap()

	// 1. Wide town context: tavern/plaza/fountain/bench view with the player beside the bench.
	e.Map.PlayerX, e.Map.PlayerY = 27, 15
	ctx, err := renderTownPanel(e, 12, 3, 23, 16, 2)
	if err != nil {
		return err
	}
	savePNG(filepath.Join(outDir, "alderbury_bench_context.png"), ctx)

	// 2. Close-up with the player standing directly in front of the bench (Y-sort proof).
	e.Map.PlayerX, e.Map.PlayerY = 31, 15
	closeup, err := renderTownPanel(e, 25, 9, 14, 9, 4)
	if err != nil {
		return err
	}
	savePNG(filepath.Join(outDir, "alderbury_bench_closeup.png"), closeup)

	// 3. Two-character scale check: two 72px characters side by side on the bench's seat line.
	e.Map.PlayerX, e.Map.PlayerY = 30, 15
	two, err := renderTownPanel(e, 25, 10, 14, 8, 4)
	if err != nil {
		return err
	}
	if err := drawProofCharacter(two, "merchant", 31, 15, 25, 10, 4); err != nil {
		return err
	}
	savePNG(filepath.Join(outDir, "alderbury_bench_two_seat.png"), two)

	// 4. Isolated sprite sheet (8x nearest) on grass.
	bench := loadPNG("internal/gfx/assets/sprites/props/bench.png")
	grass := loadPNG("internal/gfx/assets/tiles/grass.png")
	const zoom = 8
	bw, bh := bench.Bounds().Dx()*zoom, bench.Bounds().Dy()*zoom
	sheet := image.NewRGBA(image.Rect(0, 0, bw+64, bh+64))
	for y := 0; y < sheet.Bounds().Dy(); y++ {
		for x := 0; x < sheet.Bounds().Dx(); x++ {
			sheet.Set(x, y, grass.At(x%grass.Bounds().Dx(), y%grass.Bounds().Dy()))
		}
	}
	blit(sheet, scaleNN(bench, bw, bh), 32, 32)
	savePNG(filepath.Join(outDir, "bench_sprite_8x.png"), sheet)
	return nil
}

type proofArtCache struct {
	props map[string]*image.RGBA
	tiles map[string]*image.RGBA
}

func newProofArtCache() *proofArtCache {
	return &proofArtCache{props: map[string]*image.RGBA{}, tiles: map[string]*image.RGBA{}}
}

func (c *proofArtCache) prop(id string) *image.RGBA {
	if im, ok := c.props[id]; ok {
		return im
	}
	im := loadPNG(filepath.Join("internal/gfx/assets/sprites/props", id+".png"))
	c.props[id] = im
	return im
}

func (c *proofArtCache) building(id string) *image.RGBA {
	return c.buildingKey(id)
}

// buildingKey loads a building sprite by its asset key (city/variant aware).
func (c *proofArtCache) buildingKey(key string) *image.RGBA {
	if im, ok := c.props["bld:"+key]; ok {
		return im
	}
	im := loadPNG(filepath.Join("internal/gfx/assets/sprites/buildings", key+".png"))
	c.props["bld:"+key] = im
	return im
}

func (c *proofArtCache) tile(id string) *image.RGBA {
	if im, ok := c.tiles[id]; ok {
		return im
	}
	im := loadPNG(filepath.Join("internal/gfx/assets/tiles", id+".png"))
	c.tiles[id] = im
	return im
}

func proofTileHash(x, y int) int {
	v := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	v ^= v >> 16
	v *= 0x7feb352d
	return int((v ^ (v >> 15)) & 0x7fffffff)
}

// Mirrors terrainWeight in internal/gfx/landscape.go.
func proofTerrainWeight(tm *game.TileMap, x, y int, water bool) int {
	tx, ty := (x+16)/32-1, (y+16)/32-1
	u, v := (x+16)%32, (y+16)%32
	sample := func(i, j int) int {
		c := tm.BaseAt(i, j)
		if water && (c == '~' || c == '=') || !water && (c == '.' || c == '_' || c == ':') {
			return 1
		}
		return 0
	}
	return (sample(tx, ty)*(32-u)+sample(tx+1, ty)*u)*(32-v) + (sample(tx, ty+1)*(32-u)+sample(tx+1, ty+1)*u)*v
}

// bakeTownGround mirrors groundArt.bake for a surface town.
func bakeTownGround(tm *game.TileMap, art *proofArtCache) *image.RGBA {
	grass := loadPNG("internal/gfx/assets/sprites/scenery/grass.png")
	stone := loadPNG("internal/gfx/assets/sprites/scenery/stone.png")
	earth := loadPNG("internal/gfx/assets/sprites/scenery/earth.png")
	river := loadPNG("internal/gfx/assets/sprites/scenery/river.png")
	out := image.NewRGBA(image.Rect(0, 0, tm.Width*32, tm.Height*32))
	for y := 0; y < out.Rect.Dy(); y++ {
		for x := 0; x < out.Rect.Dx(); x++ {
			noise := proofTileHash(x/3, y/3)%94 - 47
			w := proofTerrainWeight(tm, x, y, true) + noise
			p := proofTerrainWeight(tm, x, y, false) + noise
			tex := grass
			shade := 100
			switch {
			case w > 490:
				tex = river
				if w < 630 {
					shade = 125
				} else if w < 740 {
					shade = 86
				}
			case w > 350:
				tex = earth
				shade = 76
			case w > 270:
				shade = 77
			case p > 540:
				tex = stone
			case p > 450:
				tex = earth
				shade = 93
			case p > 390:
				shade = 85
			}
			u, v := x%256, y%256
			if u >= 128 {
				u = 255 - u
			}
			if v >= 128 {
				v = 255 - v
			}
			c := tex.RGBAAt(u, v)
			if shade != 100 {
				c.R = uint8(min(255, int(c.R)*shade/100))
				c.G = uint8(min(255, int(c.G)*shade/100))
				c.B = uint8(min(255, int(c.B)*shade/100))
			}
			out.SetRGBA(x, y, c)
		}
	}
	// Static ground decoration from gfx.dressGround (flowers by grass, reeds by water).
	for y, row := range tm.Tiles {
		for x, c := range row {
			if c != ',' && c != '.' {
				continue
			}
			h := proofTileHash(x, y)
			nearWater := false
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, -1}, {0, 1}} {
				if tm.BaseAt(x+d[0], y+d[1]) == '~' {
					nearWater = true
					break
				}
			}
			id := "flowers"
			size := float64(10 + h%8)
			if nearWater && c != '~' && h%3 != 0 {
				id = "reeds"
				size = 21 + float64(h%10)
			} else if c != ',' || h%8 != 1 {
				continue
			}
			src := art.prop(id)
			sh := src.Bounds().Dy()
			sw := int(math.Round(float64(src.Bounds().Dx()) * size / float64(sh)))
			scaled := scaleNN(src, sw, int(math.Round(size)))
			px := float64(x*32 + 16)
			py := float64(y*32 + 16)
			blit(out, scaled, int(math.Round(px-size/2)), int(math.Round(py-size/2)))
		}
	}
	// HD tiles drawn over baked ground in RenderHDTilemapGPU (wheat fields, bridges).
	for y := 0; y < tm.Height; y++ {
		for x := 0; x < len(tm.Tiles[y]); x++ {
			var key string
			switch tm.BaseAt(x, y) {
			case '"':
				key = "wheat"
			case '=':
				key = "bridge"
			}
			if key == "" {
				continue
			}
			blit(out, art.tile(key), x*32, y*32)
		}
	}
	return out
}

// cropScaleNN crops a rectangle from src and nearest-neighbor scales it by zoom.
func cropScaleNN(src *image.RGBA, x0, y0, w, h, zoom int) *image.RGBA {
	crop := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(crop, crop.Bounds(), src, image.Pt(x0, y0), draw.Src)
	return scaleNN(crop, w*zoom, h*zoom)
}

// Mirrors gfx.hdBuildingHeight.
func proofBuildingHeight(id string) float64 {
	switch id {
	case "market":
		return 112
	case "cottage":
		return 156
	case "chapel", "watchtower":
		return 204
	default:
		return 188
	}
}

// Mirrors gfx.hdPropHeight.
func proofPropHeight(id string) float64 {
	switch id {
	case "tavern_bar":
		return 92
	case "tavern_hearth":
		return 84
	case "tavern_table":
		return 64
	case "tavern_bed":
		return 76
	case "chapel_altar":
		return 98
	case "chapel_pew":
		return 56
	case "chapel_candelabra":
		return 72
	case "chapel_font":
		return 60
	case "statue":
		return 100
	case "stall":
		return 107
	case "pithead", "column":
		return 79
	case "shells", "fruit":
		return 25
	case "tree", "blossom", "oak", "apple", "willow", "lime":
		return 92
	case "fir", "spruce":
		return 115
	case "arch":
		return 97
	case "tent":
		return 62
	case "fence", "mushrooms":
		return 20
	case "barrel", "planter", "stump":
		return 30
	case "banner":
		return 66
	case "fountain":
		return 88
	case "well", "cart":
		return 58
	case "bench":
		return 40
	default:
		return 40
	}
}

// Mirrors gfx.regionalProp for town zones.
func proofRegionalProp(id string, e *game.Engine, x, y int) string {
	if e.Zone == game.ZoneTown {
		switch id {
		case "fountain":
			return "statue"
		case "crates":
			if e.CityID == "bruges" {
				return "nets"
			}
			if e.CityID == "eisenberg" {
				return "orecart"
			}
		case "barrel":
			if e.CityID == "alderbury" {
				return "fruit"
			}
		}
	}
	return id
}

type proofTownLayer struct {
	img            *image.RGBA
	footX, footY   float64 // device px at zoom 1 (same units as drawExplore)
	targetH        float64
	anchorX        float64
	kind           string
	id             string
	buildingShadow bool
	tree           bool
	nightFx        bool
}

func diskPNGIDs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var ids []string
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".png") {
			continue
		}
		ids = append(ids, strings.TrimSuffix(ent.Name(), ".png"))
	}
	return ids
}

func renderTownPanel(e *game.Engine, x0, y0, wTiles, hTiles, zoom int) (*image.RGBA, error) {
	return renderTownPanelEx(e, x0, y0, wTiles, hTiles, zoom, false)
}

// renderTownPanelEx is renderTownPanel plus an optional night pass mirroring
// drawExplore's time-of-day grading: the terrain/baked ground is multiplied
// by the night ColorScale and nightFx entities (NPCs, monsters, most props,
// all buildings, trees) get the (0.48,0.59,0.81) sprite tint. Trees also get
// their constant day tint (0.85,0.91,0.84). Window glows, motes and the door
// overlay are not reproduced — see the ref scene sidecars.
func renderTownPanelEx(e *game.Engine, x0, y0, wTiles, hTiles, zoom int, night bool) (*image.RGBA, error) {
	tm := e.Map
	if tm == nil {
		return nil, fmt.Errorf("engine map not loaded")
	}
	if x0 < 0 || y0 < 0 || x0+wTiles > tm.Width || y0+hTiles > tm.Height {
		return nil, fmt.Errorf("proof viewport out of bounds")
	}
	art := newProofArtCache()
	ground := bakeTownGround(tm, art)
	if night {
		ground = tintMultiplyRGBA(ground, 0.42, 0.53, 0.78)
	}
	panel := cropScaleNN(ground, x0*32, y0*32, wTiles*32, hTiles*32, zoom)

	hdLoaded := map[string]bool{}
	for _, id := range diskPNGIDs("internal/gfx/assets/sprites/props") {
		hdLoaded["prop:"+id] = true
	}
	for _, id := range diskPNGIDs("internal/gfx/assets/sprites/buildings") {
		hdLoaded["building:"+id] = true
	}
	_, ents := ui.RenderFullMapRGBAWithHD(e, 0, hdLoaded)

	var layers []proofTownLayer
	for _, ent := range ents {
		footX := float64(ent.ScreenX)*4 - float64(x0*32)
		footY := float64(ent.ScreenY)*4 - float64(y0*32) + 2
		switch ent.Kind {
		case "player":
			spec := e.Player.Avatar
			if spec == (data.AvatarSpec{}) {
				spec = gfx.DefaultClassAvatar(e.Player.ClassID, "", "", "", "")
			}
			img := gfx.RenderAvatarStillRGBA(spec.Appearance(), gfx.DirDown)
			if img == nil {
				continue
			}
			layers = append(layers, proofTownLayer{img: img, footX: footX, footY: footY, targetH: 72, anchorX: 0.5, kind: "player", id: e.Player.ClassID})
		case "npc":
			npc, ok := e.Cat.NPCByID[ent.ID]
			if !ok {
				continue
			}
			resolved, err := data.ResolveNpcSpec(npc)
			if err != nil {
				continue
			}
			av := data.NpcAvatarAt(resolved.Avatar, npc, e.DayMinutes)
			facing := gfx.DirDown
			if st, ok := e.NPCStates[ent.ID]; ok {
				facing = gfx.FacingFromString(st.Facing)
			}
			img := gfx.RenderAvatarStillRGBA(av, facing)
			if img == nil {
				continue
			}
			layers = append(layers, proofTownLayer{img: img, footX: footX, footY: footY, targetH: 72, anchorX: 0.5, kind: "npc", id: ent.ID, nightFx: true})
		case "building":
			id := ent.ID
			variant := gfx.BuildingVariantForTile(id, e.CityID, ent.TileX, ent.TileY)
			var img *image.RGBA
			if id == "market" && ent.TileX >= 29 {
				img = art.prop("stall")
				variant = 0
			} else {
				img = art.buildingKey(gfx.BuildingAssetKey(e.CityID, id, variant))
			}
			ax := 0.5
			if meta, ok := gfx.BuildingMetaForVariant(id, e.CityID, variant); ok {
				ax = meta.DoorAnchorX
			}
			layers = append(layers, proofTownLayer{img: img, footX: footX, footY: footY, targetH: proofBuildingHeight(id), anchorX: ax, kind: "building", id: id, buildingShadow: true, nightFx: true})
		case "prop":
			id := ent.ID
			tree := id == "tree"
			if tree {
				options := []string{"oak", "fir", "lime", "spruce", "oak", "fir"}
				if e.Zone == game.ZoneTown {
					options = []string{"oak", "apple", "blossom", "oak", "willow", "oak"}
				}
				id = options[proofTileHash(ent.TileX, ent.TileY)%len(options)]
			}
			if id == "ruin_pillar" && e.CityID == "alderbury" {
				id = "arch"
			}
			id = proofRegionalProp(id, e, ent.TileX, ent.TileY)
			// Mirrors app.go:1515 nightFx rule (resolved prop id).
			nightFx := id != "campfire" && !strings.HasPrefix(id, "tavern_") && !strings.HasPrefix(id, "chapel_")
			layers = append(layers, proofTownLayer{img: art.prop(id), footX: footX, footY: footY, targetH: proofPropHeight(id), anchorX: 0.5, kind: "prop", id: id, tree: tree, nightFx: nightFx})
		}
	}
	sort.SliceStable(layers, func(i, j int) bool { return layers[i].footY < layers[j].footY })

	light := gfx.DayLight(e.Time)
	zf := float64(zoom)
	for _, L := range layers {
		if L.img == nil {
			continue
		}
		bw, bh := float64(L.img.Bounds().Dx()), float64(L.img.Bounds().Dy())
		scale := L.targetH / bh
		scaleZ := scale * zf
		footXz, footYz := L.footX*zf, L.footY*zf
		// Simple panel culling.
		if footXz+float64(L.img.Bounds().Dx())*scaleZ < -80 || footXz-float64(L.img.Bounds().Dx())*scaleZ > float64(panel.Bounds().Dx())+80 ||
			footYz < -float64(panel.Bounds().Dy())-float64(L.targetH)*zf-80 || footYz-float64(L.targetH)*zf > float64(panel.Bounds().Dy())+80 {
			continue
		}
		if L.kind == "building" {
			sim := gfx.BakeBuildingShadowRGBA(L.img)
			sw, sh := bw, bh
			simW := int(math.Round(float64(sim.Bounds().Dx()) * scaleZ))
			simH := int(math.Round(float64(sim.Bounds().Dy()) * scaleZ))
			if simW > 0 && simH > 0 {
				scaledShadow := scaleNN(sim, simW, simH)
				left := int(math.Round(footXz - (sw*L.anchorX+float64(gfx.BuildingShadowPadX))*scaleZ))
				top := int(math.Round(footYz - sh*scaleZ))
				blit(panel, scaledShadow, left, top)
			}
			proj := gfx.ProjectShadow(light, L.targetH, 0)
			proj.Alpha *= 0.25 // app: DrawCastShadow with Alpha*=0.5 and main tap weight 0.5
			rasterCastShadow(panel, L.img, footXz, footYz, scaleZ, L.anchorX, proj, zf)
		} else {
			proj := gfx.ProjectShadow(light, L.targetH, 0)
			rasterContactShadow(panel, L.img, footXz, footYz, scaleZ, L.anchorX, proj, zf)
			rasterCastShadow(panel, L.img, footXz, footYz, scaleZ, L.anchorX, proj, zf)
		}
		dstH := int(math.Round(L.targetH * zf))
		dstW := int(math.Round(bw * scaleZ))
		if dstW <= 0 || dstH <= 0 {
			continue
		}
		spr := scaleNN(L.img, dstW, dstH)
		// Mirror drawExplore's ColorScale passes (app.go:1680-1698): trees get a
		// constant day tint; at night every building, every tree and every
		// nightFx entity gets the blue night multiply.
		if L.tree {
			spr = tintMultiplyRGBA(spr, 0.85, 0.91, 0.84)
		}
		if night && (L.nightFx || L.kind == "building" || L.tree) {
			spr = tintMultiplyRGBA(spr, 0.48, 0.59, 0.81)
		}
		left := int(math.Round(footXz - float64(dstW)*L.anchorX))
		top := int(math.Round(footYz - float64(dstH)))
		blit(panel, spr, left, top)
	}
	return panel, nil
}

// drawProofCharacter overlays a second character on an already-rendered panel
// to verify the bench width against two side-by-side 72px characters.
func drawProofCharacter(panel *image.RGBA, classID string, tileX, tileY, x0, y0, zoom int) error {
	img := gfx.RenderAvatarStillRGBA(gfx.DefaultClassAvatar(classID, "", "", "", "").Appearance(), gfx.DirDown)
	if img == nil {
		return fmt.Errorf("render class avatar %s: nil image", classID)
	}
	const targetH = 72.0
	zf := float64(zoom)
	scale := targetH / float64(img.Bounds().Dy())
	scaleZ := scale * zf
	footX := float64(tileX*32+16-x0*32) * zf
	footY := (float64(tileY*32+28-y0*32) + 2) * zf
	proj := gfx.ProjectShadow(gfx.DayLight(game.TimeNoon), targetH, 0)
	rasterContactShadow(panel, img, footX, footY, scaleZ, 0.5, proj, zf)
	rasterCastShadow(panel, img, footX, footY, scaleZ, 0.5, proj, zf)
	dstW := int(math.Round(float64(img.Bounds().Dx()) * scaleZ))
	dstH := int(math.Round(targetH * zf))
	blit(panel, scaleNN(img, dstW, dstH), int(math.Round(footX-float64(dstW)*0.5)), int(math.Round(footY-float64(dstH))))
	return nil
}

func blendProofShadow(dst *image.RGBA, x, y int, rgb [3]float64, a float64) {
	b := dst.Bounds()
	if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y || a <= 0.004 {
		return
	}
	d := dst.Pix
	i := dst.PixOffset(x, y)
	sr, sg, sb := rgb[0]*255, rgb[1]*255, rgb[2]*255
	inv := 1 - a
	d[i+0] = uint8(math.Max(0, math.Min(255, float64(d[i+0])*inv+sr*a)))
	d[i+1] = uint8(math.Max(0, math.Min(255, float64(d[i+1])*inv+sg*a)))
	d[i+2] = uint8(math.Max(0, math.Min(255, float64(d[i+2])*inv+sb*a)))
}

// rasterContactShadow mirrors DrawGroundShadow's contact drop (silhouette shifted
// along the light direction with alpha * 0.45).
func rasterContactShadow(dst, sp *image.RGBA, footX, footY, scaleZ, anchorX float64, p gfx.ShadowProj, zoom float64) {
	if p.Alpha <= 0.01 {
		return
	}
	sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
	dx := math.Max(-3, math.Min(3, p.Shear*4))
	droop := math.Max(1, p.ScaleY*4)
	left := footX + dx*zoom - sw*anchorX*scaleZ
	top := footY + droop*zoom
	right := left + sw*scaleZ
	bottom := top + sh*scaleZ
	alpha := p.Alpha * 0.45
	x0, x1 := int(math.Floor(left)), int(math.Ceil(right))
	y0, y1 := int(math.Floor(top)), int(math.Ceil(bottom))
	for py := y0; py <= y1; py++ {
		syf := (float64(py) - top) / scaleZ
		if syf < 0 || syf >= sh {
			continue
		}
		sy := int(syf)
		for px := x0; px <= x1; px++ {
			sxf := (float64(px) - left) / scaleZ
			if sxf < 0 || sxf >= sw {
				continue
			}
			if sp.RGBAAt(int(sxf), sy).A >= 32 {
				blendProofShadow(dst, px, py, p.RGB, alpha)
			}
		}
	}
}

// tintMultiplyRGBA multiplies RGB channels by (r,g,b) in place-equivalent
// fashion, mirroring ebiten's ColorScale multiply (alpha preserved).
func tintMultiplyRGBA(src *image.RGBA, r, g, b float64) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	sb := src.Bounds()
	for y := sb.Min.Y; y < sb.Max.Y; y++ {
		for x := sb.Min.X; x < sb.Max.X; x++ {
			c := src.RGBAAt(x, y)
			c.R = uint8(min(255, math.Round(float64(c.R)*r)))
			c.G = uint8(min(255, math.Round(float64(c.G)*g)))
			c.B = uint8(min(255, math.Round(float64(c.B)*b)))
			out.SetRGBA(x-sb.Min.X, y-sb.Min.Y, c)
		}
	}
	return out
}

// rasterCastShadow mirrors DrawGroundShadow's projected flipped silhouette
// (single main tap; blur taps are folded into p.Alpha by the caller).
func rasterCastShadow(dst, sp *image.RGBA, footX, footY, scaleZ, anchorX float64, p gfx.ShadowProj, zoom float64) {
	if p.Alpha <= 0.01 || p.ScaleY <= 0 {
		return
	}
	sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
	baseX := footX + p.OffsetX*zoom
	baseY := footY + p.OffsetY*zoom
	// Transform source corners to get the projected bounding box.
	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, c := range [4][2]float64{{0, 0}, {sw, 0}, {0, sh}, {sw, sh}} {
		depth := sh - c[1]
		x := baseX + scaleZ*(c[0]-sw*anchorX) + p.Shear*scaleZ*p.ScaleY*depth
		y := baseY + scaleZ*p.ScaleY*depth
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	for py := int(math.Floor(minY)); py <= int(math.Ceil(maxY)); py++ {
		depth := (float64(py) - baseY) / (scaleZ * p.ScaleY)
		syf := sh - depth
		if syf < 0 || syf >= sh {
			continue
		}
		sy := int(syf)
		for px := int(math.Floor(minX)); px <= int(math.Ceil(maxX)); px++ {
			sxrel := (float64(px) - baseX) / scaleZ
			sxf := sxrel - p.Shear*depth + sw*anchorX
			if sxf < 0 || sxf >= sw {
				continue
			}
			if sp.RGBAAt(int(sxf), sy).A >= 32 {
				blendProofShadow(dst, px, py, p.RGB, p.Alpha)
			}
		}
	}
}
