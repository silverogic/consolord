// Command hatsideproof renders an offscreen visual proof of headgear profile
// (side-view) assets across all four facings, all four body types, and a
// creation-screen style detail preview. It writes PNG grids and needs no
// window or GPU context.
//
// Usage:
//
//	go run ./cmd/hatsideproof -out proof/hat-side -phase after
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

type hatCase struct {
	id      string
	label   string
	classID string
}

var hatCases = []hatCase{
	{"iron_helm", "IRON HELM", "knight"},
	{"ranger_hood", "RANGER HOOD", "archer"},
	{"wizard_hat", "WIZARD HAT", "mage"},
	{"straw_hat", "STRAW HAT", "archer"},
	{"tricorn_hat", "TRICORN HAT", "merchant"},
	{"scholar_cap", "SCHOLAR CAP", "mage"},
}

var dirCases = []struct {
	dir   gfx.FacingDir
	label string
}{
	{gfx.DirDown, "FRONT"},
	{gfx.DirRight, "RIGHT (SIDE)"},
	{gfx.DirLeft, "LEFT (MIRROR)"},
	{gfx.DirUp, "BACK"},
}

var bodyCases = []string{"balanced", "compact", "broad", "tall"}

func main() {
	outDir := flag.String("out", "proof/hat-side", "output directory")
	phase := flag.String("phase", "after", "phase prefix (before/after)")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	paths := []string{
		filepath.Join(*outDir, *phase+"_balanced_grid.png"),
		filepath.Join(*outDir, *phase+"_balanced_head_zoom.png"),
		filepath.Join(*outDir, *phase+"_bodies_grid.png"),
		filepath.Join(*outDir, *phase+"_creation_preview.png"),
	}

	if err := writeBalancedGrid(paths[0], *phase); err != nil {
		log.Fatal(err)
	}
	if err := writeHeadZoomGrid(paths[1], *phase); err != nil {
		log.Fatal(err)
	}
	if err := writeBodiesGrid(paths[2], *phase); err != nil {
		log.Fatal(err)
	}
	if err := writeCreationPreview(paths[3], *phase); err != nil {
		log.Fatal(err)
	}
	for _, p := range paths {
		fmt.Println("wrote", p)
	}
}

func equipSpec(hatID, bodyType string) data.AvatarSpec {
	return data.AvatarSpec{
		BodyType:   bodyType,
		Skin:       "warm",
		Face:       "calm",
		Expression: "calm",
		HairStyle:  "short_spiky",
		HairColor:  "brown",
		Head:       hatID,
		Headgear:   hatID,
	}
}

func renderSpec(spec data.AvatarSpec, pose gfx.MotionPose) *image.NRGBA {
	if pose.Frame == "" {
		pose.Frame = "idle"
	}
	if pose.ScaleY == 0 {
		pose.ScaleY = 1
	}
	im, err := gfx.RenderAvatarCPU(spec, pose, 2)
	if err != nil {
		log.Fatalf("render: %v", err)
	}
	return im
}

func writeBalancedGrid(path, phase string) error {
	const cellW, cellH = 128, 160
	const scale = 2
	const labelH = 22
	pad := 8
	header := 34
	colLabels := make([]string, len(dirCases))
	for i, d := range dirCases {
		colLabels[i] = d.label
	}
	rowLabels := make([]string, len(hatCases))
	for i, h := range hatCases {
		rowLabels[i] = h.label
	}
	return writeGrid(path, phase+" BALANCED 6 HATS x 4 FACINGS", colLabels, rowLabels,
		cellW, cellH, scale, labelH, pad, header,
		func(row, col int) *image.NRGBA {
			spec := equipSpec(hatCases[row].id, "balanced")
			return renderSpec(spec, gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: dirCases[col].dir, ScaleY: 1})
		})
}

func writeHeadZoomGrid(path, phase string) error {
	// Crop the head region from the canonical 128x160 portrait at native res.
	crop := image.Rect(24, 0, 108, 92) // 84x92
	w, h := crop.Dx(), crop.Dy()
	const scale = 3
	const labelH = 22
	pad := 8
	header := 34
	colLabels := make([]string, len(dirCases))
	for i, d := range dirCases {
		colLabels[i] = d.label
	}
	rowLabels := make([]string, len(hatCases))
	for i, h := range hatCases {
		rowLabels[i] = h.label
	}
	return writeGrid(path, phase+" HEAD ZOOM (CROPPED 84x92)", colLabels, rowLabels,
		w, h, scale, labelH, pad, header,
		func(row, col int) *image.NRGBA {
			spec := equipSpec(hatCases[row].id, "balanced")
			full := renderSpec(spec, gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: dirCases[col].dir, ScaleY: 1})
			return cropNRGBA(full, crop)
		})
}

