package gfx

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/silverogic/consolord/internal/ui"
)

type portrait struct {
	*image.NRGBA
	scale int
}

type shade = color.NRGBA

type palette [4]shade

func rgb(n int) shade { return shade{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255} }

var outline = ui.OutlineNRGBA(ui.OutlineCharacter)

func colors(a, b, d int) palette { return palette{outline, rgb(a), rgb(b), rgb(d)} }

func absPixel(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (c portrait) SetNRGBA(x, y int, v shade) {
	for j := 0; j < c.scale; j++ {
		for i := 0; i < c.scale; i++ {
			c.NRGBA.SetNRGBA(x*c.scale+i, y*c.scale+j, v)
		}
	}
}

func (c portrait) box(x, y, w, h int, col shade) {
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			c.SetNRGBA(i, j, col)
		}
	}
}

func (c portrait) line(x, y, u, v, r int, col shade) {
	n := max(1, absPixel(u-x), absPixel(v-y))
	for i := 0; i <= n; i++ {
		c.box(x+(u-x)*i/n-r, y+(v-y)*i/n-r, 2*r+1, 2*r+1, col)
	}
}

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
	// Classic chunky RPG proportions (~2.7 head-heights on 64x80 logical grid -> 128x160 canvas):
	// Head ~36%, Torso ~39%, Legs ~25%.
	armLink = 8.5
	legLink = 7.6
	spine   = 17.5
	headLen = 14.5
)

type bodyPose struct {
	hip, chest, head                           joint
	shoulder, elbow, fist, pelvis, knee, ankle [2]joint
	flat, tilt                                 float64
}

func solveBody(action MotionState, t float64) bodyPose {
	return solveBodyForSpec(action, t, BaseCharacterSpec())
}

// Seated pose tuning adapted from the Sit P0 prototype (sit_p0.go) onto the
// main-line 128x160 skeleton (1 logical unit = 0.9 HD px at target height 72):
//   - seat top plane: chair rows 35..41 of 56 at TargetH 32 = 10.3 HD px
//   - seated hip centre sits ~2 HD px above the seat plane (live ~12.3 HD px)
//   - torso compresses to 82% and leans forward 0.20 rad (hunch)
//   - hips shift 2.6 units back toward the backrest; knees/feet project
//     forward 5.5 units in the side view; feet stay on the standing sole row.
const (
	sitHipY         = 12.6
	sitHipZ         = -2.6
	sitSpineFactor  = 0.82
	sitLean         = 0.20
	sitFootZ        = 5.5
	sitFootSpread   = 4.2
	sitHandDropY    = -12.6 // pre-0.9-scaling shoulder offset
	sitHandForwardZ = 3.4
)

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func sitActionAmount(t float64) float64 {
	// phase 0 -> standing, phase 0.5 -> fully seated, phase 1 -> standing
	if t <= 0.5 {
		return smoothStep(clamp01(t / 0.5))
	}
	return smoothStep(clamp01((1 - t) / 0.5))
}

func solveBodyForSpec(action MotionState, t float64, spec CharacterSpec) bodyPose {
	sit := 0.0
	if action == MotionSit || action == MotionStand {
		sit = sitActionAmount(t)
	}
	return solveBodySeated(action, t, sit, 2.0, spec)
}

