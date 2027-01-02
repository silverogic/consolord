package gfx

// Exporter for the Blood-port audio reference material
// (docs/BLOOD_PORT_SPECS/export/audio/). It re-runs the exact synthesis
// functions used by SoundEngine, wraps the resulting 16-bit stereo PCM in
// standard WAV containers and writes a deterministic JSON manifest.
//
// Run from the repository root:
//
//	CONSOLORD_AUDIO_EXPORT_DIR=docs/BLOOD_PORT_SPECS/export/audio \
//	  go test ./internal/gfx -run TestExportAudioReference -v
//
// When the environment variable is unset the test only performs a cheap
// smoke check so `go test ./...` stays fast.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

const audioExportEnv = "CONSOLORD_AUDIO_EXPORT_DIR"

type audioRefEntry struct {
	id       string
	kind     string // "bgm" or "sfx"
	render   func() []byte
	volume   float64
	recipe   string
	noteRef  string
	loop     bool
	sfxOrder int // stable ordering for sfx
}

// audioRefTable mirrors NewSoundEngine's registration order
// (internal/gfx/sound.go:46-68) so the export matches runtime playback.
func audioRefTable() []audioRefEntry {
	return []audioRefEntry{
		// --- BGM (sound.go:46-54) ---
		{"town", "bgm", synthTownBGM, 0.28,
			"D Dorian 3/4 waltz; step 0.28 s; bass lute + flute melody + octave lute every 3rd step",
			"05_audio_i18n.md BGM table TrackTown row; sound.go:212-247", true, 0},
		{"eisenberg", "bgm", synthEisenbergBGM, 0.27,
			"minor march; step 0.26 s; bass lute + flute melody + drum on steps 0 mod 4 + anvil on steps 2 mod 4",
			"05_audio_i18n.md BGM table TrackEisenberg row; sound.go:301-330", true, 0},
		{"bruges", "bgm", synthBrugesBGM, 0.27,
			"6/8 harbor shanty; step 0.20 s; bass lute + flute melody + drum on steps 0 and 3 mod 6",
			"05_audio_i18n.md BGM table TrackBruges row; sound.go:332-367", true, 0},
		{"winchester", "bgm", synthWinchesterBGM, 0.26,
			"baroque court theme; step 0.25 s; harpsichord bass+melody + flute on even steps",
			"05_audio_i18n.md BGM table TrackWinchester row; sound.go:369-396", true, 0},
		{"tavern", "bgm", synthTavernBGM, 0.28,
			"pub jig; step 0.17 s; bass lute + flute melody + harpsichord octave + drum every 3rd step",
			"05_audio_i18n.md BGM table TrackTavern row; sound.go:398-434", true, 0},
		{"chapel", "bgm", synthChapelBGM, 0.26,
			"gothic organ chorale; 8 chords x 1.6 s, 4 organ voices per chord (C Am F G Am F G C)",
			"05_audio_i18n.md BGM table TrackChapel row; sound.go:436-458", true, 0},
		{"wilds", "bgm", synthWildsBGM, 0.26,
			"Aeolian wilderness; step 0.34 s; long-decay bass lute + sparse flute melody",
			"05_audio_i18n.md BGM table TrackWilds row; sound.go:460-485", true, 0},
		{"combat", "bgm", synthCombatBGM, 0.30,
			"D Dorian battle march; step 0.17 s; bass lute + lute melody + war drum on steps 0 and 2 mod 4",
			"05_audio_i18n.md BGM table TrackCombat row; sound.go:487-515", true, 0},
		{"select", "bgm", synthSelectBGM, 0.26,
			"D-major harp selection theme; step 0.30 s; bass lute + flute melody + harpsichord every 3rd step",
			"05_audio_i18n.md BGM table TrackSelect row; sound.go:517-548", true, 0},
		// --- SFX (sound.go:57-68), playback volume 0.45 (sound.go:131) ---
		{"step_stone_l", "sfx", func() []byte { return synthFootstepSFX(true, false) }, 0.45,
			"stone footstep left; heel thud + low-pass grit (alpha 0.24) + toe tap; seed 101+17",
			"05_audio_i18n.md SFX table step_stone row; sound.go:573-646", false, 0},
		{"step_stone_r", "sfx", func() []byte { return synthFootstepSFX(true, true) }, 0.45,
			"stone footstep right; same as left with pitchMul 1.11; seed 101+17+31",
			"05_audio_i18n.md SFX table step_stone row; sound.go:573-646", false, 1},
		{"step_grass_l", "sfx", func() []byte { return synthFootstepSFX(false, false) }, 0.45,
			"grass footstep left; softer scuff alpha 0.14 amp 0.34; seed 101",
			"05_audio_i18n.md SFX table step_grass row; sound.go:573-646", false, 2},
		{"step_grass_r", "sfx", func() []byte { return synthFootstepSFX(false, true) }, 0.45,
			"grass footstep right; pitchMul 1.11; seed 101+31",
			"05_audio_i18n.md SFX table step_grass row; sound.go:573-646", false, 3},
		{"click", "sfx", synthClickSFX, 0.45,
			"UI click; single lute note MIDI 74, 0.06 s",
			"05_audio_i18n.md SFX table click row; sound.go:648-652", false, 4},
		{"coin", "sfx", synthCoinSFX, 0.45,
			"coin; two lute notes MIDI 83 then 88 at +0.07 s",
			"05_audio_i18n.md SFX table coin row; sound.go:654-659", false, 5},
		{"eat", "sfx", synthEatSFX, 0.45,
			"eat; three lute notes MIDI 62/66/69 at 0/0.08/0.16 s",
			"05_audio_i18n.md SFX table eat row; sound.go:661-667", false, 6},
		{"attack", "sfx", synthAttackSFX, 0.45,
			"attack whoosh; downward chirp sin(2*pi*(520-2400t)t)*0.55 + seeded white noise*0.45, exp(-28t) env, 0.14 s",
			"05_audio_i18n.md SFX table attack row; sound.go:669-681", false, 7},
		{"skill", "sfx", synthSkillSFX, 0.45,
			"skill shimmer; rising chirp f=260+780t Hz + 1.5f partial, exp(-6.5t) env, 0.32 s",
			"05_audio_i18n.md SFX table skill row; sound.go:683-693", false, 8},
		{"hit", "sfx", synthHitSFX, 0.45,
			"hit impact; one drum thump amp 0.75 (0.14 s into 0.16 s buffer)",
			"05_audio_i18n.md SFX table hit row; sound.go:695-699", false, 9},
		{"victory", "sfx", synthVictorySFX, 0.45,
			"victory fanfare; lute MIDI 62/66/69/74 + flute on last, 0.68 s",
			"05_audio_i18n.md SFX table victory row; sound.go:701-709", false, 10},
		{"door", "sfx", synthDoorSFX, 0.45,
			"door; latch click 0-30 ms + hinge creak 40-240 ms + timber stop 240-320 ms, seed 42",
			"05_audio_i18n.md SFX table door row; sound.go:711-741", false, 11},
	}
}

