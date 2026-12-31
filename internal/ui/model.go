package ui

import (
	"fmt"
	"image/color"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

type animTickMsg time.Time
type flashClearMsg struct{}

func animTickCmd() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(t time.Time) tea.Msg {
		return animTickMsg(t)
	})
}

func flashClearCmd() tea.Cmd {
	return tea.Tick(190*time.Millisecond, func(time.Time) tea.Msg {
		return flashClearMsg{}
	})
}

type Model struct {
	cat          *data.Catalog
	i18n         *i18n.Bundle
	engine       *game.Engine
	creating     bool
	nameInput    textinput.Model
	classCursor  int
	cmdInput     textinput.Model
	cmdFocused   bool
	marketCursor int
	width        int
	height       int
	createErr    string
	animFrame    int
	enemyFlash   bool
	playerGlow   bool
	facingLeft   bool
	walkStep     int
	hideSide     bool
}

func NewModel(cat *data.Catalog, bundle *i18n.Bundle) Model {
	ni := textinput.New()
	ni.Placeholder = bundle.T("app.name_placeholder")
	ni.CharLimit = 18
	ni.Width = 22
	ni.Focus()

	ci := textinput.New()
	ci.Placeholder = "help"
	ci.CharLimit = 64
	ci.Width = 52

	return Model{
		cat:       cat,
		i18n:      bundle,
		creating:  true,
		nameInput: ni,
		cmdInput:  ci,
		width:     104,
		height:    32,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, animTickCmd())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case animTickMsg:
		m.animFrame++
		return m, animTickCmd()

	case flashClearMsg:
		m.enemyFlash = false
		m.playerGlow = false
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if msg.String() == "ctrl+l" {
			if m.i18n.Lang() == i18n.LangKO {
				m.i18n.SetLang(i18n.LangEN)
			} else {
				m.i18n.SetLang(i18n.LangKO)
			}
			if m.engine != nil {
				m.engine.Log(m.i18n.T("msg.lang_changed"))
			}
			return m, nil
		}

		if m.creating {
			return m.updateCreation(msg)
		}
		return m.updateGame(msg)
	}

	if m.creating {
		var cmd tea.Cmd
		m.nameInput, cmd = m.nameInput.Update(msg)
		return m, cmd
	}
	if m.cmdFocused {
		var cmd tea.Cmd
		m.cmdInput, cmd = m.cmdInput.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) updateCreation(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up":
		if m.classCursor > 0 {
			m.classCursor--
		}
		return m, nil
	case "down":
		if m.classCursor < len(m.cat.Classes)-1 {
			m.classCursor++
		}
		return m, nil
	case "1", "2", "3", "4":
		idx := int(msg.String()[0] - '1')
		if idx >= 0 && idx < len(m.cat.Classes) {
			m.classCursor = idx
		}
		return m, nil
	case "L":
		eng, err := game.NewEngine(m.cat, m.i18n, "Aldric", "knight", 0)
		if err == nil {
			if loadErr := eng.LoadFromFile(game.DefaultSavePath()); loadErr == nil {
				eng.Log(m.i18n.T("msg.loaded"))
				m.engine = eng
				m.creating = false
				m.createErr = ""
				return m, nil
			}
		}
		m.createErr = m.i18n.T("msg.no_save")
		return m, nil
	case "enter":
		cls := m.cat.Classes[m.classCursor]
		eng, err := game.NewEngine(m.cat, m.i18n, m.nameInput.Value(), cls.ID, 0)
		if err != nil {
			m.createErr = err.Error()
			return m, nil
		}
		m.engine = eng
		m.creating = false
		m.createErr = ""
		return m, nil
	}

	var cmd tea.Cmd
	m.nameInput, cmd = m.nameInput.Update(msg)
	return m, cmd
}

