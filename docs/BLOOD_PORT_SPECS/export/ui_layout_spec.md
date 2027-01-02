# Blood port — UI layout & reference-capture spec

Generated from the Go implementation in this worktree. Reference captures live in
`docs/BLOOD_PORT_SPECS/export/ui_refs/` (23 PNGs at 1280x720 + `manifest.json`).
Glyph/font inventory: `docs/BLOOD_PORT_SPECS/export/korean_glyphs.json` / `.txt`.
No mockups: every PNG comes from the live `App.Draw` path.

## 1. Canvas, scaling & capture method

| Item | Detail | Source |
|---|---|---|
| Native logical canvas | **1600 x 900** (`ScreenW=1600`, `ScreenH=900`) | `internal/gfx/app.go:22-23`, `App.Layout` `app.go:165-167` |
| Reference PNG canvas | **1280 x 720** (uniform scale **0.8x**) | `cmd/uiref/main.go`, `internal/gfx/uiref.go` |
| Final-screen filter | Nearest-neighbor, integer-snapped translation | `App.DrawFinalScreen` `app.go:171-176`, `newPixelDrawOptions` |
| Capture path | `ebiten.RunGame` → per shot `App.Draw(offscreen 1600x900)` → draw to `1280x720` target with `FilterNearest`, `GeoM.Scale(0.8, 0.8)` → `ReadPixels` → PNG | `internal/gfx/uiref.go`, `cmd/uiref/main.go` |
| Determinism | Seed 42, fixed tick=10, fixed day minutes (12:00 town / 10:00 interiors), fixed class/name/player tile/cursor | `resolveUIRefConfig` / `applyUIRef` `internal/gfx/uiref.go` |
| Capture run | `go run ./cmd/uiref -out docs/BLOOD_PORT_SPECS/export/ui_refs` | `cmd/uiref/main.go` |
| Offscreen result | **Works in this environment.** Ebiten opens a brief 16x16 window/GL context, renders all frames to offscreen images, and exits (the old `cmd/ebtest` probe confirmed offscreen pixel readback; it was removed). If CI has no GL/display, run on a desktop or Xvfb/software-GL runner; there is no pure-CPU fallback because text/vector drawing and the real `App.Draw` path are Ebiten calls. | `internal/gfx/uiref.go:...` |

**Coordinate conventions.** All layout constants in Go are native 1600x900 px. The manifest records both
`key_rects_native_1600x900` and `key_rects_1280x720` as `[x, y, w, h]`; `1280 = round(native * 0.8)`.
Typography sizes below are native px; at 1280x720 multiply by 0.8 (body 16 px → 12.8 px, hints 14 → 11.2,
small 13 → 10.4). Some 13-15 px lines are noticeably small when rendered with nearest-neighbor at 1280x720;
Blood should treat the 1280 values as its target layout and can crisp-render text at the same proportional sizes.

## 2. Palette

Core variables (`internal/gfx/app.go:65-77`) and theme (`internal/gfx/ui_theme.go:12-17`):

| Name | Hex | Usage |
|---|---|---|
| `colBg` | `#161311` | root background, explore viewport base |
| `colPanelBg` | `#1F1B17` | medieval panel fill |
| `colBorder` | `#5A5043` | 1.5px box border |
| `colGold` | `#EBBE5E` | accent text, selected borders, gold gauge/medallion rim, gold text |
| `colCream` | `#F2EAD8` | primary text |
| `colMuted` | `#968E80` | hints, secondary labels |
| `colRed` | `#E0626A` | HP gauge, combat title, boom price, errors |
| `colAmber` | `#DF9C58` | hunger gauge, skill text, market desc, weapon/secondary |
| `colCyan` | `#5EBECA` | stamina gauge, armor, secondary emphasis |
| `colGreen` | `#96CA72` | positive prompts, cheap price, equip diff, next prompt |
| `colBarBg` | `#2E2822` | gauge track, inactive tab |
| `colSelectBg` | `#362D22` | selected card/row |
| `colPromptBg` | `#12100E` | name field, command bar, dark option cards |
| `colFrameOuter` | `#3E3226` | panel 2px outer border |
| `colFrameInner` | `#7A6446` | panel 1px inner border (non-gold) |
| `colFrameHi` | `#C8A464` | 3x3 corner rivet (non-gold) |
| `colRivet` | `#EBBE5E` | 3x3 corner rivet (gold accent) |
| `colPanelDeep` | `#1A1613` | deep panel tone |
| `colHeaderBand` | `#28211B` | header band tone |
| highlight stripe | `#FFE6B8` @ 16% | 1px top highlight in `drawMedievalPanel` / `drawBox` |
| medallion fill | `#242C24` | hero portrait medallion |
| creation preview fill | `#1D241D` | right preview frame |
| inventory pane fill | `#181512` | left/right inventory panes |
| inventory preview fill | `#243024` | fitting-room stage |
| inventory slot fill | `#221E1A` | unselected equip slot |
| inventory tooltip fill | `#13110F` | tooltip/detail box |
| dialogue box fill | `#181411` @ 96% (`F4`) | dialogue overlay |
| combat arena fill | `#1A1614` | arena frame behind `drawArena` |
| EXP gauge fill | `#A87AE6` | 4th HUD gauge |
| region banner | `#181411` @ 88%, border `#EBBE5E`, text `#F5E2AE` | transit banner (`ui_theme.go:105-125`) |

Panel/box chrome:
- `drawMedievalPanel` (`ui_theme.go:22-50`): fill, 2px `colFrameOuter` outer stroke, 1px `colFrameInner` (or `colGold` when gold accent) inset 2px, 1px warm top highlight inset 4px, 3x3 corner rivets inset 3px on each corner.
- `drawBox` (`app.go:2867-2873`): fill, 1.5px border, 1px highlight strip at `x+2, y+1` inset 2px, alpha 0x1E.
- `drawGauge` (`app.go:2793-2807`): label 15px at `(x, y-1)`, bar starts at `x + max(44, labelW+10)`, 16-20px tall `colBarBg` track, 1px `colBorder` stroke, value text `cur/max` 14px 8px right of the bar.
- Clipping/wrapping: `drawTextClipped` truncates with `…` by measured width (`app.go:2824-2839`); `drawTextWrapped` wraps rune-by-rune with fixed `lineH` (`app.go:2842-2865`). No ellipsis on wrapped overflow; per-screen heights bound the content.