// solveBodyForPose resolves the body pose for a full MotionPose, including
// the seated blend (pose.Sit) and seated idle breathing (baked into the
// chest/head/shoulders so base body and gear/hair layers stay in sync).
func solveBodyForPose(pose MotionPose, spec CharacterSpec) bodyPose {
	dir := pose.Facing
	if dir == DirLeft {
		dir = DirRight
	}
	// Compensate the 2.5D projection so seated soles land on the same visual
	// baseline row as the standing pose in every facing direction.
	sitFootY := 2.0
	switch dir {
	case DirDown:
		sitFootY = 2.0 + 0.25*sitFootZ
	case DirUp:
		sitFootY = 2.0 - 0.25*sitFootZ
	case DirRight:
		sitFootY = 2.0 - 0.25*sitFootZ*math.Sin(0.06)
	}
	sit := 0.0
	if pose.Action == MotionSit || pose.Action == MotionStand {
		sit = clamp01(pose.Sit)
	}
	t := float64(pose.Phase) / 1000.0
	b := solveBodySeated(pose.Action, t, sit, sitFootY, spec)
	if sit > 0 && pose.Action == MotionSit {
		breath := math.Sin(2*math.Pi*t) * 0.5 * sit
		b.chest.y += breath
		b.head.y += breath
		for i := 0; i < 2; i++ {
			b.shoulder[i].y += breath
			b.elbow[i].y += breath
			b.fist[i].y += breath
		}
	}
	return b
}

