package imageviewer

import (
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts of the viewer are resources of package i18n, in [i18n.Default]
// under keys that begin with gift.imageviewer., in English and German. They
// speak the language of the device, [ui.SetLanguage], and a program adds a
// language or changes a text there, as for the texts of package ui.

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.imageviewer."+key), i18n.Values{language.English: en, language.German: de})
}

// What a screen reader says for the viewer, its buttons and a picture
// without a label of its own.
var (
	txtViewer   = str("viewer", "Picture viewer", "Bildbetrachter")
	txtClose    = str("close", "Close", "Schließen")
	txtPrevious = str("previous", "Previous picture", "Vorheriges Bild")
	txtNext     = str("next", "Next picture", "Nächstes Bild")
	txtPicture  = str("picture", "Picture", "Bild")
)

// tr is h in the language of the device.
func tr(h i18n.StrHnd) string { return h.Get(ui.Texts()) }
