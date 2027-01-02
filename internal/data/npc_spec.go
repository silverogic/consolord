package data

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// NpcGenVersion is bumped whenever preset definitions or resolver rules change
// intentionally, so seed-derived NPC appearances/digests are versioned.
const NpcGenVersion = 1

// NpcSpec extends the legacy NPCDef with deterministic appearance presets,
// placement/behaviour metadata, and interaction hooks. Existing npcs.yaml
// entries load unchanged because every new field is optional/omitempty and the
// legacy Avatar field is preserved as an explicit override.
type NpcSpec struct {
	ID      string        `yaml:"id" json:"id"`
	CityID  string        `yaml:"city_id,omitempty" json:"city_id,omitempty"`
	Zone    string        `yaml:"zone,omitempty" json:"zone,omitempty"`         // "town" | "tavern" | "chapel"
	RoleKey string        `yaml:"role_key,omitempty" json:"role_key,omitempty"` // "tavern_keeper", "bishop", ...
	Preset  string        `yaml:"preset,omitempty" json:"preset,omitempty"`     // optional explicit preset name
	Seed    uint64        `yaml:"seed,omitempty" json:"seed,omitempty"`         // 0 => derived from role/city/id
	Name    LocalizedText `yaml:"name" json:"name"`
	Role    LocalizedText `yaml:"role" json:"role"`

	// Appearance: explicit override. Existing YAML compatibility keeps AvatarSpec as-is.
	Avatar   AvatarSpec         `yaml:"avatar,omitempty" json:"avatar,omitempty"`
	Override *NpcAvatarOverride `yaml:"override,omitempty" json:"override,omitempty"`

	// Placement / behaviour
	Placement NpcPlacement       `yaml:"placement,omitempty" json:"placement,omitempty"`
	Facing    string             `yaml:"facing,omitempty" json:"facing,omitempty"`       // down/right/up/left
	IdleAnim  string             `yaml:"idle_anim,omitempty" json:"idle_anim,omitempty"` // idle/work/preach/...
	Schedule  []NpcScheduleEntry `yaml:"schedule,omitempty" json:"schedule,omitempty"`

	// Interaction
	Services     []NpcService               `yaml:"services,omitempty" json:"services,omitempty"`
	Dialogues    []LocalizedText            `yaml:"dialogues,omitempty" json:"dialogues,omitempty"`
	DialogueSets map[string][]LocalizedText `yaml:"dialogue_sets,omitempty" json:"dialogue_sets,omitempty"`
	Variants     []NpcVariant               `yaml:"variants,omitempty" json:"variants,omitempty"`

	// Portrait
	PortraitID string          `yaml:"portrait_id,omitempty" json:"portrait_id,omitempty"`
	Portrait   NpcPortraitSpec `yaml:"portrait,omitempty" json:"portrait,omitempty"`
}

// HasService reports whether the NPC exposes the given interaction service kind
// (tavern, market, chapel, quests, travel, shop, rumor, dialogue...).
func (s NpcSpec) HasService(kind string) bool {
	for _, svc := range s.Services {
		if svc.Kind == kind {
			return true
		}
	}
	return false
}

// ServiceRef returns the optional ref for the first matching service kind.
func (s NpcSpec) ServiceRef(kind string) string {
	for _, svc := range s.Services {
		if svc.Kind == kind {
			return svc.Ref
		}
	}
	return ""
}

// NpcAvatarOverride documents explicit overrides where "none"/"bald" is a meaningful value.
type NpcAvatarOverride struct {
	BodyType   *string `yaml:"body_type,omitempty" json:"body_type,omitempty"`
	Skin       *string `yaml:"skin,omitempty" json:"skin,omitempty"`
	HairStyle  *string `yaml:"hair_style,omitempty" json:"hair_style,omitempty"`
	HairColor  *string `yaml:"hair_color,omitempty" json:"hair_color,omitempty"`
	Beard      *string `yaml:"beard,omitempty" json:"beard,omitempty"`
	BeardColor *string `yaml:"beard_color,omitempty" json:"beard_color,omitempty"`
	Expression *string `yaml:"expression,omitempty" json:"expression,omitempty"`
	Eyewear    *string `yaml:"eyewear,omitempty" json:"eyewear,omitempty"`
	Outfit     *string `yaml:"outfit,omitempty" json:"outfit,omitempty"`
	Headgear   *string `yaml:"headgear,omitempty" json:"headgear,omitempty"`
	Back       *string `yaml:"back,omitempty" json:"back,omitempty"`
	Weapon     *string `yaml:"weapon,omitempty" json:"weapon,omitempty"`
}

