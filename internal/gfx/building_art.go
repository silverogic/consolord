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

// grown returns the arch spec expanded by grow pixels for surround rings.
func (a archSpec) grown(grow int) archSpec {
	return archSpec{cx: a.cx, topY: a.topY - grow/2, botY: a.botY + grow/2, ow: a.ow + grow, archH: a.archH + grow/2, pointed: a.pointed}
}

// archFrame paints the architectural surround ring around an arched opening
// (dressed stone voussoirs or heavy oak jambs) with a warm ink outline.
func (c *bldCanvas) archFrame(sp archSpec, timber bool, grow int) {
	outer := sp.grown(grow)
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
}

// archDoorway paints a recessed arched door opening sized for the 40x48 HD
// door FX plus its architectural surround, a dark interior void, and a stone
// doorstep.
func (c *bldCanvas) archDoorway(sp archSpec, timber bool) {
	// Winchester's gothic theme sharpens every doorway arch to a pointed
	// profile; the opening centre (and thus the door anchor) is unchanged.
	if bldPointedArches {
		sp.pointed = true
	}
	c.archFrame(sp, timber, 6)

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
// shaded course on the bottom. When bldBrickCourses is set (Bruges theme)
// the coursing switches to smaller brick courses instead of ashlar blocks.
func (c *bldCanvas) stoneWall(x0, y0, x1, y1 int, seed int) {
	c.seed = seed
	c.rect(x0, y0, x1-x0, y1-y0, colWallMortar)
	bw, bh := 20, 9
	if bldBrickCourses {
		bw, bh = 14, 7
	}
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

// ---------------------------------------------------------------------------
// P2 helpers: round windows, rose window, arrow slits, awning, crane, flag,
// anvil and forge glow.
// ---------------------------------------------------------------------------

// disc fills a solid circle.
func (c *bldCanvas) disc(cx, cy, r int, col color.RGBA) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r {
				c.px(x, y, col)
			}
		}
	}
}

// pointedWindow paints a tall lancet window with a pointed arch head.
func (c *bldCanvas) pointedWindow(cx, topY, botY, ow int, timber, lit bool) {
	sp := archSpec{cx: cx, topY: topY, botY: botY, ow: ow, archH: 12, pointed: true}
	c.archFrame(sp, timber, 4)
	glass := colBldGlass
	if lit {
		glass = colBldLit
	}
	for y := sp.topY; y <= sp.botY; y++ {
		for x := sp.cx - sp.ow; x <= sp.cx+sp.ow; x++ {
			if sp.inside(x, y) {
				c.px(x, y, glass)
			}
		}
	}
	// Central mullion below the arch spring.
	for y := sp.topY + sp.archH; y <= sp.botY; y++ {
		c.px(sp.cx, y, colOakDark)
		c.px(sp.cx-1, y, colOakDark)
	}
	// Sill.
	c.rect(sp.cx-ow-2, sp.botY+1, ow*2+4, 2, colWallCap)
	c.rect(sp.cx-ow-2, sp.botY+3, ow*2+4, 1, colWallShadow)
}

// roseWindow paints a circular stained-glass rose window: cap-stone ring,
// dark glazing, radial oak tracery and a brass hub.
func (c *bldCanvas) roseWindow(cx, cy, r int) {
	c.disc(cx, cy, r+2, colWallInk)
	c.disc(cx, cy, r+1, colWallCap)
	c.disc(cx, cy, r, colBldGlass)
	// Tracery spokes.
	for i := 0; i < 8; i++ {
		ang := float64(i) * math.Pi / 4
		for d := 2; d < r-1; d++ {
			x := cx + int(math.Round(math.Cos(ang)*float64(d)))
			y := cy + int(math.Round(math.Sin(ang)*float64(d)))
			c.px(x, y, colOakDark)
		}
	}
	// Outer ring glazing segments.
	for i := 0; i < 12; i++ {
		ang := float64(i)*math.Pi/6 + math.Pi/12
		for d := r - 4; d < r; d++ {
			x := cx + int(math.Round(math.Cos(ang)*float64(d)))
			y := cy + int(math.Round(math.Sin(ang)*float64(d)))
			if c.hash(x, y)%2 == 0 {
				c.px(x, y, colBldLit)
			}
		}
	}
	c.disc(cx, cy, 2, colBrass)
	c.px(cx, cy, colOakInk)
}

