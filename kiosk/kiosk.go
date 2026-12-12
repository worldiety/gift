package kiosk

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/worldiety/i18n"
	"golang.org/x/text/language"

	"github.com/worldiety/gift"
	backend "github.com/worldiety/gift/backend/ebiten"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/ui"
)

// Config configures a kiosk.
type Config struct {
	// Name identifies the kiosk: the program becomes /usr/local/bin/<Name>,
	// its unit <Name>-kiosk.service, its data /var/lib/<Name>. Lower case
	// letters, digits and hyphens, starting with a letter.
	Name string
	// Title is the name of the device as the settings show it, Name if
	// empty, and Version the version of the program.
	Title, Version string
	// Language is the language a new device speaks until its setup or its
	// settings choose one, and the one the setup offers first; the zero
	// value takes that of the locale of the system. What the device chose
	// is kept in DataDir and wins over it. The language is that of gift as
	// a whole, see [ui.SetLanguage]: the kiosk, gift's own texts and the
	// layout the on-screen keyboard starts with. See [Kiosk.Language] and
	// [Kiosk.Bundle] for the texts of the program.
	Language language.Tag
	// Languages are the languages the setup and the settings offer, in this
	// order; German and English if empty.
	Languages []language.Tag
	// Setup is what the device asks at its first start, before anything
	// else; see [Setup].
	Setup Setup

	// Home is the home screen: the program's own view on the wallpaper,
	// between the status bar and the dock, where iPadOS has its grid of
	// icons. Nil leaves the wallpaper bare.
	Home func(ctx *gift.Context, k *Kiosk) gift.View
	// Apps are the apps of the program, in the dock in this order, before
	// Settings. Each opens over the home screen and goes back into the dock
	// with the home bar.
	Apps []App
	// Wallpaper is what lies behind the home screen, a picture best: the
	// glass of the dock and of the program's cards blurs a picture once and
	// keeps it, and reads anything else back from the screen every frame.
	// Nil is a gradient in the colours of the appearance, drawn as a
	// picture.
	Wallpaper func(ctx *gift.Context, k *Kiosk) gift.View
	// Status adds the program's items to the status bar, before Wi-Fi.
	Status func(ctx *gift.Context, k *Kiosk) []StatusItem
	// Controls are the program's controls in Control Center, after those
	// of the system.
	Controls []Control
	// Pages are settings of the program, listed after those of the system.
	Pages []Page
	// Overlay is the program's own layer over the whole screen: above the
	// home screen, the apps and the status bar, below Control Center and
	// the PIN, in guided access too. It is where a program presents its
	// sheets and its messages, and it must let through what it does not
	// cover, as a ui.Modal with nothing presented does.
	Overlay func(ctx *gift.Context, k *Kiosk) gift.View
	// Root is called at the start of every build of the kiosk's root, with
	// its context: where a program makes the states that its home screen,
	// its apps and its overlay share, which then live as long as the kiosk.
	// It should not read them there, or every change rebuilds the kiosk.
	Root func(ctx *gift.Context, k *Kiosk)
	// Theme returns the program's theme for the appearance in force, dark
	// or not; nil takes the light or the dark theme of gift. The kiosk asks
	// again whenever the appearance or guided access changes, so a program
	// can follow [Kiosk.Appearance] and have a theme of its own for guided
	// access, see [Kiosk.GuidedApp].
	Theme func(k *Kiosk, dark bool) ui.Theme

	// System is the operating system; nil opens the one the program runs
	// on.
	System system.System

	// PIN, if set, is the PIN of the device as the program sets it; the
	// settings cannot change it. Without it the settings offer to set one.
	PIN string
	// Protect says what the PIN protects. With a PIN and nothing chosen it
	// protects the settings as a whole.
	Protect Area

	// Updates says which updates of the operating system the settings
	// offer. The program itself is installed and updated by
	// cmd/kiosk-installer, at every start of the device; the settings show
	// from where.
	Updates Updates

	// SizeClass fixes the layout of the settings; the zero value chooses by
	// the width of the window.
	SizeClass SizeClass
	// Width and Height are the size of the window on a desktop in logical
	// pixels, 1100 by 720 if zero; as the kiosk of its device the program
	// fills the screen.
	Width, Height int

	// DataDir is where the kiosk keeps its state: /var/lib/<Name> as root,
	// the user's configuration directory otherwise.
	DataDir string

	// Start is called by [Run] with the application before the window
	// opens: where a program connects what needs it, an image pipeline that
	// delivers into it say. Window adjusts the configuration of the window
	// before it opens, the program's own handler of every tick among it.
	Start  func(app *gift.App)
	Window func(c *backend.Config)
}

