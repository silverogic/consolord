// Command chapelpewsproof renders offline proof sheets for the chapel pew
// spacing, up-facing sittable pews and seated layering into proof/chapel-pews.
//
// Run from the repository root:
//
//	go run ./cmd/chapelpewsproof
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
	"sort"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/game"
	"github.com/silverogic/consolord/internal/gfx"
)

const tilePx = 32

// oldChapelRows is the pre-change 29x19 chapel layout (18 single-tile 'p'
// pews crammed 1 tile apart) embedded only for the before proof.
var oldChapelRows = []string{
	"#############################",
	"###########.......###########",
	"#########...........#########",
	"#######...............#######",
	"#..........DDDBDDD..........#",
	"#..........DDDTDDD..........#",
	"#.........L.SSSSS.L.........#",
	"#............CKC............#",
	"#............CCC............#",
	"#......p.p.p.CCC.p.p.p......#",
	"#............CCC............#",
	"#......p.p.p.CCC.p.p.p......#",
	"#............CCC............#",
	"#......p.p.p.CCC.p.p.p......#",
	"#............CCC............#",
	"#.........f..CCC..f.........#",
	"#....L.......CCC.......L....#",
	"#............C@C............#",
	"#############<<<#############",
}

func main() {
	outDir := flag.String("out", filepath.Join("proof", "chapel-pews"), "output directory")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		panic(err)
	}
	renderAll(*outDir)
}

func tileMap(rows []string) *game.TileMap {
	tm := &game.TileMap{Width: len([]rune(rows[0])), Height: len(rows)}
	tm.Tiles = make([][]rune, tm.Height)
	tm.BaseTiles = make([][]rune, tm.Height)
	for y, r := range rows {
		rr := []rune(r)
		tm.Tiles[y] = make([]rune, len(rr))
		tm.BaseTiles[y] = make([]rune, len(rr))
		copy(tm.Tiles[y], rr)
		copy(tm.BaseTiles[y], rr)
	}
	return tm
}

// --- avatar specs ----------------------------------------------------------

func baldBaseSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none", HairStyle: "bald", Headgear: "none",
		Skin: "warm", Outfit: "miller_tunic",
	}
}

func baldRobeSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none", HairStyle: "bald", Headgear: "none",
		Skin: "tan", Outfit: "mage_robe",
	}
}

func adventurerSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none", HairStyle: "short_cut", HairColor: "brown",
		Headgear: "none", Skin: "light", Outfit: "merchant_coat", Weapon: "merchant_dagger",
	}
}

func knightSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none", HairStyle: "short", HairColor: "black",
		Head: "iron_helm", Headgear: "none", Skin: "warm", Outfit: "knight_plate",
		Back: "crimson_cloak", Weapon: "knight_sword",
	}
}

func archerSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "none", HairStyle: "ponytail", HairColor: "ginger",
		Head: "ranger_hood", Headgear: "none", Skin: "tan", Outfit: "archer_tunic",
		Back: "green_cloak", Weapon: "archer_bow",
	}
}

func mageSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "calm", Face: "calm", Beard: "long", BeardColor: "silver",
		HairStyle: "long_wavy", HairColor: "silver", Head: "wizard_hat", Headgear: "none",
		Skin: "pale", Outfit: "mage_robe", Back: "blue_cloak", Weapon: "mage_staff",
	}
}

func merchantSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "cheerful", Face: "cheerful", Beard: "mustache", BeardColor: "brown",
		HairStyle: "curly_messy", HairColor: "brown", Head: "tricorn_hat", Headgear: "none",
		Skin: "warm", Outfit: "merchant_coat", Back: "pack", Weapon: "merchant_dagger",
	}
}

func strawHatSpec() data.AvatarSpec {
	return data.AvatarSpec{
		BodyType: "balanced", FaceShape: "oval", Eyes: "normal", Brows: "normal",
		Expression: "spectacles", Face: "spectacles", Beard: "none", HairStyle: "slicked_back",
		HairColor: "black", Head: "straw_hat", Headgear: "none", Skin: "bronze",
		Outfit: "miller_tunic", Weapon: "spyglass",
	}
}

// --- image helpers ---------------------------------------------------------

func loadPNG(path string) *image.RGBA {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	im, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		panic(err)
	}
	out := image.NewRGBA(im.Bounds())
	draw.Draw(out, im.Bounds(), im, im.Bounds().Min, draw.Src)
	return out
}