func (m Model) updateGame(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.cmdFocused {
		switch msg.String() {
		case "esc":
			m.cmdFocused = false
			m.cmdInput.Blur()
			m.cmdInput.SetValue("")
			return m, nil
		case "enter":
			raw := m.cmdInput.Value()
			m.cmdInput.SetValue("")
			m.cmdFocused = false
			m.cmdInput.Blur()
			m.engine.ExecuteCommand(raw)
			if m.engine.QuitSignal {
				return m, tea.Quit
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.cmdInput, cmd = m.cmdInput.Update(msg)
		return m, cmd
	}

	key := msg.String()
	if key == ":" || key == "/" {
		m.cmdFocused = true
		m.cmdInput.Focus()
		return m, textinput.Blink
	}
	if key == "?" {
		m.engine.Log(m.i18n.T("msg.help"))
		return m, nil
	}

	switch m.engine.Screen {
	case game.ScreenExplore:
		switch key {
		case "w", "up":
			m.engine.Move(0, -1)
			m.walkStep++
		case "s", "down":
			m.engine.Move(0, 1)
			m.walkStep++
		case "a", "left":
			m.facingLeft = true
			m.engine.Move(-1, 0)
			m.walkStep++
		case "d", "right":
			m.facingLeft = false
			m.engine.Move(1, 0)
			m.walkStep++
		case "e", "enter":
			m.engine.Interact()
		case "h":
			if m.engine.Zone == game.ZoneTown {
				m.engine.EnterWilds()
			} else {
				m.engine.ReturnToTown()
			}
		case "tab":
			m.hideSide = !m.hideSide
		case "m":
			m.engine.Screen = game.ScreenTravel
		case "q":
			return m, tea.Quit
		}

	case game.ScreenTavern:
		menu := m.engine.TavernMenu()
		switch key {
		case "1", "2", "3", "4":
			idx := int(key[0] - '1')
			if idx < len(menu) {
				m.engine.EatItem(menu[idx].ID, true)
			}
		case "r", "R":
			m.engine.RestAtTavern()
		case "5":
			m.engine.HearRumor()
		case "6", "esc":
			m.engine.Screen = game.ScreenExplore
		}

	case game.ScreenMarket:
		items := m.engine.MarketItems()
		if m.marketCursor >= len(items) && len(items) > 0 {
			m.marketCursor = len(items) - 1
		}
		switch key {
		case "up", "w":
			if m.marketCursor > 0 {
				m.marketCursor--
			}
		case "down", "s":
			if m.marketCursor < len(items)-1 {
				m.marketCursor++
			}
		case "b", "B":
			if len(items) > 0 {
				m.engine.BuyItem(items[m.marketCursor].ID, 1)
			}
		case "S", "x":
			if len(items) > 0 {
				m.engine.SellItem(items[m.marketCursor].ID, 1)
			}
		case "e", "E":
			if len(items) > 0 {
				m.engine.EquipItem(items[m.marketCursor].ID)
			}
		case "esc":
			m.engine.Screen = game.ScreenExplore
		}

	case game.ScreenBoard:
		quests := m.engine.CityQuests()
		switch key {
		case "1", "2", "3":
			idx := int(key[0] - '1')
			if idx < len(quests) {
				m.engine.InteractQuest(quests[idx])
			}
		case "esc":
			m.engine.Screen = game.ScreenExplore
		}

	case game.ScreenCombat:
		switch key {
		case "1":
			m.engine.CombatAttack()
			m.enemyFlash = true
			return m, flashClearCmd()
		case "2":
			m.engine.CombatSkill()
			m.enemyFlash = true
			m.playerGlow = true
			return m, flashClearCmd()
		case "3":
			m.engine.CombatDefend()
			m.playerGlow = true
			return m, flashClearCmd()
		case "4":
			m.engine.CombatUseHealingItem()
			m.playerGlow = true
			return m, flashClearCmd()
		case "5":
			m.engine.CombatFlee()
		}

	case game.ScreenTravel:
		routes := m.engine.CurrentCity().Routes
		switch key {
		case "1", "2", "3", "4":
			idx := int(key[0] - '1')
			if idx < len(routes) {
				m.engine.TravelTo(routes[idx].To)
			}
		case "esc":
			m.engine.Screen = game.ScreenExplore
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.creating {
		return m.viewCreation()
	}
	return m.viewGame()
}

func (m Model) viewCreation() string {
	lang := m.i18n.Lang()
	var left strings.Builder

	banner := styleTitle.Render(`
  ____ ___  _   _ ____   ___  _     ___  ____  ____  
 / ___/ _ \| \ | / ___| / _ \| |   / _ \|  _ \|  _ \ 
| |  | | | |  \| \___ \| | | | |  | | | | |_) | | | |
| |__| |_| | |\  |___) | |_| | |__| |_| |  _ <| |_| |
 \____\___/|_| \_|____/ \___/|_____\___/|_| \_\____/ 
`)
	left.WriteString(banner + "\n")
	left.WriteString(styleSubtle.Render("  "+m.i18n.T("app.subtitle")) + "\n\n")
	left.WriteString("  " + m.i18n.T("app.create_prompt") + "\n\n")
	left.WriteString(fmt.Sprintf("  %s: %s\n\n", styleTitle.Render(m.i18n.T("app.name_label")), m.nameInput.View()))
	left.WriteString("  " + styleTitle.Render(m.i18n.T("app.class_label")) + "\n\n")

	for i, cls := range m.cat.Classes {
		cursor := "  "
		nameStyle := lipgloss.NewStyle().Foreground(colorCream)
		if i == m.classCursor {
			cursor = styleSelected.Render("> ")
			nameStyle = styleSelected
		}
		line := fmt.Sprintf("  %s[%d] %-10s  HP:%d STM:%d BAG:%d GOLD:%dG\n      %s\n      %s: %s\n",
			cursor, i+1,
			nameStyle.Render(cls.Name.Get(lang)),
			cls.BaseHP, cls.BaseStamina, cls.BaseCarry, cls.StartingGold,
			styleSubtle.Render(cls.Desc.Get(lang)),
			styleGoldTxt.Render(cls.Skill.Name.Get(lang)),
			styleSubtle.Render(cls.Skill.Desc.Get(lang)),
		)
		left.WriteString(line + "\n")
	}

	if m.createErr != "" {
		left.WriteString("  " + styleDanger.Render(m.createErr) + "\n\n")
	}
	left.WriteString("  " + styleSubtle.Render(m.i18n.T("app.load_hint")) + "\n")

	// Right portrait card showing full-body TrueColor pixel art for the selected class
	selected := m.cat.Classes[m.classCursor]
	sprite := RenderSprite("classes", selected.ID)
	portraitCard := stylePanel.Width(30).Align(lipgloss.Center).Render(
		styleTitle.Render(selected.Name.Get(lang)) + "\n\n" +
			sprite + "\n\n" +
			styleSubtle.Render(fmt.Sprintf("STR:%d AGI:%d VIT:%d\nINT:%d CHA:%d",
				selected.Stats.STR, selected.Stats.AGI, selected.Stats.VIT,
				selected.Stats.INT, selected.Stats.CHA)),
	)

	leftCard := stylePanel.Render(left.String())
	return lipgloss.JoinHorizontal(lipgloss.Top, leftCard, portraitCard)
}

func (m Model) viewGame() string {
	e := m.engine
	lang := m.i18n.Lang()
	city := e.CurrentCity()
	cls := e.CurrentClass()

	zoneLabel := m.i18n.T("loc.town")
	if e.Zone == game.ZoneWilds {
		zoneLabel = city.WildsName.Get(lang)
	}
	modeKey := "mode." + string(e.Screen)
	if m.cmdFocused {
		modeKey = "mode.command"
	}

	header := styleHeader.Render(fmt.Sprintf(
		" %s | %s (%s %s) | %s | %s :: %s ",
		m.i18n.T("app.title"),
		e.Player.Name,
		cls.Name.Get(lang),
		m.i18n.T("stat.level", e.Player.Level),
		m.i18n.T("stat.day", e.Day, m.i18n.T(e.Time.Key())),
		city.Name.Get(lang),
		zoneLabel,
	)) + " " + styleModeBadge.Render(m.i18n.T(modeKey))

	statsBar := fmt.Sprintf(
		" %s %s %d/%d | %s %s %d/%d | %s %s %d/%d | %s %s | %s",
		styleHP.Render(m.i18n.T("stat.hp")),
		renderBar(e.Player.HP, e.Player.MaxHP, 8, styleHP), e.Player.HP, e.Player.MaxHP,
		styleHunger.Render(m.i18n.T("stat.hunger")),
		renderBar(e.Player.Hunger, e.Player.MaxHunger, 8, styleHunger), e.Player.Hunger, e.Player.MaxHunger,
		styleStamina.Render(m.i18n.T("stat.stamina")),
		renderBar(e.Player.Stamina, e.Player.MaxStamina, 8, styleStamina), e.Player.Stamina, e.Player.MaxStamina,
		styleGoldTxt.Render(m.i18n.T("stat.gold")),
		styleGoldTxt.Render(fmt.Sprintf("%dG", e.Player.Gold)),
		styleSubtle.Render(m.i18n.T("stat.exp", e.Player.EXP, e.Player.NextEXP)),
	)

	rightW := 32
	if m.width >= 130 {
		rightW = 36
	}
	var body string
	if m.hideSide && m.engine.Screen == game.ScreenExplore {
		leftW := max(56, m.width-4)
		body = stylePanel.Width(leftW).Render(m.viewMainPanel(leftW))
	} else {
		leftW := max(56, m.width-rightW-6)
		leftPanel := stylePanel.Width(leftW).Render(m.viewMainPanel(leftW))
		rightPanel := stylePanel.Width(rightW).Render(m.viewSidePanel())
		body = lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
	}

	hintKey := "hint." + string(e.Screen)
	if m.cmdFocused {
		hintKey = "hint.command"
	}
	hintLine := styleSubtle.Render(" " + m.i18n.T(hintKey))

	promptPrefix := stylePrompt.Render(fmt.Sprintf(" %s@%s:~$ ", strings.ToLower(e.Player.Name), e.CityID))
	var promptLine string
	if m.cmdFocused {
		promptLine = promptPrefix + m.cmdInput.View()
	} else {
		promptLine = promptPrefix + styleSubtle.Render("(:)")
	}

	return strings.Join([]string{header, statsBar, body, hintLine, promptLine}, "\n")
}

func (m Model) viewMainPanel(leftW int) string {
	switch m.engine.Screen {
	case game.ScreenTavern:
		return m.viewTavern()
	case game.ScreenMarket:
		return m.viewMarket()
	case game.ScreenBoard:
		return m.viewBoard()
	case game.ScreenCombat:
		return m.viewCombat()
	case game.ScreenTravel:
		return m.viewTravel()
	default:
		return m.viewExplore(leftW)
	}
}

func (m Model) viewExplore(leftW int) string {
	e := m.engine
	lang := m.i18n.Lang()
	city := e.CurrentCity()
	title := city.Name.Get(lang) + " :: " + m.i18n.T("loc.town")
	if e.Zone == game.ZoneWilds {
		title = city.WildsName.Get(lang)
	}

	viewCols := max(52, leftW-4)
	viewRows := max(16, m.height-10)

	var b strings.Builder
	b.WriteString(styleTitle.Render("["+title+"]") + "\n\n")
	b.WriteString(RenderWorldView(e, viewCols, viewRows, m.animFrame, m.facingLeft, m.walkStep) + "\n\n")

	near := e.NearbyFacility()
	switch near {
	case 'T':
		b.WriteString(styleGood.Render("> " + m.i18n.T("prompt.near_tavern")))
	case 'M':
		b.WriteString(styleGood.Render("> " + m.i18n.T("prompt.near_market")))
	case 'B':
		b.WriteString(styleGood.Render("> " + m.i18n.T("prompt.near_board")))
	case '>':
		b.WriteString(styleGood.Render("> " + m.i18n.T("prompt.near_gate")))
	case '<':
		b.WriteString(styleGood.Render("> " + m.i18n.T("prompt.near_exit")))
	default:
		if e.Zone == game.ZoneWilds {
			b.WriteString(styleSubtle.Render("> " + m.i18n.T("prompt.wilds_walk")))
		} else {
			b.WriteString(styleSubtle.Render("> " + city.Desc.Get(lang)))
		}
	}
	return b.String()
}

func (m Model) viewTavern() string {
	e := m.engine
	lang := m.i18n.Lang()
	city := e.CurrentCity()

	interior := RenderTavernInterior(m.animFrame)
	var menuText strings.Builder
	menuText.WriteString(styleTitle.Render(m.i18n.T("tavern.title", city.TavernName.Get(lang))) + "\n\n")
	menuText.WriteString(m.i18n.T("tavern.greeting") + "\n\n")

	for i, it := range e.TavernMenu() {
		menuText.WriteString(fmt.Sprintf(" [%d] %-14s %3dG\n     %s\n",
			i+1,
			it.Name.Get(lang),
			it.BasePrice,
			styleSubtle.Render(it.Desc.Get(lang)),
		))
	}
	menuText.WriteString("\n")
	menuText.WriteString(fmt.Sprintf(" [R] %s (%dG)\n", m.i18n.T("tavern.rest"), game.TavernRestCost))
	menuText.WriteString(fmt.Sprintf(" [5] %s\n", m.i18n.T("tavern.rumor")))
	menuText.WriteString(fmt.Sprintf(" [6] %s\n", m.i18n.T("tavern.leave")))

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		lipgloss.NewStyle().PaddingRight(2).Render(interior),
		menuText.String(),
	)
}

func (m Model) viewMarket() string {
	e := m.engine
	lang := m.i18n.Lang()
	items := e.MarketItems()

	var b strings.Builder
	b.WriteString(styleTitle.Render(m.i18n.T("market.title", e.CurrentCity().Name.Get(lang))) + "\n\n")
	b.WriteString(styleSubtle.Render(fmt.Sprintf("    %-18s %6s %6s %4s %s",
		m.i18n.T("market.col_item"),
		m.i18n.T("market.col_buy"),
		m.i18n.T("market.col_sell"),
		m.i18n.T("market.col_own"),
		m.i18n.T("market.col_tag"),
	)) + "\n")

	start := 0
	maxRows := 12
	if m.marketCursor >= maxRows {
		start = m.marketCursor - maxRows + 1
	}
	end := min(len(items), start+maxRows)

	for i := start; i < end; i++ {
		it := items[i]
		cursor := "  "
		if i == m.marketCursor {
			cursor = styleSelected.Render("> ")
		}
		tagKey := e.MarketTag(it.ID)
		tagTxt := m.i18n.T(tagKey)
		switch tagKey {
		case "market.tag_boom":
			tagTxt = styleDanger.Render(tagTxt)
		case "market.tag_cheap":
			tagTxt = styleGood.Render(tagTxt)
		case "market.tag_high":
			tagTxt = styleGoldTxt.Render(tagTxt)
		default:
			tagTxt = styleSubtle.Render(tagTxt)
		}
		b.WriteString(fmt.Sprintf("%s%-18s %5dG %5dG %4d  %s\n",
			cursor,
			it.Name.Get(lang),
			e.BuyPrice(it.ID),
			e.SellPrice(it.ID),
			e.Player.Inventory[it.ID],
			tagTxt,
		))
	}
	if len(items) > 0 && m.marketCursor < len(items) {
		b.WriteString("\n" + styleSubtle.Render("  "+items[m.marketCursor].Desc.Get(lang)))
	}
	return b.String()
}

func (m Model) viewBoard() string {
	e := m.engine
	lang := m.i18n.Lang()
	quests := e.CityQuests()

	var b strings.Builder
	b.WriteString(styleTitle.Render(m.i18n.T("board.title", e.CurrentCity().Name.Get(lang))) + "\n\n")
	for i, q := range quests {
		qp := e.QuestState(q.ID)
		status := styleSubtle.Render(m.i18n.T("board.open"))
		if qp.Completed {
			status = styleSubtle.Render(m.i18n.T("board.done"))
		} else if e.IsQuestReady(q) {
			status = styleGood.Render(m.i18n.T("board.ready"))
		} else if qp.Accepted {
			status = styleGoldTxt.Render(m.i18n.T("board.active"))
		}
		prog := ""
		if qp.Accepted && !qp.Completed {
			cur := qp.Kills
			if q.Type == data.QuestDeliver {
				cur = e.Player.Inventory[q.TargetID]
			}
			prog = fmt.Sprintf(" (%d/%d)", cur, q.Required)
		}
		b.WriteString(fmt.Sprintf("  [%d] %s %s%s\n      %s\n      Reward: %dG, %d EXP\n\n",
			i+1,
			q.Title.Get(lang),
			status,
			prog,
			styleSubtle.Render(q.Desc.Get(lang)),
			q.RewardGold,
			q.RewardEXP,
		))
	}
	return b.String()
}

func (m Model) viewCombat() string {
	e := m.engine
	lang := m.i18n.Lang()
	mon, ok := e.CurrentMonster()
	if !ok {
		return ""
	}
	skill := e.CurrentClass().Skill

	var heroSprite, enemySprite string
	if m.playerGlow {
		heroSprite = RenderSpriteFlash("classes", e.Player.ClassID, color.RGBA{R: 255, G: 215, B: 80, A: 255}, 0.45)
	} else {
		heroSprite = RenderSprite("classes", e.Player.ClassID)
	}
	if m.enemyFlash {
		enemySprite = RenderSpriteFlash("monsters", mon.ID, color.RGBA{R: 255, G: 55, B: 55, A: 255}, 0.60)
	} else {
		enemySprite = RenderSprite("monsters", mon.ID)
	}

	vsBadge := lipgloss.NewStyle().
		Bold(true).
		Foreground(colorGold).
		Padding(4, 2).
		Render("VS")

	stage := lipgloss.JoinHorizontal(
		lipgloss.Bottom,
		heroSprite,
		vsBadge,
		enemySprite,
	)

	var b strings.Builder
	b.WriteString(styleDanger.Render(m.i18n.T("combat.title", mon.Name.Get(lang), mon.Level)) + "\n\n")
	b.WriteString(stage + "\n\n")
	b.WriteString("  " + renderBar(e.Combat.EnemyHP, e.Combat.EnemyMaxHP, 18, styleHP) + " ")
	b.WriteString(m.i18n.T("combat.enemy_hp", e.Combat.EnemyHP, e.Combat.EnemyMaxHP, mon.ATK, mon.DEF) + "\n\n")
	b.WriteString("  " + m.i18n.T("combat.opt_attack") + "\n")
	b.WriteString("  " + m.i18n.T("combat.opt_skill", skill.Name.Get(lang), skill.StaminaCost) + "\n")
	b.WriteString("  " + m.i18n.T("combat.opt_defend") + "\n")
	b.WriteString("  " + m.i18n.T("combat.opt_item") + "\n")
	b.WriteString("  " + m.i18n.T("combat.opt_flee") + "\n")
	return b.String()
}

func (m Model) viewTravel() string {
	e := m.engine
	lang := m.i18n.Lang()
	city := e.CurrentCity()

	var b strings.Builder
	b.WriteString(styleTitle.Render(m.i18n.T("travel.title", city.Name.Get(lang))) + "\n\n")
	b.WriteString("  " + m.i18n.T("travel.desc") + "\n\n")
	for i, r := range city.Routes {
		dest := e.Cat.CityByID[r.To]
		b.WriteString(fmt.Sprintf("  [%d] %-14s (%d turns, STM -%d)\n      %s\n\n",
			i+1,
			dest.Name.Get(lang),
			r.Turns,
			r.Turns*10,
			styleSubtle.Render(dest.Desc.Get(lang)),
		))
	}
	return b.String()
}

func (m Model) viewSidePanel() string {
	e := m.engine
	lang := m.i18n.Lang()
	var b strings.Builder

	if e.Screen == game.ScreenExplore {
		b.WriteString(styleTitle.Render("["+m.i18n.T("panel.legend")+"]") + "\n")
		if e.Zone == game.ZoneTown {
			b.WriteString(" " + m.i18n.T("legend.player") + " | " + m.i18n.T("legend.tavern") + "\n")
			b.WriteString(" " + m.i18n.T("legend.market") + "\n")
			b.WriteString(" " + m.i18n.T("legend.board") + " | " + m.i18n.T("legend.gate") + "\n\n")
		} else {
			b.WriteString(" " + m.i18n.T("legend.exit") + " | " + m.i18n.T("legend.monster") + "\n")
			b.WriteString(" " + m.i18n.T("legend.herb") + " | " + m.i18n.T("legend.chest") + "\n\n")
		}
	}

	b.WriteString(styleTitle.Render("["+m.i18n.T("panel.stats")+"]") + "\n")
	b.WriteString(fmt.Sprintf(" ATK:%d DEF:%d STR:%d AGI:%d INT:%d CHA:%d\n",
		e.PlayerATK(), e.PlayerDEF(), e.Player.Stats.STR, e.Player.Stats.AGI, e.Player.Stats.INT, e.Player.Stats.CHA))
	wName := "-"
	if w, ok := e.Cat.ItemByID[e.Player.WeaponID]; ok {
		wName = w.Name.Get(lang)
	}
	aName := "-"
	if a, ok := e.Cat.ItemByID[e.Player.ArmorID]; ok {
		aName = a.Name.Get(lang)
	}
	b.WriteString(fmt.Sprintf(" WPN: %s | ARM: %s\n\n", wName, aName))

	b.WriteString(styleTitle.Render("["+m.i18n.T("panel.inventory", e.UsedCarry(), e.MaxCarry())+"]") + "\n")
	keys := make([]string, 0, len(e.Player.Inventory))
	for id, qty := range e.Player.Inventory {
		if qty > 0 {
			keys = append(keys, id)
		}
	}
	sort.Strings(keys)
	for i, id := range keys {
		if i >= 6 {
			b.WriteString(styleSubtle.Render(fmt.Sprintf(" ... +%d\n", len(keys)-6)))
			break
		}
		it := e.Cat.ItemByID[id]
		b.WriteString(fmt.Sprintf(" - %s x%d\n", it.Name.Get(lang), e.Player.Inventory[id]))
	}
	b.WriteString("\n")

	b.WriteString(styleTitle.Render("["+m.i18n.T("panel.log")+"]") + "\n")
	start := max(0, len(e.Logs)-5)
	for _, line := range e.Logs[start:] {
		b.WriteString(" > " + line + "\n")
	}
	return b.String()
}