// Page is a page of settings of the program.
type Page struct {
	// Title names the page in the list, Icon and Tint draw its tile.
	Title string
	Icon  ui.Symbol
	Tint  ui.Color
	// Protected pages ask for the PIN when [AreaApp] is protected.
	Protected bool
	// View builds the page.
	View func(ctx *gift.Context, k *Kiosk) gift.View
}

// Area is a part of the settings the PIN can protect; areas combine with |.
type Area uint16

// The areas of [Config.Protect].
const (
	// AreaSettings asks for the PIN before the settings open at all.
	AreaSettings Area = 1 << iota
	// AreaNetwork protects Wi-Fi and Ethernet.
	AreaNetwork
	// AreaUpdates protects Software Update.
	AreaUpdates
	// AreaSystem protects the startup, the power, the name, the date and
	// time, the display and the storage.
	AreaSystem
	// AreaApp protects the pages of the program marked Protected.
	AreaApp
)

// Updates says which updates of the operating system the settings offer.
// Nothing is offered unless it is allowed here.
type Updates struct {
	// System offers the updates of the operating system's packages, apt
	// upgrade: newer versions, never removing a package.
	System bool
	// Distribution offers the distribution upgrade, apt dist-upgrade, which
	// also installs and removes what changed dependencies ask for, as a new
	// kernel.
	Distribution bool
	// Release offers an upgrade to a new release of the operating system,
	// where the system supports one in place.
	Release bool
}

// SizeClass is the layout of the settings, after iOS.
type SizeClass uint8

// The size classes of [Config.SizeClass].
const (
	// Automatic is Compact in a window narrower than RegularWidth, Regular
	// otherwise.
	Automatic SizeClass = iota
	// Compact is one page at a time, pushed and popped as on an iPhone: a
	// screen of 5 inches or less.
	Compact
	// Regular is the list of pages beside the page, as on an iPad: a screen
	// of 7 inches or more.
	Regular
)

// RegularWidth is the width of a window, in logical pixels, from which the
// settings take the Regular layout.
const RegularWidth = 680

// App is an app of the program: an icon in the dock that opens its view
// over the home screen.
type App struct {
	// Title names the app under its icon; Icon and Tint draw the icon. A
	// title that is the handle of an i18n text, txtPhotos.String() say,
	// follows the language of the device; so do the titles of a [Page], a
	// [Control] and [GuidedAccess.End] and the text of a [StatusItem].
	Title string
	Icon  ui.Symbol
	Tint  ui.Color
	// Protected apps ask for the PIN when [AreaApp] is protected.
	Protected bool
	// Dark apps draw on a dark background in either appearance, so that
	// the status bar and the home bar over them are light.
	Dark bool
	// Hidden apps are not in the dock; the program opens them with
	// [Kiosk.Open] or [Kiosk.StartGuidedAccess], a screen for guests say.
	Hidden bool
	// View builds the app. It has the screen between the status bar and
	// the home bar, and draws its own background there.
	View func(ctx *gift.Context, k *Kiosk) gift.View
	// Backdrop, if set, is the background of the app on the whole screen,
	// under the status bar and the home bar too, as a background reaches
	// past the safe area on iOS and iPadOS: a photo, say, that the app lays
	// its glass over. View stays between the bars and lies over it. Without
	// a backdrop the bars lie on the background colour of the theme.
	Backdrop func(ctx *gift.Context, k *Kiosk) gift.View
}

// GuidedAccess is how [Kiosk.StartGuidedAccess] keeps the kiosk on one app,
// after Guided Access of iOS: for guests, at a party or at a counter.
//
// Control Center still comes down from the top edge, but shows only the
// time, the program's controls marked [Control.Guided], and a button that
// ends guided access; each asks for the code first.
type GuidedAccess struct {
	// StatusBar keeps the status bar in sight; without it the app has the
	// whole screen.
	StatusBar bool
	// End names the button that ends guided access, "End Guided Access" in
	// the language of the kiosk if empty.
	End string
	// Digits and Unlock are the code, where the program keeps one itself:
	// Digits digits, and Unlock returns nil if a code is right, otherwise
	// the error to show; it may take its time, it does not run on the UI
	// goroutine. Without Unlock the code is the PIN of the device, and
	// without either, ending asks only whether to end and the controls run
	// at once.
	Digits int
	Unlock func(code string) error
	// Ended is called on the UI goroutine when guided access was ended
	// through Control Center, not when the program ended it with
	// [Kiosk.EndGuidedAccess].
	Ended func()
}

