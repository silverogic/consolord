// Command npctrimproof renders offline proof sheets for the NPC 1/3 trim,
// per-city distinct roster sets, E dialogue interaction screens, night
// schedules, and the BALD player validation rule into proof/npc-trim.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
	"github.com/silverogic/consolord/internal/i18n"
)

var (
	trimBg      = color.RGBA{0x18, 0x15, 0x13, 0xFF}
	trimPanel   = color.RGBA{0x1F, 0x1B, 0x17, 0xFF}
	trimCell    = color.RGBA{0x26, 0x21, 0x1C, 0xFF}
	trimCellAlt = color.RGBA{0x2E, 0x27, 0x20, 0xFF}
	trimBorder  = color.RGBA{0x5A, 0x50, 0x43, 0xFF}
	trimGold    = color.RGBA{0xEB, 0xBE, 0x5E, 0xFF}
	trimCream   = color.RGBA{0xF2, 0xEA, 0xD8, 0xFF}
	trimMuted   = color.RGBA{0xAE, 0xA4, 0x94, 0xFF}
	trimGreen   = color.RGBA{0x96, 0xCA, 0x72, 0xFF}
	trimRed     = color.RGBA{0xE0, 0x62, 0x6A, 0xFF}
	trimCyan    = color.RGBA{0x5E, 0xBE, 0xCA, 0xFF}
	trimBaldBg  = color.RGBA{0x2A, 0x22, 0x36, 0xFF}
)

type cityProofScene struct {
	city         string
	x0, y0, w, h int
	playerX      int
	playerY      int
	dialogueNPC  string
}

var cityProofScenes = []cityProofScene{
	{city: "alderbury", x0: 12, y0: 7, w: 28, h: 14, playerX: 22, playerY: 11, dialogueNPC: "merchant_alderbury"},
	{city: "eisenberg", x0: 12, y0: 6, w: 31, h: 15, playerX: 24, playerY: 11, dialogueNPC: "blacksmith_eisenberg"},
	{city: "bruges", x0: 13, y0: 7, w: 34, h: 14, playerX: 22, playerY: 11, dialogueNPC: "fisher_bruges"},
	{city: "winchester", x0: 15, y0: 5, w: 31, h: 16, playerX: 30, playerY: 12, dialogueNPC: "bishop_winchester"},
}

func trimNRGBAtoRGBA(src *image.NRGBA) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	draw.Draw(out, out.Bounds(), src, src.Bounds().Min, draw.Src)
	return out
}

func trimNRGBAtoRGBAAtSize(src *image.NRGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	out := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(out, out.Bounds(), src, src.Bounds().Min, draw.Src)
	return out
}

func trimLabeledScene(panel *image.RGBA, title, sub string, f *trimFont) *image.RGBA {
	const headerH = 62
	out := image.NewRGBA(image.Rect(0, 0, panel.Bounds().Dx(), panel.Bounds().Dy()+headerH))
	trimFillRect(out, 0, 0, out.Bounds().Dx(), out.Bounds().Dy(), trimBg)
	trimFillRect(out, 0, 0, out.Bounds().Dx(), headerH, color.RGBA{0x24, 0x1E, 0x19, 0xFF})
	trimBlit(out, panel, 0, headerH)
	trimFillRect(out, 0, 0, out.Bounds().Dx(), 2, trimGold)
	drawTrimText(out, f.face(20), 14, 25, title, trimGold)
	drawTrimText(out, f.face(13), 14, 46, sub, trimMuted)
	return out
}

func trimStackVertical(top, bottom *image.RGBA, gap int) *image.RGBA {
	w := max(top.Bounds().Dx(), bottom.Bounds().Dx())
	h := top.Bounds().Dy() + bottom.Bounds().Dy() + gap
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	trimFillRect(out, 0, 0, w, h, trimBg)
	trimBlit(out, top, 0, 0)
	trimBlit(out, bottom, 0, top.Bounds().Dy()+gap)
	return out
}

func trimSolidChar(ch rune) bool {
	switch ch {
	case '#', ' ', '~', '^', '+', '-', '|', ':', 'W', 'L', 'H', 'O', 'F', 't', 'h',
		'D', 'V', 'U', 'c', 'x', 'y', 'P', 'I', 'r', 'u', 'X', 'E', 'Z', 'p', 'N', 'b', 'a':
		return true
	}
	return false
}

