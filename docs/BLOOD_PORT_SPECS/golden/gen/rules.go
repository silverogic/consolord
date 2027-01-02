// rules_cases_extended.json generator: multi-turn combat vs fixed monsters
// (per-class skills, stamina, RNG-pinned damage/logs), loot/XP/level-up,
// shop buy/sell prices and trade bonus, quest progression, and a save JSON
// round-trip. All expectations are captured from the real Engine.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/i18n"
)

// ---------------------------------------------------------------------------
// Case envelope
// ---------------------------------------------------------------------------

type rulesCaseJSON struct {
	CaseID       string          `json:"case_id"`
	Kind         string          `json:"kind"` // combat | combat_grind | economy_prices | economy_tx | quest | save
	ClassID      string          `json:"class_id"`
	Seed         int64           `json:"seed"`
	MonsterID    string          `json:"monster_id,omitempty"`
	WeaponID     string          `json:"weapon_id,omitempty"`
	ArmorID      string          `json:"armor_id,omitempty"`
	SetupStamina *int            `json:"setup_stamina,omitempty"`
	Actions      []string        `json:"actions,omitempty"`
	MaxActions   int             `json:"max_actions,omitempty"`
	CityID       string          `json:"city_id,omitempty"`
	Cities       []string        `json:"cities,omitempty"`
	Items        []string        `json:"items,omitempty"`
	Ops          []econOpJSON    `json:"ops,omitempty"`
	Give         map[string]int  `json:"give,omitempty"`
	QuestID      string          `json:"quest_id,omitempty"`
	QuestOps     []string        `json:"quest_ops,omitempty"`
	SaveOps      []saveOpJSON    `json:"save_ops,omitempty"`
	Save         json.RawMessage `json:"save,omitempty"`
	Expected     json.RawMessage `json:"expected"`
}

type econOpJSON struct {
	Op   string `json:"op"` // buy | sell | eat
	Item string `json:"item"`
	Qty  int    `json:"qty"`
}

type saveOpJSON struct {
	Op      string `json:"op"` // buy | sell | eat | quest_accept | advance_minutes
	Item    string `json:"item,omitempty"`
	Qty     int    `json:"qty,omitempty"`
	Mins    int    `json:"mins,omitempty"`
	QuestID string `json:"quest_id,omitempty"`
}

type rulesFixture struct {
	Fixture string          `json:"fixture"`
	Version int             `json:"version"`
	Source  sourceInfo      `json:"source"`
	Notes   []string        `json:"notes"`
	Cases   []rulesCaseJSON `json:"cases"`
}

func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// ---------------------------------------------------------------------------
// Log capture: Engine.Log keeps the last 30 lines; newLogLines returns the
// lines appended by one action.
// ---------------------------------------------------------------------------

func snapshotLogs(e *game.Engine) []string {
	out := make([]string, len(e.Logs))
	copy(out, e.Logs)
	return out
}

func newLogLines(before []string, e *game.Engine) []string {
	b := before
	a := e.Logs
	// Find the largest t <= min(len(b), len(a)) such that a[:t] == b[len(b)-t:].
	// The new lines are then a[t:]. (Log only appends and truncates the front.)
	maxT := len(b)
	if len(a) < maxT {
		maxT = len(a)
	}
	for t := maxT; t >= 0; t-- {
		if t == 0 {
			return append([]string(nil), a...)
		}
		match := true
		for i := 0; i < t; i++ {
			if a[i] != b[len(b)-t+i] {
				match = false
				break
			}
		}
		if match {
			return append([]string(nil), a[t:]...)
		}
	}
	return append([]string(nil), a...)
}

// ---------------------------------------------------------------------------
// Combat cases
// ---------------------------------------------------------------------------

type combatTurnJSON struct {
	I             int      `json:"i"`
	Action        string   `json:"action"`
	Allowed       bool     `json:"allowed"`
	BlockReason   string   `json:"block_reason"`
	EnemyHPBefore int      `json:"enemy_hp_before"`
	EnemyHPAfter  int      `json:"enemy_hp_after"`
	DamageDealt   int      `json:"damage_dealt"`
	PlayerHP      int      `json:"player_hp"`
	Stamina       int      `json:"stamina"`
	StaminaBefore int      `json:"stamina_before"`
	Gold          int      `json:"gold"`
	Level         int      `json:"level"`
	EXP           int      `json:"exp"`
	NextEXP       int      `json:"next_exp"`
	Screen        string   `json:"screen"`
	CombatActive  bool     `json:"combat_active"`
	Victory       bool     `json:"victory"`
	Logs          []string `json:"logs"`
}

