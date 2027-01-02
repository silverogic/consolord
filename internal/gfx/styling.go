package gfx

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/silverogic/consolord/internal/data"
)

type choice struct {
	ko, en          string
	options, labels []string
}

var appearanceChoices = []choice{
	{"체형", "Build", []string{"balanced", "compact", "broad", "tall"}, []string{"균형형", "아담형", "건장형", "장신형"}},
	{"얼굴형", "Face", []string{"oval", "round", "square", "wide"}, []string{"타원형", "둥근형", "각진 턱", "넓은 볼"}},
	{"눈", "Eyes", []string{"normal", "bright", "soft", "narrow"}, []string{"기본", "또렷한 눈", "처진 눈", "가는 눈"}},
	{"눈썹", "Brows", []string{"normal", "thick", "sharp"}, []string{"기본", "굵은 눈썹", "각진 눈썹"}},
	{"수염", "Beard", []string{"none", "mustache", "short", "sideburns", "full", "long"}, []string{"없음", "콧수염", "짧은 턱수염", "구레나룻", "풍성한 수염", "긴 수염"}},
	{"수염색", "Beard tint", []string{"match", "silver", "black", "brown", "blonde", "auburn"}, []string{"머리색과 동일", "은색", "검정", "갈색", "금색", "적갈색"}},
	{"안경", "Eyewear", []string{"none", "spectacles"}, []string{"없음", "둥근 안경"}},
	{"머리", "Hair", []string{"short_spiky", "long_wavy", "curly_messy", "slicked_back", "bald"}, []string{"뾰족한 짧은 머리", "긴 웨이브", "곱슬머리", "올백", "삭발"}},
	{"머리색", "Hair tint", customHairCols, []string{"갈색", "검정", "금색", "은색", "적갈색"}},
	{"피부", "Skin", customSkins, []string{"기본", "밝은 피부", "구릿빛", "짙은 피부"}},
	{"표정", "Expression", customFaces, []string{"평온", "결의", "미소"}},
	{"머리 장비", "Headgear", customHeads, []string{"직업 기본", "없음", "밀짚모자", "기사 투구", "숲 후드", "깃털 베레모", "마법사 모자", "학사모"}},
}

type styling struct {
	open, hide, base bool
	row, dir, action int
	values           [12]int
}

func (a *App) createdAvatar(id string) data.AvatarSpec {
	v := func(i int) string { return appearanceChoices[i].options[a.stylist.values[i]] }
	s := DefaultClassAvatar(id, v(9), v(10), v(11), v(8))
	s.BodyType = v(0)
	s.FaceShape = v(1)
	s.Eyes = v(2)
	s.Brows = v(3)
	s.Beard = v(4)
	s.BeardColor = v(5)
	s.Eyewear = v(6)
	s.HairStyle = v(7)
	s.Expression = v(10)
	if s.Head == "none" {
		s.Head = s.HairStyle
		s.Headgear = "none"
	}
	return s.Appearance()
}
// creationCardSpec returns the AvatarSpec drawn on a character-select class
// card: the created avatar through the same undress path as the live preview,
// so each card keeps its class headgear/hair instead of the bald base body.
func (a *App) creationCardSpec(classID string) data.AvatarSpec {
	return a.stylist.undress(a.createdAvatar(classID))
}
func (s styling) undress(v data.AvatarSpec) data.AvatarSpec {
	v = withoutHat(v)
	if s.hide {
		// Hide mode must drop the modern Headgear slot too, otherwise the renderer
		// falls back to Headgear and keeps the helmet/hat visible.
		v.Headgear = "none"
	}
	if s.base {
		v.Weapon = ""
		v.Back = ""
		v.Outfit = ""
	}
	return v
}
func withoutHat(s data.AvatarSpec) data.AvatarSpec {
	s.Head = ""
	return s
}
func (a *App) editAppearance() bool {
	s := &a.stylist
	key := inpututil.IsKeyJustPressed
	if key(ebiten.KeyTab) || s.open && (key(ebiten.KeyEscape) || key(ebiten.KeyEnter) || key(ebiten.KeyKPEnter)) {
		s.open = !s.open
		s.dir = 0
		s.action = 0
		s.hide = s.open
		s.base = s.open
		return true
	}
	if !s.open {
		return false
	}
	n := len(appearanceChoices)
	switch {
	case key(ebiten.KeyArrowUp):
		s.row = (s.row + n - 1) % n
	case key(ebiten.KeyArrowDown):
		s.row = (s.row + 1) % n
	case key(ebiten.KeyArrowLeft) || key(ebiten.KeyArrowRight):
		delta := 1
		if key(ebiten.KeyArrowLeft) {
			delta = -1
		}
		size := len(appearanceChoices[s.row].options)
		s.values[s.row] = (s.values[s.row] + delta + size) % size
		s.hide = s.row != 11
		if !s.hide {
			s.base = false
		}
	case key(ebiten.KeyQ):
		s.dir = (s.dir + 3) % 4
	case key(ebiten.KeyE):
		s.dir = (s.dir + 1) % 4
	case key(ebiten.KeySpace):
		s.action = (s.action + 1) % 3
	case key(ebiten.KeyB):
		s.base = !s.base
		s.hide = s.base
	case key(ebiten.KeyH):
		s.base = false
		s.hide = !s.hide
	}
	return true
}
func creationRunPose(tick int) MotionPose {
	m := NewHumanoidMotion(0)
	m.SetFacing(DirDown)
	m.State = MotionRun
	m.Run = true
	m.MaxTime = 9
	m.Timer = 9 - tick%9
	m.steps = tick / 9
	return m.Pose(tick)
}