func solveBodySeated(action MotionState, t, sit, sitFootY float64, spec CharacterSpec) bodyPose {
	var b bodyPose
	legScale := spec.LegLengthScale
	if legScale <= 0 {
		legScale = 1.0
	}
	torsoScale := spec.TorsoLengthScale
	if torsoScale <= 0 {
		torsoScale = 1.0
	}
	shoulderScale := spec.ShoulderScale
	if shoulderScale <= 0 {
		shoulderScale = 1.0
	}
	torsoWScale := spec.TorsoWidthScale
	if torsoWScale <= 0 {
		torsoWScale = 1.0
	}

	gait := action == MotionWalk || action == MotionRun
	run := action == MotionRun
	amount := ramp(t, 0, .32) * (1 - ramp(t, .68, 1))
	baseHip := 2.0 + 14.5*legScale
	lean, hipHeight, shift, sway := 0.0, baseHip, 0.0, 0.0
	sit = clamp01(sit)
	spineFactor := 1.0
	switch action {
	case MotionWalk, MotionRun:
		// Smooth continuous 2-step gait cycle (theta = 0 planted, pi/2 left lead, pi passing, 3pi/2 right lead).
		theta := 2 * math.Pi * math.Mod(t, 1)
		strideAmp := math.Abs(math.Sin(theta))
		if run {
			// Moderate athletic forward lean (~12 deg) + smooth vertical bounce
			lean = 0.22 + 0.04*strideAmp
			hipHeight = (baseHip - 0.2) + 1.1*strideAmp
		} else {
			lean = 0.04 * strideAmp
			hipHeight = (baseHip - 0.1) + 0.5*strideAmp
		}
	case MotionAttack:
		// WP-7: single keyframed windup/strike/follow/recover timeline.
		k := attackMotionAt(t)
		lean = k.lean
		shift = k.shift
		hipHeight -= k.dip
	case MotionHurt:
		// Whole-body flinch: spine rocks back, hips retreat and dip.
		recoil := math.Sin(math.Pi * clamp01(t))
		lean = -0.26 * recoil
		shift = -2.4 * recoil
		hipHeight -= 0.7 * recoil
	case MotionTalk:
		// Body stays grounded; the nod is applied to the head below so the
		// skull and every head overlay move together.
		lean = 0
	case MotionBow:
		hipHeight -= 1.5 * amount
		lean = -.1 * amount
	case MotionPull:
		hipHeight -= 2.2 * amount
		lean = .19*amount - .48*math.Pow(math.Sin(math.Pi*t), 4)
		shift = lean * 7
	case MotionSupine:
		b.flat = amount
		lean = -amount * 1.36
		hipHeight -= (baseHip - 7.0) * amount
		shift = -math.Sin(lean) * 4
	}
	if sit > 0 {
		// Seated: hips settle on the chair seat plane, torso hunches and
		// compresses, pelvis shifts slightly back toward the backrest.
		hipHeight = baseHip + (sitHipY-baseHip)*sit
		shift = sitHipZ * sit
		lean = sitLean * sit
		spineFactor = 1 + (sitSpineFactor-1)*sit
	}
	b.tilt = lean
	b.hip = joint{sway, hipHeight, shift}
	axis := joint{0, math.Cos(lean), math.Sin(lean)}
	scaledSpine := spine * torsoScale * spineFactor
	scaledLegLink := legLink * legScale
	scaledArmLink := armLink * (0.5 + 0.5*torsoScale)
	b.chest = b.hip.add(axis.mul(scaledSpine))
	b.head = b.chest.add(joint{0, math.Cos(lean * .85), math.Sin(lean * .85)}.mul(headLen))
	if action == MotionTalk {
		// Small two-beat dialogue nod; translated in joint space and matched
		// by the overlay head offset so face/hair/hat never separate.
		nod := math.Sin(clamp01(t) * math.Pi * 2)
		b.head = b.head.add(joint{0, -1.0 * nod, 0.8 * nod})
	}
	pelvisHalf := 4.2 * (0.45 + 0.55*torsoWScale)
	shoulderHalf := 7.5 * shoulderScale
	for i := 0; i < 2; i++ {
		s := float64(2*i - 1)
		// Sturdy pillar columns with a narrow gap between legs.
		b.pelvis[i] = b.hip.add(joint{s * pelvisHalf, 0, 0})
		b.shoulder[i] = b.chest.add(joint{s * shoulderHalf, -1.0, 0})
		foot := joint{b.pelvis[i].x, 2, 0}
		hand := b.shoulder[i].add(joint{s * 1.2, -14.5 * torsoScale, .3})
		pole := joint{s * .13, 0, -1}
		if gait {
			theta := 2 * math.Pi * math.Mod(t, 1)
			// lead > 0 when this leg is stepping forward (s=-1 leads at theta=pi/2, s=+1 leads at theta=3pi/2)
			lead := -s * math.Sin(theta)
			reach := 0.55
			if run {
				reach = 1.05
			}
			foot = joint{b.pelvis[i].x, 2, b.hip.z + reach*lead}
			if lead > 0 {
				foot.y = 2 + 0.5*lead
				if run {
					foot.y = 2 + 1.2*lead
				}
			} else if run {
				// Subtle trailing heel lift during run recovery
				foot.y = 2 + 0.7*(-lead)
			}
			// Opposite arm cross-swing: armSw > 0 swings forward/up when opposite leg leads
			armSw := -lead
			if run {
				// Athletic bent-elbow runner pump: forward toward chest, back behind hip
				hand = b.shoulder[i].add(joint{
					s * (1.2 + 0.35*math.Abs(armSw)),
					-10.2 + 2.6*armSw,
					1.6 + 4.2*armSw,
				})
				pole = joint{s * 0.16, -0.35, -1}
			} else {
				hand = b.shoulder[i].add(joint{
					s * (1.2 + 0.35*armSw),
					-13.8 + 1.3*armSw,
					0.3 + 2.0*armSw,
				})
				pole = joint{s * 0.12, -0.15, -1}
			}
		}
		switch action {
		case MotionAttack:
			// WP-7 four-key pose targets (windup/strike/follow/recover).
			k := attackMotionAt(t)
			if i == 1 {
				hand = b.shoulder[i].add(joint{k.wx, k.wy * torsoScale, k.wz})
			} else {
				hand = b.shoulder[i].add(joint{k.ox, k.oy * torsoScale, k.oz})
			}
		case MotionHurt:
			recoil := math.Sin(math.Pi * clamp01(t))
			if i == 1 {
				hand = blend(hand, b.shoulder[i].add(joint{3.6, -6.5, -3.5}), recoil)
			} else {
				hand = blend(hand, b.shoulder[i].add(joint{-3.6, -5.5, -2.5}), recoil)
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
			foot = blend(foot, joint{s * 4.2, 2, 16}, amount)
			hand = blend(hand, joint{s * 4.2, 3, 3}, amount)
			pole = joint{0, -.2, -.3}
		}
		if sit > 0 {
			foot = blend(foot, joint{s * sitFootSpread, sitFootY, sitFootZ}, sit)
			hand = blend(hand, b.shoulder[i].add(joint{s * 1.2, sitHandDropY, sitHandForwardZ}), sit)
			pole = joint{s * .12, -.05, 0}
		}
		// Same shorter reach in every empty-hand pose.
		hand = b.shoulder[i].add(hand.sub(b.shoulder[i]).mul(0.90))
		kneePole := joint{0, .15, 1}
		if gait {
			kneePole = joint{0, .1, 1}
		}
		if sit > 0 {
			kneePole = joint{0, .9, .8}
		}
		b.knee[i], b.ankle[i] = bend(b.pelvis[i], foot, kneePole, scaledLegLink)
		b.elbow[i], b.fist[i] = bend(b.shoulder[i], hand, pole, scaledArmLink)
	}
	return b
}

// Depth contributes to screen height. The camera becomes more overhead as
// the character reclines, keeping both ends inside the same 128x160 canvas.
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

func gaitSin(p MotionPose) (sinT float64, active, run bool) {
	if p.Action != MotionWalk && p.Action != MotionRun {
		return 0, false, false
	}
	theta := 2 * math.Pi * math.Mod(float64(p.Phase)/1000.0, 1.0)
	return math.Sin(theta), true, p.Action == MotionRun
}

// stepNudge smoothly shifts the stepping foot in screen space along the continuous gait cycle.
// At phase 0 (planted), both feet stay grounded symmetrically.
func stepNudge(p MotionPose, leg int, side bool) image.Point {
	sinT, active, run := gaitSin(p)
	if !active {
		return image.Point{}
	}
	s := float64(2*leg - 1)
	// lead > 0 when leg is advancing forward (leg 0 at phase=250, leg 1 at phase=750)
	lead := -s * sinT
	forwardMax, alongMax := 1.5, 2.5
	if run {
		forwardMax, alongMax = 3.2, 5.2
	}
	if side {
		along := int(math.Round(alongMax * lead))
		lift := 0
		if run {
			lift = -int(math.Round(1.4 * math.Abs(lead)))
		}
		return image.Pt(along, lift)
	}
	// Front/back view: leading leg steps forward (positive Y in DirDown, negative in DirUp)
	fwd := int(math.Round(forwardMax * max(0, lead)))
	if run && lead < 0 {
		// Subtle trailing foot lift in run
		fwd = -int(math.Round(1.0 * (-lead)))
	}
	if p.Facing == DirUp {
		return image.Pt(0, -fwd)
	}
	return image.Pt(0, fwd)
}

// kneeNudge bends the advancing knee smoothly without sudden frame snapping.
func kneeNudge(p MotionPose, leg int, side bool) image.Point {
	sinT, active, run := gaitSin(p)
	if !active {
		return image.Point{}
	}
	s := float64(2*leg - 1)
	lead := -s * sinT
	if lead <= 0.05 {
		return image.Point{}
	}
	liftMax := 1.0
	alongMax := 1.2
	if run {
		liftMax = 2.0
		alongMax = 2.6
	}
	lift := int(math.Round(liftMax * lead))
	if side {
		return image.Pt(int(math.Round(alongMax*lead)), -lift)
	}
	if p.Facing == DirUp {
		return image.Pt(0, lift)
	}
	return image.Pt(0, -lift)
}

// armNudge adds smooth screen-space counter-swing to the opposite arm during walk and run.
func armNudge(p MotionPose, leg int, side bool) image.Point {
	sinT, active, run := gaitSin(p)
	if !active {
		return image.Point{}
	}
	s := float64(2*leg - 1)
	// swing > 0 when this arm swings forward (opposite of leading leg)
	swing := s * sinT
	if side {
		alongMax := 2.0
		upMax := 0.8
		if run {
			alongMax = 3.2
			upMax = 1.6
		}
		return image.Pt(int(math.Round(alongMax*swing)), -int(math.Round(upMax*max(0, swing))))
	}
	dyMax, outMax := 2.0, 0.8
	if run {
		dyMax, outMax = 3.0, 1.2
	}
	dy := -int(math.Round(dyMax * swing))
	if p.Facing == DirUp {
		dy = -dy
	}
	return image.Pt(int(math.Round(outMax*s*math.Abs(swing))), dy)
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

// smoothStep performs cubic Hermite interpolation between 0 and 1.
func smoothStep(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

// sampleProfile evaluates a piecewise-smooth curve defined by (t, value) knots.
func sampleProfile(t float64, knots [][2]float64) float64 {
	if t <= knots[0][0] {
		return knots[0][1]
	}
	last := len(knots) - 1
	if t >= knots[last][0] {
		return knots[last][1]
	}
	for i := 0; i < last; i++ {
		t0, v0 := knots[i][0], knots[i][1]
		t1, v1 := knots[i+1][0], knots[i+1][1]
		if t >= t0 && t <= t1 {
			u := (t - t0) / max(0.0001, t1-t0)
			return v0 + (v1-v0)*smoothStep(u)
		}
	}
	return knots[last][1]
}

// drawDisc fills a rounded pixel disc of logical radius r (supports fractional r).
func (c portrait) drawDisc(cx, cy int, r float64, col shade) {
	ri := int(math.Ceil(r))
	r2 := (r + 0.25) * (r + 0.25)
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			if float64(dx*dx+dy*dy) <= r2 {
				c.SetNRGBA(cx+dx, cy+dy, col)
			}
		}
	}
}

// drawRoundedLimb draws a smooth, rounded, 3-tone shaded limb from a to b.
func (c portrait) drawRoundedLimb(a, b image.Point, r0, r1 float64, p palette, seam shade) {
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	steps := max(1, int(math.Ceil(math.Hypot(dx, dy)*2)))
	// Pass 1: outer seam/outline envelope
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(math.Round(float64(a.X) + dx*t))
		y := int(math.Round(float64(a.Y) + dy*t))
		r := r0 + (r1-r0)*t
		c.drawDisc(x, y, r, seam)
	}
	// Pass 2: 3-tone directional fill (light from top-left)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx := float64(a.X) + dx*t
		cy := float64(a.Y) + dy*t
		r := max(0.5, (r0+(r1-r0)*t)-0.9)
		ri := int(math.Ceil(r))
		r2 := (r + 0.2) * (r + 0.2)
		for oy := -ri; oy <= ri; oy++ {
			for ox := -ri; ox <= ri; ox++ {
				if float64(ox*ox+oy*oy) > r2 {
					continue
				}
				nx := float64(ox) / max(1.0, r)
				ny := float64(oy) / max(1.0, r)
				lit := -nx*0.65 - ny*0.45 + (0.15 - t*0.20)
				col := p[2]
				if lit > 0.35 {
					col = p[3]
				} else if lit < -0.30 {
					col = p[1]
				}
				c.SetNRGBA(int(math.Round(cx))+ox, int(math.Round(cy))+oy, col)
			}
		}
	}
}

