package gfx

import (
	"bytes"
	"image"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

func TestAtelierWardrobeMatrix(t *testing.T) {
	a := loadAtelier()
	if a == nil {
		t.Fatal("missing fitted artwork")
	}
	for body := range builds {
		for _, class := range []string{"knight", "archer", "merchant", "mage", "base"} {
			spec := DefaultClassAvatar(class, "warm", "calm", "", "brown")
			if class == "base" {
				spec = data.AvatarSpec{HairStyle: "bald"}
			}
			spec.BodyType = body
			for _, dir := range []FacingDir{DirRight, DirDown, DirLeft, DirUp} {
				seen := map[string]bool{}
				for phase := 0; phase < 8; phase++ {
					m := NewHumanoidMotion(0)
					m.SetFacing(dir)
					m.State = MotionWalk
					m.MaxTime = 14
					m.Timer = 14 - []int{1, 5, 9, 12}[phase%4]
					m.steps = phase / 4
					k := poseKey(spec, m.Pose(phase))
					im := a.paint(k)
					if im.Rect != image.Rect(0, 0, 128, 160) {
						t.Fatal(im.Rect)
					}
					if im.NRGBAAt(64, 102).A == 0 {
						t.Errorf("missing torso %s %s %v %d", class, body, dir, phase)
					}
					seen[string(im.Pix)] = true
				}
				if len(seen) != 8 {
					t.Errorf("%s/%s/%d only %d distinct poses", body, class, dir, len(seen))
				}
			}
		}
	}
}
func TestAtelierBareBodies(t *testing.T) {
	a := loadAtelier()
	for _, dir := range []FacingDir{DirDown, DirUp, DirRight} {
		seen := map[string]bool{}
		for id := range builds {
			s := data.AvatarSpec{BodyType: id, HairStyle: "bald", Headgear: "none"}
			im := a.paint(poseKey(s, MotionPose{Facing: dir}))
			seen[string(im.Pix[96*im.Stride:])] = true
		}
		if len(seen) != 4 {
			t.Fatalf("body silhouettes collapsed for %v", dir)
		}
	}
}
func TestAtelierEyesAndBeards(t *testing.T) {
	a := loadAtelier()
	for id, b := range builds {
		for _, hat := range []string{"tricorn_hat", "straw_hat", "wizard_hat", "scholar_cap", "ranger_hood"} {
			s := data.AvatarSpec{BodyType: id, Headgear: hat, Beard: "long", Eyewear: "spectacles"}
			k := poseKey(s, MotionPose{Facing: DirDown})
			im := a.paint(k)
			k.blink = true
			blink := a.paint(k)
			if bytes.Equal(im.Pix, blink.Pix) {
				t.Errorf("%s %s cannot blink", id, hat)
			}
			y := (b.neck - 6) * 2 * im.Stride
			if !bytes.Equal(im.Pix[y:], blink.Pix[y:]) {
				t.Fatal("blink replaced beard")
			}
		}
	}
}

func TestDetailedPortrait(t *testing.T) {
	a := loadAtelier()
	for body := range builds {
		for _, dir := range []FacingDir{DirDown, DirRight, DirUp, DirLeft} {
			k := poseKey(data.AvatarSpec{BodyType: body, HairStyle: "bald"}, MotionPose{Facing: dir})
			k.scale = 5
			im := a.paint(k)
			if im.Rect != image.Rect(0, 0, 320, 400) {
				t.Fatal(im.Rect)
			}
			k.blink = true
			if bytes.Equal(im.Pix, a.paint(k).Pix) != (dir == DirUp) {
				t.Fatalf("blink direction %v for %s", dir, body)
			}
			// The enlarged portrait must resolve detail inside the old 5x5 pixel blocks.
			detail := false
			for y := 0; y < 400; y++ {
				for x := 0; x < 320; x++ {
					if im.NRGBAAt(x, y) != im.NRGBAAt(x-x%5, y-y%5) {
						detail = true
					}
				}
			}
			if !detail {
				t.Fatal("portrait is a nearest-neighbor upscale")
			}
		}
	}
}