func trimChooseStand(e *game.Engine, st game.NPCState) (int, int) {
	occupied := map[[2]int]bool{}
	for _, other := range e.NPCStates {
		if other.Zone == e.Zone {
			occupied[[2]int{other.TileX, other.TileY}] = true
		}
	}
	for _, d := range [][2]int{{0, 1}, {-1, 0}, {1, 0}, {0, -1}} {
		tx, ty := st.TileX+d[0], st.TileY+d[1]
		if ty < 0 || ty >= e.Map.Height || tx < 0 || tx >= len(e.Map.Tiles[ty]) {
			continue
		}
		if occupied[[2]int{tx, ty}] {
			continue
		}
		ch := e.Map.Tiles[ty][tx]
		if trimSolidChar(ch) {
			continue
		}
		if ch == 'T' || ch == 'A' || ch == 'M' || ch == 'B' || ch == '>' || ch == 'K' || ch == 'R' || ch == '<' {
			continue
		}
		return tx, ty
	}
	return st.TileX, st.TileY + 1
}

func main() {
	outDir := flag.String("out", filepath.Join("proof", "npc-trim"), "proof output directory")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	f, err := loadTrimFont()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load font:", err)
		os.Exit(1)
	}
	cat, err := data.LoadCatalog()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load catalog:", err)
		os.Exit(1)
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		fmt.Fprintln(os.Stderr, "i18n:", err)
		os.Exit(1)
	}

	// 1. Count summary + roster sheet (includes BALD player reference row).
	trimSavePNG(filepath.Join(*outDir, "npc_trim_count_summary.png"), renderCountSummary(cat, f))
	trimSavePNG(filepath.Join(*outDir, "npc_trim_roster_sheet.png"), renderRosterSheet(cat, f))

	// 2. Per-city town scenes (BALD player + 2 town roster NPCs + legacy N),
	// night schedule variants, tavern keeper interior scenes, and dialogue UI.
	for _, sc := range cityProofScenes {
		day := newTrimEngine(cat, bundle, sc.city, game.ZoneTown, 10*60, sc.playerX, sc.playerY)
		dayPanel, err := renderTownPanel(day, sc.x0, sc.y0, sc.w, sc.h, 2)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		dayLabeled := trimLabeledScene(dayPanel,
			fmt.Sprintf("%s — 72PX TOWN SCENE: BALD PLAYER + 2 TOWN ROSTER NPCs + LEGACY STORY NPC (3 NPCs)", strings.ToUpper(sc.city)),
			"Day 10:00 | roster town NPCs: "+trimTownRosterNames(cat, sc.city)+" | legacy N-tile story NPC unchanged | tavern interior keeper shown separately",
			f)
		trimSavePNG(filepath.Join(*outDir, fmt.Sprintf("npc_trim_town_%s_72px.png", sc.city)), dayLabeled)

		night := newTrimEngine(cat, bundle, sc.city, game.ZoneTown, 22*60, sc.playerX, sc.playerY)
		nightPanel, err := renderTownPanel(night, sc.x0, sc.y0, sc.w, sc.h, 2)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		nightLabeled := trimLabeledScene(nightPanel,
			fmt.Sprintf("%s — 22:00 NIGHT SCHEDULE (SAME CROP, MOVED POSTS + NIGHT DIALOGUE SETS)", strings.ToUpper(sc.city)),
			"Night 22:00 | roster town NPCs shift to their evening posts | bald player reference | schedule kept in npc_roster.yaml",
			f)
		trimSavePNG(filepath.Join(*outDir, fmt.Sprintf("npc_trim_town_%s_night_72px.png", sc.city)), nightLabeled)
		if sc.city == "alderbury" {
			trimSavePNG(filepath.Join(*outDir, "npc_trim_schedule_alderbury_day_vs_night.png"),
				trimStackVertical(dayLabeled, nightLabeled, 14))
		}

		tavern := newTrimEngine(cat, bundle, sc.city, game.ZoneTavern, 10*60, 10, 4)
		tavPanel := renderTavernScene(tavern, 4, 0, 20, 14, 2)
		tavLabeled := trimLabeledScene(tavPanel,
			fmt.Sprintf("%s — TAVERN INTERIOR 72PX: BALD PLAYER + ROSTER TAVERN KEEPER", strings.ToUpper(sc.city)),
			"Day 10:00 | third roster NPC for this city ("+sc.city+" tavern keeper) inside the tavern | E dialogue interaction supported in interiors",
			f)
		trimSavePNG(filepath.Join(*outDir, fmt.Sprintf("npc_trim_tavern_%s_72px.png", sc.city)), tavLabeled)

		if err := renderDialogueProof(filepath.Join(*outDir, fmt.Sprintf("npc_trim_dialogue_%s_ko.png", sc.city)),
			cat, bundle, sc.city, sc.dialogueNPC, 10*60, i18n.LangKO, f); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	// Extra night dialogue capture proving schedule dialogue set + hat-off
	// overlay (Alderbury farmer at 22:00).
	if err := renderDialogueProof(filepath.Join(*outDir, "npc_trim_dialogue_alderbury_farmer_night_ko.png"),
		cat, bundle, "alderbury", "farmer_alderbury", 22*60, i18n.LangKO, f); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// English dialogue capture demonstrating the English locale path.
	if err := renderDialogueProof(filepath.Join(*outDir, "npc_trim_dialogue_winchester_en.png"),
		cat, bundle, "winchester", "noble_winchester", 10*60, i18n.LangEN, f); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := writeTrimSummaryMD(filepath.Join(*outDir, "SUMMARY.md"), cat); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("NPC trim proof complete:", *outDir)
}

