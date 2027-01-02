// Generates the bald underwear base body sheets: chunky pixels, dark outline,
// about 2.5 heads, same torso in every standing frame.
package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

const (
	sheetW = 96
	sheetH = 72
	bodyCX = 48
	footY  = 69

	headRy      = 12
	headRxFront = 11
	headRxSide  = 9
	headH       = headRy*2 + 1 // 25
	neckH       = 2
	torsoH      = 15
	legH        = 20
	torsoFront  = 22
	torsoSide   = 12

	idEmpty   byte = 0
	idSkin    byte = 1
	idCloth   byte = 2
	idJoint   byte = 3
	idOutline byte = 4
)

var (
	colOutline = color.NRGBA{0x3E, 0x2A, 0x22, 0xFF}
	colSkinL   = color.NRGBA{0xF6, 0xC8, 0xA4, 0xFF}
	colSkin    = color.NRGBA{0xE8, 0xA8, 0x78, 0xFF}
	colSkinD   = color.NRGBA{0xC4, 0x80, 0x58, 0xFF}
	colJoint   = color.NRGBA{0xA8, 0x68, 0x40, 0xFF}
	colClothL  = color.NRGBA{0xF3, 0xE0, 0xB8, 0xFF}
	colCloth   = color.NRGBA{0xE2, 0xC8, 0x96, 0xFF}
	colClothD  = color.NRGBA{0xC4, 0x9A, 0x62, 0xFF}
	colEye     = color.NRGBA{0x3E, 0x2A, 0x22, 0xFF}
)

type canvas struct {
	pix [sheetH][sheetW]byte
}

func (c *canvas) plot(x, y int, id byte) {
	if x < 0 || y < 0 || x >= sheetW || y >= sheetH || id == idEmpty {
		return
	}
	// Joints and cloth may replace skin. Outline is applied later.
	if c.pix[y][x] == idEmpty || id == idCloth || id == idJoint || c.pix[y][x] == idSkin {
		c.pix[y][x] = id
	}
}

func (c *canvas) force(x, y int, id byte) {
	if x < 0 || y < 0 || x >= sheetW || y >= sheetH {
		return
	}
	c.pix[y][x] = id
}

func (c *canvas) rect(x, y, w, h int, id byte) {
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			c.plot(x+i, y+j, id)
		}
	}
}

func (c *canvas) disc(x, y, r int, id byte) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r+r/2 {
				c.plot(x+dx, y+dy, id)
			}
		}
	}
}

func (c *canvas) ellipse(cx, cy, rx, ry int, id byte) {
	if rx < 1 || ry < 1 {
		return
	}
	for y := -ry; y <= ry; y++ {
		for x := -rx; x <= rx; x++ {
			if x*x*ry*ry+y*y*rx*rx <= rx*rx*ry*ry {
				c.plot(cx+x, cy+y, id)
			}
		}
	}
}

func (c *canvas) stroke(x0, y0, x1, y1, r int, id byte) {
	n := abs(x1 - x0)
	if d := abs(y1 - y0); d > n {
		n = d
	}
	if n == 0 {
		c.disc(x0, y0, r, id)
		return
	}
	for i := 0; i <= n; i++ {
		c.disc(x0+(x1-x0)*i/n, y0+(y1-y0)*i/n, r, id)
	}
}

func (c *canvas) limb(x0, y0, x1, y1 int) {
	c.stroke(x0, y0, x1, y1, 2, idSkin)
	mx, my := (x0+x1)/2, (y0+y1)/2
	c.disc(mx, my, 2, idJoint)
}

func (c *canvas) outline() {
	var mark [sheetH][sheetW]bool
	for y := 0; y < sheetH; y++ {
		for x := 0; x < sheetW; x++ {
			if c.pix[y][x] != idEmpty {
				continue
			}
			if c.filled(x-1, y) || c.filled(x+1, y) || c.filled(x, y-1) || c.filled(x, y+1) {
				mark[y][x] = true
			}
		}
	}
	for y := 0; y < sheetH; y++ {
		for x := 0; x < sheetW; x++ {
			if mark[y][x] {
				c.pix[y][x] = idOutline
			}
		}
	}
}