func writeBodiesGrid(path, phase string) error {
	const cellW, cellH = 128, 160
	const scale = 2
	const labelH = 22
	pad := 8
	header := 34
	colLabels := []string{"BALANCED", "COMPACT", "BROAD", "TALL"}
	rowLabels := make([]string, len(hatCases))
	for i, h := range hatCases {
		rowLabels[i] = h.label
	}
	return writeGrid(path, phase+" BODY TYPES x 6 HATS (RIGHT PROFILE)", colLabels, rowLabels,
		cellW, cellH, scale, labelH, pad, header,
		func(row, col int) *image.NRGBA {
			spec := equipSpec(hatCases[row].id, bodyCases[col])
			return renderSpec(spec, gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: gfx.DirRight, ScaleY: 1})
		})
}

func writeCreationPreview(path, phase string) error {
	const scale = 5
	const labelH = 22
	pad := 8
	header := 34
	colLabels := []string{"FRONT PREVIEW", "RIGHT PREVIEW", "LEFT PREVIEW"}
	rowLabels := make([]string, len(hatCases))
	for i, h := range hatCases {
		rowLabels[i] = h.label
	}
	// 320x400 detail previews matching the creation screen's 400px detail scale.
	return writeGrid(path, phase+" CREATION-STYLE PREVIEW (320x400)", colLabels, rowLabels,
		320, 400, 1, labelH, pad, header,
		func(row, col int) *image.NRGBA {
			spec := gfx.DefaultClassAvatar(hatCases[row].classID, "warm", "calm", hatCases[row].id, "brown")
			spec.BodyType = "balanced"
			spec.Head = hatCases[row].id
			spec.Headgear = hatCases[row].id
			if hatCases[row].id == "straw_hat" {
				spec.Outfit = "archer_tunic"
				spec.Weapon = ""
				spec.Back = ""
			}
			if hatCases[row].id == "scholar_cap" {
				spec.Outfit = "scholar_robe"
				spec.Weapon = ""
				spec.Back = ""
			}
			dirs := []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirLeft}
			pose := gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: dirs[col], ScaleY: 1}
			im, err := gfx.RenderAvatarCPU(spec, pose, scale)
			if err != nil {
				log.Fatalf("render detail: %v", err)
			}
			return im
		})
}

// writeGrid lays out rowLabels x colLabels cells at (cellW*scale, cellH*scale).
// render returns a cell-sized image (cellW x cellH).
func writeGrid(path, title string, colLabels, rowLabels []string, cellW, cellH, scale, labelH, pad, header int, render func(row, col int) *image.NRGBA) error {
	cols, rows := len(colLabels), len(rowLabels)
	cw, ch := cellW*scale, cellH*scale
	labelW := 150
	W := pad + labelW + cols*(cw+pad) + pad
	H := pad + header + rows*(ch+labelH+pad) + pad
	dst := image.NewNRGBA(image.Rect(0, 0, W, H))
	fill(dst, dst.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
	drawText(dst, title, pad, pad, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
	for c, lab := range colLabels {
		x := pad + labelW + c*(cw+pad)
		fill(dst, image.Rect(x, pad+header-16, x+cw, pad+header-2), color.NRGBA{0x33, 0x2c, 0x3d, 0xff})
		drawText(dst, lab, x+4, pad+header-13, 1, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
	}
	for r, lab := range rowLabels {
		y := pad + header + r*(ch+labelH+pad)
		fill(dst, image.Rect(pad, y, pad+labelW-8, y+ch), color.NRGBA{0x25, 0x20, 0x2c, 0xff})
		drawText(dst, lab, pad+6, y+ch/2-7, 2, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
		for c := range colLabels {
			x := pad + labelW + c*(cw+pad)
			// subtle checkerboard behind each cell
			drawChecker(dst, image.Rect(x, y, x+cw, y+ch), 16)
			im := render(r, c)
			if im != nil {
				blitScaled(dst, im, x, y, scale)
			}
			drawBorder(dst, image.Rect(x, y, x+cw, y+ch), color.NRGBA{0x55, 0x4a, 0x66, 0xff})
		}
	}
	return savePNG(path, dst)
}

func cropNRGBA(src *image.NRGBA, r image.Rectangle) *image.NRGBA {
	r = r.Intersect(src.Bounds())
	if r.Empty() {
		return nil
	}
	out := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := 0; y < r.Dy(); y++ {
		for x := 0; x < r.Dx(); x++ {
			out.SetNRGBA(x, y, src.NRGBAAt(r.Min.X+x, r.Min.Y+y))
		}
	}
	return out
}

func fill(dst *image.NRGBA, r image.Rectangle, col color.NRGBA) {
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dst.SetNRGBA(x, y, col)
		}
	}
}

func drawChecker(dst *image.NRGBA, r image.Rectangle, tile int) {
	a := color.NRGBA{0x4a, 0x44, 0x56, 0xff}
	b := color.NRGBA{0x59, 0x52, 0x66, 0xff}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if ((x-r.Min.X)/tile+(y-r.Min.Y)/tile)%2 == 0 {
				dst.SetNRGBA(x, y, a)
			} else {
				dst.SetNRGBA(x, y, b)
			}
		}
	}
}

