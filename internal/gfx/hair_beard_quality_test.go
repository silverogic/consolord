package gfx

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/silverogic/consolord/internal/data"
)

// hairStyleIDs returns the concrete non-bald style IDs (canonical + legacy).
func hairStyleIDs() []string {
	out := make([]string, 0, len(AllHairStyles))
	for _, s := range AllHairStyles {
		if s != "bald" {
			out = append(out, s)
		}
	}
	return out
}

// logicalMask returns the set of logical cells covered by a rendered 128x160 layer,
// relative to the head center (cx, cy) in logical coords.
func logicalMask(im *image.NRGBA, cx, cy int) map[[2]int]bool {
	m := map[[2]int]bool{}
	for ly := 0; ly < 80; ly++ {
		for lx := 0; lx < 64; lx++ {
			if im.NRGBAAt(lx*2, ly*2).A != 0 {
				m[[2]int{lx - cx, ly - cy}] = true
			}
		}
	}
	return m
}

func maskDiffCount(a, b map[[2]int]bool) int {
	n := 0
	for k := range a {
		if !b[k] {
			n++
		}
	}
	for k := range b {
		if !a[k] {
			n++
		}
	}
	return n
}

func maskComponents(m map[[2]int]bool) []int {
	seen := map[[2]int]bool{}
	var sizes []int
	for start := range m {
		if seen[start] {
			continue
		}
		seen[start] = true
		queue := [][2]int{start}
		size := 0
		for len(queue) > 0 {
			cur := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			size++
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				n := [2]int{cur[0] + d[0], cur[1] + d[1]}
				if m[n] && !seen[n] {
					seen[n] = true
					queue = append(queue, n)
				}
			}
		}
		sizes = append(sizes, size)
	}
	return sizes
}

// TestHairScalpCoverageNoHolesAndBounded verifies every hairstyle wraps the
// crown of the 2.7-head skull, stays within sane volume bounds, has no 1-cell
// pinholes, and has a single connected silhouette.
func TestHairScalpCoverageNoHolesAndBounded(t *testing.T) {
	spec := BaseCharacterSpec()
	for _, facing := range []FacingDir{DirDown, DirRight, DirUp} {
		pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: facing}
		hc := headCenterForPose(pose, spec)
		cx, cy := hc.X/2, hc.Y/2
		for _, style := range hairStyleIDs() {
			im := RenderHairLayerCPU(style, "brown", pose, spec, false)
			m := logicalMask(im, cx, cy)
			// Crown core must be fully covered (no bare skull peeking through).
			for oy := -10; oy <= -6; oy++ {
				for ox := -4; ox <= 4; ox++ {
					if !m[[2]int{ox, oy}] {
						t.Errorf("%s/%v missing crown cell (%d,%d)", style, facing, ox, oy)
					}
				}
			}
			// Headroom / hang bounds: hair hugs the scalp (top -18..-13) and never
			// trails below chest height (max +26 logical cells).
			minOY, maxOY := 99, -99
			minOX, maxOX := 99, -99
			for k := range m {
				if k[1] < minOY {
					minOY = k[1]
				}
				if k[1] > maxOY {
					maxOY = k[1]
				}
				if k[0] < minOX {
					minOX = k[0]
				}
				if k[0] > maxOX {
					maxOX = k[0]
				}
			}
			if minOY < -18 || minOY > -13 {
				t.Errorf("%s/%v top extent oy=%d outside [-18,-13]", style, facing, minOY)
			}
			if maxOY < 3 || maxOY > 26 {
				t.Errorf("%s/%v bottom extent oy=%d outside [3,26]", style, facing, maxOY)
			}
			if minOX < -18 || maxOX > 18 {
				t.Errorf("%s/%v width extent x=%d..%d outside [-18,18]", style, facing, minOX, maxOX)
			}
			// No 1-cell pinholes in the upper hair mass.
			for oy := -12; oy <= -3; oy++ {
				for ox := -9; ox <= 9; ox++ {
					if m[[2]int{ox, oy}] {
						continue
					}
					if m[[2]int{ox - 1, oy}] && m[[2]int{ox + 1, oy}] &&
						m[[2]int{ox, oy - 1}] && m[[2]int{ox, oy + 1}] {
						t.Errorf("%s/%v pinhole at (%d,%d)", style, facing, ox, oy)
					}
				}
			}
			// Silhouette must be a single connected mass.
			comps := maskComponents(m)
			if len(comps) != 1 {
				t.Errorf("%s/%v silhouette has %d components (sizes %v), want 1", style, facing, len(comps), comps)
			}
		}
	}
}

