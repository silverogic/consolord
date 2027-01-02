package game

import (
	"path/filepath"
	"testing"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/i18n"
)

var npcTrimCities = []string{"alderbury", "eisenberg", "bruges", "winchester"}

func loadZoneForTest(t *testing.T, eng *Engine, cityID string, zone ZoneType) {
	t.Helper()
	eng.CityID = cityID
	eng.Zone = zone
	eng.Screen = ScreenExplore
	eng.LoadCurrentMap()
}

func loadCityZoneAt(t *testing.T, eng *Engine, cityID string, zone ZoneType, minutes int) {
	t.Helper()
	eng.CityID = cityID
	eng.Zone = zone
	eng.Screen = ScreenExplore
	eng.DayMinutes = minutes
	eng.Time = timeOfDayFromMinutes(minutes)
	eng.LoadCurrentMap()
}

func npcStandTileFor(eng *Engine, st NPCState) (int, int, bool) {
	if eng == nil || eng.Map == nil {
		return 0, 0, false
	}
	px, py := eng.Map.PlayerX, eng.Map.PlayerY
	defer func() { eng.Map.PlayerX, eng.Map.PlayerY = px, py }()
	for _, d := range [][2]int{{0, 1}, {-1, 0}, {1, 0}, {0, -1}} {
		tx, ty := st.TileX+d[0], st.TileY+d[1]
		if ty < 0 || ty >= eng.Map.Height || tx < 0 || tx >= len(eng.Map.Tiles[ty]) {
			continue
		}
		ch := eng.Map.Tiles[ty][tx]
		if isSolidTileInZone(ch, eng.Zone) || eng.isBlockedByBuildingWall(tx, ty) {
			continue
		}
		if facilitySymbolAt(ch, eng.Zone) != 0 {
			continue
		}
		if _, occupied := eng.npcAt(tx, ty); occupied {
			continue
		}
		eng.Map.PlayerX, eng.Map.PlayerY = tx, ty
		inter := eng.ResolveExploreInteraction()
		eng.Map.PlayerX, eng.Map.PlayerY = px, py
		if inter.Kind == InteractionNPC && inter.NPC.ID == st.ID {
			return tx, ty, true
		}
	}
	return 0, 0, false
}

