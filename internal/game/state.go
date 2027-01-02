package game

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/i18n"
)

type ScreenMode string

const (
	ScreenExplore   ScreenMode = "explore"
	ScreenTavern    ScreenMode = "tavern"
	ScreenChapel    ScreenMode = "chapel"
	ScreenMarket    ScreenMode = "market"
	ScreenBoard     ScreenMode = "board"
	ScreenCombat    ScreenMode = "combat"
	ScreenDialogue  ScreenMode = "dialogue"
	ScreenInventory ScreenMode = "inventory"
)

type ZoneType string

const (
	ZoneTown   ZoneType = "town"
	ZoneWilds  ZoneType = "wilds"
	ZoneTavern ZoneType = "tavern"
	ZoneChapel ZoneType = "chapel"
)

const ChapelHealCost = 15

type TimeOfDay int

const (
	TimeMorning TimeOfDay = iota
	TimeNoon
	TimeEvening
	TimeNight
)

func (t TimeOfDay) Key() string {
	switch t {
	case TimeMorning:
		return "time.morning"
	case TimeNoon:
		return "time.noon"
	case TimeEvening:
		return "time.evening"
	default:
		return "time.night"
	}
}

type Player struct {
	Name        string          `json:"name"`
	ClassID     string          `json:"class_id"`
	Level       int             `json:"level"`
	EXP         int             `json:"exp"`
	NextEXP     int             `json:"next_exp"`
	HP          int             `json:"hp"`
	MaxHP       int             `json:"max_hp"`
	Hunger      int             `json:"hunger"`
	MaxHunger   int             `json:"max_hunger"`
	Stamina     int             `json:"stamina"`
	MaxStamina  int             `json:"max_stamina"`
	Gold        int             `json:"gold"`
	Stats       data.Stats      `json:"stats"`
	WeaponID    string          `json:"weapon_id"`
	ArmorID     string          `json:"armor_id"`
	HeadID      string          `json:"head_id"`
	BackID      string          `json:"back_id"`
	BootsID     string          `json:"boots_id"`
	AccessoryID string          `json:"accessory_id"`
	BagID       string          `json:"bag_id"`
	Inventory   map[string]int  `json:"inventory"`
	Avatar      data.AvatarSpec `json:"avatar"`
	TempATK     int             `json:"temp_atk"`
	DrankAle    bool            `json:"drank_ale"`
}

type QuestProgress struct {
	Accepted  bool `json:"accepted"`
	Completed bool `json:"completed"`
	Kills     int  `json:"kills"`
}

type MarketBoom struct {
	CityID string `json:"city_id"`
	ItemID string `json:"item_id"`
}

type CombatState struct {
	MonsterID   string
	MonsterX    int
	MonsterY    int
	FromMap     bool
	EnemyHP     int
	EnemyMaxHP  int
	Defending   bool
	TempDefBuff int
}

type TileMap struct {
	Width     int
	Height    int
	Tiles     [][]rune
	BaseTiles [][]rune
	PlayerX   int
	PlayerY   int
}

// BaseAt returns the underlying static terrain tile at (x, y) (e.g. ',' grass or '.' road).
func (tm *TileMap) BaseAt(x, y int) rune {
	if tm == nil || y < 0 || y >= len(tm.BaseTiles) || x < 0 || x >= len(tm.BaseTiles[y]) {
		return '.'
	}
	return tm.BaseTiles[y][x]
}

type Engine struct {
	Cat         *data.Catalog
	I18n        *i18n.Bundle
	RNG         *rand.Rand
	Player      Player
	Day         int
	DayMinutes  int // 0..1439 (HH:MM in-game clock)
	Time        TimeOfDay
	CityID      string
	Zone        ZoneType
	Screen      ScreenMode
	Map         *TileMap
	DailyPrices map[string]map[string]int // cityID -> itemID -> price
	Boom        MarketBoom
	Quests      map[string]*QuestProgress
	Combat      *CombatState
	ActiveNPCID string
	DialogueIdx int
	// P2-2 multi-NPC runtime state (derived from roster/schedules, never saved).
	NPCStates       map[string]NPCState
	npcSignatureKey string
	Logs            []string
	StepCounter     int
	LastTownX       int
	LastTownY       int
	HasLastTownPos  bool
	RegionBanner    string
	QuitSignal      bool
	TitleSignal     bool

	seats         []Seat
	seatByID      map[string]int
	seatOccupant  map[string]string
	sittingSeatID string
}