type skillDefJSON struct {
	ID          string  `json:"id"`
	StaminaCost int     `json:"stamina_cost"`
	Multiplier  float64 `json:"multiplier"`
	IgnoreDef   bool    `json:"ignore_def"`
	Guaranteed  bool    `json:"guaranteed"`
	DefBoost    int     `json:"def_boost"`
	Magic       bool    `json:"magic"`
}

func skillDefOf(cls data.ClassDef) skillDefJSON {
	s := cls.Skill
	return skillDefJSON{
		ID: s.ID, StaminaCost: s.StaminaCost, Multiplier: s.Multiplier,
		IgnoreDef: s.IgnoreDef, Guaranteed: s.Guaranteed, DefBoost: s.DefBoost,
		Magic: s.Magic,
	}
}

// combatBlock is the shared combat transcript used by combat, grind and
// quest-kill cases.
type combatBlock struct {
	Turns   []combatTurnJSON `json:"turns"`
	Victory bool             `json:"victory"`
	Fled    bool             `json:"fled"`
	Defeat  bool             `json:"defeat"`

	lastGoldBefore int
	lastEXPBefore  int
}

// doCombatAction performs one combat action on e (which must have e.Combat
// set) and returns the captured turn. lastEHP tracks the enemy HP across
// combat end (e.Combat becomes nil on victory/defeat/flee).
func doCombatAction(e *game.Engine, i int, action string, lastEHP *int, before []string) combatTurnJSON {
	t := combatTurnJSON{I: i, Action: action, EnemyHPBefore: *lastEHP, StaminaBefore: e.Player.Stamina}
	if e.Combat != nil {
		t.EnemyHPBefore = e.Combat.EnemyHP
		*lastEHP = e.Combat.EnemyHP
	}
	t.Allowed = true
	t.BlockReason = "none"
	switch action {
	case "attack":
		e.CombatAttack()
	case "skill":
		skill := e.CurrentClass().Skill
		switch {
		case skill.Magic && !e.EquippedWeaponMagicCapable():
			t.BlockReason = "magic_weapon_required"
			t.Allowed = e.CombatSkill()
		case e.Player.Stamina < skill.StaminaCost:
			t.BlockReason = "insufficient_stamina"
			t.Allowed = e.CombatSkill()
		default:
			t.Allowed = e.CombatSkill()
		}
	case "defend":
		e.CombatDefend()
	case "heal":
		e.CombatUseHealingItem()
	case "flee":
		e.CombatFlee()
	default:
		t.Allowed = false
		t.BlockReason = "unknown_action"
	}
	if e.Combat != nil {
		*lastEHP = e.Combat.EnemyHP
		t.EnemyHPAfter = e.Combat.EnemyHP
		t.CombatActive = true
	} else {
		t.EnemyHPAfter = *lastEHP
	}
	t.DamageDealt = t.EnemyHPBefore - t.EnemyHPAfter
	t.PlayerHP = e.Player.HP
	t.Stamina = e.Player.Stamina
	t.Gold = e.Player.Gold
	t.Level = e.Player.Level
	t.EXP = e.Player.EXP
	t.NextEXP = e.Player.NextEXP
	t.Screen = string(e.Screen)
	t.Logs = newLogLines(before, e)
	return t
}

// runCombatScript starts combat vs monsterID and replays actions cyclically
// until combat ends or maxActions is reached.
func runCombatScript(e *game.Engine, monsterID string, actions []string, maxActions int) combatBlock {
	var blk combatBlock
	e.StartCombat(monsterID, 0, 0, false)
	if e.Combat == nil {
		return blk
	}
	lastEHP := e.Combat.EnemyHP
	for i := 0; i < maxActions && e.Combat != nil; i++ {
		action := actions[i%len(actions)]
		before := snapshotLogs(e)
		goldBefore, expBefore := e.Player.Gold, e.Player.EXP
		t := doCombatAction(e, i, action, &lastEHP, before)
		blk.Turns = append(blk.Turns, t)
		if e.Combat == nil {
			// rewards before the combat-ending action, for victory classification
			blk.lastGoldBefore = goldBefore
			blk.lastEXPBefore = expBefore
		}
	}
	if e.Combat == nil {
		switch {
		case e.Screen == game.ScreenTavern:
			blk.Defeat = true
		case combatEndedInVictory(e, blk.Turns, blk.lastGoldBefore, blk.lastEXPBefore):
			blk.Victory = true
			if n := len(blk.Turns); n > 0 {
				last := &blk.Turns[n-1]
				if last.EnemyHPAfter != 0 {
					last.DamageDealt = last.EnemyHPBefore
					last.EnemyHPAfter = 0
				}
			}
		default:
			blk.Fled = true
		}
	}
	return blk
}