func TestNpcTrimRosterPlacementsWalkableCountsAndNonBlocking(t *testing.T) {
	eng := newTestEngine(t, "knight")
	cat := eng.Cat
	if len(cat.RosterNPCs) != 12 {
		t.Fatalf("roster count = %d, want 12", len(cat.RosterNPCs))
	}
	seenIDs := map[string]bool{}
	for _, city := range npcTrimCities {
		for _, minutes := range []int{10 * 60, 22 * 60} {
			loadCityZoneAt(t, eng, city, ZoneTown, minutes)
			townStates := eng.NPCStatesInCurrentZone()
			if len(townStates) != 2 {
				t.Errorf("%s town at %d min has %d roster NPCs, want 2", city, minutes, len(townStates))
			}
			townTiles := map[[2]int]string{}
			for _, st := range townStates {
				seenIDs[st.ID] = true
				if other, dup := townTiles[[2]int{st.TileX, st.TileY}]; dup {
					t.Errorf("%s town %s and %s overlap at (%d,%d)", city, st.ID, other, st.TileX, st.TileY)
				}
				townTiles[[2]int{st.TileX, st.TileY}] = st.ID
			}

			loadCityZoneAt(t, eng, city, ZoneTavern, minutes)
			tavStates := eng.NPCStatesInCurrentZone()
			if len(tavStates) != 1 {
				t.Errorf("%s tavern at %d min has %d roster NPCs, want 1", city, minutes, len(tavStates))
			}
			for _, st := range tavStates {
				seenIDs[st.ID] = true
			}
		}

		// Verify every placement (base + schedule, town + tavern) is walkable,
		// inside bounds, off facility/legacy-N/spawn tiles, and yields at least
		// two walkable orthogonal neighbours (never seals a one-tile corridor).
		for _, zone := range []ZoneType{ZoneTown, ZoneTavern} {
			loadZoneForTest(t, eng, city, zone)
			for _, spec := range cat.NPCsByCity[city] {
				if spec.RoleKey == "" {
					continue // legacy N-tile NPC
				}
				for _, minute := range []int{10 * 60, 22 * 60} {
					p, _ := data.NpcPlacementAt(spec, minute)
					if p.X == nil || p.Y == nil {
						t.Errorf("%s has no explicit placement", spec.ID)
						continue
					}
					pz := npcPlacementZone(p, spec)
					if pz != zone {
						continue
					}
					x, y := *p.X, *p.Y
					if y < 0 || y >= eng.Map.Height || x < 0 || x >= len(eng.Map.Tiles[y]) {
						t.Errorf("%s placement (%d,%d) out of bounds for %s/%s", spec.ID, x, y, city, zone)
						continue
					}
					ch := eng.Map.Tiles[y][x]
					if isSolidTileInZone(ch, zone) {
						t.Errorf("%s placement (%d,%d) on solid tile %q in %s/%s (minute %d)", spec.ID, x, y, ch, city, zone, minute)
					}
					if zone == ZoneTown && eng.isBlockedByBuildingWall(x, y) {
						t.Errorf("%s placement (%d,%d) blocked by building wall in %s", spec.ID, x, y, city)
					}
					if facilitySymbolAt(ch, zone) != 0 || ch == '@' {
						t.Errorf("%s placement (%d,%d) sits on facility/spawn tile %q in %s/%s", spec.ID, x, y, ch, city, zone)
					}
					if zone == ZoneTown && x == eng.Map.PlayerX && y == eng.Map.PlayerY {
						t.Errorf("%s placement (%d,%d) overlaps player spawn in %s", spec.ID, x, y, city)
					}
					walkNeighbors := 0
					for _, d := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
						nx, ny := x+d[0], y+d[1]
						if ny < 0 || ny >= eng.Map.Height || nx < 0 || nx >= len(eng.Map.Tiles[ny]) {
							continue
						}
						if !isSolidTileInZone(eng.Map.Tiles[ny][nx], zone) && !(zone == ZoneTown && eng.isBlockedByBuildingWall(nx, ny)) {
							walkNeighbors++
						}
					}
					if walkNeighbors < 2 {
						t.Errorf("%s placement (%d,%d) has only %d walkable neighbours in %s/%s", spec.ID, x, y, walkNeighbors, city, zone)
					}
				}
			}
		}

		// Route safety: all town facility entrances stay reachable from spawn
		// without stepping onto roster NPC tiles (day and night).
		for _, minutes := range []int{10 * 60, 22 * 60} {
			loadCityZoneAt(t, eng, city, ZoneTown, minutes)
			blocked := map[[2]int]bool{}
			for _, st := range eng.NPCStatesInCurrentZone() {
				blocked[[2]int{st.TileX, st.TileY}] = true
			}
			start := [2]int{eng.Map.PlayerX, eng.Map.PlayerY}
			seen := map[[2]int]bool{start: true}
			queue := [][2]int{start}
			for len(queue) > 0 {
				cur := queue[0]
				queue = queue[1:]
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := cur[0]+d[0], cur[1]+d[1]
					if ny < 0 || ny >= eng.Map.Height || nx < 0 || nx >= len(eng.Map.Tiles[ny]) {
						continue
					}
					if seen[[2]int{nx, ny}] || blocked[[2]int{nx, ny}] {
						continue
					}
					ch := eng.Map.Tiles[ny][nx]
					if isSolidTileInZone(ch, ZoneTown) || eng.isBlockedByBuildingWall(nx, ny) {
						continue
					}
					seen[[2]int{nx, ny}] = true
					queue = append(queue, [2]int{nx, ny})
				}
			}
			for sym, label := range map[rune]string{'T': "tavern", 'A': "chapel", 'M': "market", 'B': "board", '>': "gate"} {
				reachable := false
				for y := 0; y < eng.Map.Height && !reachable; y++ {
					for x := 0; x < len(eng.Map.Tiles[y]); x++ {
						if eng.Map.Tiles[y][x] != sym {
							continue
						}
						for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
							if seen[[2]int{x + d[0], y + d[1]}] {
								reachable = true
								break
							}
						}
					}
				}
				if !reachable {
					t.Errorf("%s %s facility %q unreachable from spawn with NPCs blocking at %d min", city, label, string(sym), minutes)
				}
			}
		}
	}
	if len(seenIDs) != 12 {
		t.Errorf("distinct roster NPCs seen across zones = %d, want 12", len(seenIDs))
	}
}

