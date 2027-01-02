// Command chairgen regenerates the tavern chair asset set
// (tavern_chair_{down,up,side}_{back,front}.png) and the stools-removed
// tavern_table_plain.png prototype into internal/gfx/assets/sprites/props.
//
// Run from the repository root:
//
//	go run ./cmd/chairgen
//	go run ./cmd/chairgen -out <dir>
//
// The generator is deterministic and uses only the standard library plus
// internal/chairgen (see docs/SIT_CHAIR_MOTION_PLAN.md §2.1).
package main

import (
	"flag"
	"fmt"
	"image"
	"image/draw"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/chairgen"
)

func loadTableSource(path string) (*image.RGBA, error) {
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
	draw.Draw(out, im.Bounds(), im, image.Point{}, draw.Src)
	return out, nil
}

func writePNG(path string, img image.Image) error {
	raw, err := chairgen.EncodePNG(img)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func main() {
	outDir := flag.String("out", filepath.Join("internal", "gfx", "assets", "sprites", "props"), "output directory for generated prop PNGs")
	tableSrc := flag.String("table-src", filepath.Join("internal", "gfx", "assets", "sprites", "props", "tavern_table.png"), "source tavern_table.png used to derive the stools-removed standalone table")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "chairgen:", err)
		os.Exit(1)
	}
	assets, err := chairgen.ChairAssets()
	if err != nil {
		fmt.Fprintln(os.Stderr, "chairgen:", err)
		os.Exit(1)
	}
	for _, a := range assets {
		path := filepath.Join(*outDir, a.Name+".png")
		if err := writePNG(path, a.Img); err != nil {
			fmt.Fprintln(os.Stderr, "chairgen:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}

	src, err := loadTableSource(*tableSrc)
	if err != nil {
		fmt.Fprintln(os.Stderr, "chairgen: load table source:", err)
		os.Exit(1)
	}
	table := chairgen.DrawTablePlain(src)
	tablePath := filepath.Join(*outDir, "tavern_table_plain.png")
	if err := writePNG(tablePath, table); err != nil {
		fmt.Fprintln(os.Stderr, "chairgen:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", tablePath)
}
