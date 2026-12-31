package ui

import (
	"image"
	"image/color"
)

var overworldPalette = map[rune]color.RGBA{
	'.': {0, 0, 0, 0},
	'K': ColInk,
	's': ColSkinLight,
	'S': ColSkinShadow,
	'h': ColWoodMid,
	'H': ColWoodDark,
	'w': ColStoneLight,
	'm': ColStoneMid,
	'M': ColStoneDark,
	'r': ColCrimson,
	'R': ColCrimsonDrk,
	'g': ColGoldBright,
	'G': ColGoldDark,
	'e': ColGrassLight,
	'E': ColGrassDark,
	'u': ColWaterLight,
	'U': ColWaterDark,
	'c': ColArcane,
	'f': ColCream,
}

func compileOverworldGrid(rows []string) *image.RGBA {
	h := len(rows)
	w := 0
	for _, r := range rows {
		if len(r) > w {
			w = len(r)
		}
	}
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	for y, row := range rows {
		for x, ch := range row {
			if c, ok := overworldPalette[ch]; ok && c.A > 0 {
				im.SetRGBA(x, y, c)
			}
		}
	}
	return im
}

var (
	// 8x12 overworld player sprites (2 walk frames each), matching master palette & 1:1 tile grid
	overworldClasses = map[string][2]*image.RGBA{
		"knight": {
			compileOverworldGrid([]string{
				"..KKKK..",
				".KhhhhK.",
				".KsKsSK.",
				"KRRRRRRK",
				"KRmwwmRK",
				"KRmMMmRK",
				"KRgGGgRK",
				".KRmmRK.",
				".KMK.KM.",
				".KHK.KHK",
				".KKK.KKK",
				"........",
			}),
			compileOverworldGrid([]string{
				"..KKKK..",
				".KhhhhK.",
				".KsKsSK.",
				"KRRRRRRK",
				"KRmwwmRK",
				"KRmMMmRK",
				"KRgGGgRK",
				".KRmmRK.",
				"..KMKMK.",
				".KHK.KH.",
				".KK..KKK",
				"........",
			}),
		},
		"archer": {
			compileOverworldGrid([]string{
				"..KKKK..",
				".KgGGgK.",
				".KsKsSK.",
				".KeeeeK.",
				"KeEmmEeK",
				"KeEmmEKh",
				".KhGGhKh",
				".KeEEeK.",
				".KHK.KHK",
				".KhK.KhK",
				".KKK.KKK",
				"........",
			}),
			compileOverworldGrid([]string{
				"..KKKK..",
				".KgGGgK.",
				".KsKsSK.",
				".KeeeeK.",
				"KeEmmEeK",
				"KeEmmEKh",
				".KhGGhKh",
				".KeEEeK.",
				"..KHKHK.",
				".KhK.Kh.",
				".KK..KKK",
				"........",
			}),
		},
		"merchant": {
			compileOverworldGrid([]string{
				".KKKKKK.",
				"KrrggrrK",
				".KsKsSK.",
				".KggggK.",
				"KUuUUuUK",
				"KUuUUuUK",
				".KUggUK.",
				".KUUUUK.",
				".KHK.KHK",
				".KHK.KHK",
				".KKK.KKK",
				"........",
			}),
			compileOverworldGrid([]string{
				".KKKKKK.",
				"KrrggrrK",
				".KsKsSK.",
				".KggggK.",
				"KUuUUuUK",
				"KUuUUuUK",
				".KUggUK.",
				".KUUUUK.",
				"..KHKHK.",
				".KHK.KH.",
				".KK..KKK",
				"........",
			}),
		},
		"mage": {
			compileOverworldGrid([]string{
				"...KK...",
				"..KUUK..",
				".KggggK.",
				".KsKsSKc",
				"KUuUUuKh",
				"KUuGGuKh",
				".KUUUUKh",
				".KUUUUKh",
				".KUUUUKh",
				".KggggKh",
				".KKKKKK.",
				"........",
			}),
			compileOverworldGrid([]string{
				"...KK...",
				"..KUUK..",
				".KggggK.",
				".KsKsSKc",
				"KUuUUuKh",
				"KUuGGuKh",
				".KUUUUKh",
				".KUUUUKh",
				".KUUUUKh",
				".KgGGgKh",
				".KKKKKK.",
				"........",
			}),
		},
	}

	// 8x10 overworld monster sprites
	overworldMonsters = map[string]*image.RGBA{
		"slime": compileOverworldGrid([]string{
			"........",
			"..KKKK..",
			".KeweeK.",
			"KeKeKeEK",
			"KeeeeEEK",
			"KEEEEEEK",
			".KKKKKK.",
			"........",
		}),
		"wolf": compileOverworldGrid([]string{
			".K....K.",
			"KmKKKKmK",
			"KrKmmKrK",
			"KmmwwmmK",
			".KmmmmMK",
			".KMK.KMK",
			".KK...KK",
			"........",
		}),
		"goblin": compileOverworldGrid([]string{
			"..KKKK..",
			"KeeeeeeK",
			".KrKKrK.",
			".KhhhhKw",
			".KhGGhKw",
			".KHK.KHK",
			".KK...KK",
			"........",
		}),
		"rock_golem": compileOverworldGrid([]string{
			".KKKKKK.",
			"KmMMMMmK",
			"KMcKKcMK",
			"KMMmmMMK",
			"KMMMMMMK",
			".KMK.KMK",
			".KKK.KKK",
			"........",
		}),
		"pirate": compileOverworldGrid([]string{
			".KKKKKK.",
			"KMMwMMMK",
			".KrKsSK.",
			"KrrffrrK",
			".KUggUKw",
			".KHK.KHK",
			".KK...KK",
			"........",
		}),
		"sea_serpent": compileOverworldGrid([]string{
			"..KKKK..",
			".KcUUcK.",
			"KcKrKucK",
			".KuuccK.",
			"..KcUUcK",
			".KcUUcK.",
			"..KKKK..",
			"........",
		}),
		"skeleton": compileOverworldGrid([]string{
			"..KKKK..",
			".KffffK.",
			".KfKKfK.",
			".KffKffK",
			"..KffK.w",
			".KfK.KfK",
			".KK...KK",
			"........",
		}),
		"dark_knight": compileOverworldGrid([]string{
			".K.KK.K.",
			".KMMMMK.",
			".KMrKrK.",
			"KRMMMMRK",
			"KRmwwmRK",
			".KMK.KMK",
			".KKK.KKK",
			"........",
		}),
		"bandit": compileOverworldGrid([]string{
			"..KKKK..",
			".KRRRRK.",
			".KsKsSK.",
			"KhhGGhhK",
			".KhhhhK.",
			".KHK.KHK",
			".KK...KK",
			"........",
		}),
	}
)

func OverworldPlayerSprite(classID string, step int) *image.RGBA {
	frames, ok := overworldClasses[classID]
	if !ok {
		frames = overworldClasses["knight"]
	}
	return frames[step%2]
}

func OverworldMonsterSprite(monsterID string) *image.RGBA {
	if im, ok := overworldMonsters[monsterID]; ok {
		return im
	}
	return overworldMonsters["slime"]
}
