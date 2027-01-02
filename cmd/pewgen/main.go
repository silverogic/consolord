// Command pewgen regenerates the layered back-view chapel pew sprites
// (chapel_pew_up_back.png / chapel_pew_up_front.png) from chapel_pew.png.
//
// Run from the repository root:
//
//	go run ./internal/../cmd/pewgen
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/draw"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/pewgen"
)

func main() {
	propsDir := flag.String("props", filepath.Join("internal", "gfx", "assets", "sprites", "props"), "props asset directory")
	flag.Parse()

	srcPath := filepath.Join(*propsDir, "chapel_pew.png")
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pewgen:", err)
		os.Exit(1)
	}
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		fmt.Fprintln(os.Stderr, "pewgen:", err)
		os.Exit(1)
	}
	src := image.NewRGBA(decoded.Bounds())
	draw.Draw(src, src.Bounds(), decoded, decoded.Bounds().Min, draw.Src)

	for _, a := range pewgen.AssetList(src) {
		out, err := pewgen.EncodePNG(a.Img)
		if err != nil {
			fmt.Fprintln(os.Stderr, "pewgen:", err)
			os.Exit(1)
		}
		path := filepath.Join(*propsDir, a.Name+".png")
		if err := os.WriteFile(path, out, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "pewgen:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}
