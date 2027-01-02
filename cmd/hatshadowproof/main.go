// Command hatshadowproof renders before/after visual proof of hat contact-shadow
// removal: a 240px head-zoom sheet covering all hats (front/side, haired and bald)
// plus a summary sheet counting darkened below-brim pixels. It needs no window or
// GPU context.
//
// Usage:
//
//	go run ./cmd/hatshadowproof -out proof/hat-shadow -phase after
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

var hats = []string{
	"wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap",
	"bishop_mitre", "iron_helm", "ranger_hood",
}

func render(spec data.AvatarSpec, dir gfx.FacingDir) *image.NRGBA {
	im, err := gfx.RenderAvatarCPU(spec, gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}, 2)
	if err != nil {
		log.Fatalf("render: %v", err)
	}
	return im
}

func specFor(hat, hair string) data.AvatarSpec {
	s := data.AvatarSpec{
		BodyType: "balanced", Skin: "warm", Face: "calm",
		HairStyle: hair, HairColor: "brown",
	}
	if hat != "" {
		s.Head = hat
		s.Headgear = hat
	}
	return s
}

func countShadow(hat, hair string, dir gfx.FacingDir) int {
	withHat := render(specFor(hat, hair), dir)
	ctrlSpec := specFor(hat, hair)
	ctrlSpec.Head = ""
	ctrlSpec.Headgear = ""
	if hair == "bald" {
		ctrlSpec.HairStyle = "bald"
	}
	control := render(ctrlSpec, dir)
	n := 0
	for y := 16; y < 96; y++ {
		for x := 0; x < 128; x++ {
			a := withHat.NRGBAAt(x, y)
			b := control.NRGBAAt(x, y)
			if a.A != 255 || b.A != 255 {
				continue
			}
			shadow := color.NRGBA{
				R: uint8(int(b.R) * 58 / 100),
				G: uint8(int(b.G) * 52 / 100),
				B: uint8(int(b.B) * 50 / 100),
				A: 255,
			}
			if a != b && a == shadow {
				n++
			}
		}
	}
	return n
}

