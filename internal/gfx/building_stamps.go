package gfx

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"sync"
)

// buildWinTripleRows assembles the 20x16 triple-pane timber window stamp:
// ink edge, oak frame, three 4px glass panes separated by 2px mullions.
func buildWinTripleRows() []string {
	paneA := []string{"bbcd", "bbdc", "bcdb", "cdbb", "abbb"}
	paneB := []string{"abbb", "abbb", "aabb", "aaab", "aaab"}
	mull := []string{"cb", "bb", "bc", "bb", "bc"}
	rows := []string{
		"xxxxxxxxxxxxxxxxxxxx",
		"xccccccccccccccccccx",
	}
	for i := 0; i < 5; i++ {
		rows = append(rows, "xc"+paneA[i]+mull[i]+paneB[i]+mull[i]+paneB[i]+"cx")
	}
	rows = append(rows, "xbccccccccccccccccbx", "xbbbbbbbbbbbbbbbbbbx")
	for i := 0; i < 5; i++ {
		rows = append(rows, "xb"+paneA[i]+mull[i]+paneB[i]+mull[i]+paneB[i]+"bx")
	}
	rows = append(rows, "xccccccccccccccccccx", "xxxxxxxxxxxxxxxxxxxx")
	return rows
}

// A+ hybrid detail-stamp atlas (docs/HOUSE_QUALITY_PLAN.md §4.5, R0/R1).
//
// Stamps are hand-authored ASCII pixel maps in the "tone-index" language:
//   '.'      transparent
//   'x'      warm ink outline
//   '0'-'4'  primary material ramp tone 0..4
//   'a'-'e'  secondary material ramp tone 0..4
//   'A'-'E'  tertiary material ramp tone 0..4
// They are baked into internal/gfx/assets/building_parts/atlas.png as a
// palette-agnostic index atlas (R=materialID+1, G=tone, B=0, A=255) so the
// same committed art recolours cleanly for every city palette.
//
// Rebuild with: go run ./cmd/proofgen -batlas

type stampDef struct {
	Name      string
	Primary   MatID
	Secondary MatID
	Tertiary  MatID
	Lines     []string
}