func (s styling) preview(tick int) MotionPose {
	if !s.open {
		return creationRunPose(tick)
	}
	m := NewHumanoidMotion(0)
	m.SetFacing([]FacingDir{DirDown, DirRight, DirUp, DirLeft}[s.dir])

	if s.action == 1 {
		m.State = MotionWalk
		m.MaxTime = walkDuration
		m.Timer = walkDuration - tick%walkDuration
		m.steps = tick / walkDuration
	}
	if s.action == 2 && tick%48 < AttackDurationTicks {
		m.State = MotionAttack
		m.MaxTime = AttackDurationTicks
		m.Timer = AttackDurationTicks - tick%48
	}
	return m.Pose(tick)
}
func (a *App) drawStylist(screen *ebiten.Image, rightX, rightW int) {
	s := a.stylist
	pick := a.i18n.Pick
	drawMedievalPanel(screen, 28, 24, rightX-46, ScreenH-48, colPanelBg, true)
	a.drawText(screen, pick("캐릭터 외형", "Character appearance"), 67, 58, 31, colGold)
	a.drawText(screen, pick("↑ ↓ 항목 이동     ← → 변경     Tab / Enter 적용 후 돌아가기", "Up / Down select     Left / Right change     Tab / Enter return"), 67, 119, 17, colMuted)
	for i, c := range appearanceChoices {
		x, y := 65+i/6*460, 180+i%6*77
		bg, edge := colPromptBg, colBorder
		if s.row == i {
			bg = colSelectBg
			edge = colGold
		}
		drawBox(screen, x, y, 436, 62, bg, edge)
		a.drawText(screen, pick(c.ko, c.en), x+14, y+20, 17, colGold)
		value := c.options[s.values[i]]
		if value == "" {
			value = "default"
		}
		a.drawText(screen, "<  "+pick(c.labels[s.values[i]], value)+"  >", x+172, y+20, 17, colCream)
	}
	a.drawText(screen, pick("체형 비교", "Compare builds"), 68, 668, 17, colGold)
	for i, t := range appearanceChoices[0].options {
		spec := a.createdAvatar(a.cat.Classes[a.classCursor].ID)
		spec.BodyType = t
		if s.hide {
			spec = s.undress(spec)
		}
		sp := a.paperdoll.ComposePose(spec, creationPose(), a.cat.Classes[a.classCursor].ID)
		op := newPixelDrawOptions()
		sc := 0.75 // exact 3:4 pixel ratio (128x160 -> 96x120)
		op.GeoM.Scale(sc, sc)
		op.GeoM.Translate(float64(202+i*206), 674)
		snapGeoMTranslation(&op.GeoM)
		screen.DrawImage(sp, op)
		a.drawText(screen, pick(appearanceChoices[0].labels[i], t), 217+i*206, 808, 16, colCream)
	}
	action := []string{pick("대기", "Idle"), pick("걷기", "Walk"), pick("공격", "Attack")}[s.action]
	hat := pick("착용", "Shown")
	if s.hide {
		hat = pick("숨김", "Hidden")
	}
	for i, line := range []string{pick("[Q / E]  미리보기 회전", "[Q / E]  Rotate"), fmt.Sprintf("[Space]  %s   ·   %s", pick("동작", "Motion"), action), fmt.Sprintf("[H]  %s   ·   %s", pick("머리 장비", "Headgear"), hat), pick("[B]  기본 몸체 / 장비 전환", "[B]  Base body / Equipment"), pick("숨김은 미리보기에만 적용됩니다.", "Hiding gear affects the preview only.")} {
		a.drawTextClipped(screen, line, rightX+44, 536+i*53, rightW-80, 17, colCream)
	}
}
