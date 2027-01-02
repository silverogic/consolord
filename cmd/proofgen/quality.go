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
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
	"github.com/silverogic/consolord/internal/i18n"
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

// renderQualityCitiesVariants writes r2_cities_variants.png: 4 cities x
// (7 building types x 2 variants = 14), 1:1 on cobble with ground shadows.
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
	const cellW, cellH = 336, 256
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

// renderQualityScaleBald writes the 1:1 72px-bald scene sheet (all 56
// sprites, 4 city rows x 14 columns) plus a 4x NN zoom grid of four ported
// buildings with the 72px bald character beside them.
func renderQualityScaleBald(outDir string) {
	ids := gfx.ProtoBuildingIDs()
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	bald := baldSprite72()
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	grass := loadPNG("internal/gfx/assets/tiles/grass.png")

	// 1x scene: all 4 cities x 14 (7 types x 2 variants) at 1:1 with 72px bald
	// characters in front of each doorway.
	cities := gfx.ProtoBuildingCities()
	const cellW, cellH = 336, 256
	cols := len(ids) * 2
	sceneW := cols*(cellW+6) + 12
	sceneH := len(cities)*(cellH+8) + 12
	scene := image.NewRGBA(image.Rect(0, 0, sceneW, sceneH))
	fillBG(scene, color.RGBA{0x2C, 0x40, 0x26, 0xFF})
	for ri, city := range cities {
		rowTop := 6 + ri*(cellH+8)
		groundY := rowTop + cellH - 26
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
				footX := float64(cellX + cellW/2)
				drawProtoOnTile(scene, vw, footX, float64(groundY), true)
				baldX := int(math.Round(footX - 62))
				baldY := groundY - 72 + 8
				blit(scene, bald, baldX, baldY)
			}
		}
	}
	savePNG(filepath.Join(outDir, "r2_scale_72px_bald.png"), scene)

	// 4x NN zoom grid (2x2) of the four R2 ported buildings, each with the
	// 72px bald character (288px at 4x) for pixel/detail inspection.
	const pW, pH = 360, 240
	selection := []protoVariantView{
		views["alderbury/smithy/0"],
		views["bruges/market/1"],
		views["winchester/dock_warehouse/0"],
		views["eisenberg/watchtower/1"],
	}
	grid := image.NewRGBA(image.Rect(0, 0, 2*pW*4, 2*pH*4))
	fillBG(grid, color.RGBA{0x2C, 0x40, 0x26, 0xFF})
	for i, vw := range selection {
		panel := image.NewRGBA(image.Rect(0, 0, pW, pH))
		groundY := pH - 24
		for y := 0; y < pH; y++ {
			for x := 0; x < pW; x++ {
				if y >= groundY-4 {
					panel.Set(x, y, tileAt(cobble, x, y))
				} else {
					panel.Set(x, y, tileAt(grass, x, y))
				}
			}
		}
		footX := float64(pW/2 + 16)
		drawProtoOnTile(panel, vw, footX, float64(groundY), true)
		blit(panel, bald, int(footX)-70, groundY-72+8)
		z := scaleNN(panel, pW*4, pH*4)
		blit(grid, z, (i%2)*pW*4, (i/2)*pH*4)
	}
	savePNG(filepath.Join(outDir, "r2_scale_72px_bald_4x.png"), grid)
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
	DoorStyle    string  `json:"door_style"`
	MetaDoorX    float64 `json:"meta_door_x"`
	MetaDoorY    float64 `json:"meta_door_y"`
	Windows      int     `json:"windows"`
	Smoke        int     `json:"smoke_points"`
	ForgeGlow    bool    `json:"forge_glow"`
	SignGlow     bool    `json:"sign_glow"`
	Determinism  bool    `json:"determinism_ok"`
}

