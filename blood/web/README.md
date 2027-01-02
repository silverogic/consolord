# Blood web host (integrated game · HD renderer · UI · audio)

Reusable browser host for the Blood WASM build (`index.html` + `host.js`).
Since wave 2 the single `blood_ui.wasm` module runs the real core engine,
the HD scene renderer (town/tavern/chapel/wilds), the 1280×720 UI and the
audio command queue.

## Run

```powershell
# build the freestanding wasm module (from blood/)
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm
# serve from repo root
node blood/serve.mjs --port 8765
# or
node blood/web/serve.mjs --port 8765
```

Open `http://127.0.0.1:8765/?screen=creation&lang=ko` (or `explore|dialogue|combat|inventory|tavern|market|chapel|board|pause`).
`?embed=1` hides the demo chrome and letterboxes the 1280×720 canvas to the viewport.

Controls: WASD/arrows move, E/Enter interact/confirm, Esc menu/back, 1-5 choices,
I inventory, M market, T tavern, C chapel, B board, F fight, G wilds/town,
F2 KO/EN, F8 mute, F5/F9 save/load (also pause menu).

## Assets

| path | contents | source |
|---|---|---|
| `ui/atlas_{16,22,30}.png` + `atlas_manifest.json` | offline glyph atlas (703 codepoints, 3 sizes) | committed output of `tools/gen_atlas.go.txt` (one-off oracle, not built/tested) |
| `audio/bgm_*.wav`, `audio/sfx_*.wav` + `audio_manifest.json` | 9 BGM + 12 SFX, 22050Hz 16-bit mono WAV | `node tools/gen_audio.mjs` (Node port of `internal/gfx/sound.go` recipes) |
| `assets/*.png` | optional portraits/scenes/monsters (procedural fallback if missing) | copied from `internal/gfx/assets` |
| `data/locales/{ko,en}.yaml` | committed locale copies | `node tools/gen_i18n_embed.mjs` embeds them into `blood/i18n_catalog.blood` |

`host.js` keeps `window.__bloodMetrics` (startup/atlas/tick/audio/input) and
`window.__blood` (`state(field)`, `setScreen`, `trigger`, `release`, `save`,
`load`, `exports`, `handle`) for proof scripts.

## Proof

`node blood/web/tools/proof_integrate.mjs` boots Chrome headless, drives the
game with real CDP keyboard events, and captures 26 screenshots (8 screens ×
ko/en + board/pause/wilds + BALD class variant) plus `metrics.json`,
`audio_proof.json`, `input_proof.json` into `proof/blood-integrate/`.

See `docs/BLOOD_INTEGRATION_WAVE2.md` for the full wave-2 report.