var stampDefs = []stampDef{
	{
		Name: "win_timber", Primary: MatOak, Secondary: MatGlass, Tertiary: MatBrass,
		Lines: []string{
			"xxxxxxxxxxxxxx",
			"xccccccccccccx",
			"xcbbcdcbabbbbx",
			"xcbbdcbbabbbbx",
			"xbbcdbbcaabbbx",
			"xbcdbbbcaaabbx",
			"xbabbbbcaaabbx",
			"xbccccccccccbx",
			"xbbbbbbbbbbbbx",
			"xbbbcdcbabbbbx",
			"xbbbdccbaabbbx",
			"xbbcdbbcaabbbx",
			"xbcdbbbbaaabbx",
			"xbabbbbbaaabbx",
			"xccccccccccccx",
			"xxxxxxxxxxxxxx",
		},
	},
	{
		Name: "win_arched", Primary: MatOak, Secondary: MatGlass, Tertiary: MatBrass,
		Lines: []string{
			"..xxxxxxxx..",
			".xccccccccx.",
			"xccccccccccx",
			"xcbbcdcbabbx",
			"xcbbdcbbabbx",
			"xbbcdcbaabbx",
			"xbcdbbbaabbx",
			"xbccccccccbx",
			"xbbbbbbbbbbx",
			"xbbbcdcbabbx",
			"xbbbdccbabbx",
			"xbbcdbbcaabx",
			"xbcdbbbbaabx",
			"xbabbbbbaabx",
			"xbccccccccbx",
			"xbbbbbbbbbbx",
			"xcbbbbbbbbcx",
			"xxxxxxxxxxxx",
		},
	},
	{
		Name: "win_triple", Primary: MatOak, Secondary: MatGlass, Tertiary: MatBrass,
		Lines: buildWinTripleRows(),
	},
	{
		Name: "win_gothic", Primary: MatStoneTrim, Secondary: MatGlass, Tertiary: MatIron,
		Lines: []string{
			"....xxxx....",
			"..xxccccxx..",
			".xccccccccx.",
			"xccbaababccx",
			"xccabababccx",
			"xccbabbabccx",
			"xccabbabaccx",
			"xccbababbccx",
			"xccababbaccx",
			"xccccccccccx",
			"xccbaababccx",
			"xccabababccx",
			"xccbabbabccx",
			"xccabbabaccx",
			"xccbababbccx",
			"xccababbaccx",
			"xccccccccccx",
			"xbbbbbbbbbbx",
			"xccccccccccx",
			"xxxxxxxxxxxx",
		},
	},
	{
		Name: "win_lancet", Primary: MatStoneTrim, Secondary: MatGlass, Tertiary: MatIron,
		Lines: []string{
			"..xxxxxx..",
			".xxccccxx.",
			"xccccccccx",
			"xcbaabbacx",
			"xcababbacx",
			"xcbabbabcx",
			"xcabbabacx",
			"xcbababbcx",
			"xcababbacx",
			"xcbabbabcx",
			"xcabbabacx",
			"xcbababbcx",
			"xcababbacx",
			"xcbabbabcx",
			"xcabbabacx",
			"xcbababbcx",
			"xcababbacx",
			"xcbabbabcx",
			"xccccccccx",
			"xbbbbbbbbx",
			"xccccccccx",
			"xbbbbbbbbx",
			"xccccccccx",
			"xxxxxxxxxx",
		},
	},
	{
		Name: "win_attic", Primary: MatOak, Secondary: MatGlass, Tertiary: MatBrass,
		Lines: []string{
			"xxxxxxxx",
			"xccccccx",
			"xcbdcabx",
			"xcdbcabx",
			"xbbcbabx",
			"xbcbcabx",
			"xccccccx",
			"xabbaabx",
			"xccccccx",
			"xxxxxxxx",
		},
	},
	{
		Name: "win_round", Primary: MatStoneTrim, Secondary: MatGlass, Tertiary: MatOak,
		Lines: []string{
			"..xxxxxx..",
			".xccccccx.",
			"xcbaabaacx",
			"xcababbacx",
			"xcbababbcx",
			"xcabbbaacx",
			"xcbababbcx",
			"xcaababacx",
			".xccccccx.",
			"..xxxxxx..",
		},
	},
	{
		Name: "shutter_l", Primary: MatOak, Secondary: MatIron, Tertiary: MatBrass,
		Lines: []string{
			"xxxxx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xxxxx",
		},
	},
	{
		Name: "shutter_r", Primary: MatOak, Secondary: MatIron, Tertiary: MatBrass,
		Lines: []string{
			"xxxxx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xbAbx",
			"xcccx",
			"xxxxx",
		},
	},
	{
		Name: "win_box", Primary: MatOak, Secondary: MatLeaf, Tertiary: MatRose,
		Lines: []string{
			".b.bD.b.b.bD.b.b",
			"bDb.bDb.bDb.bDb.",
			"xccccccccccccccx",
			"xbbbbbbbbbbbbbbx",
			"xxxxxxxxxxxxxxxx",
		},
	},
	{
		Name: "barrel", Primary: MatOak, Secondary: MatIron, Tertiary: MatBrass,
		Lines: []string{
			"..xxxxxx..",
			".xccccccx.",
			"xcdccdcccx",
			"xcaaaaaaax",
			"xbcbbccbbx",
			"xccbccbccx",
			"xbdccbccdx",
			"xcaaaaaaax",
			"xbbccbbccx",
			"xcbcccbccx",
			".xbbbbbbx.",
			"..xxxxxx..",
		},
	},
	{
		Name: "crate", Primary: MatOak, Secondary: MatIron, Tertiary: MatBrass,
		Lines: []string{
			"xxxxxxxxxxxx",
			"xccccccccccx",
			"xcbdddccbccx",
			"xcbdcddcbccx",
			"xcbcddcdbccx",
			"xcbddccdbccx",
			"xccbbbbbbccx",
			"xaabbbbbbaax",
			"xccccccccccx",
			"xxxxxxxxxxxx",
		},
	},
	{
		Name: "planter", Primary: MatOak, Secondary: MatLeaf, Tertiary: MatRose,
		Lines: []string{
			"..bDc.bDc.bD.",
			".cDcaDb.cDba.",
			"xxxxxxxxxxxxx",
			"xcccccccccccx",
			"xbdbbccbdbbcx",
			"xbbbbbbbbbbbx",
			"xbdbbbbbbdbbx",
			"xbbbbbbbbbbbx",
			"xxxxxxxxxxxxx",
		},
	},
	{
		Name: "lantern", Primary: MatIron, Secondary: MatBrass, Tertiary: MatOak,
		Lines: []string{
			".xxx.",
			"xcccx",
			"xdddx",
			"xdedx",
			"xeeex",
			"xdedx",
			"xcccx",
			".xxx.",
			"..x..",
		},
	},
	{
		Name: "firewood", Primary: MatOak, Secondary: MatThatch, Tertiary: MatStoneTrim,
		Lines: []string{
			"..xxxxxxxxxxxx..",
			".xbbbbbbbbbbbbx.",
			"xcbdeedcbdeedcbx",
			"xcbeeedcbeeedcbx",
			"xcbdeedcbdeedcbx",
			"xbbbbbbbbbbbbbbx",
			".xcbdeedcbdeedx.",
			".xbbbbbbbbbbbbx.",
			"..xxxxxxxxxxxx..",
		},
	},
	{
		Name: "ivy", Primary: MatLeaf, Secondary: MatMoss, Tertiary: MatOak,
		Lines: []string{
			"...aba....",
			"..abcba...",
			".abcdcba..",
			"..abcba.a.",
			".abcdcbaba",
			"..abcdcba.",
			"a.abcdcba.",
			"ba.abcba..",
			".a..bcba..",
			"....cba...",
			"...cba.a..",
			"..cba.a...",
			"..ab..a...",
			"...a......",
		},
	},
	{
		Name: "rosebush", Primary: MatLeaf, Secondary: MatMoss, Tertiary: MatRose,
		Lines: []string{
			".....ab....ba.....",
			"...abcba..abcba...",
			"..abcdcbaabcdcba..",
			".abcCcbabcdbcdcba.",
			"abcdcbabCDcbabcdcb",
			"bcdcbabcDEDcbabcdc",
			"cdcbabcdcDcbabcdcD",
			"cdcbabCcbabcdcbCcb",
			".bcdcbabcdcbabcdc.",
			"..abcdcbabcdcbab..",
			"...abcdcbabcdcb...",
			"....abcdcbabcdc...",
			".....bcdcbcdc.....",
			"......aaaaaa......",
		},
	},
	{
		Name: "haybale", Primary: MatThatch, Secondary: MatOak, Tertiary: MatStoneTrim,
		Lines: []string{
			"..xxxxxxxxxx..",
			".xccccccccccx.",
			"xcddccddccddcx",
			"xccccccccccccx",
			"xbdbdbdbdbdbdx",
			"xbbbbbbbbbbbbx",
			"xbdbdbdbdbdbdx",
			"xbbbaaaaaaabbx",
			"..xxxxxxxxxx..",
		},
	},
	{
		Name: "vent", Primary: MatOak, Secondary: MatIron, Tertiary: MatStoneTrim,
		Lines: []string{
			"xxxxxxxx",
			"xccccccx",
			"xaaaaaax",
			"xbbbbbbx",
			"xaaaaaax",
			"xbbbbbbx",
			"xaaaaaax",
			"xccccccx",
			"xxxxxxxx",
		},
	},
	{
		Name: "bell", Primary: MatBrass, Secondary: MatIron, Tertiary: MatStoneTrim,
		Lines: []string{
			"..xxxx..",
			".xccccx.",
			"xcddddcx",
			"xcddddcx",
			"xcddddcx",
			"xcddddcx",
			"xxxxxxxx",
			"..xaax..",
			"...xx...",
		},
	},
	{
		Name: "pot", Primary: MatClay, Secondary: MatLeaf, Tertiary: MatRose,
		Lines: []string{
			"..bDb..",
			".bDcDb.",
			"xdddddx",
			"xcccccx",
			"xbbbbbx",
			".xbbbx.",
			"..xbx..",
			"..xxx..",
		},
	},
	{
		Name: "fence", Primary: MatOak, Secondary: MatIron, Tertiary: MatBrass,
		Lines: []string{
			".xx..xx..xx...",
			".cc..cc..cc...",
			".dd..dd..dd...",
			".cc..cc..cc...",
			"xccccccccccccx",
			"xbbbbbbbbbbbbx",
			".cc..cc..cc...",
			".aa..aa..aa...",
			".cc..cc..cc...",
			".xx..xx..xx...",
		},
	},
	{
		Name: "laundry", Primary: MatOak, Secondary: MatCloth, Tertiary: MatBrass,
		Lines: []string{
			"cccccccccccccccccc",
			"x..aaa..aaaa..aa..",
			"x..aba..abba..ab..",
			"x..aca..bccb..ac..",
			"x..ada..bddb..ad..",
			"x..aca..bddb..ac..",
			"x..aaa..bccb..aa..",
			"x.......aBBa......",
			"........aBBa......",
			"........bbbb......",
		},
	},
	{
		Name: "sack", Primary: MatThatch, Secondary: MatOak, Tertiary: MatBrass,
		Lines: []string{
			"..xxxxxx..",
			".xcccdccx.",
			"xccccccccx",
			"xcdccccdcx",
			"xccccccccx",
			"xcdcccccdx",
			".xccccccx.",
			".xbbbbbbx.",
			"..xbbbbx..",
			"...xxxx...",
		},
	},
	{
		Name: "sign_board", Primary: MatOak, Secondary: MatBrass, Tertiary: MatCloth,
		Lines: []string{
			"xxxxxxxxxxxxxx",
			"xccccccccccccx",
			"xcbcccccccbcbx",
			"xccccDDDDccccx",
			"xcccDccccDcccx",
			"xcccDcBBcDcccx",
			"xcccDcBBcDcccx",
			"xccccDDDDccccx",
			"xcbcccccccbcbx",
			"xccccccccccccx",
			"xxxxxxxxxxxxxx",
		},
	},
	// R2 props: market produce crate, dock fish crate, rope coil and tower
	// brazier beacon.
	{
		Name: "produce", Primary: MatOak, Secondary: MatLeaf, Tertiary: MatRose,
		Lines: []string{
			"xxxxxxxxxxxxxx",
			"xccccccccccccx",
			"xcDbbDbbDbbDcx",
			"xbDbbDbbDbbDbx",
			"xcDbbDbbDbbDcx",
			"xccccccccccccx",
			"xcbcccbcccbccx",
			"xccccccccccccx",
			"xbbccccccccbbx",
			"xaaaaaaaaaaaax",
			"xxxxxxxxxxxxxx",
		},
	},
	{
		Name: "fishcrate", Primary: MatOak, Secondary: MatGlass, Tertiary: MatIron,
		Lines: []string{
			"xxxxxxxxxxxxxx",
			"xccccccccccccx",
			"xcDaaaaDaaaacx",
			"xbDaaaaDaaaabx",
			"xcDaaaaDaaaacx",
			"xccccccccccccx",
			"xcbcccbcccbccx",
			"xccccccccccccx",
			"xbbccccccccbbx",
			"xaaaaaaaaaaaax",
			"xxxxxxxxxxxxxx",
		},
	},
	{
		Name: "rope_coil", Primary: MatThatch, Secondary: MatOak, Tertiary: MatIron,
		Lines: []string{
			"..xxxxxxxxxx..",
			".xccccccccccx.",
			"xccbbbbbbbbccx",
			"xcbbccccccbbcx",
			"xcbccccccccbcx",
			"xcbccccccccbcx",
			"xcbbccccccbbcx",
			"xccbbbbbbbbccx",
			".xccccccccccx.",
			"..xxxxxxxxxx..",
		},
	},
	{
		Name: "brazier", Primary: MatIron, Secondary: MatClay, Tertiary: MatBrass,
		Lines: []string{
			"..............",
			".....D...D....",
			"....DCD.DCD...",
			"...CDDDCDDDC..",
			".xxccccccccxx.",
			".xccbbbbbbccx.",
			"..xccccccccx..",
			"..xcbcbcbccx..",
			"...xccccccx...",
			"....xcxxcx....",
			"...xcx..xcx...",
			"...xx....xx...",
		},
	},
}

