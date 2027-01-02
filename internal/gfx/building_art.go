package gfx

import (
	"image"
	"image/color"
	"math"
)

// Procedural HD building art (Phase P1+ of docs/HOUSE_ASSET_PLAN.md).
//
// RenderBuildingArt regenerates the building sprites deterministically so the
// PNGs under assets/sprites/buildings/ can be rebuilt with
// `go run ./cmd/proofgen -buildings`. All pixels are fully opaque or fully
// transparent (QA: no semi-alpha halo) and outlines use the warm ink
// #231B17 — never pure black, never pale white/gray at the silhouette.
//
// Palette is unified with wall_door.go: limestone (colWall*), oak (colOak*),
// iron, brass, plus a small set of accent colours (leaf, rose, lit glass)
// that stay warm/dark enough to pass the fringe and harsh-black QA rules.

var (
	colBldDeep  = color.RGBA{0x33, 0x28, 0x22, 0xFF} // darkest warm interior void
	colBldGlass = color.RGBA{0x46, 0x3B, 0x30, 0xFF} // unlit window glass
	colBldLit   = color.RGBA{0xF0, 0xB4, 0x5C, 0xFF} // warm lit window glass
	colLeafDark = color.RGBA{0x3A, 0x52, 0x24, 0xFF}
	colLeafMid  = color.RGBA{0x4E, 0x6B, 0x2E, 0xFF}
	colLeafHi   = color.RGBA{0x66, 0x82, 0x3C, 0xFF}
	colRose     = color.RGBA{0xA8, 0x44, 0x3C, 0xFF}
	colRoseDark = color.RGBA{0x72, 0x2E, 0x28, 0xFF}
	colRoseHi   = color.RGBA{0xC4, 0x68, 0x50, 0xFF}
	colThatch   = color.RGBA{0x6B, 0x45, 0x2A, 0xFF}
	colThatchDk = color.RGBA{0x4E, 0x32, 0x1E, 0xFF}
)

// bldCanvas is an opaque-only pixel canvas for building art.
type bldCanvas struct {
	img    *image.RGBA
	w, h   int
	seed   int
}

func newBldCanvas(w, h, seed int) *bldCanvas {
	return &bldCanvas{img: image.NewRGBA(image.Rect(0, 0, w, h)), w: w, h: h, seed: seed}
}

func (c *bldCanvas) px(x, y int, col color.RGBA) {
	if x < 0 || y < 0 || x >= c.w || y >= c.h || col.A != 0xFF {
		return
	}
	c.img.SetRGBA(x, y, col)
}

func (c *bldCanvas) rect(x, y, w, h int, col color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			c.px(xx, yy, col)
		}
	}
}

func (c *bldCanvas) hash(x, y int) int { return tileHash(c.seed*131+x*7+y*17, x*3+y) }

// archSpec describes an arched doorway opening: a rectangle from cx-ow to
// cx+ow between topY and botY, capped by an arch of height archH above the
// spring line (topY+archH). pointed selects a slightly Gothic profile.
type archSpec struct {
	cx, topY, botY, ow, archH int
	pointed                    bool
}

func (a archSpec) inside(x, y int) bool {
	if x < a.cx-a.ow || x > a.cx+a.ow || y < a.topY || y > a.botY {
		return false
	}
	spring := a.topY + a.archH
	if y >= spring {
		return true
	}
	nx := float64(x-a.cx) / float64(max(1, a.ow))
	ny := float64(spring-y) / float64(max(1, a.archH))
	if a.pointed {
		return math.Abs(nx)*0.9+ny*ny*0.72 <= 1.0 && nx*nx+ny*ny <= 1.12
	}
	return nx*nx+ny*ny <= 1.0
}

func (a archSpec) center() (float64, float64) {
	return float64(a.cx), float64(a.topY+a.botY) / 2
}