// CurrentNPC returns the active dialogue NPC definition, if any.
func (e *Engine) CurrentNPC() (data.NPCDef, bool) {
	if e.ActiveNPCID == "" {
		return data.NPCDef{}, false
	}
	n, ok := e.Cat.NPCByID[e.ActiveNPCID]
	return n, ok
}

// StartDialogue opens the RPG dialogue screen with the current city's legacy
// single-N town NPC (backward-compatible wrapper). Multiple roster NPCs use
// Interact()/NearbyNPC or StartDialogueWithNPC(id).
func (e *Engine) StartDialogue() bool {
	npc, ok := e.Cat.NPCByCity[e.CityID]
	if !ok || len(npc.Dialogues) == 0 {
		return false
	}
	return e.StartDialogueWithNPC(npc.ID)
}

// AdvanceDialogue moves to the next dialogue line or closes the dialogue box when finished.
func (e *Engine) AdvanceDialogue() {
	_, ok := e.CurrentNPC()
	if !ok {
		e.Screen = ScreenExplore
		return
	}
	e.DialogueIdx++
	if e.DialogueIdx >= len(e.CurrentDialogues()) {
		e.ActiveNPCID = ""
		e.DialogueIdx = 0
		e.Screen = ScreenExplore
	}
}

// ClockString returns the formatted 24-hour in-game clock ("HH:MM").
func (e *Engine) ClockString() string {
	m := e.DayMinutes
	if m < 0 {
		m = 0
	}
	return fmt.Sprintf("%02d:%02d", (m/60)%24, m%60)
}

func NewEngine(cat *data.Catalog, bundle *i18n.Bundle, name, classID string, seed int64) (*Engine, error) {
	cls, ok := cat.ClassByID[classID]
	if !ok {
		return nil, fmt.Errorf("unknown class: %s", classID)
	}
	if strings.TrimSpace(name) == "" {
		name = "William"
	}
	if seed == 0 {
		seed = time.Now().UnixNano()
	}

	e := &Engine{
		Cat:        cat,
		I18n:       bundle,
		RNG:        rand.New(rand.NewSource(seed)),
		Day:        1,
		DayMinutes: 9 * 60, // 09:00 bright morning/daylight start
		Time:       TimeNoon,
		CityID:     "alderbury",
		Zone:       ZoneTown,
		Screen:     ScreenExplore,
		Player: Player{
			Name:       name,
			ClassID:    cls.ID,
			Level:      1,
			EXP:        0,
			NextEXP:    50,
			HP:         cls.BaseHP,
			MaxHP:      cls.BaseHP,
			Hunger:     100,
			MaxHunger:  100,
			Stamina:    cls.BaseStamina,
			MaxStamina: cls.BaseStamina,
			Gold:       cls.StartingGold,
			Stats:      cls.Stats,
			WeaponID:   cls.StartWeapon,
			ArmorID:    cls.StartArmor,
			HeadID:     cls.StartHead,
			Inventory: map[string]int{
				"rye_bread":          2,
				"healing_potion":     1,
				"straw_hat_gear":     1,
				"leather_boots_gear": 1,
				"traveler_pack":      1,
			},
		},
		DailyPrices: make(map[string]map[string]int),
		Quests:      make(map[string]*QuestProgress),
	}

	e.RefreshMarket()
	e.LoadCurrentMap()
	e.Log(e.I18n.T("msg.welcome", e.Player.Name, cls.Name.Get(e.I18n.Lang())))
	return e, nil
}

func (e *Engine) CurrentClass() data.ClassDef {
	return e.Cat.ClassByID[e.Player.ClassID]
}

func (e *Engine) CurrentCity() data.CityDef {
	return e.Cat.CityByID[e.CityID]
}

