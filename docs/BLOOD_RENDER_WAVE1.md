# Blood Renderer / Assets / Scenes — Wave 1 Report

Date: 2027-01-02 (KST) · Worktree based on `3612de6` (fresh from local main)

## Scope delivered

| File | Role |
|---|---|
| `blood/render.blood` | Extended CPU RGBA `Frame`: PNG decode (`pkg/image`), nearest-scale blit, straight-alpha blend, clipping, per-channel tint, soft ellipse shadow/light, radial glows, stained-glass beams, vignette, deterministic 32-bit FNV hash. Existing ASCII/PoC APIs unchanged. |
| `blood/render_assets.blood` | Runtime asset store (`AssetStore`), lazy base64→PNG→RGBA decode + cache, RGBA RAM accounting. |
| `blood/render_tiles.blood` | Map grid parse/base-terrain inference (Go `LoadCurrentMap`), tile hash (Go `uint32` semantics), `select_tile_key`, `floor_key_for_diag`, autotiled wall masks, procedural ashlar wall/gate tiles, contact shadows/door aprons, `detailTile` + `dressGround`, D1 diagonal wall renderer (padded overhang layer, exact palette/cap logic from `diag_wall.go`). Tavern/chapel row constants. |
| `blood/render_sprites.blood` | Building metadata/variant selection, prop height/regional tables, outdoor entity emission (buildings, market→stall override, props, tree variants, bench pairs), interior `InteriorProps` emission (U-counter classifier, beer overlays, beds, chairs, pews, pulpit, candelabra, fonts), Y-sort by `(ground_y, layer)` with stable ties, ground/contact shadows, night tint, evening/night glows. |
| `blood/render_scene.blood` | Renderer compositions: Alderbury town (day/night/morning/evening), tavern interior, chapel interior, Alderbury wilds diagonal slice; shell painters (tavern plaster/oak/stone/wainscot/windows/back-bar/rug; chapel ashlar/apse/dais/steps/rose/lancets/runner), ambient, glows, beams, floor pools, prop shadows, vignette, motes, camera helper. |
| `blood/render_wasm.blood` | `@export` cdylib entry (`cr_scene_count`, `cr_render_scene`, `cr_root`) for WASM framebuffer rendering; 0 imports. |
| `blood/render_tests.blood` | 13 tests: asset decode/cache, blend/tint/scale/flip/clip, shadow/glow/vignette/hash, current-main map dims/spawns/diagonals, masks/tile selection, diagonal pixels, Y-sort, interior prop counts/layers, tavern/chapel/town day+night/wilds scene determinism + brightness + pixel checks. |
| `blood/gen_embed_assets.mjs` | Standalone Node generator: reads only committed `blood/assets/**` and emits `blood/assets_gen.blood` + `blood/maps_gen.blood` (no Go, no npm deps). |
| `blood/main.blood` | Additive scene CLI (`--scene town|town-full|town-night|tavern|chapel|wilds-diag`, `--out`, `--width`, `--height`, `--tick`, `--bench N`). Legacy demo path untouched. |
| `blood/package.blood` | Added `ffi: Ffi { symbols: ["cr_*"] }` for the WASM renderer exports. |

## Asset pipeline

- **Committed copies** under `blood/assets/` (142 PNGs, **878,340 B**):
  - `tiles/` 16 files (40,202 B)
  - `props/` 72 files (566,598 B)
  - `buildings/` 14 files = Alderbury base 7 + `alderbury_*_v1` 7 (207,910 B)
  - `paperdoll/head` + `paperdoll/weapon` 32 files (35,411 B)
  - `characters/` 8 pre-rendered 128×160 PNGs (28,219 B) exported once through Go `gfx.RenderAvatarStillRGBA` (temporary oracle export, then the temp Go command was deleted): player knight/bald, bishop, Alderbury innkeeper/farmer/merchant stills. No Go remains in build/test/runtime.
  - `maps/world.yaml` committed copy of current-main `internal/data/world.yaml` (23,176 B); `maps_gen.blood` embeds all 4 cities' town/wilds rows.
  - `manifest.json` records key/bytes/dimensions/SHA-256 + provenance.
