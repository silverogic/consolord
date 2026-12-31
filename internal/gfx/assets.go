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

//go:embed assets/font.otf assets/sprites/*/*.png
var assetsFS embed.FS

// Assets holds the embedded Korean/English pixel font and multi-frame HD sprites.
type Assets struct {
	FontSource  *text.GoTextFaceSource
	Classes     map[string]*ebiten.Image
	ClassWalk   map[string][2]*ebiten.Image // walk1 (left foot forward), walk2 (right foot forward)
	Monsters    map[string]*ebiten.Image
	MonsterMove map[string]*ebiten.Image // secondary movement frame for wandering monsters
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
		Classes:     make(map[string]*ebiten.Image),
		ClassWalk:   make(map[string][2]*ebiten.Image),
		Monsters:    make(map[string]*ebiten.Image),
		MonsterMove: make(map[string]*ebiten.Image),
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
		w2, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/classes/%s_walk2.png", id))
		if err != nil {
			return nil, err
		}
		a.ClassWalk[id] = [2]*ebiten.Image{w1, w2}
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
	return a, nil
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
