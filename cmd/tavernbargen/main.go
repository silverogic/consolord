// Command tavernbargen regenerates the tavern-bar rework props
// (clean counter pieces, legacy clean tavern_bar, draft-beer keg and mugs)
// into internal/gfx/assets/sprites/props.
//
// Run from the repository root:
//
//	go run ./cmd/tavernbargen
//	go run ./cmd/tavernbargen -out <dir>
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/tavernbargen"
)

func main() {
	outDir := flag.String("out", filepath.Join("internal", "gfx", "assets", "sprites", "props"), "output directory for generated prop PNGs")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "tavernbargen:", err)
		os.Exit(1)
	}
	assets, err := tavernbargen.Assets()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tavernbargen:", err)
		os.Exit(1)
	}
	for _, a := range assets {
		path := filepath.Join(*outDir, a.Name+".png")
		raw, err := tavernbargen.EncodePNG(a.Img)
		if err != nil {
			fmt.Fprintln(os.Stderr, "tavernbargen:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "tavernbargen:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}
