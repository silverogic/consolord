// Command generate-hat-side bakes the six right-facing headgear profile sprites
// (<id>_side.png) into the embedded paperdoll head directory (or -out).
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/silverogic/consolord/internal/gfx"
)

func main() {
	out := flag.String("out", "internal/gfx/assets/sprites/paperdoll/head", "output directory")
	flag.Parse()
	n, err := gfx.WriteHeadgearSideAssets(*out)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %d headgear side PNGs to %s\n", n, *out)
}