type NpcPlacement struct {
	Zone         string     `yaml:"zone,omitempty" json:"zone,omitempty"`
	TileSymbol   string     `yaml:"tile_symbol,omitempty" json:"tile_symbol,omitempty"`
	X            *int       `yaml:"x,omitempty" json:"x,omitempty"`
	Y            *int       `yaml:"y,omitempty" json:"y,omitempty"`
	ElevationPx  int        `yaml:"elevation_px,omitempty" json:"elevation_px,omitempty"`
	PropID       string     `yaml:"prop_id,omitempty" json:"prop_id,omitempty"`
	Patrol       []NpcPoint `yaml:"patrol,omitempty" json:"patrol,omitempty"`
	WanderRadius int        `yaml:"wander_radius,omitempty" json:"wander_radius,omitempty"`
}

type NpcPoint struct {
	X int `yaml:"x" json:"x"`
	Y int `yaml:"y" json:"y"`
}

type NpcService struct {
	Kind string `yaml:"kind" json:"kind"` // dialogue/tavern/market/chapel/quests/travel/shop/rumor
	Ref  string `yaml:"ref,omitempty" json:"ref,omitempty"`
}

type NpcScheduleEntry struct {
	From          string             `yaml:"from" json:"from"`
	To            string             `yaml:"to" json:"to"`
	Placement     *NpcPlacement      `yaml:"placement,omitempty" json:"placement,omitempty"`
	AvatarOverlay *NpcAvatarOverride `yaml:"avatar_overlay,omitempty" json:"avatar_overlay,omitempty"`
	DialogueSet   string             `yaml:"dialogue_set,omitempty" json:"dialogue_set,omitempty"`
	IdleAnim      string             `yaml:"idle_anim,omitempty" json:"idle_anim,omitempty"`
}

type NpcVariant struct {
	When    string            `yaml:"when" json:"when"` // "time:night", "city:bruges", "quest:ready" ...
	Overlay NpcAvatarOverride `yaml:"overlay" json:"overlay"`
}

type NpcPortraitSpec struct {
	Mode       string `yaml:"mode,omitempty" json:"mode,omitempty"` // auto|static|rendered|none
	Scale      int    `yaml:"scale,omitempty" json:"scale,omitempty"`
	Crop       string `yaml:"crop,omitempty" json:"crop,omitempty"` // bust|full
	Background string `yaml:"background,omitempty" json:"background,omitempty"`
}

// ResolvedNpcSpec is the pure, deterministic output of ResolveNpcSpec.
type ResolvedNpcSpec struct {
	Spec          NpcSpec
	Avatar        AvatarSpec // Appearance() normalized, validated
	Seed          uint64     // effective seed (explicit or derived)
	Digest        string     // SHA-256 prefix of canonical avatar + seed + preset version
	PresetVersion int
}

// NpcPreset defines a fixed role appearance plus an optional ordered list of
// seed-varied fields. Only IDs supported by the renderer may be used (or IDs
// explicitly declared in npcPresetGapAssets until their assets land).
type NpcPreset struct {
	Name   string
	Avatar AvatarSpec
	Vary   []NpcVaryField
}

// NpcVaryField selects one option from a fixed, ordered slice using the seed stream.
type NpcVaryField struct {
	Field   string // "body_type", "skin", "hair_style", "hair_color", "beard", "beard_color", "expression", "eyewear", "outfit", "headgear", "back", "weapon"
	Options []string
}

