package data

import (
	_ "embed"
	"fmt"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed equipment_recipes.yaml
var equipmentRecipesYAML []byte

// MaterialSpec describes the material pass for a gear recipe (GearRecipe v2).
type MaterialSpec struct {
	Kind       string  `yaml:"kind,omitempty"`  // cloth | leather | iron | steel | chain | brass | gold | ivory | wood | none
	Weave      string  `yaml:"weave,omitempty"` // plain | twill | herringbone | quilted
	Grain      float64 `yaml:"grain,omitempty"` // 0..1 stipple/pebble density (leather)
	Sheen      float64 `yaml:"sheen,omitempty"` // 0..1 specular band intensity (metal)
	Links      int     `yaml:"links,omitempty"` // chain ring cell pitch
	Weathering bool    `yaml:"weathering,omitempty"`
}

// PatternSpec describes decorative pattern placement (GearRecipe v2).
type PatternSpec struct {
	Kind   string    `yaml:"kind,omitempty"` // none | stripe | trim_bands | embroidery | rivets | chainmail | lacing | bib | straps | stole
	Token  string    `yaml:"token,omitempty"`
	Scale  int       `yaml:"scale,omitempty"`
	Bands  []float64 `yaml:"bands,omitempty"`
	Repeat int       `yaml:"repeat,omitempty"`
	Width  int       `yaml:"width,omitempty"`
	Offset float64   `yaml:"offset,omitempty"`
}

// FoldSpec describes cloth drape/fold ridges (GearRecipe v2).
type FoldSpec struct {
	Kind     string  `yaml:"kind,omitempty"` // drape | pleat | horizontal_creases | none
	Count    int     `yaml:"count,omitempty"`
	Strength float64 `yaml:"strength,omitempty"`
	Anchor   string  `yaml:"anchor,omitempty"` // shoulders | waist | hem | neck
}

// WearSpec describes wear/tear state (GearRecipe v2).
type WearSpec struct {
	Kind   string  `yaml:"kind,omitempty"` // none | faded | patched | stained | frayed
	Amount float64 `yaml:"amount,omitempty"`
	Seed   int     `yaml:"seed,omitempty"`
}

// TrimSpec toggles garment trim elements (GearRecipe v2).
type TrimSpec struct {
	Collar  bool `yaml:"collar,omitempty"`
	Cuffs   bool `yaml:"cuffs,omitempty"`
	Hem     bool `yaml:"hem,omitempty"`
	Belt    bool `yaml:"belt,omitempty"`
	Buckle  bool `yaml:"buckle,omitempty"`
	Rivets  bool `yaml:"rivets,omitempty"`
	Buttons bool `yaml:"buttons,omitempty"`
	Lacing  bool `yaml:"lacing,omitempty"`
	Bib     bool `yaml:"bib,omitempty"`
	Straps  bool `yaml:"straps,omitempty"`
	Stole   bool `yaml:"stole,omitempty"`
	Pockets bool `yaml:"pockets,omitempty"`
}

// GearVariant declares an explicit token/recipe variant (GearRecipe v2).
type GearVariant struct {
	ID        string            `yaml:"id"`
	Overrides map[string]string `yaml:"tokens,omitempty"`
	Wear      string            `yaml:"wear,omitempty"`
	Tags      []string          `yaml:"tags,omitempty"`
}

// GearRecipe defines a declarative YAML recipe for one of the 6 body-hugging
// procedural equipment slots (top, bottom, full_body, gloves, shoes, cape).
type GearRecipe struct {
	ID          string    `yaml:"id"`
	Slot        string    `yaml:"slot"`              // "top", "bottom", "full_body", "gloves", "shoes", "cape"
	Version     int       `yaml:"version,omitempty"` // 0/1 = legacy, 2 = v2
	Thickness   float64   `yaml:"thickness"`         // +logical px thickness over base body (0.8..2.0)
	Collar      string    `yaml:"collar"`            // "high", "round", "vneck"
	Sleeve      string    `yaml:"sleeve"`            // "full", "three_quarter", "short", "none"
	Hem         string    `yaml:"hem"`               // "waist", "tunic", "coat", "robe"
	Belt        bool      `yaml:"belt"`
	Pauldrons   bool      `yaml:"pauldrons"`
	PrimaryRamp [3]uint32 `yaml:"primary_ramp,omitempty"` // [shadow, mid, highlight] 0xRRGGBB
	TrimRamp    [3]uint32 `yaml:"trim_ramp,omitempty"`    // [shadow, mid, highlight] 0xRRGGBB
	AccentRamp  [3]uint32 `yaml:"accent_ramp,omitempty"`  // optional tabard/sash/shirt ramp
	// Optional garment silhouette features (zero values keep legacy recipes unchanged).
	Bib    bool `yaml:"bib"`    // overalls chest bib panel over the base shirt
	Straps bool `yaml:"straps"` // overalls shoulder straps
	Stole  bool `yaml:"stole"`  // vertical clerical stole bands
	// v2 palette tokens. When set (and no explicit ramp override is supplied),
	// LoadGearRecipes materializes the ramp from the shared gear token library.
	PrimaryToken string `yaml:"primary_token,omitempty"`
	TrimToken    string `yaml:"trim_token,omitempty"`
	AccentToken  string `yaml:"accent_token,omitempty"`
	// v2 material/pattern metadata (parsed and validated in P0; rendering passes
	// consume these in later phases).
	Material   MaterialSpec  `yaml:"material,omitempty"`
	AccentMat  MaterialSpec  `yaml:"accent_material,omitempty"`
	Pattern    PatternSpec   `yaml:"pattern,omitempty"`
	Folds      FoldSpec      `yaml:"folds,omitempty"`
	Wear       WearSpec      `yaml:"wear,omitempty"`
	Trims      TrimSpec      `yaml:"trims,omitempty"`
	Emblem     string        `yaml:"emblem,omitempty"`
	BackDetail string        `yaml:"back_detail,omitempty"`
	Variants   []GearVariant `yaml:"variants,omitempty"`
	Tags       []string      `yaml:"tags,omitempty"`
}

// GearRecipeBook holds all parsed equipment recipes indexed by ID.
type GearRecipeBook struct {
	Recipes []GearRecipe `yaml:"recipes"`
	ByID    map[string]GearRecipe
}

var (
	recipeBookOnce sync.Once
	recipeBook     *GearRecipeBook
	recipeBookErr  error
)

// LoadGearRecipes parses, validates and caches the embedded equipment_recipes.yaml catalog.
func LoadGearRecipes() (*GearRecipeBook, error) {
	recipeBookOnce.Do(func() {
		recipeBook, recipeBookErr = ParseGearRecipes(equipmentRecipesYAML)
	})
	return recipeBook, recipeBookErr
}

var validRecipeSlots = map[string]bool{
	"top": true, "bottom": true, "full_body": true, "gloves": true, "shoes": true, "cape": true,
}

var validMaterialKinds = map[string]bool{
	"": true, "none": true, "cloth": true, "leather": true, "iron": true, "steel": true,
	"chain": true, "brass": true, "gold": true, "ivory": true, "wood": true,
}

var validPatternKinds = map[string]bool{
	"": true, "none": true, "stripe": true, "checker": true, "trim_bands": true, "embroidery": true,
	"rivets": true, "chainmail": true, "lacing": true, "bib": true, "straps": true, "stole": true,
}

var validFoldKinds = map[string]bool{
	"": true, "none": true, "drape": true, "pleat": true, "horizontal_creases": true,
}

var validWearKinds = map[string]bool{
	"": true, "none": true, "faded": true, "patched": true, "stained": true, "frayed": true,
}

var validCollars = map[string]bool{"": true, "high": true, "round": true, "vneck": true}
var validSleeves = map[string]bool{"": true, "full": true, "three_quarter": true, "short": true, "none": true}
var validHems = map[string]bool{"": true, "waist": true, "tunic": true, "coat": true, "robe": true}

// ParseGearRecipes parses, validates and resolves token ramps for a raw YAML payload.
func ParseGearRecipes(raw []byte) (*GearRecipeBook, error) {
	var book GearRecipeBook
	if err := yaml.Unmarshal(raw, &book); err != nil {
		return nil, fmt.Errorf("parse equipment_recipes.yaml: %w", err)
	}
	book.ByID = make(map[string]GearRecipe, len(book.Recipes))
	for i := range book.Recipes {
		r := &book.Recipes[i]
		if err := resolveRecipeTokens(r); err != nil {
			return nil, fmt.Errorf("equipment_recipes.yaml recipe %q: %w", r.ID, err)
		}
		if err := validateGearRecipe(*r); err != nil {
			return nil, fmt.Errorf("equipment_recipes.yaml recipe %q: %w", r.ID, err)
		}
		if _, dup := book.ByID[r.ID]; dup {
			return nil, fmt.Errorf("equipment_recipes.yaml: duplicate recipe id %q", r.ID)
		}
		book.ByID[r.ID] = *r
	}
	return &book, nil
}

func resolveTokenRamp(token string, ramp [3]uint32, field string) ([3]uint32, error) {
	if token != "" {
		def, ok := LookupGearToken(token)
		if !ok {
			return ramp, fmt.Errorf("unknown %s token %q", field, token)
		}
		if ramp[0] == 0 && ramp[1] == 0 && ramp[2] == 0 {
			return def.Ramp, nil
		}
	}
	return ramp, nil
}

func resolveRecipeTokens(r *GearRecipe) error {
	ramp, err := resolveTokenRamp(r.PrimaryToken, r.PrimaryRamp, "primary")
	if err != nil {
		return err
	}
	r.PrimaryRamp = ramp
	ramp, err = resolveTokenRamp(r.TrimToken, r.TrimRamp, "trim")
	if err != nil {
		return err
	}
	r.TrimRamp = ramp
	ramp, err = resolveTokenRamp(r.AccentToken, r.AccentRamp, "accent")
	if err != nil {
		return err
	}
	r.AccentRamp = ramp
	return nil
}

func isValidRecipeID(id string) bool {
	if id == "" {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			continue
		}
		return false
	}
	return true
}

