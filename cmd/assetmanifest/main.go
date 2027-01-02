// Command assetmanifest scans the embedded PNG assets under
// internal/gfx/assets and writes a deterministic JSON manifest for the Blood
// port (docs/BLOOD_PORT_SPECS/export/asset_manifest.json). For every runtime
// PNG it records path, pixel size, role, consuming system, and — for
// buildings, props and character parts — the display/anchor/seat metadata the
// Blood renderer must reproduce.
//
// Run from the repository root:
//
//	go run ./cmd/assetmanifest -out docs/BLOOD_PORT_SPECS/export/asset_manifest.json
//
// The output is deterministic: entries are sorted by path and no timestamps
// are embedded, so re-running on unchanged assets produces an identical file.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
)

const assetsRoot = "internal/gfx/assets"

// hdBuildingHeight mirrors gfx.hdBuildingHeight (internal/gfx/app.go:2051):
// the display height each building sprite is scaled to in the explore view.
func hdBuildingHeight(id string) float64 {
	switch id {
	case "market":
		return 112
	case "cottage":
		return 156
	case "chapel", "watchtower":
		return 204
	default: // tavern, smithy, dock_warehouse
		return 188
	}
}

// hdPropHeight mirrors gfx.hdPropHeight (internal/gfx/app.go:2157): the
// outdoor display height for each prop sprite. Interior props additionally
// carry their own TargetH via gfx.InteriorProps (see interiorPlacements).
func hdPropHeight(id string) float64 {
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
	case "chapel_pew", "chapel_pew_up_back", "chapel_pew_up_front":
		return 56
	case "chapel_candelabra":
		return 72
	case "chapel_font":
		return 60
	case "chapel_pulpit":
		return 84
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
	case "anvil":
		return 36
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

// --- manifest schema -------------------------------------------------------

type anchorPoint struct {
	U float64 `json:"u"`
	V float64 `json:"v"`
	W float64 `json:"w,omitempty"`
	H float64 `json:"h,omitempty"`
}

type buildingInfo struct {
	ID              string        `json:"id"`
	City            string        `json:"city"`
	Variant         int           `json:"variant"`
	AssetKey        string        `json:"asset_key"`
	TargetHeightPx  float64       `json:"target_height_px"`
	DoorAnchorX     float64       `json:"door_anchor_x"`
	DoorAnchorY     float64       `json:"door_anchor_y"`
	DoorStyle       string        `json:"door_style"`
	FootprintTilesW int           `json:"footprint_tiles_w"`
	FootprintTilesD int           `json:"footprint_tiles_d"`
	Windows         []anchorPoint `json:"windows,omitempty"`
	SmokePoints     []anchorPoint `json:"smoke_points,omitempty"`
	ForgeGlow       *anchorPoint  `json:"forge_glow,omitempty"`
	SignGlow        *anchorPoint  `json:"sign_glow,omitempty"`
}

type interiorPlacement struct {
	Zone      string   `json:"zone"`
	TargetHPx float64  `json:"target_h_px"`
	Layers    []int    `json:"layers"`
	Count     int      `json:"count"`
	FootRule  string   `json:"foot_rule"`
}

type propInfo struct {
	ID                    string              `json:"id"`
	DisplayHeightPx       float64             `json:"display_height_px"`
	AnchorX               float64             `json:"anchor_x"`
	InteriorPlacements    []interiorPlacement `json:"interior_placements,omitempty"`
	SeatProp              string              `json:"seat_prop,omitempty"`
	SeatVariants          []string            `json:"seat_variants,omitempty"`
	SeatSlotCount         int                 `json:"seat_slot_count,omitempty"`
}

type monsterInfo struct {
	ID             string   `json:"id"`
	Frames         []string `json:"frames"`
	TargetHeightPx float64  `json:"target_height_px"`
}

type paperdollInfo struct {
	Part       string `json:"part"`
	Folder     string `json:"folder"`
	CanvasW    int    `json:"canvas_w"`
	CanvasH    int    `json:"canvas_h"`
	DisplayPx  int    `json:"display_px_explore"`
	DisplaySrc string `json:"display_rule"`
}

type portraitInfo struct {
	Kind   string `json:"kind"`
	SizePx int    `json:"size_px"`
	Role   string `json:"role"`
}

type assetEntry struct {
	Path       string         `json:"path"`
	EmbedPath  string         `json:"embed_path"`
	Width      int            `json:"width"`
	Height     int            `json:"height"`
	Role       string         `json:"role"`
	Consumer   string         `json:"consumer"`
	TileKey    string         `json:"tile_key,omitempty"`
	Building   *buildingInfo  `json:"building,omitempty"`
	Prop       *propInfo      `json:"prop,omitempty"`
	Monster    *monsterInfo   `json:"monster,omitempty"`
	Paperdoll  *paperdollInfo `json:"paperdoll,omitempty"`
	Portrait   *portraitInfo  `json:"portrait,omitempty"`
}

type viewportStage struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	SourceScale int    `json:"source_scale"`
}