// arrowSlit paints a narrow stone-framed arrow slit (watchtower shaft).
func (c *bldCanvas) arrowSlit(cx, topY, botY int) {
	c.rect(cx-3, topY-3, 7, botY-topY+7, colWallInk)
	c.rect(cx-2, topY-2, 5, botY-topY+5, colWallMid)
	c.rect(cx-1, topY, 3, botY-topY, colBldDeep)
	c.rect(cx-3, botY+4, 7, 2, colWallCap)
}

// awning paints a striped shop awning with a scalloped lower edge.
func (c *bldCanvas) awning(x0, x1, y, h int) {
	for x := x0; x < x1; x++ {
		stripe := (x - x0) / 10 % 2
		col := colWallMidWarm
		if stripe == 1 {
			col = colOakLight
		}
		// Scalloped bottom: drop 3px at stripe centres.
		drop := 0
		if (x-x0)%10 < 3 {
			drop = 3
		}
		c.rect(x, y, 1, h-drop, col)
		c.rect(x, y+h-drop, 1, drop, colOakDark) // scallop shadow
		c.px(x, y, colWallInk)                    // top attachment shadow line
	}
}

// craneJib paints a simple dockside crane silhouette behind a building:
// mast, angled jib, brace, rope and hook. Drawn before walls so the mast
// disappears behind the roofline.
func (c *bldCanvas) craneJib(cx, mastTop, mastBot, jibY int) {
	// Mast.
	c.rect(cx-3, mastTop, 7, mastBot-mastTop, colOakInk)
	c.rect(cx-2, mastTop, 5, mastBot-mastTop, colOakDark)
	c.rect(cx-2, mastTop, 1, mastBot-mastTop, colOakLight)
	// Jib arm reaching left over the warehouse.
	c.rect(cx-70, jibY, 74, 6, colOakInk)
	c.rect(cx-69, jibY+1, 72, 4, colOakDark)
	c.rect(cx-69, jibY+1, 72, 1, colOakLight)
	// Diagonal brace from mast top to jib tip.
	for i := 0; i < 26; i++ {
		x := cx - 4 - i*2
		y := jibY - i/3
		if x < cx-70 {
			break
		}
		c.px(x, y, colOakDark)
		c.px(x, y+1, colOakDark)
	}
	// Rope + hook at jib tip.
	c.rect(cx-69, jibY+6, 1, 26, colOakInk)
	c.rect(cx-71, jibY+32, 5, 6, colIronDark)
	c.px(cx-69, jibY+38, colIronHi)
}

// flagPole paints a flag on a pole (watchtower crown).
func (c *bldCanvas) flagPole(cx, topY, botY int) {
	c.rect(cx-1, topY, 3, botY-topY, colIronDark)
	c.px(cx, topY-1, colBrass)
	// Pennant flying right.
	for i := 0; i < 14; i++ {
		h := 7 - i/3
		for j := 0; j < h; j++ {
			col := colRose
			if j == h-1 {
				col = colRoseDark
			}
			c.px(cx+2+i, topY+1+j, col)
		}
	}
}

// anvil paints a small anvil silhouette (smithy foreground detail).
func (c *bldCanvas) anvil(cx, baseY int) {
	c.rect(cx-8, baseY-3, 16, 3, colIronDark)
	c.rect(cx-5, baseY-9, 10, 6, colIronMid)
	c.rect(cx-8, baseY-12, 16, 3, colIronDark)
	c.rect(cx-8, baseY-12, 16, 1, colIronHi)
	c.rect(cx-2, baseY-9, 4, 6, colIronDark) // waist
}

// forgeInterior repaints an arch doorway's void as a glowing forge mouth:
// hot gradient with ember pixels (smithy).
func (c *bldCanvas) forgeInterior(sp archSpec) {
	for y := sp.topY; y <= sp.botY; y++ {
		for x := sp.cx - sp.ow; x <= sp.cx+sp.ow; x++ {
			if !sp.inside(x, y) {
				continue
			}
			t := float64(y-sp.topY) / float64(max(1, sp.botY-sp.topY))
			var col color.RGBA
			switch {
			case t < 0.25:
				col = color.RGBA{0x4A, 0x26, 0x18, 0xFF}
			case t < 0.6:
				col = color.RGBA{0x8A, 0x46, 0x22, 0xFF}
			default:
				col = color.RGBA{0xE0, 0x86, 0x36, 0xFF}
			}
			if c.hash(x, y)%7 == 0 {
				col = colBrass
			} else if c.hash(x+3, y)%11 == 0 {
				col = color.RGBA{0xF5, 0xC4, 0x6A, 0xFF}
			}
			c.px(x, y, col)
		}
	}
}