// NpcPresets is the canonical, ordered P0 preset table. Fixed appearance
// presets leave Vary empty so seed/city/id changes never alter approved looks
// (only their derived seed and digest).
var NpcPresets = []NpcPreset{
	{
		// P0-2: tavern keeper / bartender (owner-approved appearance)
		Name: "tavern_keeper",
		Avatar: AvatarSpec{
			BodyType:   "broad",
			Skin:       "warm",
			HairStyle:  "short",
			HairColor:  "brown",
			Beard:      "full",
			BeardColor: "brown",
			Expression: "cheerful",
			Eyewear:    "none",
			Outfit:     "tavern_overalls",
			Headgear:   "none",
			Weapon:     "none",
		},
	},
	{
		// P0-3: cathedral bishop (owner-approved appearance)
		Name: "bishop",
		Avatar: AvatarSpec{
			BodyType:   "tall",
			Skin:       "light",
			HairStyle:  "short",
			HairColor:  "silver",
			Beard:      "long",
			BeardColor: "silver",
			Expression: "calm",
			Eyewear:    "none",
			Outfit:     "bishop_robe",
			Headgear:   "bishop_mitre",
			Weapon:     "none",
		},
	},
	{
		// General seed-varied villager preset using only existing assets.
		// Known P2 gap: miller_tunic has no matching bottom/shoes recipes yet.
		Name: "villager",
		Avatar: AvatarSpec{
			BodyType:   "balanced",
			Skin:       "warm",
			HairStyle:  "short",
			HairColor:  "brown",
			Beard:      "none",
			BeardColor: "match",
			Expression: "calm",
			Eyewear:    "none",
			Outfit:     "miller_tunic",
			Headgear:   "none",
			Weapon:     "none",
		},
		Vary: []NpcVaryField{
			{Field: "body_type", Options: []string{"balanced", "compact", "tall"}},
			{Field: "skin", Options: []string{"warm", "light", "tan"}},
			{Field: "hair_style", Options: []string{"short", "short_spiky", "parted", "ponytail", "long_wavy"}},
			{Field: "hair_color", Options: []string{"brown", "black", "blonde", "auburn"}},
			{Field: "beard", Options: []string{"none", "mustache", "sideburns"}},
			{Field: "expression", Options: []string{"calm", "cheerful"}},
		},
	},
	{
		// P2-1: blacksmith (Eisenberg specialty, reuses smith_apron + forge_hammer).
		Name: "blacksmith",
		Avatar: AvatarSpec{
			BodyType:   "broad",
			Skin:       "tan",
			HairStyle:  "short_spiky",
			HairColor:  "black",
			Beard:      "full",
			BeardColor: "brown",
			Expression: "determined",
			Eyewear:    "none",
			Outfit:     "smith_apron",
			Headgear:   "none",
			Weapon:     "forge_hammer",
		},
		Vary: []NpcVaryField{
			{Field: "hair_color", Options: []string{"black", "brown"}},
			{Field: "beard_color", Options: []string{"brown", "black"}},
		},
	},
	{
		// P2-1: merchant (market service NPC; merchant_coat + tricorn_hat).
		Name: "merchant",
		Avatar: AvatarSpec{
			BodyType:   "compact",
			Skin:       "warm",
			HairStyle:  "slicked_back",
			HairColor:  "brown",
			Beard:      "mustache",
			BeardColor: "brown",
			Expression: "cheerful",
			Eyewear:    "none",
			Outfit:     "merchant_coat",
			Headgear:   "tricorn_hat",
			Weapon:     "merchant_dagger",
		},
		Vary: []NpcVaryField{
			{Field: "skin", Options: []string{"warm", "tan"}},
			{Field: "hair_color", Options: []string{"brown", "black", "auburn"}},
			{Field: "beard", Options: []string{"mustache", "none"}},
		},
	},
	{
		// P2-1: priest (chapel service; reuses the ivory bishop_robe without a mitre).
		// Gap follow-up: dedicated priest_robe / hood asset.
		Name: "priest",
		Avatar: AvatarSpec{
			BodyType:   "balanced",
			Skin:       "light",
			HairStyle:  "short",
			HairColor:  "silver",
			Beard:      "none",
			BeardColor: "",
			Expression: "calm",
			Eyewear:    "none",
			Outfit:     "bishop_robe",
			Headgear:   "none",
			Weapon:     "none",
		},
		Vary: []NpcVaryField{
			{Field: "hair_style", Options: []string{"short", "slicked_back", "parted"}},
			{Field: "hair_color", Options: []string{"silver", "brown", "auburn"}},
			{Field: "beard", Options: []string{"none", "long"}},
		},
	},
	{
		// P2-1: town guard (guard_uniform + iron_helm + knight_sword).
		// Gap follow-up: open helm/kettle hat so the face is visible.
		Name: "town_guard",
		Avatar: AvatarSpec{
			BodyType:   "broad",
			Skin:       "warm",
			HairStyle:  "short",
			HairColor:  "brown",
			Beard:      "none",
			BeardColor: "",
			Expression: "determined",
			Eyewear:    "none",
			Outfit:     "guard_uniform",
			Headgear:   "iron_helm",
			Weapon:     "knight_sword",
		},
		Vary: []NpcVaryField{
			{Field: "skin", Options: []string{"warm", "tan", "light"}},
			{Field: "beard", Options: []string{"none", "mustache"}},
			{Field: "beard_color", Options: []string{"brown", "black"}},
		},
	},
	{
		// P2-1: farmer (Alderbury specialty; miller_tunic + straw_hat + wheat_sack).
		// Gap follow-up: dedicated farmer_tunic / work trousers.
		Name: "farmer",
		Avatar: AvatarSpec{
			BodyType:   "compact",
			Skin:       "tan",
			HairStyle:  "short",
			HairColor:  "brown",
			Beard:      "none",
			BeardColor: "",
			Expression: "calm",
			Eyewear:    "none",
			Outfit:     "miller_tunic",
			Headgear:   "straw_hat",
			Weapon:     "wheat_sack",
		},
		Vary: []NpcVaryField{
			{Field: "body_type", Options: []string{"compact", "balanced"}},
			{Field: "skin", Options: []string{"tan", "bronze"}},
			{Field: "hair_color", Options: []string{"brown", "blonde"}},
			{Field: "beard", Options: []string{"none", "mustache"}},
			{Field: "beard_color", Options: []string{"brown", "blonde"}},
			{Field: "expression", Options: []string{"calm", "cheerful"}},
		},
	},
	{
		// P2-1: noble (Winchester / quest board patron; merchant_coat + cloak + hat).
		// Gap follow-up: noble_garb doublet/tiara.
		Name: "noble",
		Avatar: AvatarSpec{
			BodyType:   "tall",
			Skin:       "light",
			HairStyle:  "slicked_back",
			HairColor:  "blonde",
			Beard:      "none",
			BeardColor: "",
			Expression: "calm",
			Eyewear:    "none",
			Outfit:     "merchant_coat",
			Headgear:   "tricorn_hat",
			Back:       "blue_cloak",
			Weapon:     "none",
		},
		Vary: []NpcVaryField{
			{Field: "hair_style", Options: []string{"slicked_back", "parted", "ponytail"}},
			{Field: "hair_color", Options: []string{"blonde", "auburn", "silver"}},
			{Field: "beard", Options: []string{"none", "mustache"}},
			{Field: "beard_color", Options: []string{"match", "silver"}},
			{Field: "expression", Options: []string{"calm", "determined"}},
			{Field: "headgear", Options: []string{"tricorn_hat", "scholar_cap"}},
			{Field: "back", Options: []string{"blue_cloak", "crimson_cloak"}},
			{Field: "weapon", Options: []string{"none", "tome"}},
		},
	},
	{
		// P2-1: fisher (Bruges harbor; miller_tunic + straw_hat/ranger_hood + spyglass).
		// Gap follow-up: fisher_coat, fishing_rod, boots.
		Name: "fisher",
		Avatar: AvatarSpec{
			BodyType:   "balanced",
			Skin:       "tan",
			HairStyle:  "short",
			HairColor:  "brown",
			Beard:      "full",
			BeardColor: "brown",
			Expression: "calm",
			Eyewear:    "none",
			Outfit:     "miller_tunic",
			Headgear:   "straw_hat",
			Weapon:     "spyglass",
		},
		Vary: []NpcVaryField{
			{Field: "skin", Options: []string{"tan", "bronze"}},
			{Field: "hair_style", Options: []string{"short", "curly_messy"}},
			{Field: "hair_color", Options: []string{"brown", "black"}},
			{Field: "beard", Options: []string{"full", "mustache"}},
			{Field: "beard_color", Options: []string{"brown", "black", "match"}},
			{Field: "headgear", Options: []string{"straw_hat", "ranger_hood"}},
		},
	},
	{
		// P2-1: beggar (gate/outskirts; miller_tunic + ranger_hood/none + walking_cane).
		// Gap follow-up: ragged_tunic and begging bowl.
		Name: "beggar",
		Avatar: AvatarSpec{
			BodyType:   "compact",
			Skin:       "warm",
			HairStyle:  "curly_messy",
			HairColor:  "brown",
			Beard:      "long",
			BeardColor: "brown",
			Expression: "calm",
			Eyewear:    "none",
			Outfit:     "miller_tunic",
			Headgear:   "ranger_hood",
			Weapon:     "walking_cane",
		},
		Vary: []NpcVaryField{
			{Field: "body_type", Options: []string{"compact", "tall"}},
			{Field: "skin", Options: []string{"tan", "warm", "bronze"}},
			{Field: "hair_style", Options: []string{"curly_messy", "parted", "long_wavy"}},
			{Field: "hair_color", Options: []string{"brown", "silver"}},
			{Field: "beard", Options: []string{"long", "full", "sideburns"}},
			{Field: "beard_color", Options: []string{"match", "silver", "brown"}},
			{Field: "expression", Options: []string{"calm", "determined"}},
			{Field: "headgear", Options: []string{"ranger_hood", "none"}},
		},
	},
	{
		// P2-1 facility support: coachman (travel service NPC; miller_tunic + tricorn).
		// Gap follow-up: dedicated coachman coat / trainee wheel prop.
		Name: "coachman",
		Avatar: AvatarSpec{
			BodyType:   "balanced",
			Skin:       "warm",
			HairStyle:  "short",
			HairColor:  "brown",
			Beard:      "mustache",
			BeardColor: "brown",
			Expression: "cheerful",
			Eyewear:    "none",
			Outfit:     "miller_tunic",
			Headgear:   "tricorn_hat",
			Weapon:     "spyglass",
		},
		Vary: []NpcVaryField{
			{Field: "hair_color", Options: []string{"brown", "black", "auburn"}},
			{Field: "expression", Options: []string{"cheerful", "calm"}},
		},
	},
}

