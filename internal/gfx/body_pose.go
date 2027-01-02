package gfx

import (
	"image"
	"math"
	"sync"
)

// Local axes: across the shoulders, height above the floor, forward.
type joint struct{ x, y, z float64 }

func (p joint) add(q joint) joint       { return joint{p.x + q.x, p.y + q.y, p.z + q.z} }
func (p joint) sub(q joint) joint       { return p.add(q.mul(-1)) }
func (p joint) mul(s float64) joint     { return joint{p.x * s, p.y * s, p.z * s} }
func (p joint) dot(q joint) float64     { return p.x*q.x + p.y*q.y + p.z*q.z }
func (p joint) length() float64         { return math.Sqrt(p.dot(p)) }
func (p joint) unit() joint             { return p.mul(1 / max(.00001, p.length())) }
func blend(a, b joint, t float64) joint { return a.add(b.sub(a).mul(t)) }
func ramp(t, a, b float64) float64      { u := min(1, max(0, (t-a)/(b-a))); return u * u * (3 - 2*u) }

// Solve the two equal-length links in the plane selected by pole.
// Out-of-range targets are projected back onto the reach sphere.
func bend(root, goal, pole joint, l float64) (joint, joint) {
	delta := goal.sub(root)
	axis := delta.unit()
	if delta.length() < .001 {
		axis = joint{0, -1, 0}
	}
	half := min(l, delta.length()/2)
	plane := pole.sub(axis.mul(axis.dot(pole)))
	if plane.length() < .001 {
		plane = joint{1, 0, 0}.sub(axis.mul(axis.x))
	}
	mid := root.add(axis.mul(half)).add(plane.unit().mul(math.Sqrt(max(0, l*l-half*half))))
	return mid, root.add(axis.mul(2 * half))
}

const (
	armLink = 6.5
	legLink = 9.2
	spine   = 10.8 // torso and legs set so the figure is about 3.4 heads
	headLen = 5.0
)

type bodyPose struct {
	hip, chest, head                           joint
	shoulder, elbow, fist, pelvis, knee, ankle [2]joint
	flat, tilt                                 float64
}

