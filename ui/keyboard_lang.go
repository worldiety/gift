package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/worldiety/gift"
	"golang.org/x/text/language"
)

// The languages of the on-screen keyboard.
//
// # Three answers to "which layout"
//
// A touch kiosk is used by one visitor after another. The deployment has a
// language, a visitor may choose another one at the start of a visit, and a
// visitor whose name has letters of a third language needs them for one
// field. The keyboard keeps those three answers apart, and the most specific
// one wins:
//
//   - the default, [KeyboardLanguages.Default]: the layout of the device,
//     set once in main, German unless set;
//   - the hint, [SetKeyboardHint]: the language of the visit, which the
//     application sets when the visitor chooses a language and takes back
//     with [ResetKeyboard] when the visit ends;
//   - the choice: the layout the visitor picked with the language key of the
//     keyboard itself.
//
// The application owns the first two and decides when a visit begins and
// ends, because only it knows. The keyboard owns the choice and its lifetime,
// because nothing outside it sees the choice being made: with a hint the
// choice lasts until the keyboard goes down, so that the next field starts in
// the language of the visit again; without one it stays until [ResetKeyboard],
// a new hint, or [KeyboardLanguages.IdleReset] of a keyboard nobody uses.
//
// # Only one layout in memory
//
// A layout is registered as a function, [RegisterKeyboardLayout], and built
// when it is shown. The keyboard keeps the one layout it shows and drops it
// when another takes its place, and the page that lists the languages is
// built when it opens and dropped when it closes. Registering a layout costs
// its tag, its name and a function.

// KeyboardLayout is the part of an on-screen keyboard layout that differs
// between languages: the letters and what a long press on them offers. The
// digit row, the symbol page, shift, space, backspace, enter and the keys of
// the bottom row are the same for every layout.
type KeyboardLayout struct {
	// Letters are the three rows of letters, in lower case, from the top:
	// "qwertzuiopü", "asdfghjklöä", "yxcvbnmß" for German. A row holds at
	// most twelve keys, and the third row has shift on its left and
	// backspace on its right. Shift gives the upper case of each letter; a
	// letter without one, such as ß, stays as it is.
	Letters [3]string

	// Accents are the characters a long press on a key offers, by the
	// character of the key: 'e': "éèêë". The key's own character comes first
	// in the row that opens above it, so a long press that ends without
	// moving types the key. A key on the symbol page can have accents too:
	// '?': "¿" for Spanish.
	Accents map[rune]string
}

// kbMaxLetters is the most keys a row of [KeyboardLayout.Letters] holds,
// which keeps every page inside [kbMaxKeys].
const kbMaxLetters = 12

// kbRegistered is one entry of the registry: what is known about a layout
// before it is built.
type kbRegistered struct {
	tag, name string
	build     func() KeyboardLayout
}

// kbRegistry holds the layouts in the order they were registered, which is
// the order the language key offers them unless [KeyboardLanguages.Offer]
// says otherwise.
var kbRegistry []kbRegistered

// RegisterKeyboardLayout makes a layout available to the on-screen keyboard
// under a BCP 47 language tag, such as "de", "fr" or "de-CH", with name, the
// name of the language in itself, which the keyboard shows on its space bar
// and on the page that lists the languages: "Deutsch", "Français".
//
// build is called when the keyboard shows the layout, not here, and the
// keyboard drops what it returned when it shows another layout. Registering
// the same tag again replaces the layout, so an application can replace one
// of gift's own.
//
// gift registers German (de), English (en), French (fr), Spanish (es),
// Polish (pl), Romanian (ro) and Russian (ru). Call it from an init function
// or from main, before the App runs.
func RegisterKeyboardLayout(tag, name string, build func() KeyboardLayout) {
	t := normTag(tag)
	if t == "" || name == "" || build == nil {
		panic(fmt.Sprintf("gift/ui: RegisterKeyboardLayout(%q, %q) needs a language tag, a name and a function", tag, name))
	}
	for i := range kbRegistry {
		if kbRegistry[i].tag == t {
			kbRegistry[i] = kbRegistered{tag: t, name: name, build: build}
			kbLang.invalidate()
			return
		}
	}
	kbRegistry = append(kbRegistry, kbRegistered{tag: t, name: name, build: build})
	kbLang.invalidate()
}

