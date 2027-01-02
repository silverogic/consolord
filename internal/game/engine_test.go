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

func TestEconomyBuySellAndMapTravel(t *testing.T) {
	eng := newTestEngine(t, "merchant")
	eng.BuyItem("wheat", 2)
	if eng.Player.Inventory["wheat"] != 2 {
		t.Fatalf("expected 2 wheat, got %d", eng.Player.Inventory["wheat"])
	}

	for _, cmd := range []string{"travel", "go", "이동", "travel eisenberg", "go eisenberg", "이동 eisenberg"} {
		eng.ExecuteCommand(cmd)
		if got := eng.Logs[len(eng.Logs)-1]; got != eng.I18n.T("msg.unknown_cmd", cmd) {
			t.Fatalf("%q should be unknown, got %q", cmd, got)
		}
		if eng.CityID != "alderbury" || eng.Zone != ZoneTown || eng.Screen != ScreenExplore {
			t.Fatalf("%q changed location or screen: %s/%s/%s", cmd, eng.CityID, eng.Zone, eng.Screen)
		}
	}

	// Walk through town gate to wilds, then through north road exit to eisenberg
	wildsExit, ok := eng.ExitForTile('>')
	if !ok {
		t.Fatalf("expected town gate exit '>' in alderbury")
	}
	eng.StepThroughExit(wildsExit)
	if eng.Zone != ZoneWilds || eng.CityID != "alderbury" {
		t.Fatalf("expected to enter alderbury wilds, got city=%s zone=%s", eng.CityID, eng.Zone)
	}
	roadExit, ok := eng.ExitForTile('1')
	if !ok {
		t.Fatalf("expected wilds exit '1' to eisenberg")
	}
	eng.StepThroughExit(roadExit)
	if eng.CityID != "eisenberg" || eng.Zone != ZoneTown {
		t.Fatalf("expected to arrive at eisenberg town via map exit, got city=%s zone=%s", eng.CityID, eng.Zone)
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

func TestChapelEnterPrayHealAndDoorExit(t *testing.T) {
	eng := newTestEngine(t, "knight")
	chapelX, chapelY := -1, -1
	for y, row := range eng.Map.Tiles {
		for x, ch := range row {
			if ch == 'A' {
				chapelX, chapelY = x, y
			}
		}
	}
	if chapelX < 0 {
		t.Fatalf("expected Chapel 'A' tile in starting town")
	}

	eng.EnterChapel()
	if eng.Zone != ZoneChapel || eng.Screen != ScreenExplore {
		t.Fatalf("expected walkable ZoneChapel in ScreenExplore, got zone=%s screen=%s", eng.Zone, eng.Screen)
	}

	eng.Player.HP = 20
	eng.Player.Stamina = 10
	eng.ChapelPray()
	if eng.Player.HP <= 20 || eng.Player.Stamina <= 10 {
		t.Fatalf("expected ChapelPray to restore HP & stamina, got hp=%d stm=%d", eng.Player.HP, eng.Player.Stamina)
	}
	goldBefore := eng.Player.Gold
	if !eng.ChapelHeal() {
		t.Fatalf("expected ChapelHeal to succeed with sufficient gold")
	}
	if eng.Player.HP != eng.Player.MaxHP || eng.Player.Stamina != eng.Player.MaxStamina || eng.Player.Gold != goldBefore-ChapelHealCost {
		t.Fatalf("unexpected state after ChapelHeal: hp=%d/%d stm=%d/%d gold=%d", eng.Player.HP, eng.Player.MaxHP, eng.Player.Stamina, eng.Player.MaxStamina, eng.Player.Gold)
	}

	eng.ReturnToTown()
	if eng.Zone != ZoneTown {
		t.Fatalf("expected ReturnToTown to restore ZoneTown, got %s", eng.Zone)
	}
	if eng.Map.PlayerX != chapelX || eng.Map.PlayerY != chapelY+1 {
		t.Fatalf("expected player to exit directly outside chapel door (%d,%d), got (%d,%d)", chapelX, chapelY+1, eng.Map.PlayerX, eng.Map.PlayerY)
	}
}

func TestRealTimeClockDayNightCycle(t *testing.T) {
	eng := newTestEngine(t, "archer")
	if eng.ClockString() != "09:00" || eng.Time != TimeNoon {
		t.Fatalf("expected initial clock 09:00 (noon), got %s (%v)", eng.ClockString(), eng.Time)
	}
	eng.AdvanceMinutes(540)
	if eng.ClockString() != "18:00" || eng.Time != TimeEvening {
		t.Fatalf("expected 18:00 (evening), got %s (%v)", eng.ClockString(), eng.Time)
	}
	eng.AdvanceMinutes(240)
	if eng.ClockString() != "22:00" || eng.Time != TimeNight {
		t.Fatalf("expected 22:00 (night), got %s (%v)", eng.ClockString(), eng.Time)
	}
	dayBefore := eng.Day
	eng.AdvanceMinutes(480)
	if eng.Day != dayBefore+1 || eng.ClockString() != "06:00" || eng.Time != TimeMorning {
		t.Fatalf("expected Day %d 06:00 (morning), got Day %d %s (%v)", dayBefore+1, eng.Day, eng.ClockString(), eng.Time)
	}
}

func TestAllTownMapsValidDimensions(t *testing.T) {
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	for _, city := range cat.Cities {
		for _, zone := range []ZoneType{ZoneTown, ZoneWilds} {
			rows := city.TownMap
			if zone == ZoneWilds {
				rows = city.WildsMap
			}
			wantW, wantH := expectedDims(city.ID, zone)
			if len(rows) != wantH {
				t.Fatalf("city %s %s height = %d, want %d", city.ID, zone, len(rows), wantH)
			}
			for y, row := range rows {
				if len([]rune(row)) != wantW {
					t.Fatalf("city %s %s row %d width = %d, want %d", city.ID, zone, y, len([]rune(row)), wantW)
				}
			}
		}
	}
}

func TestTownNPCsAndDialogueFlow(t *testing.T) {
	eng := newTestEngine(t, "knight")
	for _, cid := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		npc, ok := eng.Cat.NPCByCity[cid]
		if !ok || len(npc.Dialogues) < 2 {
			t.Fatalf("city %s missing town NPC or multi-line dialogues", cid)
		}
		eng.CityID = cid
		eng.Zone = ZoneTown
		eng.LoadCurrentMap()
		foundN := false
		for _, row := range eng.Map.Tiles {
			for _, ch := range row {
				if ch == 'N' {
					foundN = true
				}
			}
		}
		if !foundN {
			t.Fatalf("city %s town_map missing 'N' NPC tile", cid)
		}
		if !eng.StartDialogue() || eng.Screen != ScreenDialogue {
			t.Fatalf("city %s failed to open ScreenDialogue", cid)
		}
		for i := 0; i < len(npc.Dialogues); i++ {
			eng.AdvanceDialogue()
		}
		if eng.Screen != ScreenExplore {
			t.Fatalf("expected dialogue to close back to ScreenExplore, got %s", eng.Screen)
		}
	}
}

func TestBuilding5x3CollisionAndUnobstructedDoors(t *testing.T) {
	eng := newTestEngine(t, "knight")
	for _, cid := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		eng.CityID = cid
		eng.Zone = ZoneTown
		eng.LoadCurrentMap()
		for y, row := range eng.Map.Tiles {
			for x, ch := range row {
				if ch == 'T' || ch == 'A' {
					// Flanking walls and back roof (x, y-2) must be blocked
					if ch == 'T' {
						if !eng.isBlockedByBuildingWall(x-1, y) || !eng.isBlockedByBuildingWall(x+3, y) {
							t.Fatalf("city %s tavern at (%d,%d) should block asymmetric [-1..+3] walls", cid, x, y)
						}
					} else {
						if !eng.isBlockedByBuildingWall(x-2, y) || !eng.isBlockedByBuildingWall(x+2, y) {
							t.Fatalf("city %s building %c at (%d,%d) should block flanking 5x3 walls", cid, ch, x, y)
						}
					}
					if y >= 2 && !eng.isBlockedByBuildingWall(x, y-2) {
						t.Fatalf("city %s building %c at (%d,%d) should block rear roof tile", cid, ch, x, y)
					}
					// Front door approach (x, y+1) must be completely unobstructed
					if y+1 < eng.Map.Height {
						front := eng.Map.Tiles[y+1][x]
						if isSolidTile(front) || eng.isBlockedByBuildingWall(x, y+1) {
							t.Fatalf("city %s building %c front door (%d,%d) blocked by %q", cid, ch, x, y+1, front)
						}
					}
				}
			}
		}
	}
}

