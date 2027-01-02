package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
	"github.com/silverogic/consolord/internal/i18n"
)

func main() {
	langFlag := flag.String("lang", "", "Override UI language (ko or en). Defaults to OS locale (ko if Korean, else en).")
	shadowPreview := flag.String("shadow-preview", "", "Render the shadow engine demo scene to this PNG path and exit.")
	flag.Parse()

	lang := i18n.DetectLang(*langFlag)
	bundle, err := i18n.NewBundle(lang)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load i18n bundle: %v\n", err)
		os.Exit(1)
	}

	cat, err := data.LoadCatalog()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load game catalog: %v\n", err)
		os.Exit(1)
	}

	assets, err := gfx.LoadAssets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load graphic assets: %v\n", err)
		os.Exit(1)
	}

	if *shadowPreview != "" {
		if err := gfx.WriteShadowPreview(*shadowPreview, assets); err != nil {
			fmt.Fprintf(os.Stderr, "shadow preview failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	ebiten.SetWindowSize(gfx.ScreenW, gfx.ScreenH)
	ebiten.SetWindowTitle("Consolord — Medieval Pixel RPG")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if icons := gfx.LoadWindowIcons(); len(icons) > 0 {
		ebiten.SetWindowIcon(icons)
	}

	if err := ebiten.RunGame(gfx.NewApp(cat, bundle, assets)); err != nil {
		fmt.Fprintf(os.Stderr, "error running consolord: %v\n", err)
		os.Exit(1)
	}
}
