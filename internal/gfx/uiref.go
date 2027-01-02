package gfx

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

// UIRefConfig is a deterministic fixture for one offscreen UI reference
// capture. Zero values pick the canonical defaults (Aldric/knight, seed 42,
// 12:00 town / 10:00 interiors, spawn tile, tick 30).
type UIRefConfig struct {
	CityID        string          `json:"city_id"`
	Zone          game.ZoneType   `json:"zone"`
	Minutes       int             `json:"minutes"`
	PlayerX       int             `json:"player_x"` // <=0 with PlayerY<=0 keeps the map '@' spawn tile
	PlayerY       int             `json:"player_y"`
	PlayerName    string          `json:"player_name"`
	ClassID       string          `json:"class_id"`
	Screen        game.ScreenMode `json:"screen"`
	Creating      bool            `json:"creating"`
	StylistOpen   bool            `json:"stylist_open"`
	ClassCursor   int             `json:"class_cursor"`
	NameBuf       string          `json:"name_buf"`
	DialogueNPC   string          `json:"dialogue_npc"` // roster/legacy NPC id; empty -> city legacy NPC
	DialogueIdx   int             `json:"dialogue_idx"`
	CombatMonster string          `json:"combat_monster"` // monsters.yaml id for ScreenCombat (default "wolf")
	MarketCursor  int             `json:"market_cursor"`
	InvCatIdx     int             `json:"inv_cat_idx"`
	InvCursor     int             `json:"inv_cursor"`
	InvSlotCursor int             `json:"inv_slot_cursor"`
	InvFocusEquip bool            `json:"inv_focus_equip"`
	HideSide      bool            `json:"hide_side"`
	Tick          int             `json:"tick"` // draw tick; 0 -> 30
	Facing        FacingDir       `json:"facing"`
}

// UIRefShot pairs a config with the locale it should render in.
type UIRefShot struct {
	Name        string
	Lang        i18n.Lang
	Config      UIRefConfig
	Description string
}

// UIRefPaletteEntry documents one fixed UI color.
type UIRefPaletteEntry struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
	Role string `json:"role"`
}

// uiRefPalette is the fixed medieval UI palette used by the screen draws
// (app.go color vars + ui_theme.go frame colors + screen-local backgrounds).
var uiRefPalette = []UIRefPaletteEntry{
	{"colBg", "#161311", "root background / explore viewport base"},
	{"colPanelBg", "#1F1B17", "medieval panel fill"},
	{"colBorder", "#5A5043", "1.5px box border"},
	{"colGold", "#EBBE5E", "accent text, gold gauge, selected border"},
	{"colCream", "#F2EAD8", "primary body text"},
	{"colMuted", "#968E80", "secondary / hint text"},
	{"colRed", "#E0626A", "HP gauge, danger, boom price"},
	{"colAmber", "#DF9C58", "hunger gauge, skill text, market desc"},
	{"colCyan", "#5EBECA", "stamina gauge, secondary emphasis"},
	{"colGreen", "#96CA72", "positive/success prompts, cheap price"},
	{"colBarBg", "#2E2822", "gauge track / inactive tab"},
	{"colSelectBg", "#362D22", "selected row/card background"},
	{"colPromptBg", "#12100E", "name field / command bar / dark card fill"},
	{"colFrameOuter", "#3E3226", "panel outer 2px border"},
	{"colFrameInner", "#7A6446", "panel inner 1px border"},
	{"colFrameHi", "#C8A464", "panel corner rivet (non-gold)"},
	{"colRivet", "#EBBE5E", "panel corner rivet (gold accent)"},
	{"colPanelDeep", "#1A1613", "deep panel tone"},
	{"colHeaderBand", "#28211B", "header band tone"},
	{"panelHighlight", "#FFE6B82A", "1px warm highlight stripe on panels/boxes"},
	{"medallionBg", "#242C24", "hero medallion fill"},
	{"creationPreviewBg", "#1D241D", "creation preview frame fill"},
	{"inventoryPaneBg", "#181512", "inventory left/right pane fill"},
	{"inventoryPreviewBg", "#243024", "inventory fitting-room fill"},
	{"inventorySlotBg", "#221E1A", "unselected equipment slot fill"},
	{"inventoryTooltipBg", "#13110F", "inventory tooltip fill"},
	{"dialogueBg", "#181411F4", "dialogue box translucent fill"},
	{"arenaBg", "#1A1614", "combat arena frame fill"},
}