func (c *canvas) filled(x, y int) bool {
	if x < 0 || y < 0 || x >= sheetW || y >= sheetH {
		return false
	}
	return c.pix[y][x] != idEmpty
}

func (c *canvas) image(cx int) *image.NRGBA {
	c.outline()
	im := image.NewNRGBA(image.Rect(0, 0, sheetW, sheetH))
	for y := 0; y < sheetH; y++ {
		for x := 0; x < sheetW; x++ {
			id := c.pix[y][x]
			if id == idEmpty {
				continue
			}
			im.SetNRGBA(x, y, shade(id, x, cx))
		}
	}
	return im
}

func shade(id byte, x, cx int) color.NRGBA {
	switch id {
	case idOutline:
		return colOutline
	case idJoint:
		return colJoint
	case idCloth:
		if x < cx-1 {
			return colClothL
		}
		if x > cx+2 {
			return colClothD
		}
		return colCloth
	default:
		if x < cx-2 {
			return colSkinL
		}
		if x > cx+3 {
			return colSkinD
		}
		return colSkin
	}
}

type core struct {
	cx, headTop, headRx int
	torsoY, hipY        int
	torsoW              int
	view                string // front, side, back
}

func standCore(view string, lean int) core {
	headTop := footY - (headH + neckH + torsoH + legH)
	cx := bodyCX + lean
	rx := headRxFront
	tw := torsoFront
	if view == "side" {
		rx = headRxSide
		tw = torsoSide
		cx += 2
	}
	torsoY := headTop + headH + neckH
	return core{cx: cx, headTop: headTop, headRx: rx, torsoY: torsoY, hipY: torsoY + torsoH, torsoW: tw, view: view}
}

func (c *canvas) coreBody(p core) {
	c.rect(p.cx-2, p.headTop+headH-2, 5, neckH+3, idSkin)
	c.rect(p.cx-p.torsoW/2, p.torsoY, p.torsoW, torsoH, idSkin)
	cy := p.headTop + headRy
	c.ellipse(p.cx, cy, p.headRx, headRy, idSkin)
	if p.view == "side" {
		c.rect(p.cx+p.headRx-1, cy-1, 3, 5, idSkin)
	} else {
		c.rect(p.cx-p.headRx-2, cy-1, 3, 5, idSkin)
		c.rect(p.cx+p.headRx, cy-1, 3, 5, idSkin)
	}
	// Briefs sit on the hip. Chest above them stays bare skin.
	uy := p.torsoY + torsoH - 6
	c.rect(p.cx-p.torsoW/2, uy, p.torsoW, 7, idCloth)
	c.rect(p.cx-p.torsoW/2, uy, p.torsoW, 2, idJoint)
	c.rect(p.cx-2, uy+5, 5, 2, idCloth)
}

func (c *canvas) hand(x, y int) { c.disc(x, y, 2, idSkin) }

func (c *canvas) foot(x, y int) { c.rect(x-3, y-2, 7, 3, idSkin) }

func paintFront(p core, lFoot, rFoot, lHand, rHand image.Point) *image.NRGBA {
	var c canvas
	c.limb(p.cx-4, p.hipY, lFoot.X, lFoot.Y)
	c.limb(p.cx+4, p.hipY, rFoot.X, rFoot.Y)
	c.foot(lFoot.X, lFoot.Y)
	c.foot(rFoot.X, rFoot.Y)
	shY := p.torsoY + 2
	c.limb(p.cx-p.torsoW/2, shY, lHand.X, lHand.Y)
	c.limb(p.cx+p.torsoW/2-1, shY, rHand.X, rHand.Y)
	c.hand(lHand.X, lHand.Y)
	c.hand(rHand.X, rHand.Y)
	c.coreBody(p)
	im := c.image(p.cx)
	if p.view != "back" {
		drawFace(im, p, "front")
	}
	return im
}

