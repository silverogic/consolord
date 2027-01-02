package data

import (
	_ "embed"
	"fmt"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed equipment_recipes.yaml
var equipmentRecipesYAML []byte

// GearRecipe defines a declarative YAML recipe for one of the 6 body-hugging
// procedural equipment slots (top, bottom, full_body, gloves, shoes, cape).
type GearRecipe struct {
	ID          string    `yaml:"id"`
	Slot        string    `yaml:"slot"`      // "top", "bottom", "full_body", "gloves", "shoes", "cape"
	Thickness   float64   `yaml:"thickness"` // +logical px thickness over base body (0.8..2.0)
	Collar      string    `yaml:"collar"`    // "high", "round", "vneck"
	Sleeve      string    `yaml:"sleeve"`    // "full", "three_quarter", "short", "none"
	Hem         string    `yaml:"hem"`       // "waist", "tunic", "coat", "robe"
	Belt        bool      `yaml:"belt"`
	Pauldrons   bool      `yaml:"pauldrons"`
	PrimaryRamp [3]uint32 `yaml:"primary_ramp"` // [shadow, mid, highlight] 0xRRGGBB
	TrimRamp    [3]uint32 `yaml:"trim_ramp"`    // [shadow, mid, highlight] 0xRRGGBB
	AccentRamp  [3]uint32 `yaml:"accent_ramp"`  // optional tabard/sash/shirt ramp
	// Optional garment silhouette features (zero values keep legacy recipes unchanged).
	Bib    bool `yaml:"bib"`    // overalls chest bib panel over the base shirt
	Straps bool `yaml:"straps"` // overalls shoulder straps
	Stole  bool `yaml:"stole"`  // vertical clerical stole bands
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

// LoadGearRecipes parses and caches the embedded equipment_recipes.yaml catalog.
func LoadGearRecipes() (*GearRecipeBook, error) {
	recipeBookOnce.Do(func() {
		var book GearRecipeBook
		if err := yaml.Unmarshal(equipmentRecipesYAML, &book); err != nil {
			recipeBookErr = fmt.Errorf("parse equipment_recipes.yaml: %w", err)
			return
		}
		book.ByID = make(map[string]GearRecipe, len(book.Recipes))
		for _, r := range book.Recipes {
			book.ByID[r.ID] = r
		}
		recipeBook = &book
	})
	return recipeBook, recipeBookErr
}