// UIRefManifest is written to <outDir>/manifest.json and lists every capture.
type UIRefManifest struct {
	Schema         string              `json:"schema"`
	GeneratedBy    string              `json:"generated_by"`
	CanvasWH       [2]int              `json:"canvas_wh"`
	NativeCanvasWH [2]int              `json:"native_canvas_wh"`
	Presentation   string              `json:"presentation"`
	Palette        []UIRefPaletteEntry `json:"palette"`
	Shots          []UIRefManifestShot `json:"shots"`
}

// UIRefManifestShot is the per-capture entry in manifest.json.
type UIRefManifestShot struct {
	Name           string            `json:"name"`
	File           string            `json:"file"`
	Locale         string            `json:"locale"`
	Width          int               `json:"width"`
	Height         int               `json:"height"`
	Description    string            `json:"description"`
	Config         UIRefConfig       `json:"config"`
	Fixture        string            `json:"fixture"`
	KeyRectsNative map[string][4]int `json:"key_rects_native_1600x900"`
	KeyRectsCanvas map[string][4]int `json:"key_rects_1280x720"`
	Notes          []string          `json:"notes"`
}

// WriteUIRefPNGs renders every shot through the real App.Draw path offscreen
// at the native 1600x900 logical resolution, presents it through the same
// nearest-neighbor final-screen scale as a 1280x720 Ebiten window (0.8x), then
// writes a 1280x720 PNG per shot plus manifest.json. It must be called from a
// process that can briefly open an Ebiten window.
func WriteUIRefPNGs(outDir string, cat *data.Catalog, assets *Assets, shots []UIRefShot) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	manifest := UIRefManifest{
		Schema:         "consolord.blood_ui_refs.v1",
		GeneratedBy:    "go run ./cmd/uiref -out " + outDir,
		CanvasWH:       [2]int{1280, 720},
		NativeCanvasWH: [2]int{ScreenW, ScreenH},
		Presentation: "App logical canvas is 1600x900 (ScreenW/ScreenH, app.go); each offscreen frame is presented to the 1280x720 final screen with nearest-neighbor filtering and uniform 0.8 scale (same path as a 1280x720 Ebiten window). " +
			"key_rects_native_1600x900 uses native px; key_rects_1280x720 = same rects * 0.8 rounded.",
		Palette: uiRefPalette,
		Shots:   make([]UIRefManifestShot, 0, len(shots)),
	}
	r := &uiRefRunner{outDir: outDir, cat: cat, assets: assets, shots: shots, manifest: &manifest}
	ebiten.SetWindowSize(16, 16)
	ebiten.SetWindowTitle("ui ref capture")
	if err := ebiten.RunGame(r); err != nil {
		return err
	}
	if r.err != nil {
		return r.err
	}
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(filepath.Join(outDir, "manifest.json"), raw, 0o644)
}

type uiRefRunner struct {
	outDir   string
	cat      *data.Catalog
	assets   *Assets
	shots    []UIRefShot
	manifest *UIRefManifest
	sound    *SoundEngine // audio.NewContext may only be created once per process
	err      error
}

func (r *uiRefRunner) Layout(_, _ int) (int, int) { return 16, 16 }
func (r *uiRefRunner) Draw(*ebiten.Image)         {}

func (r *uiRefRunner) Update() error {
	for _, shot := range r.shots {
		if r.err != nil {
			return ebiten.Termination
		}
		if err := r.renderShot(shot); err != nil {
			r.err = err
			return ebiten.Termination
		}
	}
	return ebiten.Termination
}