func solveBody(action MotionState, t float64) bodyPose {
	var b bodyPose
	gait := action == MotionWalk || action == MotionRun
	run := action == MotionRun
	amount := ramp(t, 0, .32) * (1 - ramp(t, .68, 1))
	lean, hipHeight, shift, sway := 0.0, 19.9, 0.0, 0.0
	switch action {
	case MotionWalk, MotionRun:
		// Four-frame cycle. The run leans forward and rises a little more than the walk.
		frame := int(math.Floor(math.Mod(t, 1)*4)) % 4
		if run {
			lean = .48
			if frame == 1 || frame == 3 {
				hipHeight = 20.9
			} else {
				hipHeight = 19.4
			}
		} else if frame == 1 || frame == 3 {
			hipHeight = 20.5
		} else if frame == 2 {
			hipHeight = 20.1
		} else {
			hipHeight = 19.6
		}
	case MotionSit:
		// Hips drop into a crouch. Spine length is unchanged.
		hipHeight = 19.9 - 9.0*amount
		shift = 2 * amount
		lean = .28 * amount
	case MotionAttack:
		strike := ramp(t, .28, .52) * (1 - ramp(t, .63, 1))
		lean = .38*strike - .12*amount
		shift = 5*strike - 2*amount
		hipHeight -= 2.2 * amount
	case MotionBow:
		hipHeight -= 1.8 * amount
		lean = -.1 * amount
	case MotionPull:
		hipHeight -= 2.9 * amount
		lean = .19*amount - .51*math.Pow(math.Sin(math.Pi*t), 4)
		shift = lean * 8
	case MotionSupine:
		b.flat = amount
		lean = -amount * 1.36
		hipHeight -= 12.5 * amount
		shift = -math.Sin(lean) * 5
	}
	b.tilt = lean
	b.hip = joint{sway, hipHeight, shift}
	axis := joint{0, math.Cos(lean), math.Sin(lean)}
	b.chest = b.hip.add(axis.mul(spine))
	b.head = b.chest.add(joint{0, math.Cos(lean * .85), math.Sin(lean * .85)}.mul(headLen))
	for i := 0; i < 2; i++ {
		s := float64(2*i - 1)
		// Narrow columns: knee, ankle, and toe share one forward line.
		b.pelvis[i] = b.hip.add(joint{s * 3.0, 0, 0})
		b.shoulder[i] = b.chest.add(joint{s * 5.1, 0, 0})
		foot := joint{b.pelvis[i].x, 2, 0}
		hand := b.shoulder[i].add(joint{s * 2.7, -11.6, .2})
		pole := joint{s * .13, 0, -1}
		if gait {
			frame := int(math.Floor(math.Mod(t, 1)*4)) % 4
			reach := 0.55
			if run {
				reach = 1.35
			}
			step := 0
			if frame == 1 {
				step = -1
			} else if frame == 3 {
				step = 1
			}
			foot = joint{b.pelvis[i].x, 2, b.hip.z}
			arm := 0.0
			if step != 0 && int(s) == step {
				foot.z = b.hip.z + reach
				foot.y = 2.4
				arm = -1
			} else if step != 0 && int(s) == -step {
				arm = 1
			}
			// Opposite arm swings forward. The run swing is larger than the walk.
			swingY, swingZ := 1.3, 1.6
			if run {
				swingY, swingZ = 2.7, 3.3
			}
			hand = b.shoulder[i].add(joint{s * (1.3 + 0.7*arm), -9.4 - swingY*arm, swingZ * arm})
			pole = joint{s * .12, -.05, 0}
		}
		switch action {
		case MotionSit:
			foot = blend(foot, joint{s * 3.0, 2, 2}, amount)
			hand = blend(hand, b.shoulder[i].add(joint{s * 1.4, -5.8, .7}), amount)
			pole = joint{s * .12, -.05, 0}
		case MotionAttack:
			strike := ramp(t, .28, .55)
			if i == 1 {
				hand = blend(hand, b.shoulder[i].add(blend(joint{4.5, 9.4, -4.3}, joint{-5, -3.6, 10}, strike)), amount)
			} else {
				hand = blend(hand, b.shoulder[i].add(joint{-2.2, -3.6, 5 - 9.4*strike}), amount)
			}
		case MotionBow:
			draw := ramp(t, .23, .55) * (1 - ramp(t, .58, .70))
			target := joint{-.7, 0, 11.6}
			if i == 1 {
				target = joint{-2.2, .7, 10 - 11*draw}
				pole = joint{1, .3, -1}
			}
			hand = blend(hand, b.shoulder[i].add(target), amount)
		case MotionPull:
			pull := ramp(t, .28, .65)
			hand = blend(hand, b.shoulder[i].add(joint{-s * 1.4, -1.4 - 3.6*pull, 11.6 - 7*pull + s*1.4}), amount)
		case MotionSupine:
			foot = blend(foot, joint{s * 3.0, 2, 18}, amount)
			hand = blend(hand, joint{s * 3.0, 3, 3}, amount)
			pole = joint{0, -.2, -.3}
		}
		// Same shorter reach in every empty-hand pose.
		hand = b.shoulder[i].add(hand.sub(b.shoulder[i]).mul(0.90))
		kneePole := joint{0, .15, 1}
		if gait {
			kneePole = joint{0, .1, 1}
		}
		b.knee[i], b.ankle[i] = bend(b.pelvis[i], foot, kneePole, legLink)
		b.elbow[i], b.fist[i] = bend(b.shoulder[i], hand, pole, armLink)
	}
	return b
}

// Depth contributes to screen height. The camera becomes more overhead as
// the character reclines, keeping both ends inside the same 256x320 canvas.
func (b bodyPose) project(v joint, dir FacingDir) image.Point {
	x, z := v.x, v.z
	if dir == DirRight || dir == DirLeft {
		angle := .06 + .77*b.flat
		x, z = v.z*math.Cos(angle)+v.x*math.Sin(angle), v.x*math.Cos(angle)-v.z*math.Sin(angle)
	} else {
		angle := .55 * b.flat
		x, z = v.x*math.Cos(angle)+v.z*math.Sin(angle), v.z*math.Cos(angle)-v.x*math.Sin(angle)
		if dir == DirUp {
			x, z = -x, -z
		}
	}
	return image.Pt(32+int(math.Round(x)), 75-int(math.Round(v.y*(1-.44*b.flat)+29*b.flat-z*(.25+.62*b.flat))))
}

