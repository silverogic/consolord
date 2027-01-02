# 04 — Asset Inventory

All game assets are PNGs embedded via `//go:embed` in
`internal/gfx/assets.go:15-16` (`assets/font.otf`, `icon.png`,
`tiles/*.png`, `sprites/*/*.png`, `sprites/paperdoll/*/*.png`).
Dimensions below measured from the PNG headers at commit `a9ca410`.
Roles are from the load tables in `internal/gfx/assets.go:64-137`.

---

## 1. `assets/tiles/` — 16 × 32×32 HD terrain tiles

Loaded by name into `Assets.Tiles` (`assets.go:64-73`); `HDTilePx = 32`.

| File | Role (key → use) |
|---|---|
| grass.png | `grass` — `, ^ r u` base terrain |
| grass_flower.png | `grass_flower` — 1/7 hash variant of grass |
| cobble.png | `cobble` — default town floor |
| plaza.png | `plaza` — checkerboard town road/plaza |
| wall.png | fallback wall (autotiled walls are procedural, see 02) |
| cliff.png | `cliff` — `:` tiles |
| stairs.png | `stairs` — `_` tiles |
| water1.png / water2.png | `water` — `~`/`=` animated 2-frame |
| bridge.png | `bridge` — `=` overlay |
| wheat.png | `wheat` — `"` farm field |
| cave_floor.png / cave_wall.png | cave wilds (eisenberg/winchester) |
| tavern_floor.png / chapel_floor.png | interior floors |
| dirt_path.png | wilds floor |

Also: `building_parts/atlas.png` 375×26 — baked material/detail stamp atlas
for procedural buildings (`proofgen -batlas` regenerates it,
`cmd/proofgen/main.go:92,113-118`).

## 2. `assets/sprites/buildings/` — 7 types × cities × variants

Base files `tavern/cottage/market/smithy/chapel/dock_warehouse/watchtower.png`
plus per-city `<city>_<id>.png` and curated `<city>_<id>_v1.png`
(`assets.go:89-117`; `BuildingVariantForTile`, `BuildingMetaForVariant`).

| Building | Size (px) |
|---|---|
| tavern | 280×188 |
| cottage | 256×156 |
| market | 288×112 |
| smithy | 272×188 |
| chapel | 256×204 |
| dock_warehouse | 320×188 |
| watchtower | 150×204 |

All city variants share the base dimensions (verified: alderbury/eisenberg/
bruges/winchester × v0/v1 sets). Loaded through `loadBeveledPNG` (bakes
silhouette bevel/AO) unless `isProtoBuilding(id)` (R1 prototypes skip bevel).

## 3. `assets/sprites/monsters/` — 9 species × 2 frames, 112×112

`slime, wolf, goblin, rock_golem, pirate, sea_serpent, skeleton, dark_knight,
bandit` — each `<id>.png` (idle) + `<id>_move.png` (walk/wander frame)
(`assets.go:75-86`). Symbol map in `monsters.yaml` (`s w g G p S k K b`).

## 4. `assets/sprites/props/` — HD furniture/props (74 files)

Loaded via `hdPropIDs` (`assets.go:148-159`); missing files fall back to
procedural 8px sprites. Key sizes (px, w×h):

| Group | Files | Sizes |
|---|---|---|
| Interior tavern | tavern_hearth 121×128, tavern_bar 144×80, tavern_table{,_plain} 112×67, tavern_bed 82×112 | |
| Bar counter (ㄷ) | tavern_counter_{h,corner_left,corner_right,arm_left,arm_right} 32×44 each | 1:1 per tile |
| Draft beer | beer_keg 32×64, beer_mug 18×48, beer_mugs 32×48 | tall padded canvases |
| Chairs (sit) | tavern_chair_{down,up,side}_{back,front} 56×56 ×6 | layer −1/+1 pairs |
| Chapel | chapel_altar 128×128, chapel_pew{,_up_back,_up_front} 128×75, chapel_candelabra 51×112, chapel_font 64×96, chapel_pulpit 96×144 | |
| Town props | barrel 51×61, bench 80×40, planter 75×63, banner 51×82, fence 81×49, stump 83×53, mushrooms 67×63, lantern 12×20, campfire 64×58, chest 64×64, well 74×96, fountain 96×86, cart 96×75, crates 64×61, haystack 64×48, quest_board 64×58, anvil 84×76, stall 79×77, statue 80×88 | |
| Nature/wilds | tree 88×96, oak 86×82, fir 65×85, spruce 71×86, lime 89×82, willow 79×82, apple 83×82, blossom 80×80, fruit 81×78, flowers 77×69, reeds 81×75, boulder 64×55, rocks 76×56 | |
| Scenery ruins | arch 89×69, tent 81×62, ruin_pillar 36×64, column 69×76, grave 66×69, sarcophagus 78×67, candles 51×74, crystal 56×68, pithead 79×62, orecart 68×59, palm 72×76, nets 80×65, driftwood 77×72, shells 75×60 | |

