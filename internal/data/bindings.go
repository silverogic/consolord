package data

import (
	"fmt"
	"sync"

	"gopkg.in/yaml.v3"
)

// GearBinding maps a wearable outfit ID to its slot and companion gear recipes.
// The table lives in embedded YAML so adding an NPC outfit does not require
// editing renderer switch statements.
type GearBinding struct {
	ID       string `yaml:"id"`
	Slot     string `yaml:"slot"`
	Bottom   string `yaml:"bottom,omitempty"`
	Gloves   string `yaml:"gloves,omitempty"`
	Shoes    string `yaml:"shoes,omitempty"`
	Wearable string `yaml:"wearable,omitempty"` // "tunic" (default) or "robe"
}

// GearBindings is the parsed equipment_bindings.yaml catalog.
type GearBindings struct {
	Outfits       []GearBinding     `yaml:"outfits"`
	BackAliases   map[string]string `yaml:"back_aliases"`
	WeaponAliases map[string]string `yaml:"weapon_aliases"`
	ByID          map[string]GearBinding
	OutfitByID    map[string]GearBinding
}

var (
	bindingsOnce sync.Once
	bindingsBook *GearBindings
	bindingsErr  error
)

// LoadGearBindings parses and caches the embedded equipment_bindings.yaml table.
func LoadGearBindings() (*GearBindings, error) {
	bindingsOnce.Do(func() {
		raw, err := dataFS.ReadFile("equipment_bindings.yaml")
		if err != nil {
			bindingsErr = fmt.Errorf("read equipment_bindings.yaml: %w", err)
			return
		}
		var book GearBindings
		if err := yaml.Unmarshal(raw, &book); err != nil {
			bindingsErr = fmt.Errorf("parse equipment_bindings.yaml: %w", err)
			return
		}
		book.ByID = make(map[string]GearBinding, len(book.Outfits))
		book.OutfitByID = make(map[string]GearBinding, len(book.Outfits))
		for _, b := range book.Outfits {
			if b.ID == "" {
				bindingsErr = fmt.Errorf("equipment_bindings.yaml: outfit binding missing id")
				return
			}
			if _, dup := book.ByID[b.ID]; dup {
				bindingsErr = fmt.Errorf("equipment_bindings.yaml: duplicate outfit binding %q", b.ID)
				return
			}
			book.ByID[b.ID] = b
			book.OutfitByID[b.ID] = b
		}
		if book.BackAliases == nil {
			book.BackAliases = map[string]string{}
		}
		if book.WeaponAliases == nil {
			book.WeaponAliases = map[string]string{}
		}
		bindingsBook = &book
	})
	return bindingsBook, bindingsErr
}

// LookupOutfitBinding returns the binding for an outfit ID. Resolved variant
// recipe IDs (e.g. guard_uniform_winchester, tavern_overalls_worn) inherit the
// companion bindings of their canonical base recipe.
func (b *GearBindings) LookupOutfitBinding(id string) (GearBinding, bool) {
	if b == nil || id == "" {
		return GearBinding{}, false
	}
	if v, ok := b.ByID[id]; ok {
		return v, true
	}
	if book, err := LoadGearRecipes(); err == nil && book != nil {
		if r, ok := book.ByID[id]; ok && r.BaseID != "" && r.BaseID != id {
			return b.LookupOutfitBinding(r.BaseID)
		}
	}
	return GearBinding{}, false
}

// NormalizeBackID maps a legacy back/cape avatar_part or PNG ID to its recipe ID.
func (b *GearBindings) NormalizeBackID(id string) string {
	if b == nil || id == "" {
		return id
	}
	if v, ok := b.BackAliases[id]; ok && v != "" {
		return v
	}
	return id
}

// NormalizeWeaponID maps a legacy weapon avatar_part/PNG ID through the alias table.
func (b *GearBindings) NormalizeWeaponID(id string) string {
	if b == nil || id == "" {
		return id
	}
	if v, ok := b.WeaponAliases[id]; ok && v != "" {
		return v
	}
	return id
}