// archDoorway paints a recessed arched door opening sized for the 40x48 HD
// door FX plus its architectural surround (stone voussoirs or heavy oak
// jambs), a dark interior void, and a stone doorstep.
func (c *bldCanvas) archDoorway(sp archSpec, timber bool) {
	// Surround ring = outer arch grown by `grow`, minus the opening itself.
	grow := 6
	outer := archSpec{cx: sp.cx, topY: sp.topY - grow/2, botY: sp.botY + grow/2, ow: sp.ow + grow, archH: sp.archH + grow/2, pointed: sp.pointed}
	inRing := func(x, y int) bool { return outer.inside(x, y) && !sp.inside(x, y) }

	// Fill the surround.
	for y := outer.topY; y <= outer.botY; y++ {
		for x := outer.cx - outer.ow; x <= outer.cx+outer.ow; x++ {
			if !inRing(x, y) {
				continue
			}
			var col color.RGBA
			if timber {
				// Heavy chamfered oak jambs: vertical plank shading.
				col = colOakDark
				if (x+y)%9 == 0 {
					col = colOakShadow
				} else if x%11 == 0 {
					col = colOakMid
				}
			} else {
				// Dressed stone voussoirs: alternating ashlar tones + mortar speckle.
				switch c.hash(x, y) % 6 {
				case 0:
					col = colWallCap
				case 1:
					col = colWallLight
				case 2:
					col = colWallMidWarm
				default:
					col = colWallMid
				}
				if c.hash(x+91, y+7)%13 == 0 {
					col = colWallMortar
				}
			}
			c.px(x, y, col)
		}
	}
	// Warm ink outline around the outside of the surround and the rim of the opening.
	for y := outer.topY - 1; y <= outer.botY+1; y++ {
		for x := outer.cx - outer.ow - 1; x <= outer.cx+outer.ow+1; x++ {
			if !inRing(x, y) {
				continue
			}
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				nx, ny := x+d[0], y+d[1]
				if !inRing(nx, ny) {
					c.px(x, y, colWallInk)
					break
				}
			}
		}
	}

	// Dark recessed interior void (kept above the harsh-black QA threshold).
	for y := sp.topY; y <= sp.botY; y++ {
		for x := sp.cx - sp.ow; x <= sp.cx+sp.ow; x++ {
			if !sp.inside(x, y) {
				continue
			}
			col := colBldDeep
			if y > sp.botY-6 {
				col = colOakShadow // faint warm floor glow deep inside
			}
			c.px(x, y, col)
		}
	}

	// Stone doorstep below the opening.
	dw := sp.ow*2 + 18
	dx := sp.cx - dw/2
	dy := sp.botY + 1
	c.rect(dx, dy, dw, 3, colWallCap)
	c.rect(dx, dy+3, dw, 3, colWallLight)
	c.rect(dx, dy+6, dw, 2, colWallShadow)
	c.rect(dx, dy, dw, 1, colWallInk)
	c.rect(dx+3, dy+1, dw-6, 1, colWallHi)
}

// stoneWall fills a rectangular wall band with coursed limestone ashlar:
// mortar joints, per-block tone variation, a lit cap course on top and a
// shaded course on the bottom.
func (c *bldCanvas) stoneWall(x0, y0, x1, y1 int, seed int) {
	c.seed = seed
	c.rect(x0, y0, x1-x0, y1-y0, colWallMortar)
	const bw, bh = 20, 9
	for by := y0; by < y1; by += bh {
		off := 0
		if ((by-y0)/bh)%2 == 1 {
			off = bw / 2
		}
		for bx := x0 - off; bx < x1; bx += bw {
			col := colWallMid
			switch c.hash(bx, by) % 5 {
			case 0:
				col = colWallMidWarm
			case 1:
				col = colWallLight
			case 2:
				col = colWallShadow
			case 3:
				col = colWallDeep
			}
			xa, xb := max(x0, bx+1), min(x1, bx+bw-1)
			ya, yb := max(y0, by+1), min(y1, by+bh-1)
			c.rect(xa, ya, xb-xa, yb-ya, col)
			// Speckle + top highlight on each block.
			for i := 0; i < 3; i++ {
				sx := xa + c.hash(bx+i*7, by+i*13)%max(1, xb-xa)
				sy := ya + c.hash(bx+i*3, by+i*11)%max(1, yb-ya)
				if c.hash(sx, sy)%4 == 0 {
					c.px(sx, sy, colWallHi)
				}
			}
			if yb-ya > 2 {
				c.rect(xa, ya, xb-xa, 1, colWallCap)
			}
		}
	}
	// Mortar bed lines.
	for yy := y0; yy < y1; yy += bh {
		c.rect(x0, yy, x1-x0, 1, colWallMortar)
	}
	c.rect(x0, y1-1, x1-x0, 1, colWallShadow)
}