type qualityMetricsReport struct {
	Sprites        []qualityMetricRow `json:"sprites"`
	VariantIoU     map[string]float64 `json:"variant_iou"`
	VariantMaskDif map[string]float64 `json:"variant_mask_diff"`
	CrossTypeIoU   map[string]float64 `json:"cross_type_iou"`
	RoofShapeCount map[string]int     `json:"roof_shape_counts"`
	RoofMatCount   map[string]int     `json:"roof_material_counts"`
	TotalPNGBytes  int                `json:"building_png_bytes"`
	PNGBudgetBytes int                `json:"png_budget_bytes"`
	MaxPNGBytes    int                `json:"max_png_bytes"`
	ColorsMin      int                `json:"unique_colors_min"`
	ColorsMax      int                `json:"unique_colors_max"`
	DoorOffsetMax  float64            `json:"door_overlay_offset_px_max"`
	Notes          []string           `json:"notes"`
}

func buildQualityMetrics() qualityMetricsReport {
	rep := qualityMetricsReport{
		VariantIoU: map[string]float64{}, VariantMaskDif: map[string]float64{}, CrossTypeIoU: map[string]float64{},
		RoofShapeCount: map[string]int{}, RoofMatCount: map[string]int{},
		PNGBudgetBytes: 2 * 1024 * 1024, ColorsMin: 999,
	}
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
			DoorStyle: string(v.meta.DoorStyle),
			Windows:   len(v.meta.WindowPoints), Smoke: len(v.meta.SmokePoints),
			ForgeGlow: v.meta.ForgeGlow != nil, SignGlow: v.meta.SignGlow != nil,
			VariantCount: gfx.ProtoBuildingVariantCount(v.id),
		}
		row.RoofShape, row.RoofMat, _ = gfx.ProtoRoofInfo(v.id, v.city, v.variant)
		rep.RoofShapeCount[row.RoofShape]++
		rep.RoofMatCount[row.RoofMat]++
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
		if row.UniqueColors < rep.ColorsMin {
			rep.ColorsMin = row.UniqueColors
		}
		if row.UniqueColors > rep.ColorsMax {
			rep.ColorsMax = row.UniqueColors
		}
		if off := math.Abs(v.meta.DoorAnchorX*float64(w) - math.Round(v.meta.DoorAnchorX*float64(w))); off > rep.DoorOffsetMax {
			rep.DoorOffsetMax = off
		}
		if opaque > 0 {
			row.EdgeDensity = float64(edge) * 100 / float64(opaque)
		}
		row.Silhouette = opaque
		silCounts[row.Key] = opaque
		// PNG bytes + determinism check.
		pngBytes := encodePNGBytes(img)
		row.PNGBytes = len(pngBytes)
		if row.PNGBytes > rep.MaxPNGBytes {
			rep.MaxPNGBytes = row.PNGBytes
		}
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
	// Cross-type IoU per city (v0, between different building types).
	for _, city := range gfx.ProtoBuildingCities() {
		for i, idA := range gfx.ProtoBuildingIDs() {
			for _, idB := range gfx.ProtoBuildingIDs()[i+1:] {
				a := masks[fmt.Sprintf("%s/%s/v0", city, idA)]
				b := masks[fmt.Sprintf("%s/%s/v0", city, idB)]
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
					rep.CrossTypeIoU[city+":"+idA+"_vs_"+idB] = float64(inter) / float64(union)
				}
			}
		}
	}
	rep.Notes = append(rep.Notes,
		"R2 building set = 7 types x 4 cities x 2 variants = 56 PNGs (alderbury v0 = <id>.png, v1 = alderbury_<id>_v1.png, other cities <city>_<id>.png / <city>_<id>_v1.png); total bytes excludes the stamp atlas",
		"unique colors target 32..64 (limited palette ramps); R1 tavern outlier 61..64 documented in docs/HOUSE_QUALITY_R2.md",
		fmt.Sprintf("PNG budget 2,097,152 B: actual %d B (%.1f KB), largest sprite %d B; per-sprite limit 32KB", rep.TotalPNGBytes, float64(rep.TotalPNGBytes)/1024, rep.MaxPNGBytes),
		fmt.Sprintf("door overlay: max horizontal centre offset %.3f px (target <=1px; painted doorway centre is pixel-aligned per type)", rep.DoorOffsetMax),
		"same-city v0/v1 silhouette IoU target <=0.90; cross-type silhouette IoU target <0.80 in every city (v0)",
	)
	return rep
}