Target heights at draw time come from `InteriorProps` (doc 02 §1) or the
entity `targetH` values in `app.go` (~64–96 for props).

## 5. `assets/sprites/portraits/` — 11 × 128×128 + 1 scene

`npc_{innkeeper,merchant,guildmaster,coachman,priest,bishop,miller,smith,
captain,scholar}.png` 128×128 (`portrait_id` fallback / dialogue portraits,
`assets.go:123-130`); `tavern_interior.png` 308×210 (tavern menu backdrop).

## 6. `assets/sprites/scenery/` — zone backdrops

`forest, cave, town, fields, coast, crypt, forge, harbor` 570×146
(`assets.go:131-137`, key `art_<id>`); `earth, grass, river, stone` 128×128.

## 7. `assets/sprites/paperdoll/` — layered character parts, all 128×160

`head/` (20 files): `bishop_mitre{,_up}, iron_helm{,_side,_up},
ranger_hood{,_side,_up}, scholar_cap{,_side,_up}, straw_hat{,_side,_up},
tricorn_hat{,_side,_up}, wizard_hat{,_side,_up}` — 6 headgears × 3 directions
(down/side/up).

`weapon/` (12 files): `archer_bow, forge_hammer, grip, grip_leather,
grip_steel, knight_sword, mage_staff, merchant_dagger, spyglass, tome,
walking_cane, wheat_sack`.

`model/approved.png` 1024×1024 — reference/base model sheet.

`icon.png` 256×256 (window icon), `font.otf` (embedded font for
`text/v2`).

---

## 8. Generators (which cmd produces which assets)

| Command | Output | Notes |
|---|---|---|
| `go run ./cmd/generate-assets -generate-gear <dir>` | 128×160 gear PNGs via `gfx.BakeGearMatrix`, per bodytype (`balanced/compact/broad/tall` or `all`) | `cmd/generate-assets/main.go:13-58` |
| `go run ./cmd/generate-assets -generate-hair-beard <dir>` | 128×160 hair/beard/face PNGs via `gfx.BakeAllHairBeardAssets` | same file |
| `go run ./cmd/generate-gear -out proof/gear [-all] [-check] [-update-golden]` | full gear pipeline: PNGs + contact sheets + catalog + manifest; QA + golden `testdata/gear_manifest.sha256` | `cmd/generate-gear/main.go` |
| `go run ./cmd/chairgen [-out dir]` | `tavern_chair_{down,up,side}_{back,front}.png` + clean `tavern_table_plain.png` via `internal/chairgen` | `cmd/chairgen/main.go` |
| `go run ./cmd/pewgen [-props dir]` | `chapel_pew_up_{back,front}.png` derived from `chapel_pew.png` via `internal/pewgen` | `cmd/pewgen/main.go` |
| `go run ./cmd/tavernbargen [-out dir]` | counter pieces, `tavern_bar`, `beer_keg`, `beer_mug(s)` via `internal/tavernbargen` | `cmd/tavernbargen/main.go` |
| `go run ./cmd/generate-hat-side [-out dir]` | 6 `<id>_side.png` headgear sprites via `gfx.WriteHeadgearSideAssets` | `cmd/generate-hat-side/main.go` |
| `go run ./cmd/proofgen -bvariants` | regenerates `<city>_<id>.png` building variants + `building_parts/atlas.png` (`-batlas`) into `internal/gfx/assets/...` | `cmd/proofgen/main.go:87-118` |
| `go run ./cmd/verify-assets` | validation only (no writes) | `cmd/verify-assets/main.go` |
| `cmd/previewproof`, `cmd/npcproof`, `cmd/hairproof`, `cmd/*proof` | render proof PNGs to `proof/` — QA artefacts, not shipped assets | — |

Procedural (non-PNG) art baked at runtime: HD tiles are PNG but walls/gates/
doors/diag-walls are generated per-frame-state by `wall_door.go` /
`diag_wall.go` into `WallDoorCache`; interiors are painted by
`drawTavernTile`/`drawChapelTile` (`interior.go`); terrain ground is baked by
`groundArt.bake` (`landscape.go:50+`).
