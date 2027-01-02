package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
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

func trimLoadPNG(path string) *image.RGBA {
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

func trimSavePNG(path string, im image.Image) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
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

func trimScaleNN(src *image.RGBA, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	if w <= 0 || h <= 0 || sb.Dx() == 0 || sb.Dy() == 0 {
		return out
	}
	for y := 0; y < h; y++ {
		sy := sb.Min.Y + y*sb.Dy()/h
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sb.Dx()/w
			out.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return out
}

func trimScaleNRGBA(src *image.RGBA, w, h int) *image.RGBA {
	return trimScaleNN(src, w, h)
}

func trimBlit(dst, src *image.RGBA, x, y int) {
	draw.Draw(dst, image.Rect(x, y, x+src.Bounds().Dx(), y+src.Bounds().Dy()), src, src.Bounds().Min, draw.Over)
}

func trimFillRect(dst *image.RGBA, x, y, w, h int, c color.RGBA) {
	draw.Draw(dst, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Src)
}

func trimBlendRect(dst *image.RGBA, x, y, w, h int, c color.RGBA) {
	draw.Draw(dst, image.Rect(x, y, x+w, y+h), image.NewUniform(c), image.Point{}, draw.Over)
}

func trimStrokeRect(dst *image.RGBA, x, y, w, h, t int, c color.RGBA) {
	trimFillRect(dst, x, y, w, t, c)
	trimFillRect(dst, x, y+h-t, w, t, c)
	trimFillRect(dst, x, y, t, h, c)
	trimFillRect(dst, x+w-t, y, t, h, c)
}

type trimArtCache struct {
	props map[string]*image.RGBA
	tiles map[string]*image.RGBA
}

func newTrimArtCache() *trimArtCache {
	return &trimArtCache{props: map[string]*image.RGBA{}, tiles: map[string]*image.RGBA{}}
}

func (c *trimArtCache) prop(id string) *image.RGBA {
	if im, ok := c.props[id]; ok {
		return im
	}
	im := trimLoadPNG(filepath.Join("internal/gfx/assets/sprites/props", id+".png"))
	c.props[id] = im
	return im
}

func (c *trimArtCache) buildingKey(key string) *image.RGBA {
	if im, ok := c.props["bld:"+key]; ok {
		return im
	}
	im := trimLoadPNG(filepath.Join("internal/gfx/assets/sprites/buildings", key+".png"))
	c.props["bld:"+key] = im
	return im
}

func (c *trimArtCache) tile(id string) *image.RGBA {
	if im, ok := c.tiles[id]; ok {
		return im
	}
	im := trimLoadPNG(filepath.Join("internal/gfx/assets/tiles", id+".png"))
	c.tiles[id] = im
	return im
}

func trimTileHash(x, y int) int {
	v := uint32(x)*0x9e3779b1 ^ uint32(y)*0x85ebca77
	v ^= v >> 16
	v *= 0x7feb352d
	return int((v ^ (v >> 15)) & 0x7fffffff)
}

func trimTerrainWeight(tm *game.TileMap, x, y int, water bool) int {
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

func trimBakeGround(tm *game.TileMap, art *trimArtCache) *image.RGBA {
	grass := trimLoadPNG("internal/gfx/assets/sprites/scenery/grass.png")
	stone := trimLoadPNG("internal/gfx/assets/sprites/scenery/stone.png")
	earth := trimLoadPNG("internal/gfx/assets/sprites/scenery/earth.png")
	river := trimLoadPNG("internal/gfx/assets/sprites/scenery/river.png")
	out := image.NewRGBA(image.Rect(0, 0, tm.Width*32, tm.Height*32))
	for y := 0; y < out.Rect.Dy(); y++ {
		for x := 0; x < out.Rect.Dx(); x++ {
			noise := trimTileHash(x/3, y/3)%94 - 47
			w := trimTerrainWeight(tm, x, y, true) + noise
			p := trimTerrainWeight(tm, x, y, false) + noise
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
	for y, row := range tm.Tiles {
		for x, c := range row {
			if c != ',' && c != '.' {
				continue
			}
			h := trimTileHash(x, y)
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
			scaled := trimScaleNN(src, sw, int(math.Round(size)))
			px := float64(x*32 + 16)
			py := float64(y*32 + 16)
			trimBlit(out, scaled, int(math.Round(px-size/2)), int(math.Round(py-size/2)))
		}
	}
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
			trimBlit(out, art.tile(key), x*32, y*32)
		}
	}
	return out
}

func trimCropScale(src *image.RGBA, x0, y0, w, h, zoom int) *image.RGBA {
	crop := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(crop, crop.Bounds(), src, image.Pt(x0, y0), draw.Src)
	return trimScaleNN(crop, w*zoom, h*zoom)
}

func trimBuildingHeight(id string) float64 {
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

func trimPropHeight(id string) float64 {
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

func trimRegionalProp(id string, e *game.Engine) string {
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

type trimTownLayer struct {
	img            *image.RGBA
	footX, footY   float64
	targetH        float64
	anchorX        float64
	kind           string
	id             string
	buildingShadow bool
}

func trimDiskPNGIDs(dir string) []string {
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

// renderTownPanel composites a town crop with the same 2.5D Y-sort and 72px
// actor scale as the in-game explore view.
func renderTownPanel(e *game.Engine, x0, y0, wTiles, hTiles, zoom int) (*image.RGBA, error) {
	tm := e.Map
	if tm == nil {
		return nil, fmt.Errorf("engine map not loaded")
	}
	if x0 < 0 || y0 < 0 || x0+wTiles > tm.Width || y0+hTiles > tm.Height {
		return nil, fmt.Errorf("proof viewport out of bounds")
	}
	art := newTrimArtCache()
	ground := trimBakeGround(tm, art)
	panel := trimCropScale(ground, x0*32, y0*32, wTiles*32, hTiles*32, zoom)

	hdLoaded := map[string]bool{}
	for _, id := range trimDiskPNGIDs("internal/gfx/assets/sprites/props") {
		hdLoaded["prop:"+id] = true
	}
	for _, id := range trimDiskPNGIDs("internal/gfx/assets/sprites/buildings") {
		hdLoaded["building:"+id] = true
	}
	_, ents := ui.RenderFullMapRGBAWithHD(e, 0, hdLoaded)

	var layers []trimTownLayer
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
			layers = append(layers, trimTownLayer{img: img, footX: footX, footY: footY, targetH: 72, anchorX: 0.5, kind: "player", id: e.Player.ClassID})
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
			facing := gfx.FacingFromString(npc.Facing)
			if st, ok := e.NPCStates[ent.ID]; ok {
				facing = gfx.NpcFacingFor(npc, st.TileX, st.TileY, e.Map.PlayerX, e.Map.PlayerY)
			}
			img := gfx.RenderAvatarStillRGBA(av, facing)
			if img == nil {
				continue
			}
			layers = append(layers, trimTownLayer{img: img, footX: footX, footY: footY, targetH: 72, anchorX: 0.5, kind: "npc", id: ent.ID})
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
			layers = append(layers, trimTownLayer{img: img, footX: footX, footY: footY, targetH: trimBuildingHeight(id), anchorX: ax, kind: "building", id: id, buildingShadow: true})
		case "prop":
			id := ent.ID
			if id == "tree" {
				options := []string{"oak", "fir", "lime", "spruce", "oak", "fir"}
				if e.Zone == game.ZoneTown {
					options = []string{"oak", "apple", "blossom", "oak", "willow", "oak"}
				}
				id = options[trimTileHash(ent.TileX, ent.TileY)%len(options)]
			}
			if id == "ruin_pillar" && e.CityID == "alderbury" {
				id = "arch"
			}
			id = trimRegionalProp(id, e)
			layers = append(layers, trimTownLayer{img: art.prop(id), footX: footX, footY: footY, targetH: trimPropHeight(id), anchorX: 0.5, kind: "prop", id: id})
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
				scaledShadow := trimScaleNN(sim, simW, simH)
				left := int(math.Round(footXz - (sw*L.anchorX+float64(gfx.BuildingShadowPadX))*scaleZ))
				top := int(math.Round(footYz - sh*scaleZ))
				trimBlit(panel, scaledShadow, left, top)
			}
			proj := gfx.ProjectShadow(light, L.targetH, 0)
			proj.Alpha *= 0.25
			trimRasterCastShadow(panel, L.img, footXz, footYz, scaleZ, L.anchorX, proj, zf)
		} else {
			proj := gfx.ProjectShadow(light, L.targetH, 0)
			trimRasterContactShadow(panel, L.img, footXz, footYz, scaleZ, L.anchorX, proj, zf)
			trimRasterCastShadow(panel, L.img, footXz, footYz, scaleZ, L.anchorX, proj, zf)
		}
		dstH := int(math.Round(L.targetH * zf))
		dstW := int(math.Round(bw * scaleZ))
		if dstW <= 0 || dstH <= 0 {
			continue
		}
		spr := trimScaleNN(L.img, dstW, dstH)
		left := int(math.Round(footXz - float64(dstW)*L.anchorX))
		top := int(math.Round(footYz - float64(dstH)))
		trimBlit(panel, spr, left, top)
	}
	return panel, nil
}

func trimBlendShadow(dst *image.RGBA, x, y int, rgb [3]float64, a float64) {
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

func trimRasterContactShadow(dst, sp *image.RGBA, footX, footY, scaleZ, anchorX float64, p gfx.ShadowProj, zoom float64) {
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
				trimBlendShadow(dst, px, py, p.RGB, alpha)
			}
		}
	}
}

func trimRasterCastShadow(dst, sp *image.RGBA, footX, footY, scaleZ, anchorX float64, p gfx.ShadowProj, zoom float64) {
	if p.Alpha <= 0.01 || p.ScaleY <= 0 {
		return
	}
	sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
	baseX := footX + p.OffsetX*zoom
	baseY := footY + p.OffsetY*zoom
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
				trimBlendShadow(dst, px, py, p.RGB, p.Alpha)
			}
		}
	}
}