func savePNG(path string, im *image.RGBA) {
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

func blit(dst *image.RGBA, src *image.RGBA, x, y int) {
	draw.Draw(dst, image.Rect(x, y, x+src.Bounds().Dx(), y+src.Bounds().Dy()), src, src.Bounds().Min, draw.Over)
}

func fillBG(dst *image.RGBA, c color.RGBA) {
	draw.Draw(dst, dst.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
}

func drawLabel(dst *image.RGBA, x, y int, text string, c color.RGBA) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(c),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

func crop(src *image.RGBA, r image.Rectangle) *image.RGBA {
	r = r.Intersect(src.Bounds())
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), src, r.Min, draw.Src)
	return out
}

// --- chapel scene renderer (mirrors live drawExplore Y-sort) ----------------

type sceneActor struct {
	spec  data.AvatarSpec
	pose  gfx.MotionPose
	footX float64
	footY float64
	layer int
	// pewSeat draws with the live player box bottom on the bench baseline
	// (no +4 standing-bob offset) so tucked feet stay behind the pew base.
	pewSeat bool
}

type sceneOpts struct {
	legacyPew bool
	night     bool
	prompt    bool
	title     string
}

type renderLayer struct {
	sp      *image.RGBA
	footX   float64
	groundY float64
	layer   int
	seq     int
	shift   int
}

var spriteCache = map[string]*image.RGBA{}

func propScaled(id string, targetH float64) *image.RGBA {
	key := fmt.Sprintf("%s@%.0f", id, targetH)
	if sp, ok := spriteCache[key]; ok {
		return sp
	}
	src := loadPNG(filepath.Join("internal", "gfx", "assets", "sprites", "props", id+".png"))
	h := int(math.Round(targetH))
	w := int(math.Round(float64(src.Bounds().Dx()) * targetH / float64(src.Bounds().Dy())))
	sp := scaleNN(src, w, h)
	spriteCache[key] = sp
	return sp
}

func livePlayerSprite(spec data.AvatarSpec, pose gfx.MotionPose) *image.RGBA {
	im, err := gfx.RenderPoseRGBA(spec, pose)
	if err != nil {
		panic(err)
	}
	rgba := image.NewRGBA(im.Bounds())
	draw.Draw(rgba, rgba.Bounds(), im, im.Bounds().Min, draw.Src)
	return scaleNN(rgba, 58, 72)
}

func legacyChapelProps(tm *game.TileMap) []gfx.InteriorProp {
	var props []gfx.InteriorProp
	for y := 0; y < tm.Height && y < len(tm.Tiles); y++ {
		for x := 0; x < len(tm.Tiles[y]); x++ {
			cx := float64(x*tilePx + tilePx/2)
			baseY := float64(y*tilePx + 30)
			switch tm.Tiles[y][x] {
			case 'T':
				props = append(props, gfx.InteriorProp{ID: "chapel_pulpit", TileX: x, TileY: y, FootX: cx, FootY: baseY, TargetH: 84, AnchorX: 0.5})
			case 'p':
				props = append(props, gfx.InteriorProp{ID: "chapel_pew", TileX: x, TileY: y, FootX: cx, FootY: baseY, TargetH: 56, AnchorX: 0.5})
			case 'L':
				props = append(props, gfx.InteriorProp{ID: "chapel_candelabra", TileX: x, TileY: y, FootX: cx, FootY: baseY, TargetH: 72, AnchorX: 0.5})
			case 'f':
				props = append(props, gfx.InteriorProp{ID: "chapel_font", TileX: x, TileY: y, FootX: cx, FootY: float64(y*tilePx + 24), TargetH: 60, AnchorX: 0.5})
			}
		}
	}
	return props
}