## 3. Typography & alignment

- Font: **GNU Unifont 15.1.01**, `internal/gfx/assets/font.otf`, 5,105,304 bytes, OpenType/CFF (`OTTO`), 57,088 glyphs, upem 64, dual license **SIL OFL 1.1 / GPLv2+ with font-embedding exception** (`assets.go:15`, `assets.go:44-55`; full names in `korean_glyphs.json.font.names`).
- Face: `&text.GoTextFace{Source: a.assets.FontSource, Size: size}` per draw call; no bold/italic variants, no fallback face. `size` is a float in native px. `measureWidth` uses the same face (`app.go:2809-2813`).
- Alignment: `text.DrawOptions{}` with `GeoM.Translate(x, y)` → zero `PrimaryAlign`/`SecondaryAlign` (`AlignStart`); `(x,y)` is the text origin/top-left of the line box. Right alignment is measured manually via `measureWidth` (e.g. gold text `app.go:1157`, top-right badges `app.go:1143-1147`, dialogue page counter/next prompt `app.go:2018-2031`). Centered values use `(width - measuredWidth) / 2` (creation class title `app.go:1035`, stats rows `app.go:1097-1102`).
- Sizes used (native px):

| Context | Size | Line height / weights | Source |
|---|---|---|---|
| Creation title `CONSOLORD` | 36 | gold | `app.go:965` |
| Creation subtitle / prompt / name label / class label | 18 / 17 / 18 / 17 | muted / cream / gold / gold | `app.go:966-978` |
| Class card title / desc / skill | 17 / 14 / 14 | title cream or gold, desc muted, skill amber | `app.go:1011-1016` |
| Creation right panel class name | 26 | gold, centered | `app.go:1035-1036` |
| Tab prompt / custom rows / stats / skill title / skill desc | 17 / 13 / 17 / 17 / 15 | stats cream, skill desc muted, lineH 22 | `app.go:1084-1104` |
| Creation footer / error | 15 / 15 | muted / red; footer always English | `app.go:1027-1031` |
| Stylist title / hint / rows / compare labels / right key hints | 31 / 17 / 17 / 16 / 17 | gold / muted / gold+cream / cream / cream | `styling.go:159-199` |
| HUD header / top-right badges | 17 / 14 | gold clipped / muted | `app.go:1146-1147` |
| HUD gauge labels / values / gold | 15 / 14 / 16 | per-gauge colors / cream / gold | `app.go:1150-1157`, `2793-2807` |
| Bottom bar hint / command prompt | 14 / 16 | cream / green prefix + cream buffer | `app.go:1190-1215` |
| Explore prompt line | 16 | color from interaction (muted/gold/green) | `app.go:1802-1803`, `1812-1874` |
| Dialogue title / page / body / next prompt | 18 / 14 / 16 / 14 | gold / muted / cream lineH 24 / green | `app.go:2014-2031` |
| Inventory header / dir label / stats / slot label+name+bonus / tabs / rows / tooltip | 17 / 14 / 15 / 13+15+13 / 14 / 15+13 / 16+14+14 | gold / cream / cyan / muted+cream+green / gold+muted / cream+amber / gold+cream+green | `inventory_ui.go:241-440` |
| Tavern title / greeting / menu / desc / rest / rumor / leave | 22 / 16 / 17 / 14 / 16 / 16 / 16 | gold / cream wrapped lineH22 / gold / muted lineH19 / cyan / amber / muted | `app.go:2247-2301` |
| Chapel title / greeting / portrait text / options / desc / leave | 22 / 16 / 16+12+13 / 17 / 14 / 16 | gold / cream / gold+muted / green+cyan / muted lineH19 / muted | `app.go:2334-2375` |
| Market title / subtitle / columns / rows / desc / key hint | 22 / 13 / 15 / 16 (tag 15) / 15 / 13 | gold / muted / muted / row color / amber / muted | `app.go:2387-2444` |
| Board title / subtitle / quest card / desc / reward / patron | 22 / 13 / 18 / 15 / 15 / 13 | gold / muted / status color / cream lineH20 / gold / cream | `app.go:2455-2493` |
| Combat title / enemy gauge / ATK-DEF / options / skill desc / skip | 24 / 15+14 / 16 / 17 / 16 / 15 | red / red+cream / muted / cream / amber lineH24 / muted | `app.go:2505-2593` |
| Side panel section headers / stats / attrs / gear / items / log | 16 / 15 / 14 / 14 / 14 / 13 | gold / cream / muted / amber+cyan / cream / muted lineH18 | `app.go:2740-2790` |
| Region banner when traveling | 17 | `#F5E2AE` centered | `ui_theme.go:105-125` |

## 4. Global HUD chrome (all in-game screens except creation)

`computeHUDLayout(1600, 900, hideSide)` — `app.go:921-955`. `hideSide` is only honored on Explore (`app.go:1112`); toggled with `[Tab]` (`app.go:651-654`).

