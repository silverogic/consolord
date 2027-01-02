package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
	"github.com/silverogic/consolord/internal/i18n"
)

// renderRefScenes writes the Blood-port render-parity reference scenes into
// outDir: a full-day and full-night Alderbury town HD composite plus the
// furnished tavern and chapel interiors, each with a JSON sidecar describing
// the camera, canvas, engine fixture and draw order. Run:
//
//	go run ./cmd/proofgen -refscenes docs/BLOOD_PORT_SPECS/export/ref
func renderRefScenes(outDir string) error {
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
	newEngine := func(city string, zone game.ZoneType, minutes int) *game.Engine {
		e, err := game.NewEngine(cat, bundle, "Aldric", "knight", 42)
		if err != nil {
			panic(err)
		}
		e.CityID = city
		e.Zone = zone
		e.DayMinutes = minutes
		e.Time = refTimeOfDay(minutes)
		e.Screen = game.ScreenExplore
		e.LoadCurrentMap()
		return e
	}

	const (
		townX0, townY0 = 0, 0
		townW, townH   = 60, 28 // alderbury town map size (map_variety_test.go)
		playerTX       = 30
		playerTY       = 15
	)

	// 1. Day town: full map at zoom 1, noon lighting, player + roster NPCs.
	dayEng := newEngine("alderbury", game.ZoneTown, 12*60)
	dayEng.Map.PlayerX, dayEng.Map.PlayerY = playerTX, playerTY
	dayPanel, err := renderTownPanelEx(dayEng, townX0, townY0, townW, townH, 1, false)
	if err != nil {
		return err
	}
	savePNG(filepath.Join(outDir, "ref_alderbury_town_1x.png"), dayPanel)
	writeRefSidecar(outDir, "ref_alderbury_town_1x", townW*32, townH*32, refSceneMeta{
		File:      "ref_alderbury_town_1x.png",
		Camera:    "tile_rect x0=0 y0=0 w=60 h=28 zoom=1 (1 canvas px = 1 HD px; in-game explore viewport adds x4 zoom)",
		Engine:    "city=alderbury zone=town day_minutes=720 time=noon seed=42 class=knight",
		Player:    fmt.Sprintf("tile %d,%d", playerTX, playerTY),
		NPCs:      refNPCList(dayEng),
		DrawOrder: "baked terrain ground -> wheat/bridge HD tile overlays -> entities Y-sorted by footY (layer -1/0/+1) -> contact+cast shadows (DayLight noon) -> sprites -> (no night tint)",
		Notes: []string{
			"rendered by cmd/proofgen -refscenes via renderTownPanelEx (proof compositor mirroring drawExplore)",
			"roster NPCs come from ui.RenderFullMapRGBAWithHD entity list at their schedule positions",
			"window glows, chimney smoke, motes and door overlays are not drawn in this proof path",
		},
	})

	// 2. Night town: identical fixture at 22:00 with night tints.
	nightEng := newEngine("alderbury", game.ZoneTown, 22*60)
	nightEng.Map.PlayerX, nightEng.Map.PlayerY = playerTX, playerTY
	nightPanel, err := renderTownPanelEx(nightEng, townX0, townY0, townW, townH, 1, true)
	if err != nil {
		return err
	}
	savePNG(filepath.Join(outDir, "ref_night_alderbury.png"), nightPanel)
	writeRefSidecar(outDir, "ref_night_alderbury", townW*32, townH*32, refSceneMeta{
		File:      "ref_night_alderbury.png",
		Camera:    "tile_rect x0=0 y0=0 w=60 h=28 zoom=1 (same view as ref_alderbury_town_1x.png)",
		Engine:    "city=alderbury zone=town day_minutes=1320 time=night seed=42 class=knight",
		Player:    fmt.Sprintf("tile %d,%d", playerTX, playerTY),
		NPCs:      refNPCList(nightEng),
		DrawOrder: "baked terrain x night ColorScale(0.42,0.53,0.78) -> entities Y-sorted -> shadows (DayLight night) -> sprites; nightFx entities + all buildings + trees x (0.48,0.59,0.81); trees also x day tint (0.85,0.91,0.84)",
		Notes: []string{
			"night tint approximates drawExplore ColorScale passes; lit windows/forge/sign glows and motes are NOT drawn",
			"NPC night tint applies to all roster NPCs (nightFx=true in app.go)",
		},
	})

	// 3. Tavern interior: full furnished hall incl. U-counter, kegs/mugs,
	//    roster bartender NPC and the player, on a padded canvas so tall prop
	//    overhangs are not clipped.
	tavEng := newEngine("alderbury", game.ZoneTavern, 10*60)
	tavEng.Map.PlayerX, tavEng.Map.PlayerY = 13, 11
	tavernImg := renderRefInteriorScene(tavEng)
	savePNG(filepath.Join(outDir, "ref_tavern_interior.png"), tavernImg)
	b := tavernImg.Bounds()
	writeRefSidecar(outDir, "ref_tavern_interior", b.Dx(), b.Dy(), refSceneMeta{
		File:   "ref_tavern_interior.png",
		Camera: "full interior map, 32px/tile, 96px padding around the shell for sprite overhang",
		Engine: "city=alderbury zone=tavern day_minutes=600 time=morning seed=42 class=knight",
		Player: fmt.Sprintf("tile %d,%d (spawn)", tavEng.Map.PlayerX, tavEng.Map.PlayerY),
		NPCs:   refNPCList(tavEng),
		DrawOrder: "baked interior shell (RenderHDInteriorRGBA: floor/walls/rug/ambient/glows/vignette) -> " +
			"InteriorProps + roster NPCs + player Y-sorted by (footY, layer, seq); layer -1 behind actor, +1 in front",
		Notes: []string{
			"includes modular ㄷ-counter (tavern_counter_*), beer_keg/beer_mug(s) overlays at layer +1, chairs via SeatsForMap",
			"roster NPCs from e.NPCStatesInCurrentZone (bartender schedule position at 10:00)",
		},
	})

	// 4. Chapel interior: pew layout (chapel_pew_up_back/front pairs),
	//    pulpit/candelabra/font props, bishop actor on the dais, player.
	chapEng := newEngine("alderbury", game.ZoneChapel, 10*60)
	chapEng.Map.PlayerX, chapEng.Map.PlayerY = 14, 12
	chapelImg := renderRefInteriorScene(chapEng)
	savePNG(filepath.Join(outDir, "ref_chapel_interior.png"), chapelImg)
	cb := chapelImg.Bounds()
	writeRefSidecar(outDir, "ref_chapel_interior", cb.Dx(), cb.Dy(), refSceneMeta{
		File:   "ref_chapel_interior.png",
		Camera: "full interior map, 32px/tile, 96px padding around the shell for sprite overhang",
		Engine: "city=alderbury zone=chapel day_minutes=600 time=morning seed=42 class=knight",
		Player: fmt.Sprintf("tile %d,%d", chapEng.Map.PlayerX, chapEng.Map.PlayerY),
		NPCs:   refNPCList(chapEng),
		DrawOrder: "baked interior shell (RenderHDInteriorRGBA + chapel floor pools) -> " +
			"InteriorProps (pew back/front pairs, pulpit, candelabra, font) + bishop actor + player Y-sorted by (footY, layer, seq)",
		Notes: []string{
			"pews: one chapel_pew_up_back (layer -1) + chapel_pew_up_front (layer +1) per contiguous 'p' run, TargetH 56",
			"bishop actor from ChapelBishopAt/ChapelBishopStillRGBA at ChapelBishopTargetH=72",
		},
	})
	return nil
}