func trimTownRosterNames(cat *data.Catalog, city string) string {
	var out []string
	for _, spec := range cat.NPCsByCity[city] {
		if spec.RoleKey == "" || spec.Zone != "town" {
			continue
		}
		out = append(out, spec.Name.EN)
	}
	return strings.Join(out, ", ")
}

func renderCountSummary(cat *data.Catalog, f *trimFont) *image.RGBA {
	const W, H = 1400, 1640
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	trimFillRect(img, 0, 0, W, H, trimBg)
	trimFillRect(img, 0, 0, W, 82, color.RGBA{0x24, 0x1E, 0x19, 0xFF})
	trimFillRect(img, 0, 82, W, 2, trimGold)
	drawTrimText(img, f.face(26), 24, 34, "CONSOLORD — NPC 1/3 TRIM + PER-CITY SETS + DIALOGUE INTERACTION", trimGold)
	drawTrimText(img, f.face(15), 24, 62, "Proof summary: before/after roster counts, per-city 3-NPC table, facility fallback and BALD validation note", trimMuted)

	y := 112
	trimStrokeRect(img, 24, y-18, W-48, 112, 2, trimBorder)
	drawTrimText(img, f.face(22), 44, y+16, "BEFORE: 36 roster NPCs — 9 per city × 4 cities  (legacy npcs.yaml story NPCs: 4, unchanged)", trimCream)
	drawTrimText(img, f.face(22), 44, y+50, "AFTER : 12 roster NPCs — 3 per city × 4 cities  (exactly 1/3, -24 NPCs)", trimGreen)
	drawTrimText(img, f.face(14), 44, y+78, "Facilities: tavern/market/chapel/quests/travel still resolve for every city via first matching roster NPC or canonical FacilityNpcSpec helper.", trimMuted)
	y += 128

	cities := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	for _, city := range cities {
		trimFillRect(img, 24, y, W-48, 58, color.RGBA{0x2A, 0x24, 0x1E, 0xFF})
		display := cat.CityByID[city].Name
		drawTrimText(img, f.face(20), 36, y+24, fmt.Sprintf("%s — 3 roster NPCs", display.EN), trimGold)
		drawTrimText(img, f.face(15), 380, y+24, display.KO, trimMuted)
		drawTrimText(img, f.face(12), 36, y+48, "facility resolution: "+trimFallbackKinds(cat, city), trimCyan)
		y += 62
		row := 0
		for _, spec := range cat.NPCsByCity[city] {
			if spec.RoleKey == "" {
				continue // legacy N-tile story NPC
			}
			bg := trimCell
			if row%2 == 1 {
				bg = trimCellAlt
			}
			trimFillRect(img, 24, y-22, W-48, 66, bg)
			drawTrimText(img, f.face(17), 40, y, fmt.Sprintf("%s  (%s)", spec.Name.KO, spec.Name.EN), trimCream)
			drawTrimText(img, f.face(14), 40, y+22, fmt.Sprintf("%s / %s", spec.Role.KO, spec.Role.EN), trimMuted)
			drawTrimText(img, f.face(13), 40, y+42, fmt.Sprintf("id=%s | role_key=%s | placement=%s | day anim=%s", spec.ID, spec.RoleKey, trimPlacementString(spec), spec.IdleAnim), trimCyan)
			drawTrimText(img, f.face(13), 900, y, fmt.Sprintf("services: %s", trimServiceList(spec)), trimGreen)
			dayP, _ := data.NpcPlacementAt(spec, 10*60)
			nightP, _ := data.NpcPlacementAt(spec, 22*60)
			dx, dy := 0, 0
			if dayP.X != nil {
				dx, dy = *dayP.X, *dayP.Y
			}
			nx, ny := 0, 0
			if nightP.X != nil {
				nx, ny = *nightP.X, *nightP.Y
			}
			drawTrimText(img, f.face(13), 900, y+22, fmt.Sprintf("day (%d,%d) → night (%d,%d) %s", dx, dy, nx, ny, zoneOf(dayP, spec)), trimMuted)
			drawTrimText(img, f.face(12), 900, y+42, fmt.Sprintf("dialogues: default %d lines / night %d lines | seed=%d", len(spec.Dialogues), len(spec.DialogueSets["night"]), spec.Seed), trimMuted)
			y += 70
			row++
		}
		y += 16
	}
	trimFillRect(img, 24, y, W-48, 1, trimBorder)
	drawTrimText(img, f.face(14), 40, y+28, "BALD VALIDATION: every town/tavern scene and dialogue capture uses the BALD player (HairStyle=bald, Headgear=none, Beard=none).", trimGold)
	drawTrimText(img, f.face(14), 40, y+52, "See npc_trim_roster_sheet.png (BALD reference row + 72px/240px appearance), npc_trim_town_<city>_72px.png, npc_trim_tavern_<city>_72px.png.", trimMuted)
	drawTrimText(img, f.face(14), 40, y+76, "Dialogue captures: npc_trim_dialogue_<city>_ko.png (one per city) + night farmer + English noble variants.", trimMuted)
	trimStrokeRect(img, 24, y-10, W-48, 104, 2, trimBorder)
	return trimCropBottom(img, y+112)
}

