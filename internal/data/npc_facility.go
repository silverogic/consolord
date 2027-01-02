package data

// Facility NPC linking (P1-3): facility screens (tavern, market, chapel, board,
// travel) look up a data-driven NpcSpec by service kind instead of hardcoding
// static portraits and strings. Town NPCs defined in npcs.yaml take precedence
// when they declare the matching service; otherwise a canonical facility spec
// built from an approved role preset is returned.

// npcCityDisplayNames provides stable bilingual city labels for generated
// facility NPC role text. Lookup only (no iteration).
var npcCityDisplayNames = map[string]LocalizedText{
	"alderbury":  {KO: "알더베리", EN: "Alderbury"},
	"eisenberg":  {KO: "아이젠베르크", EN: "Eisenberg"},
	"bruges":     {KO: "브뤼허", EN: "Bruges"},
	"winchester": {KO: "윈체스터", EN: "Winchester"},
}

// TavernKeeperSpec returns the canonical tavern keeper NpcSpec for a city.
// Appearance is fixed by the approved P0 tavern_keeper preset (broad build,
// full brown beard, beige tavern_overalls); only the identity/role text varies
// per city. No PortraitID is set so the generated bust portrait is used.
func TavernKeeperSpec(cityID string) NpcSpec {
	city := npcCityDisplayNames[cityID]
	roleKO, roleEN := "선술집 주인", "Tavern Keeper"
	if city.KO != "" {
		roleKO = city.KO + " 여관 주인"
		roleEN = city.EN + " Innkeeper"
	}
	spec := NpcSpec{
		ID:       "tavern_keeper_" + cityID,
		CityID:   cityID,
		Zone:     "tavern",
		RoleKey:  "tavern_keeper",
		Preset:   "tavern_keeper",
		Seed:     424242,
		Name:     LocalizedText{KO: "여관 주인", EN: "Innkeeper"},
		Role:     LocalizedText{KO: roleKO, EN: roleEN},
		Facing:   "down",
		IdleAnim: "work",
		Services: []NpcService{{Kind: "tavern"}},
		Portrait: NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
		Dialogues: []LocalizedText{
			{KO: "어서 오게! 갓 끓인 스튜와 시원한 에일이 준비돼 있지.", EN: "Welcome in! Hot stew and cold ale are ready for you."},
			{KO: "백조 여관에서 하룻밤 쉬면 체력과 기력이 온전히 회복되네.", EN: "A night at The White Swan restores your health and stamina in full."},
			{KO: "동쪽 숲으로 가기 전에 든든히 먹어 두게.", EN: "Eat well before you head out toward the eastern woods."},
		},
	}
	// Keep the explicit avatar mirrored from the approved preset so the spec is
	// self-describing (docs/tests can inspect spec.Avatar without resolving).
	if preset, ok := LookupNpcPreset("tavern_keeper"); ok {
		spec.Avatar = preset.Avatar
	}
	return spec
}

// FacilityNpcSpec returns the canonical facility NPC definition for the given
// service kind ("tavern" is implemented in P1; other services fall back to
// their legacy static portraits until role presets land).
func FacilityNpcSpec(cityID, kind string) (NpcSpec, bool) {
	switch kind {
	case "tavern":
		return TavernKeeperSpec(cityID), true
	default:
		return NpcSpec{}, false
	}
}

// NPCForService resolves the NPC bound to a facility service in a city.
// Explicit npcs.yaml entries that declare the service win over defaults.
// The scan is order-deterministic (catalog slice order, no map iteration).
func (c *Catalog) NPCForService(cityID, kind string) (NpcSpec, bool) {
	if c != nil {
		for i := range c.NPCs {
			n := c.NPCs[i]
			if n.HasService(kind) && (n.CityID == cityID || n.CityID == "") {
				return n, true
			}
		}
	}
	return FacilityNpcSpec(cityID, kind)
}
