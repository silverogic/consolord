package i18n

import (
	"os"
	"strings"

	"github.com/jeandeaual/go-locale"
)

// Lang represents a supported UI language.
type Lang string

const (
	LangKO Lang = "ko"
	LangEN Lang = "en"
)

// NormalizeLang maps any locale tag (e.g. "ko_KR.UTF-8", "ko-KR", "ja_JP") to ko or en.
// Korean locales resolve to LangKO; all other locales fall back to LangEN.
func NormalizeLang(raw string) Lang {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return LangEN
	}
	// Strip encoding / modifier (e.g. ".UTF-8", "@euro")
	if idx := strings.IndexAny(s, ".@"); idx >= 0 {
		s = s[:idx]
	}
	s = strings.ReplaceAll(s, "_", "-")
	if s == "ko" || strings.HasPrefix(s, "ko-") || strings.HasPrefix(s, "korean") {
		return LangKO
	}
	return LangEN
}

// ParseLang strictly parses explicit language overrides ("ko", "en").
func ParseLang(raw string) (Lang, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "ko", "kr", "korean", "한국어", "한글":
		return LangKO, true
	case "en", "english", "영어":
		return LangEN, true
	default:
		return "", false
	}
}

// DetectLang determines the active language using:
// 1. Explicit CLI flag override
// 2. CONSOLORD_LANG environment variable
// 3. OS locale (LC_ALL, LC_MESSAGES, LANG, or cross-platform go-locale)
// Korean resolves to LangKO; everything else resolves to LangEN.
func DetectLang(override string) Lang {
	if lang, ok := ParseLang(override); ok {
		return lang
	}
	if env := os.Getenv("CONSOLORD_LANG"); env != "" {
		if lang, ok := ParseLang(env); ok {
			return lang
		}
	}
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if val := strings.TrimSpace(os.Getenv(key)); val != "" && val != "C" && val != "POSIX" {
			return NormalizeLang(val)
		}
	}
	if sysLocale, err := locale.GetLocale(); err == nil && sysLocale != "" {
		return NormalizeLang(sysLocale)
	}
	return LangEN
}