- **Embedding**: `gen_embed_assets.mjs` base64-encodes the 142 PNGs into `blood/assets_gen.blood` (1,189,064 chars ≈ 1.13 MiB source). Lazy decode only touches assets actually visible per scene.
- **Why subset**: full `internal/gfx/assets` is ~6.7 MiB PNG + 4.99 MiB font. Wave 1 embeds only the ~0.86 MiB needed for Alderbury town/tavern/chapel/wilds slice, keeping source/exe/WASM workable. Future full port should either expand the subset per scene or let the web host fetch `assets/` files (font/audio/other cities); the manifest already gives the mapping.
- **Build impact**: `blood check` OK; native release exe **2,914,304 B**; WASM cdylib **2,106,494 B** with **0 imports** (exports `memory,__wasm_call_ctors,blood_alloc,blood_free,__blood_last_trap_ptr,cr_render_scene,cr_root,cr_scene_count`); WASM build 13.96 s cold; native release rebuild 14.19 s; incremental native rebuild ~2–5 s. Node smoke render via WASM: 240×160 tavern 50.7 ms cold (decode included), 38,400/38,400 opaque pixels.

## Renderer behavior (Go parity target)

- Terrain pass: scene `select_tile_key` (tavern/chapel walls/floors, outdoor walls/cliffs/stairs/wheat/water1-2/bridge/grass+flower 1/7 hash/dirt/cobble/plaza checker), `detailTile` grass tufts/flowers/water glints/edge blend, `dressGround` flowers/reeds/plaza rings/bridge rails, procedural ashlar wall autotiles (4-bit conn mask + diagonal miter hints + 8 px courses), gate arches, contact shadow strips, doorway apron, diagonal walls with D1 end masks/caps/overhang.
- Time-of-day: terrain `ColorScale` (morning/noons/evening/night) applied to world before entities; night entity pass `(0.48,0.59,0.81)` on `nightFx`/buildings/trees; evening/night building window/door glow + lantern/campfire glows; deterministic motes.
- Entities: building anchors/heights from Go meta (Alderbury door anchors 0.325 tavern, 0.5 others; heights 112–204), `BuildingVariantForTile` hash with `<city>_<id>_v1` variants, market x≥29→stall, prop target heights (`hdPropHeight`), regional prop remaps, trees, bench `bb` centering, Y-sort `(groundY, layer)` stable, bottom-center anchors, uniform `snapPixelScale`, nearest scaling, flip, soft contact/cast shadows.
- Interiors: tavern shell (floor asset + wall-base AO, plaster/oak/stone wainscot north wall, mullioned amber windows, back-bar bottle shelves, side walls/sconces, partition walls, void, rug with gold braid/medallion/weave), chapel shell (ashlar wall mass/faces, pilasters, rose window + lancets, banners, dais marble with gold trim/riser, 3-tread steps, chapel floor asset + AO, crimson runner with lozenges, ambient, rose/lancet beams + colored floor pools, candelabra/pulpit/sconce glows), prop shadows from Go footprint table, vignette; furniture and actors drawn via the same Y-sort list (pew/chair back −1 vs front +1, beer overlays +1).
- Characters: still 72 px sprites (128×160 → 72 display) for player knight, tavern keeper, farmer, merchant (flipped left), bishop (elevation 12 px, groundY 146). Selected positions: Alderbury player (22,12), farmer (20,14) facing up, merchant (24,11) facing left; tavern keeper (10,2), player (13,11); chapel bishop (14,4), player (14,17).

## Proof outputs (absolute paths)