func paintSide(p core, farFoot, nearFoot, farHand, nearHand image.Point) *image.NRGBA {
	var c canvas
	c.limb(p.cx-1, p.hipY, farFoot.X, farFoot.Y)
	c.foot(farFoot.X, farFoot.Y)
	c.limb(p.cx-2, p.torsoY+2, farHand.X, farHand.Y)
	c.hand(farHand.X, farHand.Y)
	c.limb(p.cx+1, p.hipY, nearFoot.X, nearFoot.Y)
	c.foot(nearFoot.X, nearFoot.Y)
	c.limb(p.cx+2, p.torsoY+2, nearHand.X, nearHand.Y)
	c.hand(nearHand.X, nearHand.Y)
	c.coreBody(p)
	im := c.image(p.cx)
	drawFace(im, p, "side")
	return im
}

func drawFace(im *image.NRGBA, p core, view string) {
	y := p.headTop + 10
	if view == "side" {
		eye(im, p.cx+3, y)
		mouth(im, p.cx+5, p.headTop+18)
		return
	}
	eye(im, p.cx-7, y)
	eye(im, p.cx+4, y)
	mouth(im, p.cx-1, p.headTop+18)
}

func eye(im *image.NRGBA, x, y int) {
	// Small oval, taller than it is wide.
	for j, row := range []string{".X.", "XXX", "XXX", ".X."} {
		for i, ch := range row {
			if ch == 'X' {
				im.SetNRGBA(x+i, y+j, colEye)
			}
		}
	}
}

func mouth(im *image.NRGBA, x, y int) {
	for i := 0; i < 3; i++ {
		im.SetNRGBA(x+i, y, colEye)
	}
}

func pt(x, y int) image.Point { return image.Point{X: x, Y: y} }

func frontIdle() *image.NRGBA {
	p := standCore("front", 0)
	return paintFront(p,
		pt(p.cx-5, footY), pt(p.cx+5, footY),
		pt(p.cx-p.torsoW/2-2, p.torsoY+torsoH-2),
		pt(p.cx+p.torsoW/2+1, p.torsoY+torsoH-2),
	)
}

func backIdle() *image.NRGBA {
	p := standCore("back", 0)
	return paintFront(p,
		pt(p.cx-5, footY), pt(p.cx+5, footY),
		pt(p.cx-p.torsoW/2-2, p.torsoY+torsoH-2),
		pt(p.cx+p.torsoW/2+1, p.torsoY+torsoH-2),
	)
}

func sideIdle() *image.NRGBA {
	p := standCore("side", 0)
	return paintSide(p,
		pt(p.cx-2, footY), pt(p.cx+3, footY),
		pt(p.cx-1, p.torsoY+torsoH-1), pt(p.cx+8, p.torsoY+torsoH-2),
	)
}

// Walk keeps the head and torso locked. Only hands and feet move.
func frontWalk(frame int) *image.NRGBA {
	p := standCore("front", 0)
	type step struct{ ldx, ldy, rdx, rdy, lax, lay, rax, ray int }
	steps := []step{
		{-1, 0, 4, -7, 3, 1, -4, -3},
		{0, 0, 2, -3, 2, 0, -2, -1},
		{3, -6, 0, 0, -3, -2, 3, 1},
		{4, -7, -1, 0, -4, -3, 3, 1},
		{4, 0, -1, -7, -3, 1, 4, -3},
		{2, 0, 0, -3, -2, 0, 2, -1},
		{0, 0, 3, -6, 3, -2, -3, 1},
		{-1, -7, 4, 0, 4, -3, -3, 1},
	}
	s := steps[frame%8]
	return paintFront(p,
		pt(p.cx-5+s.ldx, footY+s.ldy), pt(p.cx+5+s.rdx, footY+s.rdy),
		pt(p.cx-p.torsoW/2-2+s.lax, p.torsoY+torsoH-2+s.lay),
		pt(p.cx+p.torsoW/2+1+s.rax, p.torsoY+torsoH-2+s.ray),
	)
}