func refTimeOfDay(minutes int) game.TimeOfDay {
	h := (minutes / 60) % 24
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

type refSceneMeta struct {
	File      string   `json:"file"`
	Camera    string   `json:"camera"`
	Engine    string   `json:"engine_fixture"`
	Player    string   `json:"player"`
	NPCs      []string `json:"npcs,omitempty"`
	DrawOrder string   `json:"draw_order"`
	Notes     []string `json:"notes,omitempty"`
}

// refNPCList reports the roster NPCs active in the engine's current zone.
func refNPCList(e *game.Engine) []string {
	var out []string
	for _, st := range e.NPCStatesInCurrentZone() {
		out = append(out, fmt.Sprintf("%s@%d,%d", st.ID, st.TileX, st.TileY))
	}
	sort.Strings(out)
	return out
}

func writeRefSidecar(outDir, name string, w, h int, m refSceneMeta) {
	raw, err := json.MarshalIndent(struct {
		Scene     string   `json:"scene"`
		Generated string   `json:"generated_by"`
		CanvasWH  [2]int   `json:"canvas_wh"`
		Camera    string   `json:"camera"`
		Engine    string   `json:"engine_fixture"`
		Player    string   `json:"player"`
		NPCs      []string `json:"npcs,omitempty"`
		DrawOrder string   `json:"draw_order"`
		Notes     []string `json:"notes,omitempty"`
	}{
		Scene:     name,
		Generated: "go run ./cmd/proofgen -refscenes " + filepath.ToSlash(outDir),
		CanvasWH:  [2]int{w, h},
		Camera:    m.Camera,
		Engine:    m.Engine,
		Player:    m.Player,
		NPCs:      m.NPCs,
		DrawOrder: m.DrawOrder,
		Notes:     m.Notes,
	}, "", "  ")
	if err != nil {
		panic(err)
	}
	raw = append(raw, '\n')
	path := filepath.Join(outDir, name+".json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", path)
}

// refInteriorLayer is one Y-sorted drawable in the interior composite.
type refInteriorLayer struct {
	sp      *image.RGBA
	footX   float64
	groundY float64
	layer   int
	seq     int
}

// renderRefInteriorScene composites the baked HD interior shell with all
// InteriorProps, roster NPC actors, the chapel bishop (chapel only) and the
// player on a padded canvas, mirroring the live explore (footY, layer) sort.
func renderRefInteriorScene(e *game.Engine) *image.RGBA {
	tm := e.Map
	zone := e.Zone
	const pad = 96
	base := gfx.RenderHDInteriorRGBA(tm, zone)
	out := image.NewRGBA(image.Rect(0, 0, base.Bounds().Dx()+pad*2, base.Bounds().Dy()+pad*2))
	draw.Draw(out, image.Rect(pad, pad, pad+base.Bounds().Dx(), pad+base.Bounds().Dy()), base, base.Bounds().Min, draw.Src)

	propCache := map[string]*image.RGBA{}
	var items []refInteriorLayer
	seq := 0
	addProp := func(id string, footX, footY, targetH, anchorX float64, layer int) {
		sp := propCache[id]
		if sp == nil {
			sp = loadPNG("internal/gfx/assets/sprites/props/" + id + ".png")
			propCache[id] = sp
		}
		h := int(math.Round(targetH))
		w := int(math.Round(float64(sp.Bounds().Dx()) * targetH / float64(sp.Bounds().Dy())))
		items = append(items, refInteriorLayer{sp: scaleNN(sp, w, h), footX: footX, groundY: footY, layer: layer, seq: seq})
		seq++
	}
	for _, p := range gfx.InteriorProps(tm, zone) {
		ax := p.AnchorX
		if ax <= 0 {
			ax = 0.5
		}
		addProp(p.ID, p.FootX, p.FootY, p.TargetH, ax, p.Layer)
	}
	// Roster NPC actors scheduled into this interior.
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
		raw := gfx.RenderAvatarStillRGBA(av, gfx.FacingFromString(st.Facing))
		if raw == nil {
			continue
		}
		items = append(items, refInteriorLayer{
			sp:      livePlayerSprite(raw),
			footX:   float64(st.TileX*32 + 16),
			groundY: float64(st.TileY*32 + 30),
			seq:     seq,
		})
		seq++
	}
	// Chapel bishop actor on the dais.
	if zone == game.ZoneChapel {
		if place, ok := gfx.ChapelBishopAt(tm); ok {
			if bsp := gfx.ChapelBishopStillRGBA(gfx.DirDown); bsp != nil {
				h := gfx.ChapelBishopTargetH
				w := int(math.Round(float64(bsp.Bounds().Dx()) * h / float64(bsp.Bounds().Dy())))
				items = append(items, refInteriorLayer{
					sp:      scaleNN(bsp, w, int(math.Round(h))),
					footX:   place.FootX,
					groundY: place.GroundY,
					seq:     seq,
				})
				seq++
			}
		}
	}
	// Player at 72px display height.
	spec := e.Player.Avatar
	if spec == (data.AvatarSpec{}) {
		spec = gfx.DefaultClassAvatar(e.Player.ClassID, "", "", "", "")
	}
	if raw := gfx.RenderAvatarStillRGBA(spec.Appearance(), gfx.DirDown); raw != nil {
		items = append(items, refInteriorLayer{
			sp:      livePlayerSprite(raw),
			footX:   float64(tm.PlayerX*32 + 16),
			groundY: float64(tm.PlayerY*32 + 30),
			seq:     seq,
		})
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
		x0 := int(math.Round(it.footX + float64(pad) - float64(b.Dx())*0.5))
		y0 := int(math.Round(it.groundY + float64(pad) - float64(b.Dy())))
		if b.Dy() == 72 {
			y0 += 4 // standing bob offset, same as npcp2 proof
		}
		blit(out, it.sp, x0, y0)
	}
	return out
}