// ---------------------------------------------------------------------------
// P2 buildings.
// ---------------------------------------------------------------------------

// Chapel: symmetric stone chapel, 256x240, pointed portal + rose window.
var chapelDoorSpec = archSpec{cx: 128, topY: 176, botY: 210, ow: 20, archH: 14, pointed: true}

func renderChapelArt() *image.RGBA {
	const W, H = 256, 240
	c := newBldCanvas(W, H, 37)

	// Steep gable roof.
	c.gableRoof(128, 22, 100, 122, false)

	// Foundation first (doorstep draws on top).
	c.foundation(16, 240, 210, 239)

	// Masonry walls + corner buttresses.
	c.stoneWall(24, 100, 232, 210, 5)
	for _, bx := range []int{28, 216} {
		c.stoneWall(bx, 114, bx+12, 210, bx)
		c.rect(bx-1, 110, 14, 4, colWallCap)
		c.rect(bx-1, 110, 14, 1, colWallInk)
	}
	c.quoins(24, 100, 208, 110)

	// Rose window + flanking lancets on the upper wall.
	c.roseWindow(128, 128, 15)
	c.pointedWindow(66, 150, 192, 9, false, false)
	c.pointedWindow(190, 150, 192, 9, false, false)

	// Pointed portal doorway (DoorStyleChapel double doors).
	c.archDoorway(chapelDoorSpec, false)

	// Stone gable cross.
	c.rect(126, 24, 4, 16, colBrass)
	c.rect(120, 28, 16, 4, colBrass)
	c.rect(126, 24, 1, 16, colOakInk)

	// Corner pinnacle blocks on the eaves.
	for _, px := range []int{22, 232} {
		c.rect(px, 96, 8, 10, colWallMid)
		c.rect(px+1, 94, 6, 3, colWallCap)
		c.px(px+3, 92, colBrass)
	}

	return c.img
}

// Smithy: forge-fronted workshop, 272x216, glowing forge mouth + anvil.
var smithyDoorSpec = archSpec{cx: 136, topY: 138, botY: 188, ow: 34, archH: 16}

func renderSmithyArt() *image.RGBA {
	const W, H = 272, 216
	c := newBldCanvas(W, H, 41)

	c.gableRoof(136, 20, 92, 126, true)
	c.foundation(16, 256, 188, 215)

	// Half-timbered walls.
	c.plasterWall(22, 96, 250, 188)
	c.oakBeamH(22, 250, 96, 5)
	c.oakBeamH(22, 250, 140, 4)
	for _, px := range []int{30, 76, 122, 168, 214, 244} {
		c.oakBeamV(px, 96, 188, 5)
	}
	c.quoins(22, 96, 228, 92)
	c.eaveBeam(18, 254, 90, 6)

	// Small windows on the upper floor.
	c.window(52, 106, 20, 18, false, false)
	c.window(196, 106, 20, 18, false, false)

	// Wide forge mouth + glowing interior + anvil.
	c.archDoorway(smithyDoorSpec, true)
	c.forgeInterior(smithyDoorSpec)
	c.anvil(196, 190)

	// Big forge chimney with smoke slot.
	c.chimney(52, 30, 100, 24)

	return c.img
}

// Market hall: long low arcaded hall, 288x150, awning + hanging sign.
var marketDoorSpec = archSpec{cx: 144, topY: 102, botY: 126, ow: 24, archH: 10}