// drawOrganicTorso renders a parametric scanline-tapered torso from neck to hip
// with separate front/back and side anatomical profiles and 3-tone directional lighting.
func (c portrait) drawOrganicTorso(neck, chest, hip image.Point, side bool, dir FacingDir, widthScale float64, p palette) {
	if widthScale <= 0 {
		widthScale = 1.0
	}
	frontKnots := [][2]float64{
		{0.00, 3.2}, // neck base
		{0.14, 6.8}, // trapezius slope
		{0.28, 8.6}, // rounded shoulder/chest fullness
		{0.50, 7.9}, // ribcage taper
		{0.72, 7.0}, // subtle inward waist curve
		{0.90, 7.8}, // pelvis flare
		{1.00, 8.0}, // hip line
	}
	sideFrontKnots := [][2]float64{
		{0.00, 2.8}, // neck front
		{0.16, 4.8}, // collarbone
		{0.34, 6.0}, // chest fullness
		{0.58, 5.1}, // stomach/ribcage
		{0.76, 4.7}, // waist
		{1.00, 5.0}, // front hip
	}
	sideBackKnots := [][2]float64{
		{0.00, 2.8}, // neck back
		{0.18, 5.2}, // upper back curve
		{0.38, 5.6}, // shoulder blade fullness
		{0.62, 4.4}, // lower back inward curve
		{0.82, 4.9}, // hip transition
		{1.00, 5.6}, // glute/pelvis curve
	}

	dx := float64(hip.X - neck.X)
	dy := float64(hip.Y - neck.Y)
	length := max(1.0, math.Hypot(dx, dy))
	// Perpendicular right-hand vector (for upright torso, perp = (1, 0))
	px, py := dy/length, -dx/length
	steps := int(math.Ceil(length * 2.5))

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx := float64(neck.X) + dx*t
		cy := float64(neck.Y) + dy*t

		var leftW, rightW float64
		if side {
			// Facing DirRight/DirLeft: +perp is front (+X), -perp is back (-X)
			leftW = sampleProfile(t, sideBackKnots) * (0.5 + 0.5*widthScale)
			rightW = sampleProfile(t, sideFrontKnots) * (0.5 + 0.5*widthScale)
		} else {
			hw := sampleProfile(t, frontKnots) * widthScale
			leftW, rightW = hw, hw
		}

		// Estimate slope for subtle top-surface highlight on shoulders
		span := max(1.0, leftW+rightW)
		start := -int(math.Ceil(leftW))
		end := int(math.Ceil(rightW))
		for s := start; s <= end; s++ {
			sf := float64(s)
			if sf < -leftW || sf > rightW {
				continue
			}
			x := int(math.Round(cx + px*sf))
			y := int(math.Round(cy + py*sf))

			// Normalized horizontal coordinate u in [-1, 1]
			u := (sf+leftW)/span*2.0 - 1.0
			// 3-tone directional lighting (top-left light source)
			lit := -u*0.70 + (0.30 - t*0.35)
			if dir == DirUp {
				// Back view: slightly softer highlight, gentle shoulder-blade shading
				lit -= 0.10
			}
			col := p[2]
			if t < 0.15 {
				// Subtle chin/neck shadow under the head
				col = p[1]
				if t > 0.08 && u < 0.15 {
					col = p[2]
				}
			} else if lit > 0.32 {
				col = p[3]
			} else if lit < -0.28 || sf > rightW-1.2 || sf < -leftW+0.9 {
				col = p[1]
			}
			c.SetNRGBA(x, y, col)
		}
	}
}