var edge = rgb(0x000000)
var flesh = colors(0xb45d3a, 0xf19b62, 0xffbe86)
var shorts = colors(0x565260, 0x898996, 0xbabac4)

func (c portrait) tube(a, b image.Point, r int, p palette) {
	c.inked(a, b, r, edge, p)
}

func gaitFrame(p MotionPose) (frame int, run bool) {
	if p.Action != MotionWalk && p.Action != MotionRun {
		return 0, false
	}
	frame = int(math.Floor(math.Mod(float64(p.Phase)/1000, 1)*4)) % 4
	return frame, p.Action == MotionRun
}

// stepNudge moves only the stepping foot. The planted foot stays under the hip.
// Depth is foreshortened, so the short step is drawn in screen space.
func stepNudge(p MotionPose, leg int, side bool) image.Point {
	frame, run := gaitFrame(p)
	which := 0
	if frame == 1 {
		which = -1
	} else if frame == 3 {
		which = 1
	}
	if which == 0 || 2*leg-1 != which {
		return image.Point{}
	}
	forward, along := 1, 2
	if run {
		forward, along = 4, 7
	}
	if side {
		return image.Pt(along, 0)
	}
	if p.Facing == DirUp {
		return image.Pt(0, -forward)
	}
	return image.Pt(0, forward)
}

// kneeNudge bends the passing knee a little without sliding the whole leg.
func kneeNudge(p MotionPose, leg int, side bool) image.Point {
	frame, run := gaitFrame(p)
	s := 2*leg - 1
	which := 0
	if frame == 1 {
		which = -1
	} else if frame == 3 {
		which = 1
	} else if frame == 2 && s == 1 {
		which = 1
	}
	if which == 0 || s != which {
		return image.Point{}
	}
	lift := 1
	if run && frame != 2 {
		lift = 2
	}
	if side {
		along := 1
		if run && frame != 2 {
			along = 3
		}
		return image.Pt(along, -lift)
	}
	if p.Facing == DirUp {
		return image.Pt(0, lift)
	}
	return image.Pt(0, -lift)
}

// armNudge swings the opposite arm forward and the stepping arm back.
// The run swing is larger so the two run frames do not match.
func armNudge(p MotionPose, leg int, side bool) image.Point {
	frame, run := gaitFrame(p)
	if p.Action != MotionWalk && p.Action != MotionRun {
		return image.Point{}
	}
	s := 2*leg - 1
	step := 0
	if frame == 1 {
		step = -1
	} else if frame == 3 {
		step = 1
	}
	swing := 0
	if step != 0 && s == -step {
		swing = 1
	} else if step != 0 && s == step {
		swing = -1
	} else if frame == 2 {
		if s < 0 {
			swing = 1
		} else {
			swing = -1
		}
	}
	if swing == 0 {
		return image.Point{}
	}
	down, out := 2, 1
	if run {
		down, out = 5, 2
	}
	if frame == 2 {
		down, out = 1, 1
		if run {
			down, out = 2, 1
		}
	}
	if side {
		return image.Pt(down*swing, -swing)
	}
	dy := down * swing
	if p.Facing == DirUp {
		dy = -dy
	}
	return image.Pt(out*s*swing, dy)
}

func (c portrait) inked(a, b image.Point, r int, ink shade, p palette) {
	c.line(a.X, a.Y, b.X, b.Y, r, ink)
	if r > 0 {
		c.line(a.X, a.Y, b.X, b.Y, r-1, p[2])
	}
	if r > 1 {
		c.line(a.X, a.Y, b.X, b.Y, r-2, p[3])
	}
}

// taper draws a limb that narrows from r0 at a to r1 at b, with ink on the outside.
func (c portrait) taper(a, b image.Point, r0, r1 int, ink shade, p palette) {
	n := max(1, absPixel(b.X-a.X), absPixel(b.Y-a.Y))
	for i := 0; i <= n; i++ {
		r := r0 + (r1-r0)*i/n
		if r < 0 {
			r = 0
		}
		x := a.X + (b.X-a.X)*i/n
		y := a.Y + (b.Y-a.Y)*i/n
		c.box(x-r, y-r, 2*r+1, 2*r+1, ink)
		if r > 0 {
			c.box(x-r+1, y-r+1, 2*r-1, 2*r-1, p[2])
		}
		if r > 1 {
			c.box(x-r+2, y-r+2, 2*r-3, 2*r-3, p[3])
		}
	}
}