func TestNpcTrimStatesSchedulesPatrolAndSaveCompat(t *testing.T) {
	eng := newTestEngine(t, "knight")
	eng.CityID = "eisenberg"
	eng.Zone = ZoneTown
	eng.DayMinutes = 10 * 60
	eng.Time = timeOfDayFromMinutes(eng.DayMinutes)
	eng.LoadCurrentMap()

	states := eng.NPCStatesInCurrentZone()
	if len(states) != 2 {
		t.Fatalf("eisenberg town roster states = %d, want 2", len(states))
	}
	byID := map[string]NPCState{}
	for _, st := range states {
		byID[st.ID] = st
	}
	guard, ok := byID["town_guard_eisenberg"]
	if !ok {
		t.Fatal("town_guard_eisenberg missing from eisenberg town states")
	}
	if guard.TileX != 35 || guard.TileY != 12 || len(guard.Patrol) < 4 {
		t.Fatalf("day guard state unexpected: %+v", guard)
	}
	// Patrol loops deterministically over the 4 waypoints.
	pos := [][2]int{{guard.TileX, guard.TileY}}
	for i := 0; i < len(guard.Patrol); i++ {
		evs := eng.StepNPCs()
		found := false
		for _, ev := range evs {
			if ev.NPCID == "town_guard_eisenberg" {
				found = true
				pos = append(pos, [2]int{ev.ToX, ev.ToY})
			}
		}
		if !found {
			t.Fatalf("step %d: guard patrol produced no move event (states=%+v)", i, eng.NPCStates["town_guard_eisenberg"])
		}
	}
	if pos[len(pos)-1] != pos[0] {
		t.Fatalf("guard patrol did not loop back: %v", pos)
	}

	// Night schedule relocates the guard, blacksmith, and tavern keeper, and
	// switches dialogue sets.
	eng.DayMinutes = 22 * 60
	eng.Time = timeOfDayFromMinutes(eng.DayMinutes)
	eng.SyncNPCStates()
	states = eng.NPCStatesInCurrentZone()
	byID = map[string]NPCState{}
	for _, st := range states {
		byID[st.ID] = st
	}
	if g := byID["town_guard_eisenberg"]; g.TileX != 48 || g.TileY != 12 || len(g.Patrol) != 0 {
		t.Errorf("night guard post = %+v, want (48,12) without patrol", g)
	}
	if b := byID["blacksmith_eisenberg"]; b.TileX != 18 || b.TileY != 10 {
		t.Errorf("night blacksmith post = (%d,%d), want (18,10)", b.TileX, b.TileY)
	}
	eng.Zone = ZoneTavern
	eng.LoadCurrentMap()
	tavStates := eng.NPCStatesInCurrentZone()
	if len(tavStates) != 1 || tavStates[0].ID != "tavern_keeper_eisenberg" || tavStates[0].TileX != 11 || tavStates[0].TileY != 2 {
		t.Errorf("night tavern keeper state = %+v", tavStates)
	}

	// Save compatibility: saves never store NPC runtime state, but loading
	// reconstructs roster states deterministically for the saved city/zone/time.
	eng.Zone = ZoneTown
	eng.LoadCurrentMap()
	path := filepath.Join(t.TempDir(), "save.json")
	if err := eng.SaveToFile(path); err != nil {
		t.Fatalf("SaveToFile: %v", err)
	}
	loaded := newTestEngine(t, "knight")
	if err := loaded.LoadFromFile(path); err != nil {
		t.Fatalf("LoadFromFile: %v", err)
	}
	if len(loaded.NPCStatesInCurrentZone()) != 2 {
		t.Fatalf("reloaded eisenberg town NPC states = %d, want 2", len(loaded.NPCStatesInCurrentZone()))
	}
	if loaded.DayMinutes != 22*60 {
		t.Fatalf("reloaded DayMinutes = %d, want 1320", loaded.DayMinutes)
	}
	if g, ok := loaded.NPCStates["town_guard_eisenberg"]; !ok || g.TileX != 48 || g.TileY != 12 {
		t.Fatalf("reloaded night guard state = %+v ok=%v, want (48,12)", g, ok)
	}
}

