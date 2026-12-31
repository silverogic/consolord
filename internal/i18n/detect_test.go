package i18n

import "testing"

func TestNormalizeLang(t *testing.T) {
	cases := []struct {
		in   string
		want Lang
	}{
		{"ko", LangKO},
		{"ko_KR", LangKO},
		{"ko_KR.UTF-8", LangKO},
		{"ko-KR", LangKO},
		{"KO_kr.utf8", LangKO},
		{"Korean_Korea.949", LangKO},
		{"en_US.UTF-8", LangEN},
		{"ja_JP.UTF-8", LangEN},
		{"fr_FR.UTF-8", LangEN},
		{"zh_CN.UTF-8", LangEN},
		{"C", LangEN},
		{"", LangEN},
	}
	for _, tc := range cases {
		if got := NormalizeLang(tc.in); got != tc.want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDetectLangPriority(t *testing.T) {
	t.Setenv("CONSOLORD_LANG", "")
	t.Setenv("LC_ALL", "ja_JP.UTF-8")
	t.Setenv("LANG", "ko_KR.UTF-8")

	if got := DetectLang(""); got != LangEN {
		t.Fatalf("LC_ALL=ja_JP should yield en, got %q", got)
	}
	if got := DetectLang("ko"); got != LangKO {
		t.Fatalf("explicit override ko should win, got %q", got)
	}

	t.Setenv("CONSOLORD_LANG", "ko")
	if got := DetectLang(""); got != LangKO {
		t.Fatalf("CONSOLORD_LANG=ko should win over LC_ALL, got %q", got)
	}

	t.Setenv("CONSOLORD_LANG", "")
	t.Setenv("LC_ALL", "ko_KR.UTF-8")
	if got := DetectLang(""); got != LangKO {
		t.Fatalf("LC_ALL=ko_KR.UTF-8 should yield ko, got %q", got)
	}
}

func TestBundleTranslations(t *testing.T) {
	b, err := NewBundle(LangKO)
	if err != nil {
		t.Fatalf("NewBundle failed: %v", err)
	}
	if got := b.T("app.title"); got == "app.title" {
		t.Fatalf("missing app.title in ko.yaml")
	}
	b.SetLang(LangEN)
	if got := b.T("app.title"); got == "app.title" {
		t.Fatalf("missing app.title in en.yaml")
	}
}
