package i18n

import (
	"embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed locales/*.yaml
var localesFS embed.FS

// Bundle holds loaded translations and the active language.
type Bundle struct {
	lang     Lang
	messages map[Lang]map[string]string
}

// NewBundle loads embedded ko/en YAML message catalogs and sets the initial language.
func NewBundle(lang Lang) (*Bundle, error) {
	b := &Bundle{
		lang:     lang,
		messages: make(map[Lang]map[string]string),
	}
	for _, l := range []Lang{LangKO, LangEN} {
		raw, err := localesFS.ReadFile(fmt.Sprintf("locales/%s.yaml", l))
		if err != nil {
			return nil, fmt.Errorf("read locale %s: %w", l, err)
		}
		var m map[string]string
		if err := yaml.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("parse locale %s: %w", l, err)
		}
		b.messages[l] = m
	}
	return b, nil
}

// Lang returns the currently active language.
func (b *Bundle) Lang() Lang {
	return b.lang
}

// SetLang switches the active language.
func (b *Bundle) SetLang(lang Lang) {
	if lang == LangKO || lang == LangEN {
		b.lang = lang
	}
}

// T translates key using the active language, falling back to English then key itself.
func (b *Bundle) T(key string, args ...any) string {
	tmpl, ok := b.messages[b.lang][key]
	if !ok {
		tmpl, ok = b.messages[LangEN][key]
		if !ok {
			return key
		}
	}
	if len(args) == 0 {
		return tmpl
	}
	return fmt.Sprintf(tmpl, args...)
}

// Pick returns ko when active language is Korean, otherwise en.
func (b *Bundle) Pick(ko, en string) string {
	if b.lang == LangKO {
		return ko
	}
	return en
}
