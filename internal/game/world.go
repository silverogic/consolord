package game

import "strings"

func timeOfDayFromMinutes(mins int) TimeOfDay {
	h := (mins / 60) % 24
	switch {
	case h >= 5 && h < 9:
		return TimeMorning
	case h >= 9 && h < 17:
		return TimeNoon
	case h >= 17 && h < 21:
		return TimeEvening
	default:
		return TimeNight
	}
}

// AdvanceMinutes smoothly advances the 24-hour in-game clock and updates TimeOfDay automatically.
func (e *Engine) AdvanceMinutes(mins int) {
	if mins <= 0 {
		return
	}
	e.DayMinutes += mins
	for e.DayMinutes >= 24*60 {
		e.DayMinutes -= 24 * 60
		e.Day++
		e.Player.DrankAle = false
		e.RefreshMarket()
	}
	e.Time = timeOfDayFromMinutes(e.DayMinutes)
}

// AdvanceTime advances the clock by n travel turns (3 in-game hours per turn).
func (e *Engine) AdvanceTime(periods int) {
	for i := 0; i < periods; i++ {
		e.AdvanceMinutes(180)
		e.Player.Hunger = clamp(e.Player.Hunger-6, 0, e.Player.MaxHunger)
		if e.Player.Hunger == 0 {
			e.Player.HP = clamp(e.Player.HP-6, 1, e.Player.MaxHP)
			e.Log(e.I18n.T("msg.starving"))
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

func (e *Engine) EnterChapel() {
	e.Zone = ZoneChapel
	e.Screen = ScreenExplore
	e.LoadCurrentMap()
	e.Log(e.I18n.Pick("성당 안으로 들어왔습니다. 스테인드글라스 사이로 평온한 빛이 비칩니다.", "Entered the Cathedral. Warm stained-glass light fills the nave."))
}

func (e *Engine) ChapelPray() {
	hpGain := max(10, e.Player.MaxHP/5)
	stmGain := max(15, e.Player.MaxStamina/4)
	e.Player.HP = clamp(e.Player.HP+hpGain, 0, e.Player.MaxHP)
	e.Player.Stamina = clamp(e.Player.Stamina+stmGain, 0, e.Player.MaxStamina)
	e.AdvanceMinutes(15)
	e.Log(e.I18n.Pick("조용히 기도하며 마음이 평온해졌습니다. (체력·기력 회복)", "You offer a quiet prayer and feel renewed. (HP & STM restored)"))
}

func (e *Engine) ChapelHeal() bool {
	if e.Player.Gold < ChapelHealCost {
		e.Log(e.I18n.T("msg.not_enough_gold", ChapelHealCost))
		return false
	}
	e.Player.Gold -= ChapelHealCost
	e.Player.HP = e.Player.MaxHP
	e.Player.Stamina = e.Player.MaxStamina
	e.Log(e.I18n.Pick("성당에 15G를 봉헌하고 사제의 축복으로 체력과 기력을 완전히 회복했습니다!", "Donated 15G at the altar. The priest's blessing fully restores HP and Stamina!"))
	return true
}

func (e *Engine) EnterWilds() {
	if e.Zone == ZoneTown && e.Map != nil {
		e.LastTownX = e.Map.PlayerX
		e.LastTownY = e.Map.PlayerY
		e.HasLastTownPos = true
	}
	e.Zone = ZoneWilds
	e.Screen = ScreenExplore
	e.LoadCurrentMap()
	city := e.CurrentCity()
	e.Log(e.I18n.T("msg.entered_wilds", city.WildsName.Get(e.I18n.Lang())))
}

func (e *Engine) ReturnToTown() {
	prevZone := e.Zone
	e.Zone = ZoneTown
	e.Screen = ScreenExplore
	e.LoadCurrentMap()
	if e.Map != nil {
		switch prevZone {
		case ZoneTavern, ZoneChapel:
			// Place player naturally right in front of the building door they exited
			doorSym := 'T'
			if prevZone == ZoneChapel {
				doorSym = 'A'
			}
			for y := 0; y < e.Map.Height-1; y++ {
				for x := 0; x < len(e.Map.Tiles[y]); x++ {
					if e.Map.Tiles[y][x] == doorSym {
						e.Map.PlayerX = x
						e.Map.PlayerY = y + 1
						goto doneDoor
					}
				}
			}
		case ZoneWilds:
			// Restore seamlessly at the exact town gate / exit position rather than town center
			if e.HasLastTownPos &&
				e.LastTownY >= 0 && e.LastTownY < e.Map.Height &&
				e.LastTownX >= 0 && e.LastTownX < len(e.Map.Tiles[e.LastTownY]) &&
				e.Map.Tiles[e.LastTownY][e.LastTownX] != '>' &&
				!isSolidTile(e.Map.Tiles[e.LastTownY][e.LastTownX]) &&
				!e.isBlockedByBuildingWall(e.LastTownX, e.LastTownY) {
				e.Map.PlayerX = e.LastTownX
				e.Map.PlayerY = e.LastTownY
				goto doneDoor
			}
			// Fallback: find the town's '>' wilds gate and place player on the walkable tile directly beside it
			for y := 0; y < e.Map.Height; y++ {
				for x := 0; x < len(e.Map.Tiles[y]); x++ {
					if e.Map.Tiles[y][x] == '>' {
						for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}} {
							nx, ny := x+d[0], y+d[1]
							if ny >= 0 && ny < e.Map.Height && nx >= 0 && nx < len(e.Map.Tiles[ny]) &&
								!isSolidTile(e.Map.Tiles[ny][nx]) && !e.isBlockedByBuildingWall(nx, ny) {
								e.Map.PlayerX = nx
								e.Map.PlayerY = ny
								goto doneDoor
							}
						}
					}
				}
			}
		}
	}
doneDoor:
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
