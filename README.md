# Consolord (Blood Port)

Consolord is a 16-bit pixel RPG (4 classes, exploration, tavern/chapel/market, turn-based combat, equipment, quests, procedural pixel art & synthesized audio), now implemented in **Blood** (`anomalyco/blood`).

The original Go + Ebitengine codebase was used as a temporary golden oracle during the port and has been removed from `main` after parity was verified. It remains available in git history on the `golang-final` branch.

## Repository layout

| Path | Contents |
|---|---|
| `blood/` | Complete self-contained Blood project — game data (`data_source/`), embedded generated assets (`assets/`, `web/`), Blood sources (`*.blood`), web host (`web/`), tests and proof tooling. See [`blood/README.md`](blood/README.md). |
| `proof/blood-final/` | Final E2E proof artifacts — Chrome walkthrough screenshots (en/knight, ko/BALD), native UI scenes, audio/persistence/performance metrics. |
| `docs/BLOOD_FINAL_REPORT.md` | Final port report — parity metrics, performance, architecture, known gaps. |

## Requirements

- [Blood](https://blood-lang.org) `0.0.30` (`blood` CLI) and LLVM `23.1.7` (clang / lld-link / wasm-ld) for native and WebAssembly builds.
- Node.js (for web host / proof tools) and a Chromium browser for the browser build.

```powershell
$env:Path = "$env:LOCALAPPDATA\Programs\Blood\bin;$env:LOCALAPPDATA\Programs\LLVM-23.1.7\LLVM\bin;" + $env:Path
```

## Build & test

```powershell
cd blood
blood check
blood test --engine vm
blood test --engine native
blood build -o dist\consolord.exe
```

WebAssembly builds and the browser host are documented in [`blood/README.md`](blood/README.md).

## Run

- Native: `blood\dist\consolord.exe` (CLI/demo harness; see `blood/README.md` for flags)
- Browser: build the UI/WebAssembly target as described in `blood/README.md`, then open the demo through `blood/serve.mjs` / `blood/web/index.html`.

## Status

- Core rules, world/NPC/dialogue/combat/shop/quests/save: parity verified against Go golden fixtures (111/111 cases before oracle removal).
- Renderer: all cities/interiors/buildings/props/characters/effects ported; character/gear parity 100% on reference strips (3734/3734 hashes).
- UI/audio/i18n: 9 screens at 1280×720 (ko/en), Korean glyph atlas (KS X 1001), 9 BGM + 12 SFX WebAudio with mixer, localStorage/native save.
- Known gaps and detailed metrics are listed in `docs/BLOOD_FINAL_REPORT.md`.
