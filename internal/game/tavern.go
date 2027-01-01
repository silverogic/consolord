package game

import (
	"fmt"

	"github.com/silverogic/consolord/internal/data"
)

const TavernRestCost = 20

// TavernMenu returns the food & drink items served at the tavern.
func (e *Engine) TavernMenu() []data.ItemDef {
	var menu []data.ItemDef
	for _, it := range e.Cat.Items {
		if it.Type == data.ItemFood {
			menu = append(menu, it)
		}
	}
	return menu
}

// BuyAndEatAtTavern buys a tavern dish (if in tavern or town) or consumes from inventory.
func (e *Engine) EatItem(itemID string, buyIfTavern bool) {
	it, ok := e.Cat.ItemByID[itemID]
	if !ok {
		return
	}
	if it.HP == 0 && it.Hunger == 0 && it.Stamina == 0 {
		return
	}

	if e.Player.Inventory[itemID] > 0 && !buyIfTavern {
		e.RemoveItem(itemID, 1)
	} else if buyIfTavern && (e.Zone == ZoneTown || e.Zone == ZoneTavern) {
		price := it.BasePrice
		if e.Player.Gold < price {
			e.Log(e.I18n.T("msg.not_enough_gold", price))
			return
		}
		e.Player.Gold -= price
	} else if e.Player.Inventory[itemID] > 0 {
		e.RemoveItem(itemID, 1)
	} else {
		e.Log(e.I18n.T("msg.no_item", it.Name.Get(e.I18n.Lang())))
		return
	}

	e.Player.Hunger = clamp(e.Player.Hunger+it.Hunger, 0, e.Player.MaxHunger)
	e.Player.HP = clamp(e.Player.HP+it.HP, 0, e.Player.MaxHP)
	e.Player.Stamina = clamp(e.Player.Stamina+it.Stamina, 0, e.Player.MaxStamina)
	if it.ATKBonus > 0 {
		e.Player.TempATK = max(e.Player.TempATK, it.ATKBonus)
	}
	if it.ID == "honey_ale" {
		e.Player.DrankAle = true
	}
	e.Log(e.I18n.T("msg.ate", it.Name.Get(e.I18n.Lang()), it.Hunger, it.HP, it.Stamina))
}

// RestAtTavern restores full HP and Stamina, advancing to the next morning and refreshing prices.
func (e *Engine) RestAtTavern() {
	if e.Player.Gold < TavernRestCost {
		e.Log(e.I18n.T("msg.not_enough_gold", TavernRestCost))
		return
	}
	e.Player.Gold -= TavernRestCost
	e.Player.HP = e.Player.MaxHP
	e.Player.Stamina = e.Player.MaxStamina
	e.Player.Hunger = clamp(e.Player.Hunger-10, 0, e.Player.MaxHunger)
	e.Player.DrankAle = false
	e.Day++
	e.DayMinutes = 7 * 60
	e.Time = TimeMorning
	e.RefreshMarket()
	e.Log(e.I18n.T("msg.rested", e.Day))
}

// HearRumor reveals the current dynamic market boom city and item.
func (e *Engine) HearRumor() {
	boomCity, okC := e.Cat.CityByID[e.Boom.CityID]
	boomItem, okI := e.Cat.ItemByID[e.Boom.ItemID]
	if !okC || !okI {
		e.Log(e.I18n.T("msg.no_rumor"))
		return
	}
	lang := e.I18n.Lang()
	var text string
	if e.Player.DrankAle {
		price := e.DailyPrices[boomCity.ID][boomItem.ID]
		text = e.I18n.Pick(
			fmt.Sprintf("%s에서 '%s' 가격이 폭등 중이라네! (시세 약 %dG)", boomCity.Name.Get(lang), boomItem.Name.Get(lang), price),
			fmt.Sprintf("'%s' prices are booming in %s! (Around %dG)", boomItem.Name.Get(lang), boomCity.Name.Get(lang), price),
		)
	} else {
		text = e.I18n.Pick(
			fmt.Sprintf("%s 쪽에서 '%s'을(를) 비싸게 찾는다는 소문이 있네. (꿀에일을 마시면 정확한 시세를 알 수 있음)", boomCity.Name.Get(lang), boomItem.Name.Get(lang)),
			fmt.Sprintf("Word is %s is paying top coin for '%s'. (Buy Honey Ale for exact price)", boomCity.Name.Get(lang), boomItem.Name.Get(lang)),
		)
	}
	e.Log(e.I18n.T("msg.rumor", text))
}

// CityQuests returns the quests posted on the current city's quest board.
func (e *Engine) CityQuests() []data.QuestDef {
	var list []data.QuestDef
	for _, q := range e.Cat.Quests {
		if q.CityID == e.CityID {
			list = append(list, q)
		}
	}
	return list
}

func (e *Engine) QuestState(questID string) *QuestProgress {
	qp, ok := e.Quests[questID]
	if !ok {
		qp = &QuestProgress{}
		e.Quests[questID] = qp
	}
	return qp
}

func (e *Engine) IsQuestReady(q data.QuestDef) bool {
	qp := e.QuestState(q.ID)
	if !qp.Accepted || qp.Completed {
		return false
	}
	if q.Type == data.QuestDeliver {
		return e.Player.Inventory[q.TargetID] >= q.Required
	}
	return qp.Kills >= q.Required
}

func (e *Engine) InteractQuest(q data.QuestDef) {
	qp := e.QuestState(q.ID)
	if qp.Completed {
		return
	}
	if !qp.Accepted {
		qp.Accepted = true
		e.Log(e.I18n.T("msg.quest_accepted", q.Title.Get(e.I18n.Lang())))
		return
	}
	if !e.IsQuestReady(q) {
		return
	}
	if q.Type == data.QuestDeliver {
		e.RemoveItem(q.TargetID, q.Required)
	}
	qp.Completed = true
	e.Player.Gold += q.RewardGold
	e.Log(e.I18n.T("msg.quest_completed", q.Title.Get(e.I18n.Lang()), q.RewardGold, q.RewardEXP))
	e.GrantEXP(q.RewardEXP)
}
