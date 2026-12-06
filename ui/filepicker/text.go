package filepicker

import (
	"strconv"
	"time"

	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts of the picker are resources of package i18n, in [i18n.Default]
// under keys that begin with gift.filepicker., in English and German. They
// speak the language of the device, [ui.SetLanguage], and are looked up on
// every build, so that a change of the language reaches the next one. A
// program adds a language, or changes a text, there, before it shows a
// picker:
//
//	b, _ := i18n.Default.AddLanguage(language.French)
//	b.Update(i18n.Message{Key: "gift.filepicker.cancel", Kind: i18n.MessageString, Value: "Annuler"})

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.filepicker."+key), i18n.Values{language.English: en, language.German: de})
}

func vstr(key, en, de string, opts ...i18n.Option) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("gift.filepicker."+key), i18n.Values{language.English: en, language.German: de}, opts...)
}

func qstr(key string, en, de i18n.Quantities) i18n.QStrHnd {
	return i18n.MustQuantityString(i18n.Key("gift.filepicker."+key), i18n.QValues{language.English: en, language.German: de})
}

// tr is h in the language of the device.
func tr(h i18n.StrHnd) string { return h.Get(ui.Texts()) }

// trv is h with attrs in the language of the device.
func trv(h i18n.VarStrHnd, attrs ...i18n.Attr) string { return h.Get(ui.Texts(), attrs...) }

// A text that names a file or a folder has two variables: name, the name as
// it is, for a language that sets it in quotation marks of its own, and
// quoted, the name in Go's double quotes with what cannot be shown escaped,
// which is how the English texts have always shown it.
var (
	hintName   = i18n.LocalizationVarHint("name", "the name of the file or folder, as it is")
	hintQuoted = i18n.LocalizationVarHint("quoted", `the name in straight double quotes, with " and \ escaped`)
)

// named is the attributes of a text that names the file or folder name.
func named(name string) []i18n.Attr {
	return []i18n.Attr{i18n.String("name", name), i18n.String("quoted", strconv.Quote(name))}
}

// The header, the path bar, the filter and the list.
var (
	txtCancel          = str("cancel", "Cancel", "Abbrechen")
	txtTitleOpen       = str("title.open", "Open", "Öffnen")
	txtTitleDirectory  = str("title.directory", "Choose a folder", "Ordner auswählen")
	txtTitleSave       = str("title.save", "Save", "Speichern")
	txtActionOpen      = str("action.open", "Open", "Öffnen")
	txtActionOpenCount = vstr("action.open.count", "Open ({n})", "Öffnen ({n})",
		i18n.LocalizationVarHint("n", "how many files are selected"))
	txtActionDirectory = str("action.directory", "Choose", "Auswählen")
	txtActionSave      = str("action.save", "Save", "Speichern")
	txtRoot            = str("root", "Files", "Dateien")
	txtUp              = str("up", "Up", "Nach oben")
	txtFilter          = str("filter", "Filter", "Filtern")
	txtList            = str("list", "Files", "Dateien")
	txtEmpty           = str("empty", "This folder is empty.", "Dieser Ordner ist leer.")
	txtNoMatch         = str("empty.filtered", "Nothing here matches the filter.", "Nichts hier passt zum Filter.")
)

// A directory that cannot be read, said above the list.
var (
	txtNoPermission = vstr("error.permission", "No permission to open {quoted}.",
		"Keine Berechtigung, „{name}“ zu öffnen.", hintName, hintQuoted)
	txtNotExist = vstr("error.not-exist", "{quoted} does not exist.",
		"„{name}“ existiert nicht.", hintName, hintQuoted)
	txtCannotOpen = vstr("error.other", "{quoted} cannot be opened.",
		"„{name}“ kann nicht geöffnet werden.", hintName, hintQuoted)
)

// Save mode: the name field, what is wrong with a name, and the alert that
// asks before a file is replaced.
var (
	txtSaveAs       = str("save-as", "Save as", "Speichern unter")
	txtName         = str("name", "Name", "Name")
	txtNameEmpty    = str("name.empty", "a name is needed", "ein Name fehlt")
	txtNameSlash    = str("name.slash", "a name cannot contain /", "ein Name darf kein / enthalten")
	txtNameDots     = str("name.dots", `"." and ".." are not names`, "„.“ und „..“ sind keine Namen")
	txtNameInvalid  = str("name.invalid", "that is not a valid name", "das ist kein gültiger Name")
	txtNameIsFolder = str("name.folder", "a folder of that name exists", "es gibt schon einen Ordner mit diesem Namen")

	txtReplaceTitle  = vstr("replace.title", "Replace {quoted}?", "„{name}“ ersetzen?", hintName, hintQuoted)
	txtReplaceDetail = str("replace.detail", "A file with that name exists in this folder. Saving replaces it.",
		"In diesem Ordner gibt es schon eine Datei mit diesem Namen. Beim Speichern wird sie ersetzt.")
	txtReplace = str("replace", "Replace", "Ersetzen")
)

// The subtitle of a row: its size and date, or why it cannot be read.
var (
	txtUnreadable = str("unreadable", "cannot be read", "kann nicht gelesen werden")
	txtDate       = vstr("date", "{day} {month} {year}", "{day}. {month} {year}",
		i18n.LocalizationVarHint("day", "the day of the month, 1 to 31"),
		i18n.LocalizationVarHint("month", "the short name of the month, Jan or Jan."),
		i18n.LocalizationVarHint("year", "the year, 2026"))
	txtBytes = qstr("size.bytes",
		i18n.Quantities{One: "{n} byte", Other: "{n} bytes"},
		i18n.Quantities{One: "{n} Byte", Other: "{n} Bytes"})
	// txtUnits are the decimal units of a size, by power of 1000 less one.
	txtUnits = [...]i18n.VarStrHnd{
		vstr("size.kb", "{n} KB", "{n} KB"),
		vstr("size.mb", "{n} MB", "{n} MB"),
		vstr("size.gb", "{n} GB", "{n} GB"),
		vstr("size.tb", "{n} TB", "{n} TB"),
		vstr("size.pb", "{n} PB", "{n} PB"),
	}
)

// formatDate is t as the subtitle of a row shows it: "12 Aug 2026", or
// "12. Aug. 2026" in German.
func formatDate(t time.Time) string {
	return trv(txtDate,
		i18n.Int("day", t.Day()),
		i18n.String("month", ui.MonthName(t.Month(), true)),
		i18n.String("year", t.Format("2006")))
}
