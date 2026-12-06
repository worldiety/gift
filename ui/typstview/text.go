package typstview

import (
	"strings"

	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts of the editor are resources of package i18n, in [i18n.Default]
// under keys that begin with gift.typstview., in English and German. They
// speak the language of the device, [ui.SetLanguage], and a program adds a
// language or changes a text there, as for the texts of package ui. What
// Typst says of an error in a document it says in English.

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.typstview."+key), i18n.Values{language.English: en, language.German: de})
}

func vstr(key, en, de string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("gift.typstview."+key), i18n.Values{language.English: en, language.German: de})
}

func qstr(key string, en, de i18n.Quantities) i18n.QStrHnd {
	return i18n.MustQuantityString(i18n.Key("gift.typstview."+key), i18n.QValues{language.English: en, language.German: de})
}

// The toolbar: the tools, what a screen reader says for them, and the
// status at its end.
var (
	txtStrong       = str("strong", "Strong", "Fett")
	txtEmphasis     = str("emphasis", "Emphasis", "Kursiv")
	txtH1           = str("heading1.short", "H1", "H1")
	txtH2           = str("heading2.short", "H2", "H2")
	txtHeading1     = str("heading1", "Heading 1", "Überschrift 1")
	txtHeading2     = str("heading2", "Heading 2", "Überschrift 2")
	txtParagraph    = str("paragraph", "Paragraph", "Absatz")
	txtBulletedList = str("list.bulleted", "Bulleted list", "Aufzählung")
	txtNumberedList = str("list.numbered", "Numbered list", "Nummerierte Liste")
	txtInsertTable  = str("insert-table", "Insert table", "Tabelle einfügen")
	txtSetting      = str("setting", "Setting…", "Wird gesetzt …")
	txtPages        = qstr("pages",
		i18n.Quantities{One: "1 page", Other: "{n} pages"},
		i18n.Quantities{One: "1 Seite", Other: "{n} Seiten"})
	txtLine = vstr("line", "Line {n}: {message}", "Zeile {n}: {message}")
	txtPage = vstr("page", "Page {n}", "Seite {n}")
)

// The table [Document.InsertTable] puts into the document: the headers of
// its columns and the text of its cells.
var (
	txtColumn = vstr("table.column", "Column {n}", "Spalte {n}")
	txtCell   = str("table.cell", "Text", "Text")
)

// tr is h in the language of the device.
func tr(h i18n.StrHnd) string { return h.Get(ui.Texts()) }

// markupText escapes in s what Typst would read as markup in a content
// block, for a translation that has it.
var markupText = strings.NewReplacer(`\`, `\\`, `#`, `\#`, `$`, `\$`, `*`, `\*`, `_`, `\_`, "`", "\\`",
	`@`, `\@`, `<`, `\<`, `>`, `\>`, `[`, `\[`, `]`, `\]`, `~`, `\~`, `/`, `\/`)
