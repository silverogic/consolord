package data

import (
	"strings"
	"testing"
)

func TestGearRecipesV2TokensAndBackCompat(t *testing.T) {
	book, err := LoadGearRecipes()
	if err != nil {
		t.Fatalf("LoadGearRecipes: %v", err)
	}
	if len(book.Recipes) < 25 {
		t.Fatalf("expected >=25 recipes, got %d", len(book.Recipes))
	}
	if strings.Contains(string(equipmentRecipesYAML), "_ramp:") {
		t.Fatalf("equipment_recipes.yaml must use palette tokens instead of raw ramp hex")
	}
	if strings.Contains(strings.ToLower(string(equipmentRecipesYAML)), "0x") {
		t.Fatalf("equipment_recipes.yaml still contains raw hex colors")
	}

	// All migrated recipes carry tokens and resolve to non-zero ramps.
	for _, r := range book.Recipes {
		if r.Version != 2 {
			t.Errorf("%s version = %d, want 2", r.ID, r.Version)
		}
		if r.PrimaryToken == "" {
			t.Errorf("%s missing primary_token", r.ID)
		}
		if r.TrimToken == "" {
			t.Errorf("%s missing trim_token", r.ID)
		}
		if r.PrimaryRamp == [3]uint32{} {
			t.Errorf("%s resolved primary ramp is zero", r.ID)
		}
		if r.TrimRamp == [3]uint32{} {
			t.Errorf("%s resolved trim ramp is zero", r.ID)
		}
	}

	// Token migration must be visually identical to the legacy raw hex values.
	wantRamps := map[string][3]uint32{
		"knight_plate":            {0x3C394E, 0x6F7694, 0xC6D2E2},
		"knight_plate_trim":       {0x8A5C24, 0xD4A042, 0xFFE38A},
		"archer_tunic":            {0x234227, 0x3E6E3C, 0x6BA05B},
		"bishop_robe":             {0xB7B1A4, 0xE6E1D6, 0xFAF7F0},
		"bishop_robe_trim":        {0x8A5C24, 0xD4A042, 0xFFE38A},
		"tavern_overalls":         {0x8A745C, 0xC2A980, 0xEAD7B2},
		"tavern_overalls_acc":     {0xC9C0AE, 0xF1E9D6, 0xFFFDF5},
		"miller_tunic_bottom":     {0x6E604B, 0xA89578, 0xD9C7A8},
		"smith_apron_bottom":      {0x44322A, 0x6E5042, 0x9C7560},
		"smith_apron_bottom_trim": {0x3C394E, 0x646783, 0xB9C1D1},
	}
	for key, want := range wantRamps {
		id := key
		field := "primary"
		if strings.HasSuffix(key, "_trim") {
			id = strings.TrimSuffix(key, "_trim")
			field = "trim"
		} else if strings.HasSuffix(key, "_acc") {
			id = strings.TrimSuffix(key, "_acc")
			field = "accent"
		}
		r, ok := book.ByID[id]
		if !ok {
			t.Fatalf("missing recipe %q", id)
		}
		var got [3]uint32
		switch field {
		case "trim":
			got = r.TrimRamp
		case "accent":
			got = r.AccentRamp
		default:
			got = r.PrimaryRamp
		}
		if got != want {
			t.Errorf("%s %s ramp = %x, want %x", id, field, got, want)
		}
	}
}

func TestParseGearRecipesLegacyAndValidation(t *testing.T) {
	// Legacy raw-ramp recipes still parse and retain their explicit ramp override.
	legacy := []byte(`recipes:
  - id: legacy_piece
    slot: top
    thickness: 1.1
    primary_ramp: [0x111111, 0x222222, 0x333333]
    trim_ramp: [0x444444, 0x555555, 0x666666]
`)
	book, err := ParseGearRecipes(legacy)
	if err != nil {
		t.Fatalf("legacy parse failed: %v", err)
	}
	r := book.ByID["legacy_piece"]
	if r.PrimaryRamp != [3]uint32{0x111111, 0x222222, 0x333333} {
		t.Fatalf("legacy ramp = %x", r.PrimaryRamp)
	}

	// Full v2 schema parses material/pattern/folds/wear/trims/variants.
	v2 := []byte(`recipes:
  - id: v2_piece
    version: 2
    slot: full_body
    thickness: 1.2
    collar: high
    sleeve: full
    hem: robe
    belt: true
    primary_token: cloth_ivory
    trim_token: brass
    accent_token: cloth_crimson
    material: { kind: cloth, weave: twill, weathering: true }
    accent_material: { kind: cloth, weave: plain }
    pattern: { kind: stole, token: brass, scale: 2, bands: [0.16, 0.94], width: 2 }
    folds: { kind: pleat, count: 3, strength: 0.45, anchor: shoulders }
    wear: { kind: stained, amount: 0.35 }
    trims: { collar: true, cuffs: true, hem: true, stole: true }
    emblem: cross
    back_detail: split
    variants:
      - id: worn
        wear: stained
        tokens: { primary_token: cloth_bone }
    tags: [npc, clerical]
`)
	if _, err := ParseGearRecipes(v2); err != nil {
		t.Fatalf("v2 parse failed: %v", err)
	}

	bad := []struct {
		name string
		yaml string
	}{
		{"duplicate id", `recipes:
  - id: dup
    slot: top
  - id: dup
    slot: bottom
`},
		{"bad slot", `recipes:
  - id: bad_slot
    slot: hat
`},
		{"bad id", `recipes:
  - id: Bad ID
    slot: top
`},
		{"unknown primary token", `recipes:
  - id: bad_token
    slot: top
    primary_token: no_such_token
`},
		{"unknown trim token", `recipes:
  - id: bad_trim
    slot: top
    trim_token: no_such_token
`},
		{"bad material", `recipes:
  - id: bad_material
    slot: top
    material: { kind: unobtainium }
`},
		{"bad pattern", `recipes:
  - id: bad_pattern
    slot: top
    pattern: { kind: polka_dots }
`},
		{"bad hem", `recipes:
  - id: bad_hem
    slot: top
    hem: cape
`},
		{"bad variant token", `recipes:
  - id: bad_variant
    slot: top
    variants:
      - id: x
        tokens: { primary_token: no_such_token }
`},
	}
	for _, tc := range bad {
		if _, err := ParseGearRecipes([]byte(tc.yaml)); err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}
