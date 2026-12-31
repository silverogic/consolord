package ui

import (
	"image/color"
	"strings"
	"testing"
)

func TestAllEmbeddedSpritesRender(t *testing.T) {
	cases := []struct {
		cat string
		id  string
	}{
		{"classes", "knight"},
		{"classes", "merchant"},
		{"classes", "archer"},
		{"classes", "mage"},
		{"npcs", "innkeeper"},
		{"monsters", "slime"},
		{"monsters", "wolf"},
		{"monsters", "goblin"},
		{"monsters", "rock_golem"},
		{"monsters", "pirate"},
		{"monsters", "sea_serpent"},
		{"monsters", "skeleton"},
		{"monsters", "dark_knight"},
		{"monsters", "bandit"},
	}

	for _, tc := range cases {
		out := RenderSprite(tc.cat, tc.id)
		if out == "" {
			t.Fatalf("sprite %s/%s rendered empty", tc.cat, tc.id)
		}
		if !strings.Contains(out, "▀") && !strings.Contains(out, "▄") {
			t.Fatalf("sprite %s/%s missing half-block characters", tc.cat, tc.id)
		}
	}

	flash := RenderSpriteFlash("classes", "knight", color.RGBA{R: 255, G: 60, B: 60, A: 255}, 0.55)
	if flash == "" || !strings.Contains(flash, "\x1b[38;2;") {
		t.Fatalf("expected truecolor ANSI flash sprite")
	}
}
