package filepicker

import (
	"testing"

	"golang.org/x/text/language"

	"github.com/worldiety/gift/gifttest"
	"github.com/worldiety/gift/ui"
)

// TestThePickerSpeaksTheLanguageOfTheDevice shows a Save picker on a German
// device: its buttons, its title and the root of its path bar, and the size,
// the date and the name problems it writes. The language is process wide, so
// the test does not run in parallel.
func TestThePickerSpeaksTheLanguageOfTheDevice(t *testing.T) {
	ui.SetLanguage(nil, language.German)
	t.Cleanup(func() { ui.SetLanguage(nil, language.English) })

	var o outcome
	h := mountPicker(t, New(testFS(), o.pick, o.cancel).Mode(Save))
	h.Find(gifttest.ByText("Abbrechen")).AssertVisible()
	h.Find(gifttest.ByKey("title")).AssertText("Speichern")
	h.Find(gifttest.ByKey("crumb0")).AssertText("Dateien")
	h.Find(gifttest.ByText("Speichern unter")).AssertVisible()

	l, _ := listDir(testFS(), ".", rules{})
	if got := describe(find(t, l, "A.JPG")); got != "2,4 KB, 12. Aug. 2026" {
		t.Errorf("A.JPG is described as %q in German", got)
	}
	for n, want := range map[int64]string{1: "1 Byte", 5: "5 Bytes", 15_000_000: "15 MB"} {
		if got := formatSize(n); got != want {
			t.Errorf("formatSize(%d) = %q in German, want %q", n, got, want)
		}
	}
	if got := errNameDots.Error(); got != "„.“ und „..“ sind keine Namen" {
		t.Errorf("the name problem of %q is %q in German", "..", got)
	}
}
