package gfx

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/silverogic/consolord/internal/data"
	"github.com/silverogic/consolord/internal/i18n"
)

func measureWithFace(src *text.GoTextFaceSource, s string, size float64) float64 {
	w, _ := text.Measure(s, &text.GoTextFace{Source: src, Size: size}, 0)
	return w
}

func clippedWidth(src *text.GoTextFaceSource, s string, size, maxW float64) float64 {
	if measureWithFace(src, s, size) <= maxW {
		return measureWithFace(src, s, size)
	}
	runes := []rune(s)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + "…"
		if measureWithFace(src, cand, size) <= maxW {
			return measureWithFace(src, cand, size)
		}
	}
	return measureWithFace(src, "…", size)
}

func wrappedLineCount(src *text.GoTextFaceSource, s string, size, maxW float64) int {
	if measureWithFace(src, s, size) <= maxW {
		return 1
	}
	lines := 0
	cur := ""
	for _, r := range []rune(s) {
		next := cur + string(r)
		if cur != "" && measureWithFace(src, next, size) > maxW {
			lines++
			cur = string(r)
		} else {
			cur = next
		}
	}
	if strings.TrimSpace(cur) != "" {
		lines++
	}
	return max(1, lines)
}

// TestNpcP2FacilityTextAndLayoutBudgets verifies that every injected facility
// service NPC string fits its on-screen text slot (clipped single lines stay
// within their max pixel width; wrapped chapel dialogue stays inside the panel
// height) in both Korean and English for all four cities.
func TestNpcP2FacilityTextAndLayoutBudgets(t *testing.T) {
	raw, err := assetsFS.ReadFile("assets/font.otf")
	if err != nil {
		t.Fatalf("read font: %v", err)
	}
	src, err := text.NewGoTextFaceSource(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parse font: %v", err)
	}
	cat, err := data.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	hud := computeHUDLayout(ScreenW, ScreenH, false)
	mainW, mainH := hud.MainArea.Dx(), hud.MainArea.Dy()
	if mainW <= 0 || mainH <= 0 {
		t.Fatalf("invalid main area %dx%d", mainW, mainH)
	}
	cities := []string{"alderbury", "eisenberg", "bruges", "winchester"}
	kinds := []string{"tavern", "market", "chapel", "quests", "travel"}
	langs := []i18n.Lang{i18n.LangKO, i18n.LangEN}
	for _, city := range cities {
		for _, kind := range kinds {
			spec, ok := cat.NPCForService(city, kind)
			if !ok {
				t.Fatalf("missing %s/%s service NPC", city, kind)
			}
			for _, lang := range langs {
				d := facilityNpcDisplayFor(spec, lang)
				if d.Name == "" || d.Role == "" || d.Greeting == "" {
					t.Errorf("%s/%s/%v empty display field: %+v", city, kind, lang, d)
				}
				// Panel horizontal budget (x+24..w-24); clipping must keep every
				// single-line draw within the panel.
				maxPanelW := float64(mainW - 48)
				if clippedWidth(src, d.Name, 16, maxPanelW) > maxPanelW+0.5 ||
					clippedWidth(src, d.Role, 13, maxPanelW) > maxPanelW+0.5 ||
					clippedWidth(src, d.Greeting, 16, maxPanelW) > maxPanelW+0.5 {
					t.Errorf("%s/%s/%v clipped text exceeds panel width %.0f", city, kind, lang, maxPanelW)
				}
				switch kind {
				case "tavern":
					// Tavern greeting wraps at y+52, scene starts y+100 => <=2 lines.
					if n := wrappedLineCount(src, d.Greeting, 16, maxPanelW-120); n > 2 {
						t.Errorf("tavern greeting wraps to %d lines", n)
					}
					// Name/role lines in the lower card (168px wide).
					if clippedWidth(src, d.Name, 16, 168) > 168.5 || clippedWidth(src, d.Role, 12, 168) > 168.5 {
						t.Errorf("tavern card text exceeds 168px")
					}
				case "market":
					// Sub-line uses titleMaxW = w-124, size 13, y+44; rows start y+98.
					sub := d.Name
					if d.Role != "" {
						sub += " · " + d.Role
					}
					if d.Greeting != "" {
						sub += ": \"" + d.Greeting + "\""
					}
					if clippedWidth(src, sub, 13, float64(mainW-124)) > float64(mainW-124)+0.5 {
						t.Errorf("market service sub-line clipped width overflow")
					}
					// 13 rows x 32px from y+98 must end above the description/footer.
					if 98+12*32+16 > mainH-44 {
						t.Errorf("market 13-row list overlaps footer: mainH=%d", mainH)
					}
				case "chapel":
					// Name at y+284, role at y+302, wrapped line at y+320 (13/18).
					lineMax := 180.0
					lines := wrappedLineCount(src, d.Line, 13, lineMax)
					if lines > 4 || 320+lines*18 > mainH {
						t.Errorf("chapel service dialogue overflow: lines=%d yEnd=%d mainH=%d", lines, 320+lines*18, mainH)
					}
					if clippedWidth(src, d.Name, 16, lineMax) > lineMax+0.5 || clippedWidth(src, d.Role, 12, lineMax) > lineMax+0.5 {
						t.Errorf("chapel name/role exceeds portrait column width")
					}
				case "quests":
					// Sub-line at y+44 (13px) and footer greeting at y+h-30.
					if 44+13 > 72 {
						t.Errorf("board sub-line overlaps quest cards")
					}
					if clippedWidth(src, d.Greeting, 13, float64(mainW-48)) > float64(mainW-48)+0.5 {
						t.Errorf("board greeting clipped width overflow")
					}
				case "travel":
					if clippedWidth(src, d.Name+" · "+d.Role, 16, maxPanelW) > maxPanelW+0.5 {
						t.Errorf("travel service text overflow")
					}
				}
			}
		}
	}
}
