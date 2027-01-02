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

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
	"github.com/silverogic/consolord/internal/i18n"
)

func npcP2TimeForMinutes(mins int) game.TimeOfDay {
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

func npcP2BaldPlayerAvatar() data.AvatarSpec {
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

func newNpcP2Engine(cat *data.Catalog, bundle *i18n.Bundle, city string, zone game.ZoneType, minutes int) *game.Engine {
	e, err := game.NewEngine(cat, bundle, "Bald Traveler", "knight", 42)
	if err != nil {
		panic(err)
	}
	e.CityID = city
	e.Zone = zone
	e.DayMinutes = minutes
	e.Time = npcP2TimeForMinutes(minutes)
	e.Screen = game.ScreenExplore
	e.Player.Avatar = npcP2BaldPlayerAvatar()
	e.LoadCurrentMap()
	return e
}

func drawProofLabel(dst *image.RGBA, x, y int, text string, c color.RGBA) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(c),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

// renderNpcP2Proofs writes the P2 multi-NPC town/interior/schedule/facility
// proof assets into outDir (default proof/npc-p2).
func renderNpcP2Proofs(outDir string) error {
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

	// 1. Multi-NPC town scene (all Alderbury town roster + legacy N actor)
	// with the 72px BALD player.
	dayEng := newNpcP2Engine(cat, bundle, "alderbury", game.ZoneTown, 10*60)
	dayPanel, err := renderTownPanel(dayEng, 4, 4, 48, 18, 1)
	if err != nil {
		return err
	}
	savePNG(filepath.Join(outDir, "npc_p2_town_alderbury_day_72px.png"), dayPanel)

	// 2. Schedule/time-of-day comparison: same town at 10:00 vs 22:00.
	nightEng := newNpcP2Engine(cat, bundle, "alderbury", game.ZoneTown, 22*60)
	nightPanel, err := renderTownPanel(nightEng, 4, 4, 48, 18, 1)
	if err != nil {
		return err
	}
	savePNG(filepath.Join(outDir, "npc_p2_town_alderbury_night_72px.png"), nightPanel)
	savePNG(filepath.Join(outDir, "npc_p2_schedule_day_vs_night.png"), composeNpcP2ScheduleSheet(dayPanel, nightPanel))

	// 3. Tavern interior scene with roaming roster bartender + 72px BALD player.
	tavEng := newNpcP2Engine(cat, bundle, "alderbury", game.ZoneTavern, 10*60)
	tavEng.Map.PlayerX, tavEng.Map.PlayerY = 11, 4
	tavPanel := renderNpcP2TavernScene(tavEng)
	savePNG(filepath.Join(outDir, "npc_p2_tavern_interior_72px.png"), tavPanel)

	// 4. Facility service NPC portraits (tavern/market/chapel/quests/travel x
	// 4 cities), generated from the same NpcSpecs the facility screens use.
	return writeNpcP2FacilityPortraits(outDir, cat)
}

func composeNpcP2ScheduleSheet(day, night *image.RGBA) *image.RGBA {
	const gap = 18
	const labelH = 24
	w := day.Bounds().Dx()
	h := labelH + day.Bounds().Dy() + gap + labelH + night.Bounds().Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRectA(out, 0, 0, w, h, color.RGBA{0x18, 0x15, 0x13, 0xFF})
	drawProofLabel(out, 8, 16, "NPC P2 SCHEDULE / TIME-OF-DAY: ALDERBURY 10:00 (DAY: GUARD PATROL, FARMER+STALLS UP) VS 22:00 (NIGHT: GUARD AT GATE, SERVICE NPCs SHIFT, FARMER HAT OFF)", color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	blit(out, day, 0, labelH)
	y2 := labelH + day.Bounds().Dy() + gap
	drawProofLabel(out, 8, y2+16, "ALDERBURY 22:00 (NIGHT) — SAME VIEWPORT; 72px BALD PLAYER (WARM SKIN, MILLER TUNIC, NO HAIR/HEADGEAR/BEARD)", color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	blit(out, night, 0, y2+labelH)
	return out
}

func renderNpcP2TavernScene(e *game.Engine) *image.RGBA {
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
			sp = loadPNG("internal/gfx/assets/sprites/props/" + p.ID + ".png")
			propCache[p.ID] = sp
		}
		h := int(math.Round(p.TargetH))
		w := int(math.Round(float64(sp.Bounds().Dx()) * p.TargetH / float64(sp.Bounds().Dy())))
		items = append(items, layerItem{sp: scaleNN(sp, w, h), footX: p.FootX, groundY: p.FootY, layer: p.Layer, seq: seq})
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
		raw := gfx.RenderAvatarStillRGBA(av, gfx.FacingFromString(st.Facing))
		if raw == nil {
			continue
		}
		items = append(items, layerItem{
			sp:      livePlayerSprite(raw),
			footX:   float64(st.TileX*32 + 16),
			groundY: float64(st.TileY*32 + 30),
			seq:     seq,
		})
		seq++
	}
	// 72px BALD player.
	if raw := gfx.RenderAvatarStillRGBA(e.Player.Avatar, gfx.DirDown); raw != nil {
		items = append(items, layerItem{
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
		x0 := int(math.Round(it.footX - float64(b.Dx())*0.5))
		y0 := int(math.Round(it.groundY - float64(b.Dy())))
		if b.Dy() == 72 {
			y0 += 4
		}
		blit(img, it.sp, x0, y0)
	}
	// Crop the main hall around the bar/keeper and player, 2x for readability.
	crop := image.Rect(4*32, 0, 24*32, 14*32)
	sub := image.NewRGBA(image.Rect(0, 0, crop.Dx(), crop.Dy()))
	draw.Draw(sub, sub.Bounds(), img, crop.Min, draw.Src)
	return scaleNN(sub, crop.Dx()*2, crop.Dy()*2)
}

func writeNpcP2FacilityPortraits(outDir string, cat *data.Catalog) error {
	cities := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	kinds := []string{"tavern", "market", "chapel", "quests", "travel"}
	const cell = 128
	const pad = 12
	const leftPad = 66
	const labelH = 20
	colW := cell + pad
	rowH := cell + labelH + pad
	w := leftPad + len(kinds)*colW
	h := labelH + pad + len(cities)*rowH
	sheet := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRectA(sheet, 0, 0, w, h, color.RGBA{0x1A, 0x17, 0x14, 0xFF})
	for ci, kind := range kinds {
		drawProofLabel(sheet, leftPad+ci*colW+4, 16, strings.ToUpper(kind), color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	}
	for ri, city := range cities {
		y := labelH + pad + ri*rowH
		drawProofLabel(sheet, 4, y+cell/2, strings.ToUpper(city), color.RGBA{0xF2, 0xEA, 0xD8, 0xFF})
		for ci, kind := range kinds {
			spec, ok := cat.NPCForService(city, kind)
			if !ok {
				continue
			}
			resolved, err := data.ResolveNpcSpec(spec)
			if err != nil {
				continue
			}
			av := resolved.Avatar
			portrait := gfx.RenderNpcPortraitRGBA(av, cell, "bust")
			x := leftPad + ci*colW
			fillRectA(sheet, x, y, cell, cell, color.RGBA{0x2A, 0x24, 0x2F, 0xFF})
			blit(sheet, nrgbaToRGBAProof(portrait), x, y)
			name := spec.Name.Get(i18n.LangEN)
			if len(name) > 19 {
				name = name[:19]
			}
			drawProofLabel(sheet, x, y+cell+14, name, color.RGBA{0x9E, 0xAA, 0xBE, 0xFF})
		}
	}
	return savePNGErr(filepath.Join(outDir, "npc_p2_facility_portraits.png"), sheet)
}

func savePNGErr(path string, im *image.RGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		return err
	}
	fmt.Println("wrote", path)
	return nil
}
