package game

import (
	"path/filepath"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/i18n"
)

func newTestEngine(t *testing.T, classID string) *Engine {
	t.Helper()
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		t.Fatalf("NewBundle: %v", err)
	}
	eng, err := NewEngine(cat, bundle, "Aldric", classID, 42)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	return eng
}

func TestAllFourClassesInitialize(t *testing.T) {
	for _, cls := range []string{"knight", "merchant", "archer", "mage"} {
		eng := newTestEngine(t, cls)
		if eng.Player.ClassID != cls {
			t.Fatalf("expected class %s, got %s", cls, eng.Player.ClassID)
		}
		if eng.Map == nil || eng.Map.Width == 0 || eng.Map.Height == 0 {
			t.Fatalf("expected loaded 2D map for class %s", cls)
		}
	}
}

func Test2DMapMovementAndCollision(t *testing.T) {
	eng := newTestEngine(t, "knight")
	startX, startY := eng.Map.PlayerX, eng.Map.PlayerY

	// Move right onto open road '.'
	eng.Move(1, 0)
	if eng.Map.PlayerX != startX+1 || eng.Map.PlayerY != startY {
		t.Fatalf("expected player to move right to (%d,%d), got (%d,%d)", startX+1, startY, eng.Map.PlayerX, eng.Map.PlayerY)
	}

	// Move up to top border wall '#' and verify solid collision blocks further upward movement
	for i := 0; i < 15; i++ {
		eng.Move(0, -1)
	}
	if eng.Map.PlayerY <= 0 {
		t.Fatalf("expected solid outer wall to block upward movement, got y=%d", eng.Map.PlayerY)
	}
}

func TestTavernEatAndRest(t *testing.T) {
	eng := newTestEngine(t, "merchant")
	eng.Player.Hunger = 40
	eng.Player.HP = 50
	goldBefore := eng.Player.Gold

	eng.EatItem("mutton_stew", true)
	if eng.Player.Hunger != 100 || eng.Player.HP != 75 {
		t.Fatalf("unexpected stats after mutton stew: hunger=%d hp=%d", eng.Player.Hunger, eng.Player.HP)
	}
	if eng.Player.Gold != goldBefore-15 {
		t.Fatalf("expected gold %d, got %d", goldBefore-15, eng.Player.Gold)
	}

	dayBefore := eng.Day
	eng.RestAtTavern()
	if eng.Day != dayBefore+1 || eng.Player.HP != eng.Player.MaxHP {
		t.Fatalf("rest failed: day=%d hp=%d/%d", eng.Day, eng.Player.HP, eng.Player.MaxHP)
	}
}

func TestEconomyBuySellAndTravel(t *testing.T) {
	eng := newTestEngine(t, "merchant")
	eng.BuyItem("wheat", 2)
	if eng.Player.Inventory["wheat"] != 2 {
		t.Fatalf("expected 2 wheat, got %d", eng.Player.Inventory["wheat"])
	}

	eng.TravelTo("ironcrag")
	if eng.CityID != "ironcrag" {
		t.Fatalf("expected to arrive at ironcrag, got %s", eng.CityID)
	}
	// Resolve bandit ambush if triggered
	if eng.Screen == ScreenCombat {
		eng.Combat = nil
		eng.Screen = ScreenExplore
	}
	goldBefore := eng.Player.Gold
	eng.SellItem("wheat", 2)
	if eng.Player.Inventory["wheat"] != 0 || eng.Player.Gold <= goldBefore {
		t.Fatalf("expected wheat to be sold for profit")
	}
}

func TestCombatAndLevelUp(t *testing.T) {
	eng := newTestEngine(t, "mage")
	eng.StartCombat("slime", 5, 5, false)
	for i := 0; i < 10 && eng.Screen == ScreenCombat; i++ {
		if eng.Player.Stamina >= eng.CurrentClass().Skill.StaminaCost {
			eng.CombatSkill()
		} else {
			eng.CombatAttack()
		}
	}
	if eng.Screen == ScreenCombat {
		t.Fatalf("expected slime to be defeated within 10 turns")
	}

	eng.GrantEXP(120)
	if eng.Player.Level < 2 {
		t.Fatalf("expected level up, got Lv.%d", eng.Player.Level)
	}
}

func TestCommandParserAndSaveLoad(t *testing.T) {
	eng := newTestEngine(t, "archer")
	eng.ExecuteCommand("lang en")
	if eng.I18n.Lang() != i18n.LangEN {
		t.Fatalf("expected language switch to en")
	}
	eng.ExecuteCommand("구매 wheat 2")
	if eng.Player.Inventory["wheat"] != 2 {
		t.Fatalf("expected Korean alias command '구매 wheat 2' to work")
	}

	savePath := filepath.Join(t.TempDir(), "save.json")
	if err := eng.SaveToFile(savePath); err != nil {
		t.Fatalf("SaveToFile: %v", err)
	}

	eng2 := newTestEngine(t, "knight")
	if err := eng2.LoadFromFile(savePath); err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}
	if eng2.Player.ClassID != "archer" || eng2.Player.Inventory["wheat"] != 2 || eng2.I18n.Lang() != i18n.LangEN {
		t.Fatalf("loaded state mismatch: class=%s wheat=%d lang=%s", eng2.Player.ClassID, eng2.Player.Inventory["wheat"], eng2.I18n.Lang())
	}
}

func TestWildsMonstersWander(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterWilds()
	totalMoves := 0
	for i := 0; i < 6; i++ {
		events := eng.StepMonsters()
		totalMoves += len(events)
	}
	if totalMoves == 0 {
		t.Fatalf("expected wilds monsters to wander over 6 AI ticks")
	}
}

func TestWalkableTavernInterior(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterTavern()
	if eng.Zone != ZoneTavern || eng.Screen != ScreenExplore {
		t.Fatalf("expected walkable ZoneTavern in ScreenExplore, got zone=%s screen=%s", eng.Zone, eng.Screen)
	}
	px0, py0 := eng.Map.PlayerX, eng.Map.PlayerY
	eng.Move(0, -1)
	if eng.Map.PlayerY != py0-1 || eng.Map.PlayerX != px0 {
		t.Fatalf("expected player to walk inside tavern from (%d,%d) to (%d,%d), got (%d,%d)", px0, py0, px0, py0-1, eng.Map.PlayerX, eng.Map.PlayerY)
	}
	// Walk down to exit door '<' and verify return to town
	eng.Move(0, 1)
	eng.Move(0, 1)
	if eng.Zone != ZoneTown {
		t.Fatalf("expected walking onto tavern exit door to return to ZoneTown, got %s", eng.Zone)
	}
}

func TestMonsterPreservesGrass(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.EnterWilds()
	checked := 0
	for i := 0; i < 20; i++ {
		evs := eng.StepMonsters()
		for _, ev := range evs {
			base := eng.Map.BaseAt(ev.FromX, ev.FromY)
			got := eng.Map.Tiles[ev.FromY][ev.FromX]
			if base == ',' {
				checked++
				if got != ',' {
					t.Fatalf("monster leaving grass (%d,%d) erased grass: got %q, want ','", ev.FromX, ev.FromY, got)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatalf("expected at least one monster to move off a grass tile in Whispering Woods")
	}
}


