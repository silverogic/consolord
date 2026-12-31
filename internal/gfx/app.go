package gfx

import (
	"fmt"
	"image/color"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
	"github.com/silverogic/consolord/internal/ui"
)

const (
	ScreenW = 1280
	ScreenH = 720
)

var (
	colBg        = color.RGBA{0x16, 0x13, 0x11, 0xFF}
	colPanelBg   = color.RGBA{0x1F, 0x1B, 0x17, 0xFF}
	colBorder    = color.RGBA{0x5A, 0x50, 0x43, 0xFF}
	colGold      = color.RGBA{0xEB, 0xBE, 0x5E, 0xFF}
	colCream     = color.RGBA{0xF2, 0xEA, 0xD8, 0xFF}
	colMuted     = color.RGBA{0x96, 0x8E, 0x80, 0xFF}
	colRed       = color.RGBA{0xE0, 0x62, 0x6A, 0xFF}
	colAmber     = color.RGBA{0xDF, 0x9C, 0x58, 0xFF}
	colCyan      = color.RGBA{0x5E, 0xBE, 0xCA, 0xFF}
	colGreen     = color.RGBA{0x96, 0xCA, 0x72, 0xFF}
	colBarBg     = color.RGBA{0x2E, 0x28, 0x22, 0xFF}
	colSelectBg  = color.RGBA{0x36, 0x2D, 0x22, 0xFF}
	colPromptBg  = color.RGBA{0x12, 0x10, 0x0E, 0xFF}
)

type App struct {
	cat          *data.Catalog
	i18n         *i18n.Bundle
	assets       *Assets
	engine       *game.Engine
	creating     bool
	nameBuf      string
	classCursor  int
	createErr    string
	cmdFocused   bool
	cmdBuf       string
	marketCursor int
	hideSide     bool
	facingLeft   bool
	walkStep     int
	tick         int
	animFrame    int
	enemyFlash   int
	playerGlow   int

	worldImg  *ebiten.Image
	worldW    int
	worldH    int
	tavernImg *ebiten.Image
}

func NewApp(cat *data.Catalog, bundle *i18n.Bundle, assets *Assets) *App {
	return &App{
		cat:      cat,
		i18n:     bundle,
		assets:   assets,
		creating: true,
		nameBuf:  "Aldric",
	}
}

func (a *App) Layout(_, _ int) (int, int) {
	return ScreenW, ScreenH
}

func (a *App) Update() error {
	a.tick++
	if a.tick%30 == 0 {
		a.animFrame++
	}
	if a.enemyFlash > 0 {
		a.enemyFlash--
	}
	if a.playerGlow > 0 {
		a.playerGlow--
	}

	// Ctrl+L toggles Korean / English anywhere
	if (ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)) && inpututil.IsKeyJustPressed(ebiten.KeyL) {
		if a.i18n.Lang() == i18n.LangKO {
			a.i18n.SetLang(i18n.LangEN)
		} else {
			a.i18n.SetLang(i18n.LangKO)
		}
		if a.engine != nil {
			a.engine.Log(a.i18n.T("msg.lang_changed"))
		}
		return nil
	}

	if a.creating {
		return a.updateCreation()
	}
	return a.updateGame()
}

func (a *App) updateCreation() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) && a.classCursor > 0 {
		a.classCursor--
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) && a.classCursor < len(a.cat.Classes)-1 {
		a.classCursor++
		return nil
	}
	for i, k := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
		if inpututil.IsKeyJustPressed(k) && i < len(a.cat.Classes) {
			a.classCursor = i
			return nil
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		eng, err := game.NewEngine(a.cat, a.i18n, "Aldric", "knight", 0)
		if err == nil && eng.LoadFromFile(game.DefaultSavePath()) == nil {
			eng.Log(a.i18n.T("msg.loaded"))
			a.engine = eng
			a.creating = false
			a.createErr = ""
			return nil
		}
		a.createErr = a.i18n.T("msg.no_save")
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyKPEnter) {
		cls := a.cat.Classes[a.classCursor]
		eng, err := game.NewEngine(a.cat, a.i18n, a.nameBuf, cls.ID, 0)
		if err != nil {
			a.createErr = err.Error()
			return nil
		}
		a.engine = eng
		a.creating = false
		a.createErr = ""
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		runes := []rune(a.nameBuf)
		if len(runes) > 0 {
			a.nameBuf = string(runes[:len(runes)-1])
		}
		return nil
	}
	for _, r := range ebiten.AppendInputChars(nil) {
		if r >= 32 && len([]rune(a.nameBuf)) < 16 {
			a.nameBuf += string(r)
		}
	}
	return nil
}

