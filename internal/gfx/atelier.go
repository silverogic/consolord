package gfx

import (
	"bytes"

	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/silverogic/consolord/internal/data"
)

// Keep rig units independent of raster resolution.
type atelier struct {
	parts map[string]*image.NRGBA
	cache map[lookKey]*ebiten.Image
}
type lookKey struct {
	spec    data.AvatarSpec
	dir     FacingDir
	frame   string
	blink   bool
	offsets [9]image.Point
	angle   int
	scale   int
}

func loadAtelier() *atelier {
	a := &atelier{parts: map[string]*image.NRGBA{}, cache: map[lookKey]*ebiten.Image{}}
	for _, folder := range []string{"atelier", "paperdoll/weapon"} {
		path := "assets/sprites/" + folder
		files, _ := assetsFS.ReadDir(path)
		for _, file := range files {
			raw, err := assetsFS.ReadFile(path + "/" + file.Name())
			if err != nil {
				return nil
			}
			img, _, err := image.Decode(bytes.NewReader(raw))
			if err != nil {
				return nil
			}
			b := img.Bounds()
			d := image.NewNRGBA(b)
			for y := 0; y < b.Dy(); y++ {
				for x := 0; x < b.Dx(); x++ {
					d.Set(x, y, img.At(x, y))
				}
			}
			a.parts[strings.TrimSuffix(file.Name(), ".png")] = d
		}
	}
	for i := 0; i < 16; i++ {
		if a.parts[coat(i)] == nil || a.parts[hat(i)] == nil || a.parts["kit"+strconv.Itoa(i)] == nil {
			return nil
		}
	}
	for i := 0; i < 12; i++ {
		if a.parts["base"+strconv.Itoa(i)] == nil || a.parts["face"+strconv.Itoa(i)] == nil {
			return nil
		}
	}
	for _, id := range []string{"headF", "headB", "headS", "shirtF", "shirtB", "shirtS", "pantsF", "pantsB", "pantsS", "bootF", "bootB", "bootS", "mitt", "elder", "elderCoat", "cane", "visorSide", "visorFront", "visorBack", "silverSide", "silverFront", "silverBack", "plateBoot"} {
		if a.parts[id] == nil {
			return nil
		}
	}
	return a
}
func coat(i int) string { return "coats" + strconv.Itoa(i) }
func hat(i int) string  { return "hats" + strconv.Itoa(i) }
func poseKey(s data.AvatarSpec, p MotionPose) lookKey {
	r := p.Rig
	k := lookKey{spec: s.Appearance(), dir: p.Facing, frame: p.Frame, blink: r.Blink, angle: int(math.Round(r.Weapon.Angle * 100))}
	for i, v := range []PartOffset{r.Head, r.Torso, r.LeftArm, r.RightArm, r.Back, r.Weapon, r.LeftLeg, r.RightLeg, p.FootShift} {
		if i == 8 {
			v.DX /= 2
			v.DY /= 2
		}
		k.offsets[i] = image.Pt(int(math.Round(v.DX)), int(math.Round(v.DY)))
	}
	return k
}
func (a *atelier) compose(s data.AvatarSpec, p MotionPose) *ebiten.Image {
	return a.render(poseKey(s, p))
}
func (a *atelier) render(k lookKey) *ebiten.Image {
	if img := a.cache[k]; img != nil {
		return img
	}
	if len(a.cache) >= 192 {
		clear(a.cache)
	}
	im := ebiten.NewImageFromImage(a.paint(k))
	a.cache[k] = im
	return im
}

type build struct{ neck, shoulders, waist, hand, stance, head int }

var builds = map[string]build{
	"balanced": {43, 33, 63, 57, 6, 30},
	"compact":  {47, 32, 65, 60, 6, 31},
	"broad":    {43, 39, 64, 58, 8, 32},
	"tall":     {40, 30, 61, 55, 5, 29},
}

type portrait struct {
	*image.NRGBA
	art   *atelier
	scale int
}
type shade = color.NRGBA

func rgb(n int) shade { return shade{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255} }