// TestHairFourDirectionsDistinctAndLeftMirrorsRight verifies the 4-direction
// hair shapes are distinct (front/side/back pairwise different) while the left
// view mirrors the right view.
func TestHairFourDirectionsDistinctAndLeftMirrorsRight(t *testing.T) {
	spec := BaseCharacterSpec()
	idle := func(d FacingDir) MotionPose {
		return MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: d}
	}
	for _, style := range hairStyleIDs() {
		poseDown := idle(DirDown)
		hc := headCenterForPose(poseDown, spec)
		cx, cy := hc.X/2, hc.Y/2
		mDown := logicalMask(RenderHairLayerCPU(style, "brown", poseDown, spec, false), cx, cy)
		mRight := logicalMask(RenderHairLayerCPU(style, "brown", idle(DirRight), spec, false), cx, cy)
		mUp := logicalMask(RenderHairLayerCPU(style, "brown", idle(DirUp), spec, false), cx, cy)
		mLeft := logicalMask(RenderHairLayerCPU(style, "brown", idle(DirLeft), spec, false), cx, cy)
		if d := maskDiffCount(mDown, mRight); d < 16 {
			t.Errorf("%s front vs right silhouettes too similar (diff=%d cells)", style, d)
		}
		if d := maskDiffCount(mDown, mUp); d < 16 {
			t.Errorf("%s front vs back silhouettes too similar (diff=%d cells)", style, d)
		}
		if d := maskDiffCount(mRight, mUp); d < 16 {
			t.Errorf("%s right vs back silhouettes too similar (diff=%d cells)", style, d)
		}
		if d := maskDiffCount(mRight, mLeft); d != 0 {
			t.Errorf("%s left layer differs from right layer (diff=%d cells)", style, d)
		}
	}

	// Full avatar composite: left is the exact horizontal mirror of right.
	av := data.AvatarSpec{
		BodyType: "balanced", Skin: "warm", HairStyle: "long_wavy", HairColor: "auburn",
		Beard: "full", BeardColor: "auburn", Face: "calm",
	}
	poseR := idle(DirRight)
	poseL := idle(DirLeft)
	imR, err := RenderAvatarCPU(av, poseR, 2)
	if err != nil {
		t.Fatal(err)
	}
	imL, err := RenderAvatarCPU(av, poseL, 2)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 160; y++ {
		for x := 0; x < 128; x++ {
			want := imR.NRGBAAt(127-x, y)
			if got := imL.NRGBAAt(x, y); got != want {
				t.Fatalf("left avatar not mirrored at (%d,%d): got %v want %v", x, y, got, want)
			}
		}
	}
}

