package gfx

import (
	"image"
	"math"
	"testing"

	"github.com/silverogic/consolord/internal/game"
)

type namedRect struct {
	name string
	rect image.Rectangle
}

func assertRectsNoOverlap(t *testing.T, rects []namedRect) {
	t.Helper()
	for i := 0; i < len(rects); i++ {
		if rects[i].rect.Empty() {
			t.Errorf("%s is empty: %v", rects[i].name, rects[i].rect)
		}
		for j := i + 1; j < len(rects); j++ {
			if rects[i].rect.Overlaps(rects[j].rect) {
				t.Errorf("overlap between %s %v and %s %v",
					rects[i].name, rects[i].rect, rects[j].name, rects[j].rect)
			}
		}
	}
}

func assertRectInside(t *testing.T, name string, child, parent image.Rectangle) {
	t.Helper()
	if !child.In(parent) {
		t.Errorf("%s %v escapes parent %v", name, child, parent)
	}
}

func TestCreationLayout400pxViewportAndNoOverlap(t *testing.T) {
	screen := image.Rect(0, 0, ScreenW, ScreenH)
	lay := computeCreationLayout(ScreenW, ScreenH)

	assertRectInside(t, "LeftPanel", lay.LeftPanel, screen)
	assertRectInside(t, "RightPanel", lay.RightPanel, screen)
	assertRectsNoOverlap(t, []namedRect{
		{"LeftPanel", lay.LeftPanel},
		{"RightPanel", lay.RightPanel},
	})

	if lay.PreviewViewport.Dy() != 400 {
		t.Fatalf("PreviewViewport height = %d, want 400", lay.PreviewViewport.Dy())
	}
	assertRectInside(t, "PreviewViewport", lay.PreviewViewport, lay.PreviewFrame)

	rightItems := []namedRect{
		{"ClassTitle", lay.ClassTitle},
		{"PreviewFrame", lay.PreviewFrame},
		{"TabPrompt", lay.TabPrompt},
		{"CustomRow1", lay.CustomRow1},
		{"CustomRow2", lay.CustomRow2},
		{"StatsRow1", lay.StatsRow1},
		{"StatsRow2", lay.StatsRow2},
		{"SkillTitle", lay.SkillTitle},
		{"SkillDesc", lay.SkillDesc},
	}
	for _, it := range rightItems {
		assertRectInside(t, it.name, it.rect, lay.RightPanel)
	}
	assertRectsNoOverlap(t, rightItems)

	// Verify canonical 128x160 and high-res 320x400 detail sprites scale cleanly and center inside 400px viewport.
	cases := []struct {
		name      string
		spW, spH  int
		wantScale float64
		wantW     int
		wantH     int
	}{
		{"canonical_128x160", PaperDollW, PaperDollH, 2.5, 320, 400},
		{"detail_320x400", 320, 400, 1.0, 320, 400},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc, _, _, dst := creationPreviewRect(tc.spW, tc.spH, lay.PreviewViewport, creationPose())
			if math.Abs(sc-tc.wantScale) > 1e-6 {
				t.Fatalf("scale = %v, want %v", sc, tc.wantScale)
			}
			if dst.Dx() != tc.wantW || dst.Dy() != tc.wantH {
				t.Fatalf("dst size = %dx%d, want %dx%d", dst.Dx(), dst.Dy(), tc.wantW, tc.wantH)
			}
			assertRectInside(t, "creationPreview", dst, lay.PreviewViewport)
			leftMargin := dst.Min.X - lay.PreviewViewport.Min.X
			rightMargin := lay.PreviewViewport.Max.X - dst.Max.X
			if absInt(leftMargin-rightMargin) > 1 {
				t.Errorf("preview not horizontally centered: left=%d right=%d", leftMargin, rightMargin)
			}
		})
	}
}

func TestMedallionCropCoversHeadAndShouldersForAllBuilds(t *testing.T) {
	// Test both 128x160 canonical Paper-Doll and 320x400 detail sprites.
	for _, dim := range [][2]int{{PaperDollW, PaperDollH}, {320, 400}} {
		bounds := image.Rect(0, 0, dim[0], dim[1])
		crop := medallionCropRect(bounds)
		assertRectInside(t, "medallionCrop", crop, bounds)
		if crop.Dx() != crop.Dy() {
			t.Errorf("medallion crop %v for %dx%d is not square", crop, dim[0], dim[1])
		}
		// Horizontally centered around sprite midline
		leftGap := crop.Min.X - bounds.Min.X
		rightGap := bounds.Max.X - crop.Max.X
		if absInt(leftGap-rightGap) > 1 {
			t.Errorf("medallion crop not horizontally centered for %dx%d: left=%d right=%d", dim[0], dim[1], leftGap, rightGap)
		}
	}

	// Verify 128x160 crop covers head top, chin, and shoulders for all 4 canonical body builds.
	crop := medallionCropRect(image.Rect(0, 0, PaperDollW, PaperDollH))
	for _, body := range AllBodyTypes {
		spec := GetSpecForBodyType(body)
		headTopY := spec.Sockets.TopY
		chinY := spec.Sockets.NeckY
		shoulderHalf := 7.5 * spec.ShoulderScale * 2
		shoulderLeftX := int(float64(PaperDollW)/2 - shoulderHalf)
		shoulderRightX := int(float64(PaperDollW)/2 + shoulderHalf)
		if crop.Min.Y > headTopY {
			t.Errorf("build %s head top y=%d clipped by crop.Min.Y=%d", body, headTopY, crop.Min.Y)
		}
		if crop.Max.Y < chinY+12 {
			t.Errorf("build %s chin/shoulders (chin=%d) clipped by crop.Max.Y=%d", body, chinY, crop.Max.Y)
		}
		if crop.Min.X > shoulderLeftX || crop.Max.X < shoulderRightX {
			t.Errorf("build %s shoulders [%d..%d] clipped by crop X [%d..%d]",
				body, shoulderLeftX, shoulderRightX, crop.Min.X, crop.Max.X)
		}
	}

	// Verify medallion inner rect sits strictly inside 56x56 frame.
	hud := computeHUDLayout(ScreenW, ScreenH, false)
	inner := medallionInnerRect(hud.Medallion.Min.X, hud.Medallion.Min.Y, hud.Medallion.Dx())
	assertRectInside(t, "medallionInner", inner, hud.Medallion)
	if inner.Dx() != 48 || inner.Dy() != 48 {
		t.Errorf("medallion inner = %dx%d, want 48x48", inner.Dx(), inner.Dy())
	}
}

