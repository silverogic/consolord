package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
	"github.com/silverogic/consolord/internal/i18n"
	"github.com/silverogic/consolord/internal/ui"
)

// bakeMapGround mirrors gfx.groundArt.bake for offline full-map proof renders,
// including wilds shading and the underground palettes for Eisenberg/Winchester.
func bakeMapGround(tm *game.TileMap, wild bool, city string, art *proofArtCache) *image.RGBA {
	grass := loadPNG("internal/gfx/assets/sprites/scenery/grass.png")
	stone := loadPNG("internal/gfx/assets/sprites/scenery/stone.png")
	earth := loadPNG("internal/gfx/assets/sprites/scenery/earth.png")
	river := loadPNG("internal/gfx/assets/sprites/scenery/river.png")
	road := stone
	if wild {
		road = earth
	}
	underground := wild && (city == "eisenberg" || city == "winchester")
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
				tex = road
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
			if wild && tex == grass {
				c.R = uint8(int(c.R) * 75 / 100)
				c.G = uint8(int(c.G) * 83 / 100)
				c.B += 10
			}
			if shade != 100 {
				c.R = uint8(min(255, int(c.R)*shade/100))
				c.G = uint8(min(255, int(c.G)*shade/100))
				c.B = uint8(min(255, int(c.B)*shade/100))
			}
			if underground {
				tx, ty := x/32, y/32
				wall := tm.BaseAt(tx, ty) == '#'
				if city == "winchester" {
					c = stone.RGBAAt(u, v)
				} else {
					c = earth.RGBAAt(u, v)
				}
				l := int(c.R)/3 + noise/8
				if wall {
					l = int(stone.RGBAAt(u, v).R) / 5
					if tm.BaseAt(tx, ty+1) != '#' {
						if y%32 < 10 {
							l += 40
						} else {
							l -= 12
						}
					}
				} else if tm.BaseAt(tx, ty-1) == '#' && y%32 < 12 {
					l -= 19
				}
				l = max(10, l)
				if city == "winchester" {
					c = color.RGBA{uint8(l * 3 / 4), uint8(l + 6), uint8(l + 15), 255}
				} else {
					c = color.RGBA{uint8(l + 16), uint8(l + 5), uint8(l), 255}
				}
			}
			out.SetRGBA(x, y, c)
		}
	}
	// Static ground decorations: flowers/reeds on surface maps.
	if !underground {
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
	}
	// HD feature tiles drawn over baked ground in RenderHDTilemapGPU.
	for y := 0; y < tm.Height; y++ {
		for x := 0; x < len(tm.Tiles[y]); x++ {
			var key string
			switch tm.BaseAt(x, y) {
			case '"':
				key = "wheat"
			case '=':
				key = "bridge"
			case '_':
				key = "stairs"
			case ':':
				key = "cliff"
			}
			if key == "" {
				continue
			}
			blit(out, art.tile(key), x*32, y*32)
		}
	}
	return out
}

// drawMapStructure overlays HD walls/gates/diagonal walls onto baked ground.
func drawMapStructure(dst *image.RGBA, tm *game.TileMap, cave bool) {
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
				if cave {
					continue
				}
				tile := gfx.RenderHDWallWithCornersRGBA(gfx.WallConnMask(tm, x, y), gfx.WallDiagMask(tm, x, y), diagProofVariant(x, y))
				blitTile32(dst, tile, x, y)
			case ch == '>' || ch == '<' || ch == '1' || ch == '2':
				horiz := gfx.WallConnMask(tm, x, y)&(gfx.WallConnE|gfx.WallConnW) != 0
				blitTile32(dst, gfx.RenderHDGateTileRGBA(horiz), x, y)
			}
		}
	}
	if cave {
		return
	}
	// Grounded contact shadows from '#' walls onto walkable ground (mirrors RenderHDTilemapGPU).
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

// proofRegionalPropWild mirrors gfx.regionalProp for both town and wilds.
func proofRegionalPropWild(id string, e *game.Engine, x, y int) string {
	if e.Zone == game.ZoneTown {
		return proofRegionalProp(id, e, x, y)
	}
	if e.Zone != game.ZoneWilds {
		return id
	}
	h := proofTileHash(x, y)
	switch e.CityID {
	case "eisenberg":
		switch id {
		case "crates":
			return "orecart"
		case "boulder":
			if h%3 == 0 {
				return "rocks"
			}
			return "crystal"
		case "ruin_pillar":
			return "pithead"
		}
	case "winchester":
		switch id {
		case "lantern":
			return "candles"
		case "ruin_pillar":
			if h%2 == 0 {
				return "column"
			}
			return "sarcophagus"
		case "boulder":
			return "grave"
		}
	case "bruges":
		switch id {
		case "stump":
			return "driftwood"
		case "crates":
			return "nets"
		case "boulder":
			return "driftwood"
		case "mushrooms":
			return "shells"
		case "ruin_pillar":
			return "column"
		}
	}
	return id
}

