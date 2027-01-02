// Command npcproof renders deterministic CPU proof sheets for the P0 NPC presets
// (tavern keeper + bishop) in all 4 directions, including a bald variant with no
// hair and no headgear so silhouette/face/outfit visibility can be verified.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

var dirs = []gfx.FacingDir{gfx.DirDown, gfx.DirRight, gfx.DirUp, gfx.DirLeft}

type sheetRow struct {
	label   string
	body    string
	bald    bool
	noBeard bool
}

func main() {
	outDir := flag.String("out", filepath.Join("proof", "npc-p0"), "output directory")
	p1OutDir := flag.String("p1-out", filepath.Join("proof", "npc-p1"), "P1 runtime/portrait proof output directory")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*p1OutDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	specs := data.P0ExampleNpcSpecs()
	names := []struct {
		file string
		spec data.NpcSpec
	}{
		{"tavern_keeper", specs[0]},
		{"bishop", specs[1]},
	}

	for _, entry := range names {
		resolved, err := data.ResolveNpcSpec(entry.spec)
		if err != nil {
			fmt.Fprintf(os.Stderr, "resolve %s: %v\n", entry.spec.ID, err)
			os.Exit(1)
		}
		presetBody := resolved.Avatar.BodyType
		rows := []sheetRow{
			{label: presetBody, body: presetBody},
			{label: "balanced", body: "balanced"},
			{label: presetBody + "_bald", body: presetBody, bald: true},
			{label: "balanced_bald", body: "balanced", bald: true},
			{label: "balanced_bald_clean", body: "balanced", bald: true, noBeard: true},
		}
		for _, sz := range []struct {
			suffix string
			cellW  int
			cellH  int
		}{
			{"_240.png", 192, 240},
			{"_4x.png", 512, 640},
		} {
			sheet, err := composeSheet(resolved.Avatar, rows, sz.cellW, sz.cellH)
			if err != nil {
				fmt.Fprintf(os.Stderr, "compose %s: %v\n", entry.file, err)
				os.Exit(1)
			}
			path := filepath.Join(*outDir, entry.file+sz.suffix)
			if err := savePNG(path, sheet); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println(path)
		}
	}

	if err := writeP1Proof(*p1OutDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// p1Row defines one row of the P1 runtime/portrait proof sheet.
type p1Row struct {
	name string
	spec data.NpcSpec
	bald bool
}

// writeP1Proof renders the P1 NPC runtime/portrait verification sheet:
// existing 4 legacy NPCs (resolved through the P1 pipeline, including the
// miller's new walking_cane), the tavern_keeper facility NPC, and the bishop
// preset, each in all 4 facings plus a generated 128x128 bust portrait. Bald
// cuts (no hair / headgear / beard) are included per the owner verification rule.
func writeP1Proof(outDir string) error {
	cat, err := data.LoadCatalog()
	if err != nil {
		return err
	}
	rows := make([]p1Row, 0, len(cat.NPCs)+4)
	for _, npc := range cat.NPCs {
		rows = append(rows, p1Row{name: npc.ID, spec: npc})
	}
	tavernSpec := data.TavernKeeperSpec("alderbury")
	rows = append(rows,
		p1Row{name: "tavern_keeper", spec: tavernSpec},
		p1Row{name: "tavern_keeper_bald", spec: tavernSpec, bald: true},
		p1Row{name: "bishop", spec: data.P0ExampleNpcSpecs()[1]},
		p1Row{name: "bishop_bald", spec: data.P0ExampleNpcSpecs()[1], bald: true},
	)

	rendered := make([]p1RenderedRow, 0, len(rows))
	for _, row := range rows {
		resolved, err := data.ResolveNpcSpec(row.spec)
		if err != nil {
			return fmt.Errorf("resolve %s: %w", row.name, err)
		}
		av := resolved.Avatar
		if row.bald {
			av.HairStyle = "bald"
			av.Head = "bald"
			av.Headgear = "none"
			av.Beard = "none"
			av.BeardColor = ""
		}
		rr := p1RenderedRow{
			name:     row.name,
			portrait: gfx.RenderNpcPortraitRGBA(av, 128, "bust"),
		}
		for i, dir := range dirs {
			pose := gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
			im, err := gfx.RenderAvatarCPU(av, pose, 1)
			if err != nil {
				return fmt.Errorf("render %s dir %d: %w", row.name, i, err)
			}
			rr.sprites[i] = im
		}
		rendered = append(rendered, rr)

		// Individual generated portraits for easy side-by-side review.
		if row.name == "tavern_keeper" || row.name == "tavern_keeper_bald" {
			if err := savePNG(filepath.Join(outDir, "portrait_"+row.name+"_128.png"), rr.portrait); err != nil {
				return err
			}
		}
	}

	for _, sz := range []struct {
		suffix string
		scale  int
	}{
		{"", 1},
		{"_2x", 2},
	} {
		sheet := composeP1Sheet(rendered, sz.scale)
		path := filepath.Join(outDir, "npc_p1_runtime_sheet"+sz.suffix+".png")
		if err := savePNG(path, sheet); err != nil {
			return err
		}
		fmt.Println(path)
	}
	return nil
}

// p1RenderedRow holds the rendered frames for one P1 proof row.
type p1RenderedRow struct {
	name     string
	sprites  [4]*image.NRGBA
	portrait *image.NRGBA
}

func composeP1Sheet(rows []p1RenderedRow, scale int) *image.NRGBA {
	const cols = 5 // 4 facings + generated portrait
	const pad = 12
	const gap = 8
	cellW := 128 * scale
	cellH := 160 * scale
	w := pad*2 + cols*cellW + (cols-1)*gap
	h := pad*2 + len(rows)*cellH + (len(rows)-1)*gap
	sheet := image.NewNRGBA(image.Rect(0, 0, w, h))
	fill(sheet, sheet.Bounds(), color.NRGBA{0x2A, 0x26, 0x22, 0xFF})

	for ri, row := range rows {
		y := pad + ri*(cellH+gap)
		for ci := 0; ci < cols; ci++ {
			x := pad + ci*(cellW+gap)
			cellBg := color.NRGBA{0x36, 0x31, 0x2B, 0xFF}
			if ci == 4 {
				cellBg = color.NRGBA{0x2E, 0x2A, 0x32, 0xFF}
			}
			draw.Draw(sheet, image.Rect(x, y, x+cellW, y+cellH), &image.Uniform{cellBg}, image.Point{}, draw.Src)
			if ci < 4 {
				scaled := scaleNearest(row.sprites[ci], cellW, cellH)
				draw.Draw(sheet, image.Rect(x, y, x+cellW, y+cellH), scaled, image.Point{}, draw.Over)
				continue
			}
			pw := 128 * scale
			ph := 128 * scale
			scaled := scaleNearest(row.portrait, pw, ph)
			py := y + (cellH-ph)/2
			draw.Draw(sheet, image.Rect(x, py, x+pw, py+ph), scaled, image.Point{}, draw.Over)
		}
	}
	return sheet
}

func composeSheet(base data.AvatarSpec, rows []sheetRow, cellW, cellH int) (*image.NRGBA, error) {
	const pad = 12
	const gap = 8
	w := pad*2 + len(dirs)*cellW + (len(dirs)-1)*gap
	h := pad*2 + len(rows)*cellH + (len(rows)-1)*gap
	sheet := image.NewNRGBA(image.Rect(0, 0, w, h))
	fill(sheet, sheet.Bounds(), color.NRGBA{0x2A, 0x26, 0x22, 0xFF})

	for ri, row := range rows {
		for ci, dir := range dirs {
			av := base
			av.BodyType = row.body
			if row.bald {
				av.HairStyle = "bald"
				av.Headgear = "none"
				av.Head = "bald"
				if av.Beard == "" || row.noBeard {
					av.Beard = "none"
					av.BeardColor = ""
				}
			}
			pose := gfx.MotionPose{Action: gfx.MotionIdle, Frame: "idle", Facing: dir, ScaleY: 1}
			src, err := gfx.RenderAvatarCPU(av, pose, 2)
			if err != nil {
				return nil, err
			}
			scaled := scaleNearest(src, cellW, cellH)
			x := pad + ci*(cellW+gap)
			y := pad + ri*(cellH+gap)
			cellBg := color.NRGBA{0x36, 0x31, 0x2B, 0xFF}
			if row.bald {
				cellBg = color.NRGBA{0x33, 0x2E, 0x36, 0xFF}
			}
			draw.Draw(sheet, image.Rect(x, y, x+cellW, y+cellH), &image.Uniform{cellBg}, image.Point{}, draw.Src)
			draw.Draw(sheet, image.Rect(x, y, x+cellW, y+cellH), scaled, image.Point{}, draw.Over)
		}
	}
	return sheet, nil
}

func fill(dst *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			dst.SetNRGBA(x, y, c)
		}
	}
}

func scaleNearest(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		sy := sb.Min.Y + y*sh/dstH
		for x := 0; x < dstW; x++ {
			sx := sb.Min.X + x*sw/dstW
			dst.SetNRGBA(x, y, src.NRGBAAt(sx, sy))
		}
	}
	return dst
}

func savePNG(path string, im image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, im)
}
