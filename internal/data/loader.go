package data

import (
	"embed"
	"fmt"

	"github.com/silverogic/consolord/internal/i18n"
	"gopkg.in/yaml.v3"
)

//go:embed *.yaml
var dataFS embed.FS

// LocalizedText stores bilingual text for game content.
type LocalizedText struct {
	KO string `yaml:"ko" json:"ko"`
	EN string `yaml:"en" json:"en"`
}

// Get returns the text for the requested language.
func (l LocalizedText) Get(lang i18n.Lang) string {
	if lang == i18n.LangKO && l.KO != "" {
		return l.KO
	}
	if l.EN != "" {
		return l.EN
	}
	return l.KO
}

type Stats struct {
	STR int `yaml:"str" json:"str"`
	AGI int `yaml:"agi" json:"agi"`
	VIT int `yaml:"vit" json:"vit"`
	INT int `yaml:"int" json:"int"`
	CHA int `yaml:"cha" json:"cha"`
}

type SkillDef struct {
	ID          string        `yaml:"id"`
	Name        LocalizedText `yaml:"name"`
	Desc        LocalizedText `yaml:"desc"`
	StaminaCost int           `yaml:"stamina_cost"`
	Multiplier  float64       `yaml:"multiplier"`
	IgnoreDef   bool          `yaml:"ignore_def"`
	Guaranteed  bool          `yaml:"guaranteed"`
	DefBoost    int           `yaml:"def_boost"`
	Magic       bool          `yaml:"magic"` // requires a magic-capable weapon to use
}

type ClassDef struct {
	ID           string        `yaml:"id"`
	Name         LocalizedText `yaml:"name"`
	Desc         LocalizedText `yaml:"desc"`
	BaseHP       int           `yaml:"base_hp"`
	BaseStamina  int           `yaml:"base_stamina"`
	BaseCarry    int           `yaml:"base_carry"`
	StartingGold int           `yaml:"starting_gold"`
	TradeBonus   float64       `yaml:"trade_bonus"` // e.g., 0.10 = 10% better prices
	DropBonus    float64       `yaml:"drop_bonus"`  // e.g., 0.20 = +20% drop chance
	Stats        Stats         `yaml:"stats"`
	StartWeapon  string        `yaml:"start_weapon"`
	StartArmor   string        `yaml:"start_armor"`
	StartHead    string        `yaml:"start_head"`
	Skill        SkillDef      `yaml:"skill"`
	// WeaponFit maps weapon classes (sword/dagger/bow/staff/...) to the fraction
	// of that weapon's ATK this class can use effectively (1.0 = perfect fit).
	WeaponFit        map[string]float64 `yaml:"weapon_fit"`
	WeaponFitDefault float64            `yaml:"weapon_fit_default"` // fallback for unlisted weapon classes
	// ArmorFit maps armor classes (cloth/light/heavy) to the fraction of that
	// armor's DEF (and a mild skill-effect share) this class can use (1.0 = perfect).
	ArmorFit        map[string]float64 `yaml:"armor_fit"`
	ArmorFitDefault float64            `yaml:"armor_fit_default"` // fallback for unlisted armor classes
}

// WeaponFitFor returns the ATK multiplier this class gets from a weapon of the
// given weapon class. A class with no weapon_fit table treats every weapon as a
// perfect fit (1.0); a missing entry inside a table uses WeaponFitDefault.
func (c ClassDef) WeaponFitFor(wclass string) float64 {
	if c.WeaponFit == nil {
		return 1.0
	}
	if f, ok := c.WeaponFit[wclass]; ok {
		return f
	}
	if c.WeaponFitDefault > 0 {
		return c.WeaponFitDefault
	}
	return 0.5
}

// ArmorFitFor returns the DEF/effect multiplier this class gets from an armor of
// the given armor class. A class with no armor_fit table treats every armor as a
// perfect fit (1.0); a missing entry inside a table uses ArmorFitDefault.
func (c ClassDef) ArmorFitFor(aclass string) float64 {
	if c.ArmorFit == nil {
		return 1.0
	}
	if f, ok := c.ArmorFit[aclass]; ok {
		return f
	}
	if c.ArmorFitDefault > 0 {
		return c.ArmorFitDefault
	}
	return 0.5
}

type ItemType string

const (
	ItemFood      ItemType = "food"
	ItemTrade     ItemType = "trade"
	ItemLoot      ItemType = "loot"
	ItemWeapon    ItemType = "weapon"
	ItemArmor     ItemType = "armor"
	ItemHead      ItemType = "head"
	ItemBack      ItemType = "back"
	ItemBoots     ItemType = "boots"
	ItemAccessory ItemType = "accessory"
	ItemBag       ItemType = "bag"
	ItemPotion    ItemType = "potion"
)