// npcPresetGapAssets lists IDs referenced by P0 presets whose assets are still
// being implemented in later P0 sub-steps. Validation accepts them only while
// declared here; each P0-2/P0-3 commit removes its IDs once the real recipe or
// sprite exists.
var npcPresetGapAssets = map[string]string{}

// NpcCityModifiers is an optional fixed city -> override table applied after
// seed variation and before explicit YAML overrides. Lookup-only (no map iteration).
var NpcCityModifiers = map[string]NpcAvatarOverride{}

// P0ExampleNpcSpecs returns the appendix A seed examples used by P0 tests and proofs.
func P0ExampleNpcSpecs() []NpcSpec {
	tavernX, tavernY := 10, 1
	bishopX, bishopY := 11, 2
	return []NpcSpec{
		{
			ID:      "innkeeper_borin",
			CityID:  "alderbury",
			Zone:    "tavern",
			RoleKey: "tavern_keeper",
			Preset:  "tavern_keeper",
			Seed:    424242,
			Name:    LocalizedText{KO: "여관 주인 보린", EN: "Innkeeper Borin"},
			Role:    LocalizedText{KO: "알더베리 백조 여관 주인", EN: "Keeper of The White Swan"},
			Avatar: AvatarSpec{
				BodyType:   "broad",
				Skin:       "warm",
				HairStyle:  "short",
				HairColor:  "brown",
				Beard:      "full",
				BeardColor: "brown",
				Expression: "cheerful",
				Eyewear:    "none",
				Outfit:     "tavern_overalls",
				Headgear:   "none",
				Weapon:     "none",
			},
			Placement: NpcPlacement{Zone: "tavern", TileSymbol: "K", X: &tavernX, Y: &tavernY},
			Facing:    "down",
			IdleAnim:  "work",
			Services:  []NpcService{{Kind: "tavern"}},
			Portrait:  NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
			Dialogues: []LocalizedText{
				{KO: "어서 오게! 갓 끓인 스튜와 시원한 에일이 준비돼 있지.", EN: "Welcome in! Hot stew and cold ale are ready for you."},
				{KO: "백조 여관에서 하룻밤 쉬면 체력과 기력이 온전히 회복되네.", EN: "A night at The White Swan restores your health and stamina in full."},
				{KO: "동쪽 숲으로 가기 전에 든든히 먹어 두게.", EN: "Eat well before you head out toward the eastern woods."},
			},
		},
		{
			ID:      "bishop_severinus",
			CityID:  "winchester",
			Zone:    "chapel",
			RoleKey: "bishop",
			Preset:  "bishop",
			Seed:    515151,
			Name:    LocalizedText{KO: "주교 세베리누스", EN: "Bishop Severinus"},
			Role:    LocalizedText{KO: "윈체스터 대성당 주교", EN: "Bishop of Winchester Cathedral"},
			Avatar: AvatarSpec{
				BodyType:   "tall",
				Skin:       "light",
				HairStyle:  "short",
				HairColor:  "silver",
				Beard:      "long",
				BeardColor: "silver",
				Expression: "calm",
				Eyewear:    "none",
				Outfit:     "bishop_robe",
				Headgear:   "bishop_mitre",
				Weapon:     "none",
			},
			Placement: NpcPlacement{
				Zone:        "chapel",
				X:           &bishopX,
				Y:           &bishopY,
				PropID:      "chapel_pulpit",
				ElevationPx: 3,
			},
			Facing:   "down",
			IdleAnim: "preach",
			Services: []NpcService{{Kind: "chapel"}},
			Portrait: NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
			Dialogues: []LocalizedText{
				{KO: "빛이 그대의 길을 비추기를, 여행자여. 이 성당은 언제나 열려 있네.", EN: "May the light guide your path, traveler. This cathedral is always open to you."},
				{KO: "긴 여정에 지쳤거든 제단 앞에서 기도하거나 봉헌으로 온전한 축복을 받게.", EN: "When the road wearies you, pray at the altar or offer alms for a full blessing."},
			},
		},
	}
}