func (a *App) updateGame() error {
	if a.cmdFocused {
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.cmdFocused = false
			a.cmdBuf = ""
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyKPEnter) {
			raw := a.cmdBuf
			a.cmdBuf = ""
			a.cmdFocused = false
			a.engine.ExecuteCommand(raw)
			if a.engine.QuitSignal {
				return ebiten.Termination
			}
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
			runes := []rune(a.cmdBuf)
			if len(runes) > 0 {
				a.cmdBuf = string(runes[:len(runes)-1])
			}
			return nil
		}
		for _, r := range ebiten.AppendInputChars(nil) {
			if r >= 32 && len([]rune(a.cmdBuf)) < 56 {
				a.cmdBuf += string(r)
			}
		}
		return nil
	}

	// Open terminal command prompt via ':' or '/'
	for _, r := range ebiten.AppendInputChars(nil) {
		if r == ':' || r == '/' {
			a.cmdFocused = true
			a.cmdBuf = ""
			return nil
		}
		if r == '?' {
			a.engine.Log(a.i18n.T("msg.help"))
			return nil
		}
	}

	switch a.engine.Screen {
	case game.ScreenExplore:
		if keyRepeated(ebiten.KeyW) || keyRepeated(ebiten.KeyArrowUp) {
			a.engine.Move(0, -1)
			a.walkStep++
		} else if keyRepeated(ebiten.KeyS) || keyRepeated(ebiten.KeyArrowDown) {
			a.engine.Move(0, 1)
			a.walkStep++
		} else if keyRepeated(ebiten.KeyA) || keyRepeated(ebiten.KeyArrowLeft) {
			a.facingLeft = true
			a.engine.Move(-1, 0)
			a.walkStep++
		} else if keyRepeated(ebiten.KeyD) || keyRepeated(ebiten.KeyArrowRight) {
			a.facingLeft = false
			a.engine.Move(1, 0)
			a.walkStep++
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyE) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			a.engine.Interact()
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyH) {
			if a.engine.Zone == game.ZoneTown {
				a.engine.EnterWilds()
			} else {
				a.engine.ReturnToTown()
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			a.hideSide = !a.hideSide
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyM) {
			a.engine.Screen = game.ScreenTravel
		}

	case game.ScreenTavern:
		menu := a.engine.TavernMenu()
		for i, k := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
			if inpututil.IsKeyJustPressed(k) && i < len(menu) {
				a.engine.EatItem(menu[i].ID, true)
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			a.engine.RestAtTavern()
		}
		if inpututil.IsKeyJustPressed(ebiten.Key5) {
			a.engine.HearRumor()
		}
		if inpututil.IsKeyJustPressed(ebiten.Key6) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.Screen = game.ScreenExplore
		}

	case game.ScreenMarket:
		items := a.engine.MarketItems()
		if a.marketCursor >= len(items) && len(items) > 0 {
			a.marketCursor = len(items) - 1
		}
		if (inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) || inpututil.IsKeyJustPressed(ebiten.KeyW)) && a.marketCursor > 0 {
			a.marketCursor--
		}
		if (inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyS)) && a.marketCursor < len(items)-1 {
			a.marketCursor++
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyB) && len(items) > 0 {
			a.engine.BuyItem(items[a.marketCursor].ID, 1)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyX) && len(items) > 0 {
			a.engine.SellItem(items[a.marketCursor].ID, 1)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyE) && len(items) > 0 {
			a.engine.EquipItem(items[a.marketCursor].ID)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.Screen = game.ScreenExplore
		}

	case game.ScreenBoard:
		quests := a.engine.CityQuests()
		for i, k := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3} {
			if inpututil.IsKeyJustPressed(k) && i < len(quests) {
				a.engine.InteractQuest(quests[i])
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.Screen = game.ScreenExplore
		}

	case game.ScreenCombat:
		if inpututil.IsKeyJustPressed(ebiten.Key1) {
			a.engine.CombatAttack()
			a.enemyFlash = 12
		} else if inpututil.IsKeyJustPressed(ebiten.Key2) {
			a.engine.CombatSkill()
			a.enemyFlash = 14
			a.playerGlow = 14
		} else if inpututil.IsKeyJustPressed(ebiten.Key3) {
			a.engine.CombatDefend()
			a.playerGlow = 12
		} else if inpututil.IsKeyJustPressed(ebiten.Key4) {
			a.engine.CombatUseHealingItem()
			a.playerGlow = 12
		} else if inpututil.IsKeyJustPressed(ebiten.Key5) {
			a.engine.CombatFlee()
		}

	case game.ScreenTravel:
		routes := a.engine.CurrentCity().Routes
		for i, k := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4} {
			if inpututil.IsKeyJustPressed(k) && i < len(routes) {
				a.engine.TravelTo(routes[i].To)
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			a.engine.Screen = game.ScreenExplore
		}
	}

	return nil
}

