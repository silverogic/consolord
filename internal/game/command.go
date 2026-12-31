package game

import (
	"strconv"
	"strings"

	"github.com/silverogic/consolord/internal/i18n"
)

// ExecuteCommand parses and runs a text prompt command (English or Korean aliases).
func (e *Engine) ExecuteCommand(raw string) {
	line := strings.TrimSpace(raw)
	if line == "" {
		return
	}
	fields := strings.Fields(line)
	cmd := strings.ToLower(fields[0])
	args := fields[1:]

	switch cmd {
	case "help", "?", "도움", "도움말":
		e.Log(e.I18n.T("msg.help"))

	case "lang", "언어":
		if len(args) == 0 {
			if e.I18n.Lang() == i18n.LangKO {
				e.I18n.SetLang(i18n.LangEN)
			} else {
				e.I18n.SetLang(i18n.LangKO)
			}
			e.Log(e.I18n.T("msg.lang_changed"))
			return
		}
		if l, ok := i18n.ParseLang(args[0]); ok {
			e.I18n.SetLang(l)
			e.Log(e.I18n.T("msg.lang_changed"))
		} else {
			e.Log(e.I18n.T("msg.unknown_cmd", args[0]))
		}

	case "tavern", "선술집":
		if e.Zone == ZoneTown {
			e.EnterTavern()
		} else if e.Zone == ZoneTavern {
			e.Screen = ScreenTavern
		}

	case "market", "시장":
		if e.Zone == ZoneTown {
			e.Screen = ScreenMarket
		}

	case "board", "quest", "quests", "의뢰":
		if e.Zone == ZoneTown {
			e.Screen = ScreenBoard
		}

	case "hunt", "wilds", "사냥", "사냥터":
		if e.Screen != ScreenCombat {
			e.EnterWilds()
		}

	case "town", "return", "마을", "귀환":
		if e.Screen != ScreenCombat {
			e.ReturnToTown()
		}

	case "eat", "drink", "use", "먹기", "마시기", "사용":
		if len(args) == 0 {
			e.Log(e.I18n.T("msg.help"))
			return
		}
		it, ok := e.FindItemByQuery(strings.Join(args, " "))
		if !ok {
			e.Log(e.I18n.T("msg.unknown_cmd", strings.Join(args, " ")))
			return
		}
		e.EatItem(it.ID, e.Screen == ScreenTavern)

	case "rest", "sleep", "휴식", "숙박":
		if e.Zone == ZoneTown {
			e.RestAtTavern()
		}

	case "rumor", "소문":
		if e.Zone == ZoneTown {
			e.HearRumor()
		}

	case "buy", "구매":
		if e.Zone != ZoneTown || len(args) == 0 {
			return
		}
		qty, query := parseQtyAndQuery(args)
		it, ok := e.FindItemByQuery(query)
		if !ok {
			e.Log(e.I18n.T("msg.unknown_cmd", query))
			return
		}
		e.BuyItem(it.ID, qty)

	case "sell", "판매":
		if e.Zone != ZoneTown || len(args) == 0 {
			return
		}
		qty, query := parseQtyAndQuery(args)
		it, ok := e.FindItemByQuery(query)
		if !ok {
			e.Log(e.I18n.T("msg.unknown_cmd", query))
			return
		}
		e.SellItem(it.ID, qty)

	case "equip", "장착":
		if len(args) == 0 {
			return
		}
		it, ok := e.FindItemByQuery(strings.Join(args, " "))
		if !ok {
			e.Log(e.I18n.T("msg.unknown_cmd", strings.Join(args, " ")))
			return
		}
		e.EquipItem(it.ID)

	case "travel", "go", "이동":
		if e.Screen == ScreenCombat {
			return
		}
		if len(args) == 0 {
			e.Screen = ScreenTravel
			return
		}
		e.TravelTo(strings.Join(args, " "))

	case "attack", "공격":
		if e.Screen == ScreenCombat {
			e.CombatAttack()
		}
	case "skill", "스킬":
		if e.Screen == ScreenCombat {
			e.CombatSkill()
		}
	case "defend", "방어":
		if e.Screen == ScreenCombat {
			e.CombatDefend()
		}
	case "flee", "도주":
		if e.Screen == ScreenCombat {
			e.CombatFlee()
		}

	case "save", "저장":
		path := DefaultSavePath()
		if err := e.SaveToFile(path); err == nil {
			e.Log(e.I18n.T("msg.saved", path))
		}

	case "load", "불러오기":
		if err := e.LoadFromFile(DefaultSavePath()); err != nil {
			e.Log(e.I18n.T("msg.no_save"))
		} else {
			e.Log(e.I18n.T("msg.loaded"))
		}

	case "title", "menu", "타이틀", "메인":
		e.TitleSignal = true

	case "quit", "exit", "종료":
		e.QuitSignal = true

	default:
		e.Log(e.I18n.T("msg.unknown_cmd", line))
	}
}

func parseQtyAndQuery(args []string) (int, string) {
	if len(args) >= 2 {
		if n, err := strconv.Atoi(args[len(args)-1]); err == nil && n > 0 {
			return n, strings.Join(args[:len(args)-1], " ")
		}
	}
	return 1, strings.Join(args, " ")
}