func renderScene(tm *game.TileMap, actors []sceneActor, opts sceneOpts) *image.RGBA {
	img := gfx.RenderHDInteriorRGBA(tm, game.ZoneChapel)

	var layers []renderLayer
	seq := 0
	props := gfx.InteriorProps(tm, game.ZoneChapel)
	if opts.legacyPew {
		props = legacyChapelProps(tm)
	}
	for _, p := range props {
		layers = append(layers, renderLayer{
			sp:      propScaled(p.ID, p.TargetH),
			footX:   p.FootX,
			groundY: p.FootY,
			layer:   p.Layer,
			seq:     seq,
		})
		seq++
	}
	// Bishop on the dais, matching the live chapel P1 actor.
	if place, ok := gfx.ChapelBishopAt(tm); ok {
		if still := gfx.ChapelBishopStillRGBA(gfx.DirDown); still != nil {
			rgba := image.NewRGBA(still.Bounds())
			draw.Draw(rgba, rgba.Bounds(), still, still.Bounds().Min, draw.Src)
			h := gfx.ChapelBishopTargetH
			w := int(math.Round(float64(rgba.Bounds().Dx()) * h / float64(rgba.Bounds().Dy())))
			layers = append(layers, renderLayer{
				sp: scaleNN(rgba, w, int(math.Round(h))), footX: place.FootX, groundY: place.GroundY, layer: 0, seq: seq,
			})
			seq++
		}
	}
	for _, a := range actors {
		layers = append(layers, renderLayer{
			sp: livePlayerSprite(a.spec, a.pose), footX: a.footX, groundY: a.footY, layer: a.layer, seq: seq, shift: 4,
		})
		if a.pewSeat {
			layers[len(layers)-1].shift = 0
		}
		seq++
	}
	sort.SliceStable(layers, func(i, j int) bool {
		if layers[i].groundY != layers[j].groundY {
			return layers[i].groundY < layers[j].groundY
		}
		if layers[i].layer != layers[j].layer {
			return layers[i].layer < layers[j].layer
		}
		return layers[i].seq < layers[j].seq
	})
	for _, l := range layers {
		sp := l.sp
		x0 := int(math.Round(l.footX - float64(sp.Bounds().Dx())*0.5))
		y0 := int(math.Round(l.groundY-float64(sp.Bounds().Dy()))) + l.shift
		blit(img, sp, x0, y0)
	}
	if opts.night {
		applyNight(img, tm)
	}
	if opts.prompt {
		drawSitPrompt(img)
	}
	return img
}

func seatedPose(dir gfx.FacingDir, sit float64, phase int) gfx.MotionPose {
	action := gfx.MotionSit
	if sit < 1 {
		action = gfx.MotionSit
	}
	return gfx.MotionPose{Action: action, Phase: phase, Frame: "sit", Facing: dir, ScaleY: 1, Sit: sit}
}

func standPose(dir gfx.FacingDir) gfx.MotionPose {
	return gfx.MotionPose{Frame: "idle", Facing: dir, ScaleY: 1}
}

func seatActor(seats map[string]game.Seat, seatID string, spec data.AvatarSpec, phase int) (sceneActor, bool) {
	s, ok := seats[seatID]
	if !ok {
		return sceneActor{}, false
	}
	return sceneActor{
		spec:    spec,
		pose:    seatedPose(gfx.DirUp, 1, phase),
		footX:   s.SitFootX,
		footY:   s.SitFootY,
		layer:   0,
		pewSeat: true,
	}, true
}

// --- night lighting --------------------------------------------------------

func applyNight(img *image.RGBA, tm *game.TileMap) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(c.R) * 0.54),
				G: uint8(float64(c.G) * 0.62),
				B: uint8(float64(c.B) * 0.84),
				A: c.A,
			})
		}
	}
	// Warm candle pools at candelabras, fonts and pulpit.
	for _, p := range gfx.InteriorProps(tm, game.ZoneChapel) {
		var cx, cy float64
		var radius, str float64
		switch p.ID {
		case "chapel_candelabra":
			cx, cy, radius, str = p.FootX, p.FootY-p.TargetH*0.72, 110, 0.55
		case "chapel_pulpit":
			cx, cy, radius, str = p.FootX, p.FootY-p.TargetH*0.6, 150, 0.42
		case "chapel_font":
			cx, cy, radius, str = p.FootX, p.FootY-p.TargetH*0.55, 70, 0.24
		default:
			continue
		}
		addWarmGlow(img, cx, cy, radius, str)
	}
}

