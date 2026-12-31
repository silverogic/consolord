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
	e.Day = snap.Day
	e.Time = snap.Time
	e.CityID = snap.CityID
	e.Zone = snap.Zone
	e.Screen = ScreenExplore
	e.Combat = nil
	if snap.DailyPrices != nil {
		e.DailyPrices = snap.DailyPrices
	} else {
		e.RefreshMarket()
	}
	e.Boom = snap.Boom
	if snap.Quests != nil {
		e.Quests = snap.Quests
	} else {
		e.Quests = make(map[string]*QuestProgress)
	}
	e.LoadCurrentMap()
	return nil
}
