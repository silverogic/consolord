package gfx

import (
	"math"
)

func tintSkin(v shade, p palette) shade {
	if v.R < 95 {
		return v
	}
	t := p[3]
	v.R = uint8(int(v.R) * int(t.R) / 255)
	v.G = uint8(min(255, int(v.G)*int(t.G)/196))
	v.B = uint8(min(255, int(v.B)*int(t.B)/149))
	return v
}
func (c portrait) face(k lookKey, b build) {
	s := k.spec
	rear := k.dir == DirUp
	side := k.dir == DirRight || k.dir == DirLeft
	cx := 32 + k.offsets[0].X
	if side {
		cx += 2
	}
	chin := b.neck + 1 + k.offsets[0].Y
	w := b.head
	if s.FaceShape == "wide" {
		w += 4
	}
	if s.FaceShape == "round" {
		w += 2
	}
	if s.FaceShape == "square" {
		w += 2
	}
	if side {
		w -= 2
	}
	eye := chin - 10
	skin, hair := skinTones(s.Skin), hairTones(s.HairColor)
	gear := s.Headgear
	backIndex := 0
	if rear {
		backIndex = 4
	}
	if gear == "iron_helm" {
		name := "visorFront"
		if side {
			name = "visorSide"
		} else if rear {
			name = "visorBack"
		}
		c.stamp(name, cx-9, chin-40, 48, 41, func(x, y int, v shade) (int, int, shade) {
			if y < 14 && x < 4 {
				y += k.offsets[4].X * (4 - x) / 18
			}
			return x, y, v
		})
		return
	}
	if gear == "ranger_hood" {
		c.stamp(hat(1+backIndex), cx, chin-30, w+8, 36, nil)
		if rear {
			return
		}
		w -= 6
	}
	if s.HairStyle == "ponytail" {
		c.oval(cx-11, chin-10, 6, 12, outline)
		c.oval(cx-11, chin-10, 5, 11, hair[2])
	}
	if s.Weapon == "walking_cane" && side && gear == "none" {
		c.stamp("elder", cx, chin-29, 30, 34, nil)
		if k.blink {
			c.box(cx, chin-15, 4, 2, skin[2])
			c.box(cx+8, chin-15, 3, 2, skin[2])
		}
		return
	}
	h := 29
	if s.FaceShape == "round" {
		h = 28
	}
	c.stamp("head"+view(k), cx, chin-h+1, w+5, h, func(x, y int, v shade) (int, int, shade) {
		if s.FaceShape == "square" && y > 21 && absPixel(x) > 7 {
			y += min(1, y-21)
		}
		return x, y, tintSkin(v, skin)
	})
	eye = chin - 10
	if !rear {
		mid := cx
		gap := 6
		if side {
			mid += 5
			gap = 5
		}
		for _, d := range []int{-1, 1} {
			x := mid + d*gap
			if side && d > 0 && gear == "ranger_hood" {
				x--
			}
			y := eye
			brow := y - 4
			tilt := 0
			if s.Brows == "sharp" || s.Expression == "determined" {
				tilt = -2
			}
			if s.Eyes == "soft" {
				tilt = 1
			}
			c.line(x-2*d, brow, x+2*d, brow+tilt, 0, hair[2])
			if s.Brows == "thick" {
				c.box(x-2, brow-1, 5, 1, hair[1])
			}
			switch {
			case k.blink || s.Expression == "blink":
				c.box(x-2, y+1, 5, 1, outline)
			case s.Expression == "hurt":
				c.line(x+2*d, y-1, x-d, y+1, 0, outline)
				c.line(x-d, y+1, x+2*d, y+2, 0, outline)
			case s.Expression == "cheerful":
				c.box(x-2, y, 5, 1, outline)
				c.box(x-1, y-1, 3, 1, outline)
			default:
				h := 4
				switch s.Eyes {
				case "narrow":
					h = 2
				case "bright":
					h = 5
				case "soft":
					h = 3
					y++
				}
				q := c.scale
				for j := 0; j < h*q; j++ {
					for i := 0; i < 3*q; i++ {
						if (i == 0 || i == 3*q-1) && (j < q/2 || j >= h*q-q/2) {
							continue
						}
						c.NRGBA.SetNRGBA((x-1)*q+i, (y-1)*q+j, rgb(0x432016))
					}
				}
			}

			if s.Eyewear == "spectacles" {
				for i := -4; i <= 4; i++ {
					dy := int(math.Round(math.Sqrt(float64(16 - i*i))))
					for _, sign := range []int{-1, 1} {
						c.SetNRGBA(x+i, eye+1+sign*dy, rgb(0x63392b))
						c.SetNRGBA(x+sign*dy, eye+1+i, rgb(0x63392b))
					}
				}
				c.box(x-2, eye-1, 1, 2, rgb(0xfff4cf))
			}
		}
		if s.Eyewear == "spectacles" {
			c.box(mid-gap+4, eye, 2*gap-7, 1, outline)
		}
		c.box(mid, eye+3, 2, 1, skin[2])
		if s.Beard != "none" {
			p := hair
			if s.BeardColor != "" && s.BeardColor != "match" {
				p = hairTones(s.BeardColor)
			}
			name, height := "kit12", 10
			switch s.Beard {
			case "mustache":
				name = "kit15"
				height = 5
			case "full":
				name = "kit14"
				height = 14
			case "long":
				name = "kit13"
				height = 19
			}
			c.stamp(name, mid, eye+4, w-4, height, func(x, y int, v shade) (int, int, shade) {
				if s.Beard == "sideburns" && absPixel(x) < w/2-6 {
					return x, y, shade{}
				}
				if height > 14 {
					x += k.offsets[4].X * y / height
				}
				return x, y, p[min(3, (int(v.R)+int(v.G))/100)]
			})
		}
		c.box(mid-1, eye+7, 3, 1, outline)
		if s.Expression == "calm" && s.Beard == "none" {
			for _, d := range []int{-2, 2} {
				for j := 0; j < c.scale; j++ {
					for i := 0; i < c.scale; i++ {
						c.NRGBA.SetNRGBA((mid+d)*c.scale+i, (eye+7)*c.scale+j-c.scale/2, outline)
					}
				}
			}
		}
		if s.Expression == "cheerful" {
			c.box(mid-2, eye+6, 1, 1, outline)
			c.box(mid+2, eye+6, 1, 1, outline)
		}
	}
	if gear == "ranger_hood" {
		if s.HairStyle != "bald" {
			c.stamp(hat(10), cx, chin-24, w, 7, nil)
		}
		return
	}
	if s.HairStyle != "bald" {
		id, h := 10, 17
		if s.HairStyle == "long_wave" {
			id = 11
			h = 33
		}
		if rear {
			h = 27
			if id == 11 {
				h = 34
			}
		}
		if s.HairStyle == "curly" {
			for i := -2; i <= 2; i++ {
				c.oval(cx+i*6, eye-11, 5, 6, hair[1])
				c.oval(cx+i*6, eye-12, 4, 5, hair[2])
			}
		}
		c.stamp(hat(id+backIndex), cx, chin-29, w+5, h, func(x, y int, v shade) (int, int, shade) {
			if !rear && y >= 10 && absPixel(x) < w/2-3 {
				return x, y, shade{}
			}
			if !rear && s.HairStyle == "parted" && absPixel(x+3) < max(0, y-6) {
				return x, y, shade{}
			}
			if gear != "none" && y < 7 {
				return x, y, shade{}
			}
			l := (int(v.R)*2 + int(v.G)) / 3
			return x, y, hair[min(3, l/52)]
		})
		if rear && s.HairStyle == "ponytail" {
			c.oval(cx, chin-6, 5, 9, hair[1])
			c.oval(cx, chin-6, 4, 8, hair[2])
			c.box(cx-4, chin-12, 9, 2, rgb(0xa53235))
		}
	}
	id, ok := map[string]int{"tricorn_hat": 2, "wizard_hat": 3, "straw_hat": 8, "scholar_cap": 9}[gear]
	if ok {
		width, height := w+10, 18
		switch gear {
		case "wizard_hat":
			width = w + 16
			height = 21
		case "straw_hat":
			width = w + 15
			height = 16
		case "tricorn_hat":
			width = w + 8
			height = 20
		}
		bottom := eye - 7
		if rear {
			bottom += 3
		}
		c.stamp(hat(id+backIndex), cx, max(0, bottom-height), width, min(height, bottom), nil)
	}
}