// stampGlyphToMatTone maps an ASCII stamp glyph to (material, tone).
func stampGlyphToMatTone(ch byte, d stampDef) (MatID, int, bool) {
	switch {
	case ch == '.':
		return 0, 0, false
	case ch == 'x':
		return MatInk, 0, true
	case ch >= '0' && ch <= '4':
		return d.Primary, int(ch - '0'), true
	case ch >= 'a' && ch <= 'e':
		return d.Secondary, int(ch - 'a'), true
	case ch >= 'A' && ch <= 'E':
		return d.Tertiary, int(ch - 'A'), true
	}
	return 0, 0, false
}

func stampSize(def stampDef) (int, int) {
	w := 0
	if len(def.Lines) > 0 {
		w = len(def.Lines[0])
	}
	return w, len(def.Lines)
}

// stampAtlasLayout calculates the deterministic atlas placement (single row,
// 1px gutter) and validates every stamp rectangle.
func stampAtlasLayout() (w, h int, positions map[string][4]int) {
	positions = make(map[string][4]int, len(stampDefs))
	x := 1
	maxH := 0
	for _, def := range stampDefs {
		sw, sh := stampSize(def)
		for _, ln := range def.Lines {
			if len(ln) != sw {
				panic(fmt.Sprintf("stamp %s: inconsistent line width %d != %d", def.Name, len(ln), sw))
			}
		}
		positions[def.Name] = [4]int{x, 1, sw, sh}
		x += sw + 1
		if sh > maxH {
			maxH = sh
		}
	}
	return x, maxH + 2, positions
}