// renderTavernScene renders the tavern interior with its roster keeper and the
// 72px bald player, cropped around the bar.
func renderTavernScene(e *game.Engine, x0, y0, wTiles, hTiles, zoom int) *image.RGBA {
	tm := e.Map
	img := gfx.RenderHDInteriorRGBA(tm, game.ZoneTavern)
	propCache := map[string]*image.RGBA{}
	type layerItem struct {
		sp      *image.RGBA
		footX   float64
		groundY float64
		layer   int
		seq     int
	}
	var items []layerItem
	seq := 0
	for _, p := range gfx.InteriorProps(tm, game.ZoneTavern) {
		sp := propCache[p.ID]
		if sp == nil {
			sp = trimLoadPNG("internal/gfx/assets/sprites/props/" + p.ID + ".png")
			propCache[p.ID] = sp
		}
		h := int(math.Round(p.TargetH))
		w := int(math.Round(float64(sp.Bounds().Dx()) * p.TargetH / float64(sp.Bounds().Dy())))
		items = append(items, layerItem{sp: trimScaleNN(sp, w, h), footX: p.FootX, groundY: p.FootY, layer: p.Layer, seq: seq})
		seq++
	}
	for _, st := range e.NPCStatesInCurrentZone() {
		npc, ok := e.Cat.NPCByID[st.ID]
		if !ok {
			continue
		}
		resolved, err := data.ResolveNpcSpec(npc)
		if err != nil {
			continue
		}
		av := data.NpcAvatarAt(resolved.Avatar, npc, e.DayMinutes)
		facing := gfx.NpcFacingFor(npc, st.TileX, st.TileY, tm.PlayerX, tm.PlayerY)
		raw := gfx.RenderAvatarStillRGBA(av, facing)
		if raw == nil {
			continue
		}
		sp := trimScaleNN(raw, int(math.Round(72*float64(raw.Bounds().Dx())/float64(raw.Bounds().Dy()))), 72)
		items = append(items, layerItem{sp: sp, footX: float64(st.TileX*32 + 16), groundY: float64(st.TileY*32 + 30), seq: seq})
		seq++
	}
	if raw := gfx.RenderAvatarStillRGBA(e.Player.Avatar, gfx.DirDown); raw != nil {
		sp := trimScaleNN(raw, int(math.Round(72*float64(raw.Bounds().Dx())/float64(raw.Bounds().Dy()))), 72)
		items = append(items, layerItem{sp: sp, footX: float64(tm.PlayerX*32 + 16), groundY: float64(tm.PlayerY*32 + 30), seq: seq})
		seq++
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].groundY != items[j].groundY {
			return items[i].groundY < items[j].groundY
		}
		if items[i].layer != items[j].layer {
			return items[i].layer < items[j].layer
		}
		return items[i].seq < items[j].seq
	})
	for _, it := range items {
		b := it.sp.Bounds()
		x0p := int(math.Round(it.footX - float64(b.Dx())*0.5))
		y0p := int(math.Round(it.groundY - float64(b.Dy())))
		if b.Dy() == 72 {
			y0p += 4
		}
		trimBlit(img, it.sp, x0p, y0p)
	}
	return trimCropScale(img, x0*32, y0*32, wTiles*32, hTiles*32, zoom)
}

