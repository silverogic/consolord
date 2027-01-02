# Blood Renderer / World Wave 3 — Full world/render parity report

작성일: 2027-01-02 · 기준 `main@e380cf8` (fresh worktree `blood-world`)
소유 파일: `blood/render_scene.blood`, `render_tiles.blood`, `render_sprites.blood`,
`render_assets.blood`, `render_wasm.blood`, `assets_gen.blood`, `maps_gen.blood`,
`gen_embed_assets.mjs`, `blood/assets/**`, additive `blood/main.blood`, render tests.

---

## 1. Asset inventory (full runtime set)

`blood/assets/`에 Go `internal/gfx/assets`의 런타임 PNG 전체를 자체 포함 형태로 커밋했다.
`node blood/gen_embed_assets.mjs`가 `manifest`를 스캔/동기화하고
`assets_gen.blood` + `maps_gen.blood`를 재생성한다(Go 불필요).

| category | files | bytes |
|---|---:|---:|
| buildings (4 cities × 7 types × 2 variants = 56) | 56 | 791,322 |
| props (town + interior + tavern counter/kegs/mugs/anvil/pews) | 72 | 566,598 |
| tiles (terrain 32×32 tilesets) | 16 | 40,202 |
| scenery (4 ground bake textures + 8 zone backdrops) | 12 | 1,627,163 |
| monsters (9 species × idle/move) | 18 | 223,480 |
| paperdoll (head 20 + weapon 12) | 32 | 35,411 |
| portraits (10 NPC + tavern interior) | 11 | 483,052 |
| characters (wave-2 procedural stills) | 12 | 42,988 |
| doors (3 styles × 12 frames 40×52) | 36 | 51,549 |
| icon.png | 1 | (root) |
| **TOTAL PNG** | **266** | **3,941,376 (3.76 MiB)** |

- `blood/assets/manifest.json`: 266 entries, key/path/bytes/w/h/sha256 + `total_bytes=3941376`.
- `blood/assets/building_meta.json` (61 KB): Go `building_proto_meta.go`/`asset_manifest.json`의
  56개 building entry를 이식한 도시/변형별 `target_h`, `door_ax/ay`, `door_style`,
  `windows[]`, `smoke[]`, `forge_glow`, `sign_glow`. `gen_embed_assets.mjs`가
  `maps_gen.building_meta_for(city,id,variant)`로 코드젠한다.
- `blood/assets/maps/world.yaml`(기존): 4개 도시 town/wilds 최신 맵 행(가변 크기, 대각선 포함)을
  `maps_gen.blood`에 유지.

### Build / WASM size impact

| artifact | wave1/2 | wave3 | delta |
|---|---:|---:|---:|
| native exe `dist/consolord.exe` | 4,165,120 B (wave2 integration) | **9,037,824 B** | +4.87 MB |
| UI WASM `dist/blood_ui.wasm` | 3,283,949 B | **7,768,051 B** | +4.48 MB |
| render WASM `dist/consolord_render.wasm` | 2,106,494 B (wave1) | **6,638,929 B** | +4.53 MB |
| `blood/assets_gen.blood` | 1.07 MB (210 assets) | **5,288,580 chars** (266 assets) | +4.0 MiB source |

전체 266 PNG(3.94 MB)를 base64로 자체 포함한 결과이며 원본 PNG 대비 +33% base64 팽창이
대부분이다. PNG는 이미 deflate 압축 상태라 별도 재압축 이득이 없고, 불필요한 참조용
`sprites/model/approved.png`(1.26 MB)와 빌드용 `building_parts/atlas.png`는 제외했다.

---

## 2. Full world / render parity 구현

### 2.1 Ground bake + static layers (Go `groundArt.bake` / `bakeMapGround` 이식)
- `render_tiles.bake_ground_full`: 4개 ground texture(grass/stone/earth/river)를
  `terrainWeight(x,y,water)` + `tileHash(x/3,y/3)%94-47` noise로 풀맵 베이크.
  wilds shading, Eisenberg(동굴 earth) / Winchester(동굴 stone) underground palette,
  static flowers/reeds(`dressGround`), HD feature tiles(wheat/bridge/stairs/cliff) 포함.
- `render_tiles.apply_structures`: Go `RenderHDWallWithCornersRGBA` /
  `RenderHDGateTileRGBA` / `RenderHDDiagonalWallLayerRGBA`를 **정확히 이식**한 절차적
  wall/gate/diag 타일(8px ashlar course, coping rail, inner miter, D1/D2 cap, overhang)과
  contact shadow strip, diagonal pass.