func (r *uiRefRunner) renderShot(shot UIRefShot) error {
	bundle, err := i18n.NewBundle(shot.Lang)
	if err != nil {
		return err
	}
	cfg := resolveUIRefConfig(shot.Config, shot.Lang)
	if r.sound == nil {
		r.sound = NewSoundEngine()
	}
	app := newAppWithSound(r.cat, bundle, r.assets, r.sound)
	fixture, err := app.applyUIRef(cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", shot.Name, err)
	}

	native := ebiten.NewImage(ScreenW, ScreenH)
	app.Draw(native)

	target := ebiten.NewImage(1280, 720)
	target.Fill(colBg)
	op := newPixelDrawOptions()
	op.GeoM.Scale(1280.0/float64(ScreenW), 720.0/float64(ScreenH))
	snapGeoMTranslation(&op.GeoM)
	target.DrawImage(native, op)

	pix := make([]byte, 4*1280*720)
	target.ReadPixels(pix)
	img := image.NewNRGBA(image.Rect(0, 0, 1280, 720))
	copy(img.Pix, pix)

	if err := os.WriteFile(filepath.Join(r.outDir, shot.Name+".png"), mustPNG(img), 0o644); err != nil {
		return err
	}

	rectsNative := app.uiRefRects()
	rectsCanvas := make(map[string][4]int, len(rectsNative))
	for k, v := range rectsNative {
		rectsCanvas[k] = [4]int{
			int(math.Round(float64(v[0]) * 0.8)),
			int(math.Round(float64(v[1]) * 0.8)),
			int(math.Round(float64(v[2]) * 0.8)),
			int(math.Round(float64(v[3]) * 0.8)),
		}
	}
	desc := shot.Description
	if desc == "" {
		desc = shot.Name
	}
	r.manifest.Shots = append(r.manifest.Shots, UIRefManifestShot{
		Name:           shot.Name,
		File:           shot.Name + ".png",
		Locale:         string(shot.Lang),
		Width:          1280,
		Height:         720,
		Description:    desc,
		Config:         cfg,
		Fixture:        fixture,
		KeyRectsNative: rectsNative,
		KeyRectsCanvas: rectsCanvas,
		Notes: []string{
			"rendered by the live App.Draw path (drawCreation / drawGame + screen panels) into an offscreen 1600x900 image; no mockups",
			"presented to 1280x720 via nearest-neighbor 0.8x scale with integer-snapped translation (matches App.DrawFinalScreen pixel filtering)",
			"deterministic fixtures: seed=42, fixed tick, fixed day minutes, fixed cursor/selection; no time.Now()/random input",
			"key_rects_* values are [x, y, width, height] in pixels; see ui_layout_spec.md for typography and i18n key mapping",
		},
	})
	return nil
}

func mustPNG(img image.Image) []byte {
	var buf writerBuffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.b
}

type writerBuffer struct{ b []byte }

func (w *writerBuffer) Write(p []byte) (int, error) {
	w.b = append(w.b, p...)
	return len(p), nil
}

// resolveUIRefConfig fills canonical defaults so manifest.json records the
// exact fixture that was rendered rather than zero values.
func resolveUIRefConfig(cfg UIRefConfig, lang i18n.Lang) UIRefConfig {
	if cfg.CityID == "" {
		cfg.CityID = "alderbury"
	}
	if cfg.ClassID == "" {
		cfg.ClassID = "knight"
	}
	if cfg.PlayerName == "" {
		cfg.PlayerName = "Aldric"
	}
	if cfg.Tick == 0 {
		cfg.Tick = 30
	}
	if cfg.Creating {
		if cfg.NameBuf == "" {
			if lang == i18n.LangKO {
				cfg.NameBuf = "알드릭"
			} else {
				cfg.NameBuf = "Aldric"
			}
		}
		return cfg
	}
	if cfg.Screen == "" {
		cfg.Screen = game.ScreenExplore
	}
	if cfg.Zone == "" {
		switch cfg.Screen {
		case game.ScreenTavern:
			cfg.Zone = game.ZoneTavern
		case game.ScreenChapel:
			cfg.Zone = game.ZoneChapel
		default:
			cfg.Zone = game.ZoneTown
		}
	}
	if cfg.Minutes == 0 {
		cfg.Minutes = 720
		if cfg.Zone == game.ZoneTavern || cfg.Zone == game.ZoneChapel {
			cfg.Minutes = 600
		}
	}
	if cfg.Screen == game.ScreenCombat && cfg.CombatMonster == "" {
		cfg.CombatMonster = "wolf"
	}
	return cfg
}

