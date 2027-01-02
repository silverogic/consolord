package main

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScaleNearestPreservesSharpPixels(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	red := color.NRGBA{R: 255, G: 0, B: 0, A: 255}
	blue := color.NRGBA{R: 0, G: 0, B: 255, A: 255}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if x < 2 {
				src.SetNRGBA(x, y, red)
			} else {
				src.SetNRGBA(x, y, blue)
			}
		}
	}

	dst := scaleNearest(src, 12, 12)
	if dst.Bounds() != image.Rect(0, 0, 12, 12) {
		t.Fatalf("unexpected bounds: %v", dst.Bounds())
	}
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			got := dst.NRGBAAt(x, y)
			want := red
			if x >= 6 {
				want = blue
			}
			if got != want {
				t.Fatalf("at (%d,%d) got %v, want %v (no interpolation allowed)", x, y, got, want)
			}
		}
	}
}

func TestMeasureImageBBoxMarginsAndFoot(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 128, 160))
	solid := color.NRGBA{R: 200, G: 120, B: 80, A: 255}
	for y := 20; y <= 149; y++ {
		for x := 30; x <= 97; x++ {
			img.SetNRGBA(x, y, solid)
		}
	}

	m := measureImage("canonical_128x160", img, 128, 160)
	if !m.ResolutionOK {
		t.Fatalf("expected ResolutionOK=true")
	}
	if m.BBox != (BBox{MinX: 30, MinY: 20, MaxX: 97, MaxY: 149, Width: 68, Height: 130}) {
		t.Fatalf("unexpected bbox: %+v", m.BBox)
	}
	if m.Margins != (Margins{Top: 20, Bottom: 10, Left: 30, Right: 30}) {
		t.Fatalf("unexpected margins: %+v", m.Margins)
	}
	if m.FootY != 149 {
		t.Fatalf("FootY = %d, want 149", m.FootY)
	}
	if m.TouchesEdge != (EdgeTouch{}) {
		t.Fatalf("expected no edge touch, got %+v", m.TouchesEdge)
	}
}

func TestEvaluateQAReportDetectsAnomalies(t *testing.T) {
	goodImg := image.NewNRGBA(image.Rect(0, 0, 128, 160))
	col := color.NRGBA{R: 180, G: 180, B: 200, A: 255}
	for y := 24; y <= 149; y++ {
		for x := 36; x <= 91; x++ {
			goodImg.SetNRGBA(x, y, col)
		}
	}
	emptyImg := image.NewNRGBA(image.Rect(0, 0, 128, 160))
	driftImg := image.NewNRGBA(image.Rect(0, 0, 128, 160))
	for y := 18; y <= 140; y++ {
		for x := 0; x <= 91; x++ { // also touches left edge
			driftImg.SetNRGBA(x, y, col)
		}
	}

	makeStages := func(src *image.NRGBA) []StageMetrics {
		out := make([]StageMetrics, len(InGameViewports))
		for i, vp := range InGameViewports {
			sc := scaleNearest(src, vp.Width, vp.Height)
			out[i] = measureImage(vp.Name, sc, vp.Width, vp.Height)
		}
		return out
	}

	inputs := []ComboQAResult{
		{ID: "good1", Frame: "idle", Canonical: measureImage("canonical_128x160", goodImg, 128, 160), Stages: makeStages(goodImg)},
		{ID: "good2", Frame: "idle", Canonical: measureImage("canonical_128x160", goodImg, 128, 160), Stages: makeStages(goodImg)},
		{ID: "empty", Frame: "idle", Canonical: measureImage("canonical_128x160", emptyImg, 128, 160), Stages: makeStages(emptyImg)},
		{ID: "drift_clip", Frame: "idle", Canonical: measureImage("canonical_128x160", driftImg, 128, 160), Stages: makeStages(driftImg)},
		{ID: "bad_res", Frame: "idle", Canonical: measureImage("canonical_128x160", image.NewNRGBA(image.Rect(0, 0, 64, 80)), 128, 160), Stages: makeStages(goodImg)},
	}

	rep := evaluateQAReport("test", "out", nil, inputs)
	if rep.Summary.PassCount != 2 {
		t.Fatalf("PassCount = %d, want 2", rep.Summary.PassCount)
	}
	if rep.Summary.FailCount != 3 {
		t.Fatalf("FailCount = %d, want 3 (empty, drift_clip, bad_res)", rep.Summary.FailCount)
	}
	if rep.Summary.AnomalyCounts["empty_sprite"] == 0 {
		t.Fatalf("expected empty_sprite anomaly")
	}
	if rep.Summary.AnomalyCounts["foot_alignment_drift"] == 0 {
		t.Fatalf("expected foot_alignment_drift anomaly")
	}
	if rep.Summary.AnomalyCounts["canvas_clipping"] == 0 {
		t.Fatalf("expected canvas_clipping anomaly")
	}
	if rep.Summary.AnomalyCounts["resolution_mismatch"] == 0 {
		t.Fatalf("expected resolution_mismatch anomaly")
	}
}