type manifest struct {
	Schema        string         `json:"schema"`
	Source        sourceInfo     `json:"source"`
	Conventions   conventions    `json:"conventions"`
	Viewports     []viewportStage `json:"viewport_stages"`
	TimeOfDay     timeOfDay      `json:"time_of_day"`
	Character     characterInfo  `json:"character"`
	Seating       seatingInfo    `json:"seating"`
	Assets        []assetEntry   `json:"assets"`
}

type sourceInfo struct {
	Repo        string `json:"repo"`
	Generator   string `json:"generator"`
	AssetsRoot  string `json:"assets_root"`
}

type conventions struct {
	HdTilePx          int     `json:"hd_tile_px"`
	LogicalTilePx     int     `json:"logical_tile_px"`
	ViewportWorldZoom float64 `json:"viewport_world_zoom"`
	Anchor            string  `json:"anchor"`
	Filter            string  `json:"filter"`
	Notes             string  `json:"notes"`
}

type timeOfDay struct {
	TerrainColorScale map[string][3]float64 `json:"terrain_color_scale"`
	NightSpriteTint   [3]float64            `json:"night_sprite_tint_rgb"`
	NightDoorTint     [3]float64            `json:"night_door_overlay_tint_rgb"`
	TreeDayTint       [3]float64            `json:"tree_day_tint_rgb"`
}

type characterInfo struct {
	CanvasW         int      `json:"canvas_w"`
	CanvasH         int      `json:"canvas_h"`
	BodyTypes       []string `json:"body_types"`
	DisplayHeightPx int      `json:"display_height_px_explore"`
	ScaleRule       string   `json:"scale_rule"`
	HeadParts       int      `json:"head_part_count"`
	WeaponParts     int      `json:"weapon_part_count"`
	Sockets         struct {
		TopY      int `json:"top_y"`
		BrowLineY int `json:"brow_line_y"`
		NeckY     int `json:"neck_y"`
		HipY      int `json:"hip_y"`
		HandX     int `json:"hand_x"`
		HandY     int `json:"hand_y"`
		OffHandX  int `json:"off_hand_x"`
		OffHandY  int `json:"off_hand_y"`
		FootY     int `json:"foot_y"`
		CapeNeckY int `json:"cape_neck_y"`
	} `json:"sockets"`
}

type seatingInfo struct {
	Rule          string `json:"rule"`
	TavernChairs  int    `json:"tavern_chair_count"`
	ChapelPewSlots int   `json:"chapel_pew_slot_count"`
}

// --- helpers ---------------------------------------------------------------