// drawOrganicShorts renders a curved, natural pelvis/shorts silhouette that connects
// smoothly from the tapered waist down into the upper thighs with 3-tone shading.
func (c portrait) drawOrganicShorts(hip, legL, legR image.Point, side bool, widthScale float64, p palette) {
	if widthScale <= 0 {
		widthScale = 1.0
	}
	topY := hip.Y - 2
	botY := hip.Y + 4
	rows := botY - topY
	for y := topY; y <= botY; y++ {
		t := float64(y-topY) / float64(max(1, rows))
		var leftW, rightW float64
		if side {
			// Smooth hip-to-thigh curve in side profile
			leftW = (5.4 + 0.4*math.Sin(t*math.Pi)) * (0.5 + 0.5*widthScale)
			rightW = (5.0 + 0.4*math.Sin(t*math.Pi)) * (0.5 + 0.5*widthScale)
		} else {
			// Waist tapers out gently over hips, curves smoothly toward outer thighs
			hw := (7.6 + 0.8*math.Sin(t*math.Pi*0.75)) * widthScale
			leftW, rightW = hw, hw
		}
		start := -int(math.Ceil(leftW))
		end := int(math.Ceil(rightW))
		span := max(1.0, leftW+rightW)
		for s := start; s <= end; s++ {
			sf := float64(s)
			if sf < -leftW || sf > rightW {
				continue
			}
			// Subtle curved crotch/leg-opening arch on the bottom row (front/back)
			if !side && y == botY && absPixel(s) <= 1 {
				continue
			}
			// Subtle rounded top waistband corners
			if y == topY && (sf < -leftW+1.0 || sf > rightW-1.0) {
				continue
			}
			u := (sf+leftW)/span*2.0 - 1.0
			lit := -u*0.65 + (0.28 - t*0.45)
			col := p[2]
			if y == topY || y == botY || sf < -leftW+1.0 || sf > rightW-1.0 {
				col = p[1]
			} else if lit > 0.25 {
				col = p[3]
			} else if lit < -0.25 {
				col = p[1]
			}
			c.SetNRGBA(hip.X+s, y, col)
		}
	}
	// Ensure clean seam tint where upper thighs emerge in side view
	_ = legL
	_ = legR
}