| Rect | Native 1600x900 (x,y,w,h) | 1280x720 (x,y,w,h) | Notes |
|---|---|---|---|
| TopBar | 10, 6, 1580, 68 | 8, 5, 1264, 54 | `drawMedievalPanel` gold accent; medallion + header + gauges |
| Medallion | 18, 12, 56, 56 | 14, 10, 45, 45 | hero paper-doll head crop (`ui_theme.go:86-103`) |
| HeaderArea | 86, 13, 1490, 21 | 69, 10, 1192, 17 | header string clipped to leave room for top-right badges |
| GaugeSlot1 HP | 86, 42, 288, 20 | 69, 34, 230, 16 | draw width 132, label 15px, bar at 44+ px |
| GaugeSlot2 Hunger | 386, 42, 298, 20 | 309, 34, 238, 16 | draw width 132 |
| GaugeSlot3 Stamina | 696, 42, 308, 20 | 557, 34, 246, 16 | draw width 132 |
| GaugeSlot4 EXP | 1016, 42, 308, 20 | 813, 34, 246, 16 | draw width 136, color `#A87AE6` |
| GoldArea | 1340, 42, 236, 20 | 1072, 34, 189, 16 | right-aligned `● {gold}: {n}G` |
| MainArea | 10, 80, 1188, 776 | 8, 64, 950, 621 | `drawMedievalPanel` non-gold; screen content inside |
| SidePanel | 1208, 80, 382, 776 | 966, 64, 306, 621 | `drawSidePanel` `app.go:2733-2791`; hidden only when explore+`hideSide` |
| BottomBar | 10, 862, 1580, 32 | 8, 690, 1264, 26 | `colPromptBg` panel; hint text at `(24, barY+8)` 14px |
| ExploreViewport | 20, 90, 1168, 730 | 16, 72, 934, 584 | inside MainArea: `x+10,y+10,w-20,h-46`; sub-image camera clip |
| PromptLine | 26, 828, 1156, 16 | 21, 662, 925, 13 | `"> "+msg` at `(x+16, y+h-28)` 16px; drawn at end of `drawExplore` |

Header format (`app.go:1128-1147`): `"{player} · {class} Lv.{n} | DAY {d} · {HH:MM} ({time}) | {city} :: {zone}"`; right badges
`"[I] Gear · [F11] Full · [F8] ♪ ON/OFF · [Esc] Title"` (KO alternatives via `i18n.Pick`).
Bottom hint key: `"hint." + screen` except Explore and Inventory which use explicit `Pick` strings
(`app.go:1199-1215`); command prompt opens on `:` or `/` and replaces the hint (`app.go:459-466`, `1189-1198`).

Side panel content (`app.go:2733-2791`): `[능력치/STATS]` → `ATK/DEF`, `STR/AGI/INT/CHA`, `WPN: <item.Name>`,
`ARM: <item.Name>`; `[가방/INVENTORY (used/max)]` → sorted owned item IDs (up to 7, then `... +N`); `[모험 일지/CHRONICLE]`
→ last 6 log lines wrapped at 13px/lineH 18, stops at `y+h-24`.

## 5. Screen flow & key hints

State machine: `App.creating` selects the creation/title screen; otherwise `engine.Screen` (`game.ScreenMode`,
`internal/game/state.go:14-25`) picks the panel inside `drawGame` (`app.go:1159-1178`). Screen transitions in
`updateCreation` (`app.go:320-414`) and `updateGame` (`app.go:416-819`).

| Screen | Enter / exit | Keys | Source |
|---|---|---|---|
| Creation / title (`creating=true`) | start: Enter → `creating=false`; F1 resumes existing engine if returning from game; F2 loads save; Esc from Explore returns to creation | Up/Down or 1-4 selects class (1-4 only covers indices 0..3; 5th class `mage` is reachable only by arrows); F3-F6 cycle skin/face/head/hair color; Tab opens stylist; text input ≤16 chars; Backspace | `app.go:320-414`; `drawCreation` `app.go:957-1105` |
| Explore (`ScreenExplore`) | I → Inventory; E/Enter interact (NPC dialogue or facility); T/A/M/B walk triggers or doors; Tab toggles side panel; Esc → title; `:`/`/` command bar; `?` help | WASD/arrows move, F run (where allowed), C/J/K/L/P actions for base model, F11 fullscreen | `app.go:491-655`, `1802-1803`; prompt rules `1812-1874` |
| Dialogue (`ScreenDialogue`) | E/Space/Enter advance; last line → Explore; Esc close | same | `app.go:656-670` |
| Inventory (`ScreenInventory`) | I/Esc close; Tab toggles bag ↔ 6 equip slots; Q/E rotate preview; 1-4 or Left/Right category; Up/Down row; Enter equip/use (or unequip in slot mode); U unequip slot | `inventory_ui.go:19-118`, `app.go:1198-1204` |
| Tavern (`ScreenTavern`) | 6/Esc → Explore | 1-4 order food/drink, R rest (20G), 5 rumor | `app.go:672-691`, `2247-2301` |
| Chapel (`ScreenChapel`) | 3/Esc → Explore | 1 pray (free), 2 donate heal (15G) | `app.go:693-708`, `2334-2375` |
| Market (`ScreenMarket`) | Esc → Explore | Up/Down or W/S select; B buy; X sell; E equip | `app.go:710-738`, `2387-2444` |
| Board (`ScreenBoard`) | Esc → Explore | 1-3 accept/complete quest | `app.go:740-756`, `2455-2493` |
| Combat (`ScreenCombat`) | actions: 1 attack, 2 skill, 3 defend, 4 potion/food, 5 flee; Space skips FX; victory/defeat returns to Explore | `app.go:758-817`, `2505-2593` |

Hints (`internal/i18n/locales/ko.yaml:52-59`, `en.yaml:52-59`): `hint.explore`, `hint.tavern`, `hint.chapel`,
`hint.dialogue`, `hint.market`, `hint.board`, `hint.combat`, plus Inventory's hardcoded Pick (`app.go:1201-1204`).
Note market i18n says `[S] Sell` while the actual key is `X` (`app.go:727-730`, `2443`); the bottom hint string in
`drawMarket` is hardcoded English.

## 6. Per-screen layout & content mapping

All rects are `[x, y, w, h]`; 1280 values from manifest. i18n keys resolve via `internal/i18n/locales/{ko,en}.yaml`
(`i18n.Bundle.T`, `i18n/i18n.go`); YAML/Go data is pulled from `internal/data/*.yaml` catalog.

### 6.1 Creation / title screen (`creating_ko/en`, `creation_base_ko/en`, `creation_stylist_ko/en`)

