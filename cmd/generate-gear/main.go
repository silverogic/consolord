// Command generate-gear runs the deterministic gear asset pipeline:
// recipe load/validate -> matrix render -> QA -> contact sheets -> catalog ->
// sha256 manifest. It is the P0 automation entry point replacing one-off bake scripts.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/silverogic/consolord/internal/gfx"
)

func main() {
	os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
}

// Run executes the CLI with explicit args and writers and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("generate-gear", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outDir := fs.String("out", "proof/gear", "output directory for PNGs, contact sheets, catalog and manifest")
	bodyTypes := fs.String("bodytypes", "all", "body types: all or comma list balanced,compact,broad,tall")
	dirs := fs.String("dirs", "all", "directions: all (right,down,up) or comma list right,down,up,left")
	variants := fs.String("variants", "all", "variants: all, canonical/base/none, or comma list of variant recipe IDs")
	all := fs.Bool("all", false, "full pipeline one-shot: all body types, all directions, all variants (ignores partial bodytype/dir/variant filters)")
	check := fs.Bool("check", false, "do not write files; run QA, determinism re-render and compare manifest against golden (exit 2 on mismatch/failure)")
	updateGolden := fs.Bool("update-golden", false, "write the current manifest to the golden path (explicit intentional update)")
	golden := fs.String("golden", "testdata/gear_manifest.sha256", "golden manifest path used by -check/-update-golden")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 1
	}
	if *all {
		*bodyTypes, *dirs, *variants = "all", "all", "all"
	}

	opts := gfx.GearPipelineOptions{
		BodyTypes: []string{*bodyTypes},
		Dirs:      []string{*dirs},
		Variants:  []string{*variants},
	}
	res, err := gfx.BuildGearPipeline(opts)
	if err != nil {
		fmt.Fprintf(stderr, "generate-gear: %v\n", err)
		return 1
	}

	if res.QA.Failures > 0 {
		fmt.Fprintf(stderr, "generate-gear: QA failed: layers=%d failures=%d warnings=%d\n",
			res.QA.Layers, res.QA.Failures, res.QA.Warnings)
		for i, issue := range res.QA.Issues {
			if issue.Severity != "fail" {
				continue
			}
			fmt.Fprintf(stderr, "  [%s] %s %s/%s: %s\n", issue.Code, issue.Recipe, issue.BodyType, issue.Direction, issue.Message)
			if i >= 8 {
				break
			}
		}
		return 2
	}

	if *updateGolden {
		if err := gfx.UpdateGearGolden(res, *golden); err != nil {
			fmt.Fprintf(stderr, "generate-gear: update golden: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "generate-gear: updated golden manifest %s (%d layers)\n", *golden, len(res.Layers))
	}

	if *check {
		// determinism_mismatch gate: rebuild and require byte-identical manifest.
		res2, err := gfx.BuildGearPipeline(opts)
		if err != nil {
			fmt.Fprintf(stderr, "generate-gear: determinism rebuild failed: %v\n", err)
			return 1
		}
		if res2.Manifest != res.Manifest {
			fmt.Fprintf(stderr, "generate-gear: determinism_mismatch: second render produced a different manifest\n")
			return 2
		}
		if err := gfx.CompareGearManifest(res.Manifest, *golden); err != nil {
			fmt.Fprintf(stderr, "generate-gear: check failed: %v\n", err)
			return 2
		}
		fmt.Fprintf(stdout, "generate-gear: check OK — layers=%d recipes=%d QA pass=%d warn=%d fail=%d determinism=identical golden=%s\n",
			res.QA.Layers, res.Catalog.RecipeCount, res.QA.PassedLayers, res.QA.WarnLayers, res.QA.Failures, *golden)
		return 0
	}

	if err := gfx.WriteGearPipeline(*outDir, res); err != nil {
		fmt.Fprintf(stderr, "generate-gear: write output: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "generate-gear: wrote %d layer PNGs (%d base recipes + %d variants), %d contact sheets, catalog.json/md and manifest.sha256 to %s\n",
		len(res.Layers), res.Catalog.BaseRecipeCount, res.Catalog.VariantCount, len(res.Sheets), *outDir)
	fmt.Fprintf(stdout, "QA: layers=%d pass=%d warn=%d fail=%d\n",
		res.QA.Layers, res.QA.PassedLayers, res.QA.WarnLayers, res.QA.Failures)
	return 0
}
