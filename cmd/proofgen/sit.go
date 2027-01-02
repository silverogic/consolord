package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
)

// --- Sit P1 proof helpers ---------------------------------------------------

func sitAdventurerSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none",
		HairStyle: "short_cut", HairColor: "brown", Headgear: "none",
		Skin: "light", Outfit: "merchant_coat", Weapon: "merchant_dagger",
	}
}

func sitBaldBaseSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none",
		HairStyle: "bald", Headgear: "none", Skin: "warm",
	}
}

func sitBaldRobeSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none",
		HairStyle: "bald", Headgear: "none", Skin: "tan",
		Outfit: "mage_robe",
	}
}

func sitKnightSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none",
		HairStyle: "short", HairColor: "black", Head: "iron_helm", Headgear: "none",
		Skin: "warm", Outfit: "knight_plate", Back: "crimson_cloak", Weapon: "knight_sword",
	}
}

func sitArcherSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none",
		HairStyle: "ponytail", HairColor: "ginger", Head: "ranger_hood", Headgear: "none",
		Skin: "tan", Outfit: "archer_tunic", Back: "green_cloak", Weapon: "archer_bow",
	}
}

func sitMageSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "long", BeardColor: "silver",
		HairStyle: "long_wavy", HairColor: "silver", Head: "wizard_hat", Headgear: "none",
		Skin: "pale", Outfit: "mage_robe", Back: "blue_cloak", Weapon: "mage_staff",
	}
}

func sitMerchantSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "cheerful", Face: "cheerful", Beard: "mustache", BeardColor: "brown",
		HairStyle: "curly_messy", HairColor: "brown", Head: "tricorn_hat", Headgear: "none",
		Skin: "warm", Outfit: "merchant_coat", Back: "pack", Weapon: "merchant_dagger",
	}
}

func sitStrawHatSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "spectacles", Face: "spectacles", Beard: "none",
		HairStyle: "slicked_back", HairColor: "black", Head: "straw_hat", Headgear: "none",
		Skin: "bronze", Outfit: "miller_tunic", Weapon: "spyglass",
	}
}

func nrgbaToRGBAProof(src *image.NRGBA) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	draw.Draw(out, src.Bounds(), src, src.Bounds().Min, draw.Src)
	return out
}

func proofSitPose(dir gfx.FacingDir, phase int) gfx.MotionPose {
	return gfx.MotionPose{
		Action: gfx.MotionSit, Phase: phase, Frame: "sit", Facing: dir, ScaleY: 1, Sit: 1,
	}
}

func renderSitSeated(spec data.AvatarSpec, dir gfx.FacingDir, phase int) *image.RGBA {
	im, err := gfx.RenderPoseRGBA(spec, proofSitPose(dir, phase))
	if err != nil {
		panic(err)
	}
	return nrgbaToRGBAProof(im)
}

func renderSitStanding(spec data.AvatarSpec, dir gfx.FacingDir) *image.RGBA {
	im, err := gfx.RenderPoseRGBA(spec, gfx.MotionPose{Frame: "idle", Facing: dir, ScaleY: 1})
	if err != nil {
		panic(err)
	}
	return nrgbaToRGBAProof(im)
}

// livePlayerSprite scales the 128x160 character to the in-game 72 HD px display
// (uniform 0.45 downscale, 58x72 nearest box).
func livePlayerSprite(src *image.RGBA) *image.RGBA {
	return scaleNN(src, 58, 72)
}

func loadChairLayer(cache map[string]*image.RGBA, id string, h int) *image.RGBA {
	key := fmt.Sprintf("%s@%d", id, h)
	if sp, ok := cache[key]; ok {
		return sp
	}
	src := loadPNG("internal/gfx/assets/sprites/props/" + id + ".png")
	w := int(math.Round(float64(src.Bounds().Dx()) * float64(h) / float64(src.Bounds().Dy())))
	sp := scaleNN(src, w, h)
	cache[key] = sp
	return sp
}