There is **no separate title screen**; `App.creating` renders the creation screen with the `CONSOLORD` title heading.
Captures (1280x720): `creation_{ko,en}.png` (knight selected, `class_cursor=1`, name `알드릭` / `Aldric`),
`creation_{base_ko,base_en}.png` (base selected, `class_cursor=0`), `creation_stylist_{ko,en}.png` (stylist overlay open).

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| LeftPanel | 28,24,993,852 | 22,19,794,682 | gold-accent `drawMedievalPanel` fill `colPanelBg` (`app.go:962`) |
| RightPanel | 1039,24,533,852 | 831,19,426,682 | plain panel (`app.go:963`) |
| Title / subtitle / prompt | text at (60,46)/(60,94)/(60,130) | (48,37)/(48,75)/(48,104) | `"CONSOLORD"` literal `app.go:965`; `app.subtitle`, `app.create_prompt` `ko.yaml:2-3` |
| Name field | 148,162,310,34 | 118,130,248,27 | `app.name_label` + `:` (`ko.yaml:4`); fill `colPromptBg`, border `colGold`; `a.nameBuf` + cursor (`_` when `(tick/25)%2==0`, `app.go:969-976`) |
| Class label | text (60,218) 17px gold | | `app.class_label` (`ko.yaml:6`; says 1-4 even though 5 classes exist) |
| ClassCard1..5 | x=56,y=264+i*122,w=937,h=110 (cards at y 264/386/508/630/752) | 45,y=211/309/406/504/602,w=750,h=88 | order: `base`, `knight`, `merchant`, `archer`, `mage` (`internal/data/classes.yaml:1,45,90,135,180`); selected `colSelectBg` + gold border; portrait 70.4px at `(rightX-156, y+16)`; title `[i] {Name} HP:{BaseHP} STM:{BaseStamina} BAG:{BaseCarry} GOLD:{StartingGold}G` (`app.go:980-1013`) |
| Card 5 overlap (gap) | card5 y=752..862; error at y=776, footer at y=820 | | **Known Go layout bug**: 5th card overlaps `createErr` and footer; Blood should allocate 5 cards without overlap (see §8) |
| Footer | text (60,820) 15px muted | | always English `"[Enter] Start | [F2] Load Save | [Ctrl+L] KO/EN | [F8] ♪ ON/OFF"`, optional `[F1] Continue` via Pick (`app.go:1027-1031`) |
| ClassTitle | 1063,40,485,32 | 850,32,388,26 | selected `cls.Name` 26px gold centered (`classes.yaml` `name.ko/en`) |
| PreviewFrame / Viewport | 1071,78,469,408 / 1075,82,461,400 | 857,62,375,326 / 860,66,369,320 | fill `#1D241D`, border `colBorder`; 128x160 paper-doll scales to 2.5x (`creationPreviewRect` `app.go:879-907`); `creationPose`; stylist preview pose `styling.go:135-154` |
| Base-model branch | text at rightX+40,490/523/552/602/636/702/738 | | only when `sel.ID=="base"` and stylist closed: Pick captions `민머리 기본형 · 빈손 모션`/`WASD 이동 F 달리기 C 앉기`/`J 베기 K 쏘기 L 당기기 P 눕기`; `STR/AGI/VIT` 17px cream; `INT/CHA`; skill `★ name` + wrapped desc (`app.go:1074-1082`) |
| TabPrompt / CustomRow1-2 | 1079,500,453,22 / 1079,530,453,18 / 1079,554,453,18 | 863,400,362,18 / 863,424,362,14 / 863,443,362,14 | `Pick("[Tab] 체형 · 얼굴 · 수염 · 장비", "[Tab] Body, face, beard & gear")` 17px gold; F3 skin/F4 face/F5 head/F6 hair labels 13px cyan/amber (`app.go:1084-1095`), option labels `appearanceChoices` `styling.go:15-28` |
| StatsRow1-2 | 1079,594,453,22 / 1079,626,453,22 | 863,475,362,18 / 863,501,362,18 | centered `STR %d   AGI %d   VIT %d` / `INT %d   CHA %d` 17px cream (`classes.yaml` `stats`) |
| SkillTitle / SkillDesc | 1079,672,453,22 / 1079,704,453,152 | 863,538,362,18 / 863,563,362,122 | `★ {Skill.Name}` gold 17px; wrapped `Skill.Desc` 15px muted lineH 22 (`classes.yaml` skill blocks) |
| Stylist overlay | left panel 28,24,993,852 covers left; rows at x=65+(i/6)*460, y=180+(i%6)*77, 436x62 | | `styling.go:155-200`: title `캐릭터 외형`/`Character appearance` 31px gold at (67,58), hint 17px, 12 rows (`appearanceChoices`), selected row `colSelectBg`+gold, build comparison label at (68,668), 4 builds at x=202+i*206 y=674 (0.75 scale), key hints on right at x=rightX+44, y=536+i*53 17px |

### 6.2 Explore town HUD (`explore_town_ko/en`)

Fixture: `city=alderbury, zone=town, day_minutes=720 (12:00, time.noon), class=knight, player=Aldric, tile=16,9`
(one tile south of the tavern door `T` at (16,8), `world.yaml:26`) → prompt `prompt.near_tavern`.
Upper HUD above; MainArea holds the camera viewport.

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| ExploreViewport | 20,90,1168,730 | 16,72,934,584 | HD terrain/tilemap 32px per tile, camera centered on player, 4.0 screen px per HD px (`drawExplore` `app.go:1248-1600`, camera `app.go:1312-1348`) |
| PromptLine | 26,828,1156,16 | 21,662,925,13 | `"> " + msg` 16px; color `colGreen` for facility doors (`explorePromptMessage` `app.go:1812-1874`); priority: seated > nearby exit > facility/counter > NPC talk > walk hint; city desc from `world.yaml:5` when idle |
| Gold / HUD | see §4 | | `stat.*`, `time.*`, `loc.*` `ko.yaml:18-34`; city `world.yaml` |
| SidePanel | 1208,80,382,776 | 966,64,306,621 | stats/inventory/logs (§4); inventory items from `items.yaml`, class gear from `classes.yaml` |