func init() {
	RegisterKeyboardLayout("de", "Deutsch", func() KeyboardLayout {
		return KeyboardLayout{
			Letters: [3]string{"qwertzuiopü", "asdfghjklöä", "yxcvbnmß"},
			Accents: map[rune]string{'a': "ä", 'o': "ö", 'u': "ü", 's': "ß"},
		}
	})
	RegisterKeyboardLayout("en", "English", func() KeyboardLayout {
		return KeyboardLayout{Letters: [3]string{"qwertyuiop", "asdfghjkl", "zxcvbnm"}}
	})
	RegisterKeyboardLayout("fr", "Français", func() KeyboardLayout {
		return KeyboardLayout{
			Letters: [3]string{"azertyuiop", "qsdfghjklm", "wxcvbn'"},
			Accents: map[rune]string{
				'a': "àâæ", 'c': "ç", 'e': "éèêë", 'i': "îï", 'o': "ôœ", 'u': "ùûü", 'y': "ÿ",
			},
		}
	})
	RegisterKeyboardLayout("es", "Español", func() KeyboardLayout {
		return KeyboardLayout{
			Letters: [3]string{"qwertyuiop", "asdfghjklñ", "zxcvbnm"},
			Accents: map[rune]string{
				'a': "á", 'e': "é", 'i': "í", 'o': "ó", 'u': "úü", 'n': "ñ", '?': "¿", '!': "¡",
			},
		}
	})
	RegisterKeyboardLayout("pl", "Polski", func() KeyboardLayout {
		return KeyboardLayout{
			Letters: [3]string{"qwertyuiop", "asdfghjkl", "zxcvbnm"},
			Accents: map[rune]string{
				'a': "ą", 'c': "ć", 'e': "ę", 'l': "ł", 'n': "ń", 'o': "ó", 's': "ś", 'z': "żź",
			},
		}
	})
	RegisterKeyboardLayout("ro", "Română", func() KeyboardLayout {
		return KeyboardLayout{
			Letters: [3]string{"qwertyuiop", "asdfghjkl", "zxcvbnm"},
			Accents: map[rune]string{'a': "ăâ", 'i': "î", 's': "ș", 't': "ț"},
		}
	})
	RegisterKeyboardLayout("ru", "Русский", func() KeyboardLayout {
		return KeyboardLayout{
			Letters: [3]string{"йцукенгшщзх", "фывапролджэ", "ячсмитьбю"},
			Accents: map[rune]string{'е': "ё", 'ь': "ъ"},
		}
	})
}

// KeyboardLanguages is the deployment's choice of layouts for the on-screen
// keyboard; see [SetKeyboardLanguages].
type KeyboardLanguages struct {
	// Default is the language of the layout the keyboard shows when neither
	// a hint nor the user says otherwise, as a BCP 47 tag or a locale such
	// as "de_DE.UTF-8". The layout that fits it best is used, see
	// [SetKeyboardHint]. Empty is the language of the device, [Language],
	// and German where none was set.
	Default string

	// Offer lists the layouts the language key offers, by tag and in this
	// order. Nil offers every registered layout; a single layout leaves the
	// language key out. A hint only chooses among these.
	Offer []string

	// IdleReset forgets the layout the user picked when the keyboard comes
	// up after this long unused, so that the next visitor finds the default
	// or the hint. Zero keeps the choice until [ResetKeyboard] or a new hint.
	// With a hint it hardly matters: the choice ends when the keyboard goes
	// down.
	IdleReset time.Duration
}

