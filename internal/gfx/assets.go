package gfx

import (
	"bytes"
	"embed"
	"fmt"
	"image"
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

// Assets holds the embedded Korean/English pixel font and multi-frame HD sprites.
type Assets struct {
	ground      groundArt
	FontSource  *text.GoTextFaceSource
	Tiles       map[string]*ebiten.Image // HD 32x32 medieval terrain tileset atlas
	Classes     map[string]*ebiten.Image
	ClassWalk   map[string][3]*ebiten.Image // [0]=walk1 (left), [1]=walk_mid (passing), [2]=walk2 (right)
	ClassAttack map[string]*ebiten.Image    // combat attack motion sprite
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
		Classes:     make(map[string]*ebiten.Image),
		ClassWalk:   make(map[string][3]*ebiten.Image),
		ClassAttack: make(map[string]*ebiten.Image),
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

	for _, id := range []string{"knight", "merchant", "archer", "mage"} {
		im, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/classes/%s.png", id))
		if err != nil {
			return nil, err
		}
		a.Classes[id] = im
		w1, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/classes/%s_walk1.png", id))
		if err != nil {
			return nil, err
		}
		wm, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/classes/%s_walk_mid.png", id))
		if err != nil {
			return nil, err
		}
		w2, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/classes/%s_walk2.png", id))
		if err != nil {
			return nil, err
		}
		atk, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/classes/%s_attack.png", id))
		if err != nil {
			return nil, err
		}
		a.ClassWalk[id] = [3]*ebiten.Image{w1, wm, w2}
		a.ClassAttack[id] = atk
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
		if im := loadOptionalPNG(fmt.Sprintf("assets/sprites/buildings/%s.png", id)); im != nil {
			a.Buildings[id] = im
		}
	}
	// P4 regional facade variants: <city>_<id>.png overrides the base sprite
	// for that city's town zone (same dimensions/anchors, recoloured theme).
	for _, city := range BuildingVariantCities() {
		for _, id := range []string{"tavern", "cottage", "market", "smithy", "chapel", "dock_warehouse", "watchtower"} {
			if im := loadOptionalPNG(fmt.Sprintf("assets/sprites/buildings/%s_%s.png", city, id)); im != nil {
				a.Buildings[city+"_"+id] = im
			}
		}
	}
	for _, id := range []string{
		"orecart", "crystal", "pithead", "rocks", "grave", "sarcophagus", "candles", "column", "palm", "nets", "driftwood", "shells", "stall", "statue", "blossom", "fruit",
		"oak", "fir", "lime", "spruce", "apple", "willow", "arch", "tent", "barrel", "planter", "banner", "fence", "stump", "mushrooms", "reeds", "flowers", "tree", "fountain", "well", "cart", "crates", "haystack", "chest", "lantern", "campfire", "boulder", "ruin_pillar", "quest_board",
		"tavern_hearth", "tavern_bar", "tavern_table", "tavern_bed",
		"chapel_altar", "chapel_pew", "chapel_candelabra", "chapel_font",
	} {
		if im := loadOptionalPNG(fmt.Sprintf("assets/sprites/props/%s.png", id)); im != nil {
			a.Props[id] = im
		}
	}
	for _, id := range []string{
		"tavern_interior", "npc_innkeeper", "npc_merchant", "npc_guildmaster", "npc_coachman", "npc_priest",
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

func loadOptionalPNG(path string) *ebiten.Image {
	im, err := loadEbitenPNG(path)
	if err != nil {
		return nil
	}
	return im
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