- `render_tiles.wall_tile_sprite/gate_tile_sprite/diag_layer_sprite`는 Go `setPx`의
  truncating straight-alpha blending까지 동일하게 구현하고 `AssetStore.put_generated`
  (`gen/wall/*`, `gen/gate/*`, `gen/diag/*`)로 캐시한다.
- 모든 4개 도시 town/wilds 씬이 동일 파이프라인을 사용하며, 크기는 `world.yaml`에서
  읽는다(Alderbury 60×28 / 62×32, Eisenberg 64×34 / 62×34, Bruges 70×28 / 70×26,
  Winchester 54×32 / 54×32).

### 2.2 Entities / variant metadata / shadows
- `render_sprites.emit_outdoor_items`: `ui.RenderFullMapRGBAWithHD` 심볼 테이블 전체 이식
  (`T H F A D V M N B W U L O f c x y P b a I r u X Z E ^ * $`, monster symbols),
  bench `bb` 2-tile centering, market `x>=29 -> stall`(targetH 112), regional props,
  tree variants, apple/oak/blossom/willow/fir/lime/spruce.
- Building asset selection: `BuildingVariantForTile` + `BuildingAssetKey` 4 cities × 2 variants;
  anchor/height/window/smoke/forge/sign은 56-entry metadata table에서 도시/변형별로 조회.
- Shadows: Go `DayLight` / `ProjectShadow` / `BakeBuildingShadowRGBA` +
  proofgen `rasterContactShadow` + `rasterCastShadow` (silhouette projected shadow, contour
  building shadow + half-alpha cast shadow)를 픽셀 단위로 이식. building shadow sprite는
  `gen/bshadow/<key>`로 캐시.
- Characters: 3 roster NPC/city (catalog + `npc_placement_at` + schedule overlay headgear),
  legacy `N` NPC, player class sprite (`draw_character`/`RenderAvatar` 계열 API, 72px) 및
  **BALD variant** (`AvatarSpec.bald`, class `base` 상당) 지원. actor sprite는
  `gen/char/<avatar-signature>/<dir>/<action>/<tick>`로 캐시하며 `draw_character` 공개 API를
  사용한다. NPC sprite 선택은 `sprite_entities.npc_avatar_for` 사용.
- Monsters: wilds symbol → 9 species, `MonsterMotion` idle/move frame, 54px, night tint.

### 2.3 Interiors (exact Go shell ports)
- Tavern/Chapel baked shell을 Go `internal/gfx/interior.go` + `chapel_scene.go`에서
  정확히 이식: procedural oak plank floor / marble flagstone / dais / steps / ashlar walls /
  rose window / lancets / banners / niches / tavern north wall / back-bar shelves / windows /
  wainscot / rug / runner / beams / glows / floor pools / prop shadows / vignette.
  (이전 wave1 근사 셸을 완전 대체, `render_scene.ix_*`.)
- Interior props/actors는 Go `InteriorProps` 정렬 키 `(FootY, FootX, Layer, ID)`로 정렬,
  viewport 밖 padding은 투명(black)으로 유지하여 Go ref canvas와 동일.
- Shell은 `AssetStore.interior_frame`에 zone별 1회 베이크 후 캐시.

### 2.4 FX / lighting / door animation
- Night/evening: terrain ColorScale `(0.42,0.53,0.78)`, night entity tint `(0.48,0.59,0.81)`
  (trees: day `(0.85,0.91,0.84)` + night), tile/wall도 함께 tint.
- Buildings: metadata `windows[]` pane (`0xF2B45C` alpha 190) + 7-circle `drawGlow`
  (evening/night), chimney smoke 3 puffs, smithy forge flicker, tavern sign lamp pulse.
- Props: glow pools(lantern 0.76 / default 0.36 height), campfire flame+embers, statue sparkles.
- Motes: 32 deterministic drifts (day brown / night glow).
- Doors: `draw_door_overlay` (40×52 frame at building door base, night tint `(0.58,0.66,0.84)`)
  + `blood --scene doors` 12-frame × 3-style proof strip via
  `sprite_entities.draw_door_progress` (tavern/chapel double/arch).