func backWalk(frame int) *image.NRGBA {
	p := standCore("back", 0)
	im := frontWalk(frame)
	// Rebuild with the back core so the face is omitted and the torso matches idle back.
	type step struct{ ldx, ldy, rdx, rdy, lax, lay, rax, ray int }
	steps := []step{
		{-1, 0, 4, -7, 3, 1, -4, -3},
		{0, 0, 2, -3, 2, 0, -2, -1},
		{3, -6, 0, 0, -3, -2, 3, 1},
		{4, -7, -1, 0, -4, -3, 3, 1},
		{4, 0, -1, -7, -3, 1, 4, -3},
		{2, 0, 0, -3, -2, 0, 2, -1},
		{0, 0, 3, -6, 3, -2, -3, 1},
		{-1, -7, 4, 0, 4, -3, -3, 1},
	}
	s := steps[frame%8]
	_ = im
	return paintFront(p,
		pt(p.cx-5+s.ldx, footY+s.ldy), pt(p.cx+5+s.rdx, footY+s.rdy),
		pt(p.cx-p.torsoW/2-2+s.lax, p.torsoY+torsoH-2+s.lay),
		pt(p.cx+p.torsoW/2+1+s.rax, p.torsoY+torsoH-2+s.ray),
	)
}

func sideWalk(frame int) *image.NRGBA {
	p := standCore("side", 0)
	type step struct{ fdx, fdy, ndx, ndy, fax, fay, nax, nay int }
	steps := []step{
		{-8, -6, 9, 0, -4, -2, 6, 2},
		{-3, -2, 4, 0, -1, 0, 3, 0},
		{2, 0, -2, -6, 2, 1, -3, -2},
		{7, 0, -7, -5, 4, 1, -5, -2},
		{9, 0, -8, -6, 6, 2, -4, -2},
		{4, 0, -3, -2, 3, 0, -1, 0},
		{-2, -6, 2, 0, -3, -2, 2, 1},
		{-7, -5, 7, 0, -5, -2, 4, 1},
	}
	s := steps[frame%8]
	return paintSide(p,
		pt(p.cx+s.fdx, footY+s.fdy), pt(p.cx+s.ndx, footY+s.ndy),
		pt(p.cx+s.fax, p.torsoY+torsoH-1+s.fay), pt(p.cx+8+s.nax, p.torsoY+torsoH-2+s.nay),
	)
}

func frontRun(frame int) *image.NRGBA {
	p := standCore("front", 0)
	type step struct{ ldx, ldy, rdx, rdy, lax, lay, rax, ray int }
	steps := []step{
		{-3, -2, 6, -10, 5, 2, -6, -5},
		{1, -8, 2, -4, -4, -3, 4, -1},
		{6, -10, -3, -2, -6, -5, 5, 2},
		{2, -4, 1, -8, 4, -1, -4, -3},
	}
	s := steps[frame%4]
	return paintFront(p,
		pt(p.cx-5+s.ldx, footY+s.ldy), pt(p.cx+5+s.rdx, footY+s.rdy),
		pt(p.cx-p.torsoW/2-2+s.lax, p.torsoY+torsoH-3+s.lay),
		pt(p.cx+p.torsoW/2+1+s.rax, p.torsoY+torsoH-3+s.ray),
	)
}

func backRun(frame int) *image.NRGBA {
	p := standCore("back", 0)
	type step struct{ ldx, ldy, rdx, rdy, lax, lay, rax, ray int }
	steps := []step{
		{-3, -2, 6, -10, 5, 2, -6, -5},
		{1, -8, 2, -4, -4, -3, 4, -1},
		{6, -10, -3, -2, -6, -5, 5, 2},
		{2, -4, 1, -8, 4, -1, -4, -3},
	}
	s := steps[frame%4]
	return paintFront(p,
		pt(p.cx-5+s.ldx, footY+s.ldy), pt(p.cx+5+s.rdx, footY+s.rdy),
		pt(p.cx-p.torsoW/2-2+s.lax, p.torsoY+torsoH-3+s.lay),
		pt(p.cx+p.torsoW/2+1+s.rax, p.torsoY+torsoH-3+s.ray),
	)
}

