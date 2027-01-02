package main

import (
	"image"
	"image/color"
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
)

// tavernBarSceneOpts controls the proof renderer for the tavern-bar rework.
type tavernBarSceneOpts struct {
	minutes   int
	playerX   int
	playerY   int
	playerDir gfx.FacingDir
	bubble    bool
	night     bool
	// layerMode: 0 = full scene (counter + beer + characters), 1 = shell only,
	// 2 = shell + counter pieces, 3 = shell + counter + beer overlays.
	layerMode  int
	showNPC    bool
	showPlayer bool
}

// renderTavernBarScene renders the full scene using the live Y-sort rules.
func renderTavernBarScene(e *game.Engine, propCache map[string]*image.RGBA, o tavernBarSceneOpts) *image.RGBA {
	tm := e.Map
	img := gfx.RenderHDInteriorRGBA(tm, game.ZoneTavern)
	if o.layerMode == 1 {
		if o.night {
			img = tavernBarNightGrade(img)
		}
		return img
	}
	type item struct {
		sp      *image.RGBA
		footX   float64
		groundY float64
		layer   int
		seq     int
	}
	var items []item
	seq := 0
	for _, p := range gfx.InteriorProps(tm, game.ZoneTavern) {
		isCounter := strings.HasPrefix(p.ID, "tavern_counter_")
		isBeer := strings.HasPrefix(p.ID, "beer_")
		switch o.layerMode {
		case 2:
			if !isCounter {
				continue
			}
		case 3:
			if !isCounter && !isBeer {
				continue
			}
		case 4:
			// counter + beer + nothing else (used for isolated build-up)
			if !isCounter && !isBeer {
				continue
			}
		}
		sp := propCache[p.ID]
		if sp == nil {
			sp = loadPNG(filepath.Join("internal", "gfx", "assets", "sprites", "props", p.ID+".png"))
			propCache[p.ID] = sp
		}
		h := int(math.Round(p.TargetH))
		w := int(math.Round(float64(sp.Bounds().Dx()) * p.TargetH / float64(sp.Bounds().Dy())))
		items = append(items, item{
			sp: scaleNN(sp, w, h), footX: p.FootX, groundY: p.FootY, layer: p.Layer, seq: seq,
		})
		seq++
	}
	if o.showNPC {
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
			dir := gfx.FacingFromString(st.Facing)
			if dir == gfx.DirDown && st.Facing == "" {
				dir = gfx.DirDown
			}
			raw := gfx.RenderAvatarStillRGBA(av, dir)
			if raw == nil {
				continue
			}
			items = append(items, item{
				sp: livePlayerSprite(raw), footX: float64(st.TileX*32 + 16),
				groundY: float64(st.TileY*32 + 30), layer: 0, seq: seq,
			})
			seq++
		}
	}
	if o.showPlayer {
		raw := gfx.RenderAvatarStillRGBA(e.Player.Avatar, o.playerDir)
		if raw != nil {
			items = append(items, item{
				sp: livePlayerSprite(raw), footX: float64(o.playerX*32 + 16),
				groundY: float64(o.playerY*32 + 30), layer: 0, seq: seq,
			})
			seq++
		}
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
	if o.bubble && o.showNPC {
		for _, st := range e.NPCStatesInCurrentZone() {
			drawProofTalkBubble(img, st.TileX*32+16, st.TileY*32+30)
		}
	}
	if o.night {
		img = tavernBarNightGrade(img)
	}
	return img
}

