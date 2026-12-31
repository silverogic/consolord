package game

import "github.com/silverogic/consolord/internal/data"

// LoadCurrentMap parses the active city's town or wilds ASCII map into Engine.Map.
func (e *Engine) LoadCurrentMap() {
	city := e.CurrentCity()
	rows := city.TownMap
	if e.Zone == ZoneWilds {
		rows = city.WildsMap
	}
	h := len(rows)
	w := 0
	if h > 0 {
		w = len([]rune(rows[0]))
	}
	tiles := make([][]rune, h)
	px, py := 2, 2
	for y, line := range rows {
		r := []rune(line)
		tiles[y] = make([]rune, len(r))
		for x, ch := range r {
			if ch == '@' {
				px, py = x, y
				tiles[y][x] = '.'
			} else {
				tiles[y][x] = ch
			}
		}
	}
	e.Map = &TileMap{
		Width:   w,
		Height:  h,
		Tiles:   tiles,
		PlayerX: px,
		PlayerY: py,
	}
}

func isSolidTile(ch rune) bool {
	switch ch {
	case '#', '~', '^', '+', '-', '|', 'W', 'L', 'H', 'O':
		return true
	default:
		return false
	}
}

func (e *Engine) monsterBySymbol(ch rune) (data.MonsterDef, bool) {
	sym := string(ch)
	for _, m := range e.Cat.Monsters {
		if m.Symbol == sym {
			return m, true
		}
	}
	return data.MonsterDef{}, false
}

// Move moves the player 1 tile on the 2D map and handles collisions/pickups/encounters.
func (e *Engine) Move(dx, dy int) {
	if e.Screen != ScreenExplore || e.Map == nil {
		return
	}
	nx := e.Map.PlayerX + dx
	ny := e.Map.PlayerY + dy
	if ny < 0 || ny >= e.Map.Height || nx < 0 || nx >= len(e.Map.Tiles[ny]) {
		return
	}
	target := e.Map.Tiles[ny][nx]
	if isSolidTile(target) {
		return
	}

	// Stepping into facilities in town opens them directly for smooth UX
	if e.Zone == ZoneTown {
		switch target {
		case 'T':
			e.Screen = ScreenTavern
			return
		case 'M':
			e.Screen = ScreenMarket
			return
		case 'B':
			e.Screen = ScreenBoard
			return
		case '>':
			e.EnterWilds()
			return
		}
	}

	// Wilds interactions
	if e.Zone == ZoneWilds {
		if target == '<' {
			e.ReturnToTown()
			return
		}
		if mon, ok := e.monsterBySymbol(target); ok {
			e.StartCombat(mon.ID, nx, ny, true)
			return
		}
		if target == '*' {
			e.Map.Tiles[ny][nx] = '.'
			e.Map.PlayerX, e.Map.PlayerY = nx, ny
			e.handleForage()
			return
		}
		if target == '$' {
			e.Map.Tiles[ny][nx] = '.'
			e.Map.PlayerX, e.Map.PlayerY = nx, ny
			gold := 18 + e.RNG.Intn(28)
			e.Player.Gold += gold
			e.Log(e.I18n.T("msg.chest", gold))
			return
		}
	}

	e.Map.PlayerX, e.Map.PlayerY = nx, ny
	e.StepCounter++

	// Gradual survival tick every 8 steps in wilds or 14 steps in town
	interval := 14
	if e.Zone == ZoneWilds {
		interval = 8
	}
	if e.StepCounter%interval == 0 {
		e.applyStepHunger()
	}
}

func (e *Engine) applyStepHunger() {
	e.Player.Hunger = clamp(e.Player.Hunger-3, 0, e.Player.MaxHunger)
	if e.Player.Hunger == 0 {
		e.Player.HP = clamp(e.Player.HP-4, 1, e.Player.MaxHP)
		e.Log(e.I18n.T("msg.starving"))
	}
}

func (e *Engine) handleForage() {
	city := e.CurrentCity()
	if len(city.ForageItems) == 0 {
		return
	}
	itemID := city.ForageItems[e.RNG.Intn(len(city.ForageItems))]
	it := e.Cat.ItemByID[itemID]
	if e.AddItem(itemID, 1) {
		e.Log(e.I18n.T("msg.forage", it.Name.Get(e.I18n.Lang())))
	} else {
		e.Log(e.I18n.T("msg.bag_full", e.UsedCarry(), e.MaxCarry()))
	}
}

// NearbyFacility inspects a 2-tile radius around the player for contextual hints and [E] interaction.
func (e *Engine) NearbyFacility() rune {
	if e.Map == nil {
		return 0
	}
	px, py := e.Map.PlayerX, e.Map.PlayerY
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := px+dx, py+dy
			if ny < 0 || ny >= e.Map.Height || nx < 0 || nx >= len(e.Map.Tiles[ny]) {
				continue
			}
			ch := e.Map.Tiles[ny][nx]
			if e.Zone == ZoneTown {
				switch ch {
				case 'T', 'M', 'B', '>':
					return ch
				}
			} else if ch == '<' {
				return ch
			}
		}
	}
	return 0
}

// Interact triggers the nearby facility when the player presses [E] or [Enter].
func (e *Engine) Interact() {
	if e.Screen != ScreenExplore {
		return
	}
	switch e.NearbyFacility() {
	case 'T':
		e.Screen = ScreenTavern
	case 'M':
		e.Screen = ScreenMarket
	case 'B':
		e.Screen = ScreenBoard
	case '>':
		e.EnterWilds()
	case '<':
		e.ReturnToTown()
	}
}
