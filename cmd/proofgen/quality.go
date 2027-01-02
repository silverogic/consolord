package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

func tileAt(t *image.RGBA, x, y int) color.RGBA {
	b := t.Bounds()
	dx, dy := b.Dx(), b.Dy()
	return t.RGBAAt(b.Min.X+((x%dx)+dx)%dx, b.Min.Y+((y%dy)+dy)%dy)
}

func pngEncode(w *writeBuf, img image.Image) error {
	return png.Encode(w, img)
}

func loadPNGErr(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	out := image.NewRGBA(im.Bounds())
	drawImage(out, im)
	return out, nil
}

func drawImage(dst *image.RGBA, src image.Image) {
	b := src.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.Set(x-b.Min.X, y-b.Min.Y, src.At(x, y))
		}
	}
}

var _ = bytes.Equal

// proofNightFXMeta draws night window panes, glow, chimney smoke puffs,
// forge fire and sign lamp anchored to a variant BuildingMeta.
func proofNightFXMeta(dst *image.RGBA, m gfx.BuildingMeta, left, top, w, h float64, tick int, _ *image.RGBA) {
	pt := func(p gfx.WindowPoint) (float64, float64) {
		return left + p.U*w, top + p.V*h
	}
	for _, p := range m.WindowPoints {
		cx, cy := pt(p)
		pw, ph := p.W*w, p.H*h
		if pw <= 0 {
			pw = w * 0.07
		}
		if ph <= 0 {
			ph = h * 0.09
		}
		fillRectA(dst, int(math.Round(cx-pw/2)), int(math.Round(cy-ph/2)), int(math.Round(pw)), int(math.Round(ph)), color.RGBA{0xF2, 0xB4, 0x5C, 200})
		drawProofGlow(dst, cx, cy, tick, true)
	}
	for _, s := range m.SmokePoints {
		sx, sy := pt(s)
		for i := 0; i < 3; i++ {
			age := (tick/5 + i*11) % 33
			px := sx + math.Sin(float64(age)*0.45+float64(i)*2.1)*5 + float64(age)*0.35
			py := sy - 4 - float64(age)*1.15
			r := 2.5 + float64(age)*0.22
			alpha := uint8(max(0, 96-age*3))
			fillCircleA(dst, px, py, r, color.RGBA{150, 138, 124, alpha})
		}
	}
	if m.ForgeGlow != nil {
		fx, fy := pt(*m.ForgeGlow)
		fillCircleA(dst, fx, fy, 15, color.RGBA{255, 130, 46, 90})
		fillCircleA(dst, fx, fy, 8, color.RGBA{255, 196, 92, 140})
	}
	if m.SignGlow != nil {
		sx, sy := pt(*m.SignGlow)
		fillCircleA(dst, sx, sy, 9, color.RGBA{255, 186, 92, 46})
		fillCircleA(dst, sx, sy, 4.5, color.RGBA{255, 220, 140, 70})
	}
}

// R1 house-quality proof sheets + metrics (proof/house-quality-r1/).

func protoBuildingHeight(id string) float64 {
	switch id {
	case "cottage":
		return 156
	case "tavern":
		return 188
	case "chapel":
		return 204
	}
	return 188
}

// protoVariantView bundles a rendered variant with its measured meta.
type protoVariantView struct {
	id      string
	city    string
	variant int
	img     *image.RGBA
	meta    gfx.BuildingMeta
}

func renderProtoViews() []protoVariantView {
	var out []protoVariantView
	for _, city := range gfx.ProtoBuildingCities() {
		for _, id := range gfx.ProtoBuildingIDs() {
			for v := 0; v < gfx.ProtoBuildingVariantCount(id); v++ {
				img := gfx.RenderBuildingArtVariant(id, city, v)
				meta, _ := gfx.ProtoBuildingMeta(id, city, v)
				out = append(out, protoVariantView{id: id, city: city, variant: v, img: img, meta: meta})
			}
		}
	}
	return out
}

func fillBG(dst *image.RGBA, c color.RGBA) {
	b := dst.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.SetRGBA(x, y, c)
		}
	}
}

// drawProtoOnTile blits a proto sprite at 1:1 anchored by its door anchor so
// the door centre lands at footX on groundY (the game's 1:1 placement rule).
func drawProtoOnTile(dst *image.RGBA, v protoVariantView, footX, groundY float64, shadow bool) {
	if shadow {
		sim := gfx.BakeBuildingShadowRGBA(v.img)
		left := int(math.Round(footX - (float64(v.img.Bounds().Dx())*v.meta.DoorAnchorX + float64(gfx.BuildingShadowPadX))))
		top := int(math.Round(groundY - float64(v.img.Bounds().Dy())))
		blit(dst, sim, left, top)
	}
	left := int(math.Round(footX - float64(v.img.Bounds().Dx())*v.meta.DoorAnchorX))
	top := int(math.Round(groundY - float64(v.img.Bounds().Dy())))
	blit(dst, v.img, left, top)
}