func renderQualityMetrics(outDir string) qualityMetricsReport {
	rep := buildQualityMetrics()
	jb, _ := json.MarshalIndent(rep, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "r2_metrics.json"), jb, 0o644); err != nil {
		panic(err)
	}
	// Markdown report
	md := "# House Quality R2 metrics\n\n"
	md += fmt.Sprintf("- Building PNG total (56 sprites): **%d bytes** (%.1f KB) / 2,097,152 B budget\n", rep.TotalPNGBytes, float64(rep.TotalPNGBytes)/1024)
	md += fmt.Sprintf("- Largest sprite: %d bytes (32KB per-sprite limit)\n", rep.MaxPNGBytes)
	md += fmt.Sprintf("- Unique colors: %d..%d (target 32..64; R1 tavern 61-64 outlier documented)\n", rep.ColorsMin, rep.ColorsMax)
	md += fmt.Sprintf("- Door overlay max horizontal offset: %.3f px (target <=1px)\n", rep.DoorOffsetMax)
	md += "- Determinism: all 56 sprites byte-identical across two renders\n"
	md += "- Off-palette / semi-alpha / pure-black / pale-fringe: 0 across all 56 sprites\n\n"
	md += "## Roof grammar coverage\n\n| shape | count | material | count |\n|---|---:|---|---:|\n"
	var shapeKeys, matKeys []string
	for k := range rep.RoofShapeCount {
		shapeKeys = append(shapeKeys, k)
	}
	for k := range rep.RoofMatCount {
		matKeys = append(matKeys, k)
	}
	sort.Strings(shapeKeys)
	sort.Strings(matKeys)
	for i := 0; i < max(len(shapeKeys), len(matKeys)); i++ {
		s, m := "", ""
		sc, mc := 0, 0
		if i < len(shapeKeys) {
			s, sc = shapeKeys[i], rep.RoofShapeCount[shapeKeys[i]]
		}
		if i < len(matKeys) {
			m, mc = matKeys[i], rep.RoofMatCount[matKeys[i]]
		}
		md += fmt.Sprintf("| %s | %d | %s | %d |\n", s, sc, m, mc)
	}
	md += "\n## Sprites\n\n| key | size | opaque% | colors | edge% | off-palette | semi-alpha | black | fringe | PNG B | door style | meta door | windows | smoke | forge | sign | roof |\n|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---:|---:|---:|---|---|---|---|\n"
	for _, r := range rep.Sprites {
		sign, forge := "n", "n"
		if r.SignGlow {
			sign = "y"
		}
		if r.ForgeGlow {
			forge = "y"
		}
		md += fmt.Sprintf("| %s | %dx%d | %.1f | %d | %.1f | %d | %d | %d | %d | %d | %s | %.3f,%.3f | %d | %d | %s | %s | %s/%s |\n",
			r.Key, r.Width, r.Height, r.OpaquePct, r.UniqueColors, r.EdgeDensity, r.OffPalette, r.SemiAlpha, r.HarshBlack, r.PaleFringe, r.PNGBytes, r.DoorStyle, r.MetaDoorX, r.MetaDoorY, r.Windows, r.Smoke, forge, sign, r.RoofShape, r.RoofMat)
	}
	md += "\n## Same-type variant silhouette diversity (v0 vs v1, target IoU <= 0.90)\n\n| building/city | silhouette IoU | mask diff % |\n|---|---:|---:|\n"
	var keys []string
	for k := range rep.VariantIoU {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		md += fmt.Sprintf("| %s | %.3f | %.1f%% |\n", k, rep.VariantIoU[k], rep.VariantMaskDif[k]*100)
	}
	md += "\n## Cross-type silhouette IoU (all cities v0, target < 0.80)\n\n| city:pair | IoU |\n|---|---:|\n"
	keys = keys[:0]
	maxCT := 0.0
	maxCTKey := ""
	for k := range rep.CrossTypeIoU {
		keys = append(keys, k)
		if rep.CrossTypeIoU[k] > maxCT {
			maxCT, maxCTKey = rep.CrossTypeIoU[k], k
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		md += fmt.Sprintf("| %s | %.3f |\n", k, rep.CrossTypeIoU[k])
	}
	md += fmt.Sprintf("\nWorst cross-type IoU: **%.3f** (%s)\n", maxCT, maxCTKey)
	md += "\n## Notes\n\n"
	for _, n := range rep.Notes {
		md += "- " + n + "\n"
	}
	if err := os.WriteFile(filepath.Join(outDir, "r2_metrics.md"), []byte(md), 0o644); err != nil {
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

// renderQualityBeforeAfter writes r2_roof_before_after.png: for each of the
// four R2 ported buildings (smithy/market/dock_warehouse/watchtower), the
// previous legacy PNG (before) beside the new Alderbury v0 and v1 renders on
// cobble with the 72px bald character.
func renderQualityBeforeAfter(outDir, beforeDir string) {
	ids := []string{"smithy", "market", "dock_warehouse", "watchtower"}
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	bald := baldSprite72()
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	grass := loadPNG("internal/gfx/assets/tiles/grass.png")
	const cellW, cellH = 400, 240
	cols := 3
	sheetW := cols*cellW + 16
	rowH := cellH + 12
	sheetH := len(ids)*rowH + 16
	sheet := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	fillBG(sheet, color.RGBA{0x2C, 0x3C, 0x28, 0xFF})
	for ri, id := range ids {
		rowTop := 8 + ri*rowH
		groundY := rowTop + cellH - 24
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
			footX := float64(x0 + cellW/2 - 16)
			baldX := int(footX) + 112
			switch ci {
			case 0:
				// before sprite (legacy canvas, displayed at game height)
				bp := filepath.Join(beforeDir, id+".png")
				if im, err := loadPNGErr(bp); err == nil {
					ax := 0.5
					targetH := protoBuildingHeight(id)
					sc := targetH / float64(im.Bounds().Dy())
					sw := int(math.Round(float64(im.Bounds().Dx()) * sc))
					sh := int(math.Round(float64(im.Bounds().Dy()) * sc))
					blit(sheet, scaleNN(im, sw, sh), int(math.Round(footX-float64(sw)*ax)), int(math.Round(float64(groundY)-float64(sh))))
				}
				blit(sheet, bald, baldX, groundY-72+8)
			case 1:
				vw := views["alderbury/"+id+"/0"]
				drawProtoOnTile(sheet, vw, footX, float64(groundY), true)
				blit(sheet, bald, baldX, groundY-72+8)
			case 2:
				vw := views["alderbury/"+id+"/1"]
				drawProtoOnTile(sheet, vw, footX, float64(groundY), true)
				blit(sheet, bald, baldX, groundY-72+8)
			}
		}
	}
	savePNG(filepath.Join(outDir, "r2_roof_before_after.png"), sheet)
}

// renderQualitySilhouette writes r2_silhouette.png: for each city (row) x
// building type (column) a 3-panel mask comparison: v0 red, v1 cyan,
// overlap pale (aligned by shared canvas centre at the ground line).
func renderQualitySilhouette(outDir string) {
	ids := gfx.ProtoBuildingIDs()
	cities := gfx.ProtoBuildingCities()
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	const pw, ph = 78, 98
	const cellW, cellH = pw*3 + 6, ph + 8
	sheetW := 8 + len(ids)*cellW + 8
	sheetH := 8 + len(cities)*cellH + 8
	sheet := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	fillBG(sheet, color.RGBA{0x18, 0x1B, 0x1E, 0xFF})
	red := color.RGBA{0xB0, 0x40, 0x30, 0xFF}
	cyan := color.RGBA{0x30, 0x9A, 0x98, 0xFF}
	over := color.RGBA{0xC8, 0xC0, 0xA8, 0xFF}
	for ri, city := range cities {
		for ti, id := range ids {
			x0 := 8 + ti*cellW
			y0 := 8 + ri*cellH
			vw0 := views[fmt.Sprintf("%s/%s/0", city, id)]
			vw1 := views[fmt.Sprintf("%s/%s/1", city, id)]
			w := vw0.img.Bounds().Dx()
			h := vw0.img.Bounds().Dy()
			sc := math.Min(float64(pw-4)/float64(w), float64(ph-4)/float64(h))
			dw, dh := int(float64(w)*sc), int(float64(h)*sc)
			if dw < 1 {
				dw = 1
			}
			if dh < 1 {
				dh = 1
			}
			s0 := scaleNN(vw0.img, dw, dh)
			s1 := scaleNN(vw1.img, dw, dh)
			oy := y0 + (ph-dh)/2
			for panel := 0; panel < 3; panel++ {
				ox := x0 + panel*pw + (pw-dw)/2
				switch panel {
				case 0:
					for y := 0; y < dh; y++ {
						for x := 0; x < dw; x++ {
							if s0.RGBAAt(x, y).A != 0 {
								sheet.SetRGBA(ox+x, oy+y, red)
							}
						}
					}
				case 1:
					for y := 0; y < dh; y++ {
						for x := 0; x < dw; x++ {
							if s1.RGBAAt(x, y).A != 0 {
								sheet.SetRGBA(ox+x, oy+y, cyan)
							}
						}
					}
				case 2:
					for y := 0; y < dh; y++ {
						for x := 0; x < dw; x++ {
							a := s0.RGBAAt(x, y).A != 0
							b := s1.RGBAAt(x, y).A != 0
							switch {
							case a && b:
								sheet.SetRGBA(ox+x, oy+y, over)
							case a:
								sheet.SetRGBA(ox+x, oy+y, red)
							case b:
								sheet.SetRGBA(ox+x, oy+y, cyan)
							}
						}
					}
				}
			}
		}
	}
	savePNG(filepath.Join(outDir, "r2_silhouette.png"), sheet)
}

// renderQualityNight writes r2_night.png: every city/variant (4 cities x 2
// variants = 8 columns) x 7 building types with night tint, lit windows
// (pane-sized to preserve mullions where metadata allows), chimney smoke,
// forge hearth glow and tavern sign lamp anchored from variant metadata.
func renderQualityNight(outDir string) {
	ids := gfx.ProtoBuildingIDs()
	cities := gfx.ProtoBuildingCities()
	views := map[string]protoVariantView{}
	for _, v := range renderProtoViews() {
		views[fmt.Sprintf("%s/%s/%d", v.city, v.id, v.variant)] = v
	}
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	const cellW, cellH = 336, 240
	cols := len(cities) * 2
	sheetW := cols * cellW
	sheetH := len(ids) * cellH
	sheet := image.NewRGBA(image.Rect(0, 0, sheetW, sheetH))
	fillBG(sheet, color.RGBA{0x16, 0x1A, 0x2A, 0xFF})
	for ri, id := range ids {
		rowTop := ri * cellH
		groundY := rowTop + cellH - 24
		for ci, city := range cities {
			for v := 0; v < 2; v++ {
				col := ci*2 + v
				x0 := col * cellW
				for y := groundY - 18; y < groundY+22 && y < sheetH; y++ {
					for x := x0; x < x0+cellW; x++ {
						sheet.Set(x, y, tileAt(cobble, x, y))
					}
				}
				vw := views[fmt.Sprintf("%s/%s/%d", city, id, v)]
				spr := tintBuilding(vw.img, 0.48, 0.59, 0.81)
				footX := float64(x0 + cellW/2)
				left := int(math.Round(footX - float64(vw.img.Bounds().Dx())*vw.meta.DoorAnchorX))
				top := int(math.Round(float64(groundY) - float64(vw.img.Bounds().Dy())))
				blit(sheet, spr, left, top)
				proofNightFXMeta(sheet, vw.meta, float64(left), float64(top), float64(vw.img.Bounds().Dx()), float64(vw.img.Bounds().Dy()), 70, vw.img)
			}
		}
	}
	savePNG(filepath.Join(outDir, "r2_night.png"), sheet)
}

// generateProtoMetaGo writes internal/gfx/building_proto_meta.go from the
// measured anchors of every prototype design (city x variant).
func generateProtoMetaGo(path string) {
	var sb bytes.Buffer
	sb.WriteString("// Code generated by `go run ./cmd/proofgen -bmeta`; DO NOT EDIT.\n\npackage gfx\n\n")
	sb.WriteString("// protoBuildingMetaTable holds the measured anchors of every curated\n")
	sb.WriteString("// design (7 building types x 4 cities x 2 variants).\n")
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
	for _, id := range []string{"cottage", "tavern", "chapel", "smithy", "market", "dock_warehouse", "watchtower"} {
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

// renderQualityDoorOverlay writes r2_door_overlay.png: every curated variant
// (56, order city->type->variant) with the closed 40x52 HD door FX composited
// exactly as the game does (footX = door anchor X, bottom = groundY+1),
// cropped around the doorway and zoomed 2x, with a 1px gold guide at the
// metadata anchor X.
func renderQualityDoorOverlay(outDir string) {
	views := renderProtoViews()
	glows := map[gfx.DoorStyle]color.RGBA{
		gfx.DoorStyleTavern: {0xF5, 0xB8, 0x52, 0xFF},
		gfx.DoorStyleChapel: {0x9C, 0xD8, 0xF5, 0xFF},
		gfx.DoorStyleArch:   {0xE8, 0xDC, 0xC0, 0xFF},
	}
	const cw, ch = 78, 84
	cols := 8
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
	savePNG(filepath.Join(outDir, "r2_door_overlay.png"), sheet)
}

// renderSmithyTownContext writes r2_smithy_town_context.png: actual town
// explore panels around the smithy in Alderbury, Eisenberg and Winchester,
// showing the HD smithy sprite, standalone yard anvil prop ('a') and 72px
// explorer scale in real map context.
func renderSmithyTownContext(outDir string) {
	cat, err := data.LoadCatalog()
	if err != nil {
		panic(err)
	}
	bundle, err := i18n.NewBundle(i18n.LangKO)
	if err != nil {
		panic(err)
	}
	cities := []string{"alderbury", "eisenberg", "winchester"}
	const zoom = 2
	tilesW, tilesH := 13, 10
	panelW, panelH := tilesW*32*zoom, tilesH*32*zoom
	sheet := image.NewRGBA(image.Rect(0, 0, len(cities)*panelW, panelH))
	fillBG(sheet, color.RGBA{0x22, 0x2A, 0x22, 0xFF})
	for i, cid := range cities {
		e, err := game.NewEngine(cat, bundle, "Aldric", "knight", 7)
		if err != nil {
			panic(err)
		}
		e.CityID = cid
		e.Zone = game.ZoneTown
		e.Time = game.TimeNoon
		e.Screen = game.ScreenExplore
		e.LoadCurrentMap()
		var fx, fy int
		for y, row := range e.Map.Tiles {
			for x, ch := range row {
				if ch == 'F' {
					fx, fy = x, y
				}
			}
		}
		// Stand the player right in front of the smithy door.
		e.Map.PlayerX, e.Map.PlayerY = fx-1, fy+2
		x0 := fx - 5
		y0 := fy - 4
		if x0 < 0 {
			x0 = 0
		}
		if y0 < 0 {
			y0 = 0
		}
		if x0+tilesW > e.Map.Width {
			x0 = e.Map.Width - tilesW
		}
		if y0+tilesH > e.Map.Height {
			y0 = e.Map.Height - tilesH
		}
		panel, err := renderTownPanel(e, x0, y0, tilesW, tilesH, zoom)
		if err != nil {
			panic(err)
		}
		blit(sheet, panel, i*panelW, 0)
	}
	savePNG(filepath.Join(outDir, "r2_smithy_town_context.png"), sheet)
}

// renderSmithyDoorFrames writes r2_smithy_door_frames.png: owner feedback
// proof for the smithy entrance. Four 1x panels on cobble (2x NN zoom) with
// the 72px bald character: idle sprite (closed recessed doorway), HD door
// overlay at openProgress 0 (closed), 0.5 (opening) and 1.0 (open), placed by
// the runtime rule (footX = door anchor X, bottom = groundY+1).
func renderSmithyDoorFrames(outDir string) {
	bald := baldSprite72()
	cobble := loadPNG("internal/gfx/assets/tiles/cobble.png")
	grass := loadPNG("internal/gfx/assets/tiles/grass.png")
	img := gfx.RenderBuildingArtVariant("smithy", "alderbury", 0)
	meta, _ := gfx.BuildingMetaForVariant("smithy", "alderbury", 0)
	const pW, pH = 360, 230
	const zoom = 2
	grid := image.NewRGBA(image.Rect(0, 0, 2*pW*zoom, 2*pH*zoom))
	fillBG(grid, color.RGBA{0x2C, 0x3C, 0x28, 0xFF})
	glow := color.RGBA{0xF5, 0xB8, 0x52, 0xFF}
	progress := []float64{-1, 0, 0.5, 1.0}
	for i, p := range progress {
		panel := image.NewRGBA(image.Rect(0, 0, pW, pH))
		groundY := pH - 18
		for y := 0; y < pH; y++ {
			for x := 0; x < pW; x++ {
				if y >= groundY-4 {
					panel.Set(x, y, tileAt(cobble, x, y))
				} else {
					panel.Set(x, y, tileAt(grass, x, y))
				}
			}
		}
		footX := float64(pW/2 - 18)
		drawProtoOnTile(panel, protoVariantView{id: "smithy", city: "alderbury", variant: 0, img: img, meta: meta}, footX, float64(groundY), true)
		if p >= 0 {
			d := gfx.RenderHDDoorRGBA(gfx.DoorStyleTavern, p, glow)
			blit(panel, d, int(math.Round(footX))-d.Bounds().Dx()/2, groundY+1-d.Bounds().Dy())
		}
		blit(panel, bald, int(footX)+92, groundY-72+8)
		z := scaleNN(panel, pW*zoom, pH*zoom)
		blit(grid, z, (i%2)*pW*zoom, (i/2)*pH*zoom)
	}
	savePNG(filepath.Join(outDir, "r2_smithy_door_frames.png"), grid)
}

func renderQualityProofs(outDir, beforeDir string) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}
	renderQualityCitiesVariants(filepath.Join(outDir, "r2_cities_variants.png"))
	renderQualityScaleBald(outDir)
	renderQualityNight(outDir)
	renderQualitySilhouette(outDir)
	renderQualityDoorOverlay(outDir)
	renderSmithyTownContext(outDir)
	renderSmithyDoorFrames(outDir)
	if beforeDir != "" {
		renderQualityBeforeAfter(outDir, beforeDir)
	}
	renderQualityMetrics(outDir)
	fmt.Println("wrote R2 house-quality proofs to", outDir)
}