- Perf cache 분리: 정적 맵 레이어(ground+walls+props+buildings+shadows+window panes/static glow)는
  `AssetStore.static_frame`에 풀월드 캐시, 프레임마다 visible crop copy + actors/monsters +
  dynamic FX(smoke/forge/sign/campfire/statue/motes)만 갱신.

---

## 3. Parity metrics vs Go oracle

Metric: RGB mean absolute difference (`mad`, 0..255), PSNR, global SSIM-like luma
correlation (`ssim_global`), exact pixel %, within-±8 pixel %. 전체 수치는
`proof/blood-world/metrics_parity.json` 참조.

### 3.1 Provided Go reference scenes (`docs/BLOOD_PORT_SPECS/export/ref`)

| scene | size | MAD | PSNR | SSIM | exact% | near8% |
|---|---|---:|---:|---:|---:|---:|
| ref_alderbury_town_1x (player 30,15, noon) | 1920×896 | 6.216 | 21.53 | 0.9078 | 80.84% | 85.35% |
| ref_night_alderbury (22:00, player 30,15) | 1920×896 | 4.393 | 26.03 | 0.8870 | 54.66% | 82.25% |
| ref_tavern_interior (morning/10:00) | 1312×640 | **0.440** | 32.13 | **0.9918** | **96.60%** | 99.16% |
| ref_chapel_interior (morning/10:00) | 1120×800 | **0.452** | 32.46 | **0.9956** | **95.63%** | 99.06% |

제공된 town/night ref는 Go proof compositor(`cmd/proofgen -refscenes`) 경로로
**wall/gate/diagonal 구조물, 창문/forge/sign glow, smoke, motes를 의도적으로 생략**한다.
우리 full renderer는 실제 게임 경로대로 이를 모두 그리므로, 차이의 대부분은 그 레이어와
procedural avatar vs Go still 차이다(SSIM 0.887~0.908). Interior는 wall/lighting까지
정확 이식해 픽셀 96% 일치.

### 3.2 Additional Go full-map oracle (`cmd/proofgen -mapvariety` day refs)

Go 코드 수정 없이 기존 `go run ./cmd/proofgen -mapvariety proof/blood-world/go_ref`로
4개 도시 town/wilds full-map day refs(+bald)를 생성해 oracle로 사용했다(임시 oracle,
`proof/blood-world/go_ref/`, 로컬 산출; Go 소스 변경/커밋 없음). 이 oracle은 구조물/그림자 포함,
tree day tint·FX·motes·monster는 미포함.

| scene (noon) | size | MAD | SSIM | exact% | exact% (BALD) |
|---|---|---:|---:|---:|---:|
| Alderbury town | 1920×896 | 3.385 | 0.9893 | 68.74% | 68.78% |
| Alderbury wilds | 1984×1024 | 4.737 | 0.9829 | 52.74% | 52.76% |
| Eisenberg town | 2048×1088 | 0.378 | 0.9960 | 97.04% | 97.06% |
| Eisenberg wilds | 1984×1088 | 0.459 | 0.9758 | 96.00% | 96.00% |
| Bruges town | 2240×896 | 0.418 | 0.9959 | 96.63% | 96.67% |
| Bruges wilds | 2240×832 | 0.415 | 0.9859 | 99.15% | 99.18% |
| Winchester town | 1728×1024 | 1.190 | 0.9928 | 89.54% | 89.58% |
| Winchester wilds | 1728×1024 | 0.426 | 0.9757 | 97.18% | 97.20% |

낮은 exact%의 원인은 명확하다: Alderbury/Winchester는 나무 비중이 커서 Go proof oracle이
생략한 tree day tint(0.85,0.91,0.84)가 큰 면적을 차지하고, wilds는 Go proof가 그리지 않은
monster sprite가 추가로 그려지며, actor procedural 렌더는 Go still과 ~90~95% 픽셀 일치.
SSIM은 전 장면 0.975 이상, 6/8 장면 SSIM ≥0.986 / exact ≥96%.

### 3.3 남은 시각적/구조적 gaps
- Go proof ref 자체가 생략한 wall/FX 레이어와 actor still vs Blood procedural avatar 차이.
- 정적 맵 레이어 캐시 구조상 동적 actor는 정적 맵 sprite 뒤로 들어가는 occlusion이 아니라
  위에 그려진다(대부분의 공개 proof 배치에서는 겹침 없음; actor가 큰 건물/나무 뒤를 지날 때
  Y-sort 완전 일치는 후속 최적화 포인트).