func chairVariant(dirName string) string {
	if dirName == "left" || dirName == "right" {
		return "side"
	}
	return dirName
}

// liveComposite blits chair back -> seated player -> chair front using the
// live explore formula: chair box bottom at footY, player box bottom at
// footY+4 (the standing bob offset) and target heights 32 / 72 HD px.
func blitSeatComposite(dst *image.RGBA, cache map[string]*image.RGBA, spec data.AvatarSpec, dirName string, footX, footY int, scale float64) {
	dir := gfx.DirDown
	switch dirName {
	case "up":
		dir = gfx.DirUp
	case "right":
		dir = gfx.DirRight
	case "left":
		dir = gfx.DirLeft
	}
	variant := chairVariant(dirName)
	back := loadChairLayer(cache, "tavern_chair_"+variant+"_back", int(math.Round(32*scale)))
	front := loadChairLayer(cache, "tavern_chair_"+variant+"_front", int(math.Round(32*scale)))
	if dirName == "left" {
		back = flipHProof(back)
		front = flipHProof(front)
	}
	player := livePlayerSprite(renderSitSeated(spec, dir, 250))
	player = scaleNN(player, int(math.Round(58*scale)), int(math.Round(72*scale)))
	seatX := float64(footX)
	switch dirName {
	case "right":
		seatX -= game.SeatSideSitInsetPx * scale
	case "left":
		seatX += game.SeatSideSitInsetPx * scale
	}
	chairX := int(math.Round(float64(footX)))
	playerX := int(math.Round(seatX))
	baseY := int(math.Round(float64(footY)))
	chairY := baseY - back.Bounds().Dy()
	playerY := baseY + int(math.Round(4*scale)) - player.Bounds().Dy()
	blit(dst, back, chairX-back.Bounds().Dx()/2, chairY)
	blit(dst, player, playerX-player.Bounds().Dx()/2, playerY)
	blit(dst, front, chairX-front.Bounds().Dx()/2, chairY)
}

func flipHProof(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.SetRGBA(b.Max.X-1-x, y, src.RGBAAt(x, y))
		}
	}
	return out
}

func fillCheckerProof(dst *image.RGBA, cell int) {
	colA := color.RGBA{0x9A, 0xA3, 0xAD, 0xFF}
	colB := color.RGBA{0x84, 0x8D, 0x98, 0xFF}
	b := dst.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := colA
			if (x/cell+y/cell)%2 == 0 {
				c = colB
			}
			dst.SetRGBA(x, y, c)
		}
	}
}

func sitCard(spec data.AvatarSpec, dirName string, cardScale float64) *image.RGBA {
	const w, h = 240, 300
	const cx, baseY = 120, 262
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.RGBA{0x3B, 0x33, 0x2E, 0xFF}), image.Point{}, draw.Src)
	field := image.NewRGBA(image.Rect(0, 0, w-16, h-16))
	fillCheckerProof(field, 12)
	blit(out, field, 8, 8)
	draw.Draw(out, image.Rect(8, baseY, w-8, baseY+2), image.NewUniform(color.RGBA{0x2A, 0x22, 0x1D, 0xFF}), image.Point{}, draw.Src)
	cache := map[string]*image.RGBA{}
	blitSeatComposite(out, cache, spec, dirName, cx, baseY, cardScale)
	return out
}