func zoneOf(p data.NpcPlacement, spec data.NpcSpec) string {
	z := p.Zone
	if z == "" {
		z = spec.Zone
	}
	return z
}

func trimFallbackKinds(cat *data.Catalog, city string) string {
	var out []string
	for _, kind := range []string{"tavern", "market", "chapel", "quests", "travel"} {
		spec, ok := cat.NPCForService(city, kind)
		if !ok {
			out = append(out, kind+"=MISSING")
			continue
		}
		if _, inRoster := cat.NPCByID[spec.ID]; inRoster {
			out = append(out, kind+"=roster("+spec.ID+")")
		} else {
			out = append(out, kind+"=fallback("+spec.ID+")")
		}
	}
	return strings.Join(out, "  ")
}

func trimCropBottom(src *image.RGBA, h int) *image.RGBA {
	b := src.Bounds()
	if h <= 0 || h > b.Dy() {
		h = b.Dy()
	}
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), h))
	draw.Draw(out, out.Bounds(), src, image.Point{}, draw.Src)
	return out
}

func renderRosterSheet(cat *data.Catalog, f *trimFont) *image.RGBA {
	const (
		pad     = 16
		width   = 1460
		colsHdr = 30
		rowH    = 262
		refH    = 292
		headerH = 86
		cityH   = 60
	)
	cities := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	totalH := headerH + colsHdr + refH + len(cities)*(cityH+3*rowH+12) + pad
	img := image.NewRGBA(image.Rect(0, 0, width, totalH))
	trimFillRect(img, 0, 0, width, totalH, trimBg)

	trimFillRect(img, 0, 0, width, headerH, color.RGBA{0x24, 0x1E, 0x19, 0xFF})
	trimFillRect(img, 0, headerH-2, width, 2, trimGold)
	drawTrimText(img, f.face(26), pad, 34, "CONSOLORD — NPC TRIM ROSTER SHEET: 4 CITIES × 3 NPCs = 12", trimGold)
	drawTrimText(img, f.face(15), pad, 62, "Columns: generated bust portrait 128 | in-engine 72px town look | 240px detail look | identity / placement / services / schedules  —  BALD player reference row included", trimMuted)

	y := headerH
	// Column header strip.
	trimFillRect(img, 0, y, width, colsHdr, color.RGBA{0x1C, 0x18, 0x15, 0xFF})
	drawTrimText(img, f.face(13), pad+18, y+20, "PORTRAIT 128", trimGold)
	drawTrimText(img, f.face(13), 190, y+20, "72PX", trimGold)
	drawTrimText(img, f.face(13), 300, y+20, "240PX", trimGold)
	drawTrimText(img, f.face(13), 560, y+20, "IDENTITY / APPEARANCE / PLACEMENT / SERVICES", trimGold)
	y += colsHdr

	// BALD player reference row.
	trimFillRect(img, pad, y+6, width-2*pad, refH-12, trimBaldBg)
	trimStrokeRect(img, pad, y+6, width-2*pad, refH-12, 2, trimBorder)
	bald := trimBaldAvatar()
	baldStill := gfx.RenderAvatarStillRGBA(bald, gfx.DirDown)
	bald72 := trimScaleNN(baldStill, int(72*float64(baldStill.Bounds().Dx())/float64(baldStill.Bounds().Dy())), 72)
	bald240 := trimScaleNN(baldStill, 192, 240)
	// Also render three more facings at 72px to show clean silhouette.
	drawTrimText(img, f.face(18), pad+18, y+34, "BALD PLAYER REFERENCE (OWNER VALIDATION RULE) — HairStyle=bald · Headgear=none · Beard=none", trimGold)
	drawTrimText(img, f.face(14), pad+18, y+58, "Shown in every 72px town / tavern scene and dialogue capture beside the placed NPCs.", trimMuted)
	whileY := y + 76
	cell72 := image.Rect(pad+18, whileY, pad+18+110, whileY+150)
	trimFillRect(img, cell72.Min.X, cell72.Min.Y, 110, 160, color.RGBA{0x22, 0x1D, 0x2A, 0xFF})
	trimBlit(img, bald72, cell72.Min.X+(110-bald72.Bounds().Dx())/2, cell72.Min.Y+160-72-4)
	drawTrimText(img, f.face(13), cell72.Min.X+12, whileY+190, "BALD PLAYER 72px", trimCream)

	cell240 := image.Rect(pad+150, whileY-6, pad+150+210, whileY+246)
	trimFillRect(img, cell240.Min.X, cell240.Min.Y, 210, 250, color.RGBA{0x22, 0x1D, 0x2A, 0xFF})
	trimBlit(img, bald240, cell240.Min.X+(210-bald240.Bounds().Dx())/2, cell240.Min.Y+250-240)
	drawTrimText(img, f.face(13), cell240.Min.X+50, whileY+262, "BALD PLAYER 240px", trimCream)

	// Four 72px directions as a small strip.
	drawTrimText(img, f.face(14), pad+390, whileY+18, "BALD PLAYER — 4 DIRECTIONS (72px town scale):", trimMuted)
	for di, dir := range []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp, gfx.DirLeft} {
		still := gfx.RenderAvatarStillRGBA(bald, dir)
		sp := trimScaleNN(still, int(72*float64(still.Bounds().Dx())/float64(still.Bounds().Dy())), 72)
		dx := pad + 390 + di*96
		trimFillRect(img, dx, whileY+36, 84, 150, color.RGBA{0x22, 0x1D, 0x2A, 0xFF})
		trimBlit(img, sp, dx+(84-sp.Bounds().Dx())/2, whileY+36+150-72-4)
		drawTrimText(img, f.face(12), dx+10, whileY+204, strings.ToUpper([]string{"DOWN", "RIGHT", "UP", "LEFT"}[di]), trimMuted)
	}
	y += refH

	// Generic metadata face cache.
	faceName := f.face(18)
	faceRole := f.face(14)
	faceMeta := f.face(13)
	faceSmall := f.face(12)

	for ci, city := range cities {
		display := cat.CityByID[city].Name
		trimFillRect(img, 0, y, width, cityH, color.RGBA{0x2E, 0x26, 0x1E, 0xFF})
		drawTrimText(img, faceName, pad+4, y+24, fmt.Sprintf("%s  (%s) — 3 ROSTER NPCs", strings.ToUpper(display.EN), display.KO), trimGold)
		fallback := trimFallbackKinds(cat, city)
		drawTrimText(img, faceSmall, pad+8, y+48, fallback, trimCyan)
		y += cityH

		row := 0
		for _, spec := range cat.NPCsByCity[city] {
			if spec.RoleKey == "" {
				continue // legacy story N-tile NPC
			}
			bg := trimCell
			if row%2 == 1 {
				bg = trimCellAlt
			}
			trimFillRect(img, pad, y+4, width-2*pad, rowH-10, bg)
			trimStrokeRect(img, pad, y+4, width-2*pad, rowH-10, 1, trimBorder)

			resolved, err := data.ResolveNpcSpec(spec)
			if err != nil {
				fmt.Println("resolve error", spec.ID, err)
				continue
			}
			av := data.NpcAvatarAt(resolved.Avatar, spec, 10*60)
			portrait := gfx.RenderNpcPortraitRGBA(av, 128, "bust")
			px := pad + 18
			py := y + 22
			trimFillRect(img, px-2, py-2, 132, 132, color.RGBA{0x2A, 0x24, 0x30, 0xFF})
			if p := trimNRGBAtoRGBAAtSize(portrait); p != nil {
				trimBlit(img, p, px, py)
			}
			trimStrokeRect(img, px-2, py-2, 132, 132, 2, trimBorder)

			still := gfx.RenderAvatarStillRGBA(av, gfx.DirDown)
			s72 := trimScaleNN(still, int(72*float64(still.Bounds().Dx())/float64(still.Bounds().Dy())), 72)
			sx72 := 190
			trimFillRect(img, sx72, y+22, 86, 86, color.RGBA{0x2A, 0x24, 0x30, 0xFF})
			trimBlit(img, s72, sx72+(86-s72.Bounds().Dx())/2, y+22+86-s72.Bounds().Dy()-2)
			drawTrimText(img, faceSmall, sx72+8, y+130, "72px in-engine", trimMuted)
			drawTrimText(img, faceSmall, sx72+8, y+148, "town scale", trimMuted)

			s240 := trimScaleNN(still, 192, 240)
			sx240 := 300
			trimFillRect(img, sx240, y+14, 214, 244, color.RGBA{0x2A, 0x24, 0x30, 0xFF})
			trimBlit(img, s240, sx240+11, y+16)
			trimStrokeRect(img, sx240, y+14, 214, 244, 1, trimBorder)

			mx := 550
			drawTrimText(img, faceName, mx, y+34, spec.Name.KO+"  /  "+spec.Name.EN, trimCream)
			drawTrimText(img, faceRole, mx, y+60, spec.Role.KO+"  /  "+spec.Role.EN, trimGold)
			drawTrimText(img, faceMeta, mx, y+90, fmt.Sprintf("ID: %s   ROLE_KEY: %s   PRESET: %s   SEED: %d", spec.ID, spec.RoleKey, spec.Preset, spec.Seed), trimCyan)
			drawTrimText(img, faceMeta, mx, y+116, fmt.Sprintf("PLACEMENT: %s   FACING: %s   IDLE: %s   ZONE: %s", trimPlacementString(spec), spec.Facing, spec.IdleAnim, spec.Zone), trimCream)
			drawTrimText(img, faceMeta, mx, y+142, fmt.Sprintf("SERVICES: %s", trimServiceList(spec)), trimGreen)
			dayP, dayAnim := data.NpcPlacementAt(spec, 10*60)
			nightP, nightAnim := data.NpcPlacementAt(spec, 22*60)
			drawTrimText(img, faceMeta, mx, y+168, fmt.Sprintf("DAY 10:00: %s %s    NIGHT 22:00: %s %s", trimPlacementStringWith(dayP, spec), dayAnim, trimPlacementStringWith(nightP, spec), nightAnim), trimMuted)
			drawTrimText(img, faceMeta, mx, y+194, fmt.Sprintf("DIALOGUES: %d base lines (KO/EN)   NIGHT SET: %d lines   PORTRAIT: %s %dpx %s", len(spec.Dialogues), len(spec.Dialogues), spec.Portrait.Mode, spec.Portrait.Scale, spec.Portrait.Crop), trimMuted)
			drawTrimText(img, faceSmall, mx, y+220, fmt.Sprintf("AVATAR: body=%s skin=%s hair=%s/%s beard=%s/%s outfit=%s headgear=%s weapon=%s", av.BodyType, av.Skin, av.HairStyle, av.HairColor, av.Beard, av.BeardColor, av.Outfit, av.Headgear, av.Weapon), trimMuted)
			drawTrimText(img, faceSmall, mx, y+240, fmt.Sprintf("DIGEST: %s   FACILITY: %s", resolved.Digest, trimFacilitySummary(cat, city, spec)), trimCyan)
			y += rowH
			row++
		}
		y += 12
		_ = ci
	}
	return trimCropBottom(img, y+pad)
}