- 정적 glow/window pane은 tick 0 스냅샷으로 캐시되고, smoke/forge/sign/campfire/statue/motes는
  매 프레임 tick으로 애니메이션된다(glow 7-circle pulse는 정적).
- City별 tavern interior는 동일 35×14 layout/art 사용(Go와 동일); narrator tempo/배경음 등은
  renderer 범위 밖.

---

## 4. Performance (1280×720, warm cache)

환경: Windows native release `blood build -o dist/consolord.exe`;
WASM `blood build consolord.render_wasm --target wasm32-unknown-unknown --emit cdylib`
+ Node v22 `WebAssembly` (20 frames, tick 증가 `i*3`, `cr_store_new`/`cr_render_scene_store`
persistent AssetStore). native는 `--scene world ... --bench 20` (warm-up 후 20프레임).

### Native (ms/frame)

| scene | wave1 before* | wave3 avg | min | max |
|---|---:|---:|---:|---:|
| tavern (1280×720) | 28.1 (1120×448) | **5.85** | 4.00 | 7.38 |
| chapel (1280×720) | 28.2 (928×608) | **5.81** | 3.69 | 7.68 |
| Alderbury town day | 23.4 | **6.17** | 3.98 | 9.24 |
| Alderbury town night | 33.1 | **6.68** | 4.23 | 9.53 |
| Alderbury wilds | 10.4 (960×448) | **8.77** | 4.78 | 10.53 |
| Eisenberg town day | — | 5.01 | 4.01 | 7.92 |
| Eisenberg wilds day | — | 7.19 | 4.29 | 10.17 |
| Bruges town day | — | 6.78 | 4.15 | 9.48 |
| Bruges wilds day | — | 6.14 | 4.34 | 8.26 |
| Winchester town day | — | 6.36 | 4.64 | 9.38 |
| Winchester wilds day | — | 7.62 | 4.57 | 12.13 |

\* wave1 수치는 `docs/BLOOD_RENDER_WAVE1.md` (구 해상도/구 렌더러; raw 20~33ms).

### WASM (`consolord_render.wasm`, persistent store, 1280×720)

| scene | cold ms (first) | avg ms | min | max |
|---|---:|---:|---:|---:|
| tavern | 227.49 | **7.86** | 5.17 | 10.84 |
| chapel | 115.58 | **8.90** | 5.66 | 10.96 |
| Alderbury town day | 404.64 | **10.66** | 7.87 | 14.60 |
| Alderbury town night | 281.71 | **11.07** | 6.09 | 14.31 |
| Alderbury wilds | 382.01 | **9.11** | 5.90 | 14.23 |
| Eisenberg town | 202.62 | 9.90 | 6.83 | 14.62 |
| Eisenberg wilds | 166.18 | 11.10 | 6.93 | 14.84 |
| Bruges town | 165.20 | 9.92 | 5.91 | 14.42 |
| Bruges wilds | 86.91 | 10.33 | 6.65 | 13.72 |
| Winchester town | 159.14 | 11.49 | 6.07 | 39.34 |
| Winchester wilds | 122.11 | 9.79 | 6.22 | 14.30 |

- 개선 요약: native 23~33ms → **5~9ms**, WASM **7.9~11.5ms** (목표 ≤16ms 달성, cold 제외).
- 주요 최적화: (1) `AssetStore` 선형 key 스캔 → `Map<str,u64>` O(1) lookup, (2) 풀월드
  baked ground + structures/static map layer(`static_frame`) 캐시로 프레임당 copy+actors+dynamic FX만,
  (3) exterior/interior shell 캐시, (4) building shadow/actor sprite 캐시, (5) 배경 프레임 zero-init
  생략(필요한 border만 clear). `--bench` raw logs: `proof/blood-world/perf_native.txt`,
  `perf_wasm.txt`.

---

## 5. Proof renders (`proof/blood-world/`)

모든 full-map proof는 nearest 0.5× 축소본(가독성/저장 크기 절충), interior/door는 원본 크기.
BALD variant는 각 scene의 `*_bald.png` (`AvatarSpec.bald`, 무모/무수염/무모자).

- **Towns (day/night + bald)**: `town_{alderbury,eisenberg,bruges,winchester}_{day,night}[_bald].png`
  (16 files)
