// Command verify compares Blood-produced results against a golden fixture
// (tavern_movement_cases.json or catalog_rules_cases.json) and exits non-zero
// on any mismatch. See ../README.md for the results-file schema.
//
// Usage:
//
//	go run ./docs/BLOOD_PORT_SPECS/golden/verify -fixture docs/BLOOD_PORT_SPECS/golden/tavern_movement_cases.json -results blood_results.json
//
// The results file is either a JSON array of {"case_id": "...", "result": {...}}
// objects or an object {"results": [ ... ]}. Each "result" must mirror the
// fixture's "expected" object for that case_id; comparison is a strict
// field-by-field deep compare (JSON numbers compare as float64).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"sort"
)

type fixtureCase struct {
	CaseID   string          `json:"case_id"`
	Expected json.RawMessage `json:"expected"`
}

type fixtureDoc struct {
	Fixture string        `json:"fixture"`
	Version int           `json:"version"`
	Cases   []fixtureCase `json:"cases"`
}

type resultEntry struct {
	CaseID string          `json:"case_id"`
	Result json.RawMessage `json:"result"`
}

type resultsDoc struct {
	Results []resultEntry `json:"results"`
}

func loadFixture(path string) (*fixtureDoc, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f fixtureDoc
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("parse fixture: %w", err)
	}
	if len(f.Cases) == 0 {
		return nil, fmt.Errorf("fixture %s has no cases", path)
	}
	return &f, nil
}

func loadResults(path string) ([]resultEntry, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// Try {"results": [...]} first, then a bare array.
	var doc resultsDoc
	if err := json.Unmarshal(b, &doc); err == nil && doc.Results != nil {
		return doc.Results, nil
	}
	var arr []resultEntry
	if err := json.Unmarshal(b, &arr); err != nil {
		return nil, fmt.Errorf("parse results (want {\"results\":[...]} or a bare array): %w", err)
	}
	return arr, nil
}

// diffValue recursively compares expected vs got and appends human-readable
// diff lines. Numbers compare with a small epsilon so port languages with
// different float formatting still pass.
func diffValue(path string, exp, got any, eps float64, out *[]string, maxDiffs int) {
	if len(*out) >= maxDiffs {
		return
	}
	switch e := exp.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: expected object, got %T", path, got))
			return
		}
		keys := map[string]bool{}
		for k := range e {
			keys[k] = true
		}
		for k := range g {
			keys[k] = true
		}
		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		for _, k := range sorted {
			ev, eok := e[k]
			gv, gok := g[k]
			p := path + "." + k
			switch {
			case !eok:
				*out = append(*out, fmt.Sprintf("%s: unexpected key in result (got %v)", p, gv))
			case !gok:
				*out = append(*out, fmt.Sprintf("%s: missing in result (expected %v)", p, ev))
			default:
				diffValue(p, ev, gv, eps, out, maxDiffs)
			}
		}
	case []any:
		g, ok := got.([]any)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: expected array, got %T", path, got))
			return
		}
		if len(e) != len(g) {
			*out = append(*out, fmt.Sprintf("%s: array length expected %d, got %d", path, len(e), len(g)))
			// Still compare the overlapping prefix for extra signal.
		}
		n := len(e)
		if len(g) < n {
			n = len(g)
		}
		for i := 0; i < n; i++ {
			diffValue(fmt.Sprintf("%s[%d]", path, i), e[i], g[i], eps, out, maxDiffs)
		}
	case float64:
		g, ok := got.(float64)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s: expected number %v, got %v (%T)", path, e, got, got))
			return
		}
		if math.Abs(e-g) > eps {
			*out = append(*out, fmt.Sprintf("%s: expected %v, got %v", path, e, g))
		}
	case string:
		g, ok := got.(string)
		if !ok || g != e {
			*out = append(*out, fmt.Sprintf("%s: expected %q, got %v", path, e, got))
		}
	case bool:
		g, ok := got.(bool)
		if !ok || g != e {
			*out = append(*out, fmt.Sprintf("%s: expected %v, got %v", path, e, got))
		}
	case nil:
		if got != nil {
			*out = append(*out, fmt.Sprintf("%s: expected null, got %v", path, got))
		}
	default:
		if fmt.Sprintf("%v", exp) != fmt.Sprintf("%v", got) {
			*out = append(*out, fmt.Sprintf("%s: expected %v, got %v", path, exp, got))
		}
	}
}

func decodeRaw(raw json.RawMessage) (any, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty JSON value")
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return v, nil
}

func main() {
	fixturePath := flag.String("fixture", "", "path to golden fixture JSON (required)")
	resultsPath := flag.String("results", "", "path to Blood results JSON (required)")
	eps := flag.Float64("eps", 0, "float comparison epsilon (default 0 = exact)")
	maxDiffs := flag.Int("max-diffs", 50, "max diff lines printed per case")
	flag.Parse()
	if *fixturePath == "" || *resultsPath == "" {
		fmt.Fprintln(os.Stderr, "usage: verify -fixture <fixture.json> -results <results.json> [-eps <f>] [-max-diffs <n>]")
		os.Exit(2)
	}

	fx, err := loadFixture(*fixturePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "fixture:", err)
		os.Exit(2)
	}
	results, err := loadResults(*resultsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "results:", err)
		os.Exit(2)
	}

	byID := make(map[string]fixtureCase, len(fx.Cases))
	for _, c := range fx.Cases {
		byID[c.CaseID] = c
	}
	seen := make(map[string]bool, len(results))

	failures := 0
	for _, r := range results {
		fc, ok := byID[r.CaseID]
		if !ok {
			fmt.Printf("FAIL %s: case_id not present in fixture\n", r.CaseID)
			failures++
			continue
		}
		seen[r.CaseID] = true
		expV, err := decodeRaw(fc.Expected)
		if err != nil {
			fmt.Printf("FAIL %s: fixture expected undecodable: %v\n", r.CaseID, err)
			failures++
			continue
		}
		gotV, err := decodeRaw(r.Result)
		if err != nil {
			fmt.Printf("FAIL %s: result undecodable: %v\n", r.CaseID, err)
			failures++
			continue
		}
		var diffs []string
		diffValue("", expV, gotV, *eps, &diffs, *maxDiffs)
		if len(diffs) == 0 {
			fmt.Printf("ok   %s\n", r.CaseID)
		} else {
			failures++
			fmt.Printf("FAIL %s (%d diffs)\n", r.CaseID, len(diffs))
			for _, d := range diffs {
				fmt.Printf("     %s\n", d)
			}
		}
	}
	for _, c := range fx.Cases {
		if !seen[c.CaseID] {
			fmt.Printf("FAIL %s: missing from results\n", c.CaseID)
			failures++
		}
	}
	fmt.Printf("%s: %d cases, %d failures\n", fx.Fixture, len(fx.Cases), failures)
	if failures > 0 {
		os.Exit(1)
	}
}
