// Writes two creation-preview blits of the bald base body at different ticks.
// Ebiten can read sprite pixels only after the game loop starts, so the
// program runs one frame, writes the PNGs, and exits.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

func main() {
	assets, err := gfx.LoadAssets()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ebiten.SetWindowSize(32, 32)
	ebiten.SetWindowTitle("base preview proof")
	if err := ebiten.RunGame(&proof{
		comp: gfx.NewPaperDollComposer(assets),
		out:  filepath.Join(`C:\consolord`, "proof"),
	}); err != nil && err != ebiten.Termination {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type proof struct {
	comp *gfx.PaperDollComposer
	out  string
	ran  bool
}

func (p *proof) Update() error {
	if p.ran {
		return ebiten.Termination
	}
	p.ran = true
	if err := os.MkdirAll(p.out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return ebiten.Termination
	}
	rend := &gfx.PaperDollRenderer{
		Composer:        p.comp,
		Spec:            data.AvatarSpec{HairStyle: "bald", Head: "bald", Headgear: "none"},
		FallbackClassID: "base",
	}
	var prev []byte
	for _, tick := range []int{0, 7} {
		pose := gfx.CreationPreviewPose(tick)
		sp := rend.Render(pose)
		if sp == nil {
			fmt.Fprintf(os.Stderr, "tick %d: renderer returned nil\n", tick)
			os.Exit(1)
		}
		raw := readPixels(sp)
		sheet, err := gfx.CreationPreviewImage(tick)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		sc := int(gfx.CreationPreviewScale("base", sp.Bounds().Dy()))
		if sheet.Bounds().Dx() != sp.Bounds().Dx()*sc || sheet.Bounds().Dy() != sp.Bounds().Dy()*sc {
			fmt.Fprintf(os.Stderr, "tick %d: preview scale mismatch sprite %v sheet %v factor %d\n", tick, sp.Bounds(), sheet.Bounds(), sc)
			os.Exit(1)
		}
		if !sameOpaque(raw, sp.Bounds().Dx(), sheet, sc) {
			fmt.Fprintf(os.Stderr, "tick %d: renderer pixels are not the bald sheet %s\n", tick, gfx.BaseSheetName(pose))
			os.Exit(1)
		}
		if bytes.Equal(raw, prev) {
			fmt.Fprintf(os.Stderr, "tick %d matches the previous preview\n", tick)
			os.Exit(1)
		}
		prev = append([]byte(nil), raw...)
		path := filepath.Join(p.out, fmt.Sprintf("creation_preview_tick%d.png", tick))
		if err := writePNG(path, sheet); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(path)
	}
	return ebiten.Termination
}

func (p *proof) Draw(*ebiten.Image) {}

func (p *proof) Layout(int, int) (int, int) { return 32, 32 }

func readPixels(sp *ebiten.Image) []byte {
	b := sp.Bounds()
	pix := make([]byte, 4*b.Dx()*b.Dy())
	sp.ReadPixels(pix)
	return pix
}

func sameOpaque(raw []byte, w int, sheet *image.NRGBA, sc int) bool {
	for i := 0; i < len(raw); i += 4 {
		px := i / 4
		x, y := px%w, px/w
		c := sheet.NRGBAAt(x*sc, y*sc)
		if raw[i] != c.R || raw[i+1] != c.G || raw[i+2] != c.B || raw[i+3] != c.A {
			return false
		}
	}
	return true
}

func writePNG(path string, im image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, im)
}