// pcmToWAV wraps interleaved little-endian int16 PCM in a canonical 44-byte
// RIFF/WAVE header (PCM format tag 1).
func pcmToWAV(pcm []byte, sampleRate, channels int) []byte {
	dataLen := uint32(len(pcm))
	buf := new(bytes.Buffer)
	buf.Grow(44 + len(pcm))
	buf.WriteString("RIFF")
	_ = binary.Write(buf, binary.LittleEndian, uint32(36)+dataLen)
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	_ = binary.Write(buf, binary.LittleEndian, uint32(16)) // fmt chunk size
	_ = binary.Write(buf, binary.LittleEndian, uint16(1))  // PCM
	_ = binary.Write(buf, binary.LittleEndian, uint16(channels))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sampleRate*channels*2)) // byte rate
	_ = binary.Write(buf, binary.LittleEndian, uint16(channels*2))            // block align
	_ = binary.Write(buf, binary.LittleEndian, uint16(16))                    // bits per sample
	buf.WriteString("data")
	_ = binary.Write(buf, binary.LittleEndian, dataLen)
	buf.Write(pcm)
	return buf.Bytes()
}

type audioManifestEntry struct {
	ID              string   `json:"id"`
	Kind            string   `json:"kind"`
	File            string   `json:"file"`
	DurationSeconds float64  `json:"duration_seconds"`
	Loop            *loopRef `json:"loop"`
	Volume          float64  `json:"volume"`
	SampleRate      int      `json:"sample_rate"`
	Channels        int      `json:"channels"`
	BitsPerSample   int      `json:"bits_per_sample"`
	FileSizeBytes   int      `json:"file_size_bytes"`
	SHA256          string   `json:"sha256"`
	Synth           string   `json:"synth"`
	NoteSequenceRef string   `json:"note_sequence_ref"`
}