// TestHairBeardRampColorsAndMaskIndependence verifies hair/beard layers use only
// the canonical 4-stop palette ramp for every color, and that silhouettes do not
// depend on the chosen color.
func TestHairBeardRampColorsAndMaskIndependence(t *testing.T) {
	spec := BaseCharacterSpec()
	colors := []string{"brown", "black", "blonde", "silver", "auburn"}
	poseDown := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirDown}
	poseRight := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirRight}

	inRamp := func(c color.NRGBA, ramp [4]color.NRGBA) bool {
		for _, r := range ramp {
			if c == r {
				return true
			}
		}
		return false
	}

	for _, pose := range []MotionPose{poseDown, poseRight} {
		for _, style := range hairStyleIDs() {
			var baseMask []byte
			for _, colorName := range colors {
				im := RenderHairLayerCPU(style, colorName, pose, spec, false)
				ramp := hairRampNRGBA(colorName)
				mask := make([]byte, 0, 128*160)
				for i := 0; i < len(im.Pix); i += 4 {
					a := im.Pix[i+3]
					mask = append(mask, a)
					if a == 0 {
						continue
					}
					c := color.NRGBA{im.Pix[i], im.Pix[i+1], im.Pix[i+2], a}
					if !inRamp(c, ramp) {
						t.Fatalf("hair %s/%s color %v not in ramp %v", style, colorName, c, ramp)
					}
				}
				if baseMask == nil {
					baseMask = mask
				} else if !bytes.Equal(baseMask, mask) {
					t.Errorf("hair %s alpha mask changed for color %s", style, colorName)
				}
			}
		}
		for _, beard := range AllBeardStyles {
			var baseMask []byte
			for _, colorName := range colors {
				im := RenderBeardLayerCPU(beard, colorName, pose, spec)
				ramp := hairRampNRGBA(colorName)
				mask := make([]byte, 0, 128*160)
				for i := 0; i < len(im.Pix); i += 4 {
					a := im.Pix[i+3]
					mask = append(mask, a)
					if a == 0 {
						continue
					}
					c := color.NRGBA{im.Pix[i], im.Pix[i+1], im.Pix[i+2], a}
					if !inRamp(c, ramp) {
						t.Fatalf("beard %s/%s color %v not in ramp %v", beard, colorName, c, ramp)
					}
				}
				if baseMask == nil {
					baseMask = mask
				} else if !bytes.Equal(baseMask, mask) {
					t.Errorf("beard %s alpha mask changed for color %s", beard, colorName)
				}
			}
		}
	}

	// Hat-clipped fringe must stay in hair ramp tones (never ink-outlined) too.
	hc := headCenterForPose(poseDown, spec)
	cx, cy := hc.X/2, hc.Y/2
	for _, style := range hairStyleIDs() {
		for _, colorName := range colors {
			ramp := hairRampNRGBA(colorName)
			im := RenderHairLayerCPU(style, colorName, poseDown, spec, true)
			for i := 0; i < len(im.Pix); i += 4 {
				if im.Pix[i+3] == 0 {
					continue
				}
				c := color.NRGBA{im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3]}
				if !inRamp(c, ramp) {
					t.Fatalf("clipped hair %s/%s color %v not in ramp", style, colorName, c)
				}
			}
			// Fringe band directly under the brim (rows oy -1..1, center columns)
			// must be pure hair tones, never ink.
			for oy := -1; oy <= 1; oy++ {
				for ox := -10; ox <= 10; ox++ {
					c := im.NRGBAAt((cx+ox)*2, (cy+oy)*2)
					if c.A != 0 && color.NRGBA(c) == ramp[0] {
						t.Fatalf("clipped hair %s/%s has ink pixel under brim at (%d,%d)", style, colorName, ox, oy)
					}
				}
			}
		}
	}
}