// drawProofTalkBubble mirrors the live [E] talk bubble above a nearby NPC.
func drawProofTalkBubble(dst *image.RGBA, footX, footY int) {
	bx, by := footX-18, footY-66
	// panel
	for y := by; y < by+18; y++ {
		for x := bx; x < bx+36; x++ {
			if x < 0 || y < 0 || x >= dst.Bounds().Dx() || y >= dst.Bounds().Dy() {
				continue
			}
			dst.SetRGBA(x, y, color.RGBA{0x1B, 0x18, 0x22, 0xF2})
		}
	}
	drawRectOutlineProof(dst, bx, by, 36, 18, color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
	drawProofLabel(dst, bx+7, by+13, "[E]", color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
}

func drawRectOutlineProof(dst *image.RGBA, x, y, w, h int, c color.RGBA) {
	for xx := x; xx < x+w; xx++ {
		setClamped(dst, xx, y, c)
		setClamped(dst, xx, y+h-1, c)
	}
	for yy := y; yy < y+h; yy++ {
		setClamped(dst, x, yy, c)
		setClamped(dst, x+w-1, yy, c)
	}
}

func setClamped(dst *image.RGBA, x, y int, c color.RGBA) {
	if x < 0 || y < 0 || x >= dst.Bounds().Dx() || y >= dst.Bounds().Dy() {
		return
	}
	dst.SetRGBA(x, y, c)
}

// tavernBarNightGrade applies a cool night multiply and warm lantern pools
// (hearth, windows, bar keg) so the night proof shows the counter and keeper
// under evening tavern lighting.
func tavernBarNightGrade(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.RGBAAt(x, y)
			out.SetRGBA(x, y, color.RGBA{
				uint8(float64(c.R) * 0.54),
				uint8(float64(c.G) * 0.60),
				uint8(float64(c.B) * 0.82),
				0xFF,
			})
		}
	}
	warm := color.RGBA{0xFF, 0xC2, 0x70, 0xFF}
	glow := func(cx, cy, r int, col color.RGBA, str float64) {
		for y := cy - r; y <= cy+r; y++ {
			for x := cx - r; x <= cx+r; x++ {
				if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
					continue
				}
				dx, dy := float64(x-cx), float64(y-cy)
				d := math.Sqrt(dx*dx+dy*dy) / float64(r)
				if d >= 1 {
					continue
				}
				a := (1 - d) * (1 - d) * str
				c := out.RGBAAt(x, y)
				out.SetRGBA(x, y, color.RGBA{
					uint8(math.Min(255, float64(c.R)*(1-a)+float64(col.R)*a)),
					uint8(math.Min(255, float64(c.G)*(1-a)+float64(col.G)*a)),
					uint8(math.Min(255, float64(c.B)*(1-a)+float64(col.B)*a)),
					0xFF,
				})
			}
		}
	}
	// Hearth (3,1) and its fire mouth; warm windows; new bar keg/lantern pool.
	glow(3*32+16, 56, 190, color.RGBA{0xFF, 0x9A, 0x48, 0xFF}, 0.62)
	glow(3*32+16, 44, 90, color.RGBA{0xFF, 0xE0, 0x96, 0xFF}, 0.50)
	for _, wx := range []int{6, 18, 24} {
		glow(wx*32+16, 26, 95, warm, 0.38)
	}
	glow(9*32+16, 84, 165, warm, 0.48)
	// Table candles (approx centres of the 5 tables).
	for _, p := range [][2]int{{4, 6}, {13, 8}, {22, 6}, {4, 10}, {22, 10}} {
		glow(p[0]*32+16, p[1]*32+68, 78, color.RGBA{0xFF, 0xC8, 0x78, 0xFF}, 0.24)
	}
	return out
}

func composeProofSheet(panels []*image.RGBA, cols int, labels []string, pad int) *image.RGBA {
	if len(panels) == 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	cellW, cellH := 0, 0
	for _, p := range panels {
		if p.Bounds().Dx() > cellW {
			cellW = p.Bounds().Dx()
		}
		if p.Bounds().Dy() > cellH {
			cellH = p.Bounds().Dy()
		}
	}
	const labelH = 22
	rows := (len(panels) + cols - 1) / cols
	w := cols*(cellW+pad) + pad
	h := rows*(cellH+labelH+pad) + pad
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.RGBA{0x18, 0x14, 0x10, 0xFF}), image.Point{}, draw.Src)
	for i, p := range panels {
		r, c := i/cols, i%cols
		x := pad + c*(cellW+pad)
		y := pad + r*(cellH+labelH+pad)
		if i < len(labels) && labels[i] != "" {
			drawProofLabel(out, x, y+15, labels[i], color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
		}
		blit(out, p, x, y+labelH)
	}
	return out
}