func TestNpcTrimTalkInteractionAllTwelveNPCsDayAndNight(t *testing.T) {
	eng := newTestEngine(t, "knight")
	cat := eng.Cat
	for _, spec := range cat.RosterNPCs {
		zone := ZoneType(spec.Zone)
		if zone == "" {
			zone = ZoneTown
		}
		for _, minutes := range []int{10 * 60, 22 * 60} {
			loadCityZoneAt(t, eng, spec.CityID, zone, minutes)
			st, ok := eng.NPCStates[spec.ID]
			if !ok {
				t.Fatalf("%s missing runtime state at %d min in %s/%s", spec.ID, minutes, spec.CityID, zone)
			}
			sx, sy, ok := npcStandTileFor(eng, st)
			if !ok {
				t.Fatalf("%s has no reachable stand tile that selects it as talk target at %d min", spec.ID, minutes)
			}
			eng.Map.PlayerX, eng.Map.PlayerY = sx, sy
			eng.Screen = ScreenExplore
			inter := eng.ResolveExploreInteraction()
			if inter.Kind != InteractionNPC || inter.NPC.ID != spec.ID {
				t.Fatalf("%s at %d min: resolved interaction = %+v", spec.ID, minutes, inter)
			}
			if !eng.InteractExplore() {
				t.Fatalf("%s at %d min: InteractExplore returned false", spec.ID, minutes)
			}
			if eng.Screen != ScreenDialogue || eng.ActiveNPCID != spec.ID {
				t.Fatalf("%s at %d min: InteractExplore -> screen=%s active=%q", spec.ID, minutes, eng.Screen, eng.ActiveNPCID)
			}
			npc, ok := eng.CurrentNPC()
			if !ok || npc.ID != spec.ID {
				t.Fatalf("%s at %d min: CurrentNPC = %+v ok=%v", spec.ID, minutes, npc, ok)
			}
			lines := eng.CurrentDialogues()
			wantLines := data.NpcDialoguesAt(spec, minutes)
			if len(lines) == 0 || len(lines) != len(wantLines) || lines[0] != wantLines[0] {
				t.Fatalf("%s at %d min: dialogue lines mismatch: got %v want %v", spec.ID, minutes, lines, wantLines)
			}
			for _, langLines := range lines {
				if langLines.KO == "" || langLines.EN == "" {
					t.Fatalf("%s at %d min: non-localized dialogue line %+v", spec.ID, minutes, langLines)
				}
			}
			if spec.Name.Get(i18n.LangKO) == "" || spec.Name.Get(i18n.LangEN) == "" || spec.Role.Get(i18n.LangKO) == "" || spec.Role.Get(i18n.LangEN) == "" {
				t.Fatalf("%s missing localized name/role", spec.ID)
			}

			// Movement is locked while dialogue is open.
			px, py := eng.Map.PlayerX, eng.Map.PlayerY
			eng.Move(1, 0)
			eng.Move(0, 1)
			if eng.Map.PlayerX != px || eng.Map.PlayerY != py {
				t.Fatalf("%s: player moved during dialogue", spec.ID)
			}

			if minutes == 10*60 {
				// Advance through every line with E/Space/Enter (engine call);
				// the final advance closes cleanly back to explore.
				for i := 1; i < len(lines); i++ {
					eng.AdvanceDialogue()
					if eng.Screen != ScreenDialogue || eng.DialogueIdx != i {
						t.Fatalf("%s advance %d -> screen=%s idx=%d", spec.ID, i, eng.Screen, eng.DialogueIdx)
					}
				}
				eng.AdvanceDialogue()
				if eng.Screen != ScreenExplore || eng.ActiveNPCID != "" || eng.DialogueIdx != 0 {
					t.Fatalf("%s dialogue did not close cleanly: screen=%s active=%q idx=%d", spec.ID, eng.Screen, eng.ActiveNPCID, eng.DialogueIdx)
				}
			} else {
				// ESC path closes cleanly too.
				eng.CloseDialogue()
				if eng.Screen != ScreenExplore || eng.ActiveNPCID != "" || eng.DialogueIdx != 0 {
					t.Fatalf("%s ESC close failed: screen=%s active=%q idx=%d", spec.ID, eng.Screen, eng.ActiveNPCID, eng.DialogueIdx)
				}
			}
		}
	}
}

