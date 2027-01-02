# Blood web host (Wave 3 gameplay polish: animation · persistence · mixer · full KS atlas)

Reusable browser host for the Blood WASM build (`index.html` + `host.js`).
The single `blood_ui.wasm` module runs the real core engine, HD scene renderer,
the 1280×720 UI, procedural character/motion animation, the audio command queue
and localStorage persistence. The internal framebuffer is 1280×720; the host
letterboxes/scales it to any viewport (proof includes 1600×900) and keeps a
1280×720 logical layout matching the Go reference rects at 0.8×.

## Run

```powershell
# build the freestanding wasm module (from blood/)
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm
# serve from repo root
node blood/serve.mjs --port 8765
# or
node blood/web/serve.mjs --port 8765
```

Open `http://127.0.0.1:8765/?screen=creation&lang=ko` (or
`explore|dialogue|combat|inventory|tavern|market|chapel|board|pause`).
`?embed=1` hides the demo chrome and letterboxes the canvas to the viewport.
`?fresh=1` skips restoring saved options/save from localStorage (for clean
screenshots).

## Controls

- `WASD`/arrows move (hold to keep walking every 14 ticks, hold `Shift` to run
  every 9 ticks), `E`/`Enter` interact/confirm, `Esc` menu/back
- `1-5` classes/combat actions, `I`/`Tab` inventory, `Q`/`E` rotate preview
- `M` market, `T` tavern, `C` chapel, `B` board, `F` fight, `G` wilds/town,
  `N` name (creation), `T` BGM cycle (creation)
- `F2` KO/EN, `F8` mute, `F5`/`F9` save/load
- Save is persisted to `localStorage` (`consolord.save.v1`) as the full engine
  save JSON; options (language, mute, master/bgm/sfx volumes) persist under
  `consolord.options.v1` and are restored automatically on a new session.
- Mixer API for proof/tools: `window.__blood.setMixer(master, bgm, sfx)`,
  `getMixer()`; host BGM/SFX gains are `trackVolume * bgm%` and
  `0.45 * sfx%`, with `master%` on the master gain (0 when muted).

## Proof hooks

`window.__blood` exposes `state(field)`, `save()`, `load()`, `saveText()`,
`storedSaveText()`, `storedOptions()`, `setMixer()`, `getMixer()`,
`importSave(text)`, `clearStorage()`, `freeze(bool)` and `step(n)` for
deterministic headless proof frames. `window.__bloodMetrics` keeps startup,
atlas decode, tick, audio events/RMS/mixer and persistence metrics.

## Assets & data (self-contained under blood/)

| path | contents | source |
|---|---|---|
| `ui/atlas_{16,22,30}.png` + `atlas_manifest.json` | KS X 1001 full Hangul (2350 syllables) + ASCII/punctuation, 2528 codepoints × 3 sizes; 727 KiB PNG / 28 MiB RGBA / ~45 ms decode | `blood/web/tools/gen_atlas.go.txt` (offline oracle, reads `blood/data_source/**`) |
| `audio/bgm_*.wav`, `audio/sfx_*.wav` + `audio_manifest.json` | 9 BGM + 12 SFX, 22050 Hz 16-bit mono WAV | `node blood/web/tools/gen_audio.mjs` |
| `assets/*.png` | optional portraits/scenes/monsters (real portals/characters are embedded in WASM) | committed copies under `blood/web/assets` |
| `../data_source/{data,locales}/**` | committed YAML catalogs/locales + `hangul_ksx1001.txt` + `font.otf` | `node blood/gen_embed.mjs`, `node blood/web/tools/gen_i18n_embed.mjs` |
| `../testdata/golden/*.json` | static golden fixtures for Blood parity tests | committed copies (no Go runtime dependency) |

Native CLI (`blood/dist/consolord.exe`): `--save-roundtrip <file>`,
`--load-save <file>`, `--audio-test` (winmm `PlaySoundW` probe),
`--golden-out <dir>`, `--proof-sprites <dir>`, `--scene <name>`.

## Proof

```powershell
# Wave 3 gameplay/animation/persistence/mixer/atlas proof -> proof/blood-play/
node blood/web/tools/proof_play.mjs --out proof/blood-play
# Wave 2 regression screens/input/audio proof -> proof/blood-integrate/
node blood/web/tools/proof_integrate.mjs --out proof/blood-integrate
```

`proof/blood-play/` contains:
- `screens/` ko/en screens + BALD variant + 1600×900 scaling shot
- `walkthrough/en/` (knight) and `walkthrough/ko_bald/` (BALD base) video-like
  sequences: creation → explore walk → door → dialogue → market → combat →
  F5 save → F9 load → new-session reload via localStorage
- `anim/` deterministic frames: walk stride, run, 12-frame/36-tick door,
  sit/stand + seated loop, talk, monster idle/move, 20-tick 4-key attack
- `audio_proof.json` (tracks by screen/zone/city/time, footsteps, mixer, mute),
  `animation_proof.json`, `persistence_proof.json`, `native_proof.json`,
  `input_proof.json`, `atlas_metrics.json`, `metrics.json`