// ChapelBishopElevationPx lifts the chapel bishop actor onto the raised dais
// (D tiles at rows 4..5). The feet rest on the dais top while the actor stays
// Y-sorted behind the pulpit (share of the 12px riser documented in the chapel
// redesign plan §2.6).
const ChapelBishopElevationPx = 12

// ChapelBishopSpec returns the shared chapel bishop actor definition. It reuses
// the approved P0 "bishop" preset (tall build, light skin, silver hair/beard,
// white bishop_robe + bishop_mitre) rather than duplicating the look. The actor
// stands on the dais marker B (14,4), faces down toward the nave, and is lifted
// by ChapelBishopElevationPx so its feet sit on the dais top.
func ChapelBishopSpec() NpcSpec {
	x, y := 14, 4
	return NpcSpec{
		ID:      "chapel_bishop",
		Zone:    "chapel",
		RoleKey: "bishop",
		Preset:  "bishop",
		Seed:    515151,
		Name:    LocalizedText{KO: "성당 주교", EN: "Chapel Bishop"},
		Role:    LocalizedText{KO: "성당 강단의 주교", EN: "Bishop of the Chapel Pulpit"},
		Placement: NpcPlacement{
			Zone:        "chapel",
			TileSymbol:  "B",
			X:           &x,
			Y:           &y,
			PropID:      "chapel_pulpit",
			ElevationPx: ChapelBishopElevationPx,
		},
		Facing:     "down",
		IdleAnim:   "preach",
		Services:   []NpcService{{Kind: "chapel"}},
		PortraitID: "npc_bishop",
		Portrait:   NpcPortraitSpec{Mode: "auto", Scale: 5, Crop: "bust"},
	}
}