func TestLegacySaveMigration(t *testing.T) {
	if got := migrateLegacyCityID("oakhaven"); got != "alderbury" {
		t.Fatalf("migrateLegacyCityID(oakhaven) = %q, want alderbury", got)
	}
	if got := migrateLegacyCityID("ironcrag"); got != "eisenberg" {
		t.Fatalf("migrateLegacyCityID(ironcrag) = %q, want eisenberg", got)
	}
	if got := migrateLegacyCityID("saltport"); got != "bruges" {
		t.Fatalf("migrateLegacyCityID(saltport) = %q, want bruges", got)
	}
	if got := migrateLegacyCityID("crownhold"); got != "winchester" {
		t.Fatalf("migrateLegacyCityID(crownhold) = %q, want winchester", got)
	}
}

func TestWildsExitReturnsToTownGate(t *testing.T) {
	eng := newTestEngine(t, "knight")
	for _, cid := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		eng.CityID = cid
		eng.Zone = ZoneTown
		eng.HasLastTownPos = false
		eng.LoadCurrentMap()
		centerX, centerY := eng.Map.PlayerX, eng.Map.PlayerY

		// Find town '>' gate
		gateX, gateY := -1, -1
		for y, row := range eng.Map.Tiles {
			for x, ch := range row {
				if ch == '>' {
					gateX, gateY = x, y
				}
			}
		}
		if gateX < 0 {
			t.Fatalf("city %s missing '>' wilds gate", cid)
		}

		// Enter wilds (without saved pos -> fallback beside '>') and return to town
		eng.EnterWilds()
		eng.HasLastTownPos = false
		eng.ReturnToTown()
		dx := eng.Map.PlayerX - gateX
		dy := eng.Map.PlayerY - gateY
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx+dy != 1 {
			t.Fatalf("city %s ReturnToTown from wilds spawned at (%d,%d) [center=(%d,%d)], want adjacent to gate (%d,%d)",
				cid, eng.Map.PlayerX, eng.Map.PlayerY, centerX, centerY, gateX, gateY)
		}
	}
}