func baseFrame(p MotionPose) *image.NRGBA {
	b := solveBody(p.Action, float64(p.Phase)/1000)
	dir := p.Facing
	side := dir == DirRight || dir == DirLeft
	at := func(v joint) image.Point { return b.project(v, dir) }
	c := portrait{NRGBA: image.NewNRGBA(image.Rect(0, 0, 256, 320)), scale: 4}
	chest := at(b.chest)
	leg := func(i int) {
		a, k, f := at(b.pelvis[i]), at(b.knee[i]), at(b.ankle[i])
		// Depth is drawn at a quarter scale, so a short forward step rounds
		// away. Shift the whole column by one logical pixel (two when running)
		// and keep the knee over the foot.
		k = k.Add(kneeNudge(p, i, side))
		f = f.Add(stepNudge(p, i, side))
		// Thigh narrows from the hip into the shin. The outer pixel is the arm black.
		c.taper(a, k, 2, 2, edge, flesh)
		c.inked(k, f, 2, edge, flesh)
		c.box(k.X, k.Y, 2, 1, flesh[2])
		toe := image.Pt(0, 1)
		if side {
			toe = image.Pt(2, 0)
		}
		c.inked(f, f.Add(toe), 2, edge, flesh)
		c.box(f.X-1, f.Y-1, 3, 2, flesh[3])
	}
	arm := func(i int) {
		a, h := at(b.shoulder[i]), at(b.fist[i])
		h = h.Add(armNudge(p, i, side))
		// One limb. The elbow shade sits on that limb, never as a loose pixel.
		c.tube(a, h, 2, flesh)
		c.box((a.X+h.X)/2, (a.Y+h.Y)/2, 1, 1, rgb(0xd4784c))
		c.box(h.X, h.Y, 2, 2, flesh[2])
	}
	arm(0)
	if dir == DirUp {
		arm(1)
	}
	leg(0)
	leg(1)
	width := 5
	if side {
		width = 4
	}
	waist := at(blend(b.hip, b.chest, .20))
	c.tube(waist, chest, width, flesh)
	c.line(waist.X, waist.Y, chest.X, chest.Y, width-2, flesh[3])
	c.line(chest.X, chest.Y, at(blend(b.chest, b.head, .4)).X, at(blend(b.chest, b.head, .4)).Y, 2, flesh[2])
	// Shorts sit on the hips. The waist above the band stays bare skin, and
	// each thigh leaves through its own leg hole under a shared crotch.
	for i := 0; i < 2; i++ {
		top := blend(b.pelvis[i], b.knee[i], .08)
		bot := blend(b.pelvis[i], b.knee[i], .46)
		a, k := at(top), at(bot)
		nudge := stepNudge(p, i, side)
		k = k.Add(image.Pt(nudge.X/2, nudge.Y/2))
		c.inked(a, k, 2, shorts[1], shorts)
	}
	crotch := blend(b.pelvis[0], b.pelvis[1], .5)
	dip := blend(crotch, blend(b.knee[0], b.knee[1], .5), .28)
	c.inked(at(crotch), at(dip), 2, shorts[1], shorts)
	bandL := at(blend(b.pelvis[0], b.knee[0], .06))
	bandR := at(blend(b.pelvis[1], b.knee[1], .06))
	c.inked(bandL, bandR, 1, shorts[1], shorts)
	if dir == DirDown {
		arm(0)
	}
	if dir != DirUp {
		arm(1)
	}
	drawHead(c.NRGBA, at(b.head).Mul(4), dir, b, p.Rig.Blink)
	dropOrphans(c.NRGBA)
	// One logical pixel of pure black around the whole silhouette, including the head.
	paintOuterBlack(c.NRGBA, 4)
	return c.NRGBA
}