// quoins draws alternating dressed corner stones on both vertical edges of a
// wall band, matching the wall-tile corner detail language.
func (c *bldCanvas) quoins(x, y, w, h int) {
	const qw = 9
	for yy := y; yy < y+h; yy += 11 {
		for side := 0; side < 2; side++ {
			qx := x
			if side == 1 {
				qx = x + w - qw
			}
			qh := min(10, y+h-yy)
			if qh <= 0 {
				continue
			}
			col := colWallCap
			if ((yy-y)/11)%2 == 1 {
				col = colWallLight
			}
			c.rect(qx, yy, qw, qh, col)
			c.rect(qx, yy, 1, qh, colWallInk)
			if side == 1 {
				c.rect(qx+qw-1, yy, 1, qh, colWallInk)
			}
			c.rect(qx+1, yy, qw-2, 1, colWallHi)
		}
	}
}

// plasterWall fills a wall band with warm lime plaster and subtle hash
// variation, ready for half-timbering.
func (c *bldCanvas) plasterWall(x0, y0, x1, y1 int) {
	c.rect(x0, y0, x1-x0, y1-y0, colWallLight)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			switch c.hash(x, y) % 17 {
			case 0:
				c.px(x, y, colWallMidWarm)
			case 1:
				c.px(x, y, colWallMid)
			}
		}
	}
}

// oakBeamH / oakBeamV draw chamfered oak timber beams with ink edges and a
// lit centre stripe.
func (c *bldCanvas) oakBeamH(x0, x1, y, h int) {
	c.rect(x0, y, x1-x0, h, colOakInk)
	c.rect(x0+1, y+1, x1-x0-2, h-2, colOakDark)
	c.rect(x0+2, y+2, x1-x0-4, 1, colOakLight)
	for x := x0 + 6; x < x1-4; x += 14 {
		c.px(x, y+h/2, colIronDark)
		c.px(x+1, y+h/2, colIronHi)
	}
}

func (c *bldCanvas) oakBeamV(x, y0, y1, w int) {
	c.rect(x, y0, w, y1-y0, colOakInk)
	c.rect(x+1, y0+1, w-2, y1-y0-2, colOakDark)
	c.rect(x+2, y0+1, 1, y1-y0-2, colOakLight)
}

// window paints a multi-pane oak-framed window with optional shutters.
func (c *bldCanvas) window(x, y, w, h int, lit, shutters bool) {
	if shutters {
		c.rect(x-5, y, 4, h, colOakInk)
		c.rect(x-4, y+1, 3, h-2, colOakMid)
		c.rect(x-4, y+1, 1, h-2, colOakLight)
		c.rect(x+w+1, y, 4, h, colOakInk)
		c.rect(x+w+2, y+1, 3, h-2, colOakMid)
		c.rect(x+w+2, y+1, 1, h-2, colOakDark)
	}
	c.rect(x, y, w, h, colOakInk)
	c.rect(x+1, y+1, w-2, h-2, colOakMid)
	gx, gy, gw, gh := x+3, y+3, w-6, h-6
	glass := colBldGlass
	if lit {
		glass = colBldLit
	}
	c.rect(gx, gy, gw, gh, glass)
	// Sheen streak + warm centre glow when lit.
	c.rect(gx, gy, 2, gh, colWallShadow)
	if lit {
		c.rect(gx+gw/2-2, gy+gh/2-2, 4, 4, color.RGBA{0xF8, 0xD8, 0x90, 0xFF})
	}
	// Mullions.
	c.rect(gx+gw/2-1, gy, 2, gh, colOakDark)
	c.rect(gx, gy+gh/2-1, gw, 2, colOakDark)
	// Sill.
	c.rect(x-1, y+h, w+2, 2, colWallCap)
	c.rect(x-1, y+h+2, w+2, 1, colWallShadow)
}