Town map fixture (`world.yaml:17-45`): player spawn `@` at (22,12) with roster NPC `N` at (27,12); tavern `T@16,8`,
market `M@24,8`/`30,8`, board `B@33,8`, chapel `A@38,8`, gate `>@59,12`; roster schedule at noon places
`farmer_alderbury` (20,14) and `merchant_alderbury` (24,11) (`npc_roster.yaml:49-119`). Prompt keys:
`prompt.near_tavern`, `prompt.near_chapel`, `prompt.near_market`, `prompt.near_board`, `prompt.near_npc`,
`prompt.talk_npc`, `prompt.near_gate`, `prompt.near_exit`, `prompt.near_counter`, `prompt.near_bed`, `prompt.near_seat`,
`prompt.seated`, `prompt.tavern_walk`, `prompt.chapel_walk`, `prompt.wilds_walk` (`ko.yaml:61-77`).

### 6.3 Dialogue overlay (`dialogue_ko/en`)

Fixture: town noon, player (16,9), `DialogueNPC=miller_thomas` (legacy NPC, `internal/data/npcs.yaml:1-23`),
`DialogueIdx=0`, tick 10 (next prompt visible). Explore viewport renders underneath; dialogue box overlays bottom.

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| DialogueBox | 30,672,1148,168 | 24,538,918,134 | `drawBox` fill `#181411F4`, border `colGold`, inner 1px `colBorder` inset 3px (`app.go:2002-2004`) |
| DialoguePortrait | 48,692,128,128 | 38,554,102,102 | `npcPortrait(npc,128)`; legacy NPC uses static `assets/sprites/portraits/npc_miller.png` (`npc_render.go:461-472`, assets `assets.go:124-132`); framed with 2px gold box via `drawPortraitBox` `app.go:2215-2228`; text shifts to `bx+164` only if portrait exists |
| DialogueText | 194,724,960,114 | 155,579,768,91 | wrapped 16px cream lineH 24 (`app.go:2021-2022`); title `"{Name} · {Role}"` 18px gold at `(textX, by+18)`; page counter `(idx+1/len)` 14px muted right-aligned at `bx+bw-22`; next label 14px green right-aligned at `by+boxH-28`: `"[E / Space] 다음 ▶"` / `"[E / Space] 대화 마치기 ■"` (last page) (`app.go:2012-2031`) |

Dialogue source: `CurrentDialogues()` resolves roster/time-of-day `dialogue_sets` else legacy `dialogues`
(`internal/game/npc_runtime.go:432-445`, `StartDialogueWithNPC` `npc_runtime.go:405-417`). `miller_thomas` has 3
bilingual lines (`npcs.yaml:17-23`). Roster dialogues e.g. `npc_roster.yaml:25-37`.

### 6.4 Combat (`combat_ko/en`)

Fixture: `city=alderbury, zone=wilds, day_minutes=720, screen=combat, monster=wolf`; player is wilds spawn tile (10,10),
combat start places enemy at x+1; tick 10; `StartCombat` `internal/game/combat.go:9-25`.

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| Title | 34,100,1140,30 | 27,80,912,24 | `combat.title` 24px red (`ko.yaml:112`): `전투! 회색 늑대 (Lv.2)` / `COMBAT! Timber Wolf (Lv.2)`; monster `monsters.yaml:16-27` |
| Arena box | 34,140,1140,294 | 27,112,912,235 | fill `#1A1614`, `drawBox` border `colBorder` (`app.go:2506`) |
| Arena art | 35,141,1138,292 | 28,113,910,232 | `drawArena` `landscape.go:278-303`: zoomed scenery `assets/tiles/art_forest.png` for Alderbury wilds, 570x146 base art scaled to w x h; night tint if `TimeNight`; hero 240px tall at `x+w/3-98`, `y+84`; enemy scaled 2x at `x+2w/3-96`, `y+102` (wolf flipped) (`app.go:2529-2570`) |
| Enemy gauge | 604,452,280,20 | 483,362,224,16 | `drawGauge` at `(x+w/2, y+372)` label `mon.Name` 15px red (`app.go:2579`) |
| Enemy ATK/DEF | 50,453,400,20 | 40,362,320,16 | `"ATK:%d  DEF:%d"` 16px muted (`app.go:2580`) |
| Options | 50,494,538,140 | 40,395,430,112 | 5 lines at `(x+40, y+414+i*28)` 17px cream, clipped to `w/2-56`; keys: `combat.opt_attack`, `combat.opt_skill` (class skill name+stamina), `combat.opt_defend`, `combat.opt_item`, `combat.opt_flee` (`ko.yaml:114-118`) |
| Skill desc | 604,520,534,72 | 483,416,427,58 | wrapped `class.Skill.Desc` 16px amber lineH24 (`app.go:2589`; classes.yaml knight `방패 강타`) |
| Skip hint | 604,608,300,20 | 483,486,240,16 | `Pick("[Space] 연출 건너뛰기", "[Space] Skip animation")` 15px muted (`app.go:2590`) |
| Bottom hint | BottomBar | | `hint.combat` `ko.yaml:59` |

Combat FX overlays (`app.go:2596-2731`) draw sword/dagger/arrow/fireball/shield/heal vectors and floating damage text
24px gold/red/cyan/green; capture is idle (no `fx.Timer`), so no overlays except the static arena.

### 6.5 Inventory / equipment fitting room (`inventory_ko/en`, `inventory_equip_ko`)

