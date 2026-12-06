package dwd

import (
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The attribution is a resource of package i18n, in [i18n.Default] under the
// key gift.weather.dwd.attribution, in English and German; a program adds a
// language or changes it there. In every language it names the source as
// the licence asks, Deutscher Wetterdienst, untranslated.

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.weather.dwd."+key), i18n.Values{language.English: en, language.German: de})
}

// txtAttribution is the notice the licence of the open data asks for.
var txtAttribution = str("attribution", "Data: Deutscher Wetterdienst", "Datenbasis: Deutscher Wetterdienst")