// SetKeyboardLanguages sets the layouts of the on-screen keyboard for the
// whole process and rebuilds app. Like [SetOnScreenKeyboard] it belongs in
// main, where app is nil; with an app it is called on the UI goroutine.
func SetKeyboardLanguages(app *gift.App, l KeyboardLanguages) {
	l.Offer = append([]string(nil), l.Offer...)
	for i, t := range l.Offer {
		l.Offer[i] = normTag(t)
	}
	kbLang.cfg = l
	kbLang.invalidate()
	kbLang.changed(app)
}

// SetKeyboardHint sets the language a visit is in, as a BCP 47 tag or a
// locale such as "fr-CA" or "pt_BR.UTF-8", typically when the visitor chooses
// the language of the application. Every text field then starts with the
// layout that fits it best:
//
//   - a layout registered for exactly that tag,
//   - else one of the same language, so "de-AT" gets "de",
//   - else one for the script and the keyboards of its countries: the Cyrillic
//     languages get Russian, the languages of central Europe that type on
//     QWERTZ get German,
//   - else English, and without English the default.
//
// Only the layouts of [KeyboardLanguages.Offer] are considered. The user may
// switch to another layout with the language key; that lasts until the
// keyboard goes down. A new hint drops that choice, and "" removes the hint,
// as [ResetKeyboard] does at the end of a visit. Call it on the UI goroutine,
// or with a nil app before the App runs.
func SetKeyboardHint(app *gift.App, locale string) {
	kbLang.hint = locale
	kbLang.choice = ""
	kbLang.invalidate()
	kbLang.changed(app)
}

// ResetKeyboard returns the on-screen keyboard to its default: it removes the
// hint and forgets the layout the user picked. An application calls it when a
// visit ends, at the end of its process or after its own timeout. Call it on
// the UI goroutine.
func ResetKeyboard(app *gift.App) {
	kbLang.hint = ""
	kbLang.choice = ""
	kbLang.invalidate()
	kbLang.changed(app)
}

// KeyboardLanguage returns the tag of the layout the on-screen keyboard shows,
// or would show if it were up: the user's choice, else the hint's, else the
// default's.
func KeyboardLanguage() string { return kbLang.tag() }

// keyboardLanguage is the state of the three answers, process wide for the
// reason [kbState] is: there is one keyboard. It is read and written on the UI
// goroutine only, like [kbState].
type keyboardLanguage struct {
	cfg KeyboardLanguages

	// hint is the locale [SetKeyboardHint] was given, as given.
	hint string
	// choice is the tag the user picked with the language key, or "".
	choice string

	// The resolved answers, computed on the first use after a change, so
	// that a layout pass that finds them current allocates nothing.
	resolved           bool
	offer              []kbRegistered
	defaultTag, hintAt string

	// usedAt is when the keyboard was last on the screen or pressed, and
	// reopened says that it has just come up from being away; see
	// [keyboardLanguage.current].
	usedAt   time.Duration
	used     bool
	reopened bool

	// built is the one layout in memory.
	built *kbLayout
}

var kbLang keyboardLanguage

// invalidate drops the resolved answers. The built layout stays until the
// next use decides whether it is still the right one.
func (l *keyboardLanguage) invalidate() { l.resolved = false }

// changed shows a change: the keyboard drops a language page it may be
// showing, and app rebuilds.
func (l *keyboardLanguage) changed(app *gift.App) {
	kbState.page, kbState.langs, kbState.shift = kbPageLetters, nil, false
	kbState.popup = kbPopup{}
	if app != nil {
		app.Invalidate()
	}
}

func (l *keyboardLanguage) resolve() {
	if l.resolved {
		return
	}
	l.resolved = true
	l.offer = l.offer[:0]
	if l.cfg.Offer == nil {
		l.offer = append(l.offer, kbRegistry...)
	} else {
		for _, t := range l.cfg.Offer {
			if r, ok := kbLookup(t); ok {
				l.offer = append(l.offer, r)
			}
		}
	}
	all := make([]string, len(kbRegistry))
	for i := range kbRegistry {
		all[i] = kbRegistry[i].tag
	}
	def := l.cfg.Default
	if def == "" && Language() != language.Und {
		def = Language().String()
	}
	if def == "" {
		l.defaultTag = "de"
		if _, ok := kbLookup("de"); !ok && len(all) > 0 {
			l.defaultTag = all[0]
		}
	} else if l.defaultTag = matchLayout(def, all); l.defaultTag == "" && len(all) > 0 {
		l.defaultTag = all[0]
	}
	offered := make([]string, len(l.offer))
	for i := range l.offer {
		offered[i] = l.offer[i].tag
	}
	l.hintAt = ""
	if l.hint != "" {
		l.hintAt = matchLayout(l.hint, offered)
	}
	if l.choice != "" {
		if _, ok := kbLookup(l.choice); !ok {
			l.choice = ""
		}
	}
}

