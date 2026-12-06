package filedialog

import (
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts the dialog hands the system — its title, the label of its
// primary button and the name of its filter, where the application set none
// — are resources of package i18n, in [i18n.Default] under keys that begin
// with gift.filedialog., in English and German. They speak the language of
// the device, [ui.SetLanguage], as it is when the dialog is opened. The rest
// of the dialog, its Cancel button and its sidebar, is the system's and
// speaks the language of the system.
//
// A program adds a language, or changes a text, in i18n.Default before it
// opens a dialog:
//
//	b, _ := i18n.Default.AddLanguage(language.French)
//	b.Update(i18n.Message{Key: "gift.filedialog.accept.open", Kind: i18n.MessageString, Value: "Ouvrir"})

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.filedialog."+key), i18n.Values{language.English: en, language.German: de})
}

// tr is h in the language of the device.
func tr(h i18n.StrHnd) string { return h.Get(ui.Texts()) }

var (
	txtTitleOpen       = str("title.open", "Open", "Öffnen")
	txtTitleDirectory  = str("title.directory", "Choose a folder", "Ordner auswählen")
	txtTitleSave       = str("title.save", "Save", "Speichern")
	txtAcceptOpen      = str("accept.open", "Open", "Öffnen")
	txtAcceptDirectory = str("accept.directory", "Choose", "Auswählen")
	txtAcceptSave      = str("accept.save", "Save", "Speichern")
	txtSupportedFiles  = str("filter", "Supported files", "Unterstützte Dateien")
)
