package ui_test

import (
	"testing"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/gifttest"
	"github.com/worldiety/gift/ui"
)

// The languages of the on-screen keyboard: the default of the deployment, the
// hint of a visit and the user's own choice, and the accents of a long press.
// Like the tests in keyboard_test.go they assert on what ends up in the field.

// newLanguageKeyboard is [newKeyboard] with the languages of the keyboard put
// back to their defaults afterwards, which are process wide like the switch.
func newLanguageKeyboard(t *testing.T, l ui.KeyboardLanguages) *kbFixture {
	t.Helper()
	ui.SetKeyboardLanguages(nil, l)
	ui.ResetKeyboard(nil)
	t.Cleanup(func() {
		ui.SetKeyboardLanguages(nil, ui.KeyboardLanguages{})
		ui.ResetKeyboard(nil)
	})
	return newKeyboard(t, true)
}

// pick switches the layout through the language page, as a user does.
func (f *kbFixture) pick(t *testing.T, name string) {
	t.Helper()
	f.tap(t, "language")
	f.h.Frame()
	f.tap(t, name)
	f.h.Frame()
}

// putAway dismisses the keyboard and lets it slide out of sight.
func (f *kbFixture) putAway(t *testing.T) {
	t.Helper()
	f.tap(t, "dismiss")
	f.h.Advance(time.Second)
	if f.keyboardIsShowing() {
		t.Fatal("the keyboard did not go down")
	}
}

// press holds the key down, and slide moves the finger by dx from its centre.
func (f *kbFixture) keyCentre(t *testing.T, label string) (geom.Point, geom.Rect) {
	t.Helper()
	r, ok := ui.KeyRectForTest(label)
	if !ok {
		t.Fatalf("no key labelled %q on the page that is showing", label)
	}
	b := f.kb().Bounds()
	return geom.Pt(b.Min.X+r.Min.X+r.Width()/2, b.Min.Y+r.Min.Y+r.Height()/2), r
}

func TestTheDefaultLayoutIsGerman(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{})
	f.field().Focus()
	if got := ui.KeyboardLanguage(); got != "de" {
		t.Fatalf("the keyboard shows %q, want de", got)
	}
	if _, ok := ui.KeyRectForTest("Deutsch"); !ok {
		t.Error("the space bar does not name the layout while several are offered")
	}
	if _, ok := ui.KeyRectForTest("language"); !ok {
		t.Error("no language key while several layouts are offered")
	}
}

func TestOneOfferedLayoutHasNoLanguageKey(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{Default: "fr", Offer: []string{"fr"}})
	f.field().Focus()
	if _, ok := ui.KeyRectForTest("language"); ok {
		t.Error("a language key with nothing to switch to")
	}
	f.tapAll(t, "a", "z", "space", "w")
	if got := f.ed.Text(); got != "az w" {
		t.Fatalf("typed %q on the French layout, want %q", got, "az w")
	}
}

func TestTheLanguageKeySwitchesTheLayout(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{})
	f.field().Focus()
	f.tap(t, "language")
	f.h.Frame()
	for _, name := range []string{"Deutsch", "English", "Français", "Español", "Polski", "Română", "Русский"} {
		if _, ok := ui.KeyRectForTest(name); !ok {
			t.Errorf("the language page has no key for %s", name)
		}
	}
	f.tap(t, "Русский")
	f.h.Frame()
	if got := ui.KeyboardLanguage(); got != "ru" {
		t.Fatalf("after picking Русский the keyboard shows %q", got)
	}
	f.tapAll(t, "п", "р", "и", "shift", "В", "е", "т")
	if got := f.ed.Text(); got != "приВет" {
		t.Fatalf("typed %q, want %q", got, "приВет")
	}
	if _, ok := ui.KeyRectForTest("Русский"); !ok {
		t.Error("the space bar does not name the layout picked")
	}
}