// ResolveChapelBishop resolves the shared chapel bishop through the same
// preset/seed pipeline as the P0 NPC examples.
func ResolveChapelBishop() (ResolvedNpcSpec, error) {
	return ResolveNpcSpec(ChapelBishopSpec())
}

// LookupNpcPreset returns the preset registered under name (linear scan over
// the fixed ordered table, no map iteration).
func LookupNpcPreset(name string) (NpcPreset, bool) {
	for i := range NpcPresets {
		if NpcPresets[i].Name == name {
			return NpcPresets[i], true
		}
	}
	return NpcPreset{}, false
}

// NpcPresetGapAssets returns the remaining declared P0 gap asset IDs in stable order.
func NpcPresetGapAssets() []string {
	order := []string{"tavern_overalls", "bishop_robe", "bishop_mitre"}
	out := make([]string, 0, len(npcPresetGapAssets))
	for _, id := range order {
		if _, ok := npcPresetGapAssets[id]; ok {
			out = append(out, id)
		}
	}
	return out
}

// splitmix64 is a tiny deterministic PRNG state; never uses global rand or time.
type splitmix64 struct{ state uint64 }

func (s *splitmix64) next() uint64 {
	s.state += 0x9E3779B97F4A7C15
	z := s.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// fnv1a64 hashes a UTF-8 string with FNV-1a (64-bit).
func fnv1a64(s string) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime64
	}
	return h
}

// deriveNpcSeed computes the auto seed from role, city and id per plan §3.3.
func deriveNpcSeed(roleKey, cityID, id string) uint64 {
	seed := fnv1a64(fmt.Sprintf("npc-v%d|%s|%s|%s", NpcGenVersion, roleKey, cityID, id))
	if seed == 0 {
		seed = 1
	}
	return seed
}

// deriveFieldValue selects deterministically from opts for a named field.
func deriveFieldValue(seed uint64, field string, opts []string) string {
	if len(opts) == 0 {
		return ""
	}
	mix := seed ^ fnv1a64("npc-v"+fmt.Sprint(NpcGenVersion)+"|vary|"+field)
	rng := splitmix64{state: mix}
	idx := int(rng.next() % uint64(len(opts)))
	return opts[idx]
}

// ApplyNpcAvatarOverride returns a copy of dst with non-nil pointer fields from
// o applied. Used by scheduled avatar overlays (time-of-day / city variants).
func ApplyNpcAvatarOverride(dst AvatarSpec, o NpcAvatarOverride) AvatarSpec {
	applyAvatarOverridePtrs(&dst, o)
	return dst
}

func applyAvatarOverridePtrs(dst *AvatarSpec, o NpcAvatarOverride) {
	if o.BodyType != nil {
		dst.BodyType = *o.BodyType
	}
	if o.Skin != nil {
		dst.Skin = *o.Skin
	}
	if o.HairStyle != nil {
		dst.HairStyle = *o.HairStyle
	}
	if o.HairColor != nil {
		dst.HairColor = *o.HairColor
	}
	if o.Beard != nil {
		dst.Beard = *o.Beard
	}
	if o.BeardColor != nil {
		dst.BeardColor = *o.BeardColor
	}
	if o.Expression != nil {
		dst.Expression = *o.Expression
	}
	if o.Eyewear != nil {
		dst.Eyewear = *o.Eyewear
	}
	if o.Outfit != nil {
		dst.Outfit = *o.Outfit
	}
	if o.Headgear != nil {
		dst.Headgear = *o.Headgear
	}
	if o.Back != nil {
		dst.Back = *o.Back
	}
	if o.Weapon != nil {
		dst.Weapon = *o.Weapon
	}
}

