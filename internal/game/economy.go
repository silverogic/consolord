package game

import (
	"math"
	"slices"

	"github.com/silverogic/consolord/internal/data"
)

// RefreshMarket recalculates daily dynamic prices for all cities and rolls a new market boom rumor.
func (e *Engine) RefreshMarket() {
	// Pick one random city & demanded trade item for a boom event
	city := e.Cat.Cities[e.RNG.Intn(len(e.Cat.Cities))]
	boomItem := "spices"
	if len(city.Demands) > 0 {
		boomItem = city.Demands[e.RNG.Intn(len(city.Demands))]
	}
	e.Boom = MarketBoom{CityID: city.ID, ItemID: boomItem}

	for _, c := range e.Cat.Cities {
		if e.DailyPrices[c.ID] == nil {
			e.DailyPrices[c.ID] = make(map[string]int)
		}
		for _, it := range e.Cat.Items {
			mult := 1.0
			if slices.Contains(c.Specialties, it.ID) {
				mult = 0.72
			} else if slices.Contains(c.Demands, it.ID) {
				mult = 1.38
			}
			if e.Boom.CityID == c.ID && e.Boom.ItemID == it.ID {
				mult *= 1.45
			}
			// Daily fluctuation ±15%
			jitter := 0.85 + e.RNG.Float64()*0.30
			price := int(math.Round(float64(it.BasePrice) * mult * jitter))
			if price < 2 {
				price = 2
			}
			e.DailyPrices[c.ID][it.ID] = price
		}
	}
}

// BuyPrice returns the buy price in the current city, factoring in class trade bonus and CHA.
func (e *Engine) BuyPrice(itemID string) int {
	base := e.DailyPrices[e.CityID][itemID]
	if base <= 0 {
		base = e.Cat.ItemByID[itemID].BasePrice
	}
	discount := e.CurrentClass().TradeBonus + float64(e.Player.Stats.CHA)*0.006
	if discount > 0.25 {
		discount = 0.25
	}
	p := int(math.Round(float64(base) * (1.0 - discount)))
	return max(1, p)
}

// SellPrice returns the sell price in the current city.
func (e *Engine) SellPrice(itemID string) int {
	base := e.DailyPrices[e.CityID][itemID]
	if base <= 0 {
		base = e.Cat.ItemByID[itemID].BasePrice
	}
	it := e.Cat.ItemByID[itemID]
	ratio := 0.88
	if it.Type == data.ItemWeapon || it.Type == data.ItemArmor || it.Type == data.ItemBag {
		ratio = 0.55
	}
	bonus := e.CurrentClass().TradeBonus + float64(e.Player.Stats.CHA)*0.006
	if bonus > 0.22 {
		bonus = 0.22
	}
	p := int(math.Round(float64(base) * (ratio + bonus*0.5)))
	return max(1, p)
}

// MarketTag returns an i18n key indicating price trend for an item in the current city.
func (e *Engine) MarketTag(itemID string) string {
	city := e.CurrentCity()
	if e.Boom.CityID == city.ID && e.Boom.ItemID == itemID {
		return "market.tag_boom"
	}
	if slices.Contains(city.Specialties, itemID) {
		return "market.tag_cheap"
	}
	if slices.Contains(city.Demands, itemID) {
		return "market.tag_high"
	}
	return "market.tag_normal"
}

// MarketItems returns all tradable goods and gear stocked in the current city plus any loot owned.
func (e *Engine) MarketItems() []data.ItemDef {
	city := e.CurrentCity()
	seen := make(map[string]bool)
	var list []data.ItemDef

	for _, it := range e.Cat.Items {
		if it.Type == data.ItemTrade {
			list = append(list, it)
			seen[it.ID] = true
		}
	}
	for _, gearID := range city.GearStock {
		if it, ok := e.Cat.ItemByID[gearID]; ok && !seen[it.ID] {
			list = append(list, it)
			seen[it.ID] = true
		}
	}
	for id, qty := range e.Player.Inventory {
		if qty > 0 && !seen[id] {
			if it, ok := e.Cat.ItemByID[id]; ok {
				list = append(list, it)
				seen[it.ID] = true
			}
		}
	}
	return list
}

func (e *Engine) BuyItem(itemID string, qty int) {
	if qty <= 0 {
		qty = 1
	}
	it, ok := e.Cat.ItemByID[itemID]
	if !ok {
		return
	}
	cost := e.BuyPrice(itemID) * qty
	if e.Player.Gold < cost {
		e.Log(e.I18n.T("msg.not_enough_gold", cost))
		return
	}
	if e.UsedCarry()+it.Weight*qty > e.MaxCarry() {
		e.Log(e.I18n.T("msg.bag_full", e.UsedCarry(), e.MaxCarry()))
		return
	}
	e.Player.Gold -= cost
	if it.Type == data.ItemBag {
		e.Player.BagID = it.ID
		e.Log(e.I18n.T("msg.equipped", it.Name.Get(e.I18n.Lang())))
		return
	}
	e.Player.Inventory[itemID] += qty
	e.Log(e.I18n.T("msg.bought", it.Name.Get(e.I18n.Lang()), qty, cost))
}

func (e *Engine) SellItem(itemID string, qty int) {
	if qty <= 0 {
		qty = 1
	}
	it, ok := e.Cat.ItemByID[itemID]
	if !ok {
		return
	}
	own := e.Player.Inventory[itemID]
	if own <= 0 {
		e.Log(e.I18n.T("msg.no_item", it.Name.Get(e.I18n.Lang())))
		return
	}
	if qty > own {
		qty = own
	}
	gain := e.SellPrice(itemID) * qty
	e.RemoveItem(itemID, qty)
	e.Player.Gold += gain
	e.Log(e.I18n.T("msg.sold", it.Name.Get(e.I18n.Lang()), qty, gain))
}

func (e *Engine) EquipItem(itemID string) {
	it, ok := e.Cat.ItemByID[itemID]
	if !ok {
		return
	}
	if e.Player.Inventory[itemID] <= 0 && e.Player.WeaponID != itemID && e.Player.ArmorID != itemID {
		e.Log(e.I18n.T("msg.no_item", it.Name.Get(e.I18n.Lang())))
		return
	}
	switch it.Type {
	case data.ItemWeapon:
		if e.Player.WeaponID != "" && e.Player.WeaponID != itemID {
			e.Player.Inventory[e.Player.WeaponID]++
		}
		e.RemoveItem(itemID, 1)
		e.Player.WeaponID = itemID
		e.Log(e.I18n.T("msg.equipped", it.Name.Get(e.I18n.Lang())))
		e.logWeaponFit(it)
	case data.ItemArmor:
		if e.Player.ArmorID != "" && e.Player.ArmorID != itemID {
			e.Player.Inventory[e.Player.ArmorID]++
		}
		e.RemoveItem(itemID, 1)
		e.Player.ArmorID = itemID
		e.Log(e.I18n.T("msg.equipped", it.Name.Get(e.I18n.Lang())))
		e.logArmorFit(it)
	case data.ItemBag:
		e.RemoveItem(itemID, 1)
		e.Player.BagID = itemID
		e.Log(e.I18n.T("msg.equipped", it.Name.Get(e.I18n.Lang())))
	}
}
