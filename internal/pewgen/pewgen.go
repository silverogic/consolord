// Package pewgen derives the layered chapel pew back-view sprites from the
// existing front-view chapel_pew.png prototype.
//
// The chapel benches face the altar (up on screen), so seated characters show
// their back to the camera. The bench is split into two registered 128x75
// layers sharing the same baseline/canvas as the original art:
//
//   - chapel_pew_up_back: seat surface and far armrest ends (drawn behind the
//     seated character, layer -1)
//   - chapel_pew_up_front: rear backrest panel and legs (drawn in front of the
//     seated character's lower body, layer +1)
//
// Both layers use only pixels copied from the committed chapel_pew.png (band
// moves + a deterministic vertical stretch of the seat top band), keeping the
// wood palette and pixel texture identical to the rest of the chapel set.
package pewgen

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

const (
	PewCanvasW = 128
	PewCanvasH = 75
)

// Asset is one derived layered pew PNG.
type Asset struct {
	Name string
	Img  *image.RGBA
}

// LayeredPewAssets splits src (the 128x75 front-view chapel_pew.png) into the
// back/front layers for an up-facing (altar-facing) bench.
func LayeredPewAssets(src *image.RGBA) (back, front *image.RGBA) {
	if src == nil {
		src = image.NewRGBA(image.Rect(0, 0, PewCanvasW, PewCanvasH))
	}
	back = image.NewRGBA(image.Rect(0, 0, PewCanvasW, PewCanvasH))
	front = image.NewRGBA(image.Rect(0, 0, PewCanvasW, PewCanvasH))

	// Front layer: backrest rear panel (source rows 10..39, 30 rows) kept at
	// its original proportions and lowered so its top sits ~24 HD px above the
	// baseline (upper torso/head of a seated character stay visible above it),
	// with a 2px plinth strip reaching the ground baseline.
	copyRows(front, src, 10, 39, 43, 30)
	copyRows(front, src, 56, 59, 73, 2)

	// Back layer: far armrest post tops (rows 0..9) peeking over the ends of
	// the bench, and a thin seat-top lip (rows 40..46) just above the backrest
	// top. Kept low so seated backs/torsos read clearly above the rear panel
	// instead of a second board sitting behind their shoulders.
	copyRows(back, src, 0, 9, 26, 10)
	copyRows(back, src, 40, 46, 36, 8)

	// The backrest top edge casts a 2px shadow onto the seat lip behind it.
	for _, y := range []int{41, 42} {
		for x := back.Bounds().Min.X; x < back.Bounds().Max.X; x++ {
			if c := back.RGBAAt(x, y); c.A > 0 {
				back.SetRGBA(x, y, shade(c, 0.62))
			}
		}
	}
	return back, front
}

// AssetList returns the committed asset names and images in stable order.
func AssetList(src *image.RGBA) []Asset {
	back, front := LayeredPewAssets(src)
	return []Asset{
		{Name: "chapel_pew_up_back", Img: back},
		{Name: "chapel_pew_up_front", Img: front},
	}
}

// DecodePNG decodes a PNG into a premultiplied RGBA canvas anchored at (0,0).
func DecodePNG(raw []byte) (*image.RGBA, error) {
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	out := image.NewRGBA(im.Bounds())
	draw.Draw(out, out.Bounds(), im, im.Bounds().Min, draw.Src)
	return out, nil
}

// EncodePNG encodes an image deterministically as PNG bytes.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// copyRows copies source rows sy0..sy1 (inclusive) into dst rows dy..dy+outH-1
// using nearest-row sampling (uniform when outH == sy1-sy0+1) and clones the
// full canvas width.
func copyRows(dst, src *image.RGBA, sy0, sy1, dy, outH int) {
	if sy1 < sy0 || outH <= 0 {
		return
	}
	for i := 0; i < outH; i++ {
		sy := sy0 + (i*(sy1-sy0))/(outH-1)
		if outH == 1 {
			sy = sy0
		}
		ty := dy + i
		if ty < dst.Bounds().Min.Y || ty >= dst.Bounds().Max.Y || sy < src.Bounds().Min.Y || sy >= src.Bounds().Max.Y {
			continue
		}
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			sx := src.Bounds().Min.X + (x - dst.Bounds().Min.X)
			if sx < src.Bounds().Min.X || sx >= src.Bounds().Max.X {
				continue
			}
			if c := src.RGBAAt(sx, sy); c.A > 0 {
				dst.SetRGBA(x, ty, c)
			}
		}
	}
}

func shade(c color.RGBA, f float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(c.R) * f),
		G: uint8(float64(c.G) * f),
		B: uint8(float64(c.B) * f),
		A: c.A,
	}
}