var outline = rgb(0x311f27)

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
func (c portrait) oval(x, y, w, h int, col shade) {
	for j := -h; j <= h; j++ {
		r := int(math.Round(float64(w) * math.Sqrt(1-float64(j*j)/float64(h*h))))
		c.box(x-r, y+j, r*2+1, 1, col)
	}
}
func (c portrait) line(x, y, u, v, r int, col shade) {
	n := max(1, absPixel(u-x), absPixel(v-y))
	for i := 0; i <= n; i++ {
		c.box(x+(u-x)*i/n-r, y+(v-y)*i/n-r, 2*r+1, 2*r+1, col)
	}
}
func absPixel(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type palette [4]shade

func colors(a, b, d int) palette { return palette{outline, rgb(a), rgb(b), rgb(d)} }
func hairTones(n string) palette {
	switch n {
	case "black":
		return colors(0x342938, 0x493940, 0x715860)
	case "silver":
		return colors(0x817987, 0xd1c9c1, 0xfff4df)
	case "blonde":
		return colors(0xa46127, 0xeaa141, 0xffdf80)
	case "auburn":
		return colors(0x70262a, 0xb34728, 0xe98043)
	}
	return colors(0x622e21, 0x9b4f2e, 0xd4854f)
}
func skinTones(n string) palette {
	switch n {
	case "light":
		return colors(0xc47560, 0xffc09b, 0xffdfbd)
	case "tan":
		return colors(0x9b5040, 0xd88858, 0xf8b477)
	case "bronze":
		return colors(0x632f2e, 0x995440, 0xc88053)
	}
	return colors(0xb85b43, 0xec9765, 0xffc495)
}
func (c portrait) stamp(name string, cx, y, w, h int, adjust func(int, int, shade) (int, int, shade)) {
	c.layer(name, cx, y, w, h, false, adjust)
}
func (c portrait) layer(name string, cx, y, w, h int, flip bool, adjust func(int, int, shade) (int, int, shade)) {
	src := c.art.parts[name]
	if src == nil {
		return
	}
	q := c.scale
	for j := 0; j < h*q; j++ {
		for i := 0; i < w*q; i++ {
			sx := i
			if flip {
				sx = w*q - 1 - i
			}
			v := src.NRGBAAt((2*sx+1)*src.Rect.Dx()/(2*w*q), (2*j+1)*src.Rect.Dy()/(2*h*q))
			if v.A < 128 {
				continue
			}
			dx, dy := i/q-w/2, j/q
			if adjust != nil {
				dx, dy, v = adjust(dx, dy, v)
			}
			if v.A != 0 {
				c.NRGBA.SetNRGBA((cx+dx)*q+i%q, (y+dy)*q+j%q, v)
			}
		}
	}
}
func view(k lookKey) string {
	switch k.dir {
	case DirUp:
		return "B"
	case DirDown:
		return "F"
	}
	return "S"
}
func strideNumber(frame string) int {
	if strings.HasPrefix(frame, "stride") {
		v, _ := strconv.Atoi(frame[6:])
		return v & 7
	}
	switch frame {
	case "walk1":
		return 0
	case "walk_mid":
		return 2
	case "walk2":
		return 4
	}
	return -1
}
func (c portrait) legs(k lookKey, b build, side bool) {
	if isSitFrame(k.frame) {
		c.sitLegs(k, b, side)
		return
	}
	phase := strideNumber(k.frame)
	for i := 0; i < 2; i++ {
		sign := 2*i - 1
		hip := 32 + sign*b.stance
		x, y := hip, 73
		if phase >= 0 {
			p := (phase + i*4) % 8
			rise := []int{0, 0, 0, 0, 1, 3, 5, 3}[p]
			reach := []int{9, 5, 0, -5, -9, -6, -2, 5}[p]
			if side {
				hip = 32 + sign*2
				x = 32 + reach
			} else {
				if k.dir == DirUp {
					reach = -reach
				}
				y += reach / 4
			}
			x += k.offsets[8].X
			y += k.offsets[8].Y - rise
		} else if k.frame == "attack" {
			x += sign*4 + k.offsets[6+i].X
		}
		shoe := colors(0x512d29, 0x915339, 0xcd8050)
		if k.spec.Outfit == "knight_plate" {
			shoe = colors(0x3c394e, 0x646783, 0xb9c1d1)
		}
		if side && i == 0 {
			y--
		}
		c.line(hip, b.waist-3, x, y-4, 3, outline)
		c.line(hip, b.waist-3, x, y-4, 2, shoe[1])
		if k.spec.Outfit == "" {
			c.layer("boot"+view(k), x, y-7, 11, 11, !side && i == 0, nil)
			continue
		}
		name := "kit1"
		switch k.spec.Outfit {
		case "knight_plate":
			name = "plateBoot"
		case "mage_robe", "scholar_robe":
			name = "kit3"
		case "archer_tunic":
			name = "kit2"
		}
		c.layer(name, x, y-8, 11, 10, !side && i == 0, func(u, v int, col shade) (int, int, shade) {
			if side && i == 0 {
				col.R = uint8(int(col.R) * 3 / 4)
				col.G = uint8(int(col.G) * 3 / 4)
				col.B = uint8(int(col.B) * 3 / 4)
			}
			return u, v, col
		})
	}
}

var costumeIndex = map[string]int{"knight_plate": 0, "archer_tunic": 1, "merchant_coat": 2, "mage_robe": 3, "miller_tunic": 8, "smith_apron": 9, "captain_coat": 10, "scholar_robe": 11}

func (a *atelier) paint(k lookKey) *image.NRGBA {
	q := max(2, k.scale)
	c := portrait{image.NewNRGBA(image.Rect(0, 0, 64*q, 80*q)), a, q}
	s := k.spec
	b, ok := builds[s.BodyType]
	if !ok {
		b = builds["balanced"]
	}
	side := k.dir == DirRight || k.dir == DirLeft
	rear := k.dir == DirUp
	if side {
		b.shoulders -= 3
	}
	sit := isSitFrame(k.frame)
	if sit {
		b = sitAdjustBuild(b)
	}
	torso := k.offsets[1]
	tx := 32 + torso.X
	w := b.shoulders
	arm := k.offsets[3]
	hand := image.Pt(32+w/2-3, b.hand).Add(arm)
	left := image.Pt(32-w/2+3, b.hand).Add(k.offsets[2])
	if sit {
		lh, rh := sitHandTargets(k, b)
		left = lh.Add(k.offsets[2])
		hand = rh.Add(arm)
	}
	if s.Weapon == "archer_bow" && k.frame == "attack" {
		left = image.Pt(hand.X-10-int(math.Round(float64(k.angle)/5)), hand.Y)
	}
	if s.Weapon == "walking_cane" {
		hand = image.Pt(48, b.hand-4)
		left = image.Pt(26, b.hand)
	}
	back := func() {
		if s.Back == "" {
			return
		}
		off := k.offsets[4]
		x := 32 + off.X
		if strings.Contains(s.Back, "pack") {
			name := "kit8"
			if s.Back == "traveler_pack" {
				name = "kit9"
			}
			if rear {
				c.stamp(name, x, b.neck, 21, 22, nil)
			} else if side {
				c.stamp(name, x-12, b.neck+2, 14, 18, nil)
			}
			return
		}
		name := "kit4"
		if s.Back == "blue_cloak" {
			name = "kit6"
		} else if s.Back == "green_cloak" {
			name = "kit5"
		}
		width := w - 3
		if side {
			x -= 6
		}
		c.stamp(name, x, b.neck-1, width, b.waist-b.neck+3, func(u, v int, col shade) (int, int, shade) {
			if side {
				u -= v / 6
			}
			return u, v, col
		})
	}
	if rear {
		c.weapon(k, hand)
	} else {
		back()
	}
	c.legs(k, b, side)
	skin := skinTones(s.Skin)
	if s.Outfit == "" {
		for _, p := range []image.Point{left, hand} {
			x := tx + (p.X-tx)*3/4
			c.line(x, b.neck+7, p.X, p.Y, 3, outline)
			c.line(x, b.neck+7, p.X, p.Y, 2, skin[2])
		}
		pantsH := 10
		if sit {
			pantsH = 6
		}
		c.stamp("pants"+view(k), 32, b.waist-5, w*2/3, pantsH, nil)
		c.stamp("shirt"+view(k), tx, b.neck-2+torso.Y, w, b.waist-b.neck+1-torso.Y, nil)
	} else {
		for _, p := range []image.Point{left, hand} {
			c.line(tx+(p.X-tx)*2/3, b.neck+6, p.X, p.Y, 2, outline)
			if s.Outfit != "knight_plate" {
				c.line(tx+(p.X-tx)*2/3, b.neck+6, p.X, p.Y, 1, skin[2])
			}
		}
		id, ok := costumeIndex[s.Outfit]
		if !ok {
			id = 8
		}
		if rear {
			id += 4
		}
		h := b.waist - b.neck + 4
		if s.Outfit == "mage_robe" || s.Outfit == "scholar_robe" {
			h += 3
		}
		name := coat(id)
		if s.Outfit == "knight_plate" {
			name = "silverFront"
			if side {
				name = "silverSide"
			} else if rear {
				name = "silverBack"
			}
		}
		if s.Weapon == "walking_cane" {
			name = "elderCoat"
			if side {
				w += 4
			}
		}
		c.stamp(name, tx, b.neck-2+torso.Y, w, h, func(x, y int, v shade) (int, int, shade) {
			if s.Outfit == "knight_plate" && v.R > 75 && int(v.R) > 2*int(v.B) {
				v.A = 0
			}
			if y > h/3 && y < h*4/5 && absPixel(x) > w/3 {
				o := arm
				if x < 0 {
					o = k.offsets[2]
				}
				x += (o.X - torso.X) * (y - h/3) / (h / 2)
				y += (o.Y - torso.Y) * (y - h/3) / (h / 2)
			}
			return x, y, v
		})
	}
	if rear {
		back()
	}
	c.face(k, b)
	glove := skin
	if s.Outfit == "knight_plate" {
		glove = colors(0x414058, 0x858aa3, 0xdae5ed)
	} else if s.Outfit == "archer_tunic" || s.Outfit == "merchant_coat" {
		glove = colors(0x583327, 0x9d5b32, 0xe29950)
	}
	fist := func(p image.Point) {
		if s.Outfit == "" {
			c.layer("mitt", p.X, p.Y-4, 9, 9, p == hand, func(u, v int, col shade) (int, int, shade) {
				return u, v, tintSkin(col, skin)
			})
			return
		}
		if s.Outfit == "knight_plate" {
			c.stamp("kit10", p.X, p.Y-4, 8, 8, nil)
			return
		}
		if s.Outfit == "archer_tunic" || s.Outfit == "merchant_coat" {
			c.stamp("kit11", p.X, p.Y-4, 8, 8, nil)
			return
		}
		c.oval(p.X, p.Y, 3, 3, outline)
		c.oval(p.X, p.Y, 2, 2, glove[1])
		c.box(p.X-2, p.Y-1, 4, 2, glove[2])
		c.box(p.X-1, p.Y-2, 3, 1, glove[3])
		c.box(p.X-1, p.Y+1, 3, 1, glove[2])
	}
	if !rear {
		c.weapon(k, hand)
	}
	fist(left)
	fist(hand)
	return c.NRGBA
}

func (c portrait) weapon(k lookKey, p image.Point) {
	id := k.spec.Weapon
	if id == "walking_cane" {
		c.stamp("cane", p.X-1, p.Y-3, 8, 78-p.Y, nil)
		return
	}
	src := c.art.parts[id]
	if src == nil {
		return
	}
	angle := float64(k.angle) / 100
	if k.frame == "attack" {
		switch id {
		case "mage_staff":
			angle *= .6
		case "merchant_dagger":
			angle *= 1.5
		case "archer_bow":
			angle = 0
		default:
			angle *= 1.45
		}
	}
	if id == "archer_bow" {
		bend := 0
		if k.frame == "attack" {
			bend = int(math.Round(float64(k.angle) / 5))
		}
		x, y := p.X, p.Y
		if k.frame != "attack" {
			for _, sign := range []int{-1, 1} {
				c.line(x, y, x+sign*4, y+sign*9, 1, outline)
				c.line(x+sign*4, y+sign*9, x+sign*5-4, y+sign*16, 1, outline)
				c.line(x, y, x+sign*4, y+sign*9, 0, rgb(0xd29049))
				c.line(x+sign*4, y+sign*9, x+sign*5-4, y+sign*16, 0, rgb(0xd29049))
			}
			c.line(x-9, y-16, x+1, y+16, 0, rgb(0xffdfa4))
			return
		}
		for _, sign := range []int{-1, 1} {
			c.line(x, y, x-3, y+sign*11, 1, outline)
			c.line(x-3, y+sign*11, x-10, y+sign*19, 1, outline)
			c.line(x, y, x-3, y+sign*11, 0, rgb(0xe19648))
			c.line(x-3, y+sign*11, x-10, y+sign*19, 0, rgb(0xe19648))
			c.line(x-10, y+sign*19, x-10-bend, y, 0, rgb(0xffe7b2))
		}
		if bend > 0 {
			c.line(x-10-bend, y, 61, y, 0, rgb(0xdfb467))
			c.box(60, y-1, 2, 3, rgb(0xc8ccd4))
		}
		return
	}
	sn, cs := math.Sincos(angle)
	for y := 0; y < 80; y++ {
		for x := 0; x < 64; x++ {
			u, v := float64(x-p.X)*2, float64(y-p.Y)*2
			sx := CanonicalSockets.HandX + int(math.Round(u*cs+v*sn))
			sy := CanonicalSockets.HandY + int(math.Round(v*cs-u*sn))
			col := src.NRGBAAt(sx, sy)
			if col.A != 0 {
				c.SetNRGBA(x, y, col)
			}
		}
	}
}

// Large UI portraits use native part detail without changing ComposePose dimensions.
func renderDetail(r CharacterRenderer, p MotionPose) *ebiten.Image {
	if d, ok := r.(*PaperDollRenderer); ok && d.Composer != nil && d.Composer.atelier != nil {
		k := poseKey(d.Spec, p)
		k.scale = 5
		return d.Composer.atelier.render(k)
	}
	return r.Render(p)
}
