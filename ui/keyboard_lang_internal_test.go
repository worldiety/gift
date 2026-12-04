package ui

import (
	"slices"
	"testing"
	"unicode"
)

func TestNormTag(t *testing.T) {
	for in, want := range map[string]string{
		"de":          "de",
		"DE-de":       "de-DE",
		"de_DE.UTF-8": "de-DE",
		"sr-latn-rs":  "sr-Latn-RS",
		"es-419":      "es-419",
		"ca@valencia": "ca",
		"C":           "",
		" ":           "",
	} {
		if got := normTag(in); got != want {
			t.Errorf("normTag(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMatchLayout(t *testing.T) {
	all := []string{"de", "en", "fr", "es", "pl", "ro", "ru", "en-GB"}
	for _, c := range []struct{ locale, want string }{
		{"de", "de"},
		{"de-AT", "de"},
		{"en-GB", "en-GB"},
		{"en-US", "en"},
		{"fr_CA.UTF-8", "fr"},
		{"uk-UA", "ru"},
		{"sr", "ru"},
		{"sr-Latn", "de"},
		{"hu", "de"},
		{"pt-BR", "en"},
		{"zh-Hans", "en"},
		{"", ""},
	} {
		if got := matchLayout(c.locale, all); got != c.want {
			t.Errorf("matchLayout(%q) = %q, want %q", c.locale, got, c.want)
		}
	}
	if got := matchLayout("ja", []string{"de", "fr"}); got != "" {
		t.Errorf("without English a language without a layout matched %q, want nothing", got)
	}
}

// Every layout gift registers builds, fits the keyboard and has an upper
// case for each letter with accents.
func TestEveryBuiltInLayoutBuilds(t *testing.T) {
	for _, r := range kbRegistry {
		l := buildLayout(r, true)
		for p, page := range []*kbPage{&l.lower, &l.upper, &l.symbols} {
			n := 0
			for _, row := range page.rows {
				n += len(row)
			}
			if n > kbMaxKeys {
				t.Errorf("%s: page %d has %d keys, more than %d", r.tag, p, n, kbMaxKeys)
			}
		}
		for k, opts := range l.accents {
			if opts[0].r != k || len(opts) < 2 {
				t.Errorf("%s: the accents of %q are %v", r.tag, k, opts)
			}
		}
		for _, row := range l.lower.rows[1:4] {
			for _, k := range row {
				if u := unicode.ToUpper(k.r); k.cmd == kbChar && l.accents[k.r] != nil && u != k.r && l.accents[u] == nil {
					t.Errorf("%s: %q has accents and its capital has none", r.tag, k.r)
				}
			}
		}
	}
}

// A layout is built when it is shown and not before, and the keyboard holds
// only the one it shows.
func TestALayoutIsBuiltWhenItIsShown(t *testing.T) {
	saved := slices.Clone(kbRegistry)
	t.Cleanup(func() {
		kbRegistry = saved
		SetKeyboardLanguages(nil, KeyboardLanguages{})
		ResetKeyboard(nil)
	})

	builds := 0
	RegisterKeyboardLayout("tr", "Türkçe", func() KeyboardLayout {
		builds++
		return KeyboardLayout{Letters: [3]string{"qwertyuıopğü", "asdfghjklşi", "zxcvbnmöç"}}
	})
	if builds != 0 {
		t.Fatal("registering built the layout")
	}
	SetKeyboardHint(nil, "tr-TR")
	if builds != 0 {
		t.Fatal("a hint built the layout before the keyboard showed it")
	}
	if got := kbLang.layout(); got.tag != "tr" || builds != 1 {
		t.Fatalf("showing the hint built %q, %d times", got.tag, builds)
	}
	kbLang.layout()
	if builds != 1 {
		t.Fatal("showing the same layout again built it again")
	}
	kbLang.choose("de")
	if got := kbLang.layout(); got.tag != "de" || kbLang.built != got {
		t.Fatalf("after picking German the keyboard holds %q", kbLang.built.tag)
	}
}
