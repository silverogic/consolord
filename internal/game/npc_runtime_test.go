package game

import (
	"path/filepath"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func loadZoneForTest(t *testing.T, eng *Engine, cityID string, zone ZoneType) {
	t.Helper()
	eng.CityID = cityID
	eng.Zone = zone
	eng.LoadCurrentMap()
}

func TestNpcP2RosterPlacementsWalkableInTownAndInteriors(t *testing.T) {
	eng := newTestEngine(t, "knight")
	for _, city := range []string{"alderbury", "eisenberg", "bruges", "winchester"} {
		eng.CityID = city
		for _, zone := range []ZoneType{ZoneTown, ZoneTavern, ZoneChapel} {
			eng.Zone = zone
			eng.LoadCurrentMap()
			for _, spec := range eng.Cat.NPCsByCity[city] {
				if spec.RoleKey == "" {
					continue // legacy N-tile NPCs have no explicit roster placement
				}
				for _, minute := range []int{10 * 60, 22 * 60} {
					p, _ := data.NpcPlacementAt(spec, minute)
					if p.X == nil || p.Y == nil {
						t.Errorf("%s has no explicit placement", spec.ID)
						continue
					}
					pz := ZoneType(p.Zone)
					if pz == "" {
						pz = ZoneType(spec.Zone)
					}
					if pz != zone {
						continue
					}
					x, y := *p.X, *p.Y
					if y < 0 || y >= eng.Map.Height || x < 0 || x >= len(eng.Map.Tiles[y]) {
						t.Errorf("%s placement (%d,%d) out of bounds for %s/%s", spec.ID, x, y, city, zone)
						continue
					}
					if isSolidTileInZone(eng.Map.Tiles[y][x], zone) {
						t.Errorf("%s placement (%d,%d) on solid tile %q in %s/%s (minute %d)", spec.ID, x, y, eng.Map.Tiles[y][x], city, zone, minute)
					}
					if zone == ZoneTown && eng.isBlockedByBuildingWall(x, y) {
						t.Errorf("%s placement (%d,%d) blocked by building wall in %s", spec.ID, x, y, city)
					}
					if x == eng.Map.PlayerX && y == eng.Map.PlayerY {
						t.Errorf("%s placement (%d,%d) overlaps player spawn in %s/%s", spec.ID, x, y, city, zone)
					}
				}
			}
		}
	}
}

func TestNpcP2MultiNpcStatesPatrolAndSchedule(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.CityID = "alderbury"
	eng.Zone = ZoneTown
	eng.DayMinutes = 10 * 60
	eng.Time = timeOfDayFromMinutes(eng.DayMinutes)
	eng.LoadCurrentMap()

	states := eng.NPCStatesInCurrentZone()
	if len(states) < 8 {
		t.Fatalf("alderbury town roster states = %d, want >=8", len(states))
	}
	byID := map[string]NPCState{}
	for _, st := range states {
		byID[st.ID] = st
	}
	guard, ok := byID["town_guard_alderbury"]
	if !ok {
		t.Fatal("town_guard_alderbury missing from alderbury town states")
	}
	if guard.TileX != 35 || guard.TileY != 12 || len(guard.Patrol) < 2 {
		t.Fatalf("day guard state unexpected: %+v", guard)
	}
	// Step patrol deterministically: 4 calls should walk the full 4-point loop back.
	pos := [][2]int{{guard.TileX, guard.TileY}}
	for i := 0; i < len(guard.Patrol); i++ {
		evs := eng.StepNPCs()
		found := false
		for _, ev := range evs {
			if ev.NPCID == "town_guard_alderbury" {
				found = true
				pos = append(pos, [2]int{ev.ToX, ev.ToY})
			}
		}
		if !found {
			t.Fatalf("step %d: guard patrol produced no move event (states=%+v)", i, eng.NPCStates["town_guard_alderbury"])
		}
	}
	if pos[len(pos)-1] != pos[0] {
		t.Fatalf("guard patrol did not loop back: %v", pos)
	}

	// Night schedule moves service NPCs and relocates guard to gate post.
	eng.DayMinutes = 22 * 60
	eng.Time = timeOfDayFromMinutes(eng.DayMinutes)
	eng.SyncNPCStates()
	states = eng.NPCStatesInCurrentZone()
	byID = map[string]NPCState{}
	for _, st := range states {
		byID[st.ID] = st
	}
	if g := byID["town_guard_alderbury"]; g.TileX != 48 || g.TileY != 12 {
		t.Errorf("night guard post = (%d,%d), want (48,12)", g.TileX, g.TileY)
	}
	if m := byID["merchant_alderbury"]; m.TileX != 18 || m.TileY != 10 {
		t.Errorf("night merchant post = (%d,%d), want (18,10)", m.TileX, m.TileY)
	}
	if f := byID["farmer_alderbury"]; f.TileX != 18 || f.TileY != 11 {
		t.Errorf("night farmer post = (%d,%d), want (18,11)", f.TileX, f.TileY)
	}

	// Save compatibility: saves don't persist NPC runtime state, but loading
	// reconstructs the roster states deterministically.
	path := filepath.Join(t.TempDir(), "save.json")
	if err := eng.SaveToFile(path); err != nil {
		t.Fatalf("SaveToFile: %v", err)
	}
	loaded := newTestEngine(t, "knight")
	if err := loaded.LoadFromFile(path); err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}
	if len(loaded.NPCStatesInCurrentZone()) != len(states) {
		t.Fatalf("reloaded NPC states = %d, want %d", len(loaded.NPCStatesInCurrentZone()), len(states))
	}
	if loaded.DayMinutes != 22*60 {
		t.Fatalf("reloaded DayMinutes = %d, want 1320", loaded.DayMinutes)
	}
	if g, ok := loaded.NPCStates["town_guard_alderbury"]; !ok || g.TileX != 48 || g.TileY != 12 {
		t.Fatalf("reloaded night guard state = %+v ok=%v, want (48,12)", g, ok)
	}
}