// combatEndedInVictory classifies a combat that ended on ScreenExplore:
// victory logs "Defeated ..." and grants EXP/gold; a successful flee logs
// "Escaped safely" and grants nothing (combat.go:181-226,143-160).
func combatEndedInVictory(e *game.Engine, turns []combatTurnJSON, goldBefore, expBefore int) bool {
	if len(turns) == 0 {
		return false
	}
	for _, l := range turns[len(turns)-1].Logs {
		if strings.Contains(l, "Defeated ") {
			return true
		}
		if strings.Contains(l, "Escaped safely") {
			return false
		}
	}
	// Fallback for non-English locales: rewards only happen on victory.
	return e.Player.EXP > expBefore || e.Player.Gold > goldBefore
}

func combatExpectedJSON(e *game.Engine, blk combatBlock, cls data.ClassDef, mon data.MonsterDef) map[string]any {
	inv := map[string]int{}
	for id, q := range e.Player.Inventory {
		if q > 0 {
			inv[id] = q
		}
	}
	return map[string]any{
		"monster": map[string]any{
			"id": mon.ID, "hp": mon.HP, "atk": mon.ATK, "def": mon.DEF,
			"exp": mon.EXP, "min_gold": mon.MinGold, "max_gold": mon.MaxGold,
		},
		"skill":   skillDefOf(cls),
		"turns":   blk.Turns,
		"victory": blk.Victory, "fled": blk.Fled, "defeat": blk.Defeat,
		"final": map[string]any{
			"screen":      string(e.Screen),
			"zone":        string(e.Zone),
			"player_hp":   e.Player.HP,
			"max_hp":      e.Player.MaxHP,
			"stamina":     e.Player.Stamina,
			"max_stamina": e.Player.MaxStamina,
			"gold":        e.Player.Gold,
			"level":       e.Player.Level,
			"exp":         e.Player.EXP,
			"next_exp":    e.Player.NextEXP,
			"hunger":      e.Player.Hunger,
			"day_minutes": e.DayMinutes,
			"inventory":   inv,
			"player_atk":  e.PlayerATK(),
			"player_def":  e.PlayerDEF(),
		},
	}
}

func newRulesEngine(cat *data.Catalog, bundle *i18n.Bundle, classID string, seed int64, stamina *int, weaponID, armorID string) (*game.Engine, error) {
	e, err := game.NewEngine(cat, bundle, "Fixture", classID, seed)
	if err != nil {
		return nil, err
	}
	if weaponID != "" {
		e.Player.WeaponID = weaponID
	}
	if armorID != "" {
		e.Player.ArmorID = armorID
	}
	if stamina != nil {
		e.Player.Stamina = *stamina
	}
	return e, nil
}

// ---------------------------------------------------------------------------
// Economy cases
// ---------------------------------------------------------------------------

type econPriceJSON struct {
	DailyPrice int    `json:"daily_price"`
	Buy        int    `json:"buy"`
	Sell       int    `json:"sell"`
	Tag        string `json:"tag"`
}

func runEconomyPrices(cat *data.Catalog, bundle *i18n.Bundle, classID string, seed int64, cities, items []string) (map[string]any, error) {
	e, err := game.NewEngine(cat, bundle, "Fixture", classID, seed)
	if err != nil {
		return nil, err
	}
	prices := map[string]any{}
	for _, city := range cities {
		e.CityID = city
		row := map[string]any{}
		for _, item := range items {
			it, ok := cat.ItemByID[item]
			if !ok {
				return nil, fmt.Errorf("unknown item %q", item)
			}
			row[item] = econPriceJSON{
				DailyPrice: e.DailyPrices[city][item],
				Buy:        e.BuyPrice(item),
				Sell:       e.SellPrice(item),
				Tag:        e.MarketTag(item),
			}
			_ = it
		}
		prices[city] = row
	}
	return map[string]any{"prices": prices}, nil
}

type econOpResultJSON struct {
	Op            string   `json:"op"`
	Item          string   `json:"item"`
	Qty           int      `json:"qty"`
	OK            bool     `json:"ok"`
	GoldBefore    int      `json:"gold_before"`
	GoldAfter     int      `json:"gold_after"`
	ItemQtyBefore int      `json:"item_qty_before"`
	ItemQtyAfter  int      `json:"item_qty_after"`
	TotalCost     int      `json:"total_cost"` // gold_before - gold_after (buy) or negative for sell/eat
	HPBefore      int      `json:"hp_before"`
	HPAfter       int      `json:"hp_after"`
	StaminaBefore int      `json:"stamina_before"`
	StaminaAfter  int      `json:"stamina_after"`
	HungerBefore  int      `json:"hunger_before"`
	HungerAfter   int      `json:"hunger_after"`
	DrankAle      bool     `json:"drank_ale"`
	Logs          []string `json:"logs"`
}

