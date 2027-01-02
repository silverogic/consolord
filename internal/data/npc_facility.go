package data

// Facility NPC linking (P1-3 + P2-3): facility screens (tavern, market, chapel,
// board, travel) look up a data-driven NpcSpec by service kind instead of
// hardcoding static portraits and strings. Town/roster NPCs defined in
// npc_roster.yaml take precedence when they declare the matching service;
// otherwise a canonical facility spec built from an approved role preset is
// returned, and the legacy static PNG/i18n remains the final fallback.

// npcCityDisplayNames provides stable bilingual city labels for generated
// facility NPC role text. Lookup only (no iteration).
var npcCityDisplayNames = map[string]LocalizedText{
	"alderbury":  {KO: "알더베리", EN: "Alderbury"},
	"eisenberg":  {KO: "아이젠베르크", EN: "Eisenberg"},
	"bruges":     {KO: "브뤼허", EN: "Bruges"},
	"winchester": {KO: "윈체스터", EN: "Winchester"},
}

func cityRoles(cityID string) (LocalizedText, string, string) {
	city := npcCityDisplayNames[cityID]
	ko, en := "여행자", "Traveler"
	if city.KO != "" {
		ko, en = city.KO, city.EN
	}
	return city, ko, en
}

func presetAvatar(name string) AvatarSpec {
	if preset, ok := LookupNpcPreset(name); ok {
		return preset.Avatar
	}
	return AvatarSpec{}
}