// paintOuterBlack turns the outer ring of the sprite into RGB 0,0,0.
// radius is in proof pixels; 4 is one logical pixel.
func paintOuterBlack(im *image.NRGBA, radius int) {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	stride := im.Stride
	pix := im.Pix
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := y*stride + x*4
			if pix[o+3] == 0 {
				continue
			}
			edgePix := false
		scan:
			for dy := -radius; dy <= radius; dy++ {
				yy := y + dy
				for dx := -radius; dx <= radius; dx++ {
					xx := x + dx
					if xx < 0 || yy < 0 || xx >= w || yy >= h || pix[yy*stride+xx*4+3] == 0 {
						edgePix = true
						break scan
					}
				}
			}
			if edgePix {
				pix[o], pix[o+1], pix[o+2], pix[o+3] = 0, 0, 0, 255
			}
		}
	}
}

// dropOrphans clears skin specks that are not attached to the body.
func dropOrphans(im *image.NRGBA) {
	w, h := im.Rect.Dx(), im.Rect.Dy()
	seen := make([]byte, w*h)
	stack := make([]int, 0, 64)
	cells := make([]int, 0, 64)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			if seen[i] != 0 || im.Pix[y*im.Stride+x*4+3] == 0 {
				continue
			}
			stack = stack[:0]
			cells = cells[:0]
			seen[i] = 1
			stack = append(stack, i)
			for len(stack) > 0 {
				n := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				cells = append(cells, n)
				cx, cy := n%w, n/w
				for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := cx+d[0], cy+d[1]
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					j := ny*w + nx
					if seen[j] != 0 || im.Pix[ny*im.Stride+nx*4+3] == 0 {
						continue
					}
					seen[j] = 1
					stack = append(stack, j)
				}
			}
			if len(cells) > 6 {
				continue
			}
			for _, n := range cells {
				o := (n/w)*im.Stride + (n%w)*4
				im.Pix[o], im.Pix[o+1], im.Pix[o+2], im.Pix[o+3] = 0, 0, 0, 0
			}
		}
	}
}

// Keep the original contour. Use one face atlas for every action; the 5:6
// reduction is constant across directions, including both resting poses.
var heads = sync.OnceValue(func() map[FacingDir]*image.NRGBA {
	out := map[FacingDir]*image.NRGBA{}
	for dir, src := range standing() {
		im := image.NewNRGBA(image.Rect(-56, -50, 56, 50))
		for y := -50; y < 50; y++ {
			for x := -56; x < 56; x++ {
				u, v := 128+x*6/5, 84+y*6/5
				col := src.NRGBAAt(u, v)
				if col.A < 128 {
					continue
				}
				if dir == DirDown && absPixel(x) < 31 && y >= -6 && y < 41 {
					col = rgb(0xffbc83)
				}
				if (dir == DirRight || dir == DirLeft) && x >= 17 && x < 41 && y >= -9 && y < 28 {
					col = rgb(0xffbc83)
				}
				col.A = 255
				im.SetNRGBA(x, y, col)
			}
		}
		out[dir] = im
	}
	return out
})

func drawHead(dst *image.NRGBA, center image.Point, dir FacingDir, b bodyPose, blink bool) {
	angle := 0.
	if dir == DirRight || dir == DirLeft {
		angle = b.tilt * .96
	}
	if b.flat > 0 && (dir == DirUp || dir == DirDown) {
		sign := 1.
		if dir == DirUp {
			sign = -1
		}
		if b.tilt < 0 {
			sign = -sign
		}
		if sign > 0 {
			angle = 2.59 * b.flat
		} else {
			angle = -.55 * b.flat
		}
	}
	if b.flat > .75 && (dir == DirUp || dir == DirDown) {
		if b.tilt > 0 {
			dir = DirUp
		} else {
			dir = DirDown
		}
	}
	sn, cs := math.Sincos(angle)
	face := heads()[dir]
	for j := -64; j <= 64; j++ {
		for i := -64; i <= 64; i++ {
			x, y := int(math.Round(float64(i)*cs+float64(j)*sn)), int(math.Round(float64(j)*cs-float64(i)*sn))
			col := face.NRGBAAt(x, y)
			if col.A == 0 {
				continue
			}
			eye := dir == DirDown && absPixel(absPixel(x)-20) < 5 || (dir == DirLeft || dir == DirRight) && absPixel(x-32) < 5
			if eye && y >= 7 && y < 25 && (!blink || y >= 21) {
				col = edge
			}
			dst.SetNRGBA(center.X+i, center.Y+j, col)
		}
	}
}
