// Command koglyphs scans the Korean UI/data sources and produces the Blood
// port's glyph inventory + embedded font report.
//
// Scanned for non-ASCII glyphs (and printable ASCII used):
//   - internal/i18n/locales/ko.yaml
//   - internal/data/*.yaml (classes, items, monsters, npcs, npc_roster, quests, world, recipes, ...)
//   - string literals in non-test Go files under internal/ (hardcoded UI labels)
//
// Outputs:
//
//	docs/BLOOD_PORT_SPECS/export/korean_glyphs.json
//	docs/BLOOD_PORT_SPECS/export/korean_glyphs.txt
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/font/sfnt"
)

type glyphEntry struct {
	Char      string `json:"char"`
	Codepoint string `json:"codepoint"`
	Category  string `json:"category"`
	InFont    bool   `json:"in_font"`
}

type fontName struct {
	ID    uint16 `json:"id"`
	Label string `json:"label"`
	Value string `json:"value"`
}

type fontInfo struct {
	Path                string     `json:"path"`
	SizeBytes           int64      `json:"size_bytes"`
	SHA256              string     `json:"sha256"`
	EmbeddedAt          string     `json:"embedded_at"`
	LoadedAt            string     `json:"loaded_at"`
	Renderer            string     `json:"renderer"`
	Format              string     `json:"format"`
	NumGlyphs           int        `json:"num_glyphs"`
	UnitsPerEm          int        `json:"units_per_em"`
	Names               []fontName `json:"names"`
	HangulSyllablesSeen int        `json:"hangul_syllables_in_font"`
	HangulSyllablesAll  int        `json:"hangul_syllables_total"`
	ObservedMissing     []string   `json:"observed_non_ascii_missing_in_font"`
	ASCIISeen           int        `json:"ascii_printable_in_font"`
	ASCIIMissing        []string   `json:"ascii_used_missing_in_font"`
}

type sourceInfo struct {
	File               string `json:"file"`
	Kind               string `json:"kind"`
	Bytes              int    `json:"bytes"`
	NonASCIIOccurrence int    `json:"non_ascii_occurrences"`
	NonASCIIDistinct   int    `json:"non_ascii_distinct"`
	ASCIIOccurrence    int    `json:"ascii_printable_occurrences"`
}

type report struct {
	Schema                   string         `json:"schema"`
	GeneratedBy              string         `json:"generated_by"`
	TotalDistinctNonASCII    int            `json:"total_distinct_non_ascii"`
	TotalNonASCIIOccurrences int            `json:"total_non_ascii_occurrences"`
	Categories               map[string]int `json:"categories"`
	Glyphs                   []glyphEntry   `json:"glyphs"`
	GlyphString              string         `json:"glyph_string"`
	Codepoints               []string       `json:"codepoints"`
	ASCIIDistinctCount       int            `json:"ascii_printable_distinct"`
	ASCIIString              string         `json:"ascii_printable_used"`
	ASCIIOccurrences         int            `json:"ascii_printable_occurrences"`
	Font                     fontInfo       `json:"font"`
	AtlasRecommendation      map[string]any `json:"atlas_recommendation"`
	Sources                  []sourceInfo   `json:"sources"`
}

var fontNameLabels = map[uint16]string{
	0: "copyright", 1: "family", 2: "subfamily", 3: "unique_id", 4: "full_name", 5: "version",
	6: "postscript", 7: "trademark", 8: "manufacturer", 9: "designer", 10: "description",
	11: "vendor_url", 12: "designer_url", 13: "license", 14: "license_url", 15: "reserved",
	16: "typographic_family", 17: "typographic_subfamily", 18: "compatible_full", 19: "sample_text",
}

func classify(r rune) string {
	switch {
	case r >= 0xAC00 && r <= 0xD7A3:
		return "hangul_syllables"
	case (r >= 0x1100 && r <= 0x11FF) || (r >= 0xA960 && r <= 0xA97F) || (r >= 0xD7B0 && r <= 0xD7FF):
		return "hangul_jamo"
	case r >= 0x3130 && r <= 0x318F:
		return "hangul_compatibility_jamo"
	case r >= 0x3000 && r <= 0x303F:
		return "cjk_symbols_punctuation"
	case r >= 0xFF00 && r <= 0xFFEF:
		return "fullwidth_forms"
	case r >= 0x2000 && r <= 0x206F:
		return "general_punctuation"
	case r >= 0x2190 && r <= 0x21FF:
		return "arrows"
	case r >= 0x25A0 && r <= 0x25FF:
		return "geometric_shapes"
	case r >= 0x2600 && r <= 0x27BF:
		return "misc_symbols_dingbats"
	case r >= 0x00A0 && r <= 0x00FF:
		return "latin1_supplement"
	default:
		return "other"
	}
}