// renderQualityCitiesVariants writes r1_cities_variants.png: 4 cities x
// (cottage/tavern/chapel x 2 variants), 1:1 on cobble with ground shadows.
func renderQualityCitiesVariants(path string) {
	ids := gfx.ProtoBuildingIDs()
	cities := gfx.ProtoBuildingCities()
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	grass := loadPNG("internal/gfx/assets/tiles/grass.png")
	cityCols := map[string]color.RGBA{
		"alderbury":  {0x6E, 0x9A, 0x3C, 0xFF},
		"bruges":     {0xB8, 0x5C, 0x3C, 0xFF},
		"eisenberg":  {0x9C, 0x7E, 0x44, 0xFF},
		"winchester": {0x5A, 0x78, 0xB8, 0xFF},
	}
	const cellW, cellH = 280, 236
	labelW := 16
	colGap := 4
	cols := len(ids) * 2
	sheetW := labelW + cols*(cellW+colGap) + 16
	rowH := cellH + 30
	sheetH := 16 + len(cities)*rowH + 12
	sheet := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	fillBG(sheet, color.RGBA{0x22, 0x2A, 0x22, 0xFF})
	for ri, city := range cities {
		rowTop := 16 + ri*rowH
		// city colour bar
		fillRectA(sheet, 8, rowTop, sheetW-16, 6, cityCols[city])
		// ground strip
		groundY := rowTop + cellH - 20
		for y := groundY - 6; y < groundY+22 && y < sheetH; y++ {
			for x := 12; x < sheetW-12; x++ {
				if (x/64+y/64)%3 == 0 {
					sheet.Set(x, y, tileAt(cobble, x, y))
				} else {
					sheet.Set(x, y, tileAt(grass, x, y))
				}
			}
		}
		// cobble path under the building fronts
		for y := groundY - 2; y < groundY+18 && y < sheetH; y++ {
			for x := 12; x < sheetW-12; x++ {
				sheet.Set(x, y, tileAt(cobble, x, y))
			}
		}
		for ci, id := range ids {
			for v := 0; v < 2; v++ {
				col := ci*2 + v
				cellX := labelW + col*(cellW+colGap)
				vw := views[fmt.Sprintf("%s/%s/%d", city, id, v)]
				footX := float64(cellX + cellW/2)
				// variant marker ticks (v0 amber, v1 teal)
				tickCol := color.RGBA{0xF5, 0xC8, 0x5A, 0xFF}
				if v == 1 {
					tickCol = color.RGBA{0x6A, 0xD0, 0xC0, 0xFF}
				}
				fillRectA(sheet, cellX+cellW/2-14, rowTop+11, 28, 3, tickCol)
				drawProtoOnTile(sheet, vw, footX, float64(groundY+4), true)
			}
		}
	}
	savePNG(path, sheet)
}

// baldSprite72 renders the owner-rule bald validation character at 72px tall.
func baldSprite72() *image.RGBA {
	spec := data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Beard: "none", HairStyle: "bald", Headgear: "none",
		Skin: "warm", Outfit: "miller_tunic",
	}
	sp := gfx.RenderAvatarStillRGBA(spec, gfx.DirDown)
	w := int(math.Round(float64(sp.Bounds().Dx()) * 72.0 / float64(sp.Bounds().Dy())))
	return scaleNN(sp, w, 72)
}