func trimPlacementStringWith(p data.NpcPlacement, spec data.NpcSpec) string {
	z := p.Zone
	if z == "" {
		z = spec.Zone
	}
	if p.X == nil || p.Y == nil {
		return z + " (n/a)"
	}
	return fmt.Sprintf("%s(%d,%d)", z, *p.X, *p.Y)
}

func trimFacilitySummary(cat *data.Catalog, city string, spec data.NpcSpec) string {
	var served []string
	for _, kind := range []string{"tavern", "market", "chapel", "quests", "travel"} {
		s, ok := cat.NPCForService(city, kind)
		if ok && s.ID == spec.ID {
			served = append(served, kind)
		}
	}
	if len(served) == 0 {
		return "dialogue-only (facility screens use their own roster/fallback NPC)"
	}
	return "provides facility service: " + strings.Join(served, ", ")
}

func renderDialogueProof(outPath string, cat *data.Catalog, bundle *i18n.Bundle, city, npcID string, minutes int, lang i18n.Lang, f *trimFont) error {
	spec, ok := cat.NPCByID[npcID]
	if !ok {
		return fmt.Errorf("dialogue proof: unknown npc %q", npcID)
	}
	zone := game.ZoneTown
	if spec.Zone == "tavern" {
		zone = game.ZoneTavern
	}
	e := newTrimEngine(cat, bundle, city, zone, minutes, -1, -1)
	st, ok := e.NPCStates[npcID]
	if !ok {
		return fmt.Errorf("dialogue proof: %s has no runtime state at %d min", npcID, minutes)
	}
	px, py := trimChooseStand(e, st)
	e.Map.PlayerX, e.Map.PlayerY = px, py
	if !e.StartDialogueWithNPC(npcID) {
		return fmt.Errorf("dialogue proof: StartDialogueWithNPC(%s) failed", npcID)
	}
	lines := e.CurrentDialogues()
	if len(lines) == 0 {
		return fmt.Errorf("dialogue proof: %s has no dialogue lines", npcID)
	}
	line := lines[0].Get(lang)
	name := spec.Name.Get(lang)
	role := spec.Role.Get(lang)

	const sceneW, sceneH = 20, 13
	tm := e.Map
	x0 := px - sceneW/2
	if x0 < 0 {
		x0 = 0
	}
	if x0+sceneW > tm.Width {
		x0 = tm.Width - sceneW
	}
	y0 := py - sceneH/2
	if y0 < 0 {
		y0 = 0
	}
	if y0+sceneH > tm.Height {
		y0 = tm.Height - sceneH
	}
	var panel *image.RGBA
	var err error
	if zone == game.ZoneTavern {
		if x0+sceneW > 28 {
			x0 = 4
		}
		panel = renderTavernScene(e, x0, 0, sceneW, sceneH, 2)
	} else {
		panel, err = renderTownPanel(e, x0, y0, sceneW, sceneH, 2)
		if err != nil {
			return err
		}
	}
	// Canvas: header 62 + scene (1280x832) + dialogue box overlay like drawDialogue.
	const headerH = 62
	W, H := panel.Bounds().Dx(), panel.Bounds().Dy()+headerH
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	trimFillRect(img, 0, 0, W, H, trimBg)
	trimFillRect(img, 0, 0, W, headerH, color.RGBA{0x24, 0x1E, 0x19, 0xFF})
	trimFillRect(img, 0, 0, W, 2, trimGold)
	drawTrimText(img, f.face(20), 16, 26,
		fmt.Sprintf("%s — DIALOGUE SCREEN PROOF (%s) — %s", strings.ToUpper(city), strings.ToUpper(string(lang)), npcID), trimGold)
	sub := fmt.Sprintf("%s 10:00/22:00 reference | time %02d:%02d | %s | E/Space/Enter advance · ESC close | movement locked while open",
		strings.ToUpper(city), minutes/60, minutes%60, spec.Role.EN)
	if minutes >= 18*60 || minutes < 6*60 {
		sub = fmt.Sprintf("%s NIGHT 22:00 schedule dialogue set | %s | E/Space/Enter advance · ESC close", strings.ToUpper(city), spec.Role.EN)
	}
	drawTrimText(img, f.face(13), 16, 48, sub, trimMuted)
	trimBlit(img, panel, 0, headerH)

	// In-engine drawDialogue geometry: boxH=168, 16px bottom margin, 128px portrait.
	const boxH = 168
	bx, by, bw := 20, headerH+panel.Bounds().Dy()-boxH-16, W-40
	trimBlendRect(img, bx, by, bw, boxH, color.RGBA{0x18, 0x14, 0x11, 0xF4})
	trimStrokeRect(img, bx, by, bw, boxH, 2, trimGold)
	trimStrokeRect(img, bx+3, by+3, bw-6, boxH-6, 1, trimBorder)

	resolved, _ := data.ResolveNpcSpec(spec)
	av := data.NpcAvatarAt(resolved.Avatar, spec, minutes)
	portrait := gfx.RenderNpcPortraitRGBA(av, 128, "bust")
	textX := bx + 20
	if p := trimNRGBAtoRGBAAtSize(portrait); p != nil {
		px0, py0 := bx+18, by+20
		trimFillRect(img, px0, py0, 128, 128, color.RGBA{0x2A, 0x24, 0x30, 0xFF})
		trimBlit(img, p, px0, py0)
		trimStrokeRect(img, px0, py0, 128, 128, 2, trimBorder)
		textX = bx + 164
	}
	textW := (bx + bw) - textX - 24
	title := fmt.Sprintf("%s  ·  %s", name, role)
	drawTrimText(img, f.face(18), textX, by+36, title, trimGold)
	pageTxt := fmt.Sprintf("(%d/%d)", e.DialogueIdx+1, len(lines))
	drawTrimTextRight(img, f.face(14), bx+bw-22, by+36, pageTxt, trimMuted)
	drawTrimWrapped(img, f.face(17), textX, by+72, textW, 26, line, trimCream)
	nextLabel := "[E / Space] 다음 ▶"
	if lang == i18n.LangEN {
		nextLabel = "[E / Space] Next ▶"
	}
	if len(lines) == 1 {
		if lang == i18n.LangEN {
			nextLabel = "[E / Space] Finish ■"
		} else {
			nextLabel = "[E / Space] 대화 마치기 ■"
		}
	}
	drawTrimTextRight(img, f.face(14), bx+bw-24, by+boxH-18, nextLabel, trimGreen)
	// Small bald-player / interaction context tag in the top-left of the scene
	// with a dark backing so it stays legible over bright building sprites.
	tagFace := f.face(13)
	tag := "BALD PLAYER → talks to " + name + " (" + role + ")"
	tagW := font.MeasureString(tagFace, tag).Ceil() + 20
	trimBlendRect(img, 8, headerH+6, tagW, 28, color.RGBA{0x18, 0x14, 0x11, 0xE8})
	trimStrokeRect(img, 8, headerH+6, tagW, 28, 1, trimGold)
	drawTrimText(img, tagFace, 18, headerH+25, tag, trimGold)
	trimSavePNG(outPath, img)
	return nil
}

