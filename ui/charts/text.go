package charts

import (
	"strings"

	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts of a chart are resources of package i18n, in [i18n.Default]
// under keys that begin with gift.charts., in English and German. They speak
// the language of the device, [ui.SetLanguage], and a program adds a
// language or changes a text there, as for the texts of package ui. The
// names of the months on a time axis are those of package ui,
// [ui.MonthName].

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.charts."+key), i18n.Values{language.English: en, language.German: de})
}

func vstr(key, en, de string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("gift.charts."+key), i18n.Values{language.English: en, language.German: de})
}

// What a chart says of itself: its accessible name, its status and the
// name of a series without one.
var (
	txtChart     = str("chart", "Chart", "Diagramm")
	txtChartOf   = vstr("chart-of", "Chart of {names}", "Diagramm zu {names}")
	txtValue     = str("value", "Value", "Wert")
	txtResetZoom = str("reset-zoom", "Reset Zoom", "Zoom zurücksetzen")
	txtLoading   = str("loading", "Loading…", "Wird geladen …")
	txtNoData    = str("no-data", "No Data", "Keine Daten")
)

// How a chart writes numbers, shares and dates.
var (
	txtDecimalSeparator = str("decimal-separator", ".", ",")
	txtPercent          = vstr("percent", "{n} %", "{n} %")
	txtUnderOnePercent  = str("percent.under-one", "<1 %", "<1 %")
	txtDayMonth         = vstr("date.day-month", "{day} {month}", "{day}. {month}")
	txtDayMonthTime     = vstr("date.day-month-time", "{day} {month}, {time}", "{day}. {month}, {time}")
	txtDate             = vstr("date", "{day} {month} {year}", "{day}. {month} {year}")
	txtDateTime         = vstr("date-time", "{day} {month} {year}, {time}", "{day}. {month} {year}, {time}")
)

// tr is h in the language of the device.
func tr(h i18n.StrHnd) string { return h.Get(ui.Texts()) }

// localNumber is s, a number strconv wrote with a decimal point, with the
// decimal separator of the language of the device.
func localNumber(s string) string {
	if sep := tr(txtDecimalSeparator); sep != "." {
		return strings.Replace(s, ".", sep, 1)
	}
	return s
}

// percentText is n percent in the language of the device.
func percentText(n int) string { return txtPercent.Get(ui.Texts(), i18n.Int("n", n)) }