func TestTheLanguagePageClosesWithoutAChoice(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{})
	f.field().Focus()
	f.tap(t, "language")
	f.h.Frame()
	f.tap(t, "language")
	f.h.Frame()
	if _, ok := ui.KeyRectForTest("q"); !ok {
		t.Fatal("the language key did not lead back to the letters")
	}
	f.tap(t, "language")
	f.h.Frame()
	f.tap(t, "ABC")
	f.h.Frame()
	if _, ok := ui.KeyRectForTest("q"); !ok || ui.KeyboardLanguage() != "de" {
		t.Fatal("ABC did not lead back to the letters of the same layout")
	}
}

func TestAHintChoosesTheLayout(t *testing.T) {
	for _, c := range []struct{ hint, want string }{
		{"fr-FR", "fr"},
		{"ru_RU.UTF-8", "ru"},
		{"uk", "ru"},
		{"de-CH", "de"},
		{"cs", "de"},
		{"ja", "en"},
	} {
		f := newLanguageKeyboard(t, ui.KeyboardLanguages{})
		ui.SetKeyboardHint(nil, c.hint)
		f.field().Focus()
		if got := ui.KeyboardLanguage(); got != c.want {
			t.Errorf("hint %q: the keyboard shows %q, want %q", c.hint, got, c.want)
		}
	}
}

func TestAHintOnlyChoosesAmongTheOfferedLayouts(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{Offer: []string{"de", "fr"}})
	ui.SetKeyboardHint(nil, "ru")
	f.field().Focus()
	if got := ui.KeyboardLanguage(); got != "de" {
		t.Fatalf("a hint for a layout that is not offered shows %q, want the default de", got)
	}
}

// With a hint, the layout the user picks lasts until the keyboard goes down:
// a name with letters of another language does not change the next field.
func TestWithAHintTheChoiceEndsWhenTheKeyboardGoesDown(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{})
	ui.SetKeyboardHint(f.h.App(), "fr")
	f.field().Focus()
	f.pick(t, "Polski")
	if got := ui.KeyboardLanguage(); got != "pl" {
		t.Fatalf("after picking Polski the keyboard shows %q", got)
	}
	f.putAway(t)
	f.field().Focus()
	if got := ui.KeyboardLanguage(); got != "fr" {
		t.Fatalf("the keyboard came back with %q, want the hint's fr", got)
	}
}

func TestWithoutAHintTheChoiceStaysUntilTheReset(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{})
	f.field().Focus()
	f.pick(t, "Español")
	f.putAway(t)
	f.field().Focus()
	if got := ui.KeyboardLanguage(); got != "es" {
		t.Fatalf("the keyboard came back with %q, want the user's es", got)
	}
	ui.ResetKeyboard(f.h.App())
	f.h.Frame()
	if got := ui.KeyboardLanguage(); got != "de" {
		t.Fatalf("after the reset the keyboard shows %q, want the default de", got)
	}
	if _, ok := ui.KeyRectForTest("ü"); !ok {
		t.Error("after the reset the keyboard up does not show the German letters")
	}
}

func TestANewHintEndsTheChoice(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{})
	f.field().Focus()
	f.pick(t, "Español")
	ui.SetKeyboardHint(f.h.App(), "ro")
	f.h.Frame()
	if got := ui.KeyboardLanguage(); got != "ro" {
		t.Fatalf("after a new hint the keyboard shows %q, want ro", got)
	}
}

func TestIdleResetForgetsTheChoice(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{IdleReset: time.Minute})
	f.field().Focus()
	f.pick(t, "English")
	f.putAway(t)

	f.field().Focus()
	if got := ui.KeyboardLanguage(); got != "en" {
		t.Fatalf("back within the minute the keyboard shows %q, want the user's en", got)
	}
	f.putAway(t)
	f.h.Advance(2 * time.Minute)
	f.field().Focus()
	if got := ui.KeyboardLanguage(); got != "de" {
		t.Fatalf("back after two idle minutes the keyboard shows %q, want the default de", got)
	}
}