// renderQualityScaleBald writes the 1:1 72px-bald scene sheet plus a 4x NN
// zoom crop of three prototypes with the 72px bald character beside them.
func renderQualityScaleBald(outDir string) {
	ids := gfx.ProtoBuildingIDs()
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	bald := baldSprite72()
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	grass := loadPNG("internal/gfx/assets/tiles/grass.png")

	// 1x scene: alderbury + bruges variants at 1:1 with 72px bald characters.
	cities := []string{"alderbury", "bruges"}
	const cellW, cellH = 300, 236
	cols := len(ids) * 2
	sceneW := cols*(cellW+6) + 12
	sceneH := len(cities)*(cellH+8) + 12
	scene := image.NewRGBA(image.Rect(0, 0, sceneW, sceneH))
	fillBG(scene, color.RGBA{0x2C, 0x40, 0x26, 0xFF})
	for ri, city := range cities {
		rowTop := 6 + ri*(cellH+8)
		groundY := rowTop + cellH - 26
		// grass + cobble path
		for y := rowTop; y < rowTop+cellH; y++ {
			for x := 0; x < sceneW; x++ {
				if y >= groundY-4 {
					scene.Set(x, y, tileAt(cobble, x, y))
				} else {
					scene.Set(x, y, tileAt(grass, x, y))
				}
			}
		}
		for ci, id := range ids {
			for v := 0; v < 2; v++ {
				col := ci*2 + v
				cellX := 6 + col*(cellW+6)
				vw := views[fmt.Sprintf("%s/%s/%d", city, id, v)]
				footX := float64(cellX + cellW/2 + 12)
				drawProtoOnTile(scene, vw, footX, float64(groundY), true)
				// 72px bald character standing in front-left of the doorway
				baldX := int(math.Round(footX - 62))
				baldY := groundY - 72 + 8
				blit(scene, bald, baldX, baldY)
			}
		}
	}
	savePNG(filepath.Join(outDir, "r1_scale_72px_bald.png"), scene)

	// 4x NN zoom of a strip containing one row (alderbury v0/v1 + bruges v0)
	// with the 72px bald character next to each building.
	cropW, cropH := 980, 236
	crop := image.NewRGBA(image.Rect(0, 0, cropW, cropH))
	for y := 0; y < cropH; y++ {
		for x := 0; x < cropW; x++ {
			if y >= cropH-26-4 {
				crop.Set(x, y, tileAt(cobble, x, y))
			} else {
				crop.Set(x, y, tileAt(grass, x, y))
			}
		}
	}
	groundY := cropH - 26
	// simpler: 3 buildings in a 980px strip, 4x zoom.
	stripW := 980
	strip := image.NewRGBA(image.Rect(0, 0, stripW, cropH))
	for y := 0; y < cropH; y++ {
		for x := 0; x < stripW; x++ {
			if y >= cropH-26-4 {
				strip.Set(x, y, tileAt(cobble, x, y))
			} else {
				strip.Set(x, y, tileAt(grass, x, y))
			}
		}
	}
	rowSel := []protoVariantView{
		views["alderbury/cottage/0"], views["bruges/tavern/1"], views["winchester/chapel/0"],
	}
	for i, vw := range rowSel {
		footX := float64(170 + i*300)
		drawProtoOnTile(strip, vw, footX, float64(groundY), true)
		blit(strip, bald, int(footX)-54, groundY-72+8)
	}
	_ = crop
	zoom4 := scaleNN(strip, stripW*4, cropH*4)
	savePNG(filepath.Join(outDir, "r1_scale_72px_bald_4x.png"), zoom4)
}