var glyphs = map[rune][7]uint8{
	' ': {0, 0, 0, 0, 0, 0, 0},
	'(': {0x02, 0x04, 0x08, 0x08, 0x08, 0x04, 0x02},
	')': {0x08, 0x04, 0x02, 0x02, 0x02, 0x04, 0x08},
	'-': {0, 0, 0, 0x1F, 0, 0, 0},
	'.': {0, 0, 0, 0, 0, 0x06, 0x06},
	'/': {0x01, 0x02, 0x02, 0x04, 0x08, 0x08, 0x10},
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
	cx := x
	for _, r := range strings.ToUpper(text) {
		g, ok := glyphs[r]
		if !ok {
			g = glyphs[' ']
		}
		for row := 0; row < 7; row++ {
			for bit := 0; bit < 5; bit++ {
				if g[row]&(1<<(4-bit)) == 0 {
					continue
				}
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
		cx += 6 * scale
	}
}

func fill(dst *image.NRGBA, r image.Rectangle, col color.NRGBA) {
	r = r.Intersect(dst.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dst.SetNRGBA(x, y, col)
		}
	}
}

func checker(dst *image.NRGBA, r image.Rectangle, tile int) {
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

func savePNG(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote", path)
}

func main() {
	outDir := flag.String("out", "proof/hat-shadow", "output dir")
	phase := flag.String("phase", "after", "phase prefix")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	// Head-zoom sheet at 240px cell height: source crop 88x80 scaled 3x.
	crop := image.Rect(20, 2, 108, 82) // 88x80
	const scale = 3                    // 264x240
	cw, ch := crop.Dx()*scale, crop.Dy()*scale
	const labelH = 20
	const pad = 8
	const labelW = 150
	const header = 46
	cols := []struct {
		label string
		dir   gfx.FacingDir
		hair  string
	}{
		{"FRONT - HAIR", gfx.DirDown, "short_spiky"},
		{"SIDE - HAIR", gfx.DirRight, "short_spiky"},
		{"FRONT - BALD", gfx.DirDown, "bald"},
		{"SIDE - BALD", gfx.DirRight, "bald"},
	}
	rows := append(append([]string{}, hats...), "BALD NO HAT")
	W := pad + labelW + len(cols)*(cw+pad) + pad
	H := pad + header + len(rows)*(ch+labelH+pad) + pad
	dst := image.NewNRGBA(image.Rect(0, 0, W, H))
	fill(dst, dst.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
	drawText(dst, *phase+" HAT SHADOW - HEAD ZOOM 240PX (HAIR + BALD, FRONT + SIDE)", pad, pad, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
	for c, col := range cols {
		x := pad + labelW + c*(cw+pad)
		fill(dst, image.Rect(x, pad+header-18, x+cw, pad+header-3), color.NRGBA{0x33, 0x2c, 0x3d, 0xff})
		drawText(dst, col.label, x+4, pad+header-14, 1, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
	}
	for r, hat := range rows {
		y := pad + header + r*(ch+labelH+pad)
		fill(dst, image.Rect(pad, y, pad+labelW-8, y+ch), color.NRGBA{0x25, 0x20, 0x2c, 0xff})
		drawText(dst, hat, pad+6, y+ch/2-10, 2, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
		for c, col := range cols {
			x := pad + labelW + c*(cw+pad)
			checker(dst, image.Rect(x, y, x+cw, y+ch), 16)
			hatID := hat
			hair := col.hair
			if hat == "BALD NO HAT" {
				hatID = ""
				hair = "bald"
			}
			im := render(specFor(hatID, hair), col.dir)
			for sy := 0; sy < ch; sy++ {
				for sx := 0; sx < cw; sx++ {
					sxc := crop.Min.X + sx/scale
					syc := crop.Min.Y + sy/scale
					if !image.Pt(sxc, syc).In(im.Bounds()) {
						continue
					}
					px := im.NRGBAAt(sxc, syc)
					if px.A == 0 {
						continue
					}
					dx, dy := x+sx, y+sy
					if px.A == 255 {
						dst.SetNRGBA(dx, dy, px)
					} else {
						d := dst.NRGBAAt(dx, dy)
						a := int(px.A)
						inv := 255 - a
						dst.SetNRGBA(dx, dy, color.NRGBA{
							R: uint8((int(px.R)*a + int(d.R)*inv) / 255),
							G: uint8((int(px.G)*a + int(d.G)*inv) / 255),
							B: uint8((int(px.B)*a + int(d.B)*inv) / 255),
							A: uint8(min(255, a+int(d.A)*inv/255)),
						})
					}
				}
			}
		}
	}
	savePNG(filepath.Join(*outDir, *phase+"_hats_240.png"), dst)

	// Summary table of contact-shadow pixel counts.
	type row struct {
		hat                 string
		frontHair, sideHair int
		frontBald, sideBald int
	}
	var dataRows []row
	total := 0
	for _, h := range hats {
		r := row{hat: h}
		r.frontHair = countShadow(h, "short_spiky", gfx.DirDown)
		r.sideHair = countShadow(h, "short_spiky", gfx.DirRight)
		r.frontBald = countShadow(h, "bald", gfx.DirDown)
		r.sideBald = countShadow(h, "bald", gfx.DirRight)
		total += r.frontHair + r.sideHair + r.frontBald + r.sideBald
		dataRows = append(dataRows, r)
	}
	sW, sH := 900, 420
	sum := image.NewNRGBA(image.Rect(0, 0, sW, sH))
	fill(sum, sum.Bounds(), color.NRGBA{0x1d, 0x1a, 0x22, 0xff})
	drawText(sum, *phase+" SUMMARY - CONTACT-SHADOW PIXELS BELOW BRIM (WANT 0)", 20, 18, 2, color.NRGBA{0xf0, 0xe4, 0xc8, 0xff})
	colX := []int{20, 260, 400, 540, 680}
	headers := []string{"HAT", "FRONT HAIR", "SIDE HAIR", "FRONT BALD", "SIDE BALD"}
	for i, h := range headers {
		drawText(sum, h, colX[i], 62, 2, color.NRGBA{0x9f, 0xd8, 0xff, 0xff})
	}
	for i, r := range dataRows {
		y := 100 + i*34
		drawText(sum, r.hat, colX[0], y, 2, color.NRGBA{0xff, 0xe0, 0x90, 0xff})
		vals := []int{r.frontHair, r.sideHair, r.frontBald, r.sideBald}
		for j, v := range vals {
			col := color.NRGBA{0x7f, 0xe0, 0x8f, 0xff}
			if v > 0 {
				col = color.NRGBA{0xff, 0x6f, 0x6f, 0xff}
			}
			drawText(sum, fmt.Sprintf("%d", v), colX[j+1], y, 2, col)
		}
	}
	status := "PASS - NO HAT CAST SHADOW (TOTAL 0)"
	scol := color.NRGBA{0x7f, 0xe0, 0x8f, 0xff}
	if total > 0 {
		status = fmt.Sprintf("FAIL - %d SHADOW PIXELS FOUND", total)
		scol = color.NRGBA{0xff, 0x6f, 0x6f, 0xff}
	}
	drawText(sum, status, 20, 370, 2, scol)
	savePNG(filepath.Join(*outDir, *phase+"_summary.png"), sum)
	fmt.Printf("%s total contact-shadow pixels = %d\n", *phase, total)
}
