// Command uiref renders deterministic 1280x720 UI reference captures for the
// Blood port through the real Go App.Draw path (offscreen 1600x900 native
// canvas presented to 1280x720 with nearest-neighbor 0.8x scaling).
//
// Usage:
//
//	go run ./cmd/uiref -out docs/BLOOD_PORT_SPECS/export/ui_refs
package main

import (
	"flag"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
	"github.com/silverogic/consolord/internal/i18n"
)

func pair(base string, cfg gfx.UIRefConfig, desc string) []gfx.UIRefShot {
	return []gfx.UIRefShot{
		{Name: base + "_ko", Lang: i18n.LangKO, Config: cfg, Description: desc + " (Korean)"},
		{Name: base + "_en", Lang: i18n.LangEN, Config: cfg, Description: desc + " (English)"},
	}
}

func main() {
	outDir := flag.String("out", "docs/BLOOD_PORT_SPECS/export/ui_refs", "output directory for PNGs + manifest.json")
	flag.Parse()

	cat, err := data.LoadCatalog()
	if err != nil {
		panic(err)
	}
	assets, err := gfx.LoadAssets()
	if err != nil {
		panic(err)
	}
	ebiten.SetWindowSize(16, 16)
	ebiten.SetWindowTitle("consolord uiref")

	tick := 10
	var shots []gfx.UIRefShot

	// Creation screen also serves as the title/main menu (no separate title screen).
	shots = append(shots, pair("creation", gfx.UIRefConfig{
		Creating: true, ClassCursor: 1, Tick: tick, // knight selected; 5 cards = base + knight/merchant/archer/mage
	}, "Character creation/title screen: name field, 5 class cards (base + 4 classes), paper-doll preview, custom/stat/skill panel")...)
	shots = append(shots, pair("creation_base", gfx.UIRefConfig{
		Creating: true, ClassCursor: 0, Tick: tick,
	}, "Character creation with base body class selected (bald base preview and base control help)")...)
	shots = append(shots, pair("creation_stylist", gfx.UIRefConfig{
		Creating: true, StylistOpen: true, ClassCursor: 1, Tick: tick,
	}, "Character creation stylist overlay (12 appearance rows, build comparison, preview controls)")...)

	// Explore town HUD + bottom prompt near the White Swan tavern doorway (Alderbury noon).
	shots = append(shots, pair("explore_town", gfx.UIRefConfig{
		Zone: game.ZoneTown, Minutes: 720, PlayerX: 16, PlayerY: 9,
		Screen: game.ScreenExplore, Tick: tick,
	}, "Explore town HUD + prompt line at Alderbury noon (player just south of tavern door)")...)

	// Dialogue overlay with the legacy Alderbury miller NPC (static portrait + 3 lines).
	shots = append(shots, pair("dialogue", gfx.UIRefConfig{
		Zone: game.ZoneTown, Minutes: 720, PlayerX: 16, PlayerY: 9,
		Screen: game.ScreenDialogue, DialogueNPC: "miller_thomas", DialogueIdx: 0, Tick: tick,
	}, "Town dialogue overlay with NPC miller_thomas (portrait, name/role, page counter, next prompt)")...)

	// Combat screen versus wolf in Alderbury wilds.
	shots = append(shots, pair("combat", gfx.UIRefConfig{
		Zone: game.ZoneWilds, Minutes: 720,
		Screen: game.ScreenCombat, CombatMonster: "wolf", Tick: tick,
	}, "Combat screen versus wolf (Alderbury wilds backdrop, hero vs enemy, enemy HP, 5 action options)")...)

	// Inventory / equipment fitting room.
	shots = append(shots, pair("inventory", gfx.UIRefConfig{
		Zone: game.ZoneTown, Minutes: 720, PlayerX: 16, PlayerY: 9,
		Screen: game.ScreenInventory, InvCatIdx: 0, InvCursor: 0, Tick: tick,
	}, "Inventory/equipment fitting room: all-items list selected, 4-direction preview, 6 equip slots, tooltip")...)
	shots = append(shots, gfx.UIRefShot{
		Name: "inventory_equip_ko", Lang: i18n.LangKO,
		Config: gfx.UIRefConfig{
			Zone: game.ZoneTown, Minutes: 720, PlayerX: 16, PlayerY: 9,
			Screen: game.ScreenInventory, InvCatIdx: 0, InvCursor: 0,
			InvFocusEquip: true, InvSlotCursor: 0, Tick: tick,
		},
		Description: "Inventory with equipment slots focused (head slot selected, unequip tooltip) (Korean)",
	})

	// Tavern facility screen (interior zone, 10:00 morning).
	shots = append(shots, pair("tavern", gfx.UIRefConfig{
		Zone: game.ZoneTavern, Minutes: 600,
		Screen: game.ScreenTavern, Tick: tick,
	}, "Tavern facility screen: title, keeper greeting/portrait, interior illustration, 4 menu items + rest/rumor/leave")...)

	// Market trade screen.
	shots = append(shots, pair("market", gfx.UIRefConfig{
		Zone: game.ZoneTown, Minutes: 720, PlayerX: 16, PlayerY: 9,
		Screen: game.ScreenMarket, MarketCursor: 0, Tick: tick,
	}, "Market trade screen: title, merchant portrait, fixed 5 columns, 13-row item list, description + key hint")...)

	// Chapel facility screen (interior zone, 10:00 morning).
	shots = append(shots, pair("chapel", gfx.UIRefConfig{
		Zone: game.ZoneChapel, Minutes: 600,
		Screen: game.ScreenChapel, Tick: tick,
	}, "Chapel facility screen: title, bishop portrait/bio, prayer + donate-heal option boxes, leave hint")...)

	// Quest board screen (Alderbury has 2 quests; first active, second ready).
	shots = append(shots, pair("board", gfx.UIRefConfig{
		Zone: game.ZoneTown, Minutes: 720, PlayerX: 16, PlayerY: 9,
		Screen: game.ScreenBoard, Tick: tick,
	}, "Quest board screen: title, guildmaster portrait, 2 Alderbury quest cards (active + ready states), patron line")...)

	if err := gfx.WriteUIRefPNGs(*outDir, cat, assets, shots); err != nil {
		panic(err)
	}
	fmt.Printf("wrote %d captures + manifest.json to %s\n", len(shots), *outDir)
}
