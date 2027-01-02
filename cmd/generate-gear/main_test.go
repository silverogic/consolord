package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func collectFiles(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = raw
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return files
}

func TestGenerateGearDeterministicTwoRuns(t *testing.T) {
	base := t.TempDir()
	out1 := filepath.Join(base, "run1")
	out2 := filepath.Join(base, "run2")
	args := []string{"-bodytypes", "balanced,compact", "-dirs", "right,down,up"}
	code, _, errOut := runCLI(t, append(append([]string(nil), args...), "-out", out1)...)
	if code != 0 {
		t.Fatalf("run1 exit=%d stderr=%s", code, errOut)
	}
	code, _, errOut = runCLI(t, append(append([]string(nil), args...), "-out", out2)...)
	if code != 0 {
		t.Fatalf("run2 exit=%d stderr=%s", code, errOut)
	}
	f1 := collectFiles(t, out1)
	f2 := collectFiles(t, out2)
	if len(f1) == 0 || len(f1) != len(f2) {
		t.Fatalf("file count mismatch run1=%d run2=%d", len(f1), len(f2))
	}
	for rel, b1 := range f1 {
		b2, ok := f2[rel]
		if !ok {
			t.Errorf("missing %s in run2", rel)
			continue
		}
		if !bytes.Equal(b1, b2) {
			t.Errorf("non-deterministic output %s (%d vs %d bytes)", rel, len(b1), len(b2))
		}
	}
	for _, want := range []string{
		"catalog.json", "catalog.md", "manifest.sha256",
		"sheets/gear_directions.png", "sheets/gear_bodytypes.png",
		"sheets/gear_bald_verify.png", "sheets/gear_npc_p0_bald.png",
		"sheets/gear_materials.png", "sheets/gear_variants.png", "sheets/gear_icons.png",
		"icons/plate_armor.png", "icons/knight_cape_gear.png", "icons/iron_sword.png",
		"balanced/top/knight_plate_gold_down.png",
		"balanced/full_body/guard_uniform_winchester_down.png",
		"balanced/cape/pack_traveler_up.png",
	} {
		if _, ok := f1[want]; !ok {
			t.Errorf("missing expected output %s", want)
		}
	}
}

func TestGenerateGearCheckAndGoldenExitCodes(t *testing.T) {
	base := t.TempDir()
	golden := filepath.Join(base, "gear_manifest.sha256")
	outDir := filepath.Join(base, "out")
	common := []string{"-bodytypes", "balanced,compact", "-dirs", "right,down,up"}

	code, _, errOut := runCLI(t, append(append([]string(nil), common...), "-out", outDir, "-update-golden", "-golden", golden)...)
	if code != 0 {
		t.Fatalf("update golden exit=%d stderr=%s", code, errOut)
	}
	raw, err := os.ReadFile(golden)
	if err != nil || len(raw) == 0 {
		t.Fatalf("golden not written: %v", err)
	}

	// -check must not write an output directory and must exit 0 on identical refresh.
	checkOut := filepath.Join(base, "should-not-exist")
	code, outStr, errOut := runCLI(t, append(append([]string(nil), common...), "-check", "-out", checkOut, "-golden", golden)...)
	if code != 0 {
		t.Fatalf("check exit=%d stdout=%s stderr=%s", code, outStr, errOut)
	}
	if _, err := os.Stat(checkOut); !os.IsNotExist(err) {
		t.Fatalf("-check wrote output directory %s (err=%v)", checkOut, err)
	}
	if !strings.Contains(outStr, "check OK") {
		t.Fatalf("check output missing confirmation: %q", outStr)
	}

	// A golden regression must fail with exit code 2.
	tampered := filepath.Join(base, "tampered.sha256")
	bad := strings.Replace(string(raw), "  catalog.json", "  catalog-broken.json", 1)
	if bad == string(raw) {
		t.Fatalf("failed to tamper golden text")
	}
	if err := os.WriteFile(tampered, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut = runCLI(t, append(append([]string(nil), common...), "-check", "-golden", tampered)...)
	if code != 2 {
		t.Fatalf("tampered golden check exit=%d, want 2 (stderr=%s)", code, errOut)
	}
	if !strings.Contains(errOut, "mismatch") {
		t.Fatalf("tampered check stderr missing mismatch message: %s", errOut)
	}

	// Malformed flags are a normal error (exit 1), not a silent success.
	code, _, _ = runCLI(t, "-bodytypes", "giant")
	if code != 1 {
		t.Fatalf("invalid bodytype exit=%d, want 1", code)
	}
}

func TestGenerateGearCommittedGoldenCheck(t *testing.T) {
	golden := filepath.Join("..", "..", "testdata", "gear_manifest.sha256")
	code, outStr, errOut := runCLI(t, "-check", "-golden", golden)
	if code != 0 {
		t.Fatalf("committed golden check exit=%d stdout=%s stderr=%s", code, outStr, errOut)
	}
	if !strings.Contains(outStr, "fail=0") {
		t.Fatalf("check output should report fail=0: %s", outStr)
	}
	if !strings.Contains(outStr, "determinism=identical") {
		t.Fatalf("check output should report determinism=identical: %s", outStr)
	}
	// Running -check twice must print identical output (stable catalog hash/report).
	code2, outStr2, _ := runCLI(t, "-check", "-golden", golden)
	if code2 != 0 || outStr2 != outStr {
		t.Fatalf("second -check differs: code=%d out=%q vs %q", code2, outStr2, outStr)
	}
}

func TestGenerateGearAllOneShot(t *testing.T) {
	base := t.TempDir()
	outDir := filepath.Join(base, "all")
	code, outStr, errOut := runCLI(t, "-all", "-out", outDir)
	if code != 0 {
		t.Fatalf("-all exit=%d stderr=%s", code, errOut)
	}
	if !strings.Contains(outStr, "32 base recipes + 12 variants") {
		t.Fatalf("-all output missing base/variant summary: %s", outStr)
	}
	files := collectFiles(t, outDir)
	for _, want := range []string{
		"catalog.json", "catalog.md", "manifest.sha256",
		"sheets/gear_variants.png", "balanced/top/knight_plate_down.png",
		"balanced/full_body/guard_uniform_winchester_down.png",
	} {
		if _, ok := files[want]; !ok {
			t.Errorf("-all missing %s", want)
		}
	}
	// -variants canonical renders only base recipes.
	canonDir := filepath.Join(base, "canonical")
	code, _, errOut = runCLI(t, "-out", canonDir, "-bodytypes", "balanced", "-dirs", "down", "-variants", "canonical")
	if code != 0 {
		t.Fatalf("canonical run exit=%d stderr=%s", code, errOut)
	}
	canon := collectFiles(t, canonDir)
	if _, ok := canon["balanced/top/knight_plate_gold_down.png"]; ok {
		t.Error("canonical selection leaked variant layer")
	}
	if _, ok := canon["balanced/top/knight_plate_down.png"]; !ok {
		t.Error("canonical selection missing base layer")
	}
}
