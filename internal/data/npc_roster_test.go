package data

import (
	"testing"

	"github.com/silverogic/consolord/internal/i18n"
)

func TestNpcP2RoleRosterCoverageAndDeterminism(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	if len(cat.RosterNPCs) == 0 {
		t.Fatal("P2 roster not loaded")
	}
	if len(cat.NPCs) != 4 {
		t.Fatalf("legacy npcs.yaml count changed: %d", len(cat.NPCs))
	}
	cities := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	roleSet := map[string]bool{}
	perCity := map[string]int{}
	ids := map[string]bool{}
	servicesByCity := map[string]map[string]bool{}
	for _, n := range cat.RosterNPCs {
		if ids[n.ID] {
			t.Errorf("duplicate roster id %q", n.ID)
		}
		ids[n.ID] = true
		perCity[n.CityID]++
		roleSet[n.RoleKey] = true
		if _, err := ResolveNpcSpec(n); err != nil {
			t.Errorf("roster %s failed resolve: %v", n.ID, err)
		}
		if n.Name.Get(i18n.LangKO) == "" || n.Name.Get(i18n.LangEN) == "" || n.Role.Get(i18n.LangKO) == "" {
			t.Errorf("roster %s missing localized name/role", n.ID)
		}
		if _, ok := cat.NPCsByCity[n.CityID]; !ok {
			t.Errorf("roster city %s not in NPCsByCity", n.CityID)
		}
		if servicesByCity[n.CityID] == nil {
			servicesByCity[n.CityID] = map[string]bool{}
		}
		for _, svc := range n.Services {
			servicesByCity[n.CityID][svc.Kind] = true
		}
	}
	for _, c := range cities {
		if perCity[c] < 9 {
			t.Errorf("city %s has %d roster NPCs, want >=9", c, perCity[c])
		}
		for _, svc := range []string{"tavern", "market", "chapel", "quests", "travel"} {
			if !servicesByCity[c][svc] {
				t.Errorf("city %s missing roster service %q", c, svc)
			}
			spec, ok := cat.NPCForService(c, svc)
			if !ok || !spec.HasService(svc) || spec.CityID != c {
				t.Errorf("NPCForService(%s,%s) = %+v ok=%v", c, svc, spec, ok)
			}
		}
	}
	for _, role := range []string{"blacksmith", "merchant", "priest", "town_guard", "villager", "farmer", "noble", "fisher", "beggar"} {
		if !roleSet[role] {
			t.Errorf("P2 roster missing role %q", role)
		}
		if _, ok := LookupNpcPreset(role); !ok {
			t.Errorf("P2 preset missing %q", role)
		}
	}
	for _, preset := range []string{"tavern_keeper", "bishop", "coachman"} {
		if _, ok := LookupNpcPreset(preset); !ok {
			t.Errorf("supporting preset missing %q", preset)
		}
	}
	// Resolution is deterministic, including seed-derived variations.
	for _, n := range cat.RosterNPCs {
		r1, err := ResolveNpcSpec(n)
		if err != nil {
			t.Fatal(err)
		}
		r2, _ := ResolveNpcSpec(n)
		if r1.Avatar != r2.Avatar || r1.Digest != r2.Digest || r1.Seed != r2.Seed {
			t.Errorf("roster %s resolution non-deterministic", n.ID)
		}
	}
}

func TestNpcP2ScheduleAndDialogueSets(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	k := cat.NPCByID["tavern_keeper_alderbury"]
	// Day schedule base placement vs night moved placement.
	dayP, dayAnim := NpcPlacementAt(k, 10*60)
	nightP, _ := NpcPlacementAt(k, 22*60)
	if dayP.X == nil || nightP.X == nil || *dayP.X != 10 || *nightP.X != 11 || dayAnim != "work" {
		t.Fatalf("tavern schedule placements = day %+v / night %+v anim=%q", dayP, nightP, dayAnim)
	}
	dayLines := NpcDialoguesAt(k, 10*60)
	nightLines := NpcDialoguesAt(k, 22*60)
	if len(dayLines) == 0 || len(nightLines) == 0 || dayLines[0] == nightLines[0] {
		t.Fatalf("night dialogue set did not change dialogue: day=%v night=%v", dayLines, nightLines)
	}
	// Farmer night overlay removes the straw hat; day keeps it.
	farmer := cat.NPCByID["farmer_alderbury"]
	fr, err := ResolveNpcSpec(farmer)
	if err != nil {
		t.Fatal(err)
	}
	dayAv := NpcAvatarAt(fr.Avatar, farmer, 10*60)
	nightAv := NpcAvatarAt(fr.Avatar, farmer, 22*60)
	if dayAv.Headgear != "straw_hat" || nightAv.Headgear != "none" {
		t.Fatalf("farmer headgear overlay day=%q night=%q, want straw_hat/none", dayAv.Headgear, nightAv.Headgear)
	}
	// Schedule range wraps past midnight.
	if idx := NpcScheduleIndex(k, 23*60); idx < 0 {
		t.Fatal("23:00 should match 18:00-06:00 schedule")
	}
	if idx := NpcScheduleIndex(k, 4*60); idx < 0 {
		t.Fatal("04:00 should match 18:00-06:00 schedule")
	}
	if idx := NpcScheduleIndex(k, 12*60); idx != 0 {
		t.Fatalf("12:00 schedule index = %d, want 0", idx)
	}
}
