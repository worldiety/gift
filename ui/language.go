package ui

import (
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts gift shows of its own — the buttons of the file picker, the
// names of the months, the captions of the on-screen keyboard, what a screen
// reader says for a control without a label — are resources of package
// i18n, in [i18n.Default] under keys that begin with "gift.", in English and
// German. A program adds a language or changes a text there before it shows
// a window:
//
//	b, _ := i18n.Default.AddLanguage(language.French)
//	b.Update(i18n.Message{Key: "gift.ui.cancel", Kind: i18n.MessageString, Value: "Annuler"})
//
// They speak the language of the device, [SetLanguage].

// SetLanguage sets the language of the device: the language gift's own texts
// speak, and the one the on-screen keyboard starts in unless
// [KeyboardLanguages.Default] names another. A tag gift has no texts in, French
// say, shows the texts in English and still gives the keyboard a French
// layout.
//
// It is the lasting choice of whoever set the device up, as the language of
// an iPad is; the kiosk keeps it in its settings and sets it at every start.
// The language of a visit is another thing: a program that lets a visitor
// choose one shows its own texts in it and hands it to the keyboard with
// [SetKeyboardHint], which ends with the visit, and the device keeps its
// language.
//
// Like [SetTheme] it is process wide and rebuilds app; with a nil app it
// belongs in main, before the App runs, and otherwise on the UI goroutine.
// Until it is called, gift speaks English, whatever the locale of the
// system: a program that wants that locale says so with
// SetLanguage(nil, SystemLanguage()).
func SetLanguage(app *gift.App, tag language.Tag) {
	b, ok := i18n.Default.MatchBundle(tag)
	if !ok {
		b = i18n.Default.MustMatchBundle(language.English)
	}
	deviceLanguage.Store(&languageState{tag: tag, texts: b})
	// The default layout follows the language, and the layout in memory
	// carries captions in the old one.
	kbLang.invalidate()
	kbLang.built = nil
	if app != nil {
		app.InvalidateAll()
	}
}

// Language returns the language of the device as [SetLanguage] was given it,
// or [language.Und] before it was called.
func Language() language.Tag {
	if s := deviceLanguage.Load(); s != nil {
		return s.tag
	}
	return language.Und
}

// Texts returns the bundle the texts of the device are looked up in: that of
// [Language], or English where gift has no texts in it. A program looks up
// its own texts, registered in [i18n.Default], in it as well:
//
//	txtWelcome.Get(ui.Texts())
func Texts() *i18n.Bundle {
	if s := deviceLanguage.Load(); s != nil {
		return s.texts
	}
	return english()
}

// SystemLanguage returns the language of the locale of the system, from
// LC_ALL, LC_MESSAGES or LANG as POSIX reads them, or [language.Und] where
// none names one.
func SystemLanguage() language.Tag {
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := os.Getenv(env)
		if v == "" || v == "C" || v == "POSIX" || strings.HasPrefix(v, "C.") {
			continue
		}
		v, _, _ = strings.Cut(v, ".")
		v, _, _ = strings.Cut(v, "@")
		if t, err := language.Parse(strings.ReplaceAll(v, "_", "-")); err == nil {
			return t
		}
	}
	return language.Und
}

type languageState struct {
	tag   language.Tag
	texts *i18n.Bundle
}

var deviceLanguage atomic.Pointer[languageState]

var englishTexts atomic.Pointer[i18n.Bundle]

func english() *i18n.Bundle {
	if b := englishTexts.Load(); b != nil {
		return b
	}
	b := i18n.Default.MustMatchBundle(language.English)
	englishTexts.Store(b)
	return b
}

// str registers a text of package ui in English and German.
func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.ui."+key), i18n.Values{language.English: en, language.German: de})
}

// vstr registers a text of package ui with variables in English and German.
func vstr(key, en, de string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("gift.ui."+key), i18n.Values{language.English: en, language.German: de})
}

// tr is h in the language of the device.
func tr(h i18n.StrHnd) string { return h.Get(Texts()) }

// trv is h with attrs in the language of the device.
func trv(h i18n.VarStrHnd, attrs ...i18n.Attr) string { return h.Get(Texts(), attrs...) }