// StatusItem is an item of the status bar: a symbol, a short text, or both.
type StatusItem struct {
	Icon ui.Symbol
	Text string
	// Tint colours the symbol; the zero value is the colour of the text.
	Tint ui.Color
}

// Control is a control of the program in Control Center: a button, or a
// switch if it has On.
type Control struct {
	// Title names the control, Icon draws it and Tint fills its circle
	// while it is on.
	Title string
	Icon  ui.Symbol
	Tint  ui.Color
	// On reports whether the switch is on; nil makes the control a button.
	On func() bool
	// Action runs when the control is tapped, on the UI goroutine.
	Action func(k *Kiosk)
	// Protected controls ask for the PIN when [AreaApp] is protected.
	Protected bool
	// Guided controls are shown in guided access, and only they, behind the
	// code of [GuidedAccess]; Control Center closes before they run. The
	// others are shown only outside of it.
	Guided bool
}

// Kiosk is a gift program as the operating system of a device, after
// iPadOS: a status bar with the time, Control Center pulled down from it,
// the program's home screen on a wallpaper, a dock of the program's apps and
// of Settings, and the settings of the device it runs on. It is made by
// [New] and shown by [Kiosk.View], or by [Run] in a window of its own.
type Kiosk struct {
	cfg Config
	sys system.System

	mu      sync.Mutex
	app     *gift.App
	pending []func()

	store *store

	// want is the language of the device as it was chosen, lang the one of
	// it the kiosk has texts in, and bundle its texts.
	want   language.Tag
	lang   language.Tag
	bundle *i18n.Bundle

	// nav is the navigation of the frame, which the program changes from
	// event handlers; nil until the first build.
	nav *frame

	// dark is whether the theme installed last is dark.
	dark bool

	// scaled is set when Run gave the screen the density of the panel or of
	// the settings, so that the settings change it while it runs.
	scaled bool

	// setup is the step of the setup shown, -1 once it is done; nil until
	// the first build.
	setup *gift.State[int]
}

// Appearance is how the kiosk looks, as its settings chose it.
type Appearance struct {
	// Dark is whether the dark appearance is in force: chosen, or chosen
	// to follow the clock and dark from 8 pm to 7 am.
	Dark bool
	// Glass is the tint of glass, from 0, clear, to 1, tinted, and
	// ReduceTransparency makes glass opaque.
	Glass              float32
	ReduceTransparency bool
}

// Appearance returns how the kiosk looks; the view of ctx is built again
// when the settings change it, and with nil it is only read.
func (k *Kiosk) Appearance(ctx *gift.Context) Appearance {
	mode, g := k.store.appearance(), k.store.glass()
	if f := k.nav; f != nil && f.appearance != nil {
		if ctx != nil {
			ctx.Read(f.appearance)
			ctx.Read(f.glass)
		}
		mode, g = f.appearance.Get(), f.glass.Get()
	}
	return Appearance{Dark: darkAt(mode, time.Now()), Glass: g.tint, ReduceTransparency: g.solid}
}

// darkAt reports whether the appearance mode is dark at t.
func darkAt(mode string, t time.Time) bool {
	switch mode {
	case "dark":
		return true
	case "auto":
		h := t.Hour()
		return h >= 20 || h < 7
	}
	return false
}

// GlassBackground is a surface of glass as the settings want it: tinted
// after [Appearance.Glass] in the colours of the theme in force, or opaque
// with reduced transparency. With ctx the view is built again when the
// settings change.
func (k *Kiosk) GlassBackground(ctx *gift.Context) ui.Background {
	a := k.Appearance(ctx)
	if a.ReduceTransparency {
		return ui.ColorSurface
	}
	tint := ui.RGBA(255, 255, 255, uint8(15+215*a.Glass))
	if ui.CurrentTheme().IsDark() {
		tint = ui.RGBA(30, 30, 36, uint8(30+200*a.Glass))
	}
	return ui.Glass().Tint(tint)
}