Fixture: town noon, `screen=inventory`, `invCatIdx=0` (All), `invCursor=0`, tick 10; extra `inventory_equip_ko` has
`invFocusEquip=true`, `invSlotCursor=0` (Head slot). Layout: `computeInventoryLayout(x=10,y=80,w=1188,h=776)` `inventory_ui.go:147-210`; draw `inventory_ui.go:233-441`.

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| Header | 30,94,1148,24 | 24,75,918,19 | 17px gold Pick: `장비 및 인벤토리 [Tab: 슬롯/가방 전환 · Q/E: 방향 회전 · Enter: 장착/사용 · U: 해제 · I/Esc: 닫기]` / English (`inventory_ui.go:239-241`) |
| LeftPane | 28,126,430,712 | 22,101,344,570 | fill `#181512`, border `colBorder` or `colGold` when equip focused (`inventory_ui.go:244-249`) |
| PreviewBox | 42,138,402,290 | 34,110,322,232 | fill `#243024`, border `colBorder` (`inventory_ui.go:252-253`) |
| PreviewDirLabel | 56,146,374,20 | 45,117,299,16 | `[Q] ◀ {dirLabel} ▶ [E]` 14px cream; dir labels `정면 (↓)/우측 (→)/뒷모습 (↑)/좌측 (←)` / `Front/Right/Back/Left` (`inventory_ui.go:255-259`) |
| PreviewSafeArea | 50,170,386,250 | 40,136,308,200 | player paper-doll detail render, target 240px tall (`inventoryPreviewRect` `inventory_ui.go:214-231`), direction from `invPreviewDir`; left-direction mirrored |
| StatsBar | 46,438,394,20 | 37,350,315,16 | `ATK {n} | DEF {n} | 적재/Carry {used}/{max}` 15px cyan (`inventory_ui.go:287-290`) |
| EquipSlot1..6 | x=42,y=466+i*58,w=402,h=52 | x=34,y=373+i*46,w=322,h=42 | slots order `game.AllEquipSlots`: head, armor, weapon, back, boots, accessory (`internal/game/wearable.go`/inventory; labels Pick `투구/모자, 갑옷/의상, 무기, 등/망토, 신발, 장신구` vs `Head/Body/Weapon/Back/Boots/Accessory` `inventory_ui.go:293-300`); label 13px muted at +10,+6; equipped item name 15px cream at +10,+24 + stats bonus 13px green right-aligned; empty `(비어 있음)/(Empty)` 14px muted; selected slot `colSelectBg`+gold; fill `#221E1A` |
| RightPane | 474,126,706,712 | 379,101,565,570 | fill `#181512`, border gold when bag focused (`inventory_ui.go:335-340`) |
| CategoryTab1..4 | x=488+i*170, y=138, w=166, h=30 | x=390+i*136, y=110, w=133, h=24 | `invCategories = {all, equip, consume, trade}`; labels `[1] 전체 / [2] 장비 / [3] 소비 / [4] 교역/전리품` vs `[1] All / [2] Gear / [3] Food/Pot / [4] Trade/Loot`; active `colSelectBg`+gold text (`inventory_ui.go:16,342-356`) |
| ItemList | 486,180,682,518 | 389,144,546,414 | filter `e.FilteredInventory(cat)`; row height 42, max 13 visible; selected row box `colSelectBg`+gold 1px; row text `[tag] Name ×qty` 15px cream at +10,+10; tag from `itemTypeTag` (`inventory_ui.go:485-533`: 투구/HEAD, 갑옷/BODY, 무기/WEAP, 등/BACK, 신발/BOOT, 장신/ACC, 음식/FOOD, 물약/POT, 교역/GOOD); stats right-aligned 13px amber (`formatItemStats` `inventory_ui.go:443-461`) |
| TooltipBox | 488,708,678,118 | 390,566,542,94 | fill `#13110F`, border `colBorder`; item name 16px gold at +10,+10; desc wrapped 14px cream lineH20 at +10,+34; equippable: stat diff Pick string 14px green/red at bottom-28 (`장착 시 변화: ATK %+d | DEF %+d | 적재 %+d [Enter: 장착]`, weapon adds class fit `%d%%` + optional `[마법 가능]/[MAGIC]`, armor adds class/defense/fit); food/potion: cyan consume hint; trade: muted sell hint; equip-focus mode shows equipped item desc + `[Enter / U] 이 슬롯의 장비 장착 해제` amber or empty-slot muted hint (`inventory_ui.go:390-440`) |

Data: items `internal/data/items.yaml` (`name.ko/en`, `desc`, `type`, `atk/def/carry/hp/hunger`, `weight`), starting
inventory/gear from `game.NewEngine` `state.go:228-252` + `classes.yaml` (`start_weapon/start_armor/start_head`).
Inventory footer hint is hardcoded Pick (`app.go:1201-1204`).

### 6.6 Tavern facility screen (`tavern_ko/en`)

Fixture: `city=alderbury, zone=tavern, screen=tavern, day_minutes=600 (10:00, time.noon), player spawn (11,11)` in
tavern interior map (`tilemap.go:10-25`). `drawTavern` `app.go:2230-2301`. Service NPC resolved via roster service
`tavern_keeper_alderbury` (`npc_roster.yaml:9-47`, `data.Catalog.NPCForService`); fallback `i18n` + `npc_innkeeper`.

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| Title | 34,100,1140,28 | 27,80,912,22 | `tavern.title` 22px gold with city `TavernName` (`ko.yaml:79-80`, `world.yaml:3`: `백조 여관` / `The White Swan`) |
| Greeting | 34,132,1140,48 | 27,106,912,38 | 16px cream wrapped lineH22: `"{roster name}: \"{roster first dialogue}\""`, fallback `tavern.greeting` (`ko.yaml:80`); roster `여관 주인 보린` + line `npc_roster.yaml:15,26` |
| Interior image | 34,180,308,210 | 27,144,246,168 | `drawPortraitBox` of `assets/sprites/portraits/tavern_interior.png` (308x210 box, 2px gold frame) else procedural fallback (`app.go:2250-2262`) |
| Keeper portrait | 34,408,128,128 | 27,326,102,102 | `servicePortrait(city, "tavern", "npc_innkeeper", 128)`; roster `portrait: auto` generated in `npc_render.go:461-472,483-494` |
| Keeper info | 166,414,168,110 | 133,331,134,88 | name 16px gold at +166,+334; role 12px muted at +166,+354; line wrapped 14px cream lineH19 at +166,+374 (`app.go:2266-2282`); roster role `알더베리 백조 여관 주인` / `Alderbury Innkeeper · The White Swan` |
| Menu column | 366,176,808,656 | 293,141,646,525 | starts at `mx=x+356`, `my=y+96`; for each `e.TavernMenu()` (all `type: food` items in `items.yaml`, in catalog order: rye_bread 5G, mutton_stew 15G, honey_ale 8G, lord_roast 35G): `[i] {Name} ({BasePrice}G)` 17px gold at `(mx,my)`; desc wrapped 14px muted lineH19 at `(mx+14,my+22)`; +12 gap; then `[R] tavern.rest (20G)` 16px cyan wrapped; `[5] tavern.rumor` 16px amber; `[6/Esc] tavern.leave` 16px muted (`app.go:2287-2301`, keys `ko.yaml:81-84`) |
| Bottom hint | BottomBar | | `hint.tavern` `ko.yaml:54` |