func runEconomyTx(cat *data.Catalog, bundle *i18n.Bundle, classID string, seed int64, cityID string, give map[string]int, ops []econOpJSON) (map[string]any, error) {
	e, err := game.NewEngine(cat, bundle, "Fixture", classID, seed)
	if err != nil {
		return nil, err
	}
	e.CityID = cityID
	// Apply give items in sorted order via the real AddItem API.
	giveIDs := make([]string, 0, len(give))
	for id := range give {
		giveIDs = append(giveIDs, id)
	}
	sort.Strings(giveIDs)
	for _, id := range giveIDs {
		if !e.AddItem(id, give[id]) {
			return nil, fmt.Errorf("give %s x%d failed (carry limit)", id, give[id])
		}
	}
	results := []econOpResultJSON{}
	for _, op := range ops {
		before := snapshotLogs(e)
		r := econOpResultJSON{
			Op: op.Op, Item: op.Item, Qty: op.Qty,
			GoldBefore: e.Player.Gold, HPBefore: e.Player.HP,
			StaminaBefore: e.Player.Stamina, HungerBefore: e.Player.Hunger,
			ItemQtyBefore: e.Player.Inventory[op.Item],
		}
		switch op.Op {
		case "buy":
			e.BuyItem(op.Item, op.Qty)
		case "sell":
			e.SellItem(op.Item, op.Qty)
		case "eat":
			e.EatItem(op.Item, false)
		default:
			return nil, fmt.Errorf("unknown econ op %q", op.Op)
		}
		r.GoldAfter = e.Player.Gold
		r.HPAfter = e.Player.HP
		r.StaminaAfter = e.Player.Stamina
		r.HungerAfter = e.Player.Hunger
		r.DrankAle = e.Player.DrankAle
		r.ItemQtyAfter = e.Player.Inventory[op.Item]
		r.TotalCost = r.GoldBefore - r.GoldAfter
		// ok = the op had its intended economic effect.
		switch op.Op {
		case "buy":
			r.OK = r.GoldAfter < r.GoldBefore || e.Player.BagID == op.Item
		case "sell":
			r.OK = r.GoldAfter > r.GoldBefore
		case "eat":
			r.OK = r.ItemQtyAfter < r.ItemQtyBefore
		}
		r.Logs = newLogLines(before, e)
		results = append(results, r)
	}
	inv := map[string]int{}
	for id, q := range e.Player.Inventory {
		if q > 0 {
			inv[id] = q
		}
	}
	return map[string]any{
		"ops": results,
		"final": map[string]any{
			"gold":        e.Player.Gold,
			"inventory":   inv,
			"hp":          e.Player.HP,
			"stamina":     e.Player.Stamina,
			"hunger":      e.Player.Hunger,
			"drank_ale":   e.Player.DrankAle,
			"day_minutes": e.DayMinutes,
		},
	}, nil
}

// ---------------------------------------------------------------------------
// Quest cases
// ---------------------------------------------------------------------------

type questStateJSON struct {
	Accepted  bool `json:"accepted"`
	Completed bool `json:"completed"`
	Kills     int  `json:"kills"`
}

type questEventJSON struct {
	Op      string         `json:"op"`
	Quest   questStateJSON `json:"quest"`
	Gold    int            `json:"gold"`
	Level   int            `json:"level"`
	EXP     int            `json:"exp"`
	NextEXP int            `json:"next_exp"`
	HP      int            `json:"hp"`
	Stamina int            `json:"stamina"`
	Combat  *combatBlock   `json:"combat,omitempty"`
	Logs    []string       `json:"logs"`
}

func questSnapshot(e *game.Engine, qid string) questStateJSON {
	qp := e.QuestState(qid)
	return questStateJSON{Accepted: qp.Accepted, Completed: qp.Completed, Kills: qp.Kills}
}