func renderSitChair4Dir(outDir string) {
	chars := []data.AvatarSpec{sitAdventurerSpec(), sitBaldBaseSpec(), sitBaldRobeSpec()}
	dirs := []string{"down", "up", "right", "left"}
	cardScale := 240.0 / 72.0
	// Save a dedicated bald 4-direction strip (240 px display height).
	baldStrip := image.NewRGBA(image.Rect(0, 0, 240*4, 300))
	for i, d := range dirs {
		blit(baldStrip, sitCard(sitBaldBaseSpec(), d, cardScale), i*240, 0)
	}
	savePNG(outDir+"/sit_bald_4dir_240.png", baldStrip)

	sheet := image.NewRGBA(image.Rect(0, 0, 240*len(dirs), 300*len(chars)))
	for row, spec := range chars {
		for col, d := range dirs {
			blit(sheet, sitCard(spec, d, cardScale), col*240, row*300)
		}
	}
	savePNG(outDir+"/sit_chair_4dir.png", sheet)
}

func renderSitGearMatrix(outDir string) {
	specs := []struct {
		name string
		spec data.AvatarSpec
	}{
		{"bald_base", sitBaldBaseSpec()},
		{"bald_robe", sitBaldRobeSpec()},
		{"adventurer", sitAdventurerSpec()},
		{"knight", sitKnightSpec()},
		{"archer", sitArcherSpec()},
		{"mage", sitMageSpec()},
		{"merchant", sitMerchantSpec()},
		{"strawhat", sitStrawHatSpec()},
	}
	dirs := []string{"down", "right"}
	const cw, ch = 150, 200
	baseY := 182
	scale := 150.0 / 72.0 // ~2.08x HD, room for chair
	sheet := image.NewRGBA(image.Rect(0, 0, cw*len(specs), ch*len(dirs)))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x3B, 0x33, 0x2E, 0xFF}), image.Point{}, draw.Src)
	cache := map[string]*image.RGBA{}
	for row, d := range dirs {
		for col, item := range specs {
			cell := image.NewRGBA(image.Rect(0, 0, cw, ch))
			fillCheckerProof(cell, 10)
			blitSeatComposite(cell, cache, item.spec, d, cw/2, baseY, scale)
			blit(sheet, cell, col*cw, row*ch)
		}
	}
	savePNG(outDir+"/sit_gear_matrix.png", sheet)
}

func renderSitTransition(outDir string) {
	rows := []struct {
		dirName string
		dir     gfx.FacingDir
	}{
		{"down", gfx.DirDown},
		{"right", gfx.DirRight},
	}
	const cellW, cellH = 64, 96
	const scale = 2
	// 6 enter frames + 8 idle breathing frames + 6 stand frames.
	const enterN, idleN, standN = 6, 8, 6
	cols := enterN + idleN + standN
	sheet := image.NewRGBA(image.Rect(0, 0, cellW*scale*cols, cellH*scale*len(rows)))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x2A, 0x22, 0x1D, 0xFF}), image.Point{}, draw.Src)
	cache := map[string]*image.RGBA{}
	spec := sitAdventurerSpec()
	for row, r := range rows {
		hm := gfx.NewHumanoidMotion(0)
		hm.SetFacing(r.dir)
		hm.Trigger(gfx.MotionSit, 0, 0)
		var poses []gfx.MotionPose
		for k := 0; k < enterN; k++ {
			poses = append(poses, hm.Pose(k))
			hm.Update()
		}
		for k := 0; k < idleN; k++ {
			poses = append(poses, hm.Pose(k*15))
		}
		hm.Trigger(gfx.MotionStand, 0, 0)
		for k := 0; k < standN; k++ {
			poses = append(poses, hm.Pose(k))
			hm.Update()
		}
		for col, pose := range poses {
			im, err := gfx.RenderPoseRGBA(spec, pose)
			if err != nil {
				panic(err)
			}
			cell := image.NewRGBA(image.Rect(0, 0, cellW, cellH))
			// composite chair + character into the cell
			variant := chairVariant(r.dirName)
			back := loadChairLayer(cache, "tavern_chair_"+variant+"_back", 32)
			front := loadChairLayer(cache, "tavern_chair_"+variant+"_front", 32)
			player := scaleNN(nrgbaToRGBAProof(im), 58, 72)
			chairX, playerX, baseY := cellW/2, cellW/2, 84
			switch r.dirName {
			case "right":
				playerX -= int(math.Round(game.SeatSideSitInsetPx))
			case "left":
				playerX += int(math.Round(game.SeatSideSitInsetPx))
			}
			blit(cell, back, chairX-back.Bounds().Dx()/2, baseY-back.Bounds().Dy())
			blit(cell, player, playerX-player.Bounds().Dx()/2, baseY+4-player.Bounds().Dy())
			blit(cell, front, chairX-front.Bounds().Dx()/2, baseY-front.Bounds().Dy())
			blit(sheet, scaleNN(cell, cellW*scale, cellH*scale), col*cellW*scale, row*cellH*scale)
		}
	}
	savePNG(outDir+"/sit_transition.png", sheet)
}

