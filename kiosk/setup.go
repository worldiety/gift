package kiosk

import (
	"slices"

	"golang.org/x/text/language"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
)

// Setup is what a device asks at its first start, as an iPad greets with
// "Hello" and asks for its language before anything else: a sequence of
// screens, after which the device starts into its home screen and does not
// ask again, until a factory reset empties [Config.DataDir].
type Setup struct {
	// Steps are the screens of the setup, in this order. Nil is the choice
	// of the language alone, [LanguageStep]; a program that asks more lists
	// its own steps, with LanguageStep among them where it wants that
	// choice.
	Steps []SetupStep
	// Off leaves the setup out: the device starts into its home screen at
	// once, in [Config.Language].
	Off bool
}

// SetupStep is a screen of the setup.
type SetupStep struct {
	// View builds the screen, the whole of it, over the wallpaper; next goes
	// on to the following step and ends the setup after the last one. A
	// step gets the language the steps before chose. [Kiosk.SetupScreen] is
	// the layout of the kiosk's own steps, for a program that wants its own
	// to look alike.
	View func(ctx *gift.Context, k *Kiosk, next func()) gift.View
}

// LanguageStep is the kiosk's choice of the language: the languages of
// [Config.Languages], each in its own name, the one in force ticked. A tap
// on one makes it the language of the device at once and goes on.
func LanguageStep() SetupStep {
	return SetupStep{View: func(ctx *gift.Context, k *Kiosk, next func()) gift.View {
		rows := make([]gift.View, 0, len(k.cfg.Languages))
		for _, t := range k.cfg.Languages {
			tag := t
			r := ui.Row(languageName(tag)).Key("kiosk.setup.language." + tag.String()).OnTap(func() {
				k.SetLanguage(tag)
				next()
			})
			if sameLanguage(tag, k.lang) {
				r = r.Accessory(ui.Icon(outline.Check).Size(18).Foreground(ui.ColorAccent))
			}
			rows = append(rows, r)
		}
		return k.SetupScreen(outline.Globe, k.tr(txtSetupHello), k.tr(txtSetupLanguage), section("", "", rows...), nil)
	}}
}

// SetupScreen is the layout of a step of the setup: a symbol in a tile, a
// title and a message under it, the content of the step, and a button at
// the foot that goes on, "Continue" in the language of the device. A nil
// next leaves the button out, for a step whose content goes on by itself,
// as the list of the languages does.
func (k *Kiosk) SetupScreen(sym ui.Symbol, title, message string, content gift.View, next func()) gift.View {
	kids := []gift.View{}
	if !sym.IsZero() {
		kids = append(kids, ui.ZStack(ui.Icon(sym).Size(36).Foreground(ui.RGB(255, 255, 255))).
			Align(geom.Center).Frame(64, 64).Background(tintBlue).CornerRadius(15))
	}
	kids = append(kids, ui.Text(title).FontSize(34).Font(bold()).Align(ui.AlignCenter).Key("kiosk.setup.title"))
	if message != "" {
		kids = append(kids, ui.Text(message).FontSize(17).Foreground(ui.ColorSecondaryLabel).Align(ui.AlignCenter))
	}
	body := ui.VStack(kids...).Gap(12).Align(geom.Center)
	column := []gift.View{body}
	if content != nil {
		column = append(column, content)
	}
	page := ui.VScroll(ui.VStack(column...).Gap(32).Align(geom.Alignment{X: 0.5, Y: 0}).
		PaddingInsets(geom.Insets{Top: 72, Left: 24, Right: 24, Bottom: 24})).Flex(1)
	foot := []gift.View{page}
	if next != nil {
		foot = append(foot, ui.Button(ui.Text(k.tr(txtContinue)), next).Variant(ui.ButtonProminent).
			ControlSize(ui.ControlLarge).Frame(320, geom.Unbounded()).Key("kiosk.setup.continue"))
	}
	return ui.VStack(foot...).Gap(16).Align(geom.Alignment{X: 0.5, Y: 0}).
		PaddingInsets(geom.Insets{Bottom: 40}).Frame(560, geom.Unbounded())
}

// setupSteps are the steps of the setup, the kiosk's own if the program
// lists none.
func (k *Kiosk) setupSteps() []SetupStep {
	if k.cfg.Setup.Steps != nil {
		return k.cfg.Setup.Steps
	}
	return []SetupStep{LanguageStep()}
}

