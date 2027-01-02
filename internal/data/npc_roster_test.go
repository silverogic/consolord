package data

import (
	"sort"
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/i18n"
)

func TestNpcTrimRosterExactlyThreePerCityDistinctSets(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	if len(cat.RosterNPCs) != 12 {
		t.Fatalf("trimmed roster count = %d, want 12 (4 cities x 3)", len(cat.RosterNPCs))
	}
	if len(cat.NPCs) != 4 {
		t.Fatalf("legacy npcs.yaml count changed: %d", len(cat.NPCs))
	}
	cities := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	perCity := map[string]int{}
	roleKeysByCity := map[string]map[string]bool{}
	ids := map[string]bool{}
	names := map[string]bool{}
	for _, n := range cat.RosterNPCs {
		if ids[n.ID] {
			t.Errorf("duplicate roster id %q", n.ID)
		}
		ids[n.ID] = true
		perCity[n.CityID]++
		if roleKeysByCity[n.CityID] == nil {
			roleKeysByCity[n.CityID] = map[string]bool{}
		}
		roleKeysByCity[n.CityID][n.RoleKey] = true
		if n.RoleKey != "tavern_keeper" && names[n.Name.EN] {
			t.Errorf("duplicate non-tavern roster name %q", n.Name.EN)
		}
		if n.RoleKey != "tavern_keeper" {
			names[n.Name.EN] = true
		}
		if _, err := ResolveNpcSpec(n); err != nil {
			t.Errorf("roster %s failed resolve: %v", n.ID, err)
		}
		for _, lang := range []i18n.Lang{i18n.LangKO, i18n.LangEN} {
			if n.Name.Get(lang) == "" || n.Role.Get(lang) == "" {
				t.Errorf("roster %s missing localized name/role for %v", n.ID, lang)
			}
		}
		if len(n.Dialogues) == 0 {
			t.Errorf("roster %s missing default dialogues", n.ID)
		}
		dayLines := NpcDialoguesAt(n, 10*60)
		nightLines := NpcDialoguesAt(n, 22*60)
		if len(dayLines) == 0 || len(nightLines) == 0 {
			t.Errorf("roster %s day/night dialogues empty: %d/%d", n.ID, len(dayLines), len(nightLines))
		}
		if len(dayLines) > 0 && len(nightLines) > 0 && dayLines[0] == nightLines[0] {
			t.Errorf("roster %s night dialogue set identical to day", n.ID)
		}
		p := n.Placement
		if p.X == nil || p.Y == nil {
			t.Errorf("roster %s missing explicit placement coordinates", n.ID)
		}
		if len(n.Services) == 0 {
			t.Errorf("roster %s declares no services", n.ID)
		}
		if n.Portrait.Mode != "auto" || n.Portrait.Scale != 5 || n.Portrait.Crop != "bust" {
			t.Errorf("roster %s portrait spec unexpected: %+v", n.ID, n.Portrait)
		}
		if len(n.Schedule) < 2 {
			t.Errorf("roster %s should keep day/night schedule, got %d entries", n.ID, len(n.Schedule))
		}
		if _, ok := cat.NPCsByCity[n.CityID]; !ok {
			t.Errorf("roster city %s not in NPCsByCity", n.CityID)
		}
	}

	sets := map[string]bool{}
	for _, c := range cities {
		if perCity[c] != 3 {
			t.Errorf("city %s has %d roster NPCs, want exactly 3", c, perCity[c])
		}
		roles := make([]string, 0, len(roleKeysByCity[c]))
		for r := range roleKeysByCity[c] {
			roles = append(roles, r)
		}
		sort.Strings(roles)
		key := strings.Join(roles, ",")
		if sets[key] {
			t.Errorf("city %s reuses another city's role set %q", c, key)
		}
		sets[key] = true
		if !roleKeysByCity[c]["tavern_keeper"] {
			t.Errorf("city %s roster should include its innkeeper", c)
		}
		if len(roleKeysByCity[c]) != 3 {
			t.Errorf("city %s roster roles = %v, want 3 distinct roles", c, roles)
		}
	}
	// The two non-innkeeper town roles differ for every city.
	townRoles := map[string]bool{}
	for _, c := range cities {
		for r := range roleKeysByCity[c] {
			if r == "tavern_keeper" {
				continue
			}
			if townRoles[r] {
				t.Errorf("non-tavern role %q repeated across cities; cities should feel distinct", r)
			}
			townRoles[r] = true
		}
	}
}