func runQuestCase(cat *data.Catalog, bundle *i18n.Bundle, classID string, seed int64, questID string, give map[string]int, ops []string) (map[string]any, error) {
	e, err := game.NewEngine(cat, bundle, "Fixture", classID, seed)
	if err != nil {
		return nil, err
	}
	q, ok := cat.QuestByID[questID]
	if !ok {
		return nil, fmt.Errorf("unknown quest %q", questID)
	}
	giveIDs := make([]string, 0, len(give))
	for id := range give {
		giveIDs = append(giveIDs, id)
	}
	sort.Strings(giveIDs)
	for _, id := range giveIDs {
		if !e.AddItem(id, give[id]) {
			return nil, fmt.Errorf("give %s x%d failed", id, give[id])
		}
	}
	events := []questEventJSON{}
	emit := func(op string, before []string, combat *combatBlock) {
		ev := questEventJSON{
			Op: op, Quest: questSnapshot(e, questID),
			Gold: e.Player.Gold, Level: e.Player.Level, EXP: e.Player.EXP,
			NextEXP: e.Player.NextEXP, HP: e.Player.HP, Stamina: e.Player.Stamina,
			Combat: combat, Logs: newLogLines(before, e),
		}
		events = append(events, ev)
	}
	for _, op := range ops {
		before := snapshotLogs(e)
		var combat *combatBlock
		switch {
		case op == "accept" || op == "turnin":
			e.InteractQuest(q)
		case len(op) > 5 && op[:5] == "give:":
			// give:<item>:<qty>
			rest := op[5:]
			idx := -1
			for i := len(rest) - 1; i >= 0; i-- {
				if rest[i] == ':' {
					idx = i
					break
				}
			}
			if idx <= 0 {
				return nil, fmt.Errorf("bad give op %q", op)
			}
			item := rest[:idx]
			qty, qerr := strconv.Atoi(rest[idx+1:])
			if qerr != nil {
				return nil, fmt.Errorf("bad give op %q", op)
			}
			e.AddItem(item, qty)
		case len(op) > 5 && op[:5] == "kill:":
			mid := op[5:]
			blk := runCombatScript(e, mid, []string{"attack", "attack", "attack", "attack"}, 15)
			combat = &blk
		default:
			return nil, fmt.Errorf("unknown quest op %q", op)
		}
		emit(op, before, combat)
	}
	return map[string]any{"events": events}, nil
}

// ---------------------------------------------------------------------------
// Save round-trip case
// ---------------------------------------------------------------------------

type saveReloadJSON struct {
	Player      game.Player                    `json:"player"`
	Day         int                            `json:"day"`
	DayMinutes  int                            `json:"day_minutes"`
	Time        int                            `json:"time"`
	CityID      string                         `json:"city_id"`
	Zone        string                         `json:"zone"`
	Screen      string                         `json:"screen"`
	DailyPrices map[string]map[string]int      `json:"daily_prices"`
	Boom        game.MarketBoom                `json:"boom"`
	Quests      map[string]*game.QuestProgress `json:"quests"`
	MapPlayerX  int                            `json:"map_player_x"`
	MapPlayerY  int                            `json:"map_player_y"`
	PlayerATK   int                            `json:"player_atk"`
	PlayerDEF   int                            `json:"player_def"`
}

func applySaveOp(e *game.Engine, cat *data.Catalog, op saveOpJSON) error {
	switch op.Op {
	case "buy":
		e.BuyItem(op.Item, op.Qty)
	case "sell":
		e.SellItem(op.Item, op.Qty)
	case "eat":
		e.EatItem(op.Item, false)
	case "quest_accept":
		if q, ok := cat.QuestByID[op.QuestID]; ok {
			e.InteractQuest(q)
		} else {
			return fmt.Errorf("unknown quest %q", op.QuestID)
		}
	case "advance_minutes":
		e.AdvanceMinutes(op.Mins)
	default:
		return fmt.Errorf("unknown save op %q", op.Op)
	}
	return nil
}