func renderSitTavernZoom(outDir string) {
	dirName := "down"
	back := loadChairLayer(map[string]*image.RGBA{}, "tavern_chair_"+dirName+"_back", 32)
	front := loadChairLayer(map[string]*image.RGBA{}, "tavern_chair_"+dirName+"_front", 32)
	player := livePlayerSprite(renderSitSeated(sitAdventurerSpec(), gfx.DirDown, 250))
	const pw, ph = 96, 88
	const cx, baseY = 48, 76
	panelBg := color.RGBA{0x2A, 0x22, 0x1D, 0xFF}
	makePanel := func(kind string) *image.RGBA {
		p := image.NewRGBA(image.Rect(0, 0, pw, ph))
		draw.Draw(p, p.Bounds(), image.NewUniform(panelBg), image.Point{}, draw.Src)
		// floor line
		draw.Draw(p, image.Rect(0, baseY, pw, baseY+1), image.NewUniform(color.RGBA{0x14, 0x10, 0x0E, 0xFF}), image.Point{}, draw.Src)
		switch kind {
		case "back":
			blit(p, back, cx-back.Bounds().Dx()/2, baseY-back.Bounds().Dy())
		case "player":
			blit(p, player, cx-player.Bounds().Dx()/2, baseY+4-player.Bounds().Dy())
		case "front":
			blit(p, front, cx-front.Bounds().Dx()/2, baseY-front.Bounds().Dy())
		default:
			blit(p, back, cx-back.Bounds().Dx()/2, baseY-back.Bounds().Dy())
			blit(p, player, cx-player.Bounds().Dx()/2, baseY+4-player.Bounds().Dy())
			blit(p, front, cx-front.Bounds().Dx()/2, baseY-front.Bounds().Dy())
		}
		return scaleNN(p, pw*4, ph*4)
	}
	panels := []*image.RGBA{makePanel("back"), makePanel("player"), makePanel("front"), makePanel("composite")}
	sheet := image.NewRGBA(image.Rect(0, 0, panels[0].Bounds().Dx()*len(panels), panels[0].Bounds().Dy()))
	for i, p := range panels {
		blit(sheet, p, i*p.Bounds().Dx(), 0)
	}
	savePNG(outDir+"/sit_tavern_zoom.png", sheet)
}