// gableRoof fills a front-facing triangular shingle roof with ink slope
// outlines, horizontal shingle seams, and optional oak bargeboards.
func (c *bldCanvas) gableRoof(cx, apexY, eaveY, halfW int, barge bool) {
	if eaveY <= apexY {
		return
	}
	for y := apexY; y <= eaveY; y++ {
		t := float64(y-apexY) / float64(eaveY-apexY)
		hw := int(math.Round(float64(halfW) * t))
		l, r := cx-hw, cx+hw
		if l < 0 {
			l = 0
		}
		if r >= c.w {
			r = c.w - 1
		}
		if l > r {
			continue
		}
		for x := l; x <= r; x++ {
			col := colThatch
			if y%7 == 0 {
				col = colThatchDk // shingle seam row
			} else if c.hash(x, y)%9 == 0 {
				col = colOakShadow
			}
			c.px(x, y, col)
		}
		// Slope outline pixels.
		c.px(l, y, colWallInk)
		c.px(r, y, colWallInk)
		if barge {
			// Oak bargeboard: 3px timber inside each slope edge.
			for d := 1; d <= 3; d++ {
				if l+d <= r-d {
					bc := colOakDark
					if d == 3 {
						bc = colOakLight
					}
					c.px(l+d, y, bc)
					c.px(r-d, y, bc)
				}
			}
		}
	}
	// Ridge cap.
	c.px(cx, apexY, colWallInk)
	c.px(cx-1, apexY, colOakDark)
	c.px(cx+1, apexY, colOakDark)
}

// eaveBeam draws a prominent oak eave band with rafter tails and a shadow
// line beneath it.
func (c *bldCanvas) eaveBeam(x0, x1, y, h int) {
	c.oakBeamH(x0, x1, y, h)
	// Shadow the beam casts on the wall below.
	c.rect(x0, y+h, x1-x0, 3, color.RGBA{0x2E, 0x22, 0x1A, 0xFF})
	// Rafter tails.
	for x := x0 + 8; x < x1-6; x += 16 {
		c.rect(x, y+h+3, 4, 7, colOakDark)
		c.rect(x, y+h+3, 1, 7, colOakInk)
		c.px(x+2, y+h+3, colOakLight)
	}
}

// chimney draws a stone chimney stack piercing the roofline with a dark
// smoke slot at its crown.
func (c *bldCanvas) chimney(x, yTop, yBot, w int) {
	c.stoneWall(x, yTop, x+w, yBot, x*17+yTop)
	// Cap stones.
	c.rect(x-2, yBot-4, w+4, 4, colWallCap)
	c.rect(x-2, yBot-4, w+4, 1, colWallInk)
	// Smoke slot: dark crown opening for the chimney-smoke FX (P5).
	c.rect(x+3, yTop, w-6, 6, colBldDeep)
	c.rect(x+3, yTop, w-6, 1, colWallInk)
	c.rect(x+3, yTop+5, w-6, 1, colOakInk)
}