// mergeExplicitAvatar overlays only non-empty explicit AvatarSpec fields.
func mergeExplicitAvatar(dst *AvatarSpec, src AvatarSpec) {
	if src.BodyType != "" {
		dst.BodyType = src.BodyType
	}
	if src.FaceShape != "" {
		dst.FaceShape = src.FaceShape
	}
	if src.Eyes != "" {
		dst.Eyes = src.Eyes
	}
	if src.Brows != "" {
		dst.Brows = src.Brows
	}
	if src.Expression != "" {
		dst.Expression = src.Expression
	}
	if src.Beard != "" {
		dst.Beard = src.Beard
	}
	if src.BeardColor != "" {
		dst.BeardColor = src.BeardColor
	}
	if src.Eyewear != "" {
		dst.Eyewear = src.Eyewear
	}
	if src.HairStyle != "" {
		dst.HairStyle = src.HairStyle
	}
	if src.Headgear != "" {
		dst.Headgear = src.Headgear
	}
	if src.Skin != "" {
		dst.Skin = src.Skin
	}
	if src.Back != "" {
		dst.Back = src.Back
	}
	if src.Outfit != "" {
		dst.Outfit = src.Outfit
	}
	if src.Face != "" {
		dst.Face = src.Face
	}
	if src.Head != "" {
		dst.Head = src.Head
	}
	if src.HairColor != "" {
		dst.HairColor = src.HairColor
	}
	if src.Weapon != "" {
		dst.Weapon = src.Weapon
	}
	if src.Boots != "" {
		dst.Boots = src.Boots
	}
}

func canonicalAvatarString(a AvatarSpec) string {
	fields := []string{
		"body_type=" + a.BodyType,
		"face_shape=" + a.FaceShape,
		"eyes=" + a.Eyes,
		"brows=" + a.Brows,
		"expression=" + a.Expression,
		"beard=" + a.Beard,
		"beard_color=" + a.BeardColor,
		"eyewear=" + a.Eyewear,
		"hair_style=" + a.HairStyle,
		"headgear=" + a.Headgear,
		"skin=" + a.Skin,
		"back=" + a.Back,
		"outfit=" + a.Outfit,
		"face=" + a.Face,
		"head=" + a.Head,
		"hair_color=" + a.HairColor,
		"weapon=" + a.Weapon,
	}
	if a.Boots != "" {
		fields = append(fields, "boots="+a.Boots)
	}
	return strings.Join(fields, "|")
}

// ResolveNpcSpec deterministically resolves an NpcSpec into a normalized,
// validated AvatarSpec. It is a pure function: no time, global rand, map
// iteration, or goroutine scheduling affects the result.
func ResolveNpcSpec(spec NpcSpec) (ResolvedNpcSpec, error) {
	roleKey := spec.RoleKey
	if roleKey == "" {
		roleKey = spec.Preset
	}
	if roleKey == "" {
		roleKey = "custom"
	}

	seed := spec.Seed
	if seed == 0 {
		seed = deriveNpcSeed(roleKey, spec.CityID, spec.ID)
	}

	var avatar AvatarSpec
	presetName := spec.Preset
	if presetName == "" {
		presetName = spec.RoleKey
	}
	if presetName != "" {
		preset, ok := LookupNpcPreset(presetName)
		if !ok {
			return ResolvedNpcSpec{}, fmt.Errorf("npc %q: unknown preset %q", spec.ID, presetName)
		}
		avatar = preset.Avatar
		for _, vf := range preset.Vary {
			val := deriveFieldValue(seed, vf.Field, vf.Options)
			switch vf.Field {
			case "body_type":
				avatar.BodyType = val
			case "skin":
				avatar.Skin = val
			case "hair_style":
				avatar.HairStyle = val
			case "hair_color":
				avatar.HairColor = val
			case "beard":
				avatar.Beard = val
			case "beard_color":
				avatar.BeardColor = val
			case "expression":
				avatar.Expression = val
			case "eyewear":
				avatar.Eyewear = val
			case "outfit":
				avatar.Outfit = val
			case "headgear":
				avatar.Headgear = val
			case "back":
				avatar.Back = val
			case "weapon":
				avatar.Weapon = val
			default:
				return ResolvedNpcSpec{}, fmt.Errorf("npc %q: preset %q declares unknown vary field %q", spec.ID, presetName, vf.Field)
			}
		}
	}

	if mod, ok := NpcCityModifiers[spec.CityID]; ok {
		applyAvatarOverridePtrs(&avatar, mod)
	}
	mergeExplicitAvatar(&avatar, spec.Avatar)
	if spec.Override != nil {
		applyAvatarOverridePtrs(&avatar, *spec.Override)
	}

	avatar = avatar.Appearance()
	// Normalize remaining fields to explicit renderer-safe defaults.
	if avatar.Skin == "" {
		avatar.Skin = "warm"
	}
	if avatar.HairColor == "" {
		avatar.HairColor = "brown"
	}
	if avatar.Eyewear == "" {
		avatar.Eyewear = "none"
	}
	if avatar.BeardColor == "" && avatar.Beard != "none" {
		avatar.BeardColor = "match"
	}
	if avatar.Beard == "none" {
		avatar.BeardColor = ""
	}
	if avatar.Weapon == "" {
		avatar.Weapon = "none"
	}

	if err := ValidateNpcAvatar(avatar); err != nil {
		return ResolvedNpcSpec{}, fmt.Errorf("npc %q: %w", spec.ID, err)
	}

	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|seed=%d|version=%d", canonicalAvatarString(avatar), seed, NpcGenVersion)))
	return ResolvedNpcSpec{
		Spec:          spec,
		Avatar:        avatar,
		Seed:          seed,
		Digest:        hex.EncodeToString(sum[:])[:16],
		PresetVersion: NpcGenVersion,
	}, nil
}

