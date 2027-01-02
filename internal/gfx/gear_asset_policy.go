package gfx

import (
	"fmt"
	"sort"
	"strings"

	"github.com/silverogic/consolord/internal/data"
)

// legacyOutfitPNGIDs lists the 8 legacy one-shot outfit PNGs removed in P2-3.
// Every one of them must be replaced by a procedural gear recipe and must not
// be embedded or present in the paperdoll asset tree.
var legacyOutfitPNGIDs = []string{
	"archer_tunic", "captain_coat", "knight_plate", "mage_robe",
	"merchant_coat", "miller_tunic", "scholar_robe", "smith_apron",
}

// requiredEmbeddedHeadWeapons is the explicit P2 paperdoll PNG policy: only
// silhouette-distinct headgear and weapons stay as hand-authored PNGs.
var requiredEmbeddedHeadWeapons = map[string][]string{
	"head": {
		"straw_hat", "iron_helm", "ranger_hood", "tricorn_hat", "wizard_hat",
		"scholar_cap", "bishop_mitre",
	},
	"weapon": {
		"knight_sword", "archer_bow", "merchant_dagger", "mage_staff", "wheat_sack",
		"forge_hammer", "spyglass", "tome", "walking_cane", "grip", "grip_leather", "grip_steel",
	},
}

// VerifyGearAssetPolicy checks the P2-3 asset contract:
//   - legacy outfit/back PNG directories are gone from the embedded tree;
//   - the 8 legacy outfits are all replaced by procedural recipes;
//   - only silhouette-distinct head/weapon PNGs remain embedded (incl. walking_cane);
//   - every outfit binding resolves and back aliases target cape recipes;
//   - explicit variants obey ID/budget rules.
func VerifyGearAssetPolicy() error {
	entries, err := assetsFS.ReadDir("assets/sprites/paperdoll")
	if err != nil {
		return fmt.Errorf("read embedded paperdoll dir: %w", err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			return fmt.Errorf("unexpected loose paperdoll PNG %q (only head/ and weapon/ are allowed)", e.Name())
		}
	}
	sort.Strings(dirs)
	if len(dirs) != 2 || dirs[0] != "head" || dirs[1] != "weapon" {
		return fmt.Errorf("paperdoll embedded directories = %v, want [head weapon] (legacy outfit/back PNG policy)", dirs)
	}
	for sub, names := range requiredEmbeddedHeadWeapons {
		shown := map[string]bool{}
		for _, n := range names {
			shown[n] = true
			raw, err := assetsFS.ReadFile("assets/sprites/paperdoll/" + sub + "/" + n + ".png")
			if err != nil || len(raw) == 0 {
				return fmt.Errorf("missing embedded paperdoll %s/%s.png: %v", sub, n, err)
			}
		}
		subEntries, err := assetsFS.ReadDir("assets/sprites/paperdoll/" + sub)
		if err != nil {
			return err
		}
		for _, e := range subEntries {
			name := strings.TrimSuffix(e.Name(), ".png")
			if e.IsDir() || strings.HasSuffix(name, "_side") || strings.HasSuffix(name, "_up") {
				continue
			}
			if !strings.HasSuffix(e.Name(), ".png") {
				continue
			}
			if !shown[name] {
				return fmt.Errorf("unexpected embedded %s PNG %q not listed in P2 asset policy", sub, e.Name())
			}
		}
	}

	book, err := data.LoadGearRecipes()
	if err != nil {
		return fmt.Errorf("load gear recipes: %w", err)
	}
	for _, id := range legacyOutfitPNGIDs {
		r, ok := book.ByID[id]
		if !ok || r.BaseID != "" {
			return fmt.Errorf("legacy outfit %q missing procedural recipe replacement", id)
		}
		if r.Slot != "top" && r.Slot != "full_body" {
			return fmt.Errorf("legacy outfit %q replacement slot = %q, want top/full_body", id, r.Slot)
		}
	}
	// Legacy outfit/back PNG files must not exist in the source tree either;
	// checked indirectly through the embed FS above plus explicit missing dirs.
	for _, gone := range []string{"assets/sprites/paperdoll/outfit", "assets/sprites/paperdoll/back"} {
		if _, err := assetsFS.ReadDir(gone); err == nil {
			return fmt.Errorf("legacy asset directory %s still embedded", gone)
		}
	}

	bindings, err := data.LoadGearBindings()
	if err != nil {
		return fmt.Errorf("load gear bindings: %w", err)
	}
	for _, r := range book.Recipes {
		if r.Slot != "top" && r.Slot != "full_body" {
			continue
		}
		b, ok := bindings.LookupOutfitBinding(r.ID)
		if !ok {
			return fmt.Errorf("outfit recipe %q missing binding", r.ID)
		}
		if b.Slot != r.Slot {
			return fmt.Errorf("binding %q slot=%q recipe slot=%q", r.ID, b.Slot, r.Slot)
		}
	}
	for from, to := range bindings.BackAliases {
		r, ok := book.ByID[to]
		if !ok || r.Slot != "cape" {
			return fmt.Errorf("back alias %q -> %q is not a cape recipe", from, to)
		}
	}
	var baseCount, variantCount int
	seen := map[string]bool{}
	for _, r := range book.ExpandedRecipes {
		if seen[r.ID] {
			return fmt.Errorf("duplicate expanded recipe id %q", r.ID)
		}
		seen[r.ID] = true
		if r.BaseID == "" {
			baseCount++
			if len(r.Variants) > data.MaxGearVariantsPerRecipe {
				return fmt.Errorf("recipe %q variants=%d exceed budget %d", r.ID, len(r.Variants), data.MaxGearVariantsPerRecipe)
			}
			continue
		}
		variantCount++
		if r.ID != r.BaseID+"_"+r.VariantID {
			return fmt.Errorf("variant %q breaks <base>_<variant> id rule", r.ID)
		}
	}
	if len(book.ExpandedRecipes) > data.MaxGearRecipeInstances {
		return fmt.Errorf("expanded recipes=%d exceed budget %d", len(book.ExpandedRecipes), data.MaxGearRecipeInstances)
	}
	if baseCount != len(book.Recipes) || baseCount+variantCount != len(book.ExpandedRecipes) {
		return fmt.Errorf("recipe counts inconsistent: base=%d variants=%d expanded=%d", baseCount, variantCount, len(book.ExpandedRecipes))
	}
	return nil
}
