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

// Assets holds the embedded Korean/English pixel font and all 13 crisp HD sprites.
type Assets struct {
	FontSource *text.GoTextFaceSource
	Classes    map[string]*ebiten.Image
	Monsters   map[string]*ebiten.Image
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
		FontSource: src,
		Classes:    make(map[string]*ebiten.Image),
		Monsters:   make(map[string]*ebiten.Image),
	}

	for _, id := range []string{"knight", "merchant", "archer", "mage"} {
		im, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/classes/%s.png", id))
		if err != nil {
			return nil, err
		}
		a.Classes[id] = im
	}
	for _, id := range []string{"slime", "wolf", "goblin", "rock_golem", "pirate", "sea_serpent", "skeleton", "dark_knight", "bandit"} {
		im, err := loadEbitenPNG(fmt.Sprintf("assets/sprites/monsters/%s.png", id))
		if err != nil {
			return nil, err
		}
		a.Monsters[id] = im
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