func pngSize(path string) (int, int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

func interiorMapRows(rows []string) *game.TileMap {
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

// interiorFootRule returns a short human-readable foot-baseline rule for an
// InteriorProp id, mirroring the placement code in internal/gfx/interior.go.
func interiorFootRule(zone game.ZoneType, id string) string {
	const px = "HD px; tile = 32"
	switch zone {
	case game.ZoneTavern:
		switch {
		case strings.HasPrefix(id, "tavern_counter_"):
			return "counter tile centre: footX=x*32+16, footY=y*32+30 (" + px + ")"
		case strings.HasPrefix(id, "beer_"):
			return "counter front-run baseline: footY=frontY*32+30, footX=frontX0*32+dx (dx 16/37/58/84/105) (" + px + ")"
		case id == "tavern_bed":
			return "bed run bottom tile: footX=x0*32+16, footY=y1*32+30 (" + px + ")"
		case id == "tavern_hearth" || id == "tavern_table_plain":
			return "tile centre baseline: footX=x*32+16, footY=y*32+30 (" + px + ")"
		case id == "barrel":
			return "tile centre baseline: footX=x*32+16, footY=y*32+30 (" + px + ")"
		case id == "planter":
			return "walkable planter: footX=x*32+16, footY=y*32+24 (" + px + ")"
		case strings.HasPrefix(id, "tavern_chair_"):
			return "seat-derived: footX=x*32+16, footY=y*32+30; back layer=-1, front layer=+1 (" + px + ")"
		}
	case game.ZoneChapel:
		switch {
		case id == "chapel_pulpit" || id == "chapel_candelabra":
			return "tile centre baseline: footX=x*32+16, footY=y*32+30 (" + px + ")"
		case id == "chapel_font":
			return "walkable font: footX=x*32+16, footY=y*32+24 (" + px + ")"
		case strings.HasPrefix(id, "chapel_pew"):
			return "pew run: footX=(x0+x1+1)*32/2, footY=y0*32+30; back layer=-1, front layer=+1 (" + px + ")"
		}
	}
	return ""
}

// collectInteriorPlacements aggregates gfx.InteriorProps output per prop id.
func collectInteriorPlacements() map[string][]interiorPlacement {
	out := map[string][]interiorPlacement{}
	type acc struct {
		zone  game.ZoneType
		target float64
		layers map[int]bool
		count int
	}
	accs := map[string]map[game.ZoneType]*acc{}
	for _, zc := range []struct {
		zone game.ZoneType
		rows []string
	}{
		{game.ZoneTavern, game.TavernInteriorRows()},
		{game.ZoneChapel, game.ChapelInteriorRows()},
	} {
		tm := interiorMapRows(zc.rows)
		for _, p := range gfx.InteriorProps(tm, zc.zone) {
			m := accs[p.ID]
			if m == nil {
				m = map[game.ZoneType]*acc{}
				accs[p.ID] = m
			}
			a := m[zc.zone]
			if a == nil {
				a = &acc{zone: zc.zone, layers: map[int]bool{}}
				m[zc.zone] = a
			}
			a.target = p.TargetH
			a.layers[p.Layer] = true
			a.count++
		}
	}
	for id, zones := range accs {
		for _, a := range zones {
			var layers []int
			for l := range a.layers {
				layers = append(layers, l)
			}
			sort.Ints(layers)
			out[id] = append(out[id], interiorPlacement{
				Zone:      string(a.zone),
				TargetHPx: a.target,
				Layers:    layers,
				Count:     a.count,
				FootRule:  interiorFootRule(a.zone, id),
			})
		}
		sort.Slice(out[id], func(i, j int) bool { return out[id][i].Zone < out[id][j].Zone })
	}
	return out
}

// seatStats counts derived seats per zone for the seating summary.
func seatStats() seatingInfo {
	info := seatingInfo{Rule: "SeatsForMap scans 'h' chair markers and contiguous 'p' pew runs; chairs emit tavern_chair_<variant>_{back,front} at SitP0ChairTargetH=32 with layer -1/+1, pews emit chapel_pew_up_{back,front} at TargetH=56"}
	for _, zc := range []struct {
		zone game.ZoneType
		rows []string
	}{
		{game.ZoneTavern, game.TavernInteriorRows()},
		{game.ZoneChapel, game.ChapelInteriorRows()},
	} {
		tm := interiorMapRows(zc.rows)
		for _, s := range game.SeatsForMap(tm, zc.zone) {
			switch s.Kind {
			case game.SeatChair:
				info.TavernChairs++
			case game.SeatPew:
				info.ChapelPewSlots++
			}
		}
	}
	return info
}

// classifyBuildingFile maps a buildings/*.png filename stem back to
// (city, building id, variant) using gfx.BuildingAssetKey conventions.
func classifyBuildingFile(stem string) (id, city string, variant int, ok bool) {
	for _, bid := range gfx.ProtoBuildingIDs() {
		for _, c := range gfx.ProtoBuildingCities() {
			for v := 0; v < gfx.ProtoBuildingVariantCount(bid); v++ {
				if gfx.BuildingAssetKey(c, bid, v) == stem {
					return bid, c, v, true
				}
			}
		}
	}
	return "", "", 0, false
}

func toAnchorPoints(pts []gfx.WindowPoint) []anchorPoint {
	if len(pts) == 0 {
		return nil
	}
	out := make([]anchorPoint, 0, len(pts))
	for _, p := range pts {
		out = append(out, anchorPoint{U: p.U, V: p.V, W: p.W, H: p.H})
	}
	return out
}

func ptrAnchor(p *gfx.WindowPoint) *anchorPoint {
	if p == nil {
		return nil
	}
	return &anchorPoint{U: p.U, V: p.V, W: p.W, H: p.H}
}

func main() {
	outPath := flag.String("out", "docs/BLOOD_PORT_SPECS/export/asset_manifest.json", "output JSON path")
	flag.Parse()

	interior := collectInteriorPlacements()
	seats := seatStats()

	var entries []assetEntry
	err := filepath.Walk(assetsRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".png" && ext != ".otf" {
			return nil
		}
		rel, _ := filepath.Rel("internal/gfx", path)
		embedPath := filepath.ToSlash(rel)
		entry := assetEntry{Path: filepath.ToSlash(path), EmbedPath: embedPath}
		if ext == ".png" {
			w, h, err := pngSize(path)
			if err != nil {
				return err
			}
			entry.Width, entry.Height = w, h
		}

		dir := filepath.ToSlash(filepath.Dir(embedPath))
		stem := strings.TrimSuffix(filepath.Base(embedPath), filepath.Ext(embedPath))
		switch {
		case dir == "assets/tiles":
			entry.Role = "terrain_tile"
			entry.Consumer = "tilemap.RenderHDTilemapGPU (base fill, autotiled walls, water/bridge overlays)"
			entry.TileKey = stem
		case dir == "assets/building_parts":
			entry.Role = "building_atlas"
			entry.Consumer = "procedural building renderer stamp atlas (proofgen -batlas)"
		case dir == "assets/sprites/buildings":
			entry.Role = "building"
			entry.Consumer = "explore drawList building sprite (Y-sorted, DoorAnchorX foot anchor, night window/forge/smoke FX)"
			if id, city, v, ok := classifyBuildingFile(stem); ok {
				meta, _ := gfx.BuildingMetaForVariant(id, city, v)
				b := &buildingInfo{
					ID: id, City: city, Variant: v,
					AssetKey:        gfx.BuildingAssetKey(city, id, v),
					TargetHeightPx:  hdBuildingHeight(id),
					DoorAnchorX:     meta.DoorAnchorX,
					DoorAnchorY:     meta.DoorAnchorY,
					DoorStyle:       string(meta.DoorStyle),
					FootprintTilesW: meta.FootprintW,
					FootprintTilesD: meta.FootprintD,
					Windows:         toAnchorPoints(meta.WindowPoints),
					SmokePoints:     toAnchorPoints(meta.SmokePoints),
					ForgeGlow:       ptrAnchor(meta.ForgeGlow),
					SignGlow:        ptrAnchor(meta.SignGlow),
				}
				entry.Building = b
			}
		case dir == "assets/sprites/monsters":
			entry.Role = "monster_sprite"
			entry.Consumer = "explore drawList monster sprite (idle frame; *_move.png is the walk frame)"
			id := strings.TrimSuffix(stem, "_move")
			entry.Monster = &monsterInfo{ID: id, Frames: []string{"idle", "move"}, TargetHeightPx: 54}
		case dir == "assets/sprites/props":
			entry.Role = "prop"
			entry.Consumer = "explore drawList prop sprite / InteriorProps furniture / SeatsForMap chair+pew layers"
			p := &propInfo{ID: stem, DisplayHeightPx: hdPropHeight(stem), AnchorX: 0.5}
			if pl, ok := interior[stem]; ok {
				p.InteriorPlacements = pl
			}
			switch {
			case strings.HasPrefix(stem, "tavern_chair_"):
				p.SeatProp = "tavern_chair"
				p.SeatVariants = []string{"down", "up", "side"}
			case strings.HasPrefix(stem, "chapel_pew"):
				p.SeatProp = "chapel_pew"
				p.SeatVariants = []string{"up"}
				p.SeatSlotCount = seats.ChapelPewSlots
			}
			entry.Prop = p
		case dir == "assets/sprites/portraits":
			entry.Role = "portrait"
			entry.Consumer = "dialogue/facility portrait box (drawPortraitBox) or tavern menu backdrop"
			if stem == "tavern_interior" {
				entry.Portrait = &portraitInfo{Kind: "scene_backdrop", Role: "tavern menu screen background"}
			} else {
				entry.Portrait = &portraitInfo{Kind: "npc_portrait", Role: "NPC dialogue + facility portrait (npc_* id)"}
			}
		case dir == "assets/sprites/scenery":
			switch stem {
			case "earth", "grass", "river", "stone":
				entry.Role = "ground_texture"
				entry.Consumer = "groundArt.bake terrain/ground detail textures (landscape.go)"
			default:
				entry.Role = "zone_backdrop"
				entry.Consumer = "zone/title backdrop sprite (Assets.Tiles[\"art_" + stem + "\"])"
			}
		case dir == "assets/sprites/paperdoll/head" || dir == "assets/sprites/paperdoll/weapon":
			entry.Role = "paperdoll_part"
			entry.Consumer = "PaperDollRenderer layered character part (headgear / held item)"
			spec := gfx.BaseCharacterSpec()
			entry.Paperdoll = &paperdollInfo{
				Part: stem, Folder: strings.TrimPrefix(dir, "assets/sprites/paperdoll/"),
				CanvasW: spec.CanvasWidth, CanvasH: spec.CanvasHeight,
				DisplayPx: 72, DisplaySrc: "uniform scale targetH=72 / canvasH=160 = 0.45 (snapPixelScale, FilterNearest)",
			}
		case dir == "assets/sprites/model":
			entry.Role = "reference_sheet"
			entry.Consumer = "authoring reference only; not loaded at runtime"
		case dir == "assets/sprites/paperdoll":
			entry.Role = "paperdoll_part"
			entry.Consumer = "PaperDollRenderer layered character part"
		case dir == "assets":
			switch stem {
			case "font":
				entry.Role = "font"
				entry.Consumer = "text/v2 UI font (FontSource)"
			case "icon":
				entry.Role = "ui_icon"
				entry.Consumer = "window/taskbar icon (LoadWindowIcons)"
			}
		default:
			entry.Role = "other"
			entry.Consumer = "embedded asset"
		}
		entries = append(entries, entry)
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "walk assets:", err)
		os.Exit(1)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })

	spec := gfx.BaseCharacterSpec()
	m := manifest{
		Schema: "consolord.blood_asset_manifest.v1",
		Source: sourceInfo{
			Repo:       "consolord",
			Generator:  "go run ./cmd/assetmanifest",
			AssetsRoot: assetsRoot,
		},
		Conventions: conventions{
			HdTilePx:          gfx.HDTilePx,
			LogicalTilePx:     8,
			ViewportWorldZoom: 4.0,
			Anchor:            "bottom-centre foot point: draw at (footX - w*anchorX, footY - h); anchorX=0.5 except buildings (DoorAnchorX) and interior props",
			Filter:            "nearest-neighbour (ebiten.FilterNearest), integer-snapped translations",
			Notes:             "All coordinates are HD pixels (32 px per map tile). The legacy 8 px grid is scaled x4 into the HD viewport. Sprites are uniformly scaled to target height (sx==sy).",
		},
		Viewports: []viewportStage{
			{Name: "explore_72", Label: "72px EXPLORE", Width: 58, Height: 72, SourceScale: 2},
			{Name: "canonical_160", Label: "160px BASE", Width: 128, Height: 160, SourceScale: 2},
			{Name: "card_inv_240", Label: "240px CARD/INV", Width: 192, Height: 240, SourceScale: 5},
			{Name: "detail_320", Label: "320px DETAIL", Width: 256, Height: 320, SourceScale: 5},
			{Name: "creation_400", Label: "400px CREATION", Width: 320, Height: 400, SourceScale: 5},
		},
		TimeOfDay: timeOfDay{
			TerrainColorScale: map[string][3]float64{
				"morning": {1.03, 0.99, 0.94},
				"noon":    {1.0, 1.0, 1.0},
				"evening": {1.06, 0.90, 0.78},
				"night":   {0.42, 0.53, 0.78},
			},
			NightSpriteTint:   [3]float64{0.48, 0.59, 0.81},
			NightDoorTint:     [3]float64{0.58, 0.66, 0.84},
			TreeDayTint:       [3]float64{0.85, 0.91, 0.84},
		},
		Character: characterInfo{
			CanvasW: spec.CanvasWidth, CanvasH: spec.CanvasHeight,
			BodyTypes:       gfx.AllBodyTypes,
			DisplayHeightPx: 72,
			ScaleRule:       "snapPixelScale(targetH=72, spriteH=160, upscale=false) -> 72/160 = 0.45, uniform sx==sy; bottom-centre anchor at foot baseline",
			HeadParts:       20,
			WeaponParts:     12,
		},
		Seating: seats,
		Assets:  entries,
	}
	m.Character.Sockets.TopY = spec.Sockets.TopY
	m.Character.Sockets.BrowLineY = spec.Sockets.BrowLineY
	m.Character.Sockets.NeckY = spec.Sockets.NeckY
	m.Character.Sockets.HipY = spec.Sockets.HipY
	m.Character.Sockets.HandX = spec.Sockets.HandX
	m.Character.Sockets.HandY = spec.Sockets.HandY
	m.Character.Sockets.OffHandX = spec.Sockets.OffHandX
	m.Character.Sockets.OffHandY = spec.Sockets.OffHandY
	m.Character.Sockets.FootY = spec.Sockets.FootY
	m.Character.Sockets.CapeNeckY = spec.Sockets.CapeNeckY

	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal:", err)
		os.Exit(1)
	}
	raw = append(raw, '\n')
	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(*outPath, raw, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", *outPath, len(entries), "assets")
}