func runSaveCase(cat *data.Catalog, bundle *i18n.Bundle, classID string, seed int64, ops []saveOpJSON) (json.RawMessage, json.RawMessage, error) {
	e, err := game.NewEngine(cat, bundle, "Fixture", classID, seed)
	if err != nil {
		return nil, nil, err
	}
	for _, op := range ops {
		if err := applySaveOp(e, cat, op); err != nil {
			return nil, nil, err
		}
	}
	tmp := filepath.Join(os.TempDir(), fmt.Sprintf("golden_rules_save_%d.json", seed))
	if err := e.SaveToFile(tmp); err != nil {
		return nil, nil, err
	}
	defer os.Remove(tmp)
	raw, err := os.ReadFile(tmp)
	if err != nil {
		return nil, nil, err
	}
	// Reload into a fresh engine with a DIFFERENT seed: the save must fully
	// determine the reloaded state (RNG is not serialized).
	e2, err := game.NewEngine(cat, bundle, "Fixture", classID, seed+99991)
	if err != nil {
		return nil, nil, err
	}
	if err := e2.LoadFromFile(tmp); err != nil {
		return nil, nil, err
	}
	reload := saveReloadJSON{
		Player:      e2.Player,
		Day:         e2.Day,
		DayMinutes:  e2.DayMinutes,
		Time:        int(e2.Time),
		CityID:      e2.CityID,
		Zone:        string(e2.Zone),
		Screen:      string(e2.Screen),
		DailyPrices: e2.DailyPrices,
		Boom:        e2.Boom,
		Quests:      e2.Quests,
	}
	if e2.Map != nil {
		reload.MapPlayerX = e2.Map.PlayerX
		reload.MapPlayerY = e2.Map.PlayerY
	}
	reload.PlayerATK = e2.PlayerATK()
	reload.PlayerDEF = e2.PlayerDEF()
	return json.RawMessage(raw), mustJSON(reload), nil
}

// ---------------------------------------------------------------------------
// Driver
// ---------------------------------------------------------------------------