// applyUIRef configures the App into the requested fixture state and returns a
// human-readable engine-fixture string for manifest.json.
func (a *App) applyUIRef(cfg UIRefConfig) (string, error) {
	a.tick = cfg.Tick
	if a.tick == 0 {
		a.tick = 30
	}
	a.hideSide = cfg.HideSide
	if cfg.Creating {
		if cfg.ClassCursor < 0 || cfg.ClassCursor >= len(a.cat.Classes) {
			return "", fmt.Errorf("class cursor %d out of range 0..%d", cfg.ClassCursor, len(a.cat.Classes)-1)
		}
		a.creating = true
		a.engine = nil
		a.classCursor = cfg.ClassCursor
		if cfg.NameBuf != "" {
			a.nameBuf = cfg.NameBuf
		}
		a.stylist.open = cfg.StylistOpen
		a.stylist.hide = cfg.StylistOpen
		a.stylist.base = cfg.StylistOpen
		sel := a.cat.Classes[cfg.ClassCursor]
		return fmt.Sprintf("creation screen (title/main menu; no separate title screen) class_cursor=%d class=%s name_buf=%q stylist_open=%t",
			cfg.ClassCursor, sel.ID, a.nameBuf, cfg.StylistOpen), nil
	}

	city := cfg.CityID
	classID := cfg.ClassID
	name := cfg.PlayerName
	eng, err := game.NewEngine(a.cat, a.i18n, name, classID, 42)
	if err != nil {
		return "", err
	}
	eng.CityID = city
	eng.Zone = cfg.Zone
	if eng.Zone == "" {
		eng.Zone = game.ZoneTown
	}
	minutes := cfg.Minutes
	if minutes == 0 {
		minutes = 720
		if eng.Zone == game.ZoneTavern || eng.Zone == game.ZoneChapel {
			minutes = 600
		}
	}
	eng.DayMinutes = minutes
	eng.Time = uiRefTimeOfDay(minutes)
	eng.LoadCurrentMap()
	if cfg.PlayerX > 0 || cfg.PlayerY > 0 {
		eng.Map.PlayerX, eng.Map.PlayerY = cfg.PlayerX, cfg.PlayerY
	}
	eng.Screen = cfg.Screen
	if eng.Screen == "" {
		eng.Screen = game.ScreenExplore
	}
	fixture := fmt.Sprintf("city=%s zone=%s screen=%s day_minutes=%d time=%s seed=42 class=%s player=%s",
		city, eng.Zone, eng.Screen, minutes, uiRefTimeName(eng.Time), classID, name)
	if cfg.PlayerX > 0 || cfg.PlayerY > 0 {
		fixture += fmt.Sprintf(" tile=%d,%d", eng.Map.PlayerX, eng.Map.PlayerY)
	} else {
		fixture += fmt.Sprintf(" tile=%d,%d(spawn)", eng.Map.PlayerX, eng.Map.PlayerY)
	}

	switch eng.Screen {
	case game.ScreenDialogue:
		if cfg.DialogueNPC != "" {
			if !eng.StartDialogueWithNPC(cfg.DialogueNPC) {
				return "", fmt.Errorf("cannot start dialogue with NPC %q", cfg.DialogueNPC)
			}
		} else if !eng.StartDialogue() {
			return "", fmt.Errorf("city %q has no legacy dialogue NPC", city)
		}
		if cfg.DialogueIdx > 0 {
			n := len(eng.CurrentDialogues())
			if cfg.DialogueIdx >= n {
				return "", fmt.Errorf("dialogue index %d out of range 0..%d", cfg.DialogueIdx, n-1)
			}
			eng.DialogueIdx = cfg.DialogueIdx
		}
		fixture += fmt.Sprintf(" dialogue_npc=%s dialogue_idx=%d", eng.ActiveNPCID, eng.DialogueIdx)
	case game.ScreenCombat:
		mon := cfg.CombatMonster
		if mon == "" {
			mon = "wolf"
		}
		if _, ok := a.cat.MonsterByID[mon]; !ok {
			return "", fmt.Errorf("unknown monster %q", mon)
		}
		eng.StartCombat(mon, eng.Map.PlayerX+1, eng.Map.PlayerY, false)
		fixture += " monster=" + mon
	case game.ScreenBoard:
		qs := eng.CityQuests()
		if len(qs) > 0 {
			qp := eng.QuestState(qs[0].ID)
			qp.Accepted = true
			if qs[0].Type == data.QuestDeliver {
				eng.Player.Inventory[qs[0].TargetID] = max(1, qs[0].Required/2)
			} else {
				qp.Kills = max(1, qs[0].Required/3)
			}
		}
		if len(qs) > 1 {
			qp := eng.QuestState(qs[1].ID)
			qp.Accepted = true
			if qs[1].Type == data.QuestDeliver {
				eng.Player.Inventory[qs[1].TargetID] = qs[1].Required
			} else {
				qp.Kills = qs[1].Required
			}
		}
		fixture += fmt.Sprintf(" quests=%d(first=active,second=ready)", len(qs))
	}
	if cfg.Screen == game.ScreenMarket {
		n := len(eng.MarketItems())
		if cfg.MarketCursor < 0 || (n > 0 && cfg.MarketCursor >= n) {
			return "", fmt.Errorf("market cursor %d out of range 0..%d", cfg.MarketCursor, n-1)
		}
		a.marketCursor = cfg.MarketCursor
		fixture += fmt.Sprintf(" market_cursor=%d market_items=%d", a.marketCursor, n)
	}
	if cfg.Screen == game.ScreenInventory {
		if cfg.InvCatIdx < 0 || cfg.InvCatIdx >= len(invCategories) {
			return "", fmt.Errorf("inventory category %d out of range", cfg.InvCatIdx)
		}
		if cfg.InvSlotCursor < 0 || cfg.InvSlotCursor >= len(game.AllEquipSlots) {
			return "", fmt.Errorf("inventory slot cursor %d out of range", cfg.InvSlotCursor)
		}
		a.invCatIdx = cfg.InvCatIdx
		a.invCursor = cfg.InvCursor
		a.invSlotCursor = cfg.InvSlotCursor
		a.invFocusEquip = cfg.InvFocusEquip
		entries := eng.FilteredInventory(invCategories[a.invCatIdx])
		if len(entries) > 0 && a.invCursor >= len(entries) {
			return "", fmt.Errorf("inventory cursor %d out of range 0..%d", a.invCursor, len(entries)-1)
		}
		fixture += fmt.Sprintf(" inv_cat=%s inv_cursor=%d inv_slot_cursor=%d inv_focus_equip=%t",
			invCategories[a.invCatIdx], a.invCursor, a.invSlotCursor, a.invFocusEquip)
	}
	if cfg.Facing != 0 {
		a.playerMotion.SetFacing(cfg.Facing)
	}
	a.engine = eng
	a.creating = false
	return fixture, nil
}

