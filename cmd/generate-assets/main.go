package main

import (
	"flag"
	"log"
	"path/filepath"
	"strings"

	"github.com/silverogic/consolord/internal/gfx"
)

func main() {
	generateGearDir := flag.String("generate-gear", "", "If set, bake all YAML procedural 6-slot gear recipes into 128x160 PNGs in this directory")
	generateHairBeardDir := flag.String("generate-hair-beard", "", "If set, bake all procedural 128x160 hair, beard, and face PNGs into this directory")
	bodyType := flag.String("bodytype", "balanced", "Body type for generation: balanced, compact, broad, tall, or all")
	flag.Parse()

	handled := false
	if *generateHairBeardDir != "" {
		handled = true
		bt := strings.ToLower(strings.TrimSpace(*bodyType))
		if bt == "all" {
			for _, b := range gfx.AllBodyTypes {
				sub := filepath.Join(*generateHairBeardDir, b)
				n, err := gfx.BakeAllHairBeardAssets(sub, b)
				if err != nil {
					log.Fatalf("BakeAllHairBeardAssets(%s) failed: %v", b, err)
				}
				log.Printf("Baked %d %dx%d %s hair/beard/face PNGs in %s\n", n, 128, 160, b, sub)
			}
		} else {
			n, err := gfx.BakeAllHairBeardAssets(*generateHairBeardDir, bt)
			if err != nil {
				log.Fatalf("BakeAllHairBeardAssets(%s) failed: %v", bt, err)
			}
			log.Printf("Baked %d %dx%d %s hair/beard/face PNGs in %s\n", n, 128, 160, bt, *generateHairBeardDir)
		}
	}
	if *generateGearDir != "" {
		handled = true
		bt := strings.ToLower(strings.TrimSpace(*bodyType))
		if bt == "all" {
			for _, b := range gfx.AllBodyTypes {
				sub := filepath.Join(*generateGearDir, b)
				n, err := gfx.BakeGearMatrix(sub, b)
				if err != nil {
					log.Fatalf("BakeGearMatrix(%s) failed: %v", b, err)
				}
				log.Printf("Baked %d %dx%d %s gear PNGs (BakeGearMatrix) in %s\n", n, 128, 160, b, sub)
			}
		} else {
			n, err := gfx.BakeGearMatrix(*generateGearDir, bt)
			if err != nil {
				log.Fatalf("BakeGearMatrix(%s) failed: %v", bt, err)
			}
			log.Printf("Baked %d %dx%d %s gear PNGs (BakeGearMatrix) in %s\n", n, 128, 160, bt, *generateGearDir)
		}
	}
	if !handled {
		log.Fatal("nothing to do: pass -generate-gear and/or -generate-hair-beard (or use cmd/generate-gear for the full gear pipeline)")
	}
}
