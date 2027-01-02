package game

import (
	"github.com/silverogic/consolord/internal/data"
)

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
	e.Log(e.I18n.Pick("성당에 15G를 봉헌하고 주교의 축복으로 체력과 기력을 완전히 회복했습니다!", "Donated 15G at the pulpit. The bishop's blessing fully restores HP and Stamina!"))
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
	e.RegionBanner = city.Name.Get(e.I18n.Lang()) + " · " + e.I18n.T("loc.town")
	e.Log(e.I18n.T("msg.returned_town", city.Name.Get(e.I18n.Lang())))
}

// ActiveExits returns all walkable border road gates defined for the current city & zone.
func (e *Engine) ActiveExits() []data.ExitDef {
	city := e.CurrentCity()
	switch e.Zone {
	case ZoneTown:
		return city.TownExits
	case ZoneWilds:
		return city.WildsExits
	default:
		return nil
	}
}

// ExitForTile returns the ExitDef matching a stepped-on gate rune ('>', '<', '1', '2').
func (e *Engine) ExitForTile(ch rune) (data.ExitDef, bool) {
	s := string(ch)
	for _, ex := range e.ActiveExits() {
		if ex.Tile == s {
			return ex, true
		}
	}
	return data.ExitDef{}, false
}

// NearbyExit returns an adjacent ExitDef within 2 tiles of the player for signpost UI prompts.
func (e *Engine) NearbyExit() (data.ExitDef, bool) {
	if e.Map == nil {
		return data.ExitDef{}, false
	}
	exits := e.ActiveExits()
	if len(exits) == 0 {
		return data.ExitDef{}, false
	}
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			nx, ny := e.Map.PlayerX+dx, e.Map.PlayerY+dy
			if ny < 0 || ny >= e.Map.Height || nx < 0 || nx >= len(e.Map.Tiles[ny]) {
				continue
			}
			if ex, ok := e.ExitForTile(e.Map.Tiles[ny][nx]); ok {
				return ex, true
			}
		}
	}
	return data.ExitDef{}, false
}

// StepThroughExit transitions seamlessly along an interconnected road/wilds gate into the target
// city & zone, spawning the player right beside the corresponding entrance gate (never center '@').
func (e *Engine) StepThroughExit(ex data.ExitDef) {
	prevCity := e.CityID
	if ex.ToCity != "" {
		e.CityID = ex.ToCity
	}
	if ex.ToZone == string(ZoneWilds) {
		e.Zone = ZoneWilds
	} else {
		e.Zone = ZoneTown
	}
	e.Screen = ScreenExplore
	if e.CityID != prevCity {
		e.AdvanceMinutes(25)
		e.RefreshMarket()
	}
	e.LoadCurrentMap()

	// Spawn directly adjacent to the corresponding arrival gate tile on the destination map
	if e.Map != nil && len(ex.SpawnTile) > 0 {
		want := rune(ex.SpawnTile[0])
		for y := 0; y < e.Map.Height; y++ {
			for x := 0; x < len(e.Map.Tiles[y]); x++ {
				if e.Map.Tiles[y][x] == want {
					for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, 1}, {0, -1}} {
						nx, ny := x+d[0], y+d[1]
						if ny >= 0 && ny < e.Map.Height && nx >= 0 && nx < len(e.Map.Tiles[ny]) &&
							!isSolidTile(e.Map.Tiles[ny][nx]) && !e.isBlockedByBuildingWall(nx, ny) {
							e.Map.PlayerX = nx
							e.Map.PlayerY = ny
							goto placed
						}
					}
				}
			}
		}
	}
placed:
	city := e.CurrentCity()
	lang := e.I18n.Lang()
	if e.Zone == ZoneWilds {
		e.RegionBanner = city.WildsName.Get(lang) + " · " + city.Name.Get(lang)
		e.Log(e.I18n.T("msg.entered_wilds", city.WildsName.Get(lang)))
	} else {
		e.RegionBanner = city.Name.Get(lang) + " · " + city.Desc.Get(lang)
		e.Log(e.I18n.T("msg.returned_town", city.Name.Get(lang)))
	}
}