func keyRepeated(k ebiten.Key) bool {
	d := inpututil.KeyPressDuration(k)
	if d == 1 {
		return true
	}
	return d > 10 && d%7 == 0
}

func (a *App) Draw(screen *ebiten.Image) {
	screen.Fill(colBg)
	if a.creating {
		a.drawCreation(screen)
		return
	}
	a.drawGame(screen)
}

func (a *App) drawCreation(screen *ebiten.Image) {
	lang := a.i18n.Lang()
	drawBox(screen, 28, 24, 830, 672, colPanelBg, colBorder)
	drawBox(screen, 876, 24, 376, 672, colPanelBg, colBorder)

	a.drawText(screen, "CONSOLORD", 60, 48, 36, colGold)
	a.drawText(screen, a.i18n.T("app.subtitle"), 60, 96, 18, colMuted)
	a.drawText(screen, a.i18n.T("app.create_prompt"), 60, 134, 18, colCream)

	// Name input field
	a.drawText(screen, a.i18n.T("app.name_label")+":", 60, 174, 18, colGold)
	drawBox(screen, 150, 166, 300, 34, colPromptBg, colGold)
	cursor := ""
	if (a.tick/25)%2 == 0 {
		cursor = "_"
	}
	a.drawText(screen, a.nameBuf+cursor, 162, 174, 18, colCream)

	a.drawText(screen, a.i18n.T("app.class_label"), 60, 224, 18, colGold)

	for i, cls := range a.cat.Classes {
		y := 260 + i*92
		bg := colPanelBg
		border := colBorder
		if i == a.classCursor {
			bg = colSelectBg
			border = colGold
		}
		drawBox(screen, 56, y, 774, 82, bg, border)
		titleCol := colCream
		if i == a.classCursor {
			titleCol = colGold
		}
		a.drawText(screen, fmt.Sprintf("[%d] %s   HP:%d  STM:%d  BAG:%d  GOLD:%dG",
			i+1, cls.Name.Get(lang), cls.BaseHP, cls.BaseStamina, cls.BaseCarry, cls.StartingGold),
			74, y+10, 18, titleCol)
		a.drawText(screen, cls.Desc.Get(lang), 74, y+36, 15, colMuted)
		a.drawText(screen, fmt.Sprintf("★ %s: %s", cls.Skill.Name.Get(lang), cls.Skill.Desc.Get(lang)),
			74, y+56, 15, colAmber)
	}

	if a.createErr != "" {
		a.drawText(screen, a.createErr, 60, 634, 16, colRed)
	}
	a.drawText(screen, "[Enter] Start  |  [F2] Load Save  |  [Ctrl+L] 한국어/English", 60, 660, 16, colMuted)

	// Right full-resolution HD pixel art portrait
	sel := a.cat.Classes[a.classCursor]
	a.drawText(screen, sel.Name.Get(lang), 1020, 62, 26, colGold)
	if sp := a.assets.Classes[sel.ID]; sp != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		op.GeoM.Scale(2.5, 2.5)
		op.GeoM.Translate(944, 120)
		screen.DrawImage(sp, op)
	}
	a.drawText(screen, fmt.Sprintf("STR %d   AGI %d   VIT %d", sel.Stats.STR, sel.Stats.AGI, sel.Stats.VIT), 936, 480, 18, colCream)
	a.drawText(screen, fmt.Sprintf("INT %d   CHA %d", sel.Stats.INT, sel.Stats.CHA), 984, 512, 18, colCream)
	a.drawText(screen, sel.Skill.Name.Get(lang), 936, 560, 18, colGold)
	a.drawText(screen, sel.Skill.Desc.Get(lang), 936, 590, 15, colMuted)
}