func cropProof(src *image.RGBA, r image.Rectangle) *image.RGBA {
	sub := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(sub, sub.Bounds(), src, r.Min, draw.Src)
	return sub
}

// composeDialogueProof overlays a live-style dialogue box on a 2x tavern crop.
func composeDialogueProof(scene *image.RGBA, e *game.Engine, scale int) *image.RGBA {
	crop := image.Rect(5*32, 0, 16*32, 7*32)
	base := scaleNN(cropProof(scene, crop), crop.Dx()*scale, crop.Dy()*scale)
	boxH := 118
	out := image.NewRGBA(image.Rect(0, 0, base.Bounds().Dx(), base.Bounds().Dy()+boxH+16))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.RGBA{0x10, 0x0D, 0x0B, 0xFF}), image.Point{}, draw.Src)
	blit(out, base, 0, 0)
	bx, by, bw := 12, base.Bounds().Dy()+8, out.Bounds().Dx()-24
	for y := by; y < by+boxH; y++ {
		for x := bx; x < bx+bw; x++ {
			setClamped(out, x, y, color.RGBA{0x18, 0x14, 0x11, 0xF4})
		}
	}
	drawRectOutlineProof(out, bx, by, bw, boxH, color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
	drawRectOutlineProof(out, bx+3, by+3, bw-6, boxH-6, color.RGBA{0x5A, 0x46, 0x2A, 0xFF})

	name, role, line := "Innkeeper", "Alderbury Innkeeper", "Welcome in! Hot stew and cold ale are ready for you."
	if sts := e.NPCStatesInCurrentZone(); len(sts) > 0 {
		if npc, ok := e.Cat.NPCByID[sts[0].ID]; ok {
			if npc.Name.Get(i18n.LangEN) != "" {
				name = npc.Name.Get(i18n.LangEN)
			}
			if npc.Role.Get(i18n.LangEN) != "" {
				role = npc.Role.Get(i18n.LangEN)
			}
			if lines := data.NpcDialoguesAt(npc, e.DayMinutes); len(lines) > 0 {
				line = lines[0].Get(i18n.LangEN)
			}
		}
	}
	// Wrap ASCII dialogue line to fit the panel width.
	maxChars := (bw - 40) / 7
	if maxChars < 20 {
		maxChars = 20
	}
	words := strings.Fields(line)
	var rows []string
	cur := ""
	for _, w := range words {
		next := w
		if cur != "" {
			next = cur + " " + w
		}
		if len(next) > maxChars && cur != "" {
			rows = append(rows, cur)
			cur = w
		} else {
			cur = next
		}
	}
	if cur != "" {
		rows = append(rows, cur)
	}
	// Small portrait placeholder matching the dialogue box slot.
	port := image.Rect(bx+14, by+16, bx+14+86, by+16+86)
	for y := port.Min.Y; y < port.Max.Y; y++ {
		for x := port.Min.X; x < port.Max.X; x++ {
			setClamped(out, x, y, color.RGBA{0x3A, 0x2A, 0x1E, 0xFF})
		}
	}
	drawRectOutlineProof(out, port.Min.X, port.Min.Y, port.Dx(), port.Dy(), color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
	drawProofLabel(out, port.Min.X+10, port.Min.Y+48, "KEEPER", color.RGBA{0xFF, 0xE6, 0x94, 0xFF})
	tx := bx + 116
	drawProofLabel(out, tx, by+24, name+"  -  "+role, color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
	for i, r := range rows {
		drawProofLabel(out, tx, by+52+i*17, r, color.RGBA{0xF5, 0xE6, 0xD2, 0xFF})
	}
	talkLabel := "[E] talk across counter  (1/2)"
	drawProofLabel(out, bx+bw-len(talkLabel)*7-16, by+boxH-18, talkLabel, color.RGBA{0x9A, 0xD8, 0x8A, 0xFF})
	return out
}

// renderTavernBarProofs writes the tavern-bar rework proof set into outDir
// (default proof/tavern-bar).
func renderTavernBarProofs(outDir string) error {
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
	propCache := map[string]*image.RGBA{}

	// Before reference (old baked bartender + beer bar).
	beforePath := filepath.Join(outDir, "before_full_1x.png")
	var before *image.RGBA
	if _, err := os.Stat(beforePath); err == nil {
		before = loadPNG(beforePath)
	}

	// Day scene (10:00): keeper at (10,2), 72px BALD player at (10,4) facing up.
	dayEng := newNpcP2Engine(cat, bundle, "alderbury", game.ZoneTavern, 10*60)
	dayEng.Map.PlayerX, dayEng.Map.PlayerY = 10, 4
	dayOpts := tavernBarSceneOpts{
		minutes: 10 * 60, playerX: 10, playerY: 4, playerDir: gfx.DirUp,
		bubble: true, layerMode: 0, showNPC: true, showPlayer: true,
	}
	dayScene := renderTavernBarScene(dayEng, propCache, dayOpts)
	savePNG(filepath.Join(outDir, "after_full_scene_day_1x.png"), dayScene)

	// Night scene (22:00): keeper moves to (11,2), player at (11,4) facing up.
	nightEng := newNpcP2Engine(cat, bundle, "alderbury", game.ZoneTavern, 22*60)
	nightEng.Map.PlayerX, nightEng.Map.PlayerY = 11, 4
	nightOpts := tavernBarSceneOpts{
		minutes: 22 * 60, playerX: 11, playerY: 4, playerDir: gfx.DirUp,
		bubble: true, night: true, layerMode: 0, showNPC: true, showPlayer: true,
	}
	nightScene := renderTavernBarScene(nightEng, propCache, nightOpts)
	savePNG(filepath.Join(outDir, "night_full_scene_1x.png"), nightScene)

	// Furnished interior shell without characters (for furniture checks).
	plainMap := interiorMap(game.TavernInteriorRows())
	afterPlain := gfx.RenderHDInteriorFurnishedRGBA(plainMap, game.ZoneTavern)
	savePNG(filepath.Join(outDir, "after_full_1x.png"), afterPlain)

	// 4x bar-area close-ups: crop x=8..16, y=0..6 tiles (full 72px character).
	barCrop := image.Rect(8*32, 0, 16*32, 6*32)
	afterZoom := scaleNN(cropProof(dayScene, barCrop), barCrop.Dx()*4, barCrop.Dy()*4)
	savePNG(filepath.Join(outDir, "after_bar_zoom_4x.png"), afterZoom)
	savePNG(filepath.Join(outDir, "bald_south_approach_day_4x.png"), afterZoom)
	nightZoom := scaleNN(cropProof(nightScene, barCrop), barCrop.Dx()*4, barCrop.Dy()*4)
	savePNG(filepath.Join(outDir, "bald_south_approach_night_4x.png"), nightZoom)
	if before != nil {
		beforeZoom := scaleNN(cropProof(before, barCrop), barCrop.Dx()*4, barCrop.Dy()*4)
		savePNG(filepath.Join(outDir, "before_bar_zoom_4x.png"), beforeZoom)
		cmp := composeProofSheet(
			[]*image.RGBA{beforeZoom, afterZoom}, 1,
			[]string{
				"BEFORE: old tavern_bar prop - baked bartender + beer mugs + keg on the counter (4x)",
				"AFTER: clean modular counter (no baked person/beer), keeper NPC inside U-counter, keg + mugs on top; 72px BALD player at south side (4x)",
			}, 14,
		)
		savePNG(filepath.Join(outDir, "before_after_bar_compare.png"), cmp)
	}

	// Layered close-up panels (2x): shell | counter | counter+beer | full scene.
	shellOnly := renderTavernBarScene(dayEng, propCache, tavernBarSceneOpts{layerMode: 1})
	counterOnly := renderTavernBarScene(dayEng, propCache, tavernBarSceneOpts{layerMode: 2})
	counterBeer := renderTavernBarScene(dayEng, propCache, tavernBarSceneOpts{layerMode: 3})
	var panels []*image.RGBA
	var labels []string
	for _, item := range []struct {
		img   *image.RGBA
		label string
	}{
		{shellOnly, "1. Baked shell: floor, walls, clean wall bottle shelf (no tankards)"},
		{counterOnly, "2. Modular U (ㄷ, open north) counter: corners + h segments + side arms"},
		{counterBeer, "3. Beer overlays on countertop: beer_keg + beer_mug x3 + beer_mugs pair"},
		{dayScene, "4. Full Y-sort: keeper inside, 72px BALD player south + [E] talk bubble"},
	} {
		crop := image.Rect(8*32, 0, 16*32, 6*32)
		scaled := scaleNN(cropProof(item.img, crop), crop.Dx()*2, crop.Dy()*2)
		panels = append(panels, scaled)
		labels = append(labels, item.label)
	}
	savePNG(filepath.Join(outDir, "layered_closeup_grid.png"), composeProofSheet(panels, 2, labels, 12))

	// E dialogue + prompt shots (day and night).
	savePNG(filepath.Join(outDir, "dialogue_e_prompt_day_2x.png"), composeDialogueProof(dayScene, dayEng, 2))
	savePNG(filepath.Join(outDir, "dialogue_e_prompt_night_2x.png"), composeDialogueProof(nightScene, nightEng, 2))

	// Day/night side-by-side full scene compare.
	nightFull := scaleNN(nightScene, nightScene.Bounds().Dx()/2, nightScene.Bounds().Dy()/2)
	dayFull := scaleNN(dayScene, dayScene.Bounds().Dx()/2, dayScene.Bounds().Dy()/2)
	savePNG(filepath.Join(outDir, "day_night_full_compare.png"), composeProofSheet(
		[]*image.RGBA{dayFull, nightFull}, 1,
		[]string{"DAY 10:00 - keeper (10,2), 72px BALD player (10,4) south, [E] bubble", "NIGHT 22:00 - keeper (11,2), warm lantern pools, 72px BALD player (11,4)"},
		12,
	))

	// Asset sheet: every tavern-bar prop at 4x on dark matte with labels.
	var assetImgs []*image.RGBA
	var assetLabels []string
	for _, id := range []string{
		"tavern_bar", "tavern_counter_h", "tavern_counter_corner_left", "tavern_counter_corner_right",
		"tavern_counter_arm_left", "tavern_counter_arm_right", "beer_keg", "beer_mug", "beer_mugs",
	} {
		sp := loadPNG(filepath.Join("internal", "gfx", "assets", "sprites", "props", id+".png"))
		assetImgs = append(assetImgs, scaleNN(sp, sp.Bounds().Dx()*4, sp.Bounds().Dy()*4))
		assetLabels = append(assetLabels, id+".png ("+itoa(sp.Bounds().Dx())+"x"+itoa(sp.Bounds().Dy())+")")
	}
	savePNG(filepath.Join(outDir, "props_sheet_4x.png"), composeProofSheet(assetImgs, 5, assetLabels, 12))

	// Bedroom/tables unaffected proof crops (full interior 1x + right side).
	tableCrop := image.Rect(0, 2*32, 35*32, 14*32)
	savePNG(filepath.Join(outDir, "tables_bedroom_unaffected_1x.png"), cropProof(afterPlain, tableCrop))
	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