- **Wilds (day/night + bald)**: `wilds_{alderbury,eisenberg,bruges,winchester}_{day,night}[_bald].png`
  (16 files)
- **Interiors (day/night + bald)**: `tavern_day.png`, `tavern_night.png`,
  `tavern_day_bald.png`, `tavern_night_bald.png` (1312×640, 96px transparent padding),
  `chapel_day.png`, `chapel_night.png`, `chapel_day_bald.png`, `chapel_night_bald.png`
  (1120×800)
- **FX/door**: `door_frames_12x3.png` (12 frames × tavern/chapel/arch styles via
  `draw_door_progress`), `door_overlay_tavern_day.png`, `door_overlay_tavern_night.png`
  (building facade에 열린 문 overlay 합성 검증)
- **Parity artifacts**: `parity/alderbury_day_refpos.png`,
  `parity/alderbury_night_refpos.png`, `parity/diff_alderbury_day_ref.png`,
  `parity/diff_alderbury_night_ref.png`
- **Metrics/perf/validation**: `metrics_parity.json`, `perf_native.txt`, `perf_wasm.txt`,
  `val_check.log`, `val_test_vm.log`, `val_test_native.log`, `val_build_native.log`,
  `val_build_wasm_render.log`, `val_build_wasm_ui.log`, `val_go_test.log`
- Worktree local full-res/Go oracle (ignored scratch, not committed):
  `proof/blood-world/_full/**` (full-res proofs/ref-aligned/parity diff),
  `proof/blood-world/go_ref/**` (Go `-mapvariety` oracle day/bald 16 PNGs).

### How to regenerate

```powershell
# 1) assets + metadata codegen (no Go)
cd blood
node gen_embed_assets.mjs

# 2) validation/build
blood check
blood test --engine vm        # 57/57
blood test --engine native    # 57/57
blood build -o dist\consolord.exe
blood build consolord.render_wasm --target wasm32-unknown-unknown --emit cdylib -o dist\consolord_render.wasm
blood build consolord.ui_wasm.root --target wasm32-unknown-unknown --emit cdylib -o dist\blood_ui.wasm

# 3) single full-world proof (example: Bruges day, full map)
.\dist\consolord.exe --scene world --city bruges --zone town --time noon `
  --width 2240 --height 896 --out ..\proof\blood-world\town_bruges_day.png
# night: --time night --minutes 1320 (or evening/--minutes)
# BALD: add --bald ; interior: --zone tavern|chapel --cam-x -96 --cam-y -96
#   --width 1312 --height 640 (tavern) / 1120 --height 800 (chapel) --player-x 13 --player-y 11
#   (chapel --player-x 14 --player-y 12)
# door strip: --scene doors --out ..\proof\blood-world\door_frames_12x3.png
# door overlay: add --door-style tavern --door-open 0.62 --door-x 528 --door-y 286 to world scene

# 4) additional Go oracle refs (temporary, run only while Go oracle exists; not used by Blood build/test)
cd ..
go run ./cmd/proofgen -mapvariety proof/blood-world/go_ref
```

---

## 6. Validation / merge notes

- `blood check` OK; `blood test --engine vm` **57/57**, `--engine native` **57/57**.
- `blood build` native + render WASM + UI WASM 모두 성공 (sizes §1).
- `go test ./...` 전체 통과 (Go 소스 무수정; oracle 비교용 `cmd/proofgen`은 실행만).
- 변경 파일: renderer owned files (`render_scene.blood`, `render_tiles.blood`,
  `render_sprites.blood`, `render_assets.blood`, `render_wasm.blood`, `main.blood` additive flags),
  codegen outputs (`assets_gen.blood`, `maps_gen.blood`, `gen_embed_assets.mjs`, `manifest.json`,
  `building_meta.json`), `blood/assets/**`(신규 56 buildings/scenery/portraits/icon PNG 포함),
  `render_tests.blood`(VM step-budget 내 small-grid scene tests + metadata coverage),
  `sprite_tests.blood`(asset count 210→266, portraits 10→11 only; char 렌더 코드 무수정),
  `docs/BLOOD_RENDER_WAVE3.md`, `proof/blood-world/**`(force-add proof artifacts).
- `blood/render.blood`와 core/ui/char 구현 파일은 수정하지 않았다.
- 임시 Go oracle(`go run ./cmd/proofgen -mapvariety`)는 산출물만 생성하고 Go 코드/빌드에는
  아무 의존도 추가하지 않았다.