type ItemDef struct {
	ID         string        `yaml:"id"`
	Aliases    []string      `yaml:"aliases"`
	Name       LocalizedText `yaml:"name"`
	Desc       LocalizedText `yaml:"desc"`
	Type       ItemType      `yaml:"type"`
	BasePrice  int           `yaml:"base_price"`
	Weight     int           `yaml:"weight"`
	HP         int           `yaml:"hp"`
	Hunger     int           `yaml:"hunger"`
	Stamina    int           `yaml:"stamina"`
	ATK        int           `yaml:"atk"`
	DEF        int           `yaml:"def"`
	Carry      int           `yaml:"carry"`
	ATKBonus   int           `yaml:"atk_bonus"`   // temporary next-fight bonus
	AvatarPart string        `yaml:"avatar_part"` // maps equipped item to Paper-Doll visual layer ID
	WClass     string        `yaml:"wclass"`      // weapon class: sword/dagger/bow/staff (weapons only)
	Magic      bool          `yaml:"magic"`       // weapon can channel magic (staff/wand-type)
	AClass     string        `yaml:"aclass"`      // armor class: cloth/light/heavy (armor only)
}

type ExitDef struct {
	Tile      string        `yaml:"tile"`       // map rune: ">", "<", "1", "2"
	ToCity    string        `yaml:"to_city"`    // target city ID
	ToZone    string        `yaml:"to_zone"`    // "town" or "wilds"
	SpawnTile string        `yaml:"spawn_tile"` // corresponding gate rune on destination map
	Label     LocalizedText `yaml:"label"`      // signpost display label
}

type CityDef struct {
	ID          string        `yaml:"id"`
	Name        LocalizedText `yaml:"name"`
	TavernName  LocalizedText `yaml:"tavern_name"`
	WildsName   LocalizedText `yaml:"wilds_name"`
	Desc        LocalizedText `yaml:"desc"`
	Specialties []string      `yaml:"specialties"` // cheaper here
	Demands     []string      `yaml:"demands"`     // more expensive here
	GearStock   []string      `yaml:"gear_stock"`
	Monsters    []string      `yaml:"monsters"`
	ForageItems []string      `yaml:"forage_items"`
	TownExits   []ExitDef     `yaml:"town_exits"`
	WildsExits  []ExitDef     `yaml:"wilds_exits"`
	TownMap     []string      `yaml:"town_map"`
	WildsMap    []string      `yaml:"wilds_map"`
}

type DropDef struct {
	ItemID string  `yaml:"item_id"`
	Chance float64 `yaml:"chance"`
}

type MonsterDef struct {
	ID      string        `yaml:"id"`
	Symbol  string        `yaml:"symbol"`
	Name    LocalizedText `yaml:"name"`
	Level   int           `yaml:"level"`
	HP      int           `yaml:"hp"`
	ATK     int           `yaml:"atk"`
	DEF     int           `yaml:"def"`
	EXP     int           `yaml:"exp"`
	MinGold int           `yaml:"min_gold"`
	MaxGold int           `yaml:"max_gold"`
	Drops   []DropDef     `yaml:"drops"`
}

type QuestType string

const (
	QuestDeliver QuestType = "deliver"
	QuestHunt    QuestType = "hunt"
)

type QuestDef struct {
	ID         string        `yaml:"id"`
	CityID     string        `yaml:"city_id"`
	Title      LocalizedText `yaml:"title"`
	Desc       LocalizedText `yaml:"desc"`
	Type       QuestType     `yaml:"type"`
	TargetID   string        `yaml:"target_id"`
	Required   int           `yaml:"required"`
	RewardGold int           `yaml:"reward_gold"`
	RewardEXP  int           `yaml:"reward_exp"`
}

// AvatarSpec defines a MapleStory-style layered paper-doll character appearance.
type AvatarSpec struct {
	BodyType   string `yaml:"body_type,omitempty" json:"body_type,omitempty"`
	FaceShape  string `yaml:"face_shape,omitempty" json:"face_shape,omitempty"`
	Eyes       string `yaml:"eyes,omitempty" json:"eyes,omitempty"`
	Brows      string `yaml:"brows,omitempty" json:"brows,omitempty"`
	Expression string `yaml:"expression,omitempty" json:"expression,omitempty"`
	Beard      string `yaml:"beard,omitempty" json:"beard,omitempty"`
	BeardColor string `yaml:"beard_color,omitempty" json:"beard_color,omitempty"`
	Eyewear    string `yaml:"eyewear,omitempty" json:"eyewear,omitempty"`
	HairStyle  string `yaml:"hair_style,omitempty" json:"hair_style,omitempty"`
	Headgear   string `yaml:"headgear,omitempty" json:"headgear,omitempty"`
	Skin       string `yaml:"skin" json:"skin"`                       // "light", "warm", "tan", "bronze"
	Back       string `yaml:"back" json:"back"`                       // optional cloak/pack
	Outfit     string `yaml:"outfit" json:"outfit"`                   // class armor or town NPC outfit
	Face       string `yaml:"face" json:"face"`                       // "calm", "determined", "cheerful", "white_beard", "brown_beard", "mustache", "spectacles"
	Head       string `yaml:"head" json:"head"`                       // hairstyle or medieval headgear
	HairColor  string `yaml:"hair_color" json:"hair_color"`           // "brown", "black", "blonde", "silver", "auburn"
	Weapon     string `yaml:"weapon" json:"weapon"`                   // equipped weapon or held prop
	Boots      string `yaml:"boots,omitempty" json:"boots,omitempty"` // equipped boots visual recipe ID (empty = outfit default)
}