// base is the layout without the user's choice: the hint's, else the
// default's.
func (l *keyboardLanguage) base() string {
	l.resolve()
	if l.hintAt != "" {
		return l.hintAt
	}
	return l.defaultTag
}

func (l *keyboardLanguage) tag() string {
	if l.choice != "" {
		return l.choice
	}
	return l.base()
}

// offered returns the layouts the language key offers.
func (l *keyboardLanguage) offered() []kbRegistered {
	l.resolve()
	return l.offer
}

// choose records the layout the user picked. Picking the layout the keyboard
// would show anyway is no choice, so that it does not outlive the hint it
// agrees with.
func (l *keyboardLanguage) choose(tag string) {
	if tag == l.base() {
		l.choice = ""
		return
	}
	l.choice = tag
}

// reopen is told that the keyboard comes up after it was away: with a hint
// the user's choice ends here, and the next layout pass checks
// [KeyboardLanguages.IdleReset].
func (l *keyboardLanguage) reopen() {
	if l.hint != "" {
		l.choice = ""
	}
	l.reopened = true
}

// touch records that the keyboard is in use at now.
func (l *keyboardLanguage) touch(now time.Duration) { l.usedAt, l.used = now, true }

// current returns the layout to show at now, building it if it is not the
// one in memory.
func (l *keyboardLanguage) current(now time.Duration) *kbLayout {
	if l.reopened {
		l.reopened = false
		if d := l.cfg.IdleReset; d > 0 && l.used && now-l.usedAt >= d {
			l.choice = ""
		}
	}
	l.touch(now)
	return l.layout()
}

// layout returns the layout to show, building it when the one in memory is
// another or was built for another number of offered layouts.
func (l *keyboardLanguage) layout() *kbLayout {
	t := l.tag()
	multi := len(l.offered()) > 1
	if b := l.built; b != nil && b.tag == t && b.multi == multi {
		return b
	}
	r, ok := kbLookup(t)
	if !ok {
		r = kbRegistered{tag: t, name: t, build: func() KeyboardLayout { return KeyboardLayout{} }}
	}
	l.built = buildLayout(r, multi)
	return l.built
}

func kbLookup(tag string) (kbRegistered, bool) {
	for i := range kbRegistry {
		if kbRegistry[i].tag == tag {
			return kbRegistry[i], true
		}
	}
	return kbRegistered{}, false
}

// --- matching -------------------------------------------------------------------

// normTag brings a BCP 47 tag or a POSIX locale into one spelling: "de_DE.UTF-8"
// and "DE-de" are both "de-DE", "sr-latn" is "sr-Latn". It does not validate.
func normTag(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, ".@"); i >= 0 {
		s = s[:i]
	}
	if s == "" || s == "C" || s == "POSIX" {
		return ""
	}
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' })
	for i, p := range parts {
		switch {
		case i == 0:
			parts[i] = strings.ToLower(p)
		case len(p) == 2:
			parts[i] = strings.ToUpper(p)
		case len(p) == 4:
			parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		default:
			parts[i] = strings.ToLower(p)
		}
	}
	return strings.Join(parts, "-")
}

