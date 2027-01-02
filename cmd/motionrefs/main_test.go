package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

const committedMotionDir = "../../docs/BLOOD_PORT_SPECS/export/motion"

func loadCommittedManifest(t *testing.T) Manifest {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(committedMotionDir, "motion_manifest.json"))
	if err != nil {
		t.Fatalf("read committed manifest: %v", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("parse committed manifest: %v", err)
	}
	if m.Schema != "consolord.blood_motion_refs.v1" {
		t.Fatalf("schema = %q", m.Schema)
	}
	return m
}

func TestCommittedMotionManifestMatchesPNGs(t *testing.T) {
	m := loadCommittedManifest(t)
	if len(m.Strips) == 0 {
		t.Fatal("manifest has no strips")
	}
	if m.Timings.TickRateHz != 60 || m.Timings.WalkTicks != 14 || m.Timings.RunTicks != 9 || m.Timings.AttackTicks != 20 {
		t.Fatalf("unexpected timings: %+v", m.Timings)
	}
	if m.Timings.AttackKeyPhases[0] != 240 || m.Timings.AttackKeyPhases[1] != 470 || m.Timings.AttackKeyPhases[2] != 600 || m.Timings.AttackKeyPhases[3] != 820 {
		t.Fatalf("attack key phases = %v", m.Timings.AttackKeyPhases)
	}
	if m.Timings.DoorFrames != 12 || m.Timings.DoorTransitionTicks != 36 || m.Timings.DoorSwitchTick != 18 {
		t.Fatalf("door timings = %+v", m.Timings)
	}

	seenFiles := map[string]bool{}
	totalBytes := 0
	for _, s := range m.Strips {
		if s.File == "" || s.ID == "" || s.Action == "" {
			t.Fatalf("incomplete strip metadata: %+v", s)
		}
		if seenFiles[s.File] {
			t.Fatalf("duplicate file %s", s.File)
		}
		seenFiles[s.File] = true
		if len(s.SourceFunctions) == 0 {
			t.Errorf("%s: missing source functions", s.ID)
		}
		if len(s.Frames) != s.Rows*s.Columns || s.FrameCount != len(s.Frames) {
			t.Errorf("%s: frames=%d rows=%d cols=%d frame_count=%d", s.ID, len(s.Frames), s.Rows, s.Columns, s.FrameCount)
		}
		path := filepath.Join(committedMotionDir, s.File)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: read PNG: %v", s.ID, err)
			continue
		}
		if len(raw) != s.FileBytes {
			t.Errorf("%s: file_bytes=%d actual=%d", s.ID, s.FileBytes, len(raw))
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != s.SHA256 {
			t.Errorf("%s: sha256 mismatch", s.ID)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil {
			t.Errorf("%s: decode PNG config: %v", s.ID, err)
			continue
		}
		if cfg.Width != s.CanvasWidth || cfg.Height != s.CanvasHeight {
			t.Errorf("%s: canvas %dx%d != %dx%d", s.ID, cfg.Width, cfg.Height, s.CanvasWidth, s.CanvasHeight)
		}
		totalBytes += len(raw)
		for _, f := range s.Frames {
			if f.Tick < 0 || f.DurationTicks <= 0 {
				t.Errorf("%s frame %d: bad tick/duration %+v", s.ID, f.Index, f)
			}
			if f.Frame == "" {
				t.Errorf("%s frame %d: empty frame name", s.ID, f.Index)
			}
		}
	}
	if totalBytes != m.Totals.TotalPNGBytes {
		t.Errorf("total_png_bytes=%d actual=%d", m.Totals.TotalPNGBytes, totalBytes)
	}
	if totalBytes > 3*1024*1024 {
		t.Errorf("committed motion PNGs exceed 3 MB: %d bytes", totalBytes)
	}
}

func TestRequiredMotionCoverage(t *testing.T) {
	m := loadCommittedManifest(t)
	byFile := map[string]StripMeta{}
	byAction := map[string]int{}
	for _, s := range m.Strips {
		byFile[s.File] = s
		byAction[s.Action]++
	}
	requiredFiles := []string{
		"idle_knight_bald_240.png",
		"idle_knight_bald_72.png",
		"walk_knight_4dir_240.png",
		"walk_bald_4dir_240.png",
		"walk_knight_4dir_72.png",
		"walk_bald_4dir_72.png",
		"run_knight_4dir_240.png",
		"run_bald_4dir_240.png",
		"attack_knight_4dir_4key_240.png",
		"attack_bald_4dir_4key_240.png",
		"attack_knight_bald_4dir_4key_72.png",
		"attack_classes_east_4key_240.png",
		"attack_classes_south_4key_240.png",
		"sit_tavern_chair_knight_bald_240.png",
		"sit_tavern_chair_knight_bald_72.png",
		"sit_chapel_pew_back_knight_bald_240.png",
		"sit_chapel_pew_back_knight_bald_72.png",
		"door_tavern_12f.png",
		"door_chapel_12f.png",
		"door_arch_12f.png",
		"npc_idle_talk_240.png",
		"npc_patrol_72.png",
		"monster_species_idle_move_112.png",
		"monster_slime_wolf_timing_54.png",
	}
	for _, f := range requiredFiles {
		s, ok := byFile[f]
		if !ok {
			t.Errorf("missing required strip %s", f)
			continue
		}
		if len(s.Frames) == 0 {
			t.Errorf("%s has no frames", f)
		}
	}
	// Bald variant coverage for idle/walk/attack/sit.
	for _, f := range []string{
		"idle_knight_bald_240.png", "walk_bald_4dir_240.png",
		"attack_bald_4dir_4key_240.png", "sit_tavern_chair_knight_bald_240.png",
		"sit_chapel_pew_back_knight_bald_240.png",
	} {
		s := byFile[f]
		if s.Variant == "" || !containsFold(s.Variant, "bald") && !containsFold(s.Class, "base") {
			t.Errorf("%s: expected bald/base variant, got class=%q variant=%q", f, s.Class, s.Variant)
		}
	}
	for _, action := range []string{"idle", "walk", "run", "attack", "sit_stand", "door_open", "npc_idle_talk", "npc_patrol", "monster_walk_idle"} {
		if byAction[action] == 0 {
			t.Errorf("missing action coverage %q", action)
		}
	}
	// Door strips must have 12 frames in ascending open progress.
	for _, f := range []string{"door_tavern_12f.png", "door_chapel_12f.png", "door_arch_12f.png"} {
		s := byFile[f]
		if len(s.Frames) != 12 {
			t.Errorf("%s: frames=%d want 12", f, len(s.Frames))
		}
		for i, fr := range s.Frames {
			if fr.Frame != "door_"+pad2(i) || fr.DurationTicks != 36 {
				t.Errorf("%s frame %d: unexpected metadata %+v", f, i, fr)
			}
		}
	}
}

func pad2(v int) string {
	if v < 10 {
		return "0" + string(rune('0'+v))
	}
	return string(rune('0'+v/10)) + string(rune('0'+v%10))
}

func containsFold(s, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := 0; j < len(sub); j++ {
			a, b := s[i+j], sub[j]
			if 'A' <= a && a <= 'Z' {
				a += 'a' - 'A'
			}
			if 'A' <= b && b <= 'Z' {
				b += 'a' - 'A'
			}
			if a != b {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
