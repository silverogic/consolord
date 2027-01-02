package game

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/i18n"
)

type SaveSnapshot struct {
	Lang        i18n.Lang                 `json:"lang"`
	Player      Player                    `json:"player"`
	Day         int                       `json:"day"`
	DayMinutes  int                       `json:"day_minutes,omitempty"`
	Time        TimeOfDay                 `json:"time"`
	CityID      string                    `json:"city_id"`
	Zone        ZoneType                  `json:"zone"`
	DailyPrices map[string]map[string]int `json:"daily_prices"`
	Boom        MarketBoom                `json:"boom"`
	Quests      map[string]*QuestProgress `json:"quests"`
}

func DefaultSavePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "consolord_save.json"
	}
	return filepath.Join(home, ".consolord_save.json")
}

func (e *Engine) SaveToFile(path string) error {
	snap := SaveSnapshot{
		Lang:        e.I18n.Lang(),
		Player:      e.Player,
		Day:         e.Day,
		DayMinutes:  e.DayMinutes,
		Time:        e.Time,
		CityID:      e.CityID,
		Zone:        e.Zone,
		DailyPrices: e.DailyPrices,
		Boom:        e.Boom,
		Quests:      e.Quests,
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func (e *Engine) LoadFromFile(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var snap SaveSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return err
	}
	if snap.Lang == i18n.LangKO || snap.Lang == i18n.LangEN {
		e.I18n.SetLang(snap.Lang)
	}
	e.Player = snap.Player
	if e.Player.Inventory == nil {
		e.Player.Inventory = make(map[string]int)
	}
	// Older saves predate per-class headgear: restore the class default head item
	// so signature helmets/hoods keep rendering after load.
	if e.Player.HeadID == "" {
		e.Player.HeadID = e.CurrentClass().StartHead
	}
	e.Day = snap.Day
	e.Time = snap.Time
	if snap.DayMinutes > 0 && snap.DayMinutes < 24*60 {
		e.DayMinutes = snap.DayMinutes
		e.Time = timeOfDayFromMinutes(e.DayMinutes)
	} else {
		// Legacy saves lacked day_minutes: pick a representative minute inside
		// the saved TimeOfDay bucket so NPC schedules stay coherent after load.
		switch snap.Time {
		case TimeMorning:
			e.DayMinutes = 7 * 60
		case TimeNoon:
			e.DayMinutes = 12 * 60
		case TimeEvening:
			e.DayMinutes = 18 * 60
		default:
			e.DayMinutes = 22 * 60
		}
		e.Time = snap.Time
	}
	e.CityID = migrateLegacyCityID(snap.CityID)
	e.Zone = snap.Zone
	e.Screen = ScreenExplore
	e.Combat = nil
	if snap.DailyPrices != nil {
		migrated := make(map[string]map[string]int, len(snap.DailyPrices))
		for cid, pm := range snap.DailyPrices {
			migrated[migrateLegacyCityID(cid)] = pm
		}
		e.DailyPrices = migrated
	} else {
		e.RefreshMarket()
	}
	e.Boom = snap.Boom
	e.Boom.CityID = migrateLegacyCityID(e.Boom.CityID)
	if snap.Quests != nil {
		e.Quests = snap.Quests
	} else {
		e.Quests = make(map[string]*QuestProgress)
	}
	e.LoadCurrentMap()
	return nil
}

func migrateLegacyCityID(id string) string {
	switch id {
	case "oakhaven":
		return "alderbury"
	case "ironcrag":
		return "eisenberg"
	case "saltport":
		return "bruges"
	case "crownhold":
		return "winchester"
	default:
		return id
	}
}