func renderMarketArt() *image.RGBA {
	const W, H = 288, 150
	c := newBldCanvas(W, H, 53)

	// Shallow gable roof.
	c.gableRoof(144, 54, 82, 140, false)
	c.foundation(14, 274, 126, 149)

	// Stone-ish hall walls (lighter coursing reads as a market hall).
	c.stoneWall(18, 82, 270, 126, 77)
	c.quoins(18, 82, 252, 44)
	c.oakBeamH(18, 270, 82, 4)

	// Small upper windows flanking the centre.
	c.window(52, 84, 18, 16, false, false)
	c.window(218, 84, 18, 16, false, false)
	c.window(136, 86, 16, 10, false, false)

	// Central doorway.
	c.archDoorway(marketDoorSpec, true)

	// Twin shop awnings flanking the doorway (stall canopies).
	c.awning(34, 110, 102, 14)
	c.awning(178, 254, 102, 14)

	return c.img
}

// Dock warehouse: wide masonry cargo hall, 320x200, double cargo doors + crane.
var dockDoorSpec = archSpec{cx: 160, topY: 126, botY: 172, ow: 46, archH: 14}

func renderDockWarehouseArt() *image.RGBA {
	const W, H = 320, 200
	c := newBldCanvas(W, H, 67)

	// Low-pitch gable roof.
	c.gableRoof(160, 62, 96, 148, false)
	c.foundation(12, 308, 172, 199)

	// Heavy masonry walls.
	c.stoneWall(16, 100, 304, 172, 91)
	c.quoins(16, 100, 288, 72)
	c.oakBeamH(16, 304, 100, 4)
	c.eaveBeam(14, 306, 94, 5)

	// Small high windows.
	c.window(48, 112, 18, 16, false, false)
	c.window(254, 112, 18, 16, false, false)

	// Big cargo doorway + stacked crates beside it.
	c.archDoorway(dockDoorSpec, false)
	c.rect(236, 156, 16, 14, colOakDark)
	c.rect(236, 156, 16, 2, colOakInk)
	c.rect(240, 150, 14, 8, colOakMid)
	c.rect(240, 150, 14, 2, colOakInk)
	c.rect(254, 162, 12, 8, colOakShadow)
	c.rect(254, 162, 12, 2, colOakInk)

	// Dockside crane in the foreground (right side).
	c.craneJib(292, 36, 196, 58)

	return c.img
}

// Watchtower: stone shaft + timber crown, 150x240, flag + arrow slits.
var watchtowerDoorSpec = archSpec{cx: 75, topY: 186, botY: 222, ow: 13, archH: 10}

func renderWatchtowerArt() *image.RGBA {
	const W, H = 150, 240
	c := newBldCanvas(W, H, 71)

	// Crown: steep pyramid roof + flag.
	c.gableRoof(75, 34, 66, 52, true)
	c.flagPole(75, 12, 34)

	// Foundation first (doorstep draws on top).
	c.foundation(36, 114, 226, 239)

	// Timber crown cabin with railing.
	c.plasterWall(36, 66, 114, 122)
	c.oakBeamH(34, 116, 66, 5)
	c.oakBeamH(34, 116, 118, 4)
	for _, px := range []int{38, 72, 106} {
		c.oakBeamV(px, 66, 122, 5)
	}
	c.window(62, 80, 16, 18, false, false)
	c.window(88, 80, 16, 18, false, false)

	// Stone shaft + arrow slits.
	c.stoneWall(42, 122, 108, 226, 13)
	c.quoins(42, 122, 66, 104)
	// Railing along the shaft top (within the shaft face so nothing floats).
	c.oakBeamH(44, 106, 124, 3)
	for x := 46; x < 104; x += 8 {
		c.rect(x, 120, 2, 6, colOakDark)
	}
	c.arrowSlit(75, 140, 158)
	c.arrowSlit(75, 176, 196)

	// Doorway at shaft base.
	c.archDoorway(watchtowerDoorSpec, false)

	return c.img
}

// RenderBuildingArt returns the procedural HD sprite for a building ID, or
// nil when the ID has no procedural art (falls back to the embedded PNG).
func RenderBuildingArt(id string) *image.RGBA {
	if isProtoBuilding(id) {
		im, _, ok := RenderProtoBuilding(id, "alderbury", 0)
		if ok {
			return im
		}
	}
	switch id {
	case "cottage":
		return renderCottageArt()
	case "tavern":
		return renderTavernArt()
	case "chapel":
		return renderChapelArt()
	case "smithy":
		return renderSmithyArt()
	case "market":
		return renderMarketArt()
	case "dock_warehouse":
		return renderDockWarehouseArt()
	case "watchtower":
		return renderWatchtowerArt()
	}
	return nil
}