func (a *App) drawGame(screen *ebiten.Image) {
	e := a.engine
	lang := a.i18n.Lang()
	city := e.CurrentCity()
	cls := e.CurrentClass()

	// Top Header Bar
	drawBox(screen, 10, 8, ScreenW-20, 60, colPanelBg, colBorder)
	zoneLabel := a.i18n.T("loc.town")
	if e.Zone == game.ZoneWilds {
		zoneLabel = city.WildsName.Get(lang)
	}
	header := fmt.Sprintf("CONSOLORD  |  %s (%s %s)  |  %s  |  %s :: %s",
		e.Player.Name, cls.Name.Get(lang), a.i18n.T("stat.level", e.Player.Level),
		a.i18n.T("stat.day", e.Day, a.i18n.T(e.Time.Key())),
		city.Name.Get(lang), zoneLabel)
	a.drawText(screen, header, 24, 14, 17, colGold)

	// Stat Bars Row
	a.drawGauge(screen, 24, 42, 170, 16, a.i18n.T("stat.hp"), e.Player.HP, e.Player.MaxHP, colRed)
	a.drawGauge(screen, 270, 42, 150, 16, a.i18n.T("stat.hunger"), e.Player.Hunger, e.Player.MaxHunger, colAmber)
	a.drawGauge(screen, 495, 42, 150, 16, a.i18n.T("stat.stamina"), e.Player.Stamina, e.Player.MaxStamina, colCyan)
	a.drawText(screen, fmt.Sprintf("%s: %dG   %s", a.i18n.T("stat.gold"), e.Player.Gold, a.i18n.T("stat.exp", e.Player.EXP, e.Player.NextEXP)), 720, 41, 16, colGold)

	// Main Area + Side Panel
	mainX, mainY, mainH := 10, 74, 576
	mainW := 910
	if a.hideSide && e.Screen == game.ScreenExplore {
		mainW = ScreenW - 20
	}
	drawBox(screen, mainX, mainY, mainW, mainH, colPanelBg, colBorder)

	switch e.Screen {
	case game.ScreenExplore:
		a.drawExplore(screen, mainX, mainY, mainW, mainH)
	case game.ScreenTavern:
		a.drawTavern(screen, mainX, mainY, mainW, mainH)
	case game.ScreenMarket:
		a.drawMarket(screen, mainX, mainY, mainW, mainH)
	case game.ScreenBoard:
		a.drawBoard(screen, mainX, mainY, mainW, mainH)
	case game.ScreenCombat:
		a.drawCombat(screen, mainX, mainY, mainW, mainH)
	case game.ScreenTravel:
		a.drawTravel(screen, mainX, mainY, mainW, mainH)
	}

	if !(a.hideSide && e.Screen == game.ScreenExplore) {
		a.drawSidePanel(screen, mainX+mainW+10, mainY, ScreenW-mainW-30, mainH)
	}

	// Bottom Terminal Prompt Bar
	drawBox(screen, 10, 656, ScreenW-20, 56, colPromptBg, colBorder)
	hintKey := "hint." + string(e.Screen)
	if a.cmdFocused {
		hintKey = "hint.command"
	}
	a.drawText(screen, a.i18n.T(hintKey), 24, 662, 14, colMuted)

	promptPrefix := fmt.Sprintf("%s@%s:~$ ", strings.ToLower(e.Player.Name), e.CityID)
	a.drawText(screen, promptPrefix, 24, 684, 17, colGreen)
	cmdText := "(:)"
	cmdCol := colMuted
	if a.cmdFocused {
		cursor := ""
		if (a.tick/22)%2 == 0 {
			cursor = "_"
		}
		cmdText = a.cmdBuf + cursor
		cmdCol = colCream
	}
	a.drawText(screen, cmdText, 24+len(promptPrefix)*9, 684, 17, cmdCol)
}

