package gfx

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	_ "image/png"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed assets/font.otf assets/icon.png assets/tiles/*.png assets/sprites/*/*.png assets/sprites/paperdoll/*/*.png
var assetsFS embed.FS

// LoadWindowIcons decodes the embedded app icon for ebiten.SetWindowIcon (runtime window & taskbar).
func LoadWindowIcons() []image.Image {
	raw, err := assetsFS.ReadFile("assets/icon.png")
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	return []image.Image{img}
}

// Assets holds the embedded Korean/English pixel font, HD environment sprites,
// and the hand-authored 128x160 headgear/weapon layers read by the CPU avatar renderer.
type Assets struct {
	ground      groundArt
	FontSource  *text.GoTextFaceSource
	Tiles       map[string]*ebiten.Image // HD 32x32 medieval terrain tileset atlas
	Monsters    map[string]*ebiten.Image
	MonsterMove map[string]*ebiten.Image // secondary movement frame for wandering monsters
	Buildings   map[string]*ebiten.Image // optional HD building PNGs (falls back to procedural 16-bit if nil)
	Props       map[string]*ebiten.Image // optional HD prop PNGs (falls back to procedural 16-bit if nil)
	Portraits   map[string]*ebiten.Image // optional HD NPC portraits & tavern interior scene
}

func LoadAssets() (*Assets, error) {
	fontBytes, err := assetsFS.ReadFile("assets/font.otf")
	if err != nil {
		return nil, fmt.Errorf("read embedded font: %w", err)
	}
	src, err := text.NewGoTextFaceSource(bytes.NewReader(fontBytes))
	if err != nil {
		return nil, fmt.Errorf("parse embedded font: %w", err)
	}

	a := &Assets{
		FontSource:  src,
		Tiles:       make(map[string]*ebiten.Image),
		Monsters:    make(map[string]*ebiten.Image),
		MonsterMove: make(map[string]*ebiten.Image),
		Buildings:   make(map[string]*ebiten.Image),
		Props:       make(map[string]*ebiten.Image),
		Portraits:   make(map[string]*ebiten.Image),
	}

	for _, tid := range []string{
		"grass", "grass_flower", "cobble", "plaza",
		"wall", "cliff", "stairs", "water1",
		"water2", "bridge", "wheat", "cave_floor",
		"cave_wall", "tavern_floor", "chapel_floor", "dirt_path",
	} {
		if im := loadOptionalPNG(fmt.Sprintf("assets/tiles/%s.png", tid)); im != nil {
			a.Tiles[tid] = im
		}
	}

	for _, id := range []string{"slime", "wolf", "goblin", "rock_golem", "pirate", "sea_serpent", "skeleton", "dark_knight", "bandit"} {
		im, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/monsters/%s.png", id))
		if err != nil {
			return nil, err
		}
		a.Monsters[id] = im
		mv, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/monsters/%s_move.png", id))
		if err != nil {
			return nil, err
		}
		a.MonsterMove[id] = mv
	}

	// Optional HD Buildings, Props, and Portraits — automatically activated when PNGs are added
	for _, id := range []string{"tavern", "cottage", "market", "smithy", "chapel", "dock_warehouse", "watchtower"} {
		// R1 prototype sprites bake their own rim light + ink outline into the
		// PNG, so they skip the load-time BevelSprite pass (base and city
		// variants are therefore treated identically); legacy sprites keep it.
		if im := loadBeveledPNG(fmt.Sprintf("assets/sprites/buildings/%s.png", id), isProtoBuilding(id)); im != nil {
			a.Buildings[id] = im
		}
	}
	// P4 regional facade variants + R1 curated variants:
	//   <city>_<id>.png       (v0, non-Alderbury cities)
	//   <city>_<id>_v1.png    (curated variant 1, all cities incl. alderbury)
	for _, city := range append([]string{"alderbury"}, BuildingVariantCities()...) {
		for _, id := range []string{"tavern", "cottage", "market", "smithy", "chapel", "dock_warehouse", "watchtower"} {
			for v := 0; v < BuildingVariantCount(id); v++ {
				key := BuildingAssetKey(city, id, v)
				if _, loaded := a.Buildings[key]; loaded {
					continue
				}
				path := fmt.Sprintf("assets/sprites/buildings/%s.png", key)
				if isProtoBuilding(id) {
					if im := loadOptionalPNG(path); im != nil {
						a.Buildings[key] = im
					}
				} else if im := loadOptionalPNG(path); im != nil {
					a.Buildings[key] = im
				}
			}
		}
	}
	for _, id := range hdPropIDs {
		if im := loadBeveledPNG(fmt.Sprintf("assets/sprites/props/%s.png", id), bevelSkipProp(id)); im != nil {
			a.Props[id] = im
		}
	}
	for _, id := range []string{
		"tavern_interior", "npc_innkeeper", "npc_merchant", "npc_guildmaster", "npc_coachman", "npc_priest", "npc_bishop",
		"npc_miller", "npc_smith", "npc_captain", "npc_scholar",
	} {
		if im := loadOptionalPNG(fmt.Sprintf("assets/sprites/portraits/%s.png", id)); im != nil {
			a.Portraits[id] = im
		}
	}
	for _, id := range []string{"forest", "cave", "town", "fields", "coast", "crypt", "forge", "harbor"} {
		im, err := loadEbitenPNG("assets/sprites/scenery/" + id + ".png")
		if err != nil {
			return nil, err
		}
		a.Tiles["art_"+id] = im
	}
	ground, err := loadGround()
	if err != nil {
		return nil, err
	}
	a.ground = ground
	return a, nil
}

// hdPropIDs lists optional HD furniture/prop sprites embedded from
// assets/sprites/props/. Loaded into Assets.Props; missing files are skipped.
var hdPropIDs = []string{
	"orecart", "crystal", "pithead", "rocks", "grave", "sarcophagus", "candles", "column", "palm", "nets", "driftwood", "shells", "stall", "statue", "blossom", "fruit",
	"oak", "fir", "lime", "spruce", "apple", "willow", "arch", "tent", "barrel", "bench", "planter", "banner", "fence", "stump", "mushrooms", "reeds", "flowers", "tree", "fountain", "well", "cart", "crates", "haystack", "chest", "lantern", "campfire", "boulder", "ruin_pillar", "quest_board", "anvil",
	"tavern_hearth", "tavern_bar", "tavern_table", "tavern_table_plain", "tavern_bed",
	"tavern_counter_h", "tavern_counter_corner_left", "tavern_counter_corner_right",
	"tavern_counter_arm_left", "tavern_counter_arm_right",
	"beer_keg", "beer_mug", "beer_mugs",
	"tavern_chair_down_back", "tavern_chair_down_front",
	"tavern_chair_up_back", "tavern_chair_up_front",
	"tavern_chair_side_back", "tavern_chair_side_front",
	"chapel_altar", "chapel_pew", "chapel_pew_up_back", "chapel_pew_up_front", "chapel_candelabra", "chapel_font", "chapel_pulpit",
}

func loadOptionalPNG(path string) *ebiten.Image {
	im, err := loadEbitenPNG(path)
	if err != nil {
		return nil
	}
	return im
}

// loadBeveledPNG loads an environment sprite and bakes the silhouette bevel/AO shading into it.
func loadBeveledPNG(path string, skip bool) *ebiten.Image {
	raw, err := assetsFS.ReadFile(path)
	if err != nil {
		return nil
	}
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	if skip {
		return ebiten.NewImageFromImage(decoded)
	}
	b := decoded.Bounds()
	nrgba := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(nrgba, nrgba.Bounds(), decoded, b.Min, draw.Src)
	return ebiten.NewImageFromImage(BevelSprite(nrgba, DefaultBevel()))
}

func loadEbitenPNG(path string) (*ebiten.Image, error) {
	raw, err := assetsFS.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return ebiten.NewImageFromImage(decoded), nil
}
