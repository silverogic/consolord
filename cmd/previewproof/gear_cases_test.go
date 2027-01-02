package main

import (
	"path/filepath"
	"testing"
)

func TestGearPresetCasesAndQAPass(t *testing.T) {
	cases := buildGearCases()
	if len(cases) < 31 {
		t.Fatalf("gear preset cases = %d, want >=31", len(cases))
	}
	seenCat := map[string]bool{}
	seenID := map[string]bool{}
	for _, c := range cases {
		if c.ID == "" || c.Spec.Outfit == "" {
			t.Errorf("incomplete gear case: %+v", c)
		}
		if seenID[c.ID] {
			t.Errorf("duplicate gear case id %q", c.ID)
		}
		seenID[c.ID] = true
		seenCat[c.Category] = true
	}
	for _, cat := range []string{"class", "dir4", "body", "edge", "item", "motion", "npc"} {
		if !seenCat[cat] {
			t.Errorf("gear preset missing category %q", cat)
		}
	}
	if !seenID["gear_npc_tavern_keeper_bald_down"] || !seenID["gear_npc_bishop_bald_down"] {
		t.Errorf("gear preset missing NPC bald verification cases")
	}
	for _, want := range []string{"miller_tunic", "smith_apron", "captain_coat", "tavern_overalls", "bishop_robe"} {
		if !seenID["gear_"+want+"_down"] {
			t.Errorf("gear preset missing outfit %q", want)
		}
	}

	outDir := filepath.Join(t.TempDir(), "previewproof-gear")
	res, err := RunPreviewProof(RunConfig{
		OutDir:   outDir,
		QAReport: "none",
		Preset:   "gear",
	})
	if err != nil {
		t.Fatalf("RunPreviewProof(gear): %v", err)
	}
	if len(res.PNGPaths) != 5 {
		t.Errorf("gear PNG sheets = %d, want 5 (incl. NPC P0 sheet)", len(res.PNGPaths))
	}
	if res.Report.Summary.TotalCombinations < 31 {
		t.Errorf("gear QA combinations = %d, want >=31", res.Report.Summary.TotalCombinations)
	}
	if res.Report.Summary.FailCount != 0 {
		t.Errorf("gear previewproof failed combinations = %d, want 0", res.Report.Summary.FailCount)
	}
}
