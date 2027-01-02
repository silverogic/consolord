package gfx

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/silverogic/consolord/internal/game"
)

// WriteShadowPreview renders a demo scene (building with baked contact shadow
// plus projected cast shadows, props and characters) at morning, noon,
// evening and night through the same shadow path used by the explore view.
func WriteShadowPreview(path string, a *Assets) error {
	g := &shadowPreview{path: path, assets: a}
	ebiten.SetWindowSize(16, 16)
	ebiten.SetWindowTitle("shadow preview")
	if err := ebiten.RunGame(g); err != nil {
		return err
	}
	return g.err
}

type shadowPreview struct {
	path   string
	assets *Assets
	err    error
}

func (g *shadowPreview) Layout(_, _ int) (int, int) { return 16, 16 }
func (g *shadowPreview) Draw(*ebiten.Image)         {}

func (g *shadowPreview) Update() error {
	const panelW, panelH = 420, 300
	times := []game.TimeOfDay{game.TimeMorning, game.TimeNoon, game.TimeEvening, game.TimeNight}
	classSprite := func(id string) *ebiten.Image {
		im := RenderAvatarStillRGBA(DefaultClassAvatar(id, "warm", "calm", "", "brown").Appearance(), DirDown)
		if im == nil {
			return nil
		}
		return ebiten.NewImageFromImage(im)
	}
	knightSprite := classSprite("knight")
	mageSprite := classSprite("mage")
	canvas := ebiten.NewImage(panelW*len(times), panelH)
	for i, t := range times {
		panel := ebiten.NewImage(panelW, panelH)
		bg := color.RGBA{0x5a, 0x7a, 0x3e, 0xff}
		if t == game.TimeNight {
			bg = color.RGBA{0x27, 0x36, 0x4a, 0xff}
		} else if t == game.TimeEvening {
			bg = color.RGBA{0x6b, 0x5a, 0x44, 0xff}
		}
		panel.Fill(bg)
		light := DayLight(t)
		ground := float64(panelH - 46)
		type item struct {
			sp   *ebiten.Image
			x, h float64
			lift float64
			bld  bool
			flip bool
			ax   float64
		}
		items := []item{
			{g.assets.Buildings["tavern"], 120, 170, 0, true, false, hdBuildingAnchorX("tavern")},
			{g.assets.Props["oak"], 252, 110, 0, false, false, 0.5},
			{g.assets.Props["barrel"], 316, 46, 0, false, false, 0.5},
			{knightSprite, 372, 88, 0, false, false, 0.5},
			{mageSprite, 402, 88, 24, false, true, 0.5},
		}
		for _, it := range items {
			if it.sp == nil {
				continue
			}
			sw, sh := float64(it.sp.Bounds().Dx()), float64(it.sp.Bounds().Dy())
			sc := it.h / sh
			p := ProjectShadow(light, it.h, it.lift)
			if it.bld {
				p.Alpha *= 0.5
				drawBakedBuildingShadow(panel, it.sp, it.x, ground, sc, it.ax)
				DrawCastShadow(panel, it.sp, it.x, ground, sc, sc, it.ax, it.flip, p)
			} else {
				DrawGroundShadow(panel, it.sp, it.x, ground, sc, sc, it.ax, it.flip, p)
			}
			op := newPixelDrawOptions()
			op.GeoM.Translate(-sw*it.ax, -sh)
			if it.flip {
				op.GeoM.Scale(-sc, sc)
			} else {
				op.GeoM.Scale(sc, sc)
			}
			op.GeoM.Translate(it.x, ground-it.lift)
			snapGeoMTranslation(&op.GeoM)
			if t == game.TimeNight {
				op.ColorScale.Scale(.55, .65, .85, 1)
			}
			panel.DrawImage(it.sp, op)
		}
		op := newPixelDrawOptions()
		op.GeoM.Translate(float64(i*panelW), 0)
		snapGeoMTranslation(&op.GeoM)
		canvas.DrawImage(panel, op)
	}
	b := canvas.Bounds()
	pix := make([]byte, 4*b.Dx()*b.Dy())
	canvas.ReadPixels(pix)
	im := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	copy(im.Pix, pix)
	f, err := os.Create(g.path)
	if err != nil {
		g.err = err
		return ebiten.Termination
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		g.err = fmt.Errorf("encode preview: %w", err)
	}
	return ebiten.Termination
}

// drawBakedBuildingShadow blits the cached-style contour contact shadow the
// same way drawExplore does (scaled sprite-space bake).
func drawBakedBuildingShadow(dst *ebiten.Image, sp *ebiten.Image, footX, groundY, sc, ax float64) {
	sim := ebiten.NewImageFromImage(BakeBuildingShadowRGBA(sp))
	sw, sh := float64(sp.Bounds().Dx()), float64(sp.Bounds().Dy())
	op := newPixelDrawOptions()
	op.GeoM.Translate(-(sw*ax + BuildingShadowPadX), -sh)
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(footX, groundY)
	snapGeoMTranslation(&op.GeoM)
	dst.DrawImage(sim, op)
}
