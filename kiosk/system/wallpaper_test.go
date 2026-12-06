package system

import (
	"testing"

	"golang.org/x/text/language"
)

// The default background fills the picture opaquely, is the same at every
// call, and has its lights: it is not one colour.
func TestTheDefaultBackgroundIsOpaqueStableAndLit(t *testing.T) {
	a, b := DefaultBackground(320, 200), DefaultBackground(320, 200)
	if a.Bounds().Dx() != 320 || a.Bounds().Dy() != 200 {
		t.Fatalf("the picture is %v", a.Bounds())
	}
	lo, hi := 255, 0
	for i := 0; i < len(a.Pix); i += 4 {
		if a.Pix[i+3] != 255 {
			t.Fatalf("pixel %d is not opaque", i/4)
		}
		if a.Pix[i] != b.Pix[i] || a.Pix[i+2] != b.Pix[i+2] {
			t.Fatalf("pixel %d differs between two calls", i/4)
		}
		lum := int(a.Pix[i]) + int(a.Pix[i+1]) + int(a.Pix[i+2])
		lo, hi = min(lo, lum), max(hi, lum)
	}
	if hi-lo < 120 {
		t.Errorf("the brightness spans only %d to %d", lo, hi)
	}
	if p := DefaultBackground(0, -3); p.Bounds().Dx() != 1 || p.Bounds().Dy() != 1 {
		t.Errorf("an empty size gives %v", p.Bounds())
	}
}

func TestTheLocaleNamesTheLanguage(t *testing.T) {
	for v, want := range map[string]language.Tag{
		"de_DE.UTF-8": language.MustParse("de-DE"), "en_GB": language.MustParse("en-GB"),
		"C.UTF-8": language.Und, "POSIX": language.Und, "": language.Und,
	} {
		get := func(k string) string {
			if k == "LANG" {
				return v
			}
			return ""
		}
		if got := localeOf(get); got != want {
			t.Errorf("LANG=%q is %v, want %v", v, got, want)
		}
	}
}