// The texts of package ui.
var (
	txtSearch        = str("search", "Search", "Suchen")
	txtClear         = str("clear", "Clear", "Löschen")
	txtBack          = str("back", "Back", "Zurück")
	txtMenu          = str("menu", "Menu", "Menü")
	txtPageOf        = vstr("page-of", "page {n} of {count}", "Seite {n} von {count}")
	txtKeyboard      = str("keyboard", "on-screen keyboard", "Bildschirmtastatur")
	txtSpace         = str("keyboard.space", "space", "Leerzeichen")
	txtSymbols       = str("keyboard.symbols", "?123", "?123")
	txtLetters       = str("keyboard.letters", "ABC", "ABC")
	txtNextMonth     = str("calendar.next", "Next month", "Nächster Monat")
	txtPreviousMonth = str("calendar.previous", "Previous month", "Vorheriger Monat")
	txtMonthYear     = vstr("calendar.title", "{month} {year}", "{month} {year}")
	txtDay           = str("day", "Day", "Tag")
	txtMonth         = str("month", "Month", "Monat")
	txtYear          = str("year", "Year", "Jahr")
	txtHour          = str("hour", "Hour", "Stunde")
	txtMinute        = str("minute", "Minute", "Minute")
	txtDate          = str("date", "Date", "Datum")
	txtTime          = str("time", "Time", "Uhrzeit")
	txtRed           = str("color.red", "RED", "ROT")
	txtGreen         = str("color.green", "GREEN", "GRÜN")
	txtBlue          = str("color.blue", "BLUE", "BLAU")
	txtOpacity       = str("color.opacity", "OPACITY", "DECKKRAFT")
	txtGrid          = str("color.grid", "Grid", "Raster")
	txtSpectrum      = str("color.spectrum", "Spectrum", "Spektrum")
	txtSliders       = str("color.sliders", "Sliders", "Regler")
	txtHex           = str("color.hex", "Hex", "Hex")
	txtColour        = str("color", "Colour", "Farbe")
)

// The names of the months and the days, long and short, by time.Month - 1
// and time.Weekday.
var (
	txtMonths, txtMonthsShort     [12]i18n.StrHnd
	txtWeekdays, txtWeekdaysShort [7]i18n.StrHnd
)

func init() {
	months := [12][4]string{
		{"January", "Jan", "Januar", "Jan."}, {"February", "Feb", "Februar", "Feb."},
		{"March", "Mar", "März", "März"}, {"April", "Apr", "April", "Apr."},
		{"May", "May", "Mai", "Mai"}, {"June", "Jun", "Juni", "Juni"},
		{"July", "Jul", "Juli", "Juli"}, {"August", "Aug", "August", "Aug."},
		{"September", "Sep", "September", "Sept."}, {"October", "Oct", "Oktober", "Okt."},
		{"November", "Nov", "November", "Nov."}, {"December", "Dec", "Dezember", "Dez."},
	}
	for i, m := range months {
		key := "month." + strings.ToLower(m[1])
		txtMonths[i] = str(key, m[0], m[2])
		txtMonthsShort[i] = str(key+".short", m[1], m[3])
	}
	days := [7][4]string{
		{"Sunday", "SUN", "Sonntag", "SO"}, {"Monday", "MON", "Montag", "MO"},
		{"Tuesday", "TUE", "Dienstag", "DI"}, {"Wednesday", "WED", "Mittwoch", "MI"},
		{"Thursday", "THU", "Donnerstag", "DO"}, {"Friday", "FRI", "Freitag", "FR"},
		{"Saturday", "SAT", "Samstag", "SA"},
	}
	for i, d := range days {
		key := "weekday." + strings.ToLower(d[1])
		txtWeekdays[i] = str(key, d[0], d[2])
		txtWeekdaysShort[i] = str(key+".short", d[1], d[3])
	}
}

// MonthName returns the name of m in the language of the device, short as
// "Jan" or "Jan." if short is set.
func MonthName(m time.Month, short bool) string {
	if m < time.January || m > time.December {
		return ""
	}
	if short {
		return tr(txtMonthsShort[m-1])
	}
	return tr(txtMonths[m-1])
}

// WeekdayName returns the name of d in the language of the device, short as
// the column of a calendar has it, "MON" or "MO", if short is set.
func WeekdayName(d time.Weekday, short bool) string {
	if d < time.Sunday || d > time.Saturday {
		return ""
	}
	if short {
		return tr(txtWeekdaysShort[d])
	}
	return tr(txtWeekdays[d])
}

// localMonths is names, or the names of the months in the language of the
// device where names is unset.
func localMonths(names [12]string) [12]string {
	if names != ([12]string{}) {
		return names
	}
	for i := range names {
		names[i] = tr(txtMonths[i])
	}
	return names
}

// localWeekdays is names, or the short names of the days in the language of
// the device where names is unset.
func localWeekdays(names [7]string) [7]string {
	if names != ([7]string{}) {
		return names
	}
	for i := range names {
		names[i] = tr(txtWeekdaysShort[i])
	}
	return names
}