func baseFrame(p MotionPose) *image.NRGBA {
	return baseFrameForSpec(p, BaseCharacterSpec())
}

func baseFrameForSpec(p MotionPose, spec CharacterSpec) *image.NRGBA {
	b := solveBodyForPose(p, spec)
	dir := p.Facing
	side := dir == DirRight || dir == DirLeft
	at := func(v joint) image.Point { return b.project(v, dir) }
	scale := max(1, spec.CanvasWidth/64)
	c := portrait{NRGBA: image.NewNRGBA(image.Rect(0, 0, spec.CanvasWidth, spec.CanvasHeight)), scale: scale}
	chest := at(b.chest)
	rDelta := spec.LimbRadiusDelta
	leg := func(i int) {
		a, k, f := at(b.pelvis[i]), at(b.knee[i]), at(b.ankle[i])
		k = k.Add(kneeNudge(p, i, side))
		f = f.Add(stepNudge(p, i, side))
		// Short, sturdy pillar legs with smooth 3-tone directional shading and narrow gap.
		legSeam := flesh[1]
		c.drawRoundedLimb(a, k, max(2.2, 3.3+rDelta), max(2.1, 3.1+rDelta), flesh, legSeam)
		c.drawRoundedLimb(k, f, max(2.1, 3.1+rDelta), max(2.0, 3.0+rDelta), flesh, legSeam)
		toe := image.Pt(0, 1)
		if side {
			toe = image.Pt(2, 0)
		}
		c.drawRoundedLimb(f, f.Add(toe), max(2.0, 3.0+rDelta), max(1.9, 2.9+rDelta), flesh, legSeam)
	}
	arm := func(i int) {
		a, e, h := at(b.shoulder[i]), at(b.elbow[i]), at(b.fist[i])
		nudge := armNudge(p, i, side)
		h = h.Add(nudge)
		// Rounded, sturdy arm with articulated elbow bend during run/walk and 3-tone directional shading.
		seam := flesh[1]
		if side && i == 1 {
			seam = rgb(0x7c3e26)
		}
		if p.Action == MotionRun {
			e = e.Add(image.Pt(nudge.X/3, nudge.Y/3))
			c.drawRoundedLimb(a, e, max(2.2, 3.1+rDelta), max(2.1, 2.9+rDelta), flesh, seam)
			c.drawRoundedLimb(e, h, max(2.1, 2.9+rDelta), max(2.0, 2.7+rDelta), flesh, seam)
		} else {
			c.drawRoundedLimb(a, h, max(2.2, 3.1+rDelta), max(2.0, 2.8+rDelta), flesh, seam)
		}
	}
	arm(0)
	if dir == DirUp {
		arm(1)
	}
	leg(0)
	leg(1)
	neckPt := at(blend(b.chest, b.head, .35))
	hipPt := at(b.hip)
	c.drawOrganicTorso(neckPt, chest, hipPt, side, dir, spec.TorsoWidthScale, flesh)
	c.drawOrganicShorts(hipPt, at(b.pelvis[0]), at(b.pelvis[1]), side, spec.TorsoWidthScale, shorts)
	if dir == DirDown {
		arm(0)
	}
	if dir != DirUp {
		arm(1)
	}
	drawHead(c.NRGBA, at(b.head).Mul(c.scale), dir, b, p.Rig.Blink)
	dropOrphans(c.NRGBA)
	// One logical pixel of pure black around the whole silhouette, including the head.
	paintOuterBlack(c.NRGBA, c.scale)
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
	spec := BaseCharacterSpec()
	cx := spec.CanvasWidth / 2
	out := map[FacingDir]*image.NRGBA{}
	for dir, src := range standing() {
		im := image.NewNRGBA(image.Rect(-28, -25, 28, 25))
		for y := -25; y < 25; y++ {
			for x := -28; x < 28; x++ {
				u, v := cx+x*6/5, 42+y*6/5
				col := src.NRGBAAt(u, v)
				if col.A < 128 {
					continue
				}
				if dir == DirDown && absPixel(x) < 16 && y >= -3 && y < 21 {
					col = rgb(0xffbc83)
				}
				if (dir == DirRight || dir == DirLeft) && x >= 8 && x < 21 && y >= -5 && y < 14 {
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

// Eye shape in head-atlas pixels: a 5px-wide, 10px-tall rectangle.
// Each corner is cut by one pixel so the eyes read as softly rounded
// rectangles without changing their size, spacing, or dot-eye style.
// sideEyeCenter shifts the profile eye inward (was 16) so ~5 atlas px
// (~2 display px at 72px sprite height) of skin sits between the eye and
// the front face outline.
const (
	eyeHalfWidth  = 2
	eyeTop        = 3
	eyeBottom     = 12
	eyeBlinkTop   = 10
	sideEyeCenter = 10
)

func eyeOffset(dir FacingDir, x int) (int, bool) {
	switch dir {
	case DirDown:
		h := absPixel(x) - 10
		if absPixel(h) <= eyeHalfWidth {
			return h, true
		}
	case DirLeft, DirRight:
		h := x - sideEyeCenter
		if absPixel(h) <= eyeHalfWidth {
			return h, true
		}
	}
	return 0, false
}

func isEyePixel(dir FacingDir, x, y int, blink bool) bool {
	h, ok := eyeOffset(dir, x)
	if !ok {
		return false
	}
	top := eyeTop
	if blink {
		top = eyeBlinkTop
	}
	if y < top || y > eyeBottom {
		return false
	}
	// Remove one pixel at each of the four corners of the visible eye rect.
	if absPixel(h) == eyeHalfWidth && (y == top || y == eyeBottom) {
		return false
	}
	return true
}

func drawHead(dst *image.NRGBA, center image.Point, dir FacingDir, b bodyPose, blink bool) {
	angle := 0.
	if dir == DirRight || dir == DirLeft {
		angle = b.tilt * .55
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
	for j := -32; j <= 32; j++ {
		for i := -32; i <= 32; i++ {
			x, y := int(math.Round(float64(i)*cs+float64(j)*sn)), int(math.Round(float64(j)*cs-float64(i)*sn))
			col := face.NRGBAAt(x, y)
			if col.A == 0 {
				continue
			}
			if isEyePixel(dir, x, y, blink) {
				col = edge
			}
			dst.SetNRGBA(center.X+i, center.Y+j, col)
		}
	}
}
