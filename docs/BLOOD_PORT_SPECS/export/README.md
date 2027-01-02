# Blood port — asset manifest & Go reference renders

Render-parity reference material for the Blood-language port (Phase 2).
Everything here is generated from the Go implementation on `main` — nothing is
hand-authored.

| Path | Contents |
|---|---|
| `asset_manifest.json` | Every runtime PNG under `internal/gfx/assets/`: pixel size, role, consuming system, and per-kind metadata (building anchors/footprints, prop display heights, interior placements, seat counts, character canvas rules, time-of-day tints). |
| `ref/ref_alderbury_town_1x.png` + `.json` | Full Alderbury town (60×28 tiles → 1920×896 px) at noon: player + roster NPCs + buildings/props + shadows. |
| `ref/ref_night_alderbury.png` + `.json` | Same town/camera at 22:00 with night tints applied. |
| `ref/ref_tavern_interior.png` + `.json` | Tavern hall: baked shell + ㄷ-counter + kegs/mugs + chairs + bartender NPC + player (1312×640, 96 px padding). |
| `ref/ref_chapel_interior.png` + `.json` | Chapel: pew back/front layer pairs + pulpit/candelabra/font + bishop actor + player (1120×800). |
| `audio/` — `*.wav` + `audio_manifest.json` + `audio_spec.md` | All 9 BGM tracks and 12 SFX rendered to 22050 Hz 16-bit stereo WAV by the Go synth (`internal/gfx/sound.go`), plus per-track duration/loop/volume/recipe metadata and a re-synthesis spec. |
| `ui_refs/*.png` + `manifest.json` | 23 live-`App.Draw` UI captures at 1280x720 (ko + en for creation/title, creation base, stylist overlay, explore town+prompt, dialogue, combat, inventory + equip focus, tavern, market, chapel, quest board). Manifest records resolved fixture/config, dimensions, palette, and key rects in both native 1600x900 and 1280x720 px. |
| `ui_layout_spec.md` | Canvas/scaling, palette, HUD/panel rects, typography sizes/alignment, screen flow/key hints, per-screen content-to-i18n/data mapping with Go file:line references, known gaps. |
| `korean_glyphs.json` + `korean_glyphs.txt` | Sorted distinct non-ASCII glyph inventory from `ko.yaml`, `internal/data/*.yaml`, and Go string literals (557 glyphs: 539 Hangul syllables + punctuation/symbols; 95 printable ASCII used), plus `font.otf` metadata (Unifont 15.1.01, OpenType CFF, 5,105,304 bytes, OFL 1.1 / GPLv2+ embedding exception, full 11,172-syllable Hangul coverage) and Blood atlas coverage recommendation. |

## Manifest schema (`asset_manifest.json`)

Top level:

- `schema` — `consolord.blood_asset_manifest.v1`.
- `conventions` — coordinate space: **HD pixels, 32 px per map tile** (the
  legacy 8 px grid is ×4 into the HD viewport). Anchor is bottom-centre foot
  point; `anchorX` is 0.5 except buildings (`door_anchor_x`) and interior
  props. All scaling is uniform (`sx == sy`) with nearest-neighbour filtering
  and integer-snapped translations.
- `viewport_stages` — the 5 display sizes characters are rendered at
  (72 / 160 / 240 / 320 / 400 px heights).
- `time_of_day` — terrain `ColorScale` per phase, night sprite tint
  `(0.48, 0.59, 0.81)`, night door tint `(0.58, 0.66, 0.84)`, tree day tint
  `(0.85, 0.91, 0.84)`.
- `character` — 128×160 paper-doll canvas, body types, socket positions,
  explore display height 72 px (scale 0.45), part counts.
- `seating` — derived seat counts and the `SeatsForMap` rule.
- `assets[]` — one entry per file, sorted by `path` (deterministic; no
  timestamps):
  - `path` / `embed_path` — repo path and the `//go:embed` key.
  - `width` / `height` — PNG pixel size.
  - `role` — `terrain_tile`, `building`, `building_atlas`, `prop`,
    `monster_sprite`, `portrait`, `zone_backdrop`, `ground_texture`,
    `paperdoll_part`, `reference_sheet`, `font`, `ui_icon`.
  - `consumer` — which Go system loads/draws it.
  - `tile_key` — terrain tiles only (`grass`, `water1`, …; walls/gates/doors
    are procedural, not PNGs).
  - `building` — `id`, `city`, `variant`, `asset_key`, `target_height_px`
    (display height), `door_anchor_x/y` (normalized sprite fractions),
    `door_style`, `footprint_tiles_w/d` (collision box, 5×3), `windows`,
    `smoke_points`, `forge_glow`, `sign_glow` (normalized anchors for night FX).
  - `prop` — `display_height_px` (outdoor `hdPropHeight`), `anchor_x`,
    `interior_placements` (`zone`, `target_h_px`, `layers`, `count`,
    `foot_rule` from `gfx.InteriorProps`), and `seat_*` fields for
    `tavern_chair_*` / `chapel_pew*` sprites.
  - `monster` — `frames` (`idle` + `move`), `target_height_px` = 54.
  - `paperdoll` — `part`, `folder` (`head`/`weapon`), canvas 128×160,
    explore display 72 px.
  - `portrait` — `kind` (`npc_portrait` / `scene_backdrop`).