Root: `C:\Users\volta\orca\workspaces\consolord\blood-render\proof\blood-render\`

| Image | Size | Hash (fnv32) | Bytes |
|---|---|---|---|
| `tavern_day.png` (`tavern.png`) | 1120×448 | 612315017 | 260,094 |
| `chapel_day.png` (`chapel.png`) | 928×608 | 755444306 | 1,087,792 |
| `town_day.png` (`town.png`) | 1280×720 (cam 80,54) | 1709814877 | 2,161,995 |
| `town_night.png` | 1280×720 (cam 80,54) | 3388937882 | 1,961,491 |
| `town_full.png` | 1920×896 (cam 0,0) | 739976231 | 3,846,705 |
| `wilds_diag.png` | 960×448 (cam 992,576) | 2447889778 | 990,868 |

Also: `bench.txt`, `vm-test.log`, `native-test.log`; Go reference exports extracted read-only from main under `go-ref-main/` and earlier proofgen NPC-P2 refs under `go-ref/`.

### Performance (Windows native release, warm asset cache, 24 frames after warm-up)

| Scene | Viewport | avg ms | min ms | max ms | Assets decoded | RGBA cache bytes |
|---|---|---:|---:|---:|---:|---:|
| tavern | 1120×448 | 28.1 | 21.4 | 34.0 | 22 | 449,200 |
| chapel | 928×608 | 28.2 | 21.4 | 34.5 | 8 | 347,456 |
| town day | 1280×720 | 23.4 | 17.0 | 33.6 | 35 | 1,858,880 |
| town night | 1280×720 | 33.1 | 22.2 | 40.5 | 35 | 1,858,880 |
| wilds diag | 960×448 | 10.4 | 6.5 | 14.5 | 12 | 209,824 |
| town full | 1920×896 | 41.1 | 31.9 | 53.5 | 35 | 1,858,880 |

Frame buffers: 1280×720 = 3.69 MB, 1920×896 = 6.88 MB, tavern 2.01 MB, chapel 2.26 MB. Single-frame render+PNG in `bench.txt`; `blood test --engine vm` 25/25 passed in 96.3 s, native 25/25 in 7.6 s.

Note: software scalar pixel rendering is ~20–40 ms/frame at 720p (town day avg 23 ms), i.e. below 60 fps budget without optimization; this is a wave-1 correctness/fidelity baseline. Next optimization levers: SIMD blits, pre-rendered/baked terrain cache + dirty rects, avoiding per-pixel glowing on large radii, native/WebGL texture path for web host.

## Visual comparison vs Go reference (`docs/BLOOD_PORT_SPECS/export/ref` on main)

- Town layout, buildings/variants, market stall, props, trees, pond/bridge, wheat fields, diagonal-wall enclosures, player/NPC placement and night grade match closely. Differences: procedural baked ground (soft foliage shading/grass-edge blend) is approximated by tiles + detail/dress pass; tree/stone ground shadows are soft ellipses instead of alpha-projected cast shadows; window/forge/smoke FX simplified; motes are deterministic specks.
- Tavern matches room layout, counter/keg/mug overlays, keeper/player, tables/chairs, hearth, bed, rug, windows, lighting; differences: floor uses `tavern_floor.png` instead of procedural staggered plank painter (close look but not pixel-identical), wall sconce/back-bar details simplified, rug medallion simplified.
- Chapel matches apse/dais/steps/pulpit/bishop/pews/candelabra/fonts/runner/layout; differences: floor uses `chapel_floor.png` rather than Go's large marble slab painter, wall ashlar/rose tracery simplified, beams/pools approximate.
- Alderbury wilds diagonal slice shows the D1 diagonal wall cluster around the enclosure connected via padded overhang layer; no monsters exported for wave 1, so monster symbols are not drawn.

## Remaining work / gaps

1. Full character procedural pipeline: paper-doll body/gear/hair/beard/face/poses + motion animations (walk 14t/run 9t, 8-phase stride), NPC facing/walk cycles; wave 1 uses pre-rendered stills and no animation.
2. Full interior shell parity: port remaining `interior.go`/`chapel_scene.go` procedural details (tavern plank floor, chapel slab floor, exact rose/lancet tracery, sconces/banners/niches, sculpted light beams, prop shadow alpha), exact doors/door-open FX, building window-point lighting/smoke/forge using `building_proto_meta.go` window anchors.
3. Exact pixel parity harness vs exported Go scene refs (diff metrics/per-region thresholds); current test proves determinism/non-empty/brightness, not pixel equality.
4. Other cities/regions (Eisenberg/Bruges/Winchester buildings/assets, cave, ruins, monsters 9×2 frames), full asset set (font 5 MB, audio, portraits, scenery), scorched/evening/morning proof coverage.
5. Performance to 60 fps: SIMD/blit specialization, cached terrain layers, lower-glow cost; web host integration with WASM canvas (current WASM export verified in Node only, no committed HTML host).
6. UI/i18n/audio remain other workstreams; `blood/embedded.blood` and shared data/game files untouched (core worker owns regenerating them).

## Merge notes

- New files: `blood/render_assets.blood`, `render_tiles.blood`, `render_sprites.blood`, `render_scene.blood`, `render_wasm.blood`, `render_tests.blood`, `assets_gen.blood`, `maps_gen.blood`, `gen_embed_assets.mjs`, `assets/**` (PNG copies, manifest, maps/world.yaml).
- Shared files touched additively: `blood/main.blood` (scene CLI branch + needs Clock), `blood/package.blood` (`ffi.symbols: ["cr_*"]`), `blood/render.blood` (appended functions only). No edits to `data.blood`, `game.blood`, `world.blood`, `npc.blood`, `i18n.blood`, `ui.blood`, `audio.blood`, `web/`, `embedded.blood`, `port_tests.blood`.
- Temporary Go usage (deleted, not part of build): `cmd/tmpbloodexport` one-off avatar PNG export; `go run ./cmd/proofgen -npcp2` for reference renders. No Go invocations in Blood build/test/scripts.