// --- accents ---------------------------------------------------------------------

func TestAKeyWithAccentsTypesWhenTheFingerLifts(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{Default: "fr"})
	f.field().Focus()
	p, _ := f.keyCentre(t, "e")
	f.h.PressAt(p)
	if got := f.ed.Text(); got != "" {
		t.Fatalf("the press typed %q before the finger lifted", got)
	}
	f.h.ReleaseAt(p)
	if got := f.ed.Text(); got != "e" {
		t.Fatalf("a tap on e typed %q", got)
	}
}

func TestALongPressOffersTheAccents(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{Default: "fr"})
	f.field().Focus()

	// e offers e é è ê ë, in cells as wide as the key, the first over it.
	p, r := f.keyCentre(t, "e")
	f.h.PressAt(p)
	f.h.Advance(gift.LongPressDelay + 50*time.Millisecond)
	q := geom.Pt(p.X+2*max(r.Width(), 44*0.8), p.Y-r.Height())
	f.h.MoveTo(q)
	f.h.ReleaseAt(q)
	if got := f.ed.Text(); got != "è" {
		t.Fatalf("sliding to the third accent typed %q, want è", got)
	}

	// With shift the accents are capitals, and a long press that does not
	// move types the key itself.
	f.tap(t, "shift")
	p, _ = f.keyCentre(t, "C")
	f.h.PressAt(p)
	f.h.Advance(gift.LongPressDelay + 50*time.Millisecond)
	f.h.MoveTo(geom.Pt(p.X+44, p.Y-44))
	f.h.ReleaseAt(geom.Pt(p.X+44, p.Y-44))
	f.tap(t, "o")
	if got := f.ed.Text(); got != "èÇo" {
		t.Fatalf("typed %q, want %q", got, "èÇo")
	}
}

func TestALongPressOnAKeyWithoutAccentsRepeatsNothing(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{Default: "fr"})
	f.field().Focus()
	p, _ := f.keyCentre(t, "r")
	f.h.PressAt(p)
	f.h.Advance(gift.LongPressDelay + 50*time.Millisecond)
	f.h.ReleaseAt(p)
	if got := f.ed.Text(); got != "r" {
		t.Fatalf("a long press on r typed %q", got)
	}
}

func TestACancelledPressTypesNothing(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{Default: "fr"})
	f.field().Focus()
	p, _ := f.keyCentre(t, "a")
	f.h.PressAt(p)
	f.h.Advance(gift.LongPressDelay + 50*time.Millisecond)
	f.h.CancelPointer()
	if got := f.ed.Text(); got != "" {
		t.Fatalf("a cancelled press typed %q", got)
	}
	f.h.AssertFocus(gifttest.ByKey("field"))
}

func TestASpanishQuestionMarkOffersItsOpeningForm(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{Default: "es"})
	f.field().Focus()
	f.tap(t, "?123")
	p, r := f.keyCentre(t, "?")
	f.h.PressAt(p)
	f.h.Advance(gift.LongPressDelay + 50*time.Millisecond)
	q := geom.Pt(p.X+max(r.Width(), 44*0.8), p.Y-r.Height())
	f.h.MoveTo(q)
	f.h.ReleaseAt(q)
	if got := f.ed.Text(); got != "¿" {
		t.Fatalf("typed %q, want ¿", got)
	}
}

func TestAShownKeyboardWithAccentsAllocatesNothingPerFrame(t *testing.T) {
	f := newLanguageKeyboard(t, ui.KeyboardLanguages{Default: "fr"})
	f.field().Focus()
	f.h.Advance(time.Second)
	if n := testing.AllocsPerRun(20, f.h.Frame); n != 0 {
		t.Fatalf("a frame of a shown French keyboard allocates %v times", n)
	}
}