// roseBush paints a small rose bush: leaf mounds with rose blossoms.
func (c *bldCanvas) roseBush(cx, baseY, r int) {
	for y := baseY - r; y <= baseY; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx := float64(x-cx) / float64(r)
			dy := float64(y-(baseY-r/2)) / float64(r)
			d := dx*dx + dy*dy
			if d > 1 {
				continue
			}
			col := colLeafMid
			if d > 0.72 {
				col = colLeafDark
			} else if c.hash(x, y)%5 == 0 {
				col = colLeafHi
			}
			c.px(x, y, col)
		}
	}
	// Blossoms.
	for i := 0; i < 7; i++ {
		bx := cx - r + 3 + c.hash(cx+i, baseY+i)%max(1, 2*r-6)
		by := baseY - r + 2 + c.hash(cx+i*3, baseY+i*5)%max(1, r)
		col := colRose
		if c.hash(bx, by)%3 == 0 {
			col = colRoseHi
		} else if c.hash(bx, by)%4 == 0 {
			col = colRoseDark
		}
		c.px(bx, by, col)
		c.px(bx+1, by, colRoseDark)
	}
}

// hangingSign paints an oak bracket sign hanging from the eave (tavern).
func (c *bldCanvas) hangingSign(bx, by, w, h int) {
	// Bracket arm from the wall.
	c.oakBeamH(bx-14, bx+w+6, by, 4)
	// Sign board.
	c.rect(bx, by+4, w, h, colOakInk)
	c.rect(bx+1, by+5, w-2, h-2, colOakMid)
	c.rect(bx+1, by+5, w-2, 1, colOakLight)
	// Hanging chains.
	c.px(bx+3, by+4, colIronDark)
	c.px(bx+w-4, by+4, colIronDark)
	// Painted emblem: brass tankard.
	ex := bx + w/2
	c.rect(ex-4, by+9, 8, 7, colBrass)
	c.rect(ex-4, by+9, 8, 1, colOakInk)
	c.rect(ex+3, by+10, 2, 3, colBrass)
	c.rect(ex-4, by+13, 8, 1, colOakInk)
	c.px(ex-1, by+11, colOakInk)
	// Board edge highlight.
	c.rect(bx+1, by+h+3, w-2, 1, colOakDark)
}

// foundation draws the stone plinth the building stands on, with corner
// quoins and a slightly projecting base course.
func (c *bldCanvas) foundation(x0, x1, y0, y1 int) {
	c.stoneWall(x0, y0, x1, y1, 991)
	c.quoins(x0, y0, x1-x0, y1-y0)
	c.rect(x0, y1-2, x1-x0, 2, colWallDeep)
	c.rect(x0, y1-2, x1-x0, 1, colWallInk)
}

// ---------------------------------------------------------------------------
// Cottage: modest 1.5-storey half-timbered cottage with rose bush + chimney.
// Canvas 256x176. Doorway archSpec is exported via cottageDoorSpec so the
// building metadata table can record the measured anchor fractions.
// ---------------------------------------------------------------------------

var cottageDoorSpec = archSpec{cx: 128, topY: 128, botY: 160, ow: 22, archH: 14}

func renderCottageArt() *image.RGBA {
	const W, H = 256, 176
	c := newBldCanvas(W, H, 11)

	// Gable roof (thatch, no bargeboards).
	c.gableRoof(128, 26, 92, 118, false)

	// Stone foundation first so the doorway doorstep sits on top of it.
	c.foundation(20, 236, 160, 175)

	// Walls: x 26..230, y 86..160 — plaster with half-timber frame.
	c.plasterWall(26, 86, 230, 160)
	c.oakBeamH(26, 230, 86, 5)  // top plate under the eaves
	c.oakBeamH(26, 230, 117, 4) // mid beam (attic knee wall / ground floor divide)
	for _, px := range []int{34, 84, 134, 184, 228} {
		c.oakBeamV(px, 86, 160, 5)
	}
	c.quoins(26, 86, 204, 74)
	// Deep timber eaves over the top plate (drawn after the frame so its
	// shadow band lands on the plaster).
	c.eaveBeam(30, 226, 88, 6)

	// Attic knee-wall windows (small, high).
	c.window(56, 98, 20, 18, false, false)
	c.window(180, 98, 20, 18, false, false)
	// Ground-floor windows flanking the door.
	c.window(50, 126, 22, 24, false, true)
	c.window(184, 126, 22, 24, false, true)

	// Arched doorway + doorstep.
	c.archDoorway(cottageDoorSpec, false)

	// Rose bush beside the door.
	c.roseBush(84, 168, 14)

	// Chimney on the right roof slope with smoke slot.
	c.chimney(198, 44, 96, 20)

	return c.img
}

