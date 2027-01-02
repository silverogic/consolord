package gfx

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestNewPixelDrawOptionsEnforcesNearestFilter(t *testing.T) {
	op := newPixelDrawOptions()
	if op == nil {
		t.Fatal("newPixelDrawOptions returned nil")
	}
	if op.Filter != ebiten.FilterNearest {
		t.Fatalf("expected FilterNearest (%v), got %v", ebiten.FilterNearest, op.Filter)
	}
}

func TestAppImplementsFinalScreenDrawer(t *testing.T) {
	var _ ebiten.FinalScreenDrawer = (*App)(nil)
}

func TestSnapPixelAndGeoMTranslation(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{0.0, 0.0},
		{-0.2, 0.0},
		{10.49, 10.0},
		{10.5, 11.0},
		{-3.6, -4.0},
		{42.0, 42.0},
	}
	for _, tc := range cases {
		got := snapPixel(tc.in)
		if got != tc.want || math.Signbit(got) != math.Signbit(tc.want) {
			t.Errorf("snapPixel(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}

	// Simulate an anchored, flipped, downscaled world sprite with fractional anchor offset
	var g ebiten.GeoM
	g.Translate(-128*0.325, -160)
	g.Scale(-0.45, 0.45)
	g.Translate(312.4, 219.7)

	aBefore, bBefore := g.Element(0, 0), g.Element(0, 1)
	cBefore, dBefore := g.Element(1, 0), g.Element(1, 1)
	snapGeoMTranslation(&g)

	if g.Element(0, 0) != aBefore || g.Element(0, 1) != bBefore || g.Element(1, 0) != cBefore || g.Element(1, 1) != dBefore {
		t.Fatalf("snapGeoMTranslation mutated linear matrix components")
	}
	tx, ty := g.Element(0, 2), g.Element(1, 2)
	if tx != math.Round(tx) || ty != math.Round(ty) {
		t.Fatalf("expected integer translation after snap, got (%v, %v)", tx, ty)
	}
}

func TestPixelScalingPolicy(t *testing.T) {
	// Integer upscale prevents jagged non-integer ratios like 1.05 or 2.5
	if got := snapIntegerUpscale(168, 160); got != 1.0 {
		t.Errorf("inventory preview scale: got %v, want 1.0", got)
	}
	if got := snapIntegerUpscale(400, 160); got != 2.0 {
		t.Errorf("creation preview scale: got %v, want 2.0", got)
	}
	if got := snapIntegerUpscale(168, 64); got != 2.0 {
		t.Errorf("small sprite upscale: got %v, want 2.0", got)
	}
	if got := snapIntegerUpscale(72, 160); math.Abs(got*160-72) > 1e-9 {
		t.Errorf("downscale height: got %v, want 72", got*160)
	}
	if got := snapIntegerUpscale(0, 160); got != 1.0 {
		t.Errorf("zero target fallback: got %v, want 1.0", got)
	}

	// Half-step opt-in preserves 3:2 combat hero proportion (240/160 = 1.5)
	if got := snapPixelScale(240, 160, true); got != 1.5 {
		t.Errorf("combat hero scale (allowHalf=true): got %v, want 1.5", got)
	}
	if got := snapPixelScale(240, 160, false); got != 1.0 {
		t.Errorf("strict integer scale (allowHalf=false): got %v, want 1.0", got)
	}
	if got := snapPixelScale(168, 160, true); got != 1.0 {
		t.Errorf("near-1x scale should stay 1.0 even with allowHalf=true: got %v", got)
	}

	// Uniform fit helper
	if got := fitPixelScale(32, 32, 80, 80); got != 2.0 {
		t.Errorf("fitPixelScale(32x32 in 80x80) = %v, want 2.0", got)
	}
	if got := fitPixelScale(84, 84, 48, 48); math.Abs(got*84-48) > 1e-9 {
		t.Errorf("fitPixelScale(84x84 in 48x48) dstH = %v, want 48", got*84)
	}
}

func TestAllGfxDrawCallsUseNearestFilterPolicy(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	fset := token.NewFileSet()
	helperCalls := 0

	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Clean(name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CompositeLit:
				if sel, ok := x.Type.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok && id.Name == "ebiten" && sel.Sel.Name == "DrawImageOptions" {
						if name != "render_policy.go" {
							pos := fset.Position(x.Pos())
							t.Errorf("%s:%d constructs ebiten.DrawImageOptions directly; use newPixelDrawOptions()", pos.Filename, pos.Line)
						}
					}
				}
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok && id.Name == "ebiten" {
					if x.Sel.Name == "FilterLinear" || x.Sel.Name == "FilterPixelated" {
						pos := fset.Position(x.Pos())
						t.Errorf("%s:%d uses disallowed filter ebiten.%s; must use FilterNearest", pos.Filename, pos.Line, x.Sel.Name)
					}
				}
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "newPixelDrawOptions" {
					helperCalls++
				}
			}
			return true
		})
	}
	if helperCalls < 14 {
		t.Fatalf("expected at least 14 newPixelDrawOptions() call sites across internal/gfx, found %d", helperCalls)
	}
}