var (
	validBodyTypes  = map[string]bool{"balanced": true, "compact": true, "broad": true, "tall": true}
	validSkins      = map[string]bool{"warm": true, "light": true, "tan": true, "bronze": true}
	validHairStyles = map[string]bool{
		"short_spiky": true, "short": true, "short_cut": true, "short_brown": true,
		"long_wavy": true, "long_wave": true, "curly_messy": true, "curly": true,
		"slicked_back": true, "parted": true, "ponytail": true, "bald": true,
	}
	validHairColors  = map[string]bool{"brown": true, "black": true, "blonde": true, "silver": true, "auburn": true}
	validBeards      = map[string]bool{"none": true, "mustache": true, "sideburns": true, "full": true, "long": true, "white_beard": true, "brown_beard": true, "short": true}
	validBeardColors = map[string]bool{"match": true, "silver": true, "black": true, "brown": true, "blonde": true, "auburn": true}
	validExpressions = map[string]bool{"calm": true, "determined": true, "cheerful": true}
	validEyewear     = map[string]bool{"none": true, "spectacles": true}
	validHeadgear    = map[string]bool{
		"none": true, "straw_hat": true, "iron_helm": true, "ranger_hood": true,
		"tricorn_hat": true, "wizard_hat": true, "scholar_cap": true,
		// P0-3 (declared gap until sprite is committed)
		"bishop_mitre": true,
	}
	validWeapons = map[string]bool{
		"none": true, "": true,
		"knight_sword": true, "archer_bow": true, "merchant_dagger": true, "mage_staff": true,
		"wheat_sack": true, "forge_hammer": true, "spyglass": true, "tome": true,
		"walking_cane": true,
	}
)

func isKnownOutfitID(id string) bool {
	if id == "" || id == "none" {
		return true
	}
	book, err := LoadGearRecipes()
	if err == nil && book != nil {
		if _, ok := book.ByID[id]; ok {
			return true
		}
	}
	if _, ok := npcPresetGapAssets[id]; ok {
		return true
	}
	return false
}

func isKnownHeadgearID(id string) bool {
	if id == "" {
		return true
	}
	return validHeadgear[id]
}

// ValidateNpcAvatar rejects any appearance field referencing an unsupported ID.
func ValidateNpcAvatar(a AvatarSpec) error {
	if !validBodyTypes[a.BodyType] {
		return fmt.Errorf("unknown body_type %q", a.BodyType)
	}
	if !validSkins[a.Skin] {
		return fmt.Errorf("unknown skin %q", a.Skin)
	}
	if !validHairStyles[a.HairStyle] {
		return fmt.Errorf("unknown hair_style %q", a.HairStyle)
	}
	if !validHairColors[a.HairColor] {
		return fmt.Errorf("unknown hair_color %q", a.HairColor)
	}
	if !validBeards[a.Beard] {
		return fmt.Errorf("unknown beard %q", a.Beard)
	}
	if a.Beard != "none" && a.Beard != "" && !validBeardColors[a.BeardColor] {
		return fmt.Errorf("unknown beard_color %q", a.BeardColor)
	}
	if !validExpressions[a.Expression] {
		return fmt.Errorf("unknown expression %q", a.Expression)
	}
	if !validEyewear[a.Eyewear] {
		return fmt.Errorf("unknown eyewear %q", a.Eyewear)
	}
	if !isKnownHeadgearID(a.Headgear) {
		return fmt.Errorf("unknown headgear %q", a.Headgear)
	}
	if a.Head != "" {
		if !validHairStyles[a.Head] && !validHeadgear[a.Head] {
			return fmt.Errorf("unknown head %q", a.Head)
		}
	}
	if !isKnownOutfitID(a.Outfit) {
		return fmt.Errorf("unknown outfit %q", a.Outfit)
	}
	if !validWeapons[a.Weapon] {
		return fmt.Errorf("unknown weapon %q", a.Weapon)
	}
	return nil
}