func TestInventoryLayoutNoOverlapAndPreviewScale(t *testing.T) {
	hud := computeHUDLayout(ScreenW, ScreenH, false)
	main := hud.MainArea
	lay := computeInventoryLayout(main.Min.X, main.Min.Y, main.Dx(), main.Dy())

	// Top-level panes
	for _, it := range []namedRect{
		{"Header", lay.Header},
		{"LeftPane", lay.LeftPane},
		{"RightPane", lay.RightPane},
	} {
		assertRectInside(t, it.name, it.rect, main)
	}
	assertRectsNoOverlap(t, []namedRect{
		{"Header", lay.Header},
		{"LeftPane", lay.LeftPane},
		{"RightPane", lay.RightPane},
	})

	// Left pane contents: preview box, stats bar, and all 6 equipment slots
	if len(lay.EquipSlots) != len(game.AllEquipSlots) {
		t.Fatalf("EquipSlots count = %d, want %d", len(lay.EquipSlots), len(game.AllEquipSlots))
	}
	leftItems := []namedRect{
		{"PreviewBox", lay.PreviewBox},
		{"StatsBar", lay.StatsBar},
	}
	for i, sr := range lay.EquipSlots {
		leftItems = append(leftItems, namedRect{name: string(game.AllEquipSlots[i]), rect: sr})
	}
	for _, it := range leftItems {
		assertRectInside(t, it.name, it.rect, lay.LeftPane)
	}
	assertRectsNoOverlap(t, leftItems)

	// Fitting room direction label and character preview safe area
	assertRectInside(t, "PreviewDirLabel", lay.PreviewDirLabel, lay.PreviewBox)
	assertRectInside(t, "PreviewSafeArea", lay.PreviewSafeArea, lay.PreviewBox)
	assertRectsNoOverlap(t, []namedRect{
		{"PreviewDirLabel", lay.PreviewDirLabel},
		{"PreviewSafeArea", lay.PreviewSafeArea},
	})

	// Verify 128x160 and 320x400 character previews fit cleanly inside PreviewSafeArea at 192x240.
	for _, tc := range []struct {
		name      string
		spW, spH  int
		wantScale float64
	}{
		{"canonical_128x160", PaperDollW, PaperDollH, 1.5},
		{"detail_320x400", 320, 400, 0.6},
	} {
		sc, dst := inventoryPreviewRect(tc.spW, tc.spH, lay.PreviewSafeArea)
		if math.Abs(sc-tc.wantScale) > 1e-6 {
			t.Errorf("%s inventory preview scale = %v, want %v", tc.name, sc, tc.wantScale)
		}
		if dst.Dx() != 192 || dst.Dy() != 240 {
			t.Errorf("%s inventory preview dst = %dx%d, want 192x240", tc.name, dst.Dx(), dst.Dy())
		}
		assertRectInside(t, tc.name+"Preview", dst, lay.PreviewSafeArea)
	}

	// Right pane contents: 4 category tabs, item list, tooltip box
	rightItems := []namedRect{
		{"ItemList", lay.ItemList},
		{"TooltipBox", lay.TooltipBox},
	}
	for i, tr := range lay.CategoryTabs {
		rightItems = append(rightItems, namedRect{name: "Tab" + string(rune('1'+i)), rect: tr})
	}
	for _, it := range rightItems {
		assertRectInside(t, it.name, it.rect, lay.RightPane)
	}
	assertRectsNoOverlap(t, rightItems)
}

func TestHUDLayoutNoOverlap(t *testing.T) {
	screen := image.Rect(0, 0, ScreenW, ScreenH)
	for _, hideSide := range []bool{false, true} {
		hud := computeHUDLayout(ScreenW, ScreenH, hideSide)

		outer := []namedRect{
			{"TopBar", hud.TopBar},
			{"MainArea", hud.MainArea},
			{"BottomBar", hud.BottomBar},
		}
		if !hideSide {
			outer = append(outer, namedRect{"SidePanel", hud.SidePanel})
		} else if !hud.SidePanel.Empty() {
			t.Errorf("hideSide=true expected empty SidePanel, got %v", hud.SidePanel)
		}
		for _, it := range outer {
			assertRectInside(t, it.name, it.rect, screen)
		}
		assertRectsNoOverlap(t, outer)

		topItems := []namedRect{
			{"Medallion", hud.Medallion},
			{"HeaderArea", hud.HeaderArea},
			{"GaugeHP", hud.GaugeSlots[0]},
			{"GaugeHunger", hud.GaugeSlots[1]},
			{"GaugeStamina", hud.GaugeSlots[2]},
			{"GaugeEXP", hud.GaugeSlots[3]},
			{"GoldArea", hud.GoldArea},
		}
		for _, it := range topItems {
			assertRectInside(t, it.name, it.rect, hud.TopBar)
		}
		assertRectsNoOverlap(t, topItems)
	}
}
