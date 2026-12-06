package ui_test

import (
	"testing"
	"time"

	"golang.org/x/text/language"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/gifttest"
	"github.com/worldiety/gift/ui"
)

// german switches the device to German for the test.
func german(t *testing.T) {
	t.Helper()
	ui.SetLanguage(nil, language.German)
	t.Cleanup(func() { ui.SetLanguage(nil, language.English) })
}

// gift's own texts speak the language of the device: the month in the head
// of a calendar, the placeholder of a search field.
func TestTheTextsOfGiftSpeakTheLanguageOfTheDevice(t *testing.T) {
	german(t)
	h := gifttest.New(t, gifttest.Options{
		Theme: ui.LightTheme(), Font: loadTestFont(t), Size: geom.Sz(420, 520),
		Root: func(ctx *gift.Context) gift.View {
			return ui.VStack(
				ui.Calendar().Value(ui.DateOf(2026, time.March, 14)),
				ui.SearchField(ui.Editor(ctx, "q", "")).Key("search"),
			)
		},
	})
	h.Settle()
	if got := h.Find(gifttest.ByKey("calendar-title")).Text(); got != "März 2026" {
		t.Errorf("the calendar shows %q, want März 2026", got)
	}
	if h.Find(gifttest.ByText("Suchen")).IsZero() {
		t.Error("the search field has no placeholder Suchen")
	}
	if got := ui.MonthName(time.March, true); got != "März" {
		t.Errorf("MonthName(March, short) = %q", got)
	}
}

// A device in a language gift has no texts in speaks English and still
// types in its own layout.
func TestALanguageWithoutTextsKeepsItsKeyboard(t *testing.T) {
	ui.SetLanguage(nil, language.French)
	t.Cleanup(func() {
		ui.SetLanguage(nil, language.English)
		ui.SetKeyboardLanguages(nil, ui.KeyboardLanguages{})
	})
	ui.SetKeyboardLanguages(nil, ui.KeyboardLanguages{})
	if got := ui.KeyboardLanguage(); got != "fr" {
		t.Errorf("the keyboard of a French device is %q", got)
	}
	if got := ui.MonthName(time.May, false); got != "May" {
		t.Errorf("a French device names May %q, want the English name", got)
	}
}