func (a *App) drawExplore(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	city := e.CurrentCity()

	const scale = 3
	innerX, innerY := x+10, y+10
	innerW, innerH := w-20, h-46
	fbW := max(80, innerW/scale)
	fbH := max(60, innerH/scale)

	rgba, entities := ui.RenderWorldSceneRGBA(e, fbW, fbH, a.animFrame)
	if a.worldImg == nil || a.worldW != fbW || a.worldH != fbH {
		a.worldImg = ebiten.NewImage(fbW, fbH)
		a.worldW, a.worldH = fbW, fbH
	}
	a.worldImg.WritePixels(rgba.Pix)

	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(innerX), float64(innerY))
	screen.DrawImage(a.worldImg, op)

	// Composite crisp HD original pixel sprites on top of the 16-bit world!
	for _, ent := range entities {
		var sp *ebiten.Image
		var drawW, drawH float64
		flip := false
		bob := 0.0
		if ent.Kind == "player" {
			sp = a.assets.Classes[ent.ID]
			drawW, drawH = 34, 46
			flip = a.facingLeft
			if a.walkStep%2 == 1 {
				bob = 3
			}
		} else {
			sp = a.assets.Monsters[ent.ID]
			drawW, drawH = 34, 34
			if (a.animFrame+ent.ScreenX)%2 == 1 {
				bob = 2
			}
		}
		if sp == nil {
			continue
		}
		sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
		sx := drawW / sw
		sy := drawH / sh
		sop := &ebiten.DrawImageOptions{}
		sop.Filter = ebiten.FilterNearest
		if flip {
			sop.GeoM.Scale(-sx, sy)
			sop.GeoM.Translate(drawW, 0)
		} else {
			sop.GeoM.Scale(sx, sy)
		}
		dx := float64(innerX) + float64(ent.ScreenX)*scale - drawW/2
		dy := float64(innerY) + float64(ent.ScreenY)*scale - drawH + 4 - bob
		sop.GeoM.Translate(dx, dy)
		if e.Time == game.TimeNight && ent.Kind == "monster" {
			sop.ColorScale.Scale(0.75, 0.78, 0.92, 1)
		}
		screen.DrawImage(sp, sop)
	}

	// Context prompt line at bottom of map panel
	near := e.NearbyFacility()
	msg := city.Desc.Get(lang)
	col := colMuted
	switch near {
	case 'T':
		msg, col = a.i18n.T("prompt.near_tavern"), colGreen
	case 'M':
		msg, col = a.i18n.T("prompt.near_market"), colGreen
	case 'B':
		msg, col = a.i18n.T("prompt.near_board"), colGreen
	case '>':
		msg, col = a.i18n.T("prompt.near_gate"), colGreen
	case '<':
		msg, col = a.i18n.T("prompt.near_exit"), colGreen
	default:
		if e.Zone == game.ZoneWilds {
			msg = a.i18n.T("prompt.wilds_walk")
		}
	}
	a.drawText(screen, "> "+msg, x+16, y+h-28, 16, col)
}