### How Blood consumes it

- Terrain: draw each `terrain_tile` at 32×32 per map cell using `tile_key`
  from the map ASCII (`02_render_pipeline.md` §2 has the full key table).
  Autotiled walls, gates and doors are **procedural** — reproduce them from
  the spec, not from PNGs.
- Buildings: scale each sprite uniformly to `target_height_px`, anchor the
  foot point at `(door_anchor_x * w, h)` above `footY`, apply footprint for
  collision, and use `windows`/`smoke_points`/`forge_glow`/`sign_glow` for
  the night FX pass.
- Props: outdoor props scale to `display_height_px`; interior props use the
  `interior_placements` target heights and `layer` (-1 behind actor, 0 baseline,
  +1 in front) with the documented foot rules.
- Characters: compose the 128×160 paper-doll from `paperdoll_part` layers and
  scale to 72 px for explore (other stages per `viewport_stages`), bottom-
  centre anchor at the foot baseline.
- Interiors are **baked shells** (`RenderHDInteriorRGBA`) plus the prop/actor
  Y-sort — use `ref/ref_*_interior.png` as the pixel target, not the tile PNGs.

## Reference scenes (`ref/`)

Rendered by Go proof tooling, not mockups:

```sh
go run ./cmd/proofgen -refscenes docs/BLOOD_PORT_SPECS/export/ref
```

Each `ref_*.json` sidecar records canvas size, camera (tile rect / padding),
engine fixture (city, zone, `day_minutes`, time-of-day, seed 42, class knight),
player tile, active roster NPCs, and a draw-order summary. Known
approximations are listed per scene (e.g. window glows/motes/door overlays are
not drawn; the night pass multiplies RGB like `ColorScale` but does not
reproduce per-pixel legacy lighting).

## Regenerating the audio export

```sh
CONSOLORD_AUDIO_EXPORT_DIR=docs/BLOOD_PORT_SPECS/export/audio \
  go test ./internal/gfx -run TestExportAudioReference -v
```

Writes `audio/<id>.wav` for every BGM track (9) and registered SFX (12) plus
`audio/audio_manifest.json` (schema `consolord.blood_audio_manifest.v1`,
including per-file `sha256`, `file_size_bytes`, duration, loop points,
volume, and `total_size_bytes`; 21 WAVs, 7,959,212 bytes / 7.59 MiB).
Deterministic: fixed RNG seeds and float64 mixing — re-running reproduces
byte-identical WAVs. See `audio/audio_spec.md` for synthesis recipes, BGM
track purpose/key/tempo/instrumentation, SFX semantic triggers, and the
known `PlaySFX("heal")` unregistered-SFX gap.
## UI reference captures (`ui_refs/`)

Rendered by the real Go `App.Draw` path into an offscreen 1600x900 image, then
presented to 1280x720 with the same nearest-neighbor 0.8x scaling as
`App.DrawFinalScreen`. Deterministic fixtures (seed 42, fixed tick/time/tile/
cursor). Requires a GL/display context for the brief Ebiten run; no mockups.

```sh
go run ./cmd/uiref -out docs/BLOOD_PORT_SPECS/export/ui_refs
```

Korean glyph + font report:

```sh
go run ./cmd/koglyphs -out-dir docs/BLOOD_PORT_SPECS/export
```

See `ui_layout_spec.md` for palette, rects, typography, key hints, content
mapping and known Go UI quirks (creation 5-card overflow, hardcoded English
strings, market key-hint mismatch, etc.).

## Regenerating the manifest

```sh
go run ./cmd/assetmanifest -out docs/BLOOD_PORT_SPECS/export/asset_manifest.json
```

Deterministic: sorted entries, no timestamps — re-running on unchanged assets
produces an identical file. `go build ./...`, `go vet ./...` and
`go test ./...` cover the new tools.