func renderSitTavernScene(rows []string) *image.RGBA {
	tm := interiorMap(rows)
	img := gfx.RenderHDInteriorRGBA(tm, game.ZoneTavern)
	propCache := map[string]*image.RGBA{}
	type layerItem struct {
		sp      *image.RGBA
		footX   float64
		groundY float64
		layer   int
		seq     int
	}
	var items []layerItem
	seq := 0
	props := gfx.InteriorProps(tm, game.ZoneTavern)
	for _, p := range props {
		sp := propCache[p.ID]
		if sp == nil {
			sp = loadPNG("internal/gfx/assets/sprites/props/" + p.ID + ".png")
			propCache[p.ID] = sp
		}
		h := int(math.Round(p.TargetH))
		w := int(math.Round(float64(sp.Bounds().Dx()) * p.TargetH / float64(sp.Bounds().Dy())))
		items = append(items, layerItem{sp: scaleNN(sp, w, h), footX: p.FootX, groundY: p.FootY, layer: p.Layer, seq: seq})
		seq++
	}
	seats := map[string]game.Seat{}
	for _, s := range game.SeatsForMap(tm, game.ZoneTavern) {
		seats[s.ID] = s
	}
	for _, s := range []struct {
		seatID string
		spec   data.AvatarSpec
		dir    gfx.FacingDir
	}{
		{"tavern:13,5", sitAdventurerSpec(), gfx.DirDown},
		{"tavern:13,7", sitBaldBaseSpec(), gfx.DirUp},
		{"tavern:12,6", sitBaldRobeSpec(), gfx.DirRight},
		{"tavern:14,6", sitKnightSpec(), gfx.DirLeft},
		{"tavern:4,3", sitMageSpec(), gfx.DirDown},
		{"tavern:22,10", sitStrawHatSpec(), gfx.DirUp},
		{"tavern:3,9", sitMerchantSpec(), gfx.DirRight},
		{"tavern:23,9", sitArcherSpec(), gfx.DirLeft},
	} {
		seat, ok := seats[s.seatID]
		if !ok {
			continue
		}
		sp := livePlayerSprite(renderSitSeated(s.spec, s.dir, 250))
		items = append(items, layerItem{sp: sp, footX: seat.SitFootX, groundY: seat.SitFootY, layer: 0, seq: seq})
		seq++
	}
	for _, s := range []struct {
		spec   data.AvatarSpec
		dir    gfx.FacingDir
		tx, ty int
	}{
		{sitKnightSpec(), gfx.DirDown, 13, 4},
		{sitBaldBaseSpec(), gfx.DirDown, 13, 8},
		{sitMerchantSpec(), gfx.DirLeft, 15, 8},
	} {
		sp := livePlayerSprite(renderSitStanding(s.spec, s.dir))
		items = append(items, layerItem{
			sp: sp, footX: float64(s.tx*32 + 16), groundY: float64(s.ty*32 + 30), layer: 0, seq: seq,
		})
		seq++
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].groundY != items[j].groundY {
			return items[i].groundY < items[j].groundY
		}
		if items[i].layer != items[j].layer {
			return items[i].layer < items[j].layer
		}
		return items[i].seq < items[j].seq
	})
	for _, it := range items {
		b := it.sp.Bounds()
		x0 := int(math.Round(it.footX - float64(b.Dx())*0.5))
		y0 := int(math.Round(it.groundY - float64(b.Dy())))
		// Standing/seated characters are 58x72 and use the live +4 bob offset,
		// while props (chairs/table) are taller or 32/56 px high.
		if b.Dy() == 72 {
			y0 += 4
		}
		blit(img, it.sp, x0, y0)
	}
	return img
}

func renderSitTavernYsort(outDir string) {
	scene := renderSitTavernScene(game.TavernInteriorRows())
	savePNG(outDir+"/sit_tavern_ysort.png", scene)
	// Center-table close-up (tiles x 9..17, y 3..10) at 2x for 240px-scale reading.
	crop := image.Rect(9*32, 3*32, 18*32, 11*32)
	sub := image.NewRGBA(image.Rect(0, 0, crop.Dx(), crop.Dy()))
	draw.Draw(sub, sub.Bounds(), scene, crop.Min, draw.Src)
	savePNG(outDir+"/sit_tavern_center.png", scaleNN(sub, crop.Dx()*2, crop.Dy()*2))
}

// renderSitP1Proof writes the P1 proof sheets under outDir.
func renderSitP1Proof(outDir string) {
	renderSitChair4Dir(outDir)
	renderSitGearMatrix(outDir)
	renderSitTransition(outDir)
	renderSitTavernZoom(outDir)
	renderSitTavernYsort(outDir)
}