func sideRun(frame int) *image.NRGBA {
	p := standCore("side", 3)
	type step struct{ fdx, fdy, ndx, ndy, fax, fay, nax, nay int }
	steps := []step{
		{-10, -8, 12, -1, -6, -3, 8, 3},
		{-2, -3, 3, -7, -1, -1, 2, -4},
		{12, -1, -10, -8, 8, 3, -6, -3},
		{3, -7, -2, -3, 2, -4, -1, -1},
	}
	s := steps[frame%4]
	return paintSide(p,
		pt(p.cx+s.fdx, footY+s.fdy), pt(p.cx+s.ndx, footY+s.ndy),
		pt(p.cx+s.fax, p.torsoY+8+s.fay), pt(p.cx+10+s.nax, p.torsoY+8+s.nay),
	)
}

func frontSit() *image.NRGBA {
	p := standCore("front", 0)
	p.hipY = footY - 12
	p.torsoY = p.hipY - torsoH
	p.headTop = p.torsoY - neckH - headH
	var c canvas
	c.limb(p.cx-4, p.hipY, p.cx-12, footY-6)
	c.limb(p.cx-12, footY-6, p.cx-4, footY)
	c.limb(p.cx+4, p.hipY, p.cx+12, footY-6)
	c.limb(p.cx+12, footY-6, p.cx+4, footY)
	c.foot(p.cx-4, footY)
	c.foot(p.cx+4, footY)
	c.limb(p.cx-p.torsoW/2, p.torsoY+2, p.cx-12, footY-8)
	c.limb(p.cx+p.torsoW/2-1, p.torsoY+2, p.cx+12, footY-8)
	c.hand(p.cx-12, footY-8)
	c.hand(p.cx+12, footY-8)
	c.coreBody(p)
	im := c.image(p.cx)
	drawFace(im, p, "front")
	return im
}

func sideSit() *image.NRGBA {
	p := standCore("side", 0)
	p.hipY = footY - 12
	p.torsoY = p.hipY - torsoH
	p.headTop = p.torsoY - neckH - headH
	var c canvas
	c.limb(p.cx-1, p.hipY, p.cx+10, footY-6)
	c.limb(p.cx+10, footY-6, p.cx+2, footY)
	c.foot(p.cx+2, footY)
	c.limb(p.cx+1, p.torsoY+2, p.cx+12, footY-8)
	c.hand(p.cx+12, footY-8)
	c.coreBody(p)
	im := c.image(p.cx)
	drawFace(im, p, "side")
	return im
}

func backSit() *image.NRGBA {
	p := standCore("back", 0)
	p.hipY = footY - 12
	p.torsoY = p.hipY - torsoH
	p.headTop = p.torsoY - neckH - headH
	var c canvas
	c.limb(p.cx-4, p.hipY, p.cx-12, footY-6)
	c.limb(p.cx-12, footY-6, p.cx-4, footY)
	c.limb(p.cx+4, p.hipY, p.cx+12, footY-6)
	c.limb(p.cx+12, footY-6, p.cx+4, footY)
	c.foot(p.cx-4, footY)
	c.foot(p.cx+4, footY)
	c.limb(p.cx-p.torsoW/2, p.torsoY+2, p.cx-10, p.torsoY+torsoH)
	c.limb(p.cx+p.torsoW/2-1, p.torsoY+2, p.cx+10, p.torsoY+torsoH)
	c.hand(p.cx-10, p.torsoY+torsoH)
	c.hand(p.cx+10, p.torsoY+torsoH)
	c.coreBody(p)
	return c.image(p.cx)
}

func frontSlash(frame int) *image.NRGBA {
	p := standCore("front", 0)
	hands := []image.Point{
		pt(p.cx+8, p.torsoY-6),
		pt(p.cx+p.torsoW/2+16, p.torsoY+6),
		pt(p.cx-8, p.torsoY+torsoH+2),
	}
	h := hands[frame%3]
	return paintFront(p,
		pt(p.cx-6, footY), pt(p.cx+7, footY-1),
		pt(p.cx-p.torsoW/2-1, p.torsoY+torsoH-2), h,
	)
}

