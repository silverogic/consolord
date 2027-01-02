// Command sitproof renders offline P0 proof images for the tavern chair asset
// set and the seated chibi numeric prototype into proof/sit-p0/.
//
// Run from the repository root:
//
//	go run ./cmd/sitproof
//
// Proof images are deliberately not committed (see docs roadmap P0).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/gfx"
)

var (
	colCheckA = color.RGBA{0x9A, 0xA3, 0xAD, 0xFF}
	colCheckB = color.RGBA{0x84, 0x8D, 0x98, 0xFF}
	colCard   = color.RGBA{0x3B, 0x33, 0x2E, 0xFF}
	colGround = color.RGBA{0x2A, 0x22, 0x1D, 0xFF}
)

func loadPNG(path string) *image.RGBA {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		panic(fmt.Errorf("decode %s: %w", path, err))
	}
	out := image.NewRGBA(im.Bounds())
	draw.Draw(out, im.Bounds(), im, image.Point{}, draw.Src)
	return out
}

func savePNG(path string, im image.Image) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, im); err != nil {
		panic(err)
	}
	fmt.Println("wrote", path)
}

func scaleNN(src *image.RGBA, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	sb := src.Bounds()
	for y := 0; y < h; y++ {
		sy := sb.Min.Y + y*sb.Dy()/h
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sb.Dx()/w
			out.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return out
}

func flipH(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.SetRGBA(b.Max.X-1-x, y, src.RGBAAt(x, y))
		}
	}
	return out
}

func fillChecker(dst *image.RGBA, cell int) {
	b := dst.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := colCheckA
			if (x/cell+y/cell)%2 == 0 {
				c = colCheckB
			}
			dst.SetRGBA(x, y, c)
		}
	}
}

