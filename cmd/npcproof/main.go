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
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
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