// frame is the navigation of the kiosk: which app is in front, which are
// kept behind, Control Center, the page of the settings and the PIN.
type frame struct {
	// front is the app in front, -1 for the home screen; closing the app
	// that goes back into the dock, -1 for none; launched the apps opened
	// since the start, one bit each, which stay mounted, hidden, with what
	// they showed.
	front, closing *gift.State[int]
	launched       *gift.State[uint64]
	// center opens and closes Control Center; see [ccRequest]. ccShown says
	// whether its panel is mounted: while it is pulled, open, or moving.
	center  *gift.State[ccRequest]
	ccShown *gift.State[bool]
	// path is the page of the settings, unlocked whether the PIN was given
	// since the settings or Control Center opened, asking what it is asked
	// for: a path, openSettings or unlockThen.
	path     *gift.State[string]
	unlocked *gift.State[bool]
	asking   *gift.State[string]
	// then is what runs once the PIN is given, for unlockThen.
	then func()
	// appearance is "auto", "light" or "dark", as the settings chose it,
	// and glass the glass.
	appearance *gift.State[string]
	glass      *gift.State[glassPref]
	// scale is the density the settings chose for the screen, 0 for the
	// panel's own.
	scale *gift.State[float64]
	// guided is the app of guided access, if any, and ending whether the
	// question to end it is asked, where there is no PIN to ask for;
	// guidedCfg is how guided access was started.
	guided    *gift.State[guidedState]
	ending    *gift.State[bool]
	guidedCfg GuidedAccess
	// tick counts the minutes, for the clock and what the status bar reads
	// from the system.
	tick *gift.State[int]
	// class is the size class of the window.
	class *gift.State[SizeClass]
	navi  *navigator
}

// guidedState is the app guided access keeps the kiosk on, -1 for none.
type guidedState struct {
	app       int
	statusBar bool
}

// ccRequest is a request of the program to open or close Control Center;
// gen tells a new one from the last.
type ccRequest struct {
	open bool
	gen  int
}

// New returns the kiosk of cfg.
func New(cfg Config) (*Kiosk, error) {
	if err := system.CheckName(cfg.Name); err != nil {
		return nil, err
	}
	if cfg.Title == "" {
		cfg.Title = cfg.Name
	}
	if len(cfg.Apps) > maxApps {
		return nil, fmt.Errorf("kiosk: %d apps, at most %d fit the dock", len(cfg.Apps), maxApps)
	}
	if cfg.System == nil {
		cfg.System = system.Open()
	}
	if cfg.PIN != "" && cfg.Protect == 0 {
		cfg.Protect = AreaSettings
	}
	if cfg.DataDir == "" {
		cfg.DataDir = defaultDataDir(cfg.Name, cfg.System.Platform().Root)
	}
	if _, err := ResetIfRequested(cfg.DataDir); err != nil {
		return nil, fmt.Errorf("kiosk: factory reset: %w", err)
	}
	if len(cfg.Languages) == 0 {
		cfg.Languages = []language.Tag{language.German, language.English}
	}
	k := &Kiosk{cfg: cfg, sys: cfg.System}
	k.store = openStore(filepath.Join(cfg.DataDir, "kiosk.json"))
	k.want = k.deviceLanguage()
	k.lang = matchLanguage(k.want)
	b, ok := i18n.Default.MatchBundle(k.lang)
	if !ok {
		return nil, fmt.Errorf("kiosk: no texts in %v", k.lang)
	}
	k.bundle = b
	return k, nil
}

func defaultDataDir(name string, root bool) string {
	if root {
		return filepath.Join("/var/lib", name)
	}
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, name)
	}
	return filepath.Join(os.TempDir(), name)
}

// System returns the operating system of the kiosk.
func (k *Kiosk) System() system.System { return k.sys }

// Config returns the configuration of the kiosk.
func (k *Kiosk) Config() Config { return k.cfg }

// Attach connects the kiosk to the app that shows it, through which it hands
// the results of its background work to the user interface. [Run] does it;
// a program or a test that makes the app itself calls it once.
func (k *Kiosk) Attach(app *gift.App) {
	// The language of the device is gift's as a whole; see ui.SetLanguage.
	ui.SetLanguage(nil, k.want)
	k.mu.Lock()
	k.app = app
	pending := k.pending
	k.pending = nil
	k.mu.Unlock()
	for _, fn := range pending {
		app.Post(fn)
	}
}

