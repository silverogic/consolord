# 05 — Audio & i18n

Sources: `internal/gfx/sound.go`, `internal/i18n/{i18n.go,detect.go,locales/*.yaml}`.
Base commit `a9ca410`.

---

## 1. Sound engine (`internal/gfx/sound.go`)

- Pure-Go synthesis: `SoundEngine` pre-renders each track/SFX to **16-bit
  stereo PCM** and plays via `ebiten/v2/audio` (`sound.go:28-43`).
- Sample rate constant `sampleRate` used by all generators (engine default
  is `22050` Hz — confirm per build; `midiFreq` at `sound.go:137`).
- `midiFreq(midi) = 440 * 2^((midi-69)/12)` (`sound.go:137-139`). `0` in a
  note array = rest.
- Instruments (`sound.go:157-209, 249-290`):
  - `addLuteNote` — plucked harp/lute: `0.65·sin(f) + 0.25·sin(2f)·e^{-6t} +
    0.10·sin(3f)·e^{-9t}` plus higher harmonics in bass voice.
  - `addFluteNote` — flute/recorder: `sin(f·(1+vibrato)) + 0.16·sin(2f)`,
    gentle attack, fade-out last 60 ms.
  - `addOrganNote` — sustained cathedral tone, ~12-partial harmonic stack,
    last 120 ms fade.
  - `addHarpsichordNote` — bright pluck, harmonics `e^{-t}` envelope.
  - `addPercussionThump` — low 115 Hz decay sine (`e^{-18t}`) for drums.

### BGM track table (`sound.go:14-25, 46-54`)

| Track const | Zone/context | step (s) | Approx tempo | Volume | Melody notes (MIDI, verbatim) | Bass notes |
|---|---|---|---|---|---|---|
| `TrackTown` | Alderbury town | 0.28 | ~107 BPM | 0.28 | `sound.go:214-222`: `62,65,69,67,65,64 / 62,0,60,62,64,65 / 69,72,74,72,69,67 / 69,0,65,64,62,0 / 69,67,65,64,62,60 / 62,65,69,67,65,64 / 62,64,65,67,65,64 / 62,0,57,62,0,0` | `sound.go:224-232` |
| `TrackEisenberg` | Eisenberg town | 0.26 | ~115 BPM | 0.27 | `sound.go:304-308` | `sound.go:310-313` |
| `TrackBruges` | Bruges town | 0.20 | ~150 BPM | 0.27 | `sound.go:335-343` | `sound.go:345-352` |
| `TrackWinchester` | Winchester town | 0.25 | ~120 BPM | 0.26 | `sound.go:372-376` | `sound.go:378-383` |
| `TrackTavern` | tavern interior | 0.17 | ~176 BPM | 0.28 | `sound.go:401-409` | `sound.go:411-418` |
| `TrackChapel` | chapel interior | sustained | chorale | 0.26 | 4-voice chords `sound.go:439-447`: `C{48,55,60,64} Am{45,52,60,64} F{41,53,57,65} G{43,55,59,62} Am{45,52,57,60} F{41,53,57,60} G{43,55,59,62} C` | organ voices |
| `TrackWilds` | wilds | 0.34 | ~88 BPM | 0.26 | `sound.go:463-467` | `sound.go:469-473` |
| `TrackCombat` | combat | 0.17 | ~176 BPM | 0.30 | `sound.go:490-494` | `sound.go:496-501` |
| `TrackSelect` | char-select | 0.30 | ~100 BPM | 0.26 | `sound.go:520-526` | `sound.go:528-533` |

Key/mode comments: Town = D Dorian 3/4 waltz (lute+flute); Eisenberg = minor
march w/ drum+anvil; Bruges = 6/8 shanty (whistle+lute); Winchester =
harpsichord+flute court theme; Tavern = fiddle jig; Chapel = organ chorale;
Wilds = Aeolian; Combat = D Dorian w/ war drum; Select = D-major harp
arpeggio.

### SFX table (`sound.go:57-68`)

| Name | Synthesizer | Recipe |
|---|---|---|
| `step_stone_l/r` | `synthFootstepSFX(true, foot)` `sound.go:573` | heel thud 65–115 Hz + low-pass grit (alpha 0.24) + toe tap ~32 ms |
| `step_grass_l/r` | `synthFootstepSFX(false, foot)` | same, softer scuff alpha 0.14, amp 0.34 |
| `click` | `synthClickSFX` `sound.go:648` | short UI blip |
| `coin` | `synthCoinSFX` `sound.go:654` | two-tone metallic |
| `eat` | `synthEatSFX` `sound.go:661` | soft chomp |
| `attack` | `synthAttackSFX` `sound.go:669` | whoosh |
| `skill` | `synthSkillSFX` `sound.go:683` | magic shimmer |
| `hit` | `synthHitSFX` `sound.go:695` | impact thud |
| `victory` | `synthVictorySFX` `sound.go:701` | fanfare arpeggio |
| `door` | `synthDoorSFX` `sound.go:712` | latch click 0–30 ms + hinge creak 40–240 ms + timber stop ~280 ms |

`PlaySFX(name)` looks up `sfxData[name]`; `PlayBGM(track)` crossfades via
per-track `*audio.Player` (`sound.go:73-135`).

---

## 2. i18n

### Locales

Only **`ko`** and **`en`** (`internal/i18n/detect.go:14-15`). Catalogs are
embedded YAML at `internal/i18n/locales/{ko,en}.yaml`
(`//go:embed locales/*.yaml`, `i18n.go:10-11`), flat `key: "value"` maps.

### Resolution (`i18n.go:19-70`, `detect.go:18-71`)

- `Bundle{lang, messages}`; `NewBundle(lang)` loads both catalogs.
- `T(key, args...)`: active lang → **EN fallback → raw key** (`i18n.go:50-62`).
- `Pick(ko, en)`: returns KO string iff active lang is KO (`i18n.go:64-70`).
- `SetLang` only accepts `ko`/`en`.
- `LocalizedText.Get(lang)` in data layer (`loader.go:20-26`): KO if
  `lang==ko && KO!=""`, else EN, else KO.

### Detection (`detect.go:49-71`)

1. Explicit override via `ParseLang`: accepts `ko/kr/korean/한국어/한글` and
   `en/english/영어` (`detect.go:36-44`).
2. Env vars (see `DetectLang` body `detect.go:54-66` — override arg, then env,
   then OS locale).
3. `go-locale` OS locale → `NormalizeLang`: `ko*`/`korean*` → KO, else EN
   (`detect.go:18-33`).

### Language toggle

`/lang` or Ctrl+L in-game (`command.go:26-34`, `app.go`); save persists `lang`
(`save.go` `SaveSnapshot.Lang`).

### Message catalog structure (`ko.yaml` excerpt, `en.yaml` mirrors)

Namespaces observed: `app.*`, `mode.*`, `time.*`, `loc.*`, `stat.*`,
`panel.*`, `msg.*`, `cmd.*`, `npc.*`, `quest.*`, `item.*`, `combat.*`…
Flat dotted keys; `stat.day` uses `%d [%s]` printf args via `T(key, args...)`.

Port note: a Blood port needs only the two YAML catalogs plus the
`LocalizedText` `{ko,en}` pairs in `internal/data/*.yaml`; no other
locales exist.