func TestNpcTrimFacilityServicesResolveViaRosterOrFallback(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	cities := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	kinds := []string{"tavern", "market", "chapel", "quests", "travel"}
	for _, c := range cities {
		for _, kind := range kinds {
			spec, ok := cat.NPCForService(c, kind)
			if !ok {
				t.Errorf("NPCForService(%s,%s) missing", c, kind)
				continue
			}
			if spec.CityID != c || !spec.HasService(kind) {
				t.Errorf("NPCForService(%s,%s) = id=%s city=%s services=%v", c, kind, spec.ID, spec.CityID, spec.Services)
			}
			if len(spec.Dialogues) == 0 || spec.Name.Get(i18n.LangEN) == "" || spec.Role.Get(i18n.LangEN) == "" {
				t.Errorf("NPCForService(%s,%s) missing display data: %+v", c, kind, spec)
			}
			if _, err := ResolveNpcSpec(spec); err != nil {
				t.Errorf("NPCForService(%s,%s) fails resolve: %v", c, kind, err)
			}
		}
		// Every city's roster innkeeper backs the tavern screen.
		tavern, _ := cat.NPCForService(c, "tavern")
		if tavern.ID != "tavern_keeper_"+c {
			t.Errorf("%s tavern spec id = %q", c, tavern.ID)
		}
		if _, ok := cat.NPCByID[tavern.ID]; !ok {
			t.Errorf("%s tavern spec %q should come from the roster catalog", c, tavern.ID)
		}
	}
	// Roster-provided facility services (present in the trimmed roster).
	for _, tc := range []struct{ city, kind, wantID string }{
		{"alderbury", "market", "merchant_alderbury"},
		{"bruges", "travel", "coachman_bruges"},
		{"winchester", "chapel", "bishop_winchester"},
		{"winchester", "quests", "noble_winchester"},
	} {
		spec, ok := cat.NPCForService(tc.city, tc.kind)
		if !ok || spec.ID != tc.wantID {
			t.Errorf("roster-provided %s/%s = %q ok=%v, want %q", tc.city, tc.kind, spec.ID, ok, tc.wantID)
		}
		if _, ok := cat.NPCByID[spec.ID]; !ok {
			t.Errorf("roster-provided %s/%s id %q not in NPCByID", tc.city, tc.kind, spec.ID)
		}
	}
	// Fallback-provided facility services still supply identity/dialogue/avatar.
	for _, tc := range []struct{ city, kind string }{
		{"eisenberg", "market"},
		{"eisenberg", "chapel"},
		{"eisenberg", "quests"},
		{"alderbury", "chapel"},
		{"bruges", "market"},
		{"bruges", "quests"},
		{"winchester", "market"},
		{"winchester", "travel"},
	} {
		spec, ok := cat.NPCForService(tc.city, tc.kind)
		if !ok {
			t.Errorf("fallback %s/%s missing", tc.city, tc.kind)
			continue
		}
		if _, inCatalog := cat.NPCByID[spec.ID]; inCatalog {
			// e.g. winchester travel fallback ID coachman_winchester is not in roster anymore.
			t.Errorf("fallback %s/%s unexpectedly resolved to roster id %q", tc.city, tc.kind, spec.ID)
		}
		if spec.CityID != tc.city || !spec.HasService(tc.kind) {
			t.Errorf("fallback %s/%s identity mismatch: %+v", tc.city, tc.kind, spec)
		}
	}
	if _, ok := FacilityNpcSpec("alderbury", "unknown"); ok {
		t.Error("unknown facility kind should not resolve")
	}
}

func TestNpcTrimScheduleAndDialogueSets(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	k := cat.NPCByID["tavern_keeper_eisenberg"]
	// Day schedule base placement vs night moved placement.
	dayP, dayAnim := NpcPlacementAt(k, 10*60)
	nightP, _ := NpcPlacementAt(k, 22*60)
	if dayP.X == nil || nightP.X == nil || *dayP.X != 10 || *nightP.X != 11 || dayAnim != "work" {
		t.Fatalf("tavern schedule placements = day %+v / night %+v anim=%q", dayP, nightP, dayAnim)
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
	// Fisher night overlay pulls up a hood.
	fisher := cat.NPCByID["fisher_bruges"]
	frFisher, err := ResolveNpcSpec(fisher)
	if err != nil {
		t.Fatal(err)
	}
	if dayAv := NpcAvatarAt(frFisher.Avatar, fisher, 10*60); dayAv.Headgear == "ranger_hood" {
		t.Fatalf("fisher day headgear should not be ranger_hood: %+v", dayAv)
	}
	if nightAv := NpcAvatarAt(frFisher.Avatar, fisher, 22*60); nightAv.Headgear != "ranger_hood" {
		t.Fatalf("fisher night headgear = %q, want ranger_hood", nightAv.Headgear)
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
	// Every roster NPC keeps a non-empty day and night dialogue set.
	for _, n := range cat.RosterNPCs {
		day := NpcDialoguesAt(n, 10*60)
		night := NpcDialoguesAt(n, 22*60)
		if len(day) == 0 || len(night) == 0 {
			t.Errorf("%s dialogue sets empty day=%d night=%d", n.ID, len(day), len(night))
		}
		for _, lines := range [][]LocalizedText{day, night} {
			for _, l := range lines {
				if l.KO == "" || l.EN == "" {
					t.Errorf("%s has non-localized dialogue line: %+v", n.ID, l)
				}
			}
		}
	}
}