// buildStampAtlasRGBA bakes the tone-index atlas used at runtime.
func buildStampAtlasRGBA() *image.RGBA {
	aw, ah, pos := stampAtlasLayout()
	img := image.NewRGBA(image.Rect(0, 0, aw, ah))
	for _, def := range stampDefs {
		r := pos[def.Name]
		for y, ln := range def.Lines {
			for x := 0; x < len(ln); x++ {
				m, t, ok := stampGlyphToMatTone(ln[x], def)
				if !ok {
					continue
				}
				img.SetRGBA(r[0]+x, r[1]+y, color.RGBA{uint8(m) + 1, uint8(t), 0, 0xFF})
			}
		}
	}
	return img
}

// RenderBuildingStampAtlasPreview renders a human-readable preview of the
// committed atlas using the Alderbury palette on a dark matte.
func RenderBuildingStampAtlasPreview() *image.RGBA {
	aw, ah, pos := stampAtlasLayout()
	pal := PaletteForCity("alderbury")
	img := image.NewRGBA(image.Rect(0, 0, aw*3, ah*3))
	bg := rgbHex(0x2A2622)
	for y := 0; y < ah*3; y++ {
		for x := 0; x < aw*3; x++ {
			img.SetRGBA(x, y, bg)
		}
	}
	for _, def := range stampDefs {
		r := pos[def.Name]
		for y, ln := range def.Lines {
			for x := 0; x < len(ln); x++ {
				m, t, ok := stampGlyphToMatTone(ln[x], def)
				if !ok {
					continue
				}
				c := pal.Ramps[m][clampTone(t)]
				for sy := 0; sy < 3; sy++ {
					for sx := 0; sx < 3; sx++ {
						px, py := (r[0]+x)*3+sx, (r[1]+y)*3+sy
						if px >= 0 && py >= 0 && px < aw*3 && py < ah*3 {
							img.SetRGBA(px, py, c)
						}
					}
				}
			}
		}
	}
	return img
}