func genRulesExtended(outDir string, commit string) error {
	cat, bundle, err := newCatalog()
	if err != nil {
		return err
	}
	fx := rulesFixture{
		Fixture: "rules_cases_extended",
		Version: 1,
		Source: sourceInfo{
			Repo: "consolord", Commit: commit,
			Generated: "docs/BLOOD_PORT_SPECS/golden/gen",
		},
		Notes: []string{
			"All expectations are captured from the real Go Engine with fixed seeds; no cooldowns exist in the engine (skills gate on stamina_cost only).",
			"combat.turns[i] records state after each scripted action; logs[] is the delta of Engine.Logs (last-30 ring) for that action. victory/fled/defeat classify the combat end.",
			"economy prices come from RefreshMarket daily jitter (seeded) x city specialty/demand/boom multipliers, then BuyPrice trade discount (class trade_bonus + CHA*0.006, cap 0.25) and SellPrice ratio (0.88 trade/food, 0.55 weapon/armor/bag, +bonus*0.5 cap 0.22) — internal/game/economy.go.",
			"quest events mirror InteractQuest (accept -> IsQuestReady -> turn-in) and hunt-kill credits in handleCombatVictory (internal/game/tavern.go, combat.go).",
			"save case embeds the verbatim SaveSnapshot JSON (internal/game/save.go) plus the expected state after LoadFromFile into a fresh engine with a different seed; map position is NOT saved (respawns at the zone '@'), screen is forced to explore, combat/seating are cleared.",
		},
	}

	intPtr := func(v int) *int { return &v }
	addCase := func(c rulesCaseJSON) { fx.Cases = append(fx.Cases, c) }

	// ---- Combat: per-class skill+attack script vs rock_golem (hp 85) ----
	// fleeFailSeed finds a seed where the first CombatFlee fails, so the
	// fixture covers both flee outcomes (combat.go:143-160).
	fleeFailSeed := int64(-1)
	for s := int64(1); s <= 200; s++ {
		probe, err := game.NewEngine(cat, bundle, "Fixture", "archer", s)
		if err != nil {
			return err
		}
		probe.StartCombat("rock_golem", 0, 0, false)
		if probe.Combat == nil {
			continue
		}
		probe.CombatFlee()
		if probe.Combat != nil {
			fleeFailSeed = s
			break
		}
	}
	if fleeFailSeed < 0 {
		return fmt.Errorf("no flee-fail seed found in 1..200")
	}
	combatSpecs := []struct {
		id         string
		classID    string
		weaponID   string
		armorID    string
		stamina    *int
		actions    []string
		seed       int64
		maxActions int
	}{
		{id: "combat_knight_vs_rock_golem", classID: "knight", actions: []string{"skill", "attack", "attack", "defend", "skill", "attack", "attack", "attack"}, seed: 777, maxActions: 12},
		{id: "combat_merchant_vs_rock_golem", classID: "merchant", actions: []string{"skill", "attack", "attack", "attack", "skill", "attack", "attack"}, seed: 777, maxActions: 12},
		{id: "combat_archer_vs_rock_golem", classID: "archer", actions: []string{"skill", "attack", "attack", "skill", "attack", "attack", "attack"}, seed: 777, maxActions: 12},
		{id: "combat_mage_vs_rock_golem", classID: "mage", actions: []string{"skill", "attack", "attack", "skill", "attack", "attack"}, seed: 777, maxActions: 12},
		{id: "combat_base_vs_rock_golem", classID: "base", actions: []string{"skill", "attack", "attack", "skill", "attack", "attack"}, seed: 777, maxActions: 12},
		{id: "combat_mage_sword_skill_blocked", classID: "mage", weaponID: "iron_sword", actions: []string{"skill", "attack", "attack", "attack"}, seed: 777, maxActions: 20},
		{id: "combat_knight_low_stamina_skill_blocked", classID: "knight", stamina: intPtr(10), actions: []string{"skill", "attack", "attack", "attack"}, seed: 777, maxActions: 25},
		{id: "combat_archer_flee_attempt", classID: "archer", actions: []string{"flee", "flee", "attack", "attack", "attack", "attack", "attack", "attack"}, seed: 777, maxActions: 12},
		{id: "combat_archer_flee_fail_then_attack", classID: "archer", actions: []string{"flee", "flee", "attack", "attack", "attack", "attack", "attack", "attack"}, seed: fleeFailSeed, maxActions: 12},
	}
	for _, spec := range combatSpecs {
		e, err := newRulesEngine(cat, bundle, spec.classID, spec.seed, spec.stamina, spec.weaponID, spec.armorID)
		if err != nil {
			return err
		}
		mon, ok := cat.MonsterByID["rock_golem"]
		if !ok {
			return fmt.Errorf("rock_golem missing")
		}
		blk := runCombatScript(e, "rock_golem", spec.actions, spec.maxActions)
		exp := combatExpectedJSON(e, blk, e.CurrentClass(), mon)
		addCase(rulesCaseJSON{
			CaseID: spec.id, Kind: "combat", ClassID: spec.classID, Seed: spec.seed,
			MonsterID: "rock_golem", WeaponID: spec.weaponID, ArmorID: spec.armorID,
			SetupStamina: spec.stamina, Actions: spec.actions, MaxActions: spec.maxActions,
			Expected: mustJSON(exp),
		})
	}

	// ---- Combat grind: knight vs slime until level 3 (EXP thresholds) ----
	{
		e, err := game.NewEngine(cat, bundle, "Fixture", "knight", 4242)
		if err != nil {
			return err
		}
		type combatRec struct {
			Index   int              `json:"index"`
			Turns   []combatTurnJSON `json:"turns"`
			Victory bool             `json:"victory"`
			Post    map[string]any   `json:"post"`
		}
		var combats []combatRec
		for i := 0; i < 12 && e.Player.Level < 3; i++ {
			blk := runCombatScript(e, "slime", []string{"attack", "attack", "attack", "attack", "attack"}, 10)
			post := map[string]any{
				"level": e.Player.Level, "exp": e.Player.EXP, "next_exp": e.Player.NextEXP,
				"gold": e.Player.Gold, "hp": e.Player.HP, "max_hp": e.Player.MaxHP,
				"stamina": e.Player.Stamina, "max_stamina": e.Player.MaxStamina,
				"inventory": e.Player.Inventory,
			}
			combats = append(combats, combatRec{Index: i, Turns: blk.Turns, Victory: blk.Victory, Post: post})
		}
		mon, _ := cat.MonsterByID["slime"]
		exp := map[string]any{
			"monster":      map[string]any{"id": mon.ID, "hp": mon.HP, "atk": mon.ATK, "def": mon.DEF, "exp": mon.EXP},
			"target_level": 3,
			"combats":      combats,
			"final": map[string]any{
				"level": e.Player.Level, "exp": e.Player.EXP, "next_exp": e.Player.NextEXP,
				"gold": e.Player.Gold, "hp": e.Player.HP, "max_hp": e.Player.MaxHP,
				"inventory": e.Player.Inventory,
			},
		}
		addCase(rulesCaseJSON{
			CaseID: "combat_grind_slime_level_up", Kind: "combat_grind", ClassID: "knight", Seed: 4242,
			MonsterID: "slime", Actions: []string{"attack"}, MaxActions: 10,
			Expected: mustJSON(exp),
		})
	}

	// ---- Economy: price table across all cities (knight vs merchant) ----
	econItems := []string{
		"wheat", "iron_ore", "spices", "silk", "healing_potion",
		"iron_sword", "oak_bow", "chainmail", "wolf_pelt", "wild_herb", "rye_bread",
	}
	econCities := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	for _, cls := range []string{"knight", "merchant"} {
		exp, err := runEconomyPrices(cat, bundle, cls, 777, econCities, econItems)
		if err != nil {
			return err
		}
		addCase(rulesCaseJSON{
			CaseID: "economy_prices_" + cls, Kind: "economy_prices", ClassID: cls, Seed: 777,
			Cities: econCities, Items: econItems, Expected: mustJSON(exp),
		})
	}
	// Economy transactions: merchant trade bonus + sell-back ratio + eating.
	for _, spec := range []struct {
		id      string
		classID string
		city    string
		give    map[string]int
		ops     []econOpJSON
	}{
		{
			id: "economy_tx_merchant_alderbury", classID: "merchant", city: "alderbury",
			give: map[string]int{"wolf_pelt": 2, "mutton_stew": 1, "honey_ale": 1},
			ops: []econOpJSON{
				{Op: "buy", Item: "healing_potion", Qty: 2},
				{Op: "sell", Item: "wolf_pelt", Qty: 1},
				{Op: "buy", Item: "spices", Qty: 1}, // demanded elsewhere -> price check
				{Op: "eat", Item: "mutton_stew", Qty: 1},
				{Op: "eat", Item: "honey_ale", Qty: 1},
				{Op: "sell", Item: "healing_potion", Qty: 1}, // sell-back ratio incl. just-bought
				{Op: "buy", Item: "gems", Qty: 1},            // likely too expensive -> ok:false
			},
		},
		{
			id: "economy_tx_knight_eisenberg", classID: "knight", city: "eisenberg",
			give: map[string]int{"iron_ore": 3, "rye_bread": 1},
			ops: []econOpJSON{
				{Op: "sell", Item: "iron_ore", Qty: 2}, // specialty cheap here
				{Op: "buy", Item: "chainmail", Qty: 1},
				{Op: "eat", Item: "rye_bread", Qty: 1},
				{Op: "buy", Item: "coal", Qty: 2},
				{Op: "sell", Item: "chainmail", Qty: 1}, // gear sell-back 0.55 ratio
			},
		},
	} {
		exp, err := runEconomyTx(cat, bundle, spec.classID, 777, spec.city, spec.give, spec.ops)
		if err != nil {
			return err
		}
		addCase(rulesCaseJSON{
			CaseID: spec.id, Kind: "economy_tx", ClassID: spec.classID, Seed: 777,
			CityID: spec.city, Ops: spec.ops, Give: spec.give, Expected: mustJSON(exp),
		})
	}

	// ---- Quests ----
	// Hunt quest: accept -> 2 kills -> turnin (not ready, silent) -> 1 kill ->
	// turnin (complete). slime is alderbury's hunt target.
	{
		exp, err := runQuestCase(cat, bundle, "knight", 777, "oak_slime_hunt", nil,
			[]string{"accept", "kill:slime", "kill:slime", "turnin", "kill:slime", "turnin", "turnin"})
		if err != nil {
			return err
		}
		addCase(rulesCaseJSON{
			CaseID: "quest_oak_slime_hunt", Kind: "quest", ClassID: "knight", Seed: 777,
			QuestID:  "oak_slime_hunt",
			QuestOps: []string{"accept", "kill:slime", "kill:slime", "turnin", "kill:slime", "turnin", "turnin"},
			Expected: mustJSON(exp),
		})
	}
	// Deliver quest: no pelts -> accept -> turnin (not ready) -> give -> turnin.
	{
		exp, err := runQuestCase(cat, bundle, "knight", 778, "oak_wolf_pelt", nil,
			[]string{"accept", "turnin", "give:wolf_pelt:2", "turnin"})
		if err != nil {
			return err
		}
		addCase(rulesCaseJSON{
			CaseID: "quest_oak_wolf_pelt_deliver", Kind: "quest", ClassID: "knight", Seed: 778,
			QuestID:  "oak_wolf_pelt",
			QuestOps: []string{"accept", "turnin", "give:wolf_pelt:2", "turnin"},
			Expected: mustJSON(exp),
		})
	}

	// ---- Save round-trip ----
	{
		saveOps := []saveOpJSON{
			{Op: "buy", Item: "healing_potion", Qty: 1},
			{Op: "quest_accept", QuestID: "oak_slime_hunt"},
			{Op: "advance_minutes", Mins: 90},
			{Op: "eat", Item: "rye_bread", Qty: 1},
		}
		saveJSON, expected, err := runSaveCase(cat, bundle, "knight", 777, saveOps)
		if err != nil {
			return err
		}
		addCase(rulesCaseJSON{
			CaseID: "save_roundtrip_knight", Kind: "save", ClassID: "knight", Seed: 777,
			SaveOps: saveOps, Save: saveJSON, Expected: expected,
		})
	}

	return writeJSON(filepath.Join(outDir, "rules_cases_extended.json"), fx)
}