type loopRef struct {
	StartSeconds float64 `json:"start_seconds"`
	EndSeconds   float64 `json:"end_seconds"`
}

type audioManifest struct {
	Schema         string               `json:"schema"`
	SampleRate     int                  `json:"sample_rate"`
	Channels       int                  `json:"channels"`
	BitsPerSample  int                  `json:"bits_per_sample"`
	Encoding       string               `json:"encoding"`
	LoopNote       string               `json:"loop_note"`
	HashNote       string               `json:"hash_note"`
	TotalSizeBytes int                  `json:"total_size_bytes"`
	Entries        []audioManifestEntry `json:"entries"`
}

func TestExportAudioReference(t *testing.T) {
	outDir := os.Getenv(audioExportEnv)

	// Always render one cheap SFX as a smoke check.
	smoke := synthClickSFX()
	if len(smoke) == 0 || len(smoke)%4 != 0 {
		t.Fatalf("synthClickSFX produced invalid PCM length %d", len(smoke))
	}
	if outDir == "" {
		return
	}
	// Tests run with the package dir as cwd; resolve relative export paths
	// against the repository root (internal/gfx -> ../..).
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join("..", "..", outDir)
	}
	outDir, err := filepath.Abs(outDir)
	if err != nil {
		t.Fatalf("resolve %s: %v", outDir, err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}

	manifest := audioManifest{
		Schema:        "consolord.blood_audio_manifest.v1",
		SampleRate:    sampleRate,
		Channels:      2,
		BitsPerSample: 16,
		Encoding:      "pcm_s16le_interleaved_stereo",
		LoopNote:      "BGM loops wrap the entire buffer (audio.NewInfiniteLoop over the full PCM, sound.go:73-81); loop points are 0 -> duration. SFX play once.",
		HashNote:      "sha256 is the SHA-256 hex digest of the complete WAV file (header + PCM) listed in file.",
	}

	for _, e := range audioRefTable() {
		pcm := e.render()
		if len(pcm) == 0 || len(pcm)%4 != 0 {
			t.Fatalf("%s produced invalid PCM length %d", e.id, len(pcm))
		}
		wav := pcmToWAV(pcm, sampleRate, 2)
		name := e.id + ".wav"
		if err := os.WriteFile(filepath.Join(outDir, name), wav, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		dur := float64(len(pcm)/4) / sampleRate
		sum := sha256.Sum256(wav)
		entry := audioManifestEntry{
			ID:              e.id,
			Kind:            e.kind,
			File:            name,
			DurationSeconds: math.Round(dur*1000) / 1000,
			Volume:          e.volume,
			SampleRate:      sampleRate,
			Channels:        2,
			BitsPerSample:   16,
			FileSizeBytes:   len(wav),
			SHA256:          hex.EncodeToString(sum[:]),
			Synth:           e.recipe,
			NoteSequenceRef: e.noteRef,
		}
		if e.loop {
			entry.Loop = &loopRef{StartSeconds: 0, EndSeconds: math.Round(dur*1000) / 1000}
		}
		manifest.Entries = append(manifest.Entries, entry)
		manifest.TotalSizeBytes += len(wav)
	}

	manifestPath := filepath.Join(outDir, "audio_manifest.json")
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(manifestPath, data, 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	t.Logf("wrote %d wav files + %s", len(manifest.Entries), manifestPath)
}