// TestBeardsAttachedConnectedAndLayered verifies beards are coherent solid
// masses attached to the jaw/chin (no floating strips/holes), with layered
// lengths front and in profile.
func TestBeardsAttachedConnectedAndLayered(t *testing.T) {
	spec := BaseCharacterSpec()
	poseDown := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirDown}
	poseRight := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: DirRight}
	hc := headCenterForPose(poseDown, spec)
	cx, cy := hc.X/2, hc.Y/2

	maxOY := func(beard string, pose MotionPose) int {
		m := logicalMask(RenderBeardLayerCPU(beard, "", pose, spec), cx, cy)
		best := -99
		for k := range m {
			if k[1] > best {
				best = k[1]
			}
		}
		return best
	}

	for _, beard := range AllBeardStyles {
		for _, pose := range []MotionPose{poseDown, poseRight} {
			m := logicalMask(RenderBeardLayerCPU(beard, "", pose, spec), cx, cy)
			comps := maskComponents(m)
			wantComps := 1
			if beard == "sideburns" && pose.Facing == DirDown {
				wantComps = 2 // left and right sideburn strips
			}
			if len(comps) != wantComps {
				t.Errorf("beard %s/%v has %d components (sizes %v), want %d", beard, pose.Facing, len(comps), comps, wantComps)
			}
			for k := range m {
				if k[1] < -3 || k[1] > 29 || absInt(k[0]) > 14 {
					t.Errorf("beard %s/%v stray cell at %v", beard, pose.Facing, k)
					break
				}
			}
			// No 1-cell pinholes inside the beard mass.
			for oy := 4; oy <= 24; oy++ {
				for ox := -10; ox <= 10; ox++ {
					if m[[2]int{ox, oy}] {
						continue
					}
					if m[[2]int{ox - 1, oy}] && m[[2]int{ox + 1, oy}] &&
						m[[2]int{ox, oy - 1}] && m[[2]int{ox, oy + 1}] {
						t.Errorf("beard %s/%v pinhole at (%d,%d)", beard, pose.Facing, ox, oy)
					}
				}
			}
		}
		// Attachment: moustache sits on upper lip, sideburns at temples, longer
		// beards cover the chin center.
		mFront := logicalMask(RenderBeardLayerCPU(beard, "", poseDown, spec), cx, cy)
		switch beard {
		case "mustache":
			if !mFront[[2]int{0, 7}] {
				t.Errorf("mustache does not cover upper lip center")
			}
		case "sideburns":
			if !mFront[[2]int{10, 4}] || !mFront[[2]int{-10, 4}] {
				t.Errorf("sideburns missing temple attachment cells")
			}
		default:
			if !mFront[[2]int{0, 10}] {
				t.Errorf("%s beard not attached to chin center", beard)
			}
		}
	}

	shortF, fullF, longF, whiteF := maxOY("short", poseDown), maxOY("full", poseDown), maxOY("long", poseDown), maxOY("white_beard", poseDown)
	if !(whiteF > longF && longF > fullF && fullF > shortF) {
		t.Errorf("front beard lengths not layered: short=%d full=%d long=%d white=%d", shortF, fullF, longF, whiteF)
	}
	shortS, fullS, longS, whiteS := maxOY("short", poseRight), maxOY("full", poseRight), maxOY("long", poseRight), maxOY("white_beard", poseRight)
	if !(whiteS > longS && longS > fullS && fullS > shortS) {
		t.Errorf("side beard lengths not layered: short=%d full=%d long=%d white=%d", shortS, fullS, longS, whiteS)
	}
}

// TestBeardsKeepFaceClearAllBodyTypes verifies eyes, nose, and mouth apertures
// stay clear for every body type and beard style.
func TestBeardsKeepFaceClearAllBodyTypes(t *testing.T) {
	for _, body := range AllBodyTypes {
		spec := GetSpecForBodyType(body)
		for _, facing := range []FacingDir{DirDown, DirRight} {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: facing}
			hc := headCenterForPose(pose, spec)
			cx, cy := hc.X/2, hc.Y/2
			for _, beard := range AllBeardStyles {
				im := RenderBeardLayerCPU(beard, "", pose, spec)
				at := func(ox, oy int) uint8 {
					return im.NRGBAAt((cx+ox)*2, (cy+oy)*2).A
				}
				if facing == DirDown {
					for oy := -2; oy <= 6; oy++ {
						for ox := -7; ox <= 7; ox++ {
							if at(ox, oy) != 0 {
								t.Errorf("%s/%s masks upper face at (%d,%d)", body, beard, ox, oy)
							}
						}
					}
					for oy := 8; oy <= 9; oy++ {
						for ox := -2; ox <= 2; ox++ {
							if at(ox, oy) != 0 {
								t.Errorf("%s/%s masks front mouth at (%d,%d)", body, beard, ox, oy)
							}
						}
					}
				} else {
					for oy := -2; oy <= 6; oy++ {
						for ox := 4; ox <= 10; ox++ {
							if at(ox, oy) != 0 {
								t.Errorf("%s/%s masks side eye/cheek at (%d,%d)", body, beard, ox, oy)
							}
						}
					}
					for ox := 5; ox <= 6; ox++ {
						if at(ox, 9) != 0 {
							t.Errorf("%s/%s masks side mouth at ox=%d", body, beard, ox)
						}
					}
				}
			}
		}
	}
}