func (e *Engine) Log(msg string) {
	if msg == "" {
		return
	}
	e.Logs = append(e.Logs, msg)
	if len(e.Logs) > 30 {
		e.Logs = e.Logs[len(e.Logs)-30:]
	}
}

func (e *Engine) equippedItemIDs() []string {
	ids := []string{e.Player.WeaponID, e.Player.ArmorID, e.Player.HeadID, e.Player.BackID, e.Player.BootsID, e.Player.AccessoryID}
	if e.Player.BagID != "" && e.Player.BagID != e.Player.BackID {
		ids = append(ids, e.Player.BagID)
	}
	return ids
}

func (e *Engine) MaxCarry() int {
	cap := e.CurrentClass().BaseCarry
	for _, id := range e.equippedItemIDs() {
		if id != "" {
			if it, ok := e.Cat.ItemByID[id]; ok {
				cap += it.Carry
			}
		}
	}
	return cap
}

func (e *Engine) UsedCarry() int {
	used := 0
	for id, qty := range e.Player.Inventory {
		if qty <= 0 {
			continue
		}
		if it, ok := e.Cat.ItemByID[id]; ok {
			used += it.Weight * qty
		}
	}
	return used
}

func (e *Engine) PlayerATK() int {
	base := e.Player.Stats.STR
	if e.Player.ClassID == "mage" {
		base = e.Player.Stats.INT
	} else if e.Player.ClassID == "archer" {
		base = (e.Player.Stats.AGI + e.Player.Stats.STR) / 2
	}
	for _, id := range e.equippedItemIDs() {
		if id != "" {
			if it, ok := e.Cat.ItemByID[id]; ok {
				atk := it.ATK
				if id == e.Player.WeaponID {
					atk = int(math.Round(float64(atk) * e.WeaponFitMultiplier(id)))
				}
				base += atk
			}
		}
	}
	base += e.Player.TempATK
	if e.Player.Hunger <= 0 {
		base = max(1, base-3)
	}
	return base
}

func (e *Engine) PlayerDEF() int {
	def := e.Player.Stats.VIT / 2
	for _, id := range e.equippedItemIDs() {
		if id != "" {
			if it, ok := e.Cat.ItemByID[id]; ok {
				if id == e.Player.ArmorID && it.Type == data.ItemArmor {
					def += int(math.Round(float64(it.DEF) * e.ArmorFitMultiplier(id)))
				} else {
					def += it.DEF
				}
			}
		}
	}
	if e.Combat != nil {
		def += e.Combat.TempDefBuff
	}
	return def
}

func (e *Engine) AddItem(itemID string, qty int) bool {
	it, ok := e.Cat.ItemByID[itemID]
	if !ok || qty <= 0 {
		return false
	}
	if e.UsedCarry()+it.Weight*qty > e.MaxCarry() {
		return false
	}
	e.Player.Inventory[itemID] += qty
	return true
}

func (e *Engine) RemoveItem(itemID string, qty int) bool {
	if qty <= 0 || e.Player.Inventory[itemID] < qty {
		return false
	}
	e.Player.Inventory[itemID] -= qty
	if e.Player.Inventory[itemID] <= 0 {
		delete(e.Player.Inventory, itemID)
	}
	return true
}

func (e *Engine) FindItemByQuery(query string) (data.ItemDef, bool) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return data.ItemDef{}, false
	}
	if it, ok := e.Cat.ItemByID[q]; ok {
		return it, true
	}
	for _, it := range e.Cat.Items {
		if strings.ToLower(it.Name.KO) == q || strings.ToLower(it.Name.EN) == q {
			return it, true
		}
		for _, al := range it.Aliases {
			if strings.ToLower(al) == q {
				return it, true
			}
		}
	}
	for _, it := range e.Cat.Items {
		if strings.Contains(strings.ToLower(it.ID), q) ||
			strings.Contains(strings.ToLower(it.Name.KO), q) ||
			strings.Contains(strings.ToLower(it.Name.EN), q) {
			return it, true
		}
	}
	return data.ItemDef{}, false
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