func validateGearRecipe(r GearRecipe) error {
	if !isValidRecipeID(r.ID) {
		return fmt.Errorf("invalid id %q (want lowercase snake/kebab)", r.ID)
	}
	if r.Version < 0 || r.Version > 2 {
		return fmt.Errorf("unsupported version %d", r.Version)
	}
	if !validRecipeSlots[r.Slot] {
		return fmt.Errorf("invalid slot %q", r.Slot)
	}
	if !validCollars[r.Collar] {
		return fmt.Errorf("invalid collar %q", r.Collar)
	}
	if !validSleeves[r.Sleeve] {
		return fmt.Errorf("invalid sleeve %q", r.Sleeve)
	}
	if !validHems[r.Hem] {
		return fmt.Errorf("invalid hem %q", r.Hem)
	}
	if r.Thickness < 0 {
		return fmt.Errorf("invalid negative thickness %v", r.Thickness)
	}
	if r.PrimaryToken != "" {
		if _, ok := LookupGearToken(r.PrimaryToken); !ok {
			return fmt.Errorf("unknown primary token %q", r.PrimaryToken)
		}
	}
	if r.TrimToken != "" {
		if _, ok := LookupGearToken(r.TrimToken); !ok {
			return fmt.Errorf("unknown trim token %q", r.TrimToken)
		}
	}
	if r.AccentToken != "" {
		if _, ok := LookupGearToken(r.AccentToken); !ok {
			return fmt.Errorf("unknown accent token %q", r.AccentToken)
		}
	}
	if !validMaterialKinds[r.Material.Kind] {
		return fmt.Errorf("invalid material.kind %q", r.Material.Kind)
	}
	if !validMaterialKinds[r.AccentMat.Kind] {
		return fmt.Errorf("invalid accent_material.kind %q", r.AccentMat.Kind)
	}
	if !validPatternKinds[r.Pattern.Kind] {
		return fmt.Errorf("invalid pattern.kind %q", r.Pattern.Kind)
	}
	if r.Pattern.Token != "" {
		if _, ok := LookupGearToken(r.Pattern.Token); !ok {
			return fmt.Errorf("unknown pattern.token %q", r.Pattern.Token)
		}
	}
	if r.Pattern.Scale < 0 {
		return fmt.Errorf("invalid pattern.scale %d", r.Pattern.Scale)
	}
	if !validFoldKinds[r.Folds.Kind] {
		return fmt.Errorf("invalid folds.kind %q", r.Folds.Kind)
	}
	if r.Folds.Count < 0 || r.Folds.Strength < 0 || r.Folds.Strength > 1 {
		return fmt.Errorf("invalid folds spec %+v", r.Folds)
	}
	if !validWearKinds[r.Wear.Kind] {
		return fmt.Errorf("invalid wear.kind %q", r.Wear.Kind)
	}
	if r.Wear.Amount < 0 || r.Wear.Amount > 1 {
		return fmt.Errorf("invalid wear.amount %v", r.Wear.Amount)
	}
	seenVariants := map[string]bool{}
	for _, v := range r.Variants {
		if v.ID == "" {
			return fmt.Errorf("variant missing id")
		}
		if seenVariants[v.ID] {
			return fmt.Errorf("duplicate variant id %q", v.ID)
		}
		seenVariants[v.ID] = true
		if v.Wear != "" && !validWearKinds[v.Wear] {
			return fmt.Errorf("variant %q invalid wear %q", v.ID, v.Wear)
		}
		for k, tok := range v.Overrides {
			if _, ok := LookupGearToken(tok); !ok {
				return fmt.Errorf("variant %q token override %s=%q unknown", v.ID, k, tok)
			}
		}
	}
	return nil
}
