package i18n

import (
	"strings"
	"testing"
)

func TestChapelP1BishopLocaleStrings(t *testing.T) {
	keys := []string{
		"chapel.title", "chapel.greeting", "chapel.bishop_name", "chapel.bishop_motto",
		"chapel.pray", "chapel.pray_desc", "chapel.heal", "chapel.heal_desc", "chapel.leave",
		"prompt.near_bishop", "prompt.near_altar", "prompt.chapel_walk",
	}
	for _, lang := range []Lang{LangKO, LangEN} {
		b, err := NewBundle(lang)
		if err != nil {
			t.Fatalf("NewBundle(%s): %v", lang, err)
		}
		for _, key := range keys {
			got := b.T(key)
			if got == "" || got == key {
				t.Errorf("%s missing locale key %q", lang, key)
			}
		}
		for _, key := range []string{"chapel.greeting", "chapel.bishop_name", "chapel.bishop_motto", "prompt.near_bishop", "prompt.near_altar", "prompt.chapel_walk"} {
			got := b.T(key)
			if lang == LangKO {
				if !strings.Contains(got, "주교") && key != "chapel.bishop_motto" {
					t.Errorf("%s %s = %q, want bishop wording (주교)", lang, key, got)
				}
				if strings.Contains(got, "신부") {
					t.Errorf("%s %s still mentions 신부: %q", lang, key, got)
				}
				if strings.Contains(got, "제단") && key != "chapel.bishop_motto" {
					t.Errorf("%s %s still mentions old 제단 wording: %q", lang, key, got)
				}
			} else {
				if !strings.Contains(got, "Bishop") && !strings.Contains(got, "bishop") && key != "chapel.bishop_motto" {
					t.Errorf("%s %s = %q, want Bishop wording", lang, key, got)
				}
				if strings.Contains(got, "Priest") || strings.Contains(got, "priest") {
					t.Errorf("%s %s still mentions Priest: %q", lang, key, got)
				}
				if strings.Contains(got, "altar") && key != "chapel.bishop_motto" {
					t.Errorf("%s %s still mentions old altar wording: %q", lang, key, got)
				}
			}
		}
	}

	b, err := NewBundle(LangEN)
	if err != nil {
		t.Fatalf("NewBundle(en): %v", err)
	}
	heal := b.T("chapel.heal_desc", 15)
	if !strings.Contains(heal, "15G") || strings.Contains(heal, "%!") || !strings.Contains(heal, "100%") {
		t.Errorf("chapel.heal_desc formatting wrong: %q", heal)
	}
	ko, err := NewBundle(LangKO)
	if err != nil {
		t.Fatalf("NewBundle(ko): %v", err)
	}
	if got := ko.T("chapel.heal_desc", 15); !strings.Contains(got, "15G") || strings.Contains(got, "%!") || !strings.Contains(got, "100%") {
		t.Errorf("ko chapel.heal_desc formatting wrong: %q", got)
	}
}