// BuildBuildingStampAtlasPNG encodes the committed atlas PNG bytes.
func BuildBuildingStampAtlasPNG() ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, buildStampAtlasRGBA()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

//go:embed assets/building_parts/atlas.png
var buildingAtlasFS embed.FS

type stampPixels struct {
	w, h int
	mat  []MatID
	tone []uint8
	ok   []bool
}

var (
	stampOnce   sync.Once
	stampLoaded map[string]*stampPixels
)

func loadStampAtlas() map[string]*stampPixels {
	stampOnce.Do(func() {
		stampLoaded = make(map[string]*stampPixels, len(stampDefs))
		raw, err := buildingAtlasFS.ReadFile("assets/building_parts/atlas.png")
		if err != nil {
			panic(fmt.Sprintf("building stamp atlas missing: %v", err))
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			panic(fmt.Sprintf("building stamp atlas decode: %v", err))
		}
		_, _, pos := stampAtlasLayout()
		for _, def := range stampDefs {
			r := pos[def.Name]
			sp := &stampPixels{w: r[2], h: r[3], mat: make([]MatID, r[2]*r[3]), tone: make([]uint8, r[2]*r[3]), ok: make([]bool, r[2]*r[3])}
			for y := 0; y < r[3]; y++ {
				for x := 0; x < r[2]; x++ {
					cr, cg, _, _ := img.At(r[0]+x, r[1]+y).RGBA()
					if cr>>8 == 0 {
						continue
					}
					sp.mat[y*r[2]+x] = MatID((cr >> 8) - 1)
					sp.tone[y*r[2]+x] = uint8(cg >> 8)
					sp.ok[y*r[2]+x] = true
				}
			}
			stampLoaded[def.Name] = sp
		}
	})
	return stampLoaded
}

// stampSizeByName returns the baked stamp dimensions.
func stampSizeByName(name string) (int, int) {
	sp, ok := loadStampAtlas()[name]
	if !ok {
		return 0, 0
	}
	return sp.w, sp.h
}
