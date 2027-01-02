// Command export dumps the Go data loader's static catalogs as one
// deterministic JSON document (catalog_export.json) so the Blood port can
// consume real game data without parsing YAML.
//
// Usage (from repo root):
//
//	go run ./docs/BLOOD_PORT_SPECS/golden/export
//
// Optional: -out <file> overrides the output path (default: catalog_export.json
// next to this tool, i.e. in golden/).
//
// Everything is produced by the real loaders: data.LoadCatalog (classes,
// items, cities incl. town_map/wilds_map, monsters, quests, legacy npcs.yaml
// NPCs, npc_roster.yaml roster), data.LoadGearBindings (equipment_bindings.yaml)
// and data.LoadGearRecipes (equipment_recipes.yaml incl. resolved variants).
// Structs are re-serialized through their yaml tags so keys stay snake_case
// and language-neutral; maps marshal with sorted keys.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/silverogic/consolord/internal/data"
	"gopkg.in/yaml.v3"
)

func gitCommit() string {
	out, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "unknown"
	}
	for len(out) > 0 && (out[len(out)-1] == '\n' || out[len(out)-1] == '\r') {
		out = out[:len(out)-1]
	}
	return string(out)
}

func selfDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	return filepath.Dir(file)
}

// dumpAll re-serializes a loaded Go value through its yaml tags and returns
// the equivalent JSON-ready value (map[string]any / []any / scalars). This
// keeps snake_case field names without requiring json tags on data structs.
func dumpAll(v any) (any, error) {
	y, err := yaml.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	if err := yaml.Unmarshal(y, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func main() {
	outPath := flag.String("out", "", "output file (default: catalog_export.json in golden/)")
	flag.Parse()
	dst := *outPath
	if dst == "" {
		dst = filepath.Join(filepath.Dir(selfDir()), "catalog_export.json")
	}

	cat, err := data.LoadCatalog()
	if err != nil {
		fmt.Fprintln(os.Stderr, "LoadCatalog:", err)
		os.Exit(1)
	}
	bindings, err := data.LoadGearBindings()
	if err != nil {
		fmt.Fprintln(os.Stderr, "LoadGearBindings:", err)
		os.Exit(1)
	}
	recipes, err := data.LoadGearRecipes()
	if err != nil {
		fmt.Fprintln(os.Stderr, "LoadGearRecipes:", err)
		os.Exit(1)
	}

	doc := map[string]any{
		"fixture": "catalog_export",
		"version": 1,
		"source": map[string]any{
			"repo":       "consolord",
			"commit":     gitCommit(),
			"generated_by": "docs/BLOOD_PORT_SPECS/golden/export",
		},
		"notes": []string{
			"All sections are dumped from the Go loaders (data.LoadCatalog / LoadGearBindings / LoadGearRecipes); keys are the yaml field names (snake_case).",
			"classes[].weapon_fit/armor_fit are the fit tables; *_default is the fallback for unlisted classes (see ClassDef.WeaponFitFor/ArmorFitFor).",
			"cities[].town_map/wilds_map are verbatim ASCII rows; '@' marks the spawn tile (replaced by '.' at load).",
			"npcs = legacy npcs.yaml single-N town NPCs; npc_roster = npc_roster.yaml multi-NPC roster (placement/schedule/services/dialogues).",
			"equipment_bindings = equipment_bindings.yaml outfit->slot/companion-gear table; equipment_recipes = equipment_recipes.yaml canonical recipes plus resolved variants (ExpandedRecipes).",
		},
	}

	sections := map[string]any{
		"classes":     cat.Classes,
		"items":       cat.Items,
		"cities":      cat.Cities,
		"monsters":    cat.Monsters,
		"quests":      cat.Quests,
		"npcs":        cat.NPCs,
		"npc_roster":  cat.RosterNPCs,
		"equipment_bindings": map[string]any{
			"outfits":        bindings.Outfits,
			"back_aliases":   bindings.BackAliases,
			"weapon_aliases": bindings.WeaponAliases,
		},
		"equipment_recipes": recipes.ExpandedRecipes,
	}
	for k, v := range sections {
		out, err := dumpAll(v)
		if err != nil {
			fmt.Fprintf(os.Stderr, "export %s: %v\n", k, err)
			os.Exit(1)
		}
		doc[k] = out
	}

	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal:", err)
		os.Exit(1)
	}
	b = append(b, '\n')
	if err := os.WriteFile(dst, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", dst)
}