func sideSlash(frame int) *image.NRGBA {
	p := standCore("side", 0)
	hands := []image.Point{
		pt(p.cx-6, p.torsoY-4),
		pt(p.cx+18, p.torsoY+4),
		pt(p.cx+8, p.torsoY+torsoH+4),
	}
	h := hands[frame%3]
	return paintSide(p,
		pt(p.cx-3, footY), pt(p.cx+6, footY),
		pt(p.cx-2, p.torsoY+torsoH-2), h,
	)
}

func backSlash(frame int) *image.NRGBA {
	p := standCore("back", 0)
	hands := []image.Point{
		pt(p.cx+8, p.torsoY-6),
		pt(p.cx+p.torsoW/2+16, p.torsoY+4),
		pt(p.cx-6, p.torsoY+torsoH+2),
	}
	h := hands[frame%3]
	return paintFront(p,
		pt(p.cx-6, footY), pt(p.cx+7, footY),
		pt(p.cx-p.torsoW/2-1, p.torsoY+torsoH-2), h,
	)
}

func frontBow() *image.NRGBA {
	p := standCore("front", 0)
	// Empty draw: one hand extended, the other pulled to the cheek. No bow.
	return paintFront(p,
		pt(p.cx-5, footY), pt(p.cx+6, footY),
		pt(p.cx-p.torsoW/2-14, p.torsoY+4),
		pt(p.cx+2, p.headTop+14),
	)
}

func sideBow() *image.NRGBA {
	p := standCore("side", 0)
	return paintSide(p,
		pt(p.cx-2, footY), pt(p.cx+4, footY),
		pt(p.cx+16, p.torsoY+3),
		pt(p.cx-2, p.headTop+12),
	)
}

func backBow() *image.NRGBA {
	p := standCore("back", 0)
	return paintFront(p,
		pt(p.cx-5, footY), pt(p.cx+6, footY),
		pt(p.cx-p.torsoW/2-12, p.torsoY+2),
		pt(p.cx+p.torsoW/2+10, p.torsoY+2),
	)
}

func frontPull(frame int) *image.NRGBA {
	p := standCore("front", 0)
	reach := []int{6, 10, 14}[frame%3]
	return paintFront(p,
		pt(p.cx-6, footY), pt(p.cx+8, footY-1),
		pt(p.cx-16, footY-16+reach),
		pt(p.cx+16, footY-16+reach),
	)
}

func sidePull(frame int) *image.NRGBA {
	p := standCore("side", frame)
	reach := []int{6, 12, 18}[frame%3]
	return paintSide(p,
		pt(p.cx-4, footY), pt(p.cx+6, footY),
		pt(p.cx+reach, p.torsoY+6),
		pt(p.cx+reach-2, p.torsoY+10),
	)
}

func backPull(frame int) *image.NRGBA {
	p := standCore("back", 0)
	reach := []int{2, 5, 8}[frame%3]
	return paintFront(p,
		pt(p.cx-5, footY), pt(p.cx+5, footY),
		pt(p.cx-p.torsoW/2-reach, p.torsoY+4),
		pt(p.cx+p.torsoW/2+reach, p.torsoY+4),
	)
}