// post runs fn on the UI goroutine, as soon as there is an app.
func (k *Kiosk) post(fn func()) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.app == nil {
		k.pending = append(k.pending, fn)
		return
	}
	k.app.Post(fn)
}

// maxApps is how many apps the program may have: one bit each, with
// Settings, in [frame.launched].
const maxApps = 63

// settingsApp is the index of Settings among the apps: after the program's.
func (k *Kiosk) settingsApp() int { return len(k.cfg.Apps) }

// Open brings app i of [Config.Apps] to the front, asking for the PIN first
// if it is protected. It must be called on the UI goroutine, from an event
// handler.
func (k *Kiosk) Open(i int) {
	if k.nav == nil || i < 0 || i > k.settingsApp() {
		return
	}
	if i == k.settingsApp() {
		k.OpenSettings()
		return
	}
	if k.cfg.Apps[i].Protected {
		k.unlockThen(AreaApp, func() { k.front(i) })
		return
	}
	k.front(i)
}

// Home closes the app in front, which goes back into the dock, and shows
// the home screen.
func (k *Kiosk) Home() {
	f := k.nav
	if f == nil || f.front.Get() < 0 {
		return
	}
	i := f.front.Get()
	f.closing.Set(i)
	f.front.Set(-1)
	f.unlocked.Set(false)
	if i == k.settingsApp() {
		f.path.Set("")
	}
}

// OpenSettings opens the settings, asking for the PIN first if it protects
// them. It must be called on the UI goroutine, from an event handler.
func (k *Kiosk) OpenSettings() { k.openSettingsAt("") }

// OpenPage opens the settings at page i of [Config.Pages], asking for the
// PIN first where it protects them. It must be called on the UI goroutine.
func (k *Kiosk) OpenPage(i int) {
	if i < 0 || i >= len(k.cfg.Pages) {
		return
	}
	k.openSettingsAt("app" + string(rune('a'+i)))
}

// openSettingsAt opens the settings at the page of path.
func (k *Kiosk) openSettingsAt(path string) {
	f := k.nav
	if f == nil {
		return
	}
	k.unlockThen(AreaSettings, func() {
		f.path.Set("")
		if path != "" {
			f.navi.go_(path)
		}
		k.front(k.settingsApp())
	})
}

// CloseSettings closes the settings and returns to the home screen.
func (k *Kiosk) CloseSettings() {
	if k.nav != nil && k.nav.front.Get() == k.settingsApp() {
		k.Home()
	}
}

// SizeClass is the layout of the kiosk, Compact or Regular, for a home
// screen or an app that lays itself out the same way; the view of ctx is
// built again when it changes.
func (k *Kiosk) SizeClass(ctx *gift.Context) SizeClass {
	if k.cfg.SizeClass != Automatic {
		return k.cfg.SizeClass
	}
	if k.nav == nil || k.nav.class == nil {
		return Regular
	}
	return ctx.Read(k.nav.class)
}

// StartGuidedAccess keeps the kiosk on app i of [Config.Apps], which fills
// the screen: there is no dock and no home bar, Control Center offers only
// what g allows, and the program's other apps and the settings cannot be
// reached. The button in Control Center ends it after the code, and the
// kiosk shows what it showed before. It lasts until it is ended or the
// program ends, so a program that starts into it after a restart calls
// this at its start. It must be called on the UI goroutine.
func (k *Kiosk) StartGuidedAccess(i int, g GuidedAccess) {
	f := k.nav
	if f == nil || i < 0 || i >= len(k.cfg.Apps) {
		return
	}
	k.ShowControlCenter(false)
	f.asking.Set("")
	f.then = nil
	f.unlocked.Set(false)
	f.guidedCfg = g
	f.guided.Set(guidedState{app: i, statusBar: g.StatusBar})
	k.applyAppearance()
}

// EndGuidedAccess ends guided access without asking, for a program that
// ends it itself.
func (k *Kiosk) EndGuidedAccess() {
	f := k.nav
	if f == nil || f.guided.Get().app < 0 {
		return
	}
	k.ShowControlCenter(false)
	f.guided.Set(guidedState{app: -1})
	f.ending.Set(false)
	f.unlocked.Set(false)
	f.guidedCfg = GuidedAccess{}
	k.applyAppearance()
}

// GuidedApp is the app guided access keeps the kiosk on, and whether there
// is one.
func (k *Kiosk) GuidedApp() (int, bool) {
	if k.nav == nil || k.nav.guided == nil {
		return -1, false
	}
	g := k.nav.guided.Get()
	return g.app, g.app >= 0
}

