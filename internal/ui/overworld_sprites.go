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
	'l': ColWoodLight,
	'w': ColStoneLight,
	'm': ColStoneMid,
	'M': ColStoneDark,
	'r': ColCrimson,
	'R': ColCrimsonDrk,
	'g': ColGoldBright,
	'G': ColGoldDark,
	'e': ColGrassMid,
	'E': ColGrassDark,
	'L': ColGrassLight,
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
	// 12x18 high-detail overworld player sprites (2 walk frames each) matching 12x12 tile scale
	overworldClasses = map[string][2]*image.RGBA{
		"knight": {
			compileOverworldGrid([]string{
				"...KKKKKK...",
				"..KhhhhhhK..",
				"..KhsKssSK..",
				"..KhssssSK..",
				".KKRRRRRRKK.",
				"KRRmwwwwmRRK",
				"KRRmMwwMmRRK",
				"KRRmMMMMmRRK",
				"KRRgGGGGgRRK",
				".KRRmwwmRRK.",
				".KRRmwwmRRK.",
				"..KRMwwMRK..",
				"..KMwKKwMK..",
				"..KMK..KMK..",
				"..KHK..KHK..",
				"..KHK..KHK..",
				"..KKK..KKK..",
				"............",
			}),
			compileOverworldGrid([]string{
				"...KKKKKK...",
				"..KhhhhhhK..",
				"..KhsKssSK..",
				"..KhssssSK..",
				".KKRRRRRRKK.",
				"KRRmwwwwmRRK",
				"KRRmMwwMmRRK",
				"KRRmMMMMmRRK",
				"KRRgGGGGgRRK",
				".KRRmwwmRRK.",
				".KRRmwwmRRK.",
				"..KRMwwMRK..",
				"...KMwwMK...",
				"..KMK..KMK..",
				".KHK....KHK.",
				".KKK....KKK.",
				"............",
				"............",
			}),
		},
		"archer": {
			compileOverworldGrid([]string{
				"...KKKKKK...",
				"..KgGGGGgK..",
				"..KggGGggK..",
				"..KhsKssSK..",
				".KKeeeeeeKK.",
				"KeELeeeeLEKh",
				"KeEmmmmmEKhK",
				"KeEmmmmmEK.K",
				".KhhGGGGhhKK",
				"..KeEEEEeKhK",
				"..KeEEEEeK.K",
				"..KEEEEEKhK.",
				"..KHK..KHK..",
				"..KlK..KlK..",
				"..KHK..KHK..",
				"..KKK..KKK..",
				"............",
				"............",
			}),
			compileOverworldGrid([]string{
				"...KKKKKK...",
				"..KgGGGGgK..",
				"..KggGGggK..",
				"..KhsKssSK..",
				".KKeeeeeeKK.",
				"KeELeeeeLEKh",
				"KeEmmmmmEKhK",
				"KeEmmmmmEK.K",
				".KhhGGGGhhKK",
				"..KeEEEEeKhK",
				"..KeEEEEeK.K",
				"..KEEEEEKhK.",
				"...KHKHK....",
				"..KlK..KlK..",
				".KHK....KHK.",
				".KKK....KKK.",
				"............",
				"............",
			}),
		},
		"merchant": {
			compileOverworldGrid([]string{
				"..KKKKKKKK..",
				".KrrgggggrK.",
				".KrrrrrrrrK.",
				"..KhsKssSK..",
				".KKggggggKK.",
				"KUuuUUUUuuUK",
				"KUuuUUUUuuUK",
				"KUuuKggKuuUK",
				".KUUgGGgUUK.",
				"..KUUUUUUK..",
				"..KUUUUUUK..",
				"..KUUUUUUK..",
				"..KHK..KHK..",
				"..KHK..KHK..",
				"..KKK..KKK..",
				"............",
				"............",
				"............",
			}),
			compileOverworldGrid([]string{
				"..KKKKKKKK..",
				".KrrgggggrK.",
				".KrrrrrrrrK.",
				"..KhsKssSK..",
				".KKggggggKK.",
				"KUuuUUUUuuUK",
				"KUuuUUUUuuUK",
				"KUuuKggKuuUK",
				".KUUgGGgUUK.",
				"..KUUUUUUK..",
				"..KUUUUUUK..",
				"..KUUUUUUK..",
				"...KHKHK....",
				".KHK....KHK.",
				".KKK....KKK.",
				"............",
				"............",
				"............",
			}),
		},
		"mage": {
			compileOverworldGrid([]string{
				".....KK.....",
				"....KUUK....",
				"...KUUUUK...",
				"..KggggggK..",
				"..KhsKssSKc.",
				".KKuUUUUuKcc",
				"KUuuUggUuuKh",
				"KUuuUggUuuKh",
				".KUUUUUUUKh.",
				"..KUUUUUUKh.",
				"..KUUUUUUKh.",
				"..KUUUUUUKh.",
				"..KggggggKh.",
				"..KUUUUUUKh.",
				"..KKKKKKKK..",
				"...KK..KK...",
				"............",
				"............",
			}),
			compileOverworldGrid([]string{
				".....KK.....",
				"....KUUk....",
				"...KUUUUk...",
				"..KggggggK..",
				"..KhsKssSKc.",
				".KKuUUUUuKcc",
				"KUuuUggUuuKh",
				"KUuuUggUuuKh",
				".KUUUUUUUKh.",
				"..KUUUUUUKh.",
				"..KUUUUUUKh.",
				"..KUUUUUUKh.",
				"..KgGGGGgKh.",
				"..KUUUUUUKh.",
				"..KKKKKKKK..",
				"..KK....KK..",
				"............",
				"............",
			}),
		},
	}

	// 12x12 overworld monster sprites
	overworldMonsters = map[string]*image.RGBA{
		"slime": compileOverworldGrid([]string{
			"............",
			"....KKKK....",
			"..KKLLLLKK..",
			".KLLfLLeeeK.",
			"KLLKKLLeKKeK",
			"KLLKKLLeKKeK",
			"KLLeeeeeeeeK",
			"KLeeeeeeeeEK",
			".KEEEEEEEEK.",
			"..KKKKKKKK..",
			"............",
			"............",
		}),
		"wolf": compileOverworldGrid([]string{
			".KK......KK.",
			"KmmK....KmmK",
			"KmmKKKKKKmmK",
			"KmmmmmmmmmmK",
			"KmKrKmmKrKmK",
			"KmmmwwwwmmmK",
			".KmmKKKKmmMK",
			"..KmmmmmmMMK",
			"..KMMmmMMMK.",
			"..KMK..KMK..",
			"..KK....KK..",
			"............",
		}),
		"goblin": compileOverworldGrid([]string{
			"...KKKKKK...",
			"KKKeeeeeeKKK",
			"KeeEeeeeEeeK",
			".KKerKKerKK.",
			"...KeeeeK...",
			"..KKhhhhKKw.",
			".KhhKGGKhhw.",
			"..KKhhhhKKM.",
			"...KHK.KHK..",
			"..KKHK.KHKK.",
			"..KKK...KKK.",
			"............",
		}),
		"rock_golem": compileOverworldGrid([]string{
			"..KKKKKKKK..",
			".KmmMMMMmmK.",
			"KmmMMmmMMmmK",
			"KmMcKmmKcMmK",
			"KmMMMMMMMMmK",
			"KmmMMmmMMmmK",
			"KMMMmMMmMMMK",
			".KKKmMMmKKK.",
			"..KMM..MMK..",
			"..KMM..MMK..",
			"..KKK..KKK..",
			"............",
		}),
		"pirate": compileOverworldGrid([]string{
			"..KKKKKKKK..",
			".KMMKwwKMMK.",
			".KMMMMMMMMK.",
			"..KsrKssSK..",
			".KKrffffrKK.",
			"KrrrKggKrrKw",
			".KKKUUUUUKKM",
			"..KUUUUUUKh.",
			"..KHK..KHK..",
			"..KKK..KKK..",
			"............",
			"............",
		}),
		"sea_serpent": compileOverworldGrid([]string{
			"....KKKK....",
			"..KKcuucKK..",
			".KcuKrKuuKK.",
			".KcuuuffK...",
			"..KKuccuKK..",
			"....KcuuccK.",
			"..KKcuUUUccK",
			".KccuUKKUUcK",
			".KccUUK.KccK",
			"..KKKK...KK.",
			"............",
			"............",
		}),
		"skeleton": compileOverworldGrid([]string{
			"...KKKKKK...",
			"..KffffffK..",
			".KfKKffKKfK.",
			".KfKKffKKfK.",
			"..KffKKffK..",
			"..KKffffKK.w",
			".KffKffKffKw",
			"..KK.KfK.KKM",
			"....KfKfK.h.",
			"...KfK.KfK..",
			"...KK...KK..",
			"............",
		}),
		"dark_knight": compileOverworldGrid([]string{
			"..KK....KK..",
			".KMMKKKKMMK.",
			".KMMMMMMMMK.",
			".KMMrKKrMMK.",
			"KKRRRRRRRRKK",
			"KRRmMMMMmRRK",
			"KRRmMwwMmRRK",
			".KKmMMMMmKK.",
			"..KMMmmMMK..",
			"..KMK..KMK..",
			"..KKK..KKK..",
			"............",
		}),
		"bandit": compileOverworldGrid([]string{
			"...KKKKKK...",
			"..KRRRRRRK..",
			"..KRRMMRRK..",
			"..KMsKssMK..",
			".KKhhhhhhKK.",
			"KhhHKggKHhhK",
			".KKhhhhhhKK.",
			"..KHK..KHK..",
			"..KMK..KMK..",
			"..KKK..KKK..",
			"............",
			"............",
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