// kbAffinity is the layout of the keyboards a language without a layout of
// its own types on: the Cyrillic languages on a Russian one, the languages of
// central Europe on a German QWERTZ one.
var kbAffinity = map[string]string{
	"uk": "ru", "be": "ru", "bg": "ru", "mk": "ru", "sr": "ru", "kk": "ru", "ky": "ru",
	"tg": "ru", "mn": "ru", "tt": "ru", "ba": "ru", "cv": "ru",
	"cs": "de", "sk": "de", "hu": "de", "sl": "de", "hr": "de", "bs": "de", "sq": "de",
	"lb": "de", "gsw": "de", "rm": "de",
}

// matchLayout returns the tag among cands that fits locale best, as
// [SetKeyboardHint] describes, or "" when cands has nothing for it, not even
// English.
func matchLayout(locale string, cands []string) string {
	t := normTag(locale)
	if t == "" {
		return ""
	}
	for _, c := range cands {
		if c == t {
			return c
		}
	}
	lang, rest, _ := strings.Cut(t, "-")
	if c := firstOfLanguage(lang, cands); c != "" {
		return c
	}
	alt := kbAffinity[lang]
	if lang == "sr" && strings.Contains("-"+rest+"-", "-Latn-") {
		// Serbian in Latin script types on the QWERTZ of its neighbours.
		alt = "de"
	}
	if c := firstOfLanguage(alt, cands); alt != "" && c != "" {
		return c
	}
	return firstOfLanguage("en", cands)
}

// firstOfLanguage returns the first of cands whose language is lang.
func firstOfLanguage(lang string, cands []string) string {
	for _, c := range cands {
		if l, _, _ := strings.Cut(c, "-"); l == lang {
			return c
		}
	}
	return ""
}

// --- building ---------------------------------------------------------------------

// kbLayout is a layout built for the screen: its pages, row for row, and the
// accents by the character of a key, in both cases.
type kbLayout struct {
	tag, name string
	// multi says that the language key is there, which changes the bottom row.
	multi                 bool
	lower, upper, symbols kbPage
	accents               map[rune][]kbOption
}

// kbOption is one character of the row a long press opens.
type kbOption struct {
	r     rune
	label string
}

// buildLayout builds the layout r for the screen.
func buildLayout(r kbRegistered, multi bool) *kbLayout {
	spec := r.build()
	var rows [3][]rune
	for i, s := range spec.Letters {
		rows[i] = []rune(s)
		if len(rows[i]) > kbMaxLetters {
			panic(fmt.Sprintf("gift/ui: the keyboard layout %q has %d keys in row %d; a row holds at most %d",
				r.tag, len(rows[i]), i+1, kbMaxLetters))
		}
	}
	l := &kbLayout{tag: r.tag, name: r.name, multi: multi}

	// Shift and backspace take what the third row leaves of the width of the
	// widest, so its letters are as wide as those above them.
	widest := max(len(rows[0]), len(rows[1]))
	side := max(float32(1), float32(widest-len(rows[2]))/2)
	units := max(float32(widest), 2*side+float32(len(rows[2])))
	letters := func(upper bool, page string) kbPage {
		row := func(rs []rune) []kbKey {
			out := make([]kbKey, 0, len(rs)+2)
			for _, c := range rs {
				if upper {
					c = unicode.ToUpper(c)
				}
				out = append(out, kbKey{label: string(c), r: c, w: 1})
			}
			return out
		}
		third := append([]kbKey{{label: "⇧", id: "shift", cmd: kbShift, w: side}}, row(rows[2])...)
		third = append(third, kbKey{label: "⌫", id: "backspace", key: gift.KeyBackspace, cmd: kbKeyCode, w: side})
		return kbPage{
			rows:  [kbRows][]kbKey{kbDigits, row(rows[0]), row(rows[1]), third, kbBottom(page, multi, r.name)},
			fill:  [kbRows]bool{true, false, false, false, true},
			units: units,
		}
	}
	l.lower = letters(false, tr(txtSymbols))
	l.upper = letters(true, tr(txtSymbols))
	l.symbols = kbPage{
		rows:  [kbRows][]kbKey{kbSymbolRows[0], kbSymbolRows[1], kbSymbolRows[2], kbSymbolRows[3], kbBottom(tr(txtLetters), multi, r.name)},
		fill:  [kbRows]bool{true, true, true, true, true},
		units: 0,
	}

	if len(spec.Accents) > 0 {
		l.accents = make(map[rune][]kbOption, 2*len(spec.Accents))
		for k, v := range spec.Accents {
			add := func(k rune, v string) {
				opts := make([]kbOption, 0, 1+utf8.RuneCountInString(v))
				opts = append(opts, kbOption{r: k, label: string(k)})
				for _, c := range v {
					opts = append(opts, kbOption{r: c, label: string(c)})
				}
				l.accents[k] = opts
			}
			add(k, v)
			if u := unicode.ToUpper(k); u != k {
				add(u, strings.Map(unicode.ToUpper, v))
			}
		}
	}
	return l
}