func TestNpcTrimInteractionReachPriorityAndSeat(t *testing.T) {
	eng := newTestEngine(t, "knight")

	// Tavern keeper sits inside the U-shaped counter (south K row blocked,
	// north open). The player approaches from the south: the counter tile is
	// adjacent, yet talk across the one-tile counter gap (2 tiles to the NPC)
	// still wins over the adjacent counter facility.
	loadCityZoneAt(t, eng, "alderbury", ZoneTavern, 10*60)
	keeper := eng.NPCStates["tavern_keeper_alderbury"]
	if keeper.TileX != 10 || keeper.TileY != 2 {
		t.Fatalf("day keeper state = %+v", keeper)
	}
	eng.Map.PlayerX, eng.Map.PlayerY = 10, 4
	if got := eng.AdjacentFacility(); got != 'K' {
		t.Fatalf("AdjacentFacility at (10,4) = %q, want K (south counter arm)", string(got))
	}
	if got := eng.NearbyFacility(); got != 'K' {
		t.Fatalf("NearbyFacility at (10,4) = %q, want K (counter)", string(got))
	}
	if inter := eng.ResolveExploreInteraction(); inter.Kind != InteractionNPC || inter.NPC.ID != "tavern_keeper_alderbury" {
		t.Fatalf("priority at (10,4) = %+v, want NPC keeper over adjacent counter", inter)
	}
	if !eng.InteractExplore() || eng.Screen != ScreenDialogue || eng.ActiveNPCID != "tavern_keeper_alderbury" {
		t.Fatalf("InteractExplore near keeper failed: screen=%s active=%q", eng.Screen, eng.ActiveNPCID)
	}
	eng.CloseDialogue()

	// Beside the west counter arm at (9,4): adjacent K, keeper still 2 tiles
	// away — NPC talk again wins.
	eng.Map.PlayerX, eng.Map.PlayerY = 9, 4
	if got := eng.AdjacentFacility(); got != 'K' {
		t.Fatalf("AdjacentFacility at (9,4) = %q, want K", string(got))
	}
	if inter := eng.ResolveExploreInteraction(); inter.Kind != InteractionNPC || inter.NPC.ID != "tavern_keeper_alderbury" {
		t.Fatalf("priority at (9,4) = %+v, want NPC keeper over adjacent counter", inter)
	}
	if !eng.InteractExplore() || eng.Screen != ScreenDialogue || eng.ActiveNPCID != "tavern_keeper_alderbury" {
		t.Fatalf("InteractExplore at (9,4) -> screen=%s active=%q, want keeper dialogue", eng.Screen, eng.ActiveNPCID)
	}
	eng.CloseDialogue()

	// Away from the keeper (>2 tiles) the adjacent counter still opens the
	// tavern facility screen.
	eng.Map.PlayerX, eng.Map.PlayerY = 13, 2
	if npc, ok := eng.NearbyNPC(); ok {
		t.Fatalf("NearbyNPC at (13,2) = %q, want none", npc.ID)
	}
	if got := eng.AdjacentFacility(); got != 'K' {
		t.Fatalf("AdjacentFacility at (13,2) = %q, want K", string(got))
	}
	if inter := eng.ResolveExploreInteraction(); inter.Kind != InteractionFacility || inter.Facility != 'K' {
		t.Fatalf("priority at (13,2) = %+v, want adjacent facility K", inter)
	}
	if !eng.InteractExplore() || eng.Screen != ScreenTavern || eng.ActiveNPCID != "" {
		t.Fatalf("InteractExplore at adjacent counter -> screen=%s active=%q, want ScreenTavern", eng.Screen, eng.ActiveNPCID)
	}

	// Seat fallback: no facility/NPC -> seat wins in the UI; sitting disables
	// NPC dialogue resolution entirely.
	eng.Screen = ScreenExplore
	eng.Map.PlayerX, eng.Map.PlayerY = 4, 6
	if inter := eng.ResolveExploreInteraction(); inter.Kind != InteractionNone {
		t.Fatalf("ResolveExploreInteraction at open seat = %+v, want None", inter)
	}
	if eng.InteractExplore() {
		t.Fatal("InteractExplore should defer to seating when no facility/NPC")
	}
	if seat, ok := eng.NearbySeat("up"); !ok || seat.ID != "tavern:4,5" {
		t.Fatalf("NearbySeat(up) = %+v ok=%v", seat, ok)
	}
	if !eng.Sit("tavern:4,5") {
		t.Fatal("Sit failed")
	}
	if inter := eng.ResolveExploreInteraction(); inter.Kind != InteractionNone {
		t.Fatalf("seated ResolveExploreInteraction = %+v, want None", inter)
	}
	if _, ok := eng.NearbyNPC(); ok {
		t.Fatal("NearbyNPC should be false while seated")
	}
	eng.StandUp()

	// Proximity range boundaries: 2 tiles talks, 3 tiles does not.
	loadCityZoneAt(t, eng, "alderbury", ZoneTown, 10*60)
	eng.Map.PlayerX, eng.Map.PlayerY = 22, 11
	merchant, ok := eng.NearbyNPC()
	if !ok || merchant.ID != "merchant_alderbury" {
		t.Fatalf("NearbyNPC 2 tiles from merchant = %q ok=%v", merchant.ID, ok)
	}
	if inter := eng.ResolveExploreInteraction(); inter.Kind != InteractionNPC || inter.NPC.ID != "merchant_alderbury" {
		t.Fatalf("ResolveExploreInteraction 2 tiles from merchant = %+v", inter)
	}
	eng.Map.PlayerX, eng.Map.PlayerY = 21, 11
	if npc, ok := eng.NearbyNPC(); ok {
		t.Fatalf("NearbyNPC 3 tiles from merchant returned %q, want none", npc.ID)
	}
	if inter := eng.ResolveExploreInteraction(); inter.Kind != InteractionNone {
		t.Fatalf("ResolveExploreInteraction 3 tiles away = %+v, want None", inter)
	}

	// Adjacent town door still works when no roster NPC is within talk range.
	loadCityZoneAt(t, eng, "alderbury", ZoneTown, 10*60)
	eng.Map.PlayerX, eng.Map.PlayerY = 17, 8 // adjacent to T(16,8)
	if got := eng.AdjacentFacility(); got != 'T' {
		t.Fatalf("AdjacentFacility near tavern door = %q, want T", string(got))
	}
	if inter := eng.ResolveExploreInteraction(); inter.Kind != InteractionFacility || inter.Facility != 'T' {
		t.Fatalf("ResolveExploreInteraction near tavern door = %+v, want facility T", inter)
	}
}