func (a *App) drawTavern(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	city := e.CurrentCity()

	a.drawText(screen, a.i18n.T("tavern.title", city.TavernName.Get(lang)), x+24, y+20, 22, colGold)
	a.drawText(screen, a.i18n.T("tavern.greeting"), x+24, y+54, 16, colCream)

	// 16-bit tavern interior pixel scene (44x30 -> 352x240 crisp Nearest)
	rgba := ui.RenderTavernInteriorRGBA(a.animFrame)
	if a.tavernImg == nil {
		a.tavernImg = ebiten.NewImage(44, 30)
	}
	a.tavernImg.WritePixels(rgba.Pix)
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterNearest
	op.GeoM.Scale(8, 8)
	op.GeoM.Translate(float64(x+24), float64(y+96))
	screen.DrawImage(a.tavernImg, op)

	mx := x + 400
	my := y + 96
	for i, it := range e.TavernMenu() {
		a.drawText(screen, fmt.Sprintf("[%d] %s  (%dG)", i+1, it.Name.Get(lang), it.BasePrice), mx, my, 18, colGold)
		a.drawText(screen, it.Desc.Get(lang), mx+18, my+24, 14, colMuted)
		my += 56
	}
	my += 16
	a.drawText(screen, fmt.Sprintf("[R] %s (%dG)", a.i18n.T("tavern.rest"), game.TavernRestCost), mx, my, 17, colCyan)
	a.drawText(screen, fmt.Sprintf("[5] %s", a.i18n.T("tavern.rumor")), mx, my+34, 17, colAmber)
	a.drawText(screen, fmt.Sprintf("[6/Esc] %s", a.i18n.T("tavern.leave")), mx, my+68, 17, colMuted)
}

func (a *App) drawMarket(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	items := e.MarketItems()

	a.drawText(screen, a.i18n.T("market.title", e.CurrentCity().Name.Get(lang)), x+24, y+20, 22, colGold)
	a.drawText(screen, fmt.Sprintf("%-22s %8s %8s %6s   %s",
		a.i18n.T("market.col_item"), a.i18n.T("market.col_buy"), a.i18n.T("market.col_sell"),
		a.i18n.T("market.col_own"), a.i18n.T("market.col_tag")), x+36, y+60, 16, colMuted)

	start := 0
	maxRows := 13
	if a.marketCursor >= maxRows {
		start = a.marketCursor - maxRows + 1
	}
	end := min(len(items), start+maxRows)
	for i := start; i < end; i++ {
		it := items[i]
		ry := y + 90 + (i-start)*32
		if i == a.marketCursor {
			drawBox(screen, x+20, ry-4, w-40, 28, colSelectBg, colGold)
		}
		tagKey := e.MarketTag(it.ID)
		rowCol := colCream
		if tagKey == "market.tag_boom" {
			rowCol = colRed
		} else if tagKey == "market.tag_cheap" {
			rowCol = colGreen
		} else if tagKey == "market.tag_high" {
			rowCol = colGold
		}
		a.drawText(screen, fmt.Sprintf("%-22s %7dG %7dG %5d   %s",
			it.Name.Get(lang), e.BuyPrice(it.ID), e.SellPrice(it.ID),
			e.Player.Inventory[it.ID], a.i18n.T(tagKey)), x+36, ry, 16, rowCol)
	}
	if len(items) > 0 && a.marketCursor < len(items) {
		a.drawText(screen, items[a.marketCursor].Desc.Get(lang), x+24, y+h-38, 16, colAmber)
	}
	a.drawText(screen, "[↑/↓] Select  |  [B] Buy  |  [X] Sell  |  [E] Equip  |  [Esc] Leave", x+24, y+h-16, 13, colMuted)
}