### 6.7 Market screen (`market_ko/en`)

Fixture: town noon, `screen=market`, `marketCursor=0`; `drawMarket` `app.go:2377-2444`. Items `e.MarketItems()`
(`internal/game/economy.go:94-117`): all trade items + city `gear_stock` (`world.yaml:8`) + owned loot, in catalog order;
prices from `DailyPrices` seeded RNG 42 (`RefreshMarket` `economy.go:13-47`); BuyPrice/SellPrice `economy.go:50-77`;
MarketTag `economy.go:80-92`.

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| Title | 34,100,1140,28 | 27,80,912,22 | `market.title` 22px gold with city name (`ko.yaml:95`: `시장 — 알더베리 (일일 시세)`); clipped to `w-124` when portrait present |
| Portrait | 1106,92,64,64 | 885,74,51,51 | `servicePortrait(city,"market","npc_merchant",64)` `app.go:2380-2383`; roster `merchant_alderbury` |
| Subtitle | 34,124,1040,18 | 27,99,832,14 | roster name · role: greeting 13px muted (`app.go:2386-2399`; `npc_roster.yaml:91-105`) |
| Column header | 46,148,1128,18 | 37,118,902,14 | 15px muted at fixed x offsets from MainArea x: item `x+36`, buy `x+420`, sell `x+540`, own `x+660`, trend `x+750`; headings `market.col_item/buy/sell/own/tag` (`ko.yaml:96-100`) |
| Rows | 30,174,1148,416 | 24,139,918,333 | row y = `y+98 + (i-start)*32`, max 13 rows (`maxRows=13`), scroll window `start = cursor-12` if cursor≥13; selected row `drawBox(x+20, ry-4, w-40, 28)` `colSelectBg`+gold; item name 16px clipped 368px at `x+36`; buy/sell/own 16px at fixed columns; trend tag 15px clipped 120px at `x+750`; row color cream default, red for `market.tag_boom`, green for `market.tag_cheap`, gold for `market.tag_high` (`app.go:2410-2438`; tags `ko.yaml:101-104`) |
| Description | 34,812,1140,20 | 27,650,912,16 | selected item desc 15px amber clipped at `x+24, y+h-44` (`app.go:2440`) |
| Key hint | 34,836,1140,18 | 27,669,912,14 | hardcoded English `"[↑/↓] Select | [B] Buy | [X] Sell | [E] Equip | [Esc] Leave"` 13px muted (`app.go:2443`); bottom bar `hint.market` (`ko.yaml:57`, stale `[S] 판매` vs actual `X`) |

### 6.8 Chapel facility screen (`chapel_ko/en`)

Fixture: `zone=chapel, screen=chapel, day_minutes=600`, player spawn (14,17) (`tilemap.go:42-62`). `drawChapel`
`app.go:2318-2375`. Service NPC `NPCForService(city,"chapel")` roster or facility preset (`internal/data/npc_facility.go`), fallback `npc_bishop` portrait / `npc_priest`.

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| Title | 34,100,1140,28 | 27,80,912,22 | `chapel.title` 22px gold with city Name (`ko.yaml:85`: `성당 — 알더베리`) |
| Greeting | 34,134,1116,22 | 27,107,893,18 | 16px cream: roster `{name}: \"{greeting}\"` or `chapel.greeting` (`ko.yaml:86`) |
| Portrait | 34,192,160,160 | 27,154,128,128 | `servicePortrait(city,"chapel", chapelPortraitID(assets), 160)` `app.go:2335-2339`, `chapelPortraitID` `app.go:2305-2316`; 2px gold box |
| Bishop info | 34,364,180,72 | 27,291,144,58 | name 16px gold at +24,+284; role 12px muted at +24,+302; motto/line wrapped 13px muted lineH18 at +24,+320 (to 180px wide); keys `chapel.bishop_name`, `chapel.bishop_motto` (`ko.yaml:87-88`) / roster name/role |
| Option 1 box | 226,188,944,74 | 181,150,755,59 | `drawBox(mx-12,my-10,maxMenuW+8,74)` `colPromptBg`+`colBorder`; `[1] chapel.pray` 17px green at `mx=x+228,my=y+118`; `chapel.pray_desc` wrapped 14px muted lineH19 at `mx+12,my+26` (`ko.yaml:89-90`) |
| Option 2 box | 226,280,944,74 | 181,224,755,59 | `[2] chapel.heal` 17px cyan (`chapel.heal` includes 15G + full stat restore); `chapel.heal_desc` formatted with `game.ChapelHealCost=15` (`ko.yaml:91-92`, `game/state.go:27`) |
| Leave hint | 238,386,936,20 | 190,309,749,16 | `[3/Esc] chapel.leave` 16px muted (`app.go:2375`, `ko.yaml:93`) |
| Bottom hint | BottomBar | | `hint.chapel` `ko.yaml:55` |

### 6.9 Quest board (`board_ko/en`)

Fixture: town noon, `screen=board`; Alderbury has 2 quests (`internal/data/quests.yaml:1-16`), fixture marks quest 1
active (kills/inventory partial) and quest 2 ready (`applyUIRef` in `internal/gfx/uiref.go`). `drawBoard`
`app.go:2446-2493`.