// ---------------------------------------------------------------------------
// Tavern: three-storey half-timbered tavern with hanging sign, deep eaves and
// chimney smoke slot. Canvas 280x208. Door centre x=91 keeps the historical
// DoorAnchorX = 91/280 = 0.325 exactly.
// ---------------------------------------------------------------------------

var tavernDoorSpec = archSpec{cx: 91, topY: 140, botY: 190, ow: 22, archH: 15}

func renderTavernArt() *image.RGBA {
	const W, H = 280, 208
	c := newBldCanvas(W, H, 23)

	// Steep gable roof with oak bargeboards.
	c.gableRoof(140, 16, 62, 132, true)

	// Stone foundation first so the doorway doorstep sits on top of it.
	c.foundation(18, 262, 192, 207)

	// Walls: x 24..256, three storeys y 66..192.
	c.plasterWall(24, 66, 256, 192)
	c.oakBeamH(24, 256, 66, 5)  // top plate
	c.oakBeamH(24, 256, 102, 4) // floor-3/floor-2 divide
	c.oakBeamH(24, 256, 146, 4) // floor-2/ground divide
	for _, px := range []int{32, 78, 124, 170, 216, 250} {
		c.oakBeamV(px, 66, 192, 5)
	}
	c.quoins(24, 66, 232, 126)
	// Deep timber eaves over the top plate (drawn after the frame so its
	// shadow band lands on the plaster).
	c.eaveBeam(16, 264, 58, 8)

	// Windows per storey.
	c.window(42, 76, 20, 18, false, false)  // floor 3 left
	c.window(168, 76, 20, 18, false, false) // floor 3 right
	c.window(44, 112, 22, 22, false, true)  // floor 2 left
	c.window(164, 112, 22, 22, false, true) // floor 2 right
	c.window(168, 158, 24, 22, false, true) // ground floor right

	// Hanging sign on a bracket under the left eave, beside the door.
	c.hangingSign(112, 68, 34, 22)

	// Arched timber doorway + doorstep (oak surround, DoorStyleTavern).
	c.archDoorway(tavernDoorSpec, true)

	// Chimney on the right slope with smoke slot.
	c.chimney(228, 30, 78, 22)

	return c.img
}

// RenderBuildingArt returns the procedural HD sprite for a building ID, or
// nil when the ID has no procedural art (falls back to the embedded PNG).
func RenderBuildingArt(id string) *image.RGBA {
	switch id {
	case "cottage":
		return renderCottageArt()
	case "tavern":
		return renderTavernArt()
	}
	return nil
}

// BuildingArtIDs lists the building IDs with procedural art.
func BuildingArtIDs() []string {
	return []string{"cottage", "tavern"}
}

// buildingArtSize returns the pixel dimensions of each procedural sprite.
func buildingArtSize(id string) (int, int) {
	switch id {
	case "cottage":
		return 256, 176
	case "tavern":
		return 280, 208
	}
	return 0, 0
}

// BuildingDoorAnchor returns the normalized (0..1) centre of the painted
// doorway arch for a building ID, measured from the top-left of the sprite.
// building_meta.go records these values as DoorAnchorX/DoorAnchorY.
func BuildingDoorAnchor(id string) (ux, uy float64, ok bool) {
	var sp archSpec
	switch id {
	case "cottage":
		sp = cottageDoorSpec
	case "tavern":
		sp = tavernDoorSpec
	default:
		return 0, 0, false
	}
	w, h := buildingArtSize(id)
	cx, cy := sp.center()
	return cx / float64(w), cy / float64(h), true
}