func (a *App) drawBoard(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	quests := e.CityQuests()

	a.drawText(screen, a.i18n.T("board.title", e.CurrentCity().Name.Get(lang)), x+24, y+20, 22, colGold)
	for i, q := range quests {
		qy := y + 72 + i*120
		drawBox(screen, x+24, qy, w-48, 104, colPromptBg, colBorder)
		qp := e.QuestState(q.ID)
		status := a.i18n.T("board.open")
		stCol := colMuted
		if qp.Completed {
			status = a.i18n.T("board.done")
		} else if e.IsQuestReady(q) {
			status, stCol = a.i18n.T("board.ready"), colGreen
		} else if qp.Accepted {
			status, stCol = a.i18n.T("board.active"), colGold
		}
		prog := ""
		if qp.Accepted && !qp.Completed {
			cur := qp.Kills
			if q.Type == data.QuestDeliver {
				cur = e.Player.Inventory[q.TargetID]
			}
			prog = fmt.Sprintf(" (%d/%d)", cur, q.Required)
		}
		a.drawText(screen, fmt.Sprintf("[%d] %s  %s%s", i+1, q.Title.Get(lang), status, prog), x+40, qy+14, 18, stCol)
		a.drawText(screen, q.Desc.Get(lang), x+40, qy+44, 15, colCream)
		a.drawText(screen, fmt.Sprintf("Reward: %dG, %d EXP", q.RewardGold, q.RewardEXP), x+40, qy+72, 15, colGold)
	}
}

func (a *App) drawCombat(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	mon, ok := e.CurrentMonster()
	if !ok {
		return
	}
	skill := e.CurrentClass().Skill

	a.drawText(screen, a.i18n.T("combat.title", mon.Name.Get(lang), mon.Level), x+24, y+20, 24, colRed)

	// Arena stage with full-resolution HD pixel art sprites!
	drawBox(screen, x+24, y+60, w-48, 300, color.RGBA{0x1A, 0x16, 0x14, 0xFF}, colBorder)

	if hero := a.assets.Classes[e.Player.ClassID]; hero != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		op.GeoM.Scale(2.0, 2.0)
		op.GeoM.Translate(float64(x+110), float64(y+88))
		if a.playerGlow > 0 {
			op.ColorScale.Scale(1.35, 1.25, 0.85, 1)
		}
		screen.DrawImage(hero, op)
	}

	a.drawText(screen, "VS", x+w/2-20, y+195, 32, colGold)

	if enemy := a.assets.Monsters[mon.ID]; enemy != nil {
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterNearest
		op.GeoM.Scale(2.0, 2.0)
		op.GeoM.Translate(float64(x+w-330), float64(y+108))
		if a.enemyFlash > 0 {
			op.ColorScale.Scale(1.8, 0.45, 0.45, 1)
		}
		screen.DrawImage(enemy, op)
	}

	// Enemy HP bar
	a.drawGauge(screen, x+42, y+378, 340, 20, mon.Name.Get(lang), e.Combat.EnemyHP, e.Combat.EnemyMaxHP, colRed)
	a.drawText(screen, fmt.Sprintf("ATK:%d  DEF:%d", mon.ATK, mon.DEF), x+540, y+379, 16, colMuted)

	// Combat actions
	opts := []string{
		a.i18n.T("combat.opt_attack"),
		a.i18n.T("combat.opt_skill", skill.Name.Get(lang), skill.StaminaCost),
		a.i18n.T("combat.opt_defend"),
		a.i18n.T("combat.opt_item"),
		a.i18n.T("combat.opt_flee"),
	}
	for i, line := range opts {
		a.drawText(screen, line, x+42, y+418+i*28, 17, colCream)
	}
}

func (a *App) drawTravel(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	city := e.CurrentCity()

	a.drawText(screen, a.i18n.T("travel.title", city.Name.Get(lang)), x+24, y+20, 22, colGold)
	a.drawText(screen, a.i18n.T("travel.desc"), x+24, y+56, 16, colMuted)

	for i, r := range city.Routes {
		dest := e.Cat.CityByID[r.To]
		ry := y + 100 + i*100
		drawBox(screen, x+24, ry, w-48, 84, colPromptBg, colBorder)
		a.drawText(screen, fmt.Sprintf("[%d] %s   (%d turns, STM -%d)", i+1, dest.Name.Get(lang), r.Turns, r.Turns*10),
			x+40, ry+14, 18, colGold)
		a.drawText(screen, dest.Desc.Get(lang), x+40, ry+46, 15, colCream)
	}
}