func TestRunPreviewProofEndToEnd(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "viewport-preview")
	res, err := RunPreviewProof(RunConfig{
		OutDir:   outDir,
		QAReport: "both",
		Preset:   "standard",
	})
	if err != nil {
		t.Fatalf("RunPreviewProof failed: %v", err)
	}
	if len(res.PNGPaths) != 4 {
		t.Fatalf("expected 4 PNG paths, got %d", len(res.PNGPaths))
	}
	for _, p := range res.PNGPaths {
		f, err := os.Open(p)
		if err != nil {
			t.Fatalf("open %s: %v", p, err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("decode png %s: %v", p, err)
		}
		if img.Bounds().Dx() < 400 || img.Bounds().Dy() < 300 {
			t.Fatalf("unexpectedly small sheet %s: %v", p, img.Bounds())
		}
	}

	if len(res.ReportPaths) != 2 {
		t.Fatalf("expected 2 report paths (json + md), got %d", len(res.ReportPaths))
	}

	// Verify JSON report parses cleanly and all resolutions are OK
	rawJSON, err := os.ReadFile(filepath.Join(outDir, "qa-report.json"))
	if err != nil {
		t.Fatalf("read qa-report.json: %v", err)
	}
	var parsed QAReport
	if err := json.Unmarshal(rawJSON, &parsed); err != nil {
		t.Fatalf("unmarshal qa-report.json: %v", err)
	}
	if parsed.Summary.TotalCombinations == 0 {
		t.Fatalf("expected combinations > 0")
	}
	for _, c := range parsed.Combinations {
		if !c.Canonical.ResolutionOK {
			t.Errorf("%s canonical resolution mismatch", c.ID)
		}
		if len(c.Stages) != 5 {
			t.Fatalf("%s stages = %d, want 5", c.ID, len(c.Stages))
		}
		for i, st := range c.Stages {
			if st.ActualW != []int{58, 128, 192, 256, 320}[i] || st.ActualH != []int{72, 160, 240, 320, 400}[i] {
				t.Errorf("unexpected stage %d: %+v", i, st)
			}
			if !st.ResolutionOK {
				t.Errorf("%s stage %s resolution mismatch", c.ID, st.Stage)
			}
		}
	}

	// Verify Markdown report content
	rawMD, err := os.ReadFile(filepath.Join(outDir, "qa-report.md"))
	if err != nil {
		t.Fatalf("read qa-report.md: %v", err)
	}
	md := string(rawMD)
	for _, want := range []string{"# Consolord 5-Stage Viewport Preview", "## Summary", "## Combination QA Matrix", "class_knight_down"} {
		if !strings.Contains(md, want) {
			t.Errorf("qa-report.md missing %q", want)
		}
	}
}

func TestEmitQAReportsModes(t *testing.T) {
	dir := t.TempDir()
	rep := evaluateQAReport("standard", dir, nil, nil)

	pNone, err := emitQAReports(dir, "none", rep)
	if err != nil || len(pNone) != 0 {
		t.Fatalf("none mode: paths=%v err=%v", pNone, err)
	}

	pJSON, err := emitQAReports(dir, "json", rep)
	if err != nil || len(pJSON) != 1 || !strings.HasSuffix(pJSON[0], ".json") {
		t.Fatalf("json mode: paths=%v err=%v", pJSON, err)
	}

	pMD, err := emitQAReports(dir, "md", rep)
	if err != nil || len(pMD) != 1 || !strings.HasSuffix(pMD[0], ".md") {
		t.Fatalf("md mode: paths=%v err=%v", pMD, err)
	}

	customMD := filepath.Join(dir, "custom", "summary.md")
	pCustom, err := emitQAReports(dir, customMD, rep)
	if err != nil || len(pCustom) != 1 || pCustom[0] != customMD {
		t.Fatalf("custom md mode: paths=%v err=%v", pCustom, err)
	}
	if _, err := os.Stat(customMD); err != nil {
		t.Fatalf("custom md not created: %v", err)
	}
}

func TestDetailFootThreshold(t *testing.T) {
	for _, h := range []int{240, 320, 400} {
		m := StageMetrics{ExpectedH: h, ResolutionOK: true, OpaquePixels: 100, FootDriftPx: round2(4 * float64(h-1) / 159)}
		r := ComboQAResult{Frame: "idle"}
		checkStageMetrics(&r, &m, false)
		if len(r.Anomalies) != 0 {
			t.Fatalf("%d: four canonical pixels should be within tolerance", h)
		}
		m.FootDriftPx++
		checkStageMetrics(&r, &m, false)
		if len(r.Anomalies) != 1 || r.Anomalies[0].Code != "foot_alignment_drift" || r.Anomalies[0].Severity != "fail" {
			t.Fatalf("%d: expected drift failure, got %+v", h, r.Anomalies)
		}
	}
}