// setupStep is the step the setup starts at: 0 on a device not set up,
// -1 on one that is or where the setup is off.
func (k *Kiosk) setupStep() int {
	if k.cfg.Setup.Off || k.store.setUp() || len(k.setupSteps()) == 0 {
		return -1
	}
	return 0
}

// setupView is the setup at step i: the step over the wallpaper, and a
// button back to the step before from the second on.
func (k *Kiosk) setupView(ctx *gift.Context, i int) gift.View {
	steps := k.setupSteps()
	next := func() {
		if i+1 < len(steps) {
			k.setup.Set(i + 1)
			return
		}
		// Where the end cannot be kept, on a full disk say, the setup is
		// done for this run and asks again at the next.
		_ = k.store.finishSetup()
		k.setup.Set(-1)
	}
	kids := []gift.View{
		fill{gift.Component("kiosk.wallpaper", k.wallpaper)},
		fill{ui.Box().Background(ui.Fade(ui.ColorBackground, 0.88))},
		fill{ui.ZStack(gift.Component("kiosk.setup."+string(rune('a'+i)), func(ctx *gift.Context) gift.View {
			return steps[i].View(ctx, k, next)
		})).Align(geom.Top)},
	}
	if i > 0 {
		kids = append(kids, ui.Button(ui.HStack(ui.Icon(outline.AngleLeft), ui.Text(k.tr(txtBack))).Gap(4).Align(geom.Center),
			func() { k.setup.Set(i - 1) }).Variant(ui.ButtonPlain).Key("kiosk.setup.back").
			PaddingInsets(geom.Insets{Left: 12, Right: 16, Top: 6, Bottom: 6}))
	}
	return ui.ZStack(kids...).Align(geom.TopLeading).Padding(0)
}

// SetLanguage makes tag the language of the device: it is kept in
// [Config.DataDir], and the kiosk, gift's own texts and the layout the
// on-screen keyboard starts with change to it at once; see
// [ui.SetLanguage]. Call it on the UI goroutine.
func (k *Kiosk) SetLanguage(tag language.Tag) {
	// Where it cannot be kept, it is the language of this run.
	_ = k.store.setLanguage(tag.String())
	// The installer speaks it too, while it brings the kiosk up to date.
	_ = system.SetKioskLanguage(k.cfg.Name, tag)
	k.applyLanguage(tag)
}

// applyLanguage puts tag in force without keeping it.
func (k *Kiosk) applyLanguage(tag language.Tag) {
	k.want, k.lang = tag, matchLanguage(tag)
	if b, ok := i18n.Default.MatchBundle(k.lang); ok {
		k.bundle = b
	}
	ui.SetLanguage(k.app, tag)
}

// Languages returns the languages the setup and the settings offer.
func (k *Kiosk) Languages() []language.Tag { return slices.Clone(k.cfg.Languages) }

// deviceLanguage is the language of the device: as it was chosen, else of
// the configuration, else of the system's locale, else the first offered.
func (k *Kiosk) deviceLanguage() language.Tag {
	if t, err := language.Parse(k.store.language()); err == nil && k.store.language() != "" {
		return t
	}
	want := k.cfg.Language
	if want == language.Und {
		want = ui.SystemLanguage()
	}
	if want == language.Und && len(k.cfg.Languages) > 0 {
		want = k.cfg.Languages[0]
	}
	return want
}

// sameLanguage reports whether a and b are the same language, de and de-DE
// alike.
func sameLanguage(a, b language.Tag) bool {
	ab, _ := a.Base()
	bb, _ := b.Base()
	return ab == bb
}

// languageNames are languages by their own names, as a list of languages
// shows them to someone who may not read the language in force.
var languageNames = map[string]string{
	"de": "Deutsch", "en": "English", "fr": "Français", "es": "Español", "it": "Italiano",
	"nl": "Nederlands", "pl": "Polski", "pt": "Português", "ro": "Română", "ru": "Русский",
	"tr": "Türkçe", "sv": "Svenska", "da": "Dansk", "nb": "Norsk", "fi": "Suomi", "cs": "Čeština",
	"uk": "Українська", "el": "Ελληνικά", "hu": "Magyar", "ja": "日本語", "zh": "中文",
}

// languageName is tag in its own name, or the tag where it is not known.
func languageName(tag language.Tag) string {
	b, _ := tag.Base()
	if n, ok := languageNames[b.String()]; ok {
		return n
	}
	return tag.String()
}