// renderFullMapProof renders the entire active map in the HD proof style and
// draws HD building/prop entities with the same 72px actor scale as the game.
func renderFullMapProof(e *game.Engine, zoom int) (*image.RGBA, error) {
	tm := e.Map
	if tm == nil {
		return nil, fmt.Errorf("engine map not loaded")
	}
	art := newProofArtCache()
	wild := e.Zone == game.ZoneWilds
	cave := wild && (e.CityID == "eisenberg" || e.CityID == "winchester")
	ground := bakeMapGround(tm, wild, e.CityID, art)
	drawMapStructure(ground, tm, cave)
	panel := scaleNN(ground, tm.Width*32*zoom, tm.Height*32*zoom)

	hdLoaded := map[string]bool{}
	for _, id := range diskPNGIDs("internal/gfx/assets/sprites/props") {
		hdLoaded["prop:"+id] = true
	}
	for _, id := range diskPNGIDs("internal/gfx/assets/sprites/buildings") {
		hdLoaded["building:"+id] = true
	}
	_, ents := ui.RenderFullMapRGBAWithHD(e, 0, hdLoaded)

	zf := float64(zoom)
	light := gfx.DayLight(e.Time)
	var layers []proofTownLayer
	for _, ent := range ents {
		footX := float64(ent.ScreenX) * 4 * zf
		footY := (float64(ent.ScreenY)*4 + 2) * zf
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
			layers = append(layers, proofTownLayer{img: img, footX: footX, footY: footY, targetH: 72, anchorX: 0.5, kind: "npc", id: ent.ID})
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
			layers = append(layers, proofTownLayer{img: img, footX: footX, footY: footY, targetH: proofBuildingHeight(id), anchorX: ax, kind: "building", id: id, buildingShadow: true})
		case "prop":
			id := ent.ID
			if id == "tree" {
				options := []string{"oak", "fir", "lime", "spruce", "oak", "fir"}
				if e.Zone == game.ZoneTown {
					options = []string{"oak", "apple", "blossom", "oak", "willow", "oak"}
				}
				id = options[proofTileHash(ent.TileX, ent.TileY)%len(options)]
			}
			if id == "ruin_pillar" && e.CityID == "alderbury" {
				id = "arch"
			}
			id = proofRegionalPropWild(id, e, ent.TileX, ent.TileY)
			layers = append(layers, proofTownLayer{img: art.prop(id), footX: footX, footY: footY, targetH: proofPropHeight(id), anchorX: 0.5, kind: "prop", id: id})
		}
	}
	sort.SliceStable(layers, func(i, j int) bool { return layers[i].footY < layers[j].footY })
	for _, L := range layers {
		if L.img == nil {
			continue
		}
		bw, bh := float64(L.img.Bounds().Dx()), float64(L.img.Bounds().Dy())
		scale := L.targetH / bh
		scaleZ := scale * zf
		if L.kind == "building" {
			sim := gfx.BakeBuildingShadowRGBA(L.img)
			sw, sh := bw, bh
			simW := int(math.Round(float64(sim.Bounds().Dx()) * scaleZ))
			simH := int(math.Round(float64(sim.Bounds().Dy()) * scaleZ))
			if simW > 0 && simH > 0 {
				scaledShadow := scaleNN(sim, simW, simH)
				left := int(math.Round(L.footX - (sw*L.anchorX+float64(gfx.BuildingShadowPadX))*scaleZ))
				top := int(math.Round(L.footY - sh*scaleZ))
				blit(panel, scaledShadow, left, top)
			}
			proj := gfx.ProjectShadow(light, L.targetH, 0)
			proj.Alpha *= 0.25
			rasterCastShadow(panel, L.img, L.footX, L.footY, scaleZ, L.anchorX, proj, zf)
		} else {
			proj := gfx.ProjectShadow(light, L.targetH, 0)
			rasterContactShadow(panel, L.img, L.footX, L.footY, scaleZ, L.anchorX, proj, zf)
			rasterCastShadow(panel, L.img, L.footX, L.footY, scaleZ, L.anchorX, proj, zf)
		}
		dstH := int(math.Round(L.targetH * zf))
		dstW := int(math.Round(bw * scaleZ))
		if dstW <= 0 || dstH <= 0 {
			continue
		}
		spr := scaleNN(L.img, dstW, dstH)
		left := int(math.Round(L.footX - float64(dstW)*L.anchorX))
		top := int(math.Round(L.footY - float64(dstH)))
		blit(panel, spr, left, top)
	}
	return panel, nil
}

// renderMapVarietyFull renders full-map proof PNGs for every city town + wilds.
func renderMapVarietyFull(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	cat, err := data.LoadCatalog()
	if err != nil {
		return err
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		return err
	}
	for _, cityID := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		for _, zone := range []game.ZoneType{game.ZoneTown, game.ZoneWilds} {
			e, err := game.NewEngine(cat, bundle, "Aldric", "knight", 42)
			if err != nil {
				return err
			}
			e.CityID = cityID
			e.Zone = zone
			e.Time = game.TimeNoon
			e.Screen = game.ScreenExplore
			e.LoadCurrentMap()
			img, err := renderFullMapProof(e, 1)
			if err != nil {
				return err
			}
			zname := "town"
			if zone == game.ZoneWilds {
				zname = "wilds"
			}
			name := fmt.Sprintf("%s_%s_full_%dx%d.png", cityID, zname, e.Map.Width, e.Map.Height)
			savePNG(filepath.Join(outDir, name), img)
			// Owner rule: every proof sheet also includes a bald character so
			// silhouette/face visibility is checked without hair or headgear.
			e.Player.ClassID = "base"
			e.Player.Avatar = data.AvatarSpec{Skin: "warm", Face: "calm", Expression: "calm", HairStyle: "bald", Head: "bald", Headgear: "none"}
			if baldImg, err := renderFullMapProof(e, 1); err == nil && baldImg != nil {
				baldName := fmt.Sprintf("%s_%s_full_%dx%d_bald.png", cityID, zname, e.Map.Width, e.Map.Height)
				savePNG(filepath.Join(outDir, baldName), baldImg)
			}
		}
	}
	return nil
}

// ensure draw import used for future table rendering helpers.
var _ = draw.Src
