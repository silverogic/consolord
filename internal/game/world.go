package game

import "strings"

// AdvanceTime advances the clock by n periods (morning->noon->evening->night).
func (e *Engine) AdvanceTime(periods int) {
	for i := 0; i < periods; i++ {
		e.Time++
		e.Player.Hunger = clamp(e.Player.Hunger-6, 0, e.Player.MaxHunger)
		if e.Player.Hunger == 0 {
			e.Player.HP = clamp(e.Player.HP-6, 1, e.Player.MaxHP)
			e.Log(e.I18n.T("msg.starving"))
		}
		if e.Time > TimeNight {
			e.Time = TimeMorning
			e.Day++
			e.Player.DrankAle = false
			e.RefreshMarket()
		}
	}
}

func (e *Engine) EnterTavern() {
	e.Zone = ZoneTavern
	e.Screen = ScreenExplore
	e.LoadCurrentMap()
	city := e.CurrentCity()
	e.Log(e.I18n.Pick(city.TavernName.KO+"에 들어왔습니다.", "Entered "+city.TavernName.EN+"."))
}

func (e *Engine) EnterWilds() {
	e.Zone = ZoneWilds
	e.Screen = ScreenExplore
	e.LoadCurrentMap()
	city := e.CurrentCity()
	e.Log(e.I18n.T("msg.entered_wilds", city.WildsName.Get(e.I18n.Lang())))
}

func (e *Engine) ReturnToTown() {
	e.Zone = ZoneTown
	e.Screen = ScreenExplore
	e.LoadCurrentMap()
	city := e.CurrentCity()
	e.Log(e.I18n.T("msg.returned_town", city.Name.Get(e.I18n.Lang())))
}

// TravelTo moves the player along a trade route to a connected city, triggering road events.
func (e *Engine) TravelTo(targetQuery string) {
	q := strings.ToLower(strings.TrimSpace(targetQuery))
	city := e.CurrentCity()
	var destID string
	var turns int

	for _, r := range city.Routes {
		dest := e.Cat.CityByID[r.To]
		if strings.ToLower(dest.ID) == q ||
			strings.ToLower(dest.Name.EN) == q ||
			strings.ToLower(dest.Name.KO) == q ||
			strings.Contains(strings.ToLower(dest.ID), q) ||
			strings.Contains(strings.ToLower(dest.Name.KO), q) {
			destID = dest.ID
			turns = r.Turns
			break
		}
	}
	if destID == "" {
		e.Log(e.I18n.T("msg.unknown_cmd", targetQuery))
		return
	}

	stmCost := turns * 10
	if e.Player.Stamina < stmCost {
		e.Log(e.I18n.T("msg.not_enough_stm", stmCost))
		return
	}
	e.Player.Stamina -= stmCost
	e.CityID = destID
	e.Zone = ZoneTown
	e.Screen = ScreenExplore
	e.LoadCurrentMap()
	e.AdvanceTime(turns)

	destCity := e.CurrentCity()
	e.Log(e.I18n.T("msg.traveled", destCity.Name.Get(e.I18n.Lang()), turns))

	// Random road encounter (35% chance)
	roll := e.RNG.Float64()
	switch {
	case roll < 0.16:
		e.Log(e.I18n.T("msg.travel_ambush"))
		e.StartCombat("bandit", 0, 0, false)
	case roll < 0.27:
		// Wandering peddler offers discounted trade good
		dealID := "spices"
		if len(destCity.Specialties) > 0 {
			dealID = destCity.Specialties[0]
		}
		it := e.Cat.ItemByID[dealID]
		dealPrice := max(5, it.BasePrice/2)
		if e.Player.Gold >= dealPrice && e.AddItem(dealID, 1) {
			e.Player.Gold -= dealPrice
			e.Log(e.I18n.T("msg.travel_merchant", it.Name.Get(e.I18n.Lang()), dealPrice))
		}
	case roll < 0.35:
		e.Player.Stamina = clamp(e.Player.Stamina-10, 0, e.Player.MaxStamina)
		e.Log(e.I18n.T("msg.travel_storm"))
	}
}