func uiRefTimeOfDay(minutes int) game.TimeOfDay {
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

func uiRefTimeName(t game.TimeOfDay) string {
	switch t {
	case game.TimeMorning:
		return "morning"
	case game.TimeNoon:
		return "noon"
	case game.TimeEvening:
		return "evening"
	default:
		return "night"
	}
}

// uiRefRects reports the key panel/text rectangles (native 1600x900 px) for
// the active screen so the Blood port can mirror layout constants. Each value
// is [x, y, width, height].
func (a *App) uiRefRects() map[string][4]int {
	rects := map[string][4]int{}
	put := func(name string, r image.Rectangle) {
		rects[name] = [4]int{r.Min.X, r.Min.Y, r.Dx(), r.Dy()}
	}
	if a.creating {
		lay := computeCreationLayout(ScreenW, ScreenH)
		put("LeftPanel", lay.LeftPanel)
		put("RightPanel", lay.RightPanel)
		put("ClassTitle", lay.ClassTitle)
		put("PreviewFrame", lay.PreviewFrame)
		put("PreviewViewport", lay.PreviewViewport)
		put("NameField", image.Rect(148, 162, 148+310, 162+34))
		for i := range a.cat.Classes {
			y := 264 + i*122
			put(fmt.Sprintf("ClassCard%d", i+1), image.Rect(56, y, lay.RightPanel.Min.X-46, y+110))
		}
		if a.stylist.open {
			rightX := lay.RightPanel.Min.X
			put("StylistLeftPanel", image.Rect(28, 24, rightX-18, ScreenH-24))
			for i := range appearanceChoices {
				x, y := 65+i/6*460, 180+i%6*77
				put(fmt.Sprintf("StylistRow%d", i+1), image.Rect(x, y, x+436, y+62))
			}
			put("StylistActionPanel", image.Rect(rightX+24, 516, rightX+lay.RightPanel.Dx()-24, ScreenH-24))
			put("StylistCompareRow", image.Rect(68, 660, ScreenW-40, 840))
		} else {
			put("TabPrompt", lay.TabPrompt)
			put("CustomRow1", lay.CustomRow1)
			put("CustomRow2", lay.CustomRow2)
			put("StatsRow1", lay.StatsRow1)
			put("StatsRow2", lay.StatsRow2)
			put("SkillTitle", lay.SkillTitle)
			put("SkillDesc", lay.SkillDesc)
		}
		return rects
	}
	e := a.engine
	if e == nil {
		return rects
	}
	hud := computeHUDLayout(ScreenW, ScreenH, a.hideSide && e.Screen == game.ScreenExplore)
	put("TopBar", hud.TopBar)
	put("Medallion", hud.Medallion)
	put("HeaderArea", hud.HeaderArea)
	for i, g := range hud.GaugeSlots {
		put(fmt.Sprintf("GaugeSlot%d", i+1), g)
	}
	put("GoldArea", hud.GoldArea)
	put("MainArea", hud.MainArea)
	if !hud.SidePanel.Empty() {
		put("SidePanel", hud.SidePanel)
	}
	put("BottomBar", hud.BottomBar)

	mx, my, mw, mh := hud.MainArea.Min.X, hud.MainArea.Min.Y, hud.MainArea.Dx(), hud.MainArea.Dy()
	if e.Screen == game.ScreenExplore || e.Screen == game.ScreenDialogue {
		put("ExploreViewport", image.Rect(mx+10, my+10, mx+mw-10, my+10+(mh-46)))
		put("PromptLine", image.Rect(mx+16, my+mh-28, mx+16+(mw-32), my+mh-28+16))
	}
	switch e.Screen {
	case game.ScreenDialogue:
		boxH := 168
		bx, by, bw := mx+20, my+mh-boxH-16, mw-40
		put("DialogueBox", image.Rect(bx, by, bx+bw, by+boxH))
		put("DialoguePortrait", image.Rect(bx+18, by+20, bx+18+128, by+20+128))
		put("DialogueText", image.Rect(bx+164, by+52, bx+bw-24, by+boxH-30))
	case game.ScreenInventory:
		lay := computeInventoryLayout(mx, my, mw, mh)
		put("InvHeader", lay.Header)
		put("InvLeftPane", lay.LeftPane)
		put("InvPreviewBox", lay.PreviewBox)
		put("InvPreviewDirLabel", lay.PreviewDirLabel)
		put("InvPreviewSafeArea", lay.PreviewSafeArea)
		put("InvStatsBar", lay.StatsBar)
		for i, s := range lay.EquipSlots {
			put(fmt.Sprintf("InvEquipSlot%d", i+1), s)
		}
		put("InvRightPane", lay.RightPane)
		for i, t := range lay.CategoryTabs {
			put(fmt.Sprintf("InvCategoryTab%d", i+1), t)
		}
		put("InvItemList", lay.ItemList)
		put("InvTooltipBox", lay.TooltipBox)
	case game.ScreenCombat:
		put("CombatTitle", image.Rect(mx+24, my+20, mx+mw-24, my+20+30))
		put("CombatArena", image.Rect(mx+24, my+60, mx+24+(mw-48), my+60+294))
		put("CombatArenaArt", image.Rect(mx+25, my+61, mx+25+(mw-50), my+61+292))
		put("CombatEnemyGauge", image.Rect(mx+mw/2, my+372, mx+mw/2+280, my+372+20))
		put("CombatEnemyStats", image.Rect(mx+40, my+373, mx+400, my+373+20))
		put("CombatOptions", image.Rect(mx+40, my+414, mx+40+(mw/2-56), my+414+5*28))
		put("CombatSkillDesc", image.Rect(mx+mw/2, my+440, mx+mw/2+(mw/2-60), my+440+72))
		put("CombatSkipHint", image.Rect(mx+mw/2, my+528, mx+mw/2+300, my+528+20))
	case game.ScreenMarket:
		put("MarketTitle", image.Rect(mx+24, my+20, mx+mw-24, my+20+28))
		put("MarketPortrait", image.Rect(mx+mw-92, my+12, mx+mw-92+64, my+12+64))
		put("MarketSubtitle", image.Rect(mx+24, my+44, mx+mw-124, my+44+18))
		put("MarketColumns", image.Rect(mx+36, my+68, mx+36+(mw-60), my+68+18))
		put("MarketRows", image.Rect(mx+20, my+94, mx+20+(mw-40), my+94+13*32))
		put("MarketDesc", image.Rect(mx+24, my+mh-44, mx+24+(mw-48), my+mh-44+20))
		put("MarketKeyHint", image.Rect(mx+24, my+mh-20, mx+24+(mw-48), my+mh-20+18))
	case game.ScreenBoard:
		put("BoardTitle", image.Rect(mx+24, my+20, mx+mw-24, my+20+28))
		put("BoardPortrait", image.Rect(mx+mw-88, my+10, mx+mw-88+56, my+10+56))
		put("BoardSubtitle", image.Rect(mx+24, my+44, mx+mw-120, my+44+18))
		for i := 0; i < 3; i++ {
			qy := my + 72 + i*124
			put(fmt.Sprintf("BoardQuestCard%d", i+1), image.Rect(mx+24, qy, mx+24+(mw-48), qy+108))
		}
		put("BoardPatronLine", image.Rect(mx+24, my+mh-30, mx+24+(mw-48), my+mh-30+18))
	case game.ScreenTavern:
		put("TavernTitle", image.Rect(mx+24, my+20, mx+mw-24, my+20+28))
		put("TavernGreeting", image.Rect(mx+24, my+52, mx+24+(mw-48), my+52+48))
		put("TavernInteriorImage", image.Rect(mx+24, my+100, mx+24+308, my+100+210))
		put("TavernKeeperPortrait", image.Rect(mx+24, my+328, mx+24+128, my+328+128))
		put("TavernKeeperInfo", image.Rect(mx+166, my+334, mx+166+168, my+334+110))
		put("TavernMenu", image.Rect(mx+356, my+96, mx+mw-24, my+mh-24))
	case game.ScreenChapel:
		put("ChapelTitle", image.Rect(mx+24, my+20, mx+mw-24, my+20+28))
		put("ChapelGreeting", image.Rect(mx+24, my+54, mx+mw-48, my+54+22))
		put("ChapelPortrait", image.Rect(mx+24, my+112, mx+24+160, my+112+160))
		put("ChapelBishopInfo", image.Rect(mx+24, my+284, mx+24+180, my+284+72))
		put("ChapelOption1", image.Rect(mx+216, my+108, mx+216+(mw-244), my+108+74))
		put("ChapelOption2", image.Rect(mx+216, my+200, mx+216+(mw-244), my+200+74))
		put("ChapelLeaveHint", image.Rect(mx+228, my+306, mx+mw-24, my+306+20))
	}
	return rects
}