// BuildingArtIDs lists the building IDs with procedural art.
func BuildingArtIDs() []string {
	return []string{"cottage", "tavern", "chapel", "smithy", "market", "dock_warehouse", "watchtower"}
}

// buildingArtSize returns the pixel dimensions of each procedural sprite.
func buildingArtSize(id string) (int, int) {
	switch id {
	case "cottage":
		return 256, 176
	case "tavern":
		return 280, 208
	case "chapel":
		return 256, 240
	case "smithy":
		return 272, 216
	case "market":
		return 288, 150
	case "dock_warehouse":
		return 320, 200
	case "watchtower":
		return 150, 240
	}
	return 0, 0
}

// BuildingDoorAnchor returns the normalized (0..1) centre of the painted
// doorway arch for a building ID, measured from the top-left of the sprite.
// building_meta.go records these values as DoorAnchorX/DoorAnchorY.
func BuildingDoorAnchor(id string) (ux, uy float64, ok bool) {
	// R1 prototypes record their measured anchors in building_meta.go (the
	// old 256x176/280x208/256x240 legacy canvases no longer apply to them).
	if isProtoBuilding(id) {
		if m, exists := BuildingMetaFor(id); exists {
			return m.DoorAnchorX, m.DoorAnchorY, true
		}
	}
	var sp archSpec
	switch id {
	case "cottage":
		sp = cottageDoorSpec
	case "tavern":
		sp = tavernDoorSpec
	case "chapel":
		sp = chapelDoorSpec
	case "smithy":
		sp = smithyDoorSpec
	case "market":
		sp = marketDoorSpec
	case "dock_warehouse":
		sp = dockDoorSpec
	case "watchtower":
		sp = watchtowerDoorSpec
	default:
		return 0, 0, false
	}
	w, h := buildingArtSize(id)
	cx, cy := sp.center()
	return cx / float64(w), cy / float64(h), true
}

// ---------------------------------------------------------------------------
// P4: regional/city facade variants (docs/HOUSE_ASSET_PLAN.md §P4).
//
// The four towns share the same seven building sprites, differentiated by a
// palette + coursing theme applied while rendering:
//
//	alderbury  — base limestone/oak/thatch (the committed PNGs)
//	bruges     — Flemish brick: terracotta masonry courses, grey wood shingles
//	eisenberg  — Harz mining town: soot-dark timber walls, dark slate roofs
//	winchester — gothic capital: pale cool limestone, slate roofs, pointed arches
//
// Variants only recolour/retexture — never move walls, openings or anchors —
// so DoorAnchorX/Y, WindowPoints, footprints, shadows and door FX stay valid.
// The theme swaps the shared wall/oak/roof palette vars for the duration of
// one render and restores them afterwards; rendering only happens offline
// (proofgen) or in tests, never on the game thread.
// ---------------------------------------------------------------------------

// bldBrickCourses switches stoneWall from ashlar blocks to brick courses.
var bldBrickCourses bool

// bldPointedArches forces every doorway arch to the gothic pointed profile.
var bldPointedArches bool

// bldPaletteSnapshot captures every palette var the building renderer can
// touch so a city theme can be applied and fully reverted.
type bldPaletteSnapshot struct {
	wallInk, wallMortar, wallDeep, wallShadow, wallMid, wallMidWarm, wallLight, wallHi, wallCap color.RGBA
	oakInk, oakDark, oakShadow, oakMid, oakLight, oakHi                color.RGBA
	ironDark, ironMid, ironHi, brass                                  color.RGBA
	deep, glass, lit                                                  color.RGBA
	leafDark, leafMid, leafHi                                         color.RGBA
	rose, roseDark, roseHi                                            color.RGBA
	thatch, thatchDk                                                  color.RGBA
	brick, pointed                                                    bool
}