func TestNpcP2NearestSelectionCollisionAndDialogueSets(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.CityID = "alderbury"
	eng.Zone = ZoneTown
	eng.DayMinutes = 10 * 60
	eng.Time = timeOfDayFromMinutes(eng.DayMinutes)
	eng.LoadCurrentMap()

	// NearbyNPC picks nearest roster actor (villager at 20,11).
	eng.Map.PlayerX, eng.Map.PlayerY = 21, 11
	npc, ok := eng.NearbyNPC()
	if !ok || npc.ID != "villager_alderbury" {
		t.Fatalf("NearbyNPC near villager = %q ok=%v", npc.ID, ok)
	}
	// Moving onto an NPC tile is blocked by collision.
	eng.Move(-1, 0)
	if eng.Map.PlayerX != 21 || eng.Map.PlayerY != 11 {
		t.Fatalf("player walked through NPC onto (%d,%d)", eng.Map.PlayerX, eng.Map.PlayerY)
	}
	// E interaction opens roster NPC dialogue.
	eng.Screen = ScreenExplore
	eng.Interact()
	if eng.Screen != ScreenDialogue || eng.ActiveNPCID != "villager_alderbury" {
		t.Fatalf("Interact near roster NPC -> screen=%s active=%q", eng.Screen, eng.ActiveNPCID)
	}
	dayLines := len(eng.CurrentDialogues())
	for i := 0; i < dayLines; i++ {
		eng.AdvanceDialogue()
	}
	if eng.Screen != ScreenExplore {
		t.Fatalf("dialogue did not close after %d lines, screen=%s", dayLines, eng.Screen)
	}

	// Night dialogue set is active and differs from day.
	eng.DayMinutes = 22 * 60
	eng.Time = timeOfDayFromMinutes(eng.DayMinutes)
	eng.SyncNPCStates()
	eng.Map.PlayerX, eng.Map.PlayerY = 47, 12
	nightNPC, ok := eng.NearbyNPC()
	if !ok {
		t.Fatal("no night NPC near gate")
	}
	if nightNPC.ID != "town_guard_alderbury" {
		t.Fatalf("unexpected nearest night NPC at gate: %q, want town_guard_alderbury", nightNPC.ID)
	}
	if !eng.StartDialogueWithNPC("farmer_alderbury") {
		t.Fatal("StartDialogueWithNPC farmer failed")
	}
	nightLines := eng.CurrentDialogues()
	if len(nightLines) == 0 || nightLines[0] == data.NpcDialoguesAt(eng.Cat.NPCByID["farmer_alderbury"], 10*60)[0] {
		t.Fatal("night dialogue did not resolve to night DialogueSet")
	}
}