func addWarmGlow(img *image.RGBA, cx, cy, radius, str float64) {
	b := img.Bounds()
	for y := int(cy - radius); y <= int(cy+radius); y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		for x := int(cx - radius); x <= int(cx+radius); x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			dx, dy := float64(x)-cx, float64(y)-cy
			d := math.Sqrt(dx*dx+dy*dy) / radius
			if d >= 1 {
				continue
			}
			a := (1 - d) * (1 - d) * str
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(math.Min(255, float64(c.R)+255*a)),
				G: uint8(math.Min(255, float64(c.G)+196*a)),
				B: uint8(math.Min(255, float64(c.B)+96*a)),
				A: c.A,
			})
		}
	}
}

// --- prompt plate (mock of the explore HUD seat prompt) --------------------

func drawSitPrompt(img *image.RGBA) {
	text := "Sit down [E]   (prompt.near_seat)"
	tw := len(text) * 7
	x0 := (img.Bounds().Dx() - tw - 28) / 2
	y0 := img.Bounds().Dy() - 52
	plate := color.RGBA{0x14, 0x10, 0x0E, 220}
	for y := y0; y < y0+28; y++ {
		for x := x0; x < x0+tw+28; x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			c := img.RGBAAt(x, y)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((float64(c.R)*160 + float64(plate.R)*95) / 255),
				G: uint8((float64(c.G)*160 + float64(plate.G)*95) / 255),
				B: uint8((float64(c.B)*160 + float64(plate.B)*95) / 255),
				A: 255,
			})
		}
	}
	// Gold/green frame like the live HUD prompt.
	frame := color.RGBA{0x8F, 0xD1, 0x7A, 0xFF}
	for x := x0; x < x0+tw+28; x++ {
		img.SetRGBA(x, y0, frame)
		img.SetRGBA(x, y0+27, frame)
	}
	for y := y0; y < y0+28; y++ {
		img.SetRGBA(x0, y, frame)
		img.SetRGBA(x0+tw+27, y, frame)
	}
	drawLabel(img, x0+14, y0+18, text, color.RGBA{0xE8, 0xF5, 0xD8, 0xFF})
}

// --- proof sheets ----------------------------------------------------------

func renderAll(outDir string) {
	newRows := game.ChapelInteriorRows()
	newTM := tileMap(newRows)
	oldTM := tileMap(oldChapelRows)
	seats := map[string]game.Seat{}
	for _, s := range game.SeatsForMap(newTM, game.ZoneChapel) {
		seats[s.ID] = s
	}

	// 1. Before / after full chapel interiors (HD, empty + furnished props).
	before := renderScene(oldTM, nil, sceneOpts{legacyPew: true})
	after := renderScene(newTM, nil, sceneOpts{})
	savePNG(filepath.Join(outDir, "before_chapel_interior.png"), before)
	savePNG(filepath.Join(outDir, "after_chapel_interior.png"), after)
	savePNG(filepath.Join(outDir, "before_after_chapel.png"), sideBySide(before, after, 14,
		"BEFORE: 18 single-tile pews, 1-tile gaps, overlapping 3-tile sprites",
		"AFTER: 8 three-tile pew blocks, 2-tile aisles, 2 blank rows between pew rows"))

	// 2. Seated congregants facing the altar (DirUp, back visible), including
	// the mandatory bald character alongside equipped classes.
	var seated []sceneActor
	for _, sa := range []struct {
		id   string
		spec data.AvatarSpec
		ph   int
	}{
		{"chapel:8,9", knightSpec(), 250},
		{"chapel:9,9", baldBaseSpec(), 500},
		{"chapel:10,9", mageSpec(), 750},
		{"chapel:4,9", merchantSpec(), 250},
		{"chapel:19,9", archerSpec(), 500},
		{"chapel:24,9", strawHatSpec(), 750},
		{"chapel:9,12", baldRobeSpec(), 250},
		{"chapel:19,12", adventurerSpec(), 500},
	} {
		if a, ok := seatActor(seats, sa.id, sa.spec, sa.ph); ok {
			seated = append(seated, a)
		}
	}
	seatedScene := renderScene(newTM, seated, sceneOpts{})
	savePNG(filepath.Join(outDir, "seated_pew_dirup.png"), seatedScene)

	// 3. Night lighting version (same seated scene, cool ambience + warm pools).
	nightScene := renderScene(newTM, seated, sceneOpts{night: true})
	savePNG(filepath.Join(outDir, "seated_pew_dirup_night.png"), nightScene)
	savePNG(filepath.Join(outDir, "day_night_seated_pew.png"), sideBySide(seatedScene, nightScene, 14,
		"DAY: seated on up-facing pews (camera sees backs, bald + equipped)",
		"NIGHT: cool ambience with warm candle pools"))

	// 4. E prompt shot: standing beside a pew block in the aisle.
	promptActors := []sceneActor{{
		spec:  baldBaseSpec(),
		pose:  standPose(gfx.DirUp),
		footX: float64(9*tilePx + 16),
		footY: float64(13*tilePx + 30),
		layer: 0,
	}}
	promptScene := renderScene(newTM, promptActors, sceneOpts{prompt: true})
	savePNG(filepath.Join(outDir, "e_prompt_pew.png"), promptScene)

	// 5. Sit transition strip: 6 enter + 4 idle + 6 stand frames for the
	// equipped knight and the bald base character on a pew (DirUp).
	renderSitTransition(outDir, newTM, newRows)

	// 6. Layering zooms (4x panel breakdown + 8x close-up) around seat
	// chapel:9,9 (middle slot of the left inner pew block on row 9).
	renderLayeringZooms(outDir, seatedScene, newTM, seats)

	// 7. Empty bench layer breakdown + sprite sheet.
	renderPewAssetSheet(outDir)
}