func snapBldPalette() bldPaletteSnapshot {
	return bldPaletteSnapshot{
		wallInk: colWallInk, wallMortar: colWallMortar, wallDeep: colWallDeep,
		wallShadow: colWallShadow, wallMid: colWallMid, wallMidWarm: colWallMidWarm,
		wallLight: colWallLight, wallHi: colWallHi, wallCap: colWallCap,
		oakInk: colOakInk, oakDark: colOakDark, oakShadow: colOakShadow,
		oakMid: colOakMid, oakLight: colOakLight, oakHi: colOakHi,
		ironDark: colIronDark, ironMid: colIronMid, ironHi: colIronHi, brass: colBrass,
		deep: colBldDeep, glass: colBldGlass, lit: colBldLit,
		leafDark: colLeafDark, leafMid: colLeafMid, leafHi: colLeafHi,
		rose: colRose, roseDark: colRoseDark, roseHi: colRoseHi,
		thatch: colThatch, thatchDk: colThatchDk,
		brick: bldBrickCourses, pointed: bldPointedArches,
	}
}

func (s bldPaletteSnapshot) restore() {
	colWallInk, colWallMortar, colWallDeep, colWallShadow, colWallMid, colWallMidWarm = s.wallInk, s.wallMortar, s.wallDeep, s.wallShadow, s.wallMid, s.wallMidWarm
	colWallLight, colWallHi, colWallCap = s.wallLight, s.wallHi, s.wallCap
	colOakInk, colOakDark, colOakShadow, colOakMid, colOakLight, colOakHi = s.oakInk, s.oakDark, s.oakShadow, s.oakMid, s.oakLight, s.oakHi
	colIronDark, colIronMid, colIronHi, colBrass = s.ironDark, s.ironMid, s.ironHi, s.brass
	colBldDeep, colBldGlass, colBldLit = s.deep, s.glass, s.lit
	colLeafDark, colLeafMid, colLeafHi = s.leafDark, s.leafMid, s.leafHi
	colRose, colRoseDark, colRoseHi = s.rose, s.roseDark, s.roseHi
	colThatch, colThatchDk = s.thatch, s.thatchDk
	bldBrickCourses, bldPointedArches = s.brick, s.pointed
}

// applyBldCityTheme rewrites the shared palette vars for a city facade
// variant. Unknown/empty city IDs leave the base palette untouched.
func applyBldCityTheme(city string) {
	bldBrickCourses, bldPointedArches = false, false
	switch city {
	case "bruges":
		// Flemish brick + weathered wood shingles.
		colWallMortar = color.RGBA{0x7A, 0x66, 0x52, 0xFF}
		colWallDeep = color.RGBA{0x5E, 0x40, 0x30, 0xFF}
		colWallShadow = color.RGBA{0x76, 0x54, 0x3E, 0xFF}
		colWallMid = color.RGBA{0x90, 0x58, 0x40, 0xFF}
		colWallMidWarm = color.RGBA{0x9C, 0x60, 0x44, 0xFF}
		colWallLight = color.RGBA{0xB2, 0x74, 0x54, 0xFF}
		colWallHi = color.RGBA{0xC8, 0x90, 0x68, 0xFF}
		colWallCap = color.RGBA{0xD4, 0xA6, 0x7C, 0xFF}
		colThatch = color.RGBA{0x4E, 0x46, 0x3C, 0xFF}
		colThatchDk = color.RGBA{0x3A, 0x34, 0x2C, 0xFF}
		bldBrickCourses = true
	case "eisenberg":
		// Soot-dark Harz timber + blue-grey slate.
		colWallMortar = color.RGBA{0x38, 0x2E, 0x24, 0xFF}
		colWallDeep = color.RGBA{0x48, 0x3A, 0x2C, 0xFF}
		colWallShadow = color.RGBA{0x5C, 0x48, 0x36, 0xFF}
		colWallMid = color.RGBA{0x72, 0x58, 0x40, 0xFF}
		colWallMidWarm = color.RGBA{0x7E, 0x60, 0x42, 0xFF}
		colWallLight = color.RGBA{0x90, 0x70, 0x4E, 0xFF}
		colWallHi = color.RGBA{0xA6, 0x84, 0x5C, 0xFF}
		colWallCap = color.RGBA{0xB6, 0x92, 0x66, 0xFF}
		colThatch = color.RGBA{0x3E, 0x44, 0x4E, 0xFF}
		colThatchDk = color.RGBA{0x2C, 0x31, 0x3A, 0xFF}
	case "winchester":
		// Pale cool gothic limestone + dark slate + pointed arches.
		colWallMortar = color.RGBA{0x52, 0x4C, 0x42, 0xFF}
		colWallDeep = color.RGBA{0x5A, 0x56, 0x4E, 0xFF}
		colWallShadow = color.RGBA{0x70, 0x6A, 0x60, 0xFF}
		colWallMid = color.RGBA{0x88, 0x82, 0x74, 0xFF}
		colWallMidWarm = color.RGBA{0x90, 0x88, 0x7A, 0xFF}
		colWallLight = color.RGBA{0xA4, 0x9C, 0x8C, 0xFF}
		colWallHi = color.RGBA{0xBA, 0xB2, 0xA0, 0xFF}
		colWallCap = color.RGBA{0xC8, 0xC0, 0xAE, 0xFF}
		colThatch = color.RGBA{0x40, 0x44, 0x50, 0xFF}
		colThatchDk = color.RGBA{0x2E, 0x32, 0x3C, 0xFF}
		bldPointedArches = true
	}
}