func drawBorder(dst *image.NRGBA, r image.Rectangle, col color.NRGBA) {
	for x := r.Min.X; x < r.Max.X; x++ {
		dst.SetNRGBA(x, r.Min.Y, col)
		dst.SetNRGBA(x, r.Max.Y-1, col)
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		dst.SetNRGBA(r.Min.X, y, col)
		dst.SetNRGBA(r.Max.X-1, y, col)
	}
}

func blitScaled(dst *image.NRGBA, src *image.NRGBA, dx, dy, scale int) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			for sy := 0; sy < scale; sy++ {
				for sx := 0; sx < scale; sx++ {
					px := dx + (x-b.Min.X)*scale + sx
					py := dy + (y-b.Min.Y)*scale + sy
					if !image.Pt(px, py).In(dst.Bounds()) {
						continue
					}
					if c.A == 255 {
						dst.SetNRGBA(px, py, c)
					} else {
						d := dst.NRGBAAt(px, py)
						a := int(c.A)
						inv := 255 - a
						dst.SetNRGBA(px, py, color.NRGBA{
							R: uint8((int(c.R)*a + int(d.R)*inv) / 255),
							G: uint8((int(c.G)*a + int(d.G)*inv) / 255),
							B: uint8((int(c.B)*a + int(d.B)*inv) / 255),
							A: uint8(min(255, a+int(d.A)*inv/255)),
						})
					}
				}
			}
		}
	}
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// Minimal 5x7 crisp pixel bitmap font for sheet labels.
var glyph5x7 = map[rune][7]uint8{
	' ': {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
	'(': {0x02, 0x04, 0x08, 0x08, 0x08, 0x04, 0x02},
	')': {0x08, 0x04, 0x02, 0x02, 0x02, 0x04, 0x08},
	'+': {0x00, 0x04, 0x04, 0x1F, 0x04, 0x04, 0x00},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00},
	'/': {0x01, 0x02, 0x02, 0x04, 0x08, 0x08, 0x10},
	'.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x06, 0x06},
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	'1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x06, 0x08, 0x10, 0x1F},
	'3': {0x1F, 0x02, 0x04, 0x06, 0x01, 0x11, 0x0E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	'5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	'7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	'9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'A': {0x0E, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'B': {0x1E, 0x11, 0x11, 0x1E, 0x11, 0x11, 0x1E},
	'C': {0x0E, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0E},
	'D': {0x1C, 0x12, 0x11, 0x11, 0x11, 0x12, 0x1C},
	'E': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x1F},
	'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'G': {0x0E, 0x11, 0x10, 0x17, 0x11, 0x11, 0x0F},
	'H': {0x11, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'I': {0x0E, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'J': {0x07, 0x02, 0x02, 0x02, 0x12, 0x12, 0x0C},
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11},
	'L': {0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x1F},
	'M': {0x11, 0x1B, 0x15, 0x15, 0x11, 0x11, 0x11},
	'N': {0x11, 0x19, 0x15, 0x13, 0x11, 0x11, 0x11},
	'O': {0x0E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'P': {0x1E, 0x11, 0x11, 0x1E, 0x10, 0x10, 0x10},
	'Q': {0x0E, 0x11, 0x11, 0x11, 0x15, 0x12, 0x0D},
	'R': {0x1E, 0x11, 0x11, 0x1E, 0x14, 0x12, 0x11},
	'S': {0x0F, 0x10, 0x10, 0x0E, 0x01, 0x01, 0x1E},
	'T': {0x1F, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'U': {0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E},
	'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0A, 0x04},
	'W': {0x11, 0x11, 0x11, 0x15, 0x15, 0x1B, 0x11},
	'X': {0x11, 0x11, 0x0A, 0x04, 0x0A, 0x11, 0x11},
	'Y': {0x11, 0x11, 0x0A, 0x04, 0x04, 0x04, 0x04},
	'Z': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x10, 0x1F},
}

func drawText(dst *image.NRGBA, text string, x, y, scale int, col color.NRGBA) {
	if scale < 1 {
		scale = 1
	}
	cx := x
	for _, r := range strings.ToUpper(text) {
		g, ok := glyph5x7[r]
		if !ok {
			g = glyph5x7[' ']
		}
		for row := 0; row < 7; row++ {
			bits := g[row]
			for bit := 0; bit < 5; bit++ {
				if bits&(1<<(4-bit)) != 0 {
					for dy := 0; dy < scale; dy++ {
						for dx := 0; dx < scale; dx++ {
							px, py := cx+bit*scale+dx, y+row*scale+dy
							if image.Pt(px, py).In(dst.Bounds()) {
								dst.SetNRGBA(px, py, col)
							}
						}
					}
				}
			}
		}
		cx += 6 * scale
	}
}