func TestSixSlotEquipmentAndLiveAvatarSync(t *testing.T) {
	eng := newTestEngine(t, "knight")
	baseDEF := eng.PlayerDEF()
	baseCarry := eng.MaxCarry()

	// Starter inventory includes straw_hat_gear, leather_boots_gear, traveler_pack
	if !eng.EquipFromInventory("straw_hat_gear") {
		t.Fatalf("expected EquipFromInventory(straw_hat_gear) to succeed")
	}
	if eng.Player.HeadID != "straw_hat_gear" || eng.Player.Avatar.Head != "straw_hat" {
		t.Fatalf("expected head slot & avatar synced to straw_hat, got headID=%q avatar.Head=%q", eng.Player.HeadID, eng.Player.Avatar.Head)
	}
	// Equipping straw_hat_gear swaps out the class-default iron_helm_gear (DEF 5 -> 1)
	helmDEF := eng.Cat.ItemByID["iron_helm_gear"].DEF
	hatDEF := eng.Cat.ItemByID["straw_hat_gear"].DEF
	if eng.PlayerDEF() != baseDEF-helmDEF+hatDEF {
		t.Fatalf("expected DEF %+d from helm->hat swap, got %d (base %d)", hatDEF-helmDEF, eng.PlayerDEF(), baseDEF)
	}
	if eng.Player.Inventory["iron_helm_gear"] != 1 {
		t.Fatalf("expected previous iron_helm_gear returned to inventory, got %d", eng.Player.Inventory["iron_helm_gear"])
	}

	if !eng.EquipFromInventory("traveler_pack") {
		t.Fatalf("expected EquipFromInventory(traveler_pack) to succeed")
	}
	if eng.Player.Avatar.Back != "traveler_pack" || eng.MaxCarry() != baseCarry+6 {
		t.Fatalf("expected back avatar & +6 carry from traveler_pack, got back=%q carry=%d", eng.Player.Avatar.Back, eng.MaxCarry())
	}

	// Unequip head restores bare hair and returns item to inventory
	if !eng.UnequipSlot(SlotHead) {
		t.Fatalf("expected UnequipSlot(SlotHead) to succeed")
	}
	if eng.Player.HeadID != "" || eng.Player.Inventory["straw_hat_gear"] != 1 || eng.Player.Avatar.Head != "short_spiky" {
		t.Fatalf("unexpected state after UnequipSlot(SlotHead): headID=%q inv=%d avatar=%q",
			eng.Player.HeadID, eng.Player.Inventory["straw_hat_gear"], eng.Player.Avatar.Head)
	}
}

func TestInterconnectedWorldWalkableExits(t *testing.T) {
	eng := newTestEngine(t, "knight")
	for _, cid := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		for _, z := range []ZoneType{ZoneTown, ZoneWilds} {
			eng.CityID = cid
			eng.Zone = z
			eng.LoadCurrentMap()
			wantW, wantH := expectedDims(cid, z)
			if eng.Map.Width != wantW || eng.Map.Height != wantH {
				t.Fatalf("%s/%s dimensions = %dx%d, want %dx%d", cid, z, eng.Map.Width, eng.Map.Height, wantW, wantH)
			}
			exits := eng.ActiveExits()
			if len(exits) == 0 {
				t.Fatalf("%s/%s has no interconnected exits defined", cid, z)
			}
			for _, ex := range exits {
				// Step through exit and verify destination spawns beside ex.SpawnTile
				eng.CityID = cid
				eng.Zone = z
				eng.LoadCurrentMap()
				eng.StepThroughExit(ex)
				if eng.CityID != ex.ToCity || string(eng.Zone) != ex.ToZone {
					t.Fatalf("exit %s from %s/%s landed in %s/%s, want %s/%s",
						ex.Tile, cid, z, eng.CityID, eng.Zone, ex.ToCity, ex.ToZone)
				}
				wantRune := rune(ex.SpawnTile[0])
				nearGate := false
				for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					gx, gy := eng.Map.PlayerX+d[0], eng.Map.PlayerY+d[1]
					if gy >= 0 && gy < eng.Map.Height && gx >= 0 && gx < len(eng.Map.Tiles[gy]) && eng.Map.Tiles[gy][gx] == wantRune {
						nearGate = true
						break
					}
				}
				if !nearGate {
					t.Fatalf("exit %s from %s/%s -> %s/%s spawned at (%d,%d), not adjacent to gate %q",
						ex.Tile, cid, z, eng.CityID, eng.Zone, eng.Map.PlayerX, eng.Map.PlayerY, wantRune)
				}
			}
		}
	}
}
