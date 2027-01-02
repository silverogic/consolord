package main

import (
	"fmt"
	"os"

	"github.com/silverogic/consolord/internal/gfx"
)

func main() {
	dir := `C:\consolord\proof\base02-motions`
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := gfx.WriteBaseMotionProof(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", dir)
}