func (a *App) drawSidePanel(screen *ebiten.Image, x, y, w, h int) {
	e := a.engine
	lang := a.i18n.Lang()
	drawBox(screen, x, y, w, h, colPanelBg, colBorder)

	cy := y + 14
	a.drawText(screen, "["+a.i18n.T("panel.stats")+"]", x+14, cy, 16, colGold)
	cy += 24
	a.drawText(screen, fmt.Sprintf("ATK:%d DEF:%d", e.PlayerATK(), e.PlayerDEF()), x+14, cy, 15, colCream)
	cy += 20
	a.drawText(screen, fmt.Sprintf("STR:%d AGI:%d INT:%d CHA:%d", e.Player.Stats.STR, e.Player.Stats.AGI, e.Player.Stats.INT, e.Player.Stats.CHA), x+14, cy, 14, colMuted)
	cy += 22
	wName, aName := "-", "-"
	if wItem, ok := e.Cat.ItemByID[e.Player.WeaponID]; ok {
		wName = wItem.Name.Get(lang)
	}
	if aItem, ok := e.Cat.ItemByID[e.Player.ArmorID]; ok {
		aName = aItem.Name.Get(lang)
	}
	a.drawText(screen, "WPN: "+wName, x+14, cy, 14, colAmber)
	cy += 20
	a.drawText(screen, "ARM: "+aName, x+14, cy, 14, colCyan)
	cy += 30

	// Inventory
	a.drawText(screen, "["+a.i18n.T("panel.inventory", e.UsedCarry(), e.MaxCarry())+"]", x+14, cy, 16, colGold)
	cy += 24
	keys := make([]string, 0, len(e.Player.Inventory))
	for id, qty := range e.Player.Inventory {
		if qty > 0 {
			keys = append(keys, id)
		}
	}
	sort.Strings(keys)
	for i, id := range keys {
		if i >= 8 {
			a.drawText(screen, fmt.Sprintf("... +%d", len(keys)-8), x+14, cy, 14, colMuted)
			cy += 20
			break
		}
		it := e.Cat.ItemByID[id]
		a.drawText(screen, fmt.Sprintf("- %s x%d", it.Name.Get(lang), e.Player.Inventory[id]), x+14, cy, 14, colCream)
		cy += 20
	}

	// Chronicle Logs
	cy = max(cy+16, y+h-196)
	a.drawText(screen, "["+a.i18n.T("panel.log")+"]", x+14, cy, 16, colGold)
	cy += 24
	start := max(0, len(e.Logs)-6)
	for _, line := range e.Logs[start:] {
		if len([]rune(line)) > 34 {
			line = string([]rune(line)[:33]) + "…"
		}
		a.drawText(screen, "> "+line, x+14, cy, 13, colMuted)
		cy += 22
	}
}

func (a *App) drawGauge(screen *ebiten.Image, x, y, w, h int, label string, cur, maxVal int, fillCol color.RGBA) {
	a.drawText(screen, label, x, y-1, 15, fillCol)
	bx := x + 48
	vector.DrawFilledRect(screen, float32(bx), float32(y), float32(w), float32(h), colBarBg, false)
	if maxVal > 0 && cur > 0 {
		ratio := float32(cur) / float32(maxVal)
		if ratio > 1 {
			ratio = 1
		}
		vector.DrawFilledRect(screen, float32(bx), float32(y), float32(w)*ratio, float32(h), fillCol, false)
	}
	vector.StrokeRect(screen, float32(bx), float32(y), float32(w), float32(h), 1, colBorder, false)
	a.drawText(screen, fmt.Sprintf("%d/%d", cur, maxVal), bx+w+8, y-1, 14, colCream)
}

func (a *App) drawText(screen *ebiten.Image, s string, x, y int, size float64, c color.RGBA) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	face := &text.GoTextFace{
		Source: a.assets.FontSource,
		Size:   size,
	}
	text.Draw(screen, s, face, op)
}

func drawBox(screen *ebiten.Image, x, y, w, h int, fill, border color.RGBA) {
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), fill, false)
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 1, border, false)
}