func drawFlat(headX, headY, dir int, face string) *image.NRGBA {
	var c canvas
	rx := headRxSide
	c.ellipse(headX, headY, rx, headRy, idSkin)
	neckX := headX + dir*(rx+2)
	c.disc(neckX, headY, 2, idSkin)
	torsoX := headX + dir*(rx+neckH+torsoH/2)
	c.rect(min(torsoX-torsoH/2, torsoX+torsoH/2), headY-torsoSide/2, torsoH, torsoSide, idSkin)
	hipX := headX + dir*(rx+neckH+torsoH+2)
	clothX := hipX
	if dir < 0 {
		clothX = hipX + dir*6
	}
	c.rect(clothX, headY-3, 7, 7, idCloth)
	footX := headX + dir*(rx+neckH+torsoH+legH)
	c.limb(hipX, headY-3, footX, headY-3)
	c.limb(hipX, headY+3, footX, headY+4)
	c.foot(footX, headY+4)
	if face == "down" {
		// Prone: both empty hands reach past the head, away from the feet.
		handX := headX - dir*(rx+10)
		c.limb(headX, headY-5, handX, headY-7)
		c.limb(headX, headY+4, handX, headY+5)
		c.hand(handX, headY-7)
		c.hand(handX, headY+5)
	} else {
		c.limb(torsoX, headY-4, hipX, headY-8)
		c.hand(hipX, headY-8)
		c.limb(torsoX, headY+3, hipX, headY+8)
		c.hand(hipX, headY+8)
	}
	im := c.image(headX)
	switch face {
	case "up":
		eye(im, headX-1, headY-10)
		mouth(im, headX-1, headY-3)
	case "side":
		eye(im, headX+dir*2, headY-2)
		mouth(im, headX+dir*4, headY+5)
	}
	return im
}

func flipH(src *image.NRGBA) *image.NRGBA {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.SetNRGBA(b.Max.X-1-(x-b.Min.X), y, src.NRGBAAt(x, y))
		}
	}
	return dst
}

func writePNG(path string, im *image.NRGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, im)
}

func main() {
	out := flag.String("out", filepath.Join("internal", "gfx", "assets", "sprites", "classes"), "class sprite directory")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		panic(err)
	}
	put := func(name string, im *image.NRGBA) {
		if err := writePNG(filepath.Join(*out, name), im); err != nil {
			panic(err)
		}
	}
	put("base.png", frontIdle())
	put("base_idle_east.png", sideIdle())
	put("base_idle_north.png", backIdle())
	put("base_idle_west.png", flipH(sideIdle()))

	for i := 0; i < 8; i++ {
		n := i + 1
		put(fileN("base_walk", n), frontWalk(i))
		put(fileDN("base_walk_east_", n), sideWalk(i))
		put(fileDN("base_walk_north_", n), backWalk(i))
		put(fileDN("base_walk_west_", n), flipH(sideWalk(i)))
	}
	for i := 0; i < 4; i++ {
		n := i + 1
		put(fileDN("base_run_south_", n), frontRun(i))
		put(fileDN("base_run_east_", n), sideRun(i))
		put(fileDN("base_run_north_", n), backRun(i))
		put(fileDN("base_run_west_", n), flipH(sideRun(i)))
	}
	for i := 0; i < 3; i++ {
		n := i + 1
		put(fileDN("base_attack_south_", n), frontSlash(i))
		put(fileDN("base_attack_east_", n), sideSlash(i))
		put(fileDN("base_attack_north_", n), backSlash(i))
		put(fileDN("base_attack_west_", n), flipH(sideSlash(i)))
		put(fileDN("base_pull_south_", n), frontPull(i))
		put(fileDN("base_pull_east_", n), sidePull(i))
		put(fileDN("base_pull_north_", n), backPull(i))
		put(fileDN("base_pull_west_", n), flipH(sidePull(i)))
	}
	put("base_sit_south.png", frontSit())
	put("base_sit_east.png", sideSit())
	put("base_sit_north.png", backSit())
	put("base_sit_west.png", flipH(sideSit()))
	put("base_bow_south.png", frontBow())
	put("base_bow_east.png", sideBow())
	put("base_bow_north.png", backBow())
	put("base_bow_west.png", flipH(sideBow()))

	// Prone and lie rest on the bottom of the sheet so the shared foot anchor still meets the ground.
	put("base_lying_east.png", drawFlat(22, 52, 1, "up"))
	put("base_lying_west.png", flipH(drawFlat(22, 52, 1, "up")))
	put("base_lying_south.png", drawFlat(48, 28, 1, "up"))
	put("base_lying_north.png", drawFlat(48, 44, -1, "down"))
}

func fileN(prefix string, n int) string {
	return prefix + string(rune('0'+n)) + ".png"
}

func fileDN(prefix string, n int) string {
	return prefix + string(rune('0'+n)) + ".png"
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