// TavernKeeperSpec returns the canonical tavern keeper NpcSpec for a city.
// Appearance is fixed by the approved P0 tavern_keeper preset (broad build,
// full brown beard, beige tavern_overalls); only the identity/role text varies
// per city. No PortraitID is set so the generated bust portrait is used.
func TavernKeeperSpec(cityID string) NpcSpec {
	_, ko, en := cityRoles(cityID)
	spec := NpcSpec{
		ID:       "tavern_keeper_" + cityID,
		CityID:   cityID,
		Zone:     "tavern",
		RoleKey:  "tavern_keeper",
		Preset:   "tavern_keeper",
		Seed:     424242,
		Name:     LocalizedText{KO: "여관 주인", EN: "Innkeeper"},
		Role:     LocalizedText{KO: ko + " 여관 주인", EN: en + " Innkeeper"},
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
	spec.Avatar = presetAvatar("tavern_keeper")
	return spec
}

// MerchantSpec returns the canonical market merchant service NPC for a city.
func MerchantSpec(cityID string) NpcSpec {
	_, ko, en := cityRoles(cityID)
	x, y := 25, 9
	return NpcSpec{
		ID:      "merchant_" + cityID,
		CityID:  cityID,
		Zone:    "town",
		RoleKey: "merchant",
		Preset:  "merchant",
		Name:    LocalizedText{KO: "상인", EN: "Merchant"},
		Role:    LocalizedText{KO: ko + " 시장 상인", EN: en + " Market Merchant"},
		Avatar:  presetAvatar("merchant"),
		Placement: NpcPlacement{
			Zone: "town", X: &x, Y: &y,
		},
		Facing:   "left",
		IdleAnim: "trade",
		Services: []NpcService{{Kind: "market"}, {Kind: "shop"}},
		Portrait: NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
		Dialogues: []LocalizedText{
			{KO: "어서 오세요! 오늘 시장 물가는 아주 좋습니다.", EN: "Welcome! Today's market prices are looking fine."},
			{KO: ko + "의 특산품과 필요한 장비를 둘러보세요.", EN: "Browse " + en + "'s specialties and the gear you need."},
		},
		DialogueSets: map[string][]LocalizedText{
			"night": {
				{KO: "시장은 문을 닫았지만 필요한 이야기는 아직 나눌 수 있지요.", EN: "The stalls are closed, but I can still share a word or two."},
			},
		},
	}
}

// ChapelServiceSpec returns the chapel service NPC for a city. Winchester uses
// the approved P0 bishop preset (matching the static npc_bishop fallback);
// other cities use the priest preset.
func ChapelServiceSpec(cityID string) NpcSpec {
	_, ko, en := cityRoles(cityID)
	x, y := 39, 9
	if cityID == "winchester" {
		return NpcSpec{
			ID:         "bishop_winchester",
			CityID:     cityID,
			Zone:       "town",
			RoleKey:    "bishop",
			Preset:     "bishop",
			Seed:       515151,
			Name:       LocalizedText{KO: "주교 세베리누스", EN: "Bishop Severinus"},
			Role:       LocalizedText{KO: ko + " 대성당 주교", EN: "Bishop of " + en + " Cathedral"},
			Avatar:     presetAvatar("bishop"),
			Placement:  NpcPlacement{Zone: "town", X: &x, Y: &y},
			Facing:     "left",
			IdleAnim:   "preach",
			Services:   []NpcService{{Kind: "chapel"}},
			PortraitID: "npc_bishop",
			Portrait:   NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
			Dialogues: []LocalizedText{
				{KO: "빛이 그대의 길을 비추기를, 여행자여. 이 성당은 언제나 열려 있네.", EN: "May the light guide your path, traveler. This cathedral is always open to you."},
				{KO: "긴 여정에 지쳤거든 제단 앞에서 기도하거나 봉헌으로 축복을 받게.", EN: "When the road wearies you, pray at the altar or offer alms for a blessing."},
			},
			DialogueSets: map[string][]LocalizedText{
				"night": {
					{KO: "밤의 성당에도 촛불은 꺼지지 않으니 마음 편히 머물게.", EN: "The candles of the cathedral stay lit through the night; rest here in peace."},
				},
			},
		}
	}
	return NpcSpec{
		ID:        "priest_" + cityID,
		CityID:    cityID,
		Zone:      "town",
		RoleKey:   "priest",
		Preset:    "priest",
		Name:      LocalizedText{KO: "사제", EN: "Priest"},
		Role:      LocalizedText{KO: ko + " 예배당 사제", EN: en + " Chapel Priest"},
		Avatar:    presetAvatar("priest"),
		Placement: NpcPlacement{Zone: "town", X: &x, Y: &y},
		Facing:    "left",
		IdleAnim:  "preach",
		Services:  []NpcService{{Kind: "chapel"}},
		Portrait:  NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
		Dialogues: []LocalizedText{
			{KO: "평안하시길, 여행자여. 예배당 문은 언제나 열려 있습니다.", EN: "Peace be with you, traveler. The chapel doors are always open."},
			{KO: "지친 몸과 마음을 강단 앞에서 쉬게 하소서.", EN: "Let your weary body and spirit rest before the pulpit."},
		},
		DialogueSets: map[string][]LocalizedText{
			"night": {
				{KO: "밤에도 기도와 축복의 등불은 꺼지지 않습니다.", EN: "Even at night, the lamps of prayer and blessing stay lit."},
			},
		},
	}
}

// QuestPatronSpec returns the quest board service NPC for a city (noble preset).
func QuestPatronSpec(cityID string) NpcSpec {
	_, ko, en := cityRoles(cityID)
	x, y := 34, 9
	return NpcSpec{
		ID:        "noble_" + cityID,
		CityID:    cityID,
		Zone:      "town",
		RoleKey:   "noble",
		Preset:    "noble",
		Name:      LocalizedText{KO: "원로 귀족", EN: "Guild Patron"},
		Role:      LocalizedText{KO: ko + " 의뢰 게시판 후원자", EN: en + " Quest Board Patron"},
		Avatar:    presetAvatar("noble"),
		Placement: NpcPlacement{Zone: "town", X: &x, Y: &y},
		Facing:    "left",
		IdleAnim:  "read",
		Services:  []NpcService{{Kind: "quests"}, {Kind: "dialogue"}},
		Portrait:  NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
		Dialogues: []LocalizedText{
			{KO: "의뢰 게시판을 살펴보게. " + ko + "에 필요한 일들이 걸려 있네.", EN: "Have a look at the quest board. " + en + " has work waiting."},
			{KO: "공을 세우면 명예와 보상이 함께 따를 걸세.", EN: "Render service and both honor and reward will follow."},
		},
		DialogueSets: map[string][]LocalizedText{
			"night": {
				{KO: "해가 진 뒤에는 게시판의 의뢰도 한가해 보이는군.", EN: "After sunset, even the quest board seems quieter."},
			},
		},
	}
}

// CoachmanSpec returns the travel service NPC for a city (coachman preset).
func CoachmanSpec(cityID string) NpcSpec {
	_, ko, en := cityRoles(cityID)
	x, y := 44, 11
	return NpcSpec{
		ID:        "coachman_" + cityID,
		CityID:    cityID,
		Zone:      "town",
		RoleKey:   "coachman",
		Preset:    "coachman",
		Name:      LocalizedText{KO: "마부", EN: "Coachman"},
		Role:      LocalizedText{KO: ko + " 역마차 마부", EN: en + " Coachman"},
		Avatar:    presetAvatar("coachman"),
		Placement: NpcPlacement{Zone: "town", X: &x, Y: &y},
		Facing:    "right",
		IdleAnim:  "idle",
		Services:  []NpcService{{Kind: "travel"}},
		Portrait:  NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
		Dialogues: []LocalizedText{
			{KO: "말들은 준비되어 있네. 성문 길을 따라 다음 마을로 갈 수 있지.", EN: "The horses are ready. Follow the gate road to the next town."},
			{KO: "동쪽 성문으로 나가면 황야와 이웃 마을로 이어지네.", EN: "Past the east gate lie the wilds and the roads to neighboring towns."},
		},
		DialogueSets: map[string][]LocalizedText{
			"night": {
				{KO: "밤길은 위험하니 성문이 열릴 때까지 기다리는 게 좋네.", EN: "Night roads are risky; wait for the gate to open at dawn."},
			},
		},
	}
}

// FacilityNpcSpec returns the canonical facility NPC definition for the given
// service kind. P2-3 covers tavern, market, chapel, quests and travel.
func FacilityNpcSpec(cityID, kind string) (NpcSpec, bool) {
	switch kind {
	case "tavern":
		return TavernKeeperSpec(cityID), true
	case "market":
		return MerchantSpec(cityID), true
	case "chapel":
		return ChapelServiceSpec(cityID), true
	case "quests":
		return QuestPatronSpec(cityID), true
	case "travel":
		return CoachmanSpec(cityID), true
	default:
		return NpcSpec{}, false
	}
}

// NPCForService resolves the NPC bound to a facility service in a city.
// Explicit roster entries that declare the service win over canonical
// defaults. The scan is order-deterministic (catalog slice order, no map
// iteration).
func (c *Catalog) NPCForService(cityID, kind string) (NpcSpec, bool) {
	if c != nil {
		// Prefer the new multi-NPC city roster first.
		for i := range c.NPCsByCity[cityID] {
			n := c.NPCsByCity[cityID][i]
			if n.HasService(kind) {
				return n, true
			}
		}
		// Legacy NPCDef entries (services optional) remain compatible.
		for i := range c.NPCs {
			n := c.NPCs[i]
			if n.HasService(kind) && (n.CityID == cityID || n.CityID == "") {
				return n, true
			}
		}
	}
	return FacilityNpcSpec(cityID, kind)
}
