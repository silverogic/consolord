package gfx

import (
	"image"
	"strings"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

// TestGearVariantBudget enforces the explicit-variant budget contract:
// <=12 variants per recipe, <=300 total recipe instances (base + variants),
// deterministic <base>_<variant> IDs, and global uniqueness.
func TestGearVariantBudget(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	if len(book.ExpandedRecipes) > data.MaxGearRecipeInstances {
		t.Fatalf("expanded recipe count %d exceeds budget %d", len(book.ExpandedRecipes), data.MaxGearRecipeInstances)
	}
	seenFull := map[string]bool{}
	totalVariants := 0
	for _, r := range book.ExpandedRecipes {
		if seenFull[r.ID] {
			t.Errorf("duplicate expanded recipe ID %q", r.ID)
		}
		seenFull[r.ID] = true
		if r.BaseID == "" {
			if len(r.Variants) > data.MaxGearVariantsPerRecipe {
				t.Errorf("%s declares %d variants > budget %d", r.ID, len(r.Variants), data.MaxGearVariantsPerRecipe)
			}
			continue
		}
		totalVariants++
		if r.ID != r.BaseID+"_"+r.VariantID {
			t.Errorf("variant ID %q does not follow <base>_<variant> rule (base=%q variant=%q)", r.ID, r.BaseID, r.VariantID)
		}
		if base, ok := book.ByID[r.BaseID]; !ok || base.BaseID != "" {
			t.Errorf("variant %q base %q missing or itself a variant", r.ID, r.BaseID)
		}
	}
	if totalVariants == 0 {
		t.Fatal("no explicit variants resolved")
	}
	if len(book.Recipes)+totalVariants != len(book.ExpandedRecipes) {
		t.Errorf("expanded count %d != base %d + variants %d", len(book.ExpandedRecipes), len(book.Recipes), totalVariants)
	}

	// The parser must reject a recipe declaring more than 12 explicit variants.
	var sb strings.Builder
	sb.WriteString("recipes:\n  - id: over_budget\n    slot: top\n    primary_token: cloth_linen\n    trim_token: leather\n    variants:\n")
	for i := 0; i < data.MaxGearVariantsPerRecipe+1; i++ {
		sb.WriteString("      - id: v")
		sb.WriteString(string(rune('a' + i)))
		sb.WriteString("\n        tokens: { primary_token: cloth_linen }\n")
	}
	if _, err := data.ParseGearRecipes([]byte(sb.String())); err == nil {
		t.Error("parser accepted recipe with >12 variants")
	}

	// Cross-recipe duplicate full variant IDs must fail deterministically.
	dup := []byte(`recipes:
  - id: base_a
    slot: top
    primary_token: cloth_linen
    trim_token: leather
    variants:
      - id: worn
  - id: base_a_worn
    slot: top
    primary_token: cloth_linen
    trim_token: leather
`)
	if _, err := data.ParseGearRecipes(dup); err == nil {
		t.Error("parser accepted variant ID colliding with a base recipe ID")
	}
}

func TestGearVariantResolution(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	bindings, err := data.LoadGearBindings()
	if err != nil {
		t.Fatalf("LoadGearBindings: %v", err)
	}

	// Region/tier/wear/emblem variant axes all resolve explicit metadata.
	cases := []struct {
		id         string
		base       string
		primary    string
		trim       string
		accent     string
		wearKind   string
		emblem     string
		tagContain string
	}{
		{"guard_uniform_alderbury", "guard_uniform", "chain", "brass", "city_alderbury", "faded", "sheaf", "region"},
		{"guard_uniform_winchester", "guard_uniform", "chain", "gold", "city_winchester", "faded", "sheaf", "city"},
		{"knight_plate_gold", "knight_plate", "gold", "gold", "cloth_royal_blue", "none", "lion", "tier"},
		{"knight_plate_worn", "knight_plate", "steel_plate", "brass", "cloth_royal_blue", "frayed", "lion", "wear"},
		{"knight_plate_heraldic", "knight_plate", "steel_plate", "brass", "cloth_royal_blue", "none", "star", "emblem"},
		{"tavern_overalls_worn", "tavern_overalls", "cloth_miller", "leather_overalls", "cloth_cream", "frayed", "", "wear"},
		{"pack_traveler", "pack", "leather_commoner", "leather_dark", "", "stained", "", "bag"},
	}
	for _, tc := range cases {
		r, ok := book.ByID[tc.id]
		if !ok {
			t.Errorf("variant %q missing from recipe book", tc.id)
			continue
		}
		if r.BaseID != tc.base || r.VariantID == "" {
			t.Errorf("%s BaseID/VariantID = %q/%q, want base %q", tc.id, r.BaseID, r.VariantID, tc.base)
		}
		if r.PrimaryToken != tc.primary || r.TrimToken != tc.trim || r.AccentToken != tc.accent {
			t.Errorf("%s tokens = %q/%q/%q, want %q/%q/%q", tc.id, r.PrimaryToken, r.TrimToken, r.AccentToken, tc.primary, tc.trim, tc.accent)
		}
		if tc.wearKind != "" && r.Wear.Kind != tc.wearKind {
			t.Errorf("%s wear.kind = %q, want %q", tc.id, r.Wear.Kind, tc.wearKind)
		}
		if r.Emblem != tc.emblem {
			t.Errorf("%s emblem = %q, want %q", tc.id, r.Emblem, tc.emblem)
		}
		if tc.tagContain != "" {
			found := false
			for _, tag := range r.VariantTags {
				if tag == tc.tagContain {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s variant tags %v missing %q", tc.id, r.VariantTags, tc.tagContain)
			}
		}
		// Token overwrite must resolve to the token's library ramp, not the base ramp.
		want, ok := data.LookupGearToken(tc.primary)
		if !ok {
			t.Fatalf("unknown token %q", tc.primary)
		}
		if r.PrimaryRamp != want.Ramp {
			t.Errorf("%s primary ramp = %x, want token ramp %x", tc.id, r.PrimaryRamp, want.Ramp)
		}
	}

	// Bindings for variant outfits inherit the base recipe companions.
	b, ok := bindings.LookupOutfitBinding("guard_uniform_winchester")
	if !ok || b.Shoes == "" || b.Gloves == "" {
		t.Errorf("variant outfit binding not inherited: %+v ok=%v", b, ok)
	}
	spec := data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "short", HairColor: "brown", Face: "calm", Head: "short", Outfit: "tavern_overalls_worn"}
	recs := resolveEquippedRecipes(spec)
	if got := recs[SlotTop]; got.ID != "tavern_overalls_worn" {
		t.Errorf("tavern_overalls_worn top resolved %q", got.ID)
	}
	if got := recs[SlotBottom]; got.ID != "tavern_overalls_bottom" {
		t.Errorf("tavern_overalls_worn bottom resolved %q", got.ID)
	}
	if got := recs[SlotShoes]; got.ID != "commoner_boots" {
		t.Errorf("tavern_overalls_worn shoes resolved %q", got.ID)
	}

	// Back aliases resolve to pack variants and render visibly in hybrid mode.
	if got := bindings.NormalizeBackID("traveler_pack"); got != "pack_traveler" {
		t.Errorf("traveler_pack alias = %q, want pack_traveler", got)
	}
	if got := bindings.NormalizeBackID("merchant_pack"); got != "pack_merchant" {
		t.Errorf("merchant_pack alias = %q, want pack_merchant", got)
	}
	baseSpec := data.AvatarSpec{BodyType: "balanced", Skin: "warm", HairStyle: "short", HairColor: "brown", Face: "calm", Head: "short", Outfit: "archer_tunic"}
	variantSpec := baseSpec
	variantSpec.Outfit = "guard_uniform_winchester"
	baseOutSpec := baseSpec
	baseOutSpec.Outfit = "guard_uniform"
	pose := MotionPose{Action: MotionIdle, Frame: "idle", Facing: DirDown, ScaleY: 1}
	imBase, err := RenderAvatarCPU(baseOutSpec, pose, 2)
	if err != nil {
		t.Fatal(err)
	}
	imVar, err := RenderAvatarCPU(variantSpec, pose, 2)
	if err != nil {
		t.Fatal(err)
	}
	if string(imBase.Pix) == string(imVar.Pix) {
		t.Error("guard_uniform_winchester rendered identical to base guard_uniform")
	}
}

func TestGearVariantsQA(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	res, err := BuildGearPipeline(DefaultGearPipelineOptions())
	if err != nil {
		t.Fatalf("BuildGearPipeline: %v", err)
	}
	if res.QA.Failures != 0 || res.QA.Warnings != 0 {
		t.Fatalf("variant matrix QA not clean: failures=%d warnings=%d issues=%+v", res.QA.Failures, res.QA.Warnings, res.QA.Issues)
	}
	wantVariants := 0
	for _, r := range book.ExpandedRecipes {
		if r.VariantID != "" {
			wantVariants++
		}
	}
	if res.Catalog.VariantCount != wantVariants || wantVariants == 0 {
		t.Errorf("catalog variant count = %d, want %d", res.Catalog.VariantCount, wantVariants)
	}
	if res.Catalog.BaseRecipeCount != len(book.Recipes) {
		t.Errorf("catalog base recipe count = %d, want %d", res.Catalog.BaseRecipeCount, len(book.Recipes))
	}
	if len(res.Catalog.Variants) != wantVariants {
		t.Errorf("catalog variants list = %d entries, want %d", len(res.Catalog.Variants), wantVariants)
	}
	// Every variant x body x dir layer is rendered through the same QA bar.
	wantLayers := len(book.ExpandedRecipes) * len(AllBodyTypes) * 3
	if len(res.Layers) != wantLayers {
		t.Errorf("layers = %d, want %d", len(res.Layers), wantLayers)
	}
	// Variant contact sheet must exist and contain pixels.
	sheet, ok := res.Sheets["sheets/gear_variants.png"]
	if !ok || sheet == nil {
		t.Fatal("missing sheets/gear_variants.png")
	}
	if measureGearImage(sheet).OpaquePixels == 0 {
		t.Error("gear_variants.png is empty")
	}
	// Catalog JSON and markdown both list variants.
	if !strings.Contains(string(res.CatalogJSON), `"variant_id": "winchester"`) {
		t.Error("catalog.json missing variant metadata")
	}
	if !strings.Contains(string(res.CatalogMD), "`guard_uniform_winchester`") ||
		!strings.Contains(string(res.CatalogMD), "`knight_plate_gold`") {
		t.Error("catalog.md missing variant rows")
	}
	// Canonical-only selection preserves the 32 base recipes (no-variant path).
	canonical, err := BuildGearPipeline(GearPipelineOptions{BodyTypes: []string{"balanced"}, Dirs: []string{"down"}, Variants: []string{"canonical"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(canonical.Layers) != len(book.Recipes) {
		t.Errorf("canonical layers = %d, want %d", len(canonical.Layers), len(book.Recipes))
	}
	if canonical.Catalog.VariantCount != 0 {
		t.Errorf("canonical variant count = %d, want 0", canonical.Catalog.VariantCount)
	}
	// Explicit selection by variant short ID or full recipe ID.
	picked, err := BuildGearPipeline(GearPipelineOptions{BodyTypes: []string{"balanced"}, Dirs: []string{"down"}, Variants: []string{"winchester,knight_plate_gold"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(picked.Layers) != 2 {
		t.Errorf("picked layers = %d, want 2", len(picked.Layers))
	}
	if _, err := BuildGearPipeline(GearPipelineOptions{BodyTypes: []string{"balanced"}, Dirs: []string{"down"}, Variants: []string{"nope"}}); err == nil {
		t.Error("unknown variant selection should fail")
	}
}

// TestGearVariantLayersDiffer guards against variants that silently resolve to
// the base recipe pixels and verifies per-variant palette QA matches the base.
func TestGearVariantLayersDiffer(t *testing.T) {
	book, err := data.LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	poseDown := MotionPose{Action: MotionIdle, Facing: DirDown, ScaleY: 1}
	for _, r := range book.ExpandedRecipes {
		if r.VariantID == "" {
			continue
		}
		base := book.ByID[r.BaseID]
		imBase := RenderGearLayerCPU(base, poseDown, BaseCharacterSpec())
		imVar := RenderGearLayerCPU(r, poseDown, BaseCharacterSpec())
		if imVar.Bounds() != image.Rect(0, 0, 128, 160) {
			t.Errorf("%s bounds = %v", r.ID, imVar.Bounds())
		}
		if string(imBase.Pix) == string(imVar.Pix) {
			t.Errorf("variant %s renders identical to base %s", r.ID, r.BaseID)
		}
		m := measureGearImage(imVar)
		if issues := checkGearLayerQA(r, imVar, m); len(issues) > 0 {
			t.Errorf("variant %s QA issues on down/balanced: %+v", r.ID, issues)
		}
	}
}