// askEndGuided ends guided access after the code, or where there is none,
// after asking.
func (k *Kiosk) askEndGuided() {
	f := k.nav
	k.ShowControlCenter(false)
	if !k.guidedCode() {
		f.ending.Set(true)
		return
	}
	k.guidedThen(k.endGuided)
}

// endGuided ends guided access as Control Center does, and tells the
// program.
func (k *Kiosk) endGuided() {
	ended := k.nav.guidedCfg.Ended
	k.EndGuidedAccess()
	if ended != nil {
		ended()
	}
}

// guidedCode reports whether guided access has a code: the program's or
// the PIN of the device.
func (k *Kiosk) guidedCode() bool {
	return k.nav.guidedCfg.Unlock != nil || k.store.digits(k.cfg.PIN) > 0
}

// guidedThen runs fn after the code of guided access, or at once where
// there is none.
func (k *Kiosk) guidedThen(fn func()) {
	f := k.nav
	if !k.guidedCode() {
		fn()
		return
	}
	f.then = fn
	f.asking.Set(guidedUnlock)
}

// ShowControlCenter opens or closes Control Center.
func (k *Kiosk) ShowControlCenter(open bool) {
	if k.nav == nil {
		return
	}
	r := k.nav.center.Get()
	k.nav.center.Set(ccRequest{open: open, gen: r.gen + 1})
}

// front brings app i to the front, without asking.
func (k *Kiosk) front(i int) {
	f := k.nav
	if f.closing.Get() == i {
		f.closing.Set(-1)
	}
	f.launched.Set(f.launched.Get() | 1<<uint(i))
	f.front.Set(i)
	k.ShowControlCenter(false)
}

// unlockThen runs fn, after the PIN if it protects area and was not given
// yet.
func (k *Kiosk) unlockThen(area Area, fn func()) {
	f := k.nav
	if !k.guarded(area) || f.unlocked.Get() {
		fn()
		return
	}
	f.then = fn
	f.asking.Set(unlockThen)
}

// do runs fn on a goroutine and hands its error to then on the UI
// goroutine.
func (k *Kiosk) do(fn func(ctx context.Context) error, then func(error)) {
	go func() {
		err := fn(context.Background())
		k.post(func() { then(err) })
	}()
}

// errText is an error as a sentence for the settings, in the language of
// the kiosk where the kiosk knows the error.
func (k *Kiosk) errText(err error) string {
	var fe fieldError
	switch {
	case err == nil:
		return ""
	case errors.Is(err, system.ErrReadOnly):
		return k.tr(txtReadOnly)
	case errors.Is(err, system.ErrUnsupported):
		return k.tr(txtUnsupported)
	case errors.Is(err, system.ErrWrongPassword):
		return k.tr(txtWrongPassword)
	case errors.Is(err, errPINLength):
		return k.tr(txtPINLength)
	case errors.Is(err, errPINDigits):
		return k.tr(txtPINDigits)
	case errors.Is(err, errPINRepeated):
		return k.tr(txtPINRepeated)
	case errors.Is(err, errNeedsAdmin):
		return k.tr(txtNeedsAdmin)
	case errors.As(err, &fe):
		return k.trv(fe.text, i18n.String("value", fe.value))
	}
	var p *system.Problem
	if errors.As(err, &p) {
		if h, ok := problemTexts[p.Kind]; ok {
			return k.trv(h, i18n.String("value", p.Value), i18n.String("other", p.Other))
		}
	}
	return err.Error()
}

// errNeedsAdmin says that pkexec found no administrator.
var errNeedsAdmin = errors.New("kiosk: this needs the password of an administrator")

// fieldError is a field of a form that does not read: what it holds, and
// the text that says so.
type fieldError struct {
	text  i18n.VarStrHnd
	value string
}

func (e fieldError) Error() string {
	return i18n.Default.MustMatchBundle(language.English).Resolve(e.text.String(), i18n.String("value", e.value))
}

// protectsApps reports whether an app or a control of the program asks for
// the PIN when [AreaApp] is protected.
func (k *Kiosk) protectsApps() bool {
	for _, a := range k.cfg.Apps {
		if a.Protected {
			return true
		}
	}
	for _, c := range k.cfg.Controls {
		if c.Protected {
			return true
		}
	}
	return false
}