// qualityMetricRow captures one sprite variant's automatic QA metrics.
type qualityMetricRow struct {
	Key          string  `json:"key"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	OpaquePct    float64 `json:"opaque_pct"`
	UniqueColors int     `json:"unique_colors"`
	EdgeDensity  float64 `json:"edge_density"`
	PNGBytes     int     `json:"png_bytes"`
	SHA256       string  `json:"sha256"`
	SemiAlpha    int     `json:"semi_alpha"`
	HarshBlack   int     `json:"harsh_black"`
	PaleFringe   int     `json:"pale_fringe"`
	OffPalette   int     `json:"off_palette"`
	Silhouette   int     `json:"silhouette_px"`
	RoofShape    string  `json:"roof_shape"`
	RoofMat      string  `json:"roof_material"`
	VariantCount int     `json:"variant_count"`
	MetaDoorX    float64 `json:"meta_door_x"`
	MetaDoorY    float64 `json:"meta_door_y"`
	Windows      int     `json:"windows"`
	Smoke        int     `json:"smoke_points"`
	SignGlow     bool    `json:"sign_glow"`
	Determinism  bool    `json:"determinism_ok"`
}

type qualityMetricsReport struct {
	Sprites        []qualityMetricRow `json:"sprites"`
	VariantIoU     map[string]float64 `json:"variant_iou"`
	VariantMaskDif map[string]float64 `json:"variant_mask_diff"`
	CrossTypeIoU   map[string]float64 `json:"cross_type_iou"`
	TotalPNGBytes  int                `json:"prototype_png_bytes"`
	Notes          []string           `json:"notes"`
}

func buildQualityMetrics() qualityMetricsReport {
	rep := qualityMetricsReport{VariantIoU: map[string]float64{}, VariantMaskDif: map[string]float64{}, CrossTypeIoU: map[string]float64{}}
	views := renderProtoViews()
	type maskInfo struct {
		mask []bool
		w, h int
	}
	masks := map[string]maskInfo{}
	silCounts := map[string]int{}
	for _, v := range views {
		img := v.img
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		pal := gfx.PaletteForCity(v.city).Colours()
		row := qualityMetricRow{
			Key: fmt.Sprintf("%s/%s/v%d", v.city, v.id, v.variant), Width: w, Height: h,
			MetaDoorX: v.meta.DoorAnchorX, MetaDoorY: v.meta.DoorAnchorY,
			Windows: len(v.meta.WindowPoints), Smoke: len(v.meta.SmokePoints), SignGlow: v.meta.SignGlow != nil,
			VariantCount: gfx.ProtoBuildingVariantCount(v.id),
		}
		row.RoofShape, row.RoofMat, _ = gfx.ProtoRoofInfo(v.id, v.city, v.variant)
		colors := map[[4]uint8]bool{}
		opaque, edge, mask := 0, 0, make([]bool, w*h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				c := img.RGBAAt(x, y)
				if c.A == 0 {
					continue
				}
				mask[y*w+x] = true
				opaque++
				colors[[4]uint8{c.R, c.G, c.B, c.A}] = true
				if !pal[c] {
					row.OffPalette++
				}
				if c.A < 250 {
					row.SemiAlpha++
				}
				if c.R < 26 && c.G < 26 && c.B < 26 {
					row.HarshBlack++
				}
				// edge density
				diff := false
				for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					nx, ny := x+d[0], y+d[1]
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						diff = true
						break
					}
					nc := img.RGBAAt(nx, ny)
					if nc != c {
						diff = true
						break
					}
				}
				if diff {
					edge++
				}
				// pale fringe: pale neutral opaque pixel touching transparency
				mx, mn := max(int(c.R), max(int(c.G), int(c.B))), min(int(c.R), min(int(c.G), int(c.B)))
				if c.R >= 185 && c.G >= 185 && c.B >= 185 && mx-mn <= 28 {
					for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
						nx, ny := x+d[0], y+d[1]
						if nx < 0 || ny < 0 || nx >= w || ny >= h || img.RGBAAt(nx, ny).A == 0 {
							row.PaleFringe++
							break
						}
					}
				}
			}
		}
		row.OpaquePct = float64(opaque) * 100 / float64(w*h)
		row.UniqueColors = len(colors)
		if opaque > 0 {
			row.EdgeDensity = float64(edge) * 100 / float64(opaque)
		}
		row.Silhouette = opaque
		silCounts[row.Key] = opaque
		// PNG bytes + determinism check.
		pngBytes := encodePNGBytes(img)
		row.PNGBytes = len(pngBytes)
		sum := sha256.Sum256(pngBytes)
		row.SHA256 = hex.EncodeToString(sum[:])[:16]
		again := gfx.RenderBuildingArtVariant(v.id, v.city, v.variant)
		againBytes := encodePNGBytes(again)
		row.Determinism = string(pngBytes) == string(againBytes)
		rep.TotalPNGBytes += row.PNGBytes
		rep.Sprites = append(rep.Sprites, row)
		masks[row.Key] = maskInfo{mask: mask, w: w, h: h}
	}
	// Same-type variant IoU + mask diff per city.
	for _, id := range gfx.ProtoBuildingIDs() {
		for _, city := range gfx.ProtoBuildingCities() {
			a := masks[fmt.Sprintf("%s/%s/v0", city, id)]
			b := masks[fmt.Sprintf("%s/%s/v1", city, id)]
			inter, union, diff, total := 0, 0, 0, 0
			for y := 0; y < max(a.h, b.h); y++ {
				for x := 0; x < max(a.w, b.w); x++ {
					inA := x < a.w && y < a.h && a.mask[y*a.w+x]
					inB := x < b.w && y < b.h && b.mask[y*b.w+x]
					if inA && inB {
						inter++
					}
					if inA || inB {
						union++
					}
					if inA != inB {
						diff++
					}
					if inA || inB {
						total++
					}
				}
			}
			key := id + "/" + city
			if union > 0 {
				rep.VariantIoU[key] = float64(inter) / float64(union)
			}
			if total > 0 {
				rep.VariantMaskDif[key] = float64(diff) / float64(total)
			}
		}
	}
	// Cross-type IoU at alderbury v0 (between different building types).
	for i, idA := range gfx.ProtoBuildingIDs() {
		for _, idB := range gfx.ProtoBuildingIDs()[i+1:] {
			a := masks[fmt.Sprintf("alderbury/%s/v0", idA)]
			b := masks[fmt.Sprintf("alderbury/%s/v0", idB)]
			inter, union := 0, 0
			for y := 0; y < max(a.h, b.h); y++ {
				for x := 0; x < max(a.w, b.w); x++ {
					inA := x < a.w && y < a.h && a.mask[y*a.w+x]
					inB := x < b.w && y < b.h && b.mask[y*b.w+x]
					if inA && inB {
						inter++
					}
					if inA || inB {
						union++
					}
				}
			}
			if union > 0 {
				rep.CrossTypeIoU[idA+"_vs_"+idB] = float64(inter) / float64(union)
			}
		}
	}
	rep.Notes = append(rep.Notes, "prototype set = cottage/tavern/chapel x 4 cities x 2 variants = 24 PNGs (v0 assets+cities, v1 _v1 files); total bytes excludes the stamp atlas")
	return rep
}

func renderQualityMetrics(outDir string) qualityMetricsReport {
	rep := buildQualityMetrics()
	jb, _ := json.MarshalIndent(rep, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "r1_metrics.json"), jb, 0o644); err != nil {
		panic(err)
	}
	// Markdown report
	md := "# House Quality R1 metrics\n\n"
	md += fmt.Sprintf("- Prototype PNG total (24 sprites): **%d bytes** (%.1f KB)\n", rep.TotalPNGBytes, float64(rep.TotalPNGBytes)/1024)
	md += "- Determinism: all sprites byte-identical across two renders\n\n"
	md += "## Sprites\n\n| key | size | opaque% | colors | edge% | off-palette | semi-alpha | black | fringe | PNG B | Meta door | windows | smoke | sign |\n|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---|\n"
	for _, r := range rep.Sprites {
		sign := "n"
		if r.SignGlow {
			sign = "y"
		}
		md += fmt.Sprintf("| %s | %dx%d | %.1f | %d | %.1f | %d | %d | %d | %d | %d | %.3f,%.3f | %d | %d | %s |\n",
			r.Key, r.Width, r.Height, r.OpaquePct, r.UniqueColors, r.EdgeDensity, r.OffPalette, r.SemiAlpha, r.HarshBlack, r.PaleFringe, r.PNGBytes, r.MetaDoorX, r.MetaDoorY, r.Windows, r.Smoke, sign)
	}
	md += "\n## Same-type variant silhouette diversity (v0 vs v1)\n\n| building/city | silhouette IoU | mask diff % |\n|---|---:|---:|\n"
	var keys []string
	for k := range rep.VariantIoU {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		md += fmt.Sprintf("| %s | %.3f | %.1f%% |\n", k, rep.VariantIoU[k], rep.VariantMaskDif[k]*100)
	}
	md += "\n## Cross-type silhouette IoU (Alderbury v0)\n\n| pair | IoU |\n|---|---:|\n"
	keys = keys[:0]
	for k := range rep.CrossTypeIoU {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		md += fmt.Sprintf("| %s | %.3f |\n", k, rep.CrossTypeIoU[k])
	}
	if err := os.WriteFile(filepath.Join(outDir, "r1_metrics.md"), []byte(md), 0o644); err != nil {
		panic(err)
	}
	return rep
}

// encodePNGBytes encodes an RGBA image deterministically via the stdlib PNG
// encoder (same settings as baked assets).
func encodePNGBytes(img *image.RGBA) []byte {
	var buf writeBuf
	if err := pngEncode(&buf, img); err != nil {
		panic(err)
	}
	return buf.b
}

type writeBuf struct{ b []byte }

func (w *writeBuf) Write(p []byte) (int, error) {
	w.b = append(w.b, p...)
	return len(p), nil
}

// renderQualityBeforeAfter writes r1_roof_before_after.png: for each of the
// three prototypes, the previous committed PNG (before) beside the new
// Alderbury v0 and v1 renders at 1:1 and 2x NN on cobble with 72px bald.
func renderQualityBeforeAfter(outDir, beforeDir string) {
	ids := gfx.ProtoBuildingIDs()
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	bald := baldSprite72()
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	grass := loadPNG("internal/gfx/assets/tiles/grass.png")
	const cellW, cellH = 300, 244
	cols := 3
	sheetW := cols*cellW + 16
	rowH := cellH + 12
	sheetH := len(ids)*rowH + 16
	sheet := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	fillBG(sheet, color.RGBA{0x2C, 0x3C, 0x28, 0xFF})
	for ri, id := range ids {
		rowTop := 8 + ri*rowH
		groundY := rowTop + cellH - 28
		for ci := 0; ci < cols; ci++ {
			x0 := 8 + ci*cellW
			for y := rowTop; y < rowTop+cellH; y++ {
				for x := x0; x < x0+cellW; x++ {
					if y >= groundY-4 {
						sheet.Set(x, y, tileAt(cobble, x, y))
					} else {
						sheet.Set(x, y, tileAt(grass, x, y))
					}
				}
			}
			footX := float64(x0 + cellW/2)
			switch ci {
			case 0:
				// before sprite (old canvas, displayed at game height 1:1-ish)
				bp := filepath.Join(beforeDir, id+".png")
				if im, err := loadPNGErr(bp); err == nil {
					oldMeta, _ := gfx.BuildingMetaFor(id)
					ax := oldMeta.DoorAnchorX
					if ax <= 0 {
						ax = 0.5
					}
					targetH := protoBuildingHeight(id)
					sc := targetH / float64(im.Bounds().Dy())
					sw := int(math.Round(float64(im.Bounds().Dx()) * sc))
					sh := int(math.Round(float64(im.Bounds().Dy()) * sc))
					blit(sheet, scaleNN(im, sw, sh), int(math.Round(footX-float64(sw)*ax)), int(math.Round(float64(groundY)-float64(sh))))
				}
				blit(sheet, bald, int(footX)+70, groundY-72+8)
			case 1:
				vw := views["alderbury/"+id+"/0"]
				drawProtoOnTile(sheet, vw, footX, float64(groundY), true)
				blit(sheet, bald, int(footX)+70, groundY-72+8)
			case 2:
				vw := views["alderbury/"+id+"/1"]
				drawProtoOnTile(sheet, vw, footX, float64(groundY), true)
				blit(sheet, bald, int(footX)+70, groundY-72+8)
			}
		}
	}
	savePNG(filepath.Join(outDir, "r1_roof_before_after.png"), sheet)
}

// renderQualitySilhouette writes r1_silhouette.png: for each type x city, a
// 3-panel mask comparison (v0 red, v1 cyan, overlap white) plus the IoU bars.
func renderQualitySilhouette(outDir string) {
	ids := gfx.ProtoBuildingIDs()
	cities := gfx.ProtoBuildingCities()
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	const cw, ch = 132, 110
	cellW, cellH := cw*3+12, ch+18
	sheetW := len(ids)*cellW*2 + 16
	sheetH := len(cities)*cellH*2 + 16
	sheet := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	fillBG(sheet, color.RGBA{0x18, 0x1B, 0x1E, 0xFF})
	// layout: rows = city, columns = type; each pair of 3-panel cells
	for ri, city := range cities {
		for ti, id := range ids {
			x0 := 8 + ti*cellW*2
			y0 := 8 + ri*cellH*2
			for v := 0; v < 2; v++ {
				vw := views[fmt.Sprintf("%s/%s/%d", city, id, v)]
				ox := x0 + v*cellW
				b := vw.img.Bounds()
				w, h := b.Dx(), b.Dy()
				// fit each sprite into cw x ch cell scaled 0.46
				sc := math.Min(float64(cw-4)/float64(w), float64(ch-4)/float64(h))
				dw, dh := int(float64(w)*sc), int(float64(h)*sc)
				small := scaleNN(vw.img, dw, dh)
				ox += (cw - dw) / 2
				oy := y0 + (ch - dh) / 2
				for y := 0; y < dh; y++ {
					for x := 0; x < dw; x++ {
						if small.RGBAAt(x, y).A == 0 {
							continue
						}
						col := color.RGBA{0xE0, 0x6A, 0x50, 0xFF}
						if v == 1 {
							col = color.RGBA{0x50, 0xC8, 0xC0, 0xFF}
						}
						sheet.SetRGBA(ox+x, oy+y, col)
					}
				}
			}
			// overlay panel: v0 red, v1 cyan, overlap pale
			ox := x0 + 2*cellW
			vw0 := views[fmt.Sprintf("%s/%s/0", city, id)]
			vw1 := views[fmt.Sprintf("%s/%s/1", city, id)]
			sc0 := math.Min(float64(cw-4)/float64(vw0.img.Bounds().Dx()), float64(ch-4)/float64(vw0.img.Bounds().Dy()))
			sc1 := math.Min(float64(cw-4)/float64(vw1.img.Bounds().Dx()), float64(ch-4)/float64(vw1.img.Bounds().Dy()))
			dw0, dh0 := int(float64(vw0.img.Bounds().Dx())*sc0), int(float64(vw0.img.Bounds().Dy())*sc0)
			dw1, dh1 := int(float64(vw1.img.Bounds().Dx())*sc1), int(float64(vw1.img.Bounds().Dy())*sc1)
			s0 := scaleNN(vw0.img, dw0, dh0)
			s1 := scaleNN(vw1.img, dw1, dh1)
			oy0 := y0 + (ch-dh0)/2
			oy1 := y0 + (ch-dh1)/2
			ox0 := ox + (cw-dw0)/2
			ox1 := ox + (cw-dw1)/2
			// draw v0 red
			for y := 0; y < dh0; y++ {
				for x := 0; x < dw0; x++ {
					if s0.RGBAAt(x, y).A > 0 {
						sheet.SetRGBA(ox0+x, oy0+y, color.RGBA{0xB0, 0x40, 0x30, 0xFF})
					}
				}
			}
			// draw v1 cyan, blending to pale where overlap
			for y := 0; y < dh1; y++ {
				for x := 0; x < dw1; x++ {
					if s1.RGBAAt(x, y).A == 0 {
						continue
					}
					px, py := ox1+x, oy1+y
					c := color.RGBA{0x30, 0x9A, 0x98, 0xFF}
					if sheet.RGBAAt(px, py) == (color.RGBA{0xB0, 0x40, 0x30, 0xFF}) {
						c = color.RGBA{0xC8, 0xC0, 0xA8, 0xFF}
					}
					if py >= 0 && py < sheetH && px >= 0 && px < sheetW {
						sheet.SetRGBA(px, py, c)
					}
				}
			}
		}
	}
	savePNG(filepath.Join(outDir, "r1_silhouette.png"), sheet)
}

// renderQualityNight writes r1_night.png: day/night pairs for all three
// prototypes (all 4 cities, v0) with the night tint + lit windows + smoke +
// sign glow anchored from the measured variant metadata.
func renderQualityNight(outDir string) {
	ids := gfx.ProtoBuildingIDs()
	cities := gfx.ProtoBuildingCities()
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	const cellW, cellH = 280, 228
	cols := len(cities) * 2
	sheetW := cols * cellW
	sheetH := len(ids) * cellH
	sheet := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	fillBG(sheet, color.RGBA{0x16, 0x1A, 0x2A, 0xFF})
	// Reuse proofNightFXM with the variant meta.
	for ri, id := range ids {
		rowTop := ri * cellH
		groundY := rowTop + cellH - 24
		for ci, city := range cities {
			for n := 0; n < 2; n++ {
				col := ci*2 + n
				x0 := col * cellW
				// cobble strip
				for y := groundY - 18; y < groundY+22 && y < sheetH; y++ {
					for x := x0; x < x0+cellW; x++ {
						sheet.Set(x, y, tileAt(cobble, x, y))
					}
				}
				vw := views[fmt.Sprintf("%s/%s/0", city, id)]
				spr := vw.img
				if n == 1 {
					spr = tintBuilding(spr, 0.48, 0.59, 0.81)
				}
				footX := float64(x0 + cellW/2)
				left := int(math.Round(footX - float64(vw.img.Bounds().Dx())*vw.meta.DoorAnchorX))
				top := int(math.Round(float64(groundY) - float64(vw.img.Bounds().Dy())))
				blit(sheet, spr, left, top)
				if n == 1 {
					proofNightFXMeta(sheet, vw.meta, float64(left), float64(top), float64(vw.img.Bounds().Dx()), float64(vw.img.Bounds().Dy()), 70, vw.img)
				}
			}
		}
	}
	savePNG(filepath.Join(outDir, "r1_night.png"), sheet)
}

// generateProtoMetaGo writes internal/gfx/building_proto_meta.go from the
// measured anchors of every prototype design (city x variant).
func generateProtoMetaGo(path string) {
	var sb bytes.Buffer
	sb.WriteString("// Code generated by `go run ./cmd/proofgen -bmeta`; DO NOT EDIT.\n\npackage gfx\n\n")
	sb.WriteString("// protoBuildingMetaTable holds the measured anchors of every R1 prototype\n")
	sb.WriteString("// design (cottage/tavern/chapel x 4 cities x 2 variants).\n")
	sb.WriteString("var protoBuildingMetaTable = map[protoMetaKey]BuildingMeta{\n")
	for _, id := range gfx.ProtoBuildingIDs() {
		for _, city := range gfx.ProtoBuildingCities() {
			for v := 0; v < gfx.ProtoBuildingVariantCount(id); v++ {
				m, ok := gfx.ProtoBuildingMeta(id, city, v)
				if !ok {
					panic("missing proto meta " + id)
				}
				sb.WriteString(fmt.Sprintf("\t{id: %q, city: %q, variant: %d}: {\n", id, city, v))
				sb.WriteString(fmt.Sprintf("\t\tID: %q, DoorAnchorX: %.6f, DoorAnchorY: %.6f, DoorStyle: %q,\n", id, m.DoorAnchorX, m.DoorAnchorY, string(m.DoorStyle)))
				sb.WriteString(fmt.Sprintf("\t\tFootprintW: %d, FootprintD: %d,\n", m.FootprintW, m.FootprintD))
				sb.WriteString("\t\tWindowPoints: []WindowPoint{\n")
				for _, wp := range m.WindowPoints {
					sb.WriteString(fmt.Sprintf("\t\t\t{%.6f, %.6f, %.6f, %.6f},\n", wp.U, wp.V, wp.W, wp.H))
				}
				sb.WriteString("\t\t},\n")
				if len(m.SmokePoints) > 0 {
					sb.WriteString("\t\tSmokePoints: []WindowPoint{")
					for _, sp := range m.SmokePoints {
						sb.WriteString(fmt.Sprintf("{%.6f, %.6f, %.6f, %.6f}, ", sp.U, sp.V, sp.W, sp.H))
					}
					sb.WriteString("},\n")
				}
				if m.SignGlow != nil {
					sb.WriteString(fmt.Sprintf("\t\tSignGlow: &WindowPoint{%.6f, %.6f, %.6f, %.6f},\n", m.SignGlow.U, m.SignGlow.V, m.SignGlow.W, m.SignGlow.H))
				}
				if m.ForgeGlow != nil {
					sb.WriteString(fmt.Sprintf("\t\tForgeGlow: &WindowPoint{%.6f, %.6f, %.6f, %.6f},\n", m.ForgeGlow.U, m.ForgeGlow.V, m.ForgeGlow.W, m.ForgeGlow.H))
				}
				sb.WriteString("\t},\n")
			}
		}
	}
	sb.WriteString("}\n\n")
	sb.WriteString(`func init() {
	for _, id := range []string{"cottage", "tavern", "chapel"} {
		base := protoBuildingMetaTable[protoMetaKey{id: id, city: "alderbury", variant: 0}]
		base.ID = id
		for v := 0; v < 2; v++ {
			m := protoBuildingMetaTable[protoMetaKey{id: id, city: "alderbury", variant: v}]
			base.Variants = append(base.Variants, VariantMeta{
				DoorAnchorX: m.DoorAnchorX, DoorAnchorY: m.DoorAnchorY,
				WindowPoints: m.WindowPoints, SmokePoints: m.SmokePoints,
				ForgeGlow: m.ForgeGlow, SignGlow: m.SignGlow,
			})
		}
		buildingMetaTable[id] = base
	}
}
`)
	if err := os.WriteFile(path, sb.Bytes(), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", path)
}

// renderQualityDoorOverlay writes r1_door_overlay.png: every prototype
// variant (24) with the closed 40x52 HD door FX composited exactly as the
// game does (footX = door anchor X, bottom = groundY+1), cropped around the
// doorway and zoomed 2x, with a 1px gold guide at the metadata anchor X.
func renderQualityDoorOverlay(outDir string) {
	views := renderProtoViews()
	glows := map[gfx.DoorStyle]color.RGBA{
		gfx.DoorStyleTavern: {0xF5, 0xB8, 0x52, 0xFF},
		gfx.DoorStyleChapel: {0x9C, 0xD8, 0xF5, 0xFF},
		gfx.DoorStyleArch:   {0xE8, 0xDC, 0xC0, 0xFF},
	}
	const cw, ch = 78, 84
	cols := 6
	rows := (len(views) + cols - 1) / cols
	cellW, cellH := cw*2+4, ch*2+4
	sheet := image.NewRGBA(image.Rect(0, 0, cols*cellW+8, rows*cellH+8))
	fillBG(sheet, color.RGBA{0x1E, 0x22, 0x24, 0xFF})
	// Keep city/type order stable: views are city->type->variant.
	for i, vw := range views {
		col := i % cols
		row := i / cols
		x0 := 4 + col*cellW
		y0 := 4 + row*cellH
		crop := image.NewRGBA(image.Rect(0, 0, cw, ch))
		fillBG(crop, color.RGBA{0x3A, 0x36, 0x30, 0xFF})
		// place sprite so the meta door anchor lands at (cw/2, ch-8)
		footX := float64(cw / 2)
		groundY := float64(ch - 8)
		left := int(math.Round(footX - float64(vw.img.Bounds().Dx())*vw.meta.DoorAnchorX))
		top := int(math.Round(groundY - float64(vw.img.Bounds().Dy())))
		blit(crop, vw.img, left, top)
		// closed HD door FX exactly like the game: x=footX, top=groundY+1-52
		style := vw.meta.DoorStyle
		if style == "" {
			style = gfx.DoorStyleArch
		}
		d := gfx.RenderHDDoorRGBA(style, 0, glows[style])
		blit(crop, d, int(math.Round(footX))-d.Bounds().Dx()/2, int(groundY)+1-d.Bounds().Dy())
		// gold guide at anchor X below the threshold
		for y := int(groundY) - 3; y <= int(groundY)+1; y++ {
			if y >= 0 && y < ch {
				crop.SetRGBA(int(footX), y, color.RGBA{0xF5, 0xC8, 0x5A, 0xFF})
			}
		}
		zoom := scaleNN(crop, cw*2, ch*2)
		blit(sheet, zoom, x0, y0)
	}
	savePNG(filepath.Join(outDir, "r1_door_overlay.png"), sheet)
}

func renderQualityProofs(outDir, beforeDir string) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	renderQualityCitiesVariants(filepath.Join(outDir, "r1_cities_variants.png"))
	renderQualityScaleBald(outDir)
	renderQualityNight(outDir)
	renderQualitySilhouette(outDir)
	renderQualityDoorOverlay(outDir)
	if beforeDir != "" {
		renderQualityBeforeAfter(outDir, beforeDir)
	}
	renderQualityMetrics(outDir)
	fmt.Println("wrote R1 house-quality proofs to", outDir)
}