// TestHeadgearHairCompatibilityAllBodyTypes verifies all headgear across all
// body types and hair styles: clipped hair never pokes above the brim, cap
// styles still show a hairline fringe, and hoods/helms fully cover hair.
func TestHeadgearHairCompatibilityAllBodyTypes(t *testing.T) {
	caps := []string{"wizard_hat", "straw_hat", "tricorn_hat", "scholar_cap", "bishop_mitre"}
	covered := []string{"ranger_hood", "iron_helm"}
	styles := []string{"short_spiky", "long_wavy", "curly_messy", "slicked_back", "parted", "ponytail", "short"}
	for _, body := range AllBodyTypes {
		spec := GetSpecForBodyType(body)
		for _, dir := range []FacingDir{DirDown, DirRight, DirUp} {
			pose := MotionPose{Action: MotionIdle, Frame: "idle", ScaleY: 1, Facing: dir}
			hc := headCenterForPose(pose, spec)
			cy := hc.Y / 2
			for _, hat := range append(append([]string{}, caps...), covered...) {
				bald := data.AvatarSpec{BodyType: body, Skin: "warm", HairStyle: "bald", Head: hat, Headgear: hat, Face: "calm"}
				imA, err := RenderAvatarCPU(bald, pose, 2)
				if err != nil {
					t.Fatal(err)
				}
				isCap := false
				for _, c := range caps {
					if c == hat {
						isCap = true
					}
				}
				for _, style := range styles {
					haired := data.AvatarSpec{BodyType: body, Skin: "warm", HairStyle: style, Head: hat, Headgear: hat, HairColor: "auburn", Face: "calm"}
					imB, err := RenderAvatarCPU(haired, pose, 2)
					if err != nil {
						t.Fatal(err)
					}
					if !isCap {
						if !bytes.Equal(imA.Pix, imB.Pix) {
							t.Errorf("%s + %s dir %v: covered headgear let hair pixels show through", hat, style, dir)
						}
						continue
					}
					for y := 0; y < (cy-1)*2; y++ {
						for x := 0; x < 128; x++ {
							if imA.NRGBAAt(x, y) != imB.NRGBAAt(x, y) {
								t.Fatalf("%s + %s dir %v: hair poked above brim at (%d,%d)", hat, style, dir, x, y)
							}
						}
					}
					if dir != DirUp {
						diff := 0
						for y := (cy - 1) * 2; y < (cy+6)*2 && y < 160; y++ {
							for x := 0; x < 128; x++ {
								if imA.NRGBAAt(x, y) != imB.NRGBAAt(x, y) {
									diff++
								}
							}
						}
						if diff < 20 {
							t.Errorf("%s + %s dir %v: cap left a bald forehead gap (diff=%d px)", hat, style, dir, diff)
						}
					}
				}
			}
		}
	}
}

// TestBakeAllHairBeardAssetsDeterministic verifies baking is complete and
// reproducible across repeated runs.
func TestBakeAllHairBeardAssetsDeterministic(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()
	nA, err := BakeAllHairBeardAssets(dirA, "balanced")
	if err != nil {
		t.Fatal(err)
	}
	nB, err := BakeAllHairBeardAssets(dirB, "balanced")
	if err != nil {
		t.Fatal(err)
	}
	if nA != nB || nA == 0 {
		t.Fatalf("bake counts differ/invalid: %d vs %d", nA, nB)
	}
	wantFiles := (len(AllHairStyles)-1)*3 + len(AllBeardStyles)*2 + len(AllFaceStyles)*2
	if nA != wantFiles {
		t.Fatalf("baked %d files, want %d", nA, wantFiles)
	}
	err = filepath.Walk(dirA, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dirA, path)
		a, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(filepath.Join(dirB, rel))
		if err != nil {
			return err
		}
		if !bytes.Equal(a, b) {
			t.Errorf("baked asset %s differs between runs", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
