# Blood web host (UI · text atlas · audio)

Reusable browser host for the Blood WASM UI demo (`index.html` + `host.js`).

## Run

```powershell
# build the freestanding wasm module (from blood/)
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm
# serve from repo root (or --root proof/blood-ui/web for an assembled proof copy)
node blood/serve.mjs --port 8765
```

Open `http://127.0.0.1:8765/?screen=creation&lang=ko` (or `explore|combat|inventory|tavern|market|chapel|board|pause`).
`?embed=1` hides the demo chrome and letterboxes the 1280×720 canvas to the viewport.

## Assets

| path | contents | source |
|---|---|---|
| `ui/atlas_{16,22,30}.png` + `atlas_manifest.json` | offline glyph atlas (703 codepoints, 3 sizes) | committed output of `tools/gen_atlas.go.txt` (one-off oracle, not built/tested) |
| `audio/bgm_*.wav`, `audio/sfx_*.wav` + `audio_manifest.json` | 9 BGM + 12 SFX, 22050Hz 16-bit mono WAV | `node tools/gen_audio.mjs` (Node port of `internal/gfx/sound.go` recipes) |
| `assets/*.png` | optional portraits/scenes/monsters (procedural fallback if missing) | copied from `internal/gfx/assets` |
| `data/locales/{ko,en}.yaml` | committed locale copies | `node tools/gen_i18n_embed.mjs` embeds them into `blood/i18n_catalog.blood` |

`host.js` keeps `window.__bloodMetrics` (startup/atlas/tick/audio/input) and `window.__blood` (exports/handle/setScreen/trigger/release) for proof scripts.

## Proof

`node blood/web/tools/proof.mjs` boots Chrome headless, captures 9 screens × ko/en + FX/dialogue/demo screenshots into `proof/blood-ui/` and writes `metrics.json`, `audio_proof.json`, `input_proof.json`.

See `docs/BLOOD_UI_AUDIO_WAVE1.md` for the full wave-1 report.
