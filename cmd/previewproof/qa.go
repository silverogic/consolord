package main

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ViewportStage defines one of the 5 in-game display sizes.
type ViewportStage struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	SourceScale int    `json:"source_scale"` // 2 -> 128x160 canonical, 5 -> 320x400 detail
}

var InGameViewports = []ViewportStage{
	{Name: "explore_72", Label: "72px EXPLORE", Width: 58, Height: 72, SourceScale: 2},
	{Name: "canonical_160", Label: "160px BASE", Width: 128, Height: 160, SourceScale: 2},
	{Name: "card_inv_240", Label: "240px CARD/INV", Width: 192, Height: 240, SourceScale: 5},
	{Name: "detail_320", Label: "320px DETAIL", Width: 256, Height: 320, SourceScale: 5},
	{Name: "creation_400", Label: "400px CREATION", Width: 320, Height: 400, SourceScale: 5},
}

type BBox struct {
	MinX   int `json:"min_x"`
	MinY   int `json:"min_y"`
	MaxX   int `json:"max_x"`
	MaxY   int `json:"max_y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type Margins struct {
	Top    int `json:"top"`
	Bottom int `json:"bottom"`
	Left   int `json:"left"`
	Right  int `json:"right"`
}

type EdgeTouch struct {
	Top    bool `json:"top"`
	Bottom bool `json:"bottom"`
	Left   bool `json:"left"`
	Right  bool `json:"right"`
}

type StageMetrics struct {
	Stage           string    `json:"stage"`
	ExpectedW       int       `json:"expected_w"`
	ExpectedH       int       `json:"expected_h"`
	ActualW         int       `json:"actual_w"`
	ActualH         int       `json:"actual_h"`
	ResolutionOK    bool      `json:"resolution_ok"`
	OpaquePixels    int       `json:"opaque_pixels"`
	SemiAlphaPixels int       `json:"semi_alpha_pixels"`
	FillRatio       float64   `json:"fill_ratio"`
	HeightRatio     float64   `json:"height_ratio"`
	WidthRatio      float64   `json:"width_ratio"`
	BBox            BBox      `json:"bbox"`
	Margins         Margins   `json:"margins"`
	TouchesEdge     EdgeTouch `json:"touches_edge"`
	FootY           int       `json:"foot_y"`
	FootYNormalized float64   `json:"foot_y_normalized"`
	FootDriftPx     float64   `json:"foot_drift_px"`
	CenterX         float64   `json:"center_x"`
	CenterDriftPx   float64   `json:"center_drift_px"`
}

type QAAnomaly struct {
	Code     string `json:"code"`
	Severity string `json:"severity"` // "warn" | "fail"
	Stage    string `json:"stage"`
	Message  string `json:"message"`
}

type ComboQAResult struct {
	ID        string         `json:"id"`
	Label     string         `json:"label"`
	Category  string         `json:"category"`
	BodyType  string         `json:"body_type"`
	Direction string         `json:"direction"`
	Frame     string         `json:"frame"`
	Outfit    string         `json:"outfit"`
	Headgear  string         `json:"headgear"`
	Weapon    string         `json:"weapon"`
	Status    string         `json:"status"` // "pass" | "warn" | "fail"
	Canonical StageMetrics   `json:"canonical_128x160"`
	Stages    []StageMetrics `json:"stages"`
	Anomalies []QAAnomaly    `json:"anomalies,omitempty"`
}

type QASummary struct {
	TotalCombinations int            `json:"total_combinations"`
	PassCount         int            `json:"pass_count"`
	WarnCount         int            `json:"warn_count"`
	FailCount         int            `json:"fail_count"`
	ReferenceFootY160 float64        `json:"reference_foot_y_160"`
	ReferenceFootY72  float64        `json:"reference_foot_y_72"`
	AnomalyCounts     map[string]int `json:"anomaly_counts"`
}

type QAReport struct {
	GeneratedAt   string          `json:"generated_at"`
	Preset        string          `json:"preset"`
	OutputDir     string          `json:"output_dir"`
	GeneratedPNGs []string        `json:"generated_pngs"`
	Viewports     []ViewportStage `json:"viewports"`
	Summary       QASummary       `json:"summary"`
	Combinations  []ComboQAResult `json:"combinations"`
}

// measureImage computes bounding box, transparent margins, foot alignment, and edge contact metrics.
func measureImage(stage string, img *image.NRGBA, expectedW, expectedH int) StageMetrics {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	m := StageMetrics{
		Stage:        stage,
		ExpectedW:    expectedW,
		ExpectedH:    expectedH,
		ActualW:      w,
		ActualH:      h,
		ResolutionOK: w == expectedW && h == expectedH,
	}
	if w == 0 || h == 0 {
		return m
	}

	minX, minY := w, h
	maxX, maxY := -1, -1
	opaque := 0
	semi := 0

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := img.NRGBAAt(b.Min.X+x, b.Min.Y+y).A
			if a > 0 && a < 255 {
				semi++
			}
			if a >= 16 {
				opaque++
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	m.OpaquePixels = opaque
	m.SemiAlphaPixels = semi
	m.FillRatio = round4(float64(opaque) / float64(w*h))

	if opaque > 0 {
		bw := maxX - minX + 1
		bh := maxY - minY + 1
		m.BBox = BBox{MinX: minX, MinY: minY, MaxX: maxX, MaxY: maxY, Width: bw, Height: bh}
		m.Margins = Margins{
			Top:    minY,
			Bottom: h - 1 - maxY,
			Left:   minX,
			Right:  w - 1 - maxX,
		}
		m.TouchesEdge = EdgeTouch{
			Top:    minY == 0,
			Bottom: maxY == h-1,
			Left:   minX == 0,
			Right:  maxX == w-1,
		}
		m.HeightRatio = round4(float64(bh) / float64(h))
		m.WidthRatio = round4(float64(bw) / float64(w))
		m.FootY = maxY
		m.FootYNormalized = round4(float64(maxY) / float64(h-1))
		m.CenterX = round2(float64(minX+maxX) / 2.0)
		m.CenterDriftPx = round2(m.CenterX - float64(w-1)/2.0)
	}
	return m
}

// evaluateQAReport computes reference foot baselines across idle poses and flags anomalies.
func evaluateQAReport(preset, outDir string, pngs []string, results []ComboQAResult) QAReport {
	var idleFoot160 []float64
	var idleFoot72 []float64
	for _, r := range results {
		if r.Frame == "idle" && r.Canonical.OpaquePixels > 0 {
			idleFoot160 = append(idleFoot160, float64(r.Canonical.FootY))
			if len(r.Stages) > 0 && r.Stages[0].OpaquePixels > 0 {
				idleFoot72 = append(idleFoot72, float64(r.Stages[0].FootY))
			}
		}
	}
	refFoot160 := medianFloat(idleFoot160)
	if refFoot160 == 0 {
		refFoot160 = 151.0
	}
	refFoot72 := medianFloat(idleFoot72)
	if refFoot72 == 0 {
		refFoot72 = round2(refFoot160 * 72.0 / 160.0)
	}

	anomalyCounts := map[string]int{}
	passCount, warnCount, failCount := 0, 0, 0

	for i := range results {
		r := &results[i]
		r.Anomalies = nil

		// Compute foot drift against reference baseline
		if r.Canonical.OpaquePixels > 0 {
			r.Canonical.FootDriftPx = round2(float64(r.Canonical.FootY) - refFoot160)
		}
		for j := range r.Stages {
			st := &r.Stages[j]
			if st.OpaquePixels > 0 {
				expectedStageFoot := refFoot160 * float64(st.ExpectedH-1) / 159.0
				st.FootDriftPx = round2(float64(st.FootY) - expectedStageFoot)
			}
		}

		// Check canonical and all 5 viewport stages
		checkStageMetrics(r, &r.Canonical, true)
		for j := range r.Stages {
			// The native viewport is identical to the canonical render.
			if r.Stages[j].Stage == "canonical_160" && r.Stages[j].ResolutionOK && r.Stages[j].BBox == r.Canonical.BBox {
				continue
			}
			checkStageMetrics(r, &r.Stages[j], false)
		}

		// Cross-viewport scale consistency check (72px vs 400px normalized foot & height ratio)
		if len(r.Stages) >= 3 && r.Stages[0].OpaquePixels > 0 && r.Stages[len(r.Stages)-1].OpaquePixels > 0 {
			footDiff := math.Abs(r.Stages[0].FootYNormalized - r.Stages[len(r.Stages)-1].FootYNormalized)
			heightDiff := math.Abs(r.Stages[0].HeightRatio - r.Stages[len(r.Stages)-1].HeightRatio)
			if footDiff > 0.04 || heightDiff > 0.05 {
				r.Anomalies = append(r.Anomalies, QAAnomaly{
					Code:     "viewport_scale_inconsistency",
					Severity: "warn",
					Stage:    "cross_viewport",
					Message:  fmt.Sprintf("normalized bbox diverges between 72px and 400px (footDiff=%.4f, heightDiff=%.4f)", footDiff, heightDiff),
				})
			}
		}

		status := "pass"
		for _, a := range r.Anomalies {
			anomalyCounts[a.Code]++
			if a.Severity == "fail" {
				status = "fail"
			} else if status != "fail" {
				status = "warn"
			}
		}
		r.Status = status
		switch status {
		case "pass":
			passCount++
		case "warn":
			warnCount++
		case "fail":
			failCount++
		}
	}

	return QAReport{
		GeneratedAt:   time.Now().Format(time.RFC3339),
		Preset:        preset,
		OutputDir:     filepath.ToSlash(outDir),
		GeneratedPNGs: pngs,
		Viewports:     InGameViewports,
		Summary: QASummary{
			TotalCombinations: len(results),
			PassCount:         passCount,
			WarnCount:         warnCount,
			FailCount:         failCount,
			ReferenceFootY160: round2(refFoot160),
			ReferenceFootY72:  round2(refFoot72),
			AnomalyCounts:     anomalyCounts,
		},
		Combinations: results,
	}
}

func checkStageMetrics(r *ComboQAResult, m *StageMetrics, isCanonical bool) {
	if !m.ResolutionOK {
		r.Anomalies = append(r.Anomalies, QAAnomaly{
			Code:     "resolution_mismatch",
			Severity: "fail",
			Stage:    m.Stage,
			Message:  fmt.Sprintf("expected %dx%d, got %dx%d", m.ExpectedW, m.ExpectedH, m.ActualW, m.ActualH),
		})
	}
	if m.OpaquePixels == 0 {
		r.Anomalies = append(r.Anomalies, QAAnomaly{
			Code:     "empty_sprite",
			Severity: "fail",
			Stage:    m.Stage,
			Message:  "rendered sprite has zero opaque pixels",
		})
		return
	}

	// Check edge contact independently at each resolution.
	if m.TouchesEdge.Top || m.TouchesEdge.Bottom || m.TouchesEdge.Left || m.TouchesEdge.Right {
		var edges []string
		if m.TouchesEdge.Top {
			edges = append(edges, "top")
		}
		if m.TouchesEdge.Bottom {
			edges = append(edges, "bottom")
		}
		if m.TouchesEdge.Left {
			edges = append(edges, "left")
		}
		if m.TouchesEdge.Right {
			edges = append(edges, "right")
		}
		r.Anomalies = append(r.Anomalies, QAAnomaly{
			Code:     "canvas_clipping",
			Severity: "warn",
			Stage:    m.Stage,
			Message:  fmt.Sprintf("opaque pixels touch canvas edge(s): %s", strings.Join(edges, ",")),
		})
	}

	if isCanonical {
		if m.HeightRatio < 0.45 || m.OpaquePixels < 200 {
			r.Anomalies = append(r.Anomalies, QAAnomaly{
				Code:     "tiny_silhouette",
				Severity: "fail",
				Stage:    m.Stage,
				Message:  fmt.Sprintf("silhouette unexpectedly small (heightRatio=%.2f, opaque=%d)", m.HeightRatio, m.OpaquePixels),
			})
		} else if m.HeightRatio > 0.98 {
			r.Anomalies = append(r.Anomalies, QAAnomaly{
				Code:     "oversized_silhouette",
				Severity: "warn",
				Stage:    m.Stage,
				Message:  fmt.Sprintf("silhouette fills %.1f%% of canvas height", m.HeightRatio*100),
			})
		}

		// Foot alignment check on idle poses
		if r.Frame == "idle" {
			absDrift := math.Abs(m.FootDriftPx)
			if absDrift > 4.0 {
				r.Anomalies = append(r.Anomalies, QAAnomaly{
					Code:     "foot_alignment_drift",
					Severity: "fail",
					Stage:    m.Stage,
					Message:  fmt.Sprintf("idle foot Y=%d drifts %.1fpx from baseline (max 4.0px)", m.FootY, m.FootDriftPx),
				})
			} else if absDrift > 2.0 {
				r.Anomalies = append(r.Anomalies, QAAnomaly{
					Code:     "foot_alignment_drift",
					Severity: "warn",
					Stage:    m.Stage,
					Message:  fmt.Sprintf("idle foot Y=%d drifts %.1fpx from baseline (warn > 2.0px)", m.FootY, m.FootDriftPx),
				})
			}
		}

		// Horizontal centering check
		if m.ActualW > 0 && math.Abs(m.CenterDriftPx) > float64(m.ActualW)*0.18 {
			r.Anomalies = append(r.Anomalies, QAAnomaly{
				Code:     "center_offset_excessive",
				Severity: "warn",
				Stage:    m.Stage,
				Message:  fmt.Sprintf("horizontal center drifts %.1fpx (>18%% of %dpx width)", m.CenterDriftPx, m.ActualW),
			})
		}
	} else if m.ExpectedH > 160 && r.Frame == "idle" {
		limit := round2(4 * float64(m.ExpectedH-1) / 159)
		if math.Abs(m.FootDriftPx) > limit {
			r.Anomalies = append(r.Anomalies, QAAnomaly{Code: "foot_alignment_drift", Severity: "fail", Stage: m.Stage, Message: fmt.Sprintf("idle foot Y=%d drifts %.2fpx from baseline (max %.2fpx)", m.FootY, m.FootDriftPx, limit)})
		}
	} else if m.Stage == "explore_72" && r.Frame == "idle" {
		if math.Abs(m.FootDriftPx) > 2.0 {
			r.Anomalies = append(r.Anomalies, QAAnomaly{
				Code:     "foot_alignment_drift_72px",
				Severity: "fail",
				Stage:    m.Stage,
				Message:  fmt.Sprintf("72px explore foot Y=%d drifts %.1fpx from baseline (max 2.0px)", m.FootY, m.FootDriftPx),
			})
		}
	}
}

func writeQAReportJSON(path string, report QAReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}

func writeQAReportMarkdown(path string, report QAReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var sb strings.Builder
	sb.WriteString("# Consolord 5-Stage Viewport Preview & Automated QA Report\n\n")
	sb.WriteString(fmt.Sprintf("- **Generated At**: `%s`\n", report.GeneratedAt))
	sb.WriteString(fmt.Sprintf("- **Preset**: `%s`\n", report.Preset))
	sb.WriteString(fmt.Sprintf("- **Output Dir**: `%s`\n", report.OutputDir))
	sb.WriteString(fmt.Sprintf("- **Reference Foot Baseline**: `y=%.1f` (128x160 canonical) / `y=%.1f` (72px explore)\n\n",
		report.Summary.ReferenceFootY160, report.Summary.ReferenceFootY72))

	sb.WriteString("## Summary\n\n")
	sb.WriteString("| Metric | Value |\n|---|---|\n")
	sb.WriteString(fmt.Sprintf("| Total Combinations | %d |\n", report.Summary.TotalCombinations))
	sb.WriteString(fmt.Sprintf("| Pass | %d |\n", report.Summary.PassCount))
	sb.WriteString(fmt.Sprintf("| Warn | %d |\n", report.Summary.WarnCount))
	sb.WriteString(fmt.Sprintf("| Fail | %d |\n\n", report.Summary.FailCount))

	if len(report.GeneratedPNGs) > 0 {
		sb.WriteString("## Generated Preview Sheets\n\n")
		for _, p := range report.GeneratedPNGs {
			sb.WriteString(fmt.Sprintf("- `%s`\n", filepath.ToSlash(p)))
		}
		sb.WriteString("\n")
	}

	if len(report.Summary.AnomalyCounts) > 0 {
		sb.WriteString("## Detected Anomaly Counts\n\n")
		sb.WriteString("| Anomaly Code | Count |\n|---|---|\n")
		keys := make([]string, 0, len(report.Summary.AnomalyCounts))
		for k := range report.Summary.AnomalyCounts {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("| `%s` | %d |\n", k, report.Summary.AnomalyCounts[k]))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Combination QA Matrix\n\n")
	sb.WriteString("| ID | Body | Dir | Frame | Status | Res OK | Canonical BBox (128x160) | Margins (T/B/L/R) | Foot Y (Drift) | 72px Foot Y | Anomalies |\n")
	sb.WriteString("|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, c := range report.Combinations {
		resOK := c.Canonical.ResolutionOK
		foot72 := "-"
		for _, st := range c.Stages {
			if !st.ResolutionOK {
				resOK = false
			}
			if st.Stage == "explore_72" {
				foot72 = fmt.Sprintf("%d (%+.1f)", st.FootY, st.FootDriftPx)
			}
		}
		resTag := "OK"
		if !resOK {
			resTag = "MISMATCH"
		}
		bbox := fmt.Sprintf("%dx%d [%d,%d..%d,%d]",
			c.Canonical.BBox.Width, c.Canonical.BBox.Height,
			c.Canonical.BBox.MinX, c.Canonical.BBox.MinY, c.Canonical.BBox.MaxX, c.Canonical.BBox.MaxY)
		margins := fmt.Sprintf("%d/%d/%d/%d",
			c.Canonical.Margins.Top, c.Canonical.Margins.Bottom,
			c.Canonical.Margins.Left, c.Canonical.Margins.Right)
		foot160 := fmt.Sprintf("%d (%+.1f)", c.Canonical.FootY, c.Canonical.FootDriftPx)
		anomStr := "-"
		if len(c.Anomalies) > 0 {
			grouped := map[string][]string{}
			var order []string
			for _, a := range c.Anomalies {
				key := fmt.Sprintf("%s(%s)", a.Code, a.Severity)
				if _, exists := grouped[key]; !exists {
					order = append(order, key)
				}
				grouped[key] = append(grouped[key], a.Stage)
			}
			parts := make([]string, 0, len(order))
			for _, key := range order {
				parts = append(parts, fmt.Sprintf("%s[%s]", key, strings.Join(grouped[key], ",")))
			}
			anomStr = strings.Join(parts, "; ")
		}
		sb.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s | **%s** | %s | %s | %s | %s | %s | %s |\n",
			c.ID, c.BodyType, c.Direction, c.Frame, strings.ToUpper(c.Status), resTag, bbox, margins, foot160, foot72, anomStr))
	}

	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

func medianFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2.0
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