// BuildingVariantCities lists the cities that get their own facade variant
// PNGs (<city>_<id>.png). Alderbury uses the base sprites.
func BuildingVariantCities() []string {
	return []string{"bruges", "eisenberg", "winchester"}
}

// RenderBuildingArtFor returns the procedural HD sprite for a building ID in
// a given city's facade variant. Unknown cities and alderbury return the
// base art. The rendered image always has the same dimensions as the base
// sprite, so anchors, window points, footprints and shadows are unchanged.
func RenderBuildingArtFor(id, city string) *image.RGBA {
	if isProtoBuilding(id) {
		im, _, ok := RenderProtoBuilding(id, city, 0)
		if ok {
			return im
		}
	}
	switch city {
	case "bruges", "eisenberg", "winchester":
		snap := snapBldPalette()
		defer snap.restore()
		applyBldCityTheme(city)
		return RenderBuildingArt(id)
	}
	return RenderBuildingArt(id)
}

// BuildingVariantCount returns the number of curated R1 variants baked for a
// building ID (2 for the cottage/tavern/chapel prototypes, 1 for legacy art).
func BuildingVariantCount(id string) int {
	return ProtoBuildingVariantCount(id)
}

// RenderBuildingArtVariant renders variant k (0 or 1) of a building for a
// city. Legacy buildings only have variant 0 and ignore the city theme rules
// of the prototype PaintCtx.
func RenderBuildingArtVariant(id, city string, variant int) *image.RGBA {
	if isProtoBuilding(id) {
		im, _, ok := RenderProtoBuilding(id, city, variant)
		if ok {
			return im
		}
	}
	return RenderBuildingArtFor(id, city)
}

// ProtoBuildingMeta returns the measured BuildingMeta for a prototype
// variant (used to generate/verify the static metadata table).
func ProtoBuildingMeta(id, city string, variant int) (BuildingMeta, bool) {
	_, m, ok := RenderProtoBuilding(id, city, variant)
	return m, ok
}

// BuildingAssetKey maps (city, building ID, variant) to the embed key /
// filename stem under assets/sprites/buildings/:
//
//	v0: Alderbury -> "<id>"            (base PNG)
//	    other cities -> "<city>_<id>"  (city facade PNG)
//	v1+: "<city>_<id>_v<k>.png"        (curated prototype variant)
func BuildingAssetKey(city, id string, variant int) string {
	city = NormalizeProtoCity(city)
	if variant <= 0 {
		if city == "alderbury" {
			return id
		}
		return city + "_" + id
	}
	return city + "_" + id + "_v" + itoa(variant)
}

// BuildingAssetKeysFor returns every asset key a building ID can use across
// cities and variants (used by asset loading and QA).
func BuildingAssetKeysFor(id string) []string {
	var keys []string
	for _, city := range ProtoBuildingCities() {
		for v := 0; v < BuildingVariantCount(id); v++ {
			keys = append(keys, BuildingAssetKey(city, id, v))
		}
	}
	return keys
}

// BuildingVariantForTile deterministically picks one of the baked variants
// for a building instance from its map tile, city and building ID so several
// cottages/taverns/chapels in one town show different silhouettes.
func BuildingVariantForTile(id, city string, tileX, tileY int) int {
	n := BuildingVariantCount(id)
	if n <= 1 {
		return 0
	}
	h := tileHash(tileX*31+tileY*17+len(id)*11+cityIndex(city)*29, tileX*3+tileY*5+len(city)*7)
	if h < 0 {
		h = -h
	}
	return h % n
}