func trimTimeForMinutes(mins int) game.TimeOfDay {
	h := (mins / 60) % 24
	switch {
	case h >= 5 && h < 9:
		return game.TimeMorning
	case h >= 9 && h < 17:
		return game.TimeNoon
	case h >= 17 && h < 21:
		return game.TimeEvening
	default:
		return game.TimeNight
	}
}

func trimBaldAvatar() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType:   "balanced",
		Skin:       "warm",
		HairStyle:  "bald",
		Head:       "bald",
		Headgear:   "none",
		Beard:      "none",
		Expression: "calm",
		Eyewear:    "none",
		Outfit:     "miller_tunic",
		Weapon:     "none",
	}.Appearance()
}

func newTrimEngine(cat *data.Catalog, bundle *i18n.Bundle, city string, zone game.ZoneType, minutes, px, py int) *game.Engine {
	e, err := game.NewEngine(cat, bundle, "Bald Traveler", "knight", 42)
	if err != nil {
		panic(err)
	}
	e.CityID = city
	e.Zone = zone
	e.DayMinutes = minutes
	e.Time = trimTimeForMinutes(minutes)
	e.Screen = game.ScreenExplore
	e.Player.Avatar = trimBaldAvatar()
	e.SyncHeadSlotFromAvatar()
	e.LoadCurrentMap()
	if px >= 0 && py >= 0 {
		e.Map.PlayerX, e.Map.PlayerY = px, py
	}
	return e
}

func trimAvatarStill(e *game.Engine, npc data.NpcSpec, facing gfx.FacingDir) *image.RGBA {
	resolved, err := data.ResolveNpcSpec(npc)
	if err != nil {
		return nil
	}
	av := data.NpcAvatarAt(resolved.Avatar, npc, e.DayMinutes)
	return gfx.RenderAvatarStillRGBA(av, facing)
}

func trimServiceList(spec data.NpcSpec) string {
	parts := make([]string, 0, len(spec.Services))
	for _, svc := range spec.Services {
		parts = append(parts, svc.Kind)
	}
	return strings.Join(parts, ", ")
}

func trimPlacementString(spec data.NpcSpec) string {
	x, y := -1, -1
	if spec.Placement.X != nil {
		x = *spec.Placement.X
	}
	if spec.Placement.Y != nil {
		y = *spec.Placement.Y
	}
	zone := spec.Placement.Zone
	if zone == "" {
		zone = spec.Zone
	}
	return fmt.Sprintf("%s (%d,%d)", zone, x, y)
}