// NPCDef is kept as an alias of NpcSpec so existing npcs.yaml entries and
// callers keep working unchanged.
type NPCDef = NpcSpec

// Catalog holds all static game definitions loaded from embedded YAML.
type Catalog struct {
	Classes     []ClassDef
	ClassByID   map[string]ClassDef
	Items       []ItemDef
	ItemByID    map[string]ItemDef
	Cities      []CityDef
	CityByID    map[string]CityDef
	Monsters    []MonsterDef
	MonsterByID map[string]MonsterDef
	Quests      []QuestDef
	QuestByID   map[string]QuestDef
	NPCs        []NPCDef
	NPCByID     map[string]NPCDef
	NPCByCity   map[string]NPCDef // legacy single town NPC per city (backward compatible)
	RosterNPCs  []NpcSpec         // P2 multi-NPC roster loaded from npc_roster.yaml
	NPCsByCity  map[string][]NpcSpec
}

// LoadCatalog parses and validates all embedded YAML game data.
func LoadCatalog() (*Catalog, error) {
	cat := &Catalog{
		ClassByID:   make(map[string]ClassDef),
		ItemByID:    make(map[string]ItemDef),
		CityByID:    make(map[string]CityDef),
		MonsterByID: make(map[string]MonsterDef),
		QuestByID:   make(map[string]QuestDef),
		NPCByID:     make(map[string]NPCDef),
		NPCByCity:   make(map[string]NPCDef),
		NPCsByCity:  make(map[string][]NpcSpec),
	}

	if err := loadYAML("classes.yaml", &cat.Classes); err != nil {
		return nil, err
	}
	for _, c := range cat.Classes {
		cat.ClassByID[c.ID] = c
	}

	if err := loadYAML("items.yaml", &cat.Items); err != nil {
		return nil, err
	}
	for _, it := range cat.Items {
		cat.ItemByID[it.ID] = it
	}

	if err := loadYAML("monsters.yaml", &cat.Monsters); err != nil {
		return nil, err
	}
	for _, m := range cat.Monsters {
		cat.MonsterByID[m.ID] = m
	}

	if err := loadYAML("world.yaml", &cat.Cities); err != nil {
		return nil, err
	}
	for _, city := range cat.Cities {
		cat.CityByID[city.ID] = city
	}

	if err := loadYAML("quests.yaml", &cat.Quests); err != nil {
		return nil, err
	}
	for _, q := range cat.Quests {
		cat.QuestByID[q.ID] = q
	}

	if err := loadYAML("npcs.yaml", &cat.NPCs); err != nil {
		return nil, err
	}
	for _, n := range cat.NPCs {
		cat.NPCByID[n.ID] = n
		cat.NPCByCity[n.CityID] = n
		if n.CityID != "" {
			cat.NPCsByCity[n.CityID] = append(cat.NPCsByCity[n.CityID], n)
		}
	}

	// P2 multi-NPC roster is kept in its own embedded YAML file so the legacy
	// npcs.yaml contract (exactly 4 legacy town NPCs, one N tile per city) stays
	// backward compatible. Roster entries extend NPCsByCity / NPCByID and can
	// declare coordinates, schedules, services and dialogue sets.
	if err := loadYAML("npc_roster.yaml", &cat.RosterNPCs); err != nil {
		return nil, err
	}
	for _, n := range cat.RosterNPCs {
		if _, dup := cat.NPCByID[n.ID]; dup {
			return nil, fmt.Errorf("npc_roster.yaml: duplicate npc id %q", n.ID)
		}
		cat.NPCByID[n.ID] = n
		if n.CityID != "" {
			cat.NPCsByCity[n.CityID] = append(cat.NPCsByCity[n.CityID], n)
		}
	}

	return cat, nil
}

func loadYAML(filename string, out any) error {
	raw, err := dataFS.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read %s: %w", filename, err)
	}
	if err := yaml.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("parse %s: %w", filename, err)
	}
	return nil
}