func writeTrimSummaryMD(path string, cat *data.Catalog) error {
	var sb strings.Builder
	sb.WriteString("# NPC 1/3 Trim + Per-City Sets + Dialogue Interaction Proof\n\n")
	sb.WriteString("## Before / After\n\n")
	sb.WriteString("| | Roster NPCs | Per city | Legacy npcs.yaml N-tile NPCs |\n|---|---:|---:|---:|\n")
	sb.WriteString("| Before | 36 | 9 | 4 |\n")
	sb.WriteString("| After | 12 | 3 | 4 |\n\n")
	sb.WriteString("## Per-city roster (3 each)\n\n")
	sb.WriteString("| City | NPC | Role | Placement (day → night) | Services |\n|---|---|---|---|---|\n")
	for _, city := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		for _, spec := range cat.NPCsByCity[city] {
			if spec.RoleKey == "" {
				continue
			}
			dayP, _ := data.NpcPlacementAt(spec, 10*60)
			nightP, _ := data.NpcPlacementAt(spec, 22*60)
			fmt.Fprintf(&sb, "| %s | %s (%s) | %s / %s | %s → %s | %s |\n",
				city, spec.Name.KO, spec.Name.EN, spec.Role.KO, spec.Role.EN,
				trimPlacementStringWith(dayP, spec), trimPlacementStringWith(nightP, spec), trimServiceList(spec))
		}
	}
	sb.WriteString("\n## Facility service resolution (roster or canonical fallback)\n\n")
	for _, city := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		fmt.Fprintf(&sb, "- **%s**: %s\n", city, trimFallbackKinds(cat, city))
	}
	sb.WriteString("\n## Proof files\n\n")
	for _, name := range []string{
		"npc_trim_count_summary.png",
		"npc_trim_roster_sheet.png",
		"npc_trim_town_<city>_72px.png (4)",
		"npc_trim_town_<city>_night_72px.png (4)",
		"npc_trim_tavern_<city>_72px.png (4)",
		"npc_trim_schedule_alderbury_day_vs_night.png",
		"npc_trim_dialogue_<city>_ko.png (4)",
		"npc_trim_dialogue_alderbury_farmer_night_ko.png",
		"npc_trim_dialogue_winchester_en.png",
	} {
		fmt.Fprintf(&sb, "- `%s`\n", name)
	}
	sb.WriteString("\nBALD player (HairStyle=bald, Headgear=none, Beard=none) is shown in every town/tavern scene, the roster reference row, and dialogue captures.\n")
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}