// buildLanguagePage builds the page that lists the offered layouts, in up to
// four rows above the bottom row of lay.
func buildLanguagePage(lay *kbLayout, offer []kbRegistered) (*kbPage, []string) {
	n := min(len(offer), 16)
	cols := 2
	switch {
	case n > 12:
		cols = 4
	case n > 8:
		cols = 3
	}
	p := &kbPage{fill: [kbRows]bool{4: true}, units: float32(cols)}
	tags := make([]string, n)
	for i := range n {
		r := i / cols
		p.rows[r] = append(p.rows[r], kbKey{label: offer[i].name, id: offer[i].tag, cmd: kbPick, arg: int16(i), w: 1})
		tags[i] = offer[i].tag
	}
	p.rows[kbRows-1] = lay.symbols.rows[kbRows-1]
	return p, tags
}

// kbDigits is the top row of the letter pages of every layout.
var kbDigits = kbChars("1234567890")

// kbSymbolRows are the symbol page of every layout, above its bottom row.
var kbSymbolRows = [kbRows - 1][]kbKey{
	kbChars("!\"§$%&/()="),
	kbChars("@€#~*+-_|\\^"),
	kbChars("'`´;:<>[]{}"),
	append(kbChars("£?°±«»¿¡…"), kbKey{label: "⌫", id: "backspace", key: gift.KeyBackspace, cmd: kbKeyCode, w: 1}),
}

// kbBottom is the bottom row of a page: the page switch labelled page, the
// language key when there is more than one layout, comma, space, full stop,
// enter and the key that puts the keyboard away. Its widths add up to ten
// with or without the language key, which takes a unit of the space bar.
func kbBottom(page string, multi bool, name string) []kbKey {
	row := make([]kbKey, 0, 7)
	row = append(row, kbKey{label: page, id: "page", cmd: kbFlip, w: 1.5})
	space, label := float32(3.5), tr(txtSpace)
	if multi {
		row = append(row, kbKey{id: "language", cmd: kbLanguage, w: 1})
		space, label = 2.5, name
	}
	return append(row,
		kbKey{label: ",", r: ',', w: 1},
		kbKey{label: label, id: "space", r: ' ', key: gift.KeySpace, cmd: kbKeyCode, w: space},
		kbKey{label: ".", r: '.', w: 1},
		kbKey{label: "↵", id: "enter", key: gift.KeyEnter, cmd: kbKeyCode, w: 1.5},
		// The dismiss key; see [kbDismiss]. It is the last key of the bottom
		// row, where a touch keyboard's "hide" affordance sits on both mobile
		// platforms, and it is the reason a kiosk user with no physical
		// keyboard can ever put this thing away: escape needs a keyboard, a
		// tap outside needs somewhere to tap that is not covered, and the
		// return key of a single line field is not a dismissal on any
		// platform.
		//
		// U+2304 DOWN ARROWHEAD is the glyph, which is the chevron Android
		// draws for the same key. It is present in the bundled Inter; a
		// caller who installs a font without it gets whatever that font draws
		// for a missing glyph, which is the same deal the shift, backspace and
		// return keys have always had.
		kbKey{label: "⌄", id: "dismiss", cmd: kbDismiss, w: 1.5},
	)
}