| Element | Native rect | 1280 rect | Content / mapping |
|---|---|---|---|
| Title | 34,100,1140,28 | 27,80,912,22 | `board.title` 22px gold with city name (`ko.yaml:106`: `의뢰 게시판 — 알더베리`) |
| Portrait | 1110,90,56,56 | 888,72,45,45 | `servicePortrait(city,"quests","npc_guildmaster",56)` `app.go:2452-2455` |
| Subtitle | 34,124,1044,18 | 27,99,835,14 | roster service name · role 13px muted if any (`app.go:2458-2464`) |
| QuestCard1..3 | x=34, y=152+i*124, w=1140, h=108 (cards at y 152/276/400) | x=27, y=122/221/320, w=912, h=86 | `drawBox(x+24, qy, w-48, 108, colPromptBg, colBorder)`; for each `e.CityQuests()` (filter `q.CityID==e.CityID`, `game/tavern.go:104-114`): header `[i] {Title}  {status}{progress}` 18px clipped at `x+40,qy+14`; status key `board.open` muted / `board.done` / `board.ready` green / `board.active` gold (`ko.yaml:107-110`); progress `(cur/required)` for active non-completed (deliver → inventory qty, hunt → kills, `app.go:2473-2490`); desc wrapped 15px cream lineH20 at `x+40,qy+44`; reward **hardcoded English** `"Reward: %dG, %d EXP"` 15px gold at `x+40,qy+78` (`app.go:2492`) |
| Patron line | 34,826,1140,18 | 27,661,912,14 | 13px cream `"\"{greeting}\""` at `x+24, y+h-30` if service spec has greeting (`app.go:2465-2468`) |
| Bottom hint | BottomBar | | `hint.board` `ko.yaml:58` |

## 7. Screen fixture summary (`manifest.json`)

23 captures; each has `name`, `file`, `locale`, `width/height=1280x720`, `description`, resolved `config`,
`fixture`, and both coordinate-space key rect maps. Shots:

| Base name | Locales | Screen / state |
|---|---|---|
| `creation` | ko, en | creation/title, knight selected, name field focused |
| `creation_base` | ko, en | creation, base body selected (bald preview + base help) |
| `creation_stylist` | ko, en | creation + stylist overlay open (12 appearance rows, build compare) |
| `explore_town` | ko, en | Explore Alderbury noon, player (16,9) near tavern door prompt |
| `dialogue` | ko, en | Dialogue with `miller_thomas` line 0 over town noon |
| `combat` | ko, en | ScreenCombat vs `wolf`, Alderbury wilds arena backdrop |
| `inventory` | ko, en | Inventory all-items list, cursor 0, fitting room |
| `inventory_equip_ko` | ko | Inventory equip-slot focus, head slot cursor 0 |
| `tavern` | ko, en | Tavern facility screen, 10:00, roster tavern keeper |
| `market` | ko, en | Market screen, cursor 0, 10:00 noon daily prices seed 42 |
| `chapel` | ko, en | Chapel facility screen, 10:00 |
| `board` | ko, en | Quest board, 2 Alderbury quests (active + ready states) |

## 8. Known gaps / Go quirks to fix or intentionally mirror

1. **No separate title screen** — creation screen is the title/menu (`app.go:823-828`, `updateCreation`).
2. **Creation 5 cards overflow** — `classes.yaml` has 5 entries (`base` + 4 classes), cards run y=264..862 while footer
   is at y=820 and error line at y=776; 5th card visibly overlaps footer in `creation_ko.png`. Also `app.class_label`
   says `1-4` and the `1-4` key handler maps keys 1-4 to indices 0-3, so `mage` (index 4) is only reachable with arrows.
3. **Hardcoded English strings** — creation footer (`app.go:1027`), market key hint (`app.go:2443`), board reward
   (`app.go:2492`), stats/gear abbreviations (`ATK/DEF/STR/...`, `WPN/ARM`, `Lv.`, `DAY`), inventory/market header
   fragments, `GUARD`/`+HP` combat popups; only partially localized via `Pick`/`T`. Blood should localize all of these.
4. **Key-hint mismatch** — market i18n `hint.market` (`ko.yaml:57` / `en.yaml:57`) advertises `[S] Sell` but code handles
   `X` for sell and `S` is also the down-arrow alias in market (`app.go:719-730`); bottom bar/panel disagree.
   Tavern i18n `hint.tavern` mentions `[1-4] 음식/숙박` while rest is `[R]` and `[5]` rumor (`app.go:2264-2297`).
5. **Tavern/Chapel facility screens are overlays on the standard HUD**, not the interior map view: `drawTavern` /
   `drawChapel` draw into MainArea instead of `drawExplore`. Interiors (`RenderHDInteriorRGBA`) are drawn only in
   Explore (`app.go:1285-1295`) — reference renders for interior maps are in `export/ref/ref_*_interior.png`.
6. **Market truncation** — `drawMarket` renders max 13 rows and scrolls; `drawBoard` draws all quests with fixed
   124px pitch (only 2 for Alderbury, max ~5 fits MainArea height). Inventory list similarly caps at 13 visible rows.
7. **Dialogue box** is fixed 168px tall and overlays the bottom of the Explore viewport (covers prompt line); long
   text wraps inside 16px/24 lineH and can clip vertically if >~4 lines (no scroll).
8. **Text sharpness at 1280x720** — captures use the same nearest-neighbor 0.8x final-screen pass as the live Go app,
   so 13-15px native text becomes 10.4-12px with occasional broken strokes (`어`→`ㅁ`-looking). Blood should render its
   own font at native 1280x720 sizes proportional to the native specs; the `1280x720` rects are already scaled.
9. **Shop/equipment/quest states** are deterministic fixture choices (seed 42, cursor 0, board first=active/second=ready)
   and may differ from a live player's state; use `manifest.json.config` + fixture strings to reproduce.
10. **No headless Ebiten** — capture requires a GL/display context (brief 16x16 window). Documented alternative: run
    on desktop/Xvfb; no pure-CPU `App.Draw` path exists because vector/text are Ebiten-backed.
11. **Blood shared files** — this work touches only Go reference-export tooling/spec docs (`internal/gfx/uiref.go`,
    `internal/gfx/app.go` tiny `newAppWithSound` refactor, `cmd/uiref/`, `cmd/koglyphs/`, `docs/BLOOD_PORT_SPECS/export/`);
    no `blood/*.blood` files touched.
