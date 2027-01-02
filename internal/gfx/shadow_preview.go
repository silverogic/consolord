package gfx

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

// WriteShadowPreview renders a demo scene (bevelled buildings/props with
// projected ground shadows at day, evening and night) to a PNG through the
// same DrawGroundShadow path used by the explore view.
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
	const panelW, panelH = 480, 300
	lights := []ShadowLight{DayLight(false, false), DayLight(false, true), DayLight(true, false)}
	canvas := ebiten.NewImage(panelW*len(lights), panelH)
	for i, l := range lights {
		panel := ebiten.NewImage(panelW, panelH)
		bg := color.RGBA{0x5a, 0x7a, 0x3e, 0xff}
		if i == 2 {
			bg = color.RGBA{0x27, 0x36, 0x4a, 0xff}
		}
		panel.Fill(bg)
		ground := float64(panelH - 50)
		type item struct {
			sp    *ebiten.Image
			x, h  float64
			lift  float64
			class bool
		}
		items := []item{
			{g.assets.Buildings["tavern"], 110, 150, 0, false},
			{g.assets.Props["oak"], 250, 110, 0, false},
			{g.assets.Props["barrel"], 320, 50, 0, false},
			{g.assets.Classes["knight"], 390, 90, 0, true},
			{g.assets.Classes["knight"], 440, 90, 26, true},
		}
		for _, it := range items {
			if it.sp == nil {
				continue
			}
			sw, sh := float64(it.sp.Bounds().Dx()), float64(it.sp.Bounds().Dy())
			sc := it.h / sh
			p := ProjectShadow(l, it.h, it.lift)
			DrawGroundShadow(panel, it.sp, it.x, ground, sc, sc, 0.5, false, p)
			op := newPixelDrawOptions()
			op.GeoM.Translate(-sw/2, -sh)
			op.GeoM.Scale(sc, sc)
			op.GeoM.Translate(it.x, ground-it.lift)
			if i == 2 {
				op.ColorScale.Scale(.55, .65, .85, 1)
			}
			snapGeoMTranslation(&op.GeoM)
			panel.DrawImage(it.sp, op)
		}
		op := newPixelDrawOptions()
		op.GeoM.Translate(float64(i*panelW), 0)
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