func fillRect(dst *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	draw.Draw(dst, image.Rect(x0, y0, x1, y1), &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func blit(dst *image.RGBA, src *image.RGBA, x, y int) {
	draw.Draw(dst, image.Rect(x, y, x+src.Bounds().Dx(), y+src.Bounds().Dy()), src, src.Bounds().Min, draw.Over)
}

func nrgbaToRGBA(src *image.NRGBA) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	draw.Draw(out, src.Bounds(), src, src.Bounds().Min, draw.Src)
	return out
}

// chairLayer loads and scales a chair PNG to its in-game TargetH of 32 HD px.
func chairLayer(propsDir, dir, layer string) *image.RGBA {
	src := loadPNG(filepath.Join(propsDir, "tavern_chair_"+dir+"_"+layer+".png"))
	return scaleNN(src, 32, 32)
}

// playerSprite renders the seated chibi and scales its 128x160 atelier canvas
// to the in-game interior display height of 72 HD px (58x72).
func playerSprite(spec data.AvatarSpec, dirName string, flip bool) *image.RGBA {
	dir := gfx.DirDown
	switch dirName {
	case "up":
		dir = gfx.DirUp
	case "side":
		dir = gfx.DirRight
	case "left":
		dir = gfx.DirLeft
	}
	im, err := gfx.RenderPoseRGBA(spec, gfx.SitP0Pose(dir))
	if err != nil {
		panic(err)
	}
	rgba := nrgbaToRGBA(im)
	scaled := scaleNN(rgba, int(math.Round(128.0*72.0/160.0)), 72)
	if flip || dirName == "left" {
		scaled = flipH(scaled)
	}
	return scaled
}

// compositeHD paints the seated composite at 1 HD px per unit: chair back ->
// seated player -> chair front, all anchored to the same FootX/FootY baseline.
func compositeHD(propsDir string, spec data.AvatarSpec, dirName string, w, h, cx, baseY int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	back := chairLayer(propsDir, dirName, "back")
	front := chairLayer(propsDir, dirName, "front")
	flip := dirName == "left"
	if flip {
		// left uses the side assets mirrored (P1 Flip:true contract)
		back = flipH(back)
		front = flipH(front)
	}
	player := playerSprite(spec, dirName, false)
	chairX := cx - back.Bounds().Dx()/2
	chairY := baseY - back.Bounds().Dy()
	blit(out, back, chairX, chairY)
	playerX := cx - player.Bounds().Dx()/2
	playerY := baseY - player.Bounds().Dy()
	blit(out, player, playerX, playerY)
	blit(out, front, chairX, chairY)
	return out
}

func card(spec data.AvatarSpec, dirName, propsDir string, scale float64) *image.RGBA {
	const w, h = 240, 300
	const cx, baseY = 120, 262
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRect(out, 0, 0, w, h, colCard)
	// checker field inset
	field := image.NewRGBA(image.Rect(0, 0, w-16, h-16))
	fillChecker(field, 12)
	blit(out, field, 8, 8)
	fillRect(out, 8, baseY, w-8, baseY+2, colGround)

	back := chairLayer(propsDir, dirName, "back")
	front := chairLayer(propsDir, dirName, "front")
	player := playerSprite(spec, dirName, false)
	flip := dirName == "left"
	if flip {
		back, front = flipH(back), flipH(front)
	}
	scaleSprite := func(src *image.RGBA) *image.RGBA {
		return scaleNN(src, int(math.Round(float64(src.Bounds().Dx())*scale)), int(math.Round(float64(src.Bounds().Dy())*scale)))
	}
	b := scaleSprite(back)
	p := scaleSprite(player)
	f := scaleSprite(front)
	baseS := baseY
	blit(out, b, cx-b.Bounds().Dx()/2, baseS-b.Bounds().Dy())
	blit(out, p, cx-p.Bounds().Dx()/2, baseS-p.Bounds().Dy())
	blit(out, f, cx-f.Bounds().Dx()/2, baseS-f.Bounds().Dy())
	return out
}

func zoom4(spec data.AvatarSpec, dirName, propsDir string) *image.RGBA {
	comp := compositeHD(propsDir, spec, dirName, 96, 88, 48, 80)
	big := scaleNN(comp, comp.Bounds().Dx()*4, comp.Bounds().Dy()*4)
	out := image.NewRGBA(big.Bounds())
	fillChecker(out, 16)
	// composite is transparent; draw over checker
	draw.Draw(out, out.Bounds(), big, image.Point{}, draw.Over)
	// ground baseline at baseY=80 -> y=320
	fillRect(out, 0, 80*4, out.Bounds().Dx(), 80*4+2, colGround)
	return out
}

func makeChairSheet(propsDir string) *image.RGBA {
	dirs := []string{"down", "up", "side"}
	const cell = 56 * 4
	const pad = 12
	const cols, rows = 3, 3
	w := cols*cell + (cols+1)*pad
	h := rows*cell + (rows+1)*pad
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	fillChecker(out, 8)
	for col, d := range dirs {
		back := loadPNG(filepath.Join(propsDir, "tavern_chair_"+d+"_back.png"))
		front := loadPNG(filepath.Join(propsDir, "tavern_chair_"+d+"_front.png"))
		comp := image.NewRGBA(image.Rect(0, 0, 56, 56))
		blit(comp, back, 0, 0)
		blit(comp, front, 0, 0)
		x := pad + col*(cell+pad)
		blit(out, scaleNN(back, cell, cell), x, pad)
		blit(out, scaleNN(front, cell, cell), x, pad+cell+pad)
		blit(out, scaleNN(comp, cell, cell), x, pad+2*(cell+pad))
	}
	return out
}

func makeTableCompare(propsDir string) *image.RGBA {
	oldT := loadPNG(filepath.Join(propsDir, "tavern_table.png"))
	plain := loadPNG(filepath.Join(propsDir, "tavern_table_plain.png"))
	// render both at their proposed TargetH: old 64, plain 56
	oldH := 64
	oldW := int(math.Round(float64(oldT.Bounds().Dx()) * float64(oldH) / float64(oldT.Bounds().Dy())))
	newH := 56
	newW := int(math.Round(float64(plain.Bounds().Dx()) * float64(newH) / float64(plain.Bounds().Dy())))
	oldS := scaleNN(oldT, oldW, oldH)
	newS := scaleNN(plain, newW, newH)
	// 4x zoom side by side on checker
	const gap = 24
	w := (oldS.Bounds().Dx() + newS.Bounds().Dx()) * 4 / 2
	_ = w
	sheet := image.NewRGBA(image.Rect(0, 0, 900, 360))
	fillChecker(sheet, 16)
	oldZ := scaleNN(oldS, oldS.Bounds().Dx()*4, oldS.Bounds().Dy()*4)
	newZ := scaleNN(newS, newS.Bounds().Dx()*4, newS.Bounds().Dy()*4)
	blit(sheet, oldZ, 20, 340-oldZ.Bounds().Dy())
	blit(sheet, newZ, 20+oldZ.Bounds().Dx()+gap, 340-newZ.Bounds().Dy())
	fillRect(sheet, 0, 340, 900, 342, colGround)
	return sheet
}

func main() {
	outDir := flag.String("out", filepath.Join("proof", "sit-p0"), "proof output directory")
	propsDir := flag.String("props", filepath.Join("internal", "gfx", "assets", "sprites", "props"), "props asset directory")
	flag.Parse()

	adventurer := data.AvatarSpec{
		Skin: "light", Face: "calm", HairStyle: "short_cut", HairColor: "brown",
		Headgear: "none", Outfit: "merchant_coat", Weapon: "merchant_dagger",
	}
	baldRobe := data.AvatarSpec{
		Skin: "tan", Face: "calm", HairStyle: "bald", Headgear: "none",
		Outfit: "mage_robe",
	}
	baldBase := data.AvatarSpec{
		Skin: "light", Face: "calm", HairStyle: "bald", Headgear: "none",
	}

	// 1. chair asset sheet (all 6 layers + assembled composite per direction)
	savePNG(filepath.Join(*outDir, "chair_assets.png"), makeChairSheet(*propsDir))

	// 2. seated composites at 240px card scale (3 cards: equipped, bald+robe, bald base)
	cardScale := 240.0 / 72.0
	renderStrip := func(dirName string) *image.RGBA {
		cards := []*image.RGBA{
			card(adventurer, dirName, *propsDir, cardScale),
			card(baldRobe, dirName, *propsDir, cardScale),
			card(baldBase, dirName, *propsDir, cardScale),
		}
		strip := image.NewRGBA(image.Rect(0, 0, 240*len(cards), 300))
		for i, c := range cards {
			blit(strip, c, i*240, 0)
		}
		return strip
	}
	savePNG(filepath.Join(*outDir, "seated_down_240.png"), renderStrip("down"))
	savePNG(filepath.Join(*outDir, "seated_side_240.png"), renderStrip("side"))
	savePNG(filepath.Join(*outDir, "seated_up_240.png"), renderStrip("up"))

	// 3. 4x pixel zoom composites (adventurer | bald robe | bald base)
	zoomStrip := func(dirName string) *image.RGBA {
		panels := []*image.RGBA{
			zoom4(adventurer, dirName, *propsDir),
			zoom4(baldRobe, dirName, *propsDir),
			zoom4(baldBase, dirName, *propsDir),
		}
		w := 0
		for _, p := range panels {
			w += p.Bounds().Dx()
		}
		strip := image.NewRGBA(image.Rect(0, 0, w, panels[0].Bounds().Dy()))
		x := 0
		for _, p := range panels {
			blit(strip, p, x, 0)
			x += p.Bounds().Dx()
		}
		return strip
	}
	savePNG(filepath.Join(*outDir, "seated_down_4x.png"), zoomStrip("down"))
	savePNG(filepath.Join(*outDir, "seated_side_4x.png"), zoomStrip("side"))
	savePNG(filepath.Join(*outDir, "seated_up_4x.png"), zoomStrip("up"))

	// 4. standing vs seated comparison (left-to-right: standing / seated) at 240 card scale
	standingCard := func(spec data.AvatarSpec, dirName string) *image.RGBA {
		const w, h = 240, 300
		const cx, baseY = 120, 262
		out := image.NewRGBA(image.Rect(0, 0, w, h))
		fillRect(out, 0, 0, w, h, colCard)
		field := image.NewRGBA(image.Rect(0, 0, w-16, h-16))
		fillChecker(field, 12)
		blit(out, field, 8, 8)
		fillRect(out, 8, baseY, w-8, baseY+2, colGround)
		dir := gfx.DirDown
		if dirName == "side" {
			dir = gfx.DirRight
		} else if dirName == "up" {
			dir = gfx.DirUp
		}
		im, err := gfx.RenderPoseRGBA(spec, gfx.MotionPose{Facing: dir, Frame: "idle"})
		if err != nil {
			panic(err)
		}
		p := scaleNN(nrgbaToRGBA(im), int(math.Round(128.0*72.0/160.0)), 72)
		ps := scaleNN(p, int(math.Round(float64(p.Bounds().Dx())*cardScale)), int(math.Round(float64(p.Bounds().Dy())*cardScale)))
		blit(out, ps, cx-ps.Bounds().Dx()/2, baseY-ps.Bounds().Dy())
		return out
	}
	compare := image.NewRGBA(image.Rect(0, 0, 240*4, 300))
	blit(compare, standingCard(adventurer, "down"), 0, 0)
	blit(compare, card(adventurer, "down", *propsDir, cardScale), 240, 0)
	blit(compare, standingCard(baldRobe, "side"), 480, 0)
	blit(compare, card(baldRobe, "side", *propsDir, cardScale), 720, 0)
	savePNG(filepath.Join(*outDir, "sit_vs_stand_240.png"), compare)

	// 5. standalone table prototype comparison (old baked-stool table vs plain)
	savePNG(filepath.Join(*outDir, "table_plain_compare.png"), makeTableCompare(*propsDir))

	fmt.Println("P0 pose numbers:", gfx.SitP0Numbers())
}
