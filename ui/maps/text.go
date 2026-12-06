package maps

import (
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts of a map are resources of package i18n, in [i18n.Default] under
// keys that begin with gift.maps., in English and German. They speak the
// language of the device, [ui.SetLanguage], and a program adds a language or
// changes a text there, as for the texts of package ui. An attribution is
// the provider's and is shown as it gives it.

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.maps."+key), i18n.Values{language.English: en, language.German: de})
}

// txtMap is what a screen reader says for a map without a label of its own.
var txtMap = str("map", "Map", "Karte")

// tr is h in the language of the device.
func tr(h i18n.StrHnd) string { return h.Get(ui.Texts()) }