func TestNpcTrimTalkAcrossSolidCounterTile(t *testing.T) {
	eng := newTestEngine(t, "knight")
	loadCityZoneAt(t, eng, "alderbury", ZoneTavern, 10*60)
	keeper, ok := eng.NPCStates["tavern_keeper_alderbury"]
	if !ok || keeper.TileX != 10 || keeper.TileY != 2 {
		t.Fatalf("keeper state = %+v ok=%v", keeper, ok)
	}
	// Synthetic counter layout: NPC north/inside at (10,2), solid counter tile
	// at (10,3), player south at (10,4) => 2 tiles apart across one counter.
	rows := make([][]rune, 8)
	base := make([][]rune, 8)
	for y := range rows {
		rows[y] = make([]rune, 14)
		base[y] = make([]rune, 14)
		for x := range rows[y] {
			rows[y][x] = '.'
			base[y][x] = '.'
		}
	}
	rows[3][10] = 'K'
	base[3][10] = 'K'
	eng.Map = &TileMap{Width: 14, Height: 8, Tiles: rows, BaseTiles: base, PlayerX: 10, PlayerY: 4}

	// 1. NearbyNPC still finds the keeper across the counter (Chebyshev 2).
	npc, ok := eng.NearbyNPC()
	if !ok || npc.ID != "tavern_keeper_alderbury" {
		t.Fatalf("NearbyNPC across counter = %q ok=%v", npc.ID, ok)
	}
	// 2. The counter is adjacent, but NPC priority resolves to conversation.
	if got := eng.AdjacentFacility(); got != 'K' {
		t.Fatalf("AdjacentFacility across counter = %q, want K", string(got))
	}
	inter := eng.ResolveExploreInteraction()
	if inter.Kind != InteractionNPC || inter.NPC.ID != "tavern_keeper_alderbury" {
		t.Fatalf("ResolveExploreInteraction across counter = %+v, want NPC keeper", inter)
	}
	// 3. Engine.Interact (legacy [E] path) opens NPC dialogue, not ScreenTavern.
	eng.Interact()
	if eng.Screen != ScreenDialogue || eng.ActiveNPCID != "tavern_keeper_alderbury" {
		t.Fatalf("Interact across counter -> screen=%s active=%q, want keeper dialogue", eng.Screen, eng.ActiveNPCID)
	}
	// 4. Movement stays locked while the dialogue is open and ESC/Close closes.
	px, py := eng.Map.PlayerX, eng.Map.PlayerY
	eng.Move(0, -1)
	eng.Move(1, 0)
	if eng.Map.PlayerX != px || eng.Map.PlayerY != py {
		t.Fatalf("player moved during across-counter dialogue: (%d,%d) -> (%d,%d)", px, py, eng.Map.PlayerX, eng.Map.PlayerY)
	}
	eng.CloseDialogue()
	if eng.Screen != ScreenExplore || eng.ActiveNPCID != "" {
		t.Fatalf("CloseDialogue -> screen=%s active=%q", eng.Screen, eng.ActiveNPCID)
	}
	// 5. Moving one tile farther (3 tiles from the NPC) falls back to counter K.
	eng.Map.PlayerX, eng.Map.PlayerY = 10, 5
	if npc, ok := eng.NearbyNPC(); ok {
		t.Fatalf("NearbyNPC 3 tiles away returned %q, want none", npc.ID)
	}
	inter = eng.ResolveExploreInteraction()
	if inter.Kind != InteractionFacility || inter.Facility != 'K' {
		t.Fatalf("fallback at 3 tiles = %+v, want facility K", inter)
	}
}