func sideBySide(a, b *image.RGBA, pad int, leftLabel, rightLabel string) *image.RGBA {
	const labelH = 22
	sheet := image.NewRGBA(image.Rect(0, 0, a.Bounds().Dx()+b.Bounds().Dx()+pad*3, labelH+a.Bounds().Dy()+pad))
	fillBG(sheet, color.RGBA{0x18, 0x14, 0x10, 0xFF})
	drawLabel(sheet, pad, 15, leftLabel, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	drawLabel(sheet, pad*2+a.Bounds().Dx(), 15, rightLabel, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
	blit(sheet, a, pad, labelH)
	blit(sheet, b, pad*2+a.Bounds().Dx(), labelH)
	return sheet
}

func renderSitTransition(outDir string, tm *game.TileMap, rows []string) {
	// Use seat chapel:9,9 block (tiles x8..10, row 9) as the backdrop crop.
	blockX0 := 8 * tilePx
	blockY0 := 9 * tilePx
	const cropW, cropH = 96, 112
	cropY0 := blockY0 - 48
	// Static floor backdrop (baked shadows only, no furniture).
	shell := gfx.RenderHDInteriorRGBA(tm, game.ZoneChapel)
	backdrop := crop(shell, image.Rect(blockX0, cropY0, blockX0+cropW, cropY0+cropH))
	// Blank out any baked pew shadow artifacts? The baked shadow sits on the
	// floor under the bench and is shared by the composited layers.

	const enterN, idleN, standN = 6, 4, 6
	cols := enterN + idleN + standN
	const scale = 2
	const cellW, cellH = cropW, cropH
	rowsSpecs := []struct {
		name string
		spec data.AvatarSpec
	}{
		{"knight", knightSpec()},
		{"bald_base", baldBaseSpec()},
	}
	sheet := image.NewRGBA(image.Rect(0, 0, cols*cellW*scale, len(rowsSpecs)*cellH*scale))
	fillBG(sheet, color.RGBA{0x2A, 0x22, 0x1D, 0xFF})
	seat, ok := seatOf(tm, 9, 9)
	if !ok {
		panic("missing pew seat chapel:9,9")
	}
	// Seat position inside the crop.
	seatLocalX := seat.SitFootX - float64(blockX0)
	seatLocalY := seat.SitFootY - float64(cropY0)
	for ri, rs := range rowsSpecs {
		hm := gfx.NewHumanoidMotion(0)
		hm.SetFacing(gfx.DirUp)
		hm.Trigger(gfx.MotionSit, 0, 0)
		var poses []gfx.MotionPose
		labels := []string{}
		for k := 0; k < enterN; k++ {
			poses = append(poses, hm.Pose(k))
			labels = append(labels, fmt.Sprintf("sit %d", k))
			hm.Update()
		}
		for k := 0; k < idleN; k++ {
			poses = append(poses, hm.Pose(k*20))
			labels = append(labels, fmt.Sprintf("idle %d", k))
		}
		hm.Trigger(gfx.MotionStand, 0, 0)
		for k := 0; k < standN; k++ {
			poses = append(poses, hm.Pose(k))
			labels = append(labels, fmt.Sprintf("stand %d", k))
			hm.Update()
		}
		for ci, pose := range poses {
			cell := image.NewRGBA(image.Rect(0, 0, cellW, cellH))
			draw.Draw(cell, cell.Bounds(), backdrop, image.Point{}, draw.Src)
			// Re-composite the pew layers + actor for this pose.
			cell = compositePewPose(cell, rs.spec, pose, seatLocalX, seatLocalY, true)
			scaled := scaleNN(cell, cellW*scale, cellH*scale)
			drawLabel(scaled, 4, 13, rs.name+" "+labels[ci], color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
			blit(sheet, scaled, ci*cellW*scale, ri*cellH*scale)
		}
	}
	savePNG(filepath.Join(outDir, "sit_transition_pew_dirup.png"), sheet)
}

func seatOf(tm *game.TileMap, x, y int) (game.Seat, bool) {
	for _, s := range game.SeatsForMap(tm, game.ZoneChapel) {
		if s.TileX == x && s.TileY == y {
			return s, true
		}
	}
	return game.Seat{}, false
}

// compositePewPose draws the back layer, actor sprite (at the supplied local
// seat anchor) and front layer onto cell. If redrawPew is true the layered pew
// (clipped to the cell) is re-blitted under/over the actor.
func compositePewPose(cell *image.RGBA, spec data.AvatarSpec, pose gfx.MotionPose, localX, localY float64, redrawPew bool) *image.RGBA {
	// We need the pew back/front images with their baseline at the seat
	// baseline. localX is the seat centre x (prop block centre is one tile
	// left of the middle seat for the middle slot; for middle slot same X).
	back := propScaled("chapel_pew_up_back", 56)
	front := propScaled("chapel_pew_up_front", 56)
	// Block centre for tiles x8..10 is x=9 tile centre == seat x. Same Y.
	cx := int(math.Round(localX))
	baseY := int(math.Round(localY))
	if redrawPew {
		blitClipped(cell, back, cx-back.Bounds().Dx()/2, baseY-back.Bounds().Dy())
	}
	player := livePlayerSprite(spec, pose)
	// Pew-seated actors sit on the bench baseline (no +4 standing-bob offset).
	blitClipped(cell, player, cx-player.Bounds().Dx()/2, baseY-player.Bounds().Dy())
	if redrawPew {
		blitClipped(cell, front, cx-front.Bounds().Dx()/2, baseY-front.Bounds().Dy())
	}
	return cell
}

func blitClipped(dst *image.RGBA, src *image.RGBA, x, y int) {
	r := image.Rect(x, y, x+src.Bounds().Dx(), y+src.Bounds().Dy()).Intersect(dst.Bounds())
	if r.Empty() {
		return
	}
	draw.Draw(dst, r, src, image.Pt(r.Min.X-x, r.Min.Y-y), draw.Over)
}

func renderLayeringZooms(outDir string, scene *image.RGBA, tm *game.TileMap, seats map[string]game.Seat) {
	// Crop tiles x7..12, y7..10 around the row-9 inner pew block (full seated sprite).
	cropRect := image.Rect(7*tilePx, 7*tilePx, 12*tilePx, 10*tilePx)
	baseCrop := crop(scene, cropRect)
	savePNG(filepath.Join(outDir, "seat_pew_4x.png"), scaleNN(baseCrop, baseCrop.Bounds().Dx()*4, baseCrop.Bounds().Dy()*4))

	// Layer breakdown at 4x: backdrop (no pew, no actor) | back | +player | +front.
	// Backdrop = baked shell only.
	shell := gfx.RenderHDInteriorRGBA(tm, game.ZoneChapel)
	backdrop := crop(shell, cropRect)
	// Add non-pew props that fall inside (none in this crop besides pews).
	back := propScaled("chapel_pew_up_back", 56)
	front := propScaled("chapel_pew_up_front", 56)
	seat, ok := seats["chapel:9,9"]
	if !ok {
		panic("missing chapel:9,9")
	}
	spec := baldBaseSpec()
	pose := seatedPose(gfx.DirUp, 1, 500)
	player := livePlayerSprite(spec, pose)
	px := int(math.Round(seat.SitFootX)) - cropRect.Min.X
	py := int(math.Round(seat.SitFootY)) - cropRect.Min.Y
	// Block centre for tiles 8..10 is tile 9 centre = seat X; same baseline.
	blkX, blkY := px, py
	mkPanel := func(mode string) *image.RGBA {
		cell := image.NewRGBA(image.Rect(0, 0, cropRect.Dx(), cropRect.Dy()))
		draw.Draw(cell, cell.Bounds(), backdrop, image.Point{}, draw.Src)
		switch mode {
		case "back":
			blitClipped(cell, back, blkX-back.Bounds().Dx()/2, blkY-back.Bounds().Dy())
		case "player":
			blitClipped(cell, player, px-player.Bounds().Dx()/2, py-player.Bounds().Dy())
		case "front":
			blitClipped(cell, front, blkX-front.Bounds().Dx()/2, blkY-front.Bounds().Dy())
		default:
			blitClipped(cell, back, blkX-back.Bounds().Dx()/2, blkY-back.Bounds().Dy())
			blitClipped(cell, player, px-player.Bounds().Dx()/2, py-player.Bounds().Dy())
			blitClipped(cell, front, blkX-front.Bounds().Dx()/2, blkY-front.Bounds().Dy())
		}
		return scaleNN(cell, cell.Bounds().Dx()*4, cell.Bounds().Dy()*4)
	}
	modes := []struct{ key, label string }{
		{"back", "1. BACK layer (-1): seat + far posts behind player"},
		{"player", "2. PLAYER: DirUp seated, back visible"},
		{"front", "3. FRONT layer (+1): backrest rear panel occludes lower body"},
		{"all", "4. COMPOSITE: back -> player -> front at shared FootY"},
	}
	const labelH = 22
	panels := make([]*image.RGBA, len(modes))
	for i, m := range modes {
		panels[i] = mkPanel(m.key)
	}
	sheet := image.NewRGBA(image.Rect(0, 0, panels[0].Bounds().Dx()*len(panels), labelH+panels[0].Bounds().Dy()))
	fillBG(sheet, color.RGBA{0x18, 0x14, 0x10, 0xFF})
	for i, p := range panels {
		drawLabel(sheet, i*p.Bounds().Dx()+6, 15, modes[i].label, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
		blit(sheet, p, i*p.Bounds().Dx(), labelH)
	}
	savePNG(filepath.Join(outDir, "pew_layering_4x_breakdown.png"), sheet)

	// 8x close-up crop (tiles x8..10, rows 7..10) of the composite.
	closeRect := image.Rect(8*tilePx, 7*tilePx, 11*tilePx, 10*tilePx)
	closeCrop := crop(scene, closeRect)
	savePNG(filepath.Join(outDir, "seat_pew_8x.png"), scaleNN(closeCrop, closeCrop.Bounds().Dx()*8, closeCrop.Bounds().Dy()*8))
}

func renderPewAssetSheet(outDir string) {
	back := loadPNG(filepath.Join("internal", "gfx", "assets", "sprites", "props", "chapel_pew_up_back.png"))
	front := loadPNG(filepath.Join("internal", "gfx", "assets", "sprites", "props", "chapel_pew_up_front.png"))
	legacy := loadPNG(filepath.Join("internal", "gfx", "assets", "sprites", "props", "chapel_pew.png"))
	w, h := back.Bounds().Dx(), back.Bounds().Dy()
	composite := image.NewRGBA(image.Rect(0, 0, w, h))
	blit(composite, back, 0, 0)
	blit(composite, front, 0, 0)
	const scale = 4
	sheet := image.NewRGBA(image.Rect(0, 0, 4*(w*scale+12), 24+h*scale))
	fillBG(sheet, color.RGBA{0x18, 0x14, 0x10, 0xFF})
	items := []struct {
		sp    *image.RGBA
		label string
	}{
		{legacy, "legacy chapel_pew.png (front view, unused by chapel)"},
		{back, "new up_back (layer -1)"},
		{front, "new up_front (layer +1)"},
		{composite, "new composite (empty bench facing altar)"},
	}
	for i, it := range items {
		x := i * (w*scale + 12)
		drawLabel(sheet, x+4, 16, it.label, color.RGBA{0xEB, 0xBE, 0x5E, 0xFF})
		blit(sheet, scaleNN(it.sp, w*scale, h*scale), x, 24)
	}
	savePNG(filepath.Join(outDir, "pew_assets_layers_4x.png"), sheet)
}