func isPrintableASCII(r rune) bool { return r >= 0x20 && r <= 0x7E }

func main() {
	outDir := flag.String("out-dir", "docs/BLOOD_PORT_SPECS/export", "output directory for korean_glyphs.json/.txt")
	fontPath := flag.String("font", "internal/gfx/assets/font.otf", "embedded font file to inspect")
	flag.Parse()

	nonASCII := map[rune]int{}
	ascii := map[rune]int{}
	var sources []sourceInfo
	var readFiles []string

	addText := func(s string) (nonOcc, nonDistinct, asciiOcc int) {
		localNon := map[rune]bool{}
		for _, r := range s {
			if !utf8.ValidRune(r) || r == utf8.RuneError {
				continue
			}
			if r > 0x7F {
				if r == 0xFEFF {
					continue
				}
				nonASCII[r]++
				localNon[r] = true
				nonOcc++
			} else if isPrintableASCII(r) {
				ascii[r]++
				asciiOcc++
			}
		}
		return nonOcc, len(localNon), asciiOcc
	}

	// 1. YAML sources: ko locale + all internal/data YAMLs.
	yamlFiles := []string{"internal/i18n/locales/ko.yaml"}
	dataYAML, _ := filepath.Glob("internal/data/*.yaml")
	sort.Strings(dataYAML)
	yamlFiles = append(yamlFiles, dataYAML...)
	for _, p := range yamlFiles {
		raw, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		readFiles = append(readFiles, p)
		nonOcc, nonDistinct, asciiOcc := addText(string(raw))
		kind := "yaml_data"
		if strings.HasPrefix(p, "internal/i18n/") {
			kind = "yaml_i18n"
		}
		sources = append(sources, sourceInfo{File: filepath.ToSlash(p), Kind: kind, Bytes: len(raw), NonASCIIOccurrence: nonOcc, NonASCIIDistinct: nonDistinct, ASCIIOccurrence: asciiOcc})
	}

	// 2. Go string literals in non-test internal/**.go files (hardcoded UI labels).
	var goFiles []string
	err := filepath.WalkDir("internal", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			goFiles = append(goFiles, path)
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	sort.Strings(goFiles)
	fset := token.NewFileSet()
	for _, p := range goFiles {
		src, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		f, err := parser.ParseFile(fset, p, src, 0)
		if err != nil {
			panic(fmt.Errorf("parse %s: %w", p, err))
		}
		nonOcc, nonDistinct, asciiOcc := 0, 0, 0
		seen := map[rune]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			val := lit.Value
			if unq, err := strconv.Unquote(val); err == nil {
				val = unq
			} else if strings.HasPrefix(val, "`") {
				val = strings.Trim(val, "`")
			}
			o, _, a := addText(val)
			nonOcc += o
			asciiOcc += a
			for _, r := range val {
				if r > 0x7F && r != 0xFEFF && r != utf8.RuneError {
					seen[r] = true
				}
			}
			return true
		})
		nonDistinct = len(seen)
		readFiles = append(readFiles, p)
		sources = append(sources, sourceInfo{File: filepath.ToSlash(p), Kind: "go_string_literal", Bytes: len(src), NonASCIIOccurrence: nonOcc, NonASCIIDistinct: nonDistinct, ASCIIOccurrence: asciiOcc})
	}

	// 3. Sort / classify glyphs.
	runes := make([]rune, 0, len(nonASCII))
	for r := range nonASCII {
		runes = append(runes, r)
	}
	sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })

	asciiRunes := make([]rune, 0, len(ascii))
	for r := range ascii {
		asciiRunes = append(asciiRunes, r)
	}
	sort.Slice(asciiRunes, func(i, j int) bool { return asciiRunes[i] < asciiRunes[j] })

	// 4. Inspect embedded font.
	fontBytes, err := os.ReadFile(*fontPath)
	if err != nil {
		panic(err)
	}
	parsed, err := sfnt.Parse(fontBytes)
	if err != nil {
		panic(err)
	}
	var fb sfnt.Buffer
	format := "unknown"
	head := fontBytes
	if len(head) > 4 {
		switch string(head[:4]) {
		case "OTTO":
			format = "OpenType with CFF outlines (sfnt magic 'OTTO', .otf)"
		case "\x00\x01\x00\x00":
			format = "TrueType outlines (sfnt 0x00010000, .ttf)"
		case "ttcf":
			format = "TrueType collection (.ttc)"
		case "wOFF":
			format = "WOFF 1.0"
		}
	}
	sum := sha256.Sum256(fontBytes)
	finfo := fontInfo{
		Path:               filepath.ToSlash(*fontPath),
		SizeBytes:          int64(len(fontBytes)),
		SHA256:             hex.EncodeToString(sum[:]),
		EmbeddedAt:         "internal/gfx/assets.go:15 (//go:embed assets/font.otf ...)",
		LoadedAt:           "internal/gfx/assets.go:45-55 (text.NewGoTextFaceSource)",
		Renderer:           "github.com/hajimehoshi/ebiten/v2/text/v2 GoTextFace (app.go:2806-2818 drawText/measureWidth)",
		Format:             format,
		NumGlyphs:          parsed.NumGlyphs(),
		UnitsPerEm:         int(parsed.UnitsPerEm()),
		HangulSyllablesAll: 0xD7A3 - 0xAC00 + 1,
		ObservedMissing:    []string{},
		ASCIIMissing:       []string{},
	}
	for id := uint16(0); id <= 25; id++ {
		val, err := parsed.Name(&fb, sfnt.NameID(id))
		if err != nil || strings.TrimSpace(val) == "" {
			continue
		}
		label := fontNameLabels[id]
		if label == "" {
			label = fmt.Sprintf("name_%d", id)
		}
		finfo.Names = append(finfo.Names, fontName{ID: id, Label: label, Value: val})
	}
	for r := rune(0xAC00); r <= 0xD7A3; r++ {
		gi, err := parsed.GlyphIndex(&fb, r)
		if err == nil && gi != 0 {
			finfo.HangulSyllablesSeen++
		}
	}
	for _, r := range asciiRunes {
		gi, err := parsed.GlyphIndex(&fb, r)
		if err == nil && gi != 0 {
			finfo.ASCIISeen++
		} else {
			finfo.ASCIIMissing = append(finfo.ASCIIMissing, fmt.Sprintf("%q", r))
		}
	}

	glyphs := make([]glyphEntry, 0, len(runes))
	cats := map[string]int{}
	var glyphStr strings.Builder
	codepoints := make([]string, 0, len(runes))
	missing := 0
	for _, r := range runes {
		cat := classify(r)
		cats[cat]++
		gi, err := parsed.GlyphIndex(&fb, r)
		inFont := err == nil && gi != 0
		if !inFont {
			missing++
			finfo.ObservedMissing = append(finfo.ObservedMissing, fmt.Sprintf("U+%04X %c", r, r))
		}
		char := string(r)
		glyphStr.WriteRune(r)
		cp := fmt.Sprintf("U+%04X", r)
		codepoints = append(codepoints, cp)
		glyphs = append(glyphs, glyphEntry{Char: char, Codepoint: cp, Category: cat, InFont: inFont})
	}
	asciiStr := string(asciiRunes)
	asciiOcc := 0
	for _, n := range ascii {
		asciiOcc += n
	}
	nonOcc := 0
	for _, n := range nonASCII {
		nonOcc += n
	}

	rec := map[string]any{
		"minimum_ks_x_1001_hangul_syllables": 2350,
		"recommended_full_hangul_syllables":  11172,
		"recommended_ranges": []string{
			"U+AC00-U+D7A3 Hangul Syllables (11,172) — full modern Hangul; preferred for Blood atlas",
			"U+1100-U+11FF / U+A960-U+A97F / U+D7B0-U+D7FF Hangul Jamo — for decomposed rendering",
			"U+3130-U+318F Hangul Compatibility Jamo",
			"U+0020-U+007E printable ASCII (Latin, digits, punctuation)",
			"Observed UI punctuation/symbols: middle dot, arrows, stars, bullets, play/stop, music note, ellipsis, multiplication sign, fullwidth punctuation (see glyphs[])",
		},
		"note": fmt.Sprintf("KS X 1001 covers only 2,350 common syllables and is insufficient for player names/user input; bake full modern Hangul (11,172) + jamo + ASCII + observed punctuation/symbols. Current Go font covers %d/%d syllables and is missing %d observed non-ASCII glyphs (%d printable ASCII glyphs covered).",
			finfo.HangulSyllablesSeen, finfo.HangulSyllablesAll, missing, finfo.ASCIISeen),
	}

	rep := report{
		Schema:                   "consolord.blood_korean_glyphs.v1",
		GeneratedBy:              "go run ./cmd/koglyphs",
		TotalDistinctNonASCII:    len(runes),
		TotalNonASCIIOccurrences: nonOcc,
		Categories:               cats,
		Glyphs:                   glyphs,
		GlyphString:              glyphStr.String(),
		Codepoints:               codepoints,
		ASCIIDistinctCount:       len(asciiRunes),
		ASCIIString:              asciiStr,
		ASCIIOccurrences:         asciiOcc,
		Font:                     finfo,
		AtlasRecommendation:      rec,
		Sources:                  sources,
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		panic(err)
	}
	jsonRaw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		panic(err)
	}
	jsonRaw = append(jsonRaw, '\n')
	if err := os.WriteFile(filepath.Join(*outDir, "korean_glyphs.json"), jsonRaw, 0o644); err != nil {
		panic(err)
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# Consolord Korean/UI glyph inventory (generated by go run ./cmd/koglyphs)\n")
	fmt.Fprintf(&buf, "# Scanned: internal/i18n/locales/ko.yaml, internal/data/*.yaml, Go string literals in internal/**.go (non-test)\n")
	fmt.Fprintf(&buf, "# total_distinct_non_ascii: %d\n", len(runes))
	fmt.Fprintf(&buf, "# total_non_ascii_occurrences: %d\n", nonOcc)
	fmt.Fprintf(&buf, "# ascii_printable_distinct: %d (occurrences %d)\n", len(asciiRunes), asciiOcc)
	catNames := make([]string, 0, len(cats))
	for k := range cats {
		catNames = append(catNames, k)
	}
	sort.Strings(catNames)
	for _, k := range catNames {
		fmt.Fprintf(&buf, "# category.%s: %d\n", k, cats[k])
	}
	fmt.Fprintf(&buf, "#\n# Font: %s (%d bytes, sha256 %s)\n", finfo.Path, finfo.SizeBytes, finfo.SHA256)
	fmt.Fprintf(&buf, "# Font format: %s\n", finfo.Format)
	fmt.Fprintf(&buf, "# Font embedded: %s; loaded: %s\n", finfo.EmbeddedAt, finfo.LoadedAt)
	fmt.Fprintf(&buf, "# Font renderer: %s\n", finfo.Renderer)
	fmt.Fprintf(&buf, "# Font glyphs: %d, unitsPerEm: %d, Hangul syllables in font: %d/%d, observed non-ASCII missing: %d, ASCII used covered: %d/%d\n",
		finfo.NumGlyphs, finfo.UnitsPerEm, finfo.HangulSyllablesSeen, finfo.HangulSyllablesAll, len(finfo.ObservedMissing), finfo.ASCIISeen, len(asciiRunes))
	for _, n := range finfo.Names {
		fmt.Fprintf(&buf, "# Font name[%d %s]: %s\n", n.ID, n.Label, n.Value)
	}
	fmt.Fprintf(&buf, "# Recommended Blood atlas coverage: full modern Hangul U+AC00-U+D7A3 (11,172) + Hangul Jamo + ASCII + observed punctuation/symbols; KS X 1001 (2,350) is only a minimum.\n")
	fmt.Fprintf(&buf, "#\n# ---- non-ASCII glyphs sorted by code point (%d) ----\n", len(runes))
	for _, g := range glyphs {
		fmt.Fprintf(&buf, "%s\t%s\t[%s]", g.Codepoint, g.Char, g.Category)
		if !g.InFont {
			buf.WriteString("\tMISSING_IN_FONT")
		}
		buf.WriteByte('\n')
	}
	fmt.Fprintf(&buf, "# ---- non-ASCII glyph sequence (concatenated, sorted) ----\n%s\n", glyphStr.String())
	fmt.Fprintf(&buf, "# ---- printable ASCII used (%d) ----\n%s\n", len(asciiRunes), asciiStr)
	if err := os.WriteFile(filepath.Join(*outDir, "korean_glyphs.txt"), buf.Bytes(), 0o644); err != nil {
		panic(err)
	}

	fmt.Printf("scanned %d files; distinct non-ASCII glyphs=%d (missing in font=%d); ASCII used=%d; font=%s glyphs=%d Hangul=%d/%d\n",
		len(readFiles), len(runes), len(finfo.ObservedMissing), len(asciiRunes), finfo.Format, finfo.NumGlyphs, finfo.HangulSyllablesSeen, finfo.HangulSyllablesAll)
	fmt.Printf("wrote %s and %s\n", filepath.Join(*outDir, "korean_glyphs.json"), filepath.Join(*outDir, "korean_glyphs.txt"))
}
