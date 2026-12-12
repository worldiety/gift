package kiosk_test

import (
	"context"
	"errors"
	"fmt"
	"github.com/worldiety/i18n"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/text/language"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/font/inter"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/gifttest"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/render"
	"github.com/worldiety/gift/ui"
)

// fixture is a kiosk on a simulated system in a window of the given size.
type fixture struct {
	h   *gifttest.Harness
	k   *kiosk.Kiosk
	sys system.System
}

func newKiosk(t *testing.T, size geom.Size, edit func(*kiosk.Config)) *fixture {
	t.Helper()
	sys := system.Simulated(0)
	cfg := kiosk.Config{
		Name: "werkbank", Title: "Werkbank", Version: "1.0.0", System: sys, DataDir: t.TempDir(),
		Language: language.English,
		Setup:    kiosk.Setup{Off: true},
		Updates:  kiosk.Updates{System: true},
		Home: func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
			return ui.Text("the program").Key("program")
		},
	}
	if edit != nil {
		edit(&cfg)
	}
	k, err := kiosk.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	h := gifttest.New(t, gifttest.Options{Root: k.View, Size: size, Density: testDensity,
		Font: ui.MustFont(ui.FontQuery{Family: inter.Family}), Theme: ui.LightTheme()})
	k.Attach(h.App())
	// The kiosk puts the language of the device in force for gift as a
	// whole; the next test starts in English again.
	t.Cleanup(func() { ui.SetLanguage(nil, language.English) })
	return &fixture{h: h, k: k, sys: sys}
}

// until runs frames until cond holds, as the system answers on goroutines.
func (f *fixture) until(t *testing.T, what string, cond func() bool) {
	t.Helper()
	// The system answers on goroutines, which a busy machine runs late.
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		f.h.AdvanceTicks(1, gifttest.FrameInterval)
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("%s did not happen:\n%s", what, f.h.Dump())
}

func (f *fixture) shows(key string) func() bool {
	return func() bool { return f.h.Exists(gifttest.ByKey(key)) }
}

func (f *fixture) tap(t *testing.T, key string) {
	t.Helper()
	f.until(t, key+" shown", f.shows(key))
	f.h.Find(gifttest.ByKey(key)).ScrollIntoView().Click()
	f.h.AdvanceTicks(2, gifttest.FrameInterval)
}

// settle runs the frames of a movement of the frame: an app growing out of
// the dock or Control Center coming down.
func (f *fixture) settle() { f.h.AdvanceTicks(30, gifttest.FrameInterval) }

// home taps the home bar at the bottom of the app in front.
func (f *fixture) home() {
	s := f.h.Size()
	f.h.TapAt(geom.Pt(s.W/2, s.H-6))
	f.settle()
}

// swipeUp drags a finger from the home bar up by dy, where it rests a
// moment before it lifts.
func (f *fixture) swipeUp(dy float32) {
	s := f.h.Size()
	f.h.FingerDown(1, geom.Pt(s.W/2, s.H-6))
	for y := float32(20); y <= dy; y += 20 {
		f.h.FingerMove(1, geom.Pt(s.W/2, s.H-6-y))
		f.h.AdvanceTicks(1, gifttest.FrameInterval)
	}
	f.h.AdvanceTicks(8, gifttest.FrameInterval)
	f.h.FingerUp(1, geom.Pt(s.W/2, s.H-6-dy))
	f.settle()
}

func TestTheDockOpensTheSettingsBesideTheListAndTheHomeBarCloses(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	f.h.AssertExists(gifttest.ByKey("program"))
	f.tap(t, "kiosk.dock.settings")
	for _, k := range []string{"kiosk.device", "kiosk.row.wifi", "kiosk.row.ethernet", "kiosk.row.general", "kiosk.row.passcode"} {
		f.until(t, k, f.shows(k))
	}
	// The regular layout shows the first page beside the list: Wi-Fi with
	// the network the device is joined to.
	f.until(t, "the current network", f.shows("kiosk.wifi.current"))
	f.settle()
	f.home()
	if f.h.Find(gifttest.ByKey("kiosk.row.wifi")).IsVisible() {
		t.Fatal("the settings are still in sight")
	}
	f.h.AssertExists(gifttest.ByKey("program"))
}

func TestACompactWindowPushesThePagesOfTheList(t *testing.T) {
	f := newKiosk(t, geom.Sz(390, 700), nil)
	f.tap(t, "kiosk.dock.settings")
	f.tap(t, "kiosk.row.general")
	f.tap(t, "kiosk.row.about")
	f.until(t, "the name of the device", func() bool {
		n := f.h.Find(gifttest.ByKey("kiosk.row.name"))
		return !n.IsZero() && n.Text() != ""
	})
	// The list stays below the pages it pushed, out of sight.
	if f.h.Find(gifttest.ByKey("kiosk.row.wifi")).IsVisible() {
		t.Fatal("the list is still in sight")
	}
}

// A 7 inch panel at 1.5 is a regular window of 853 by 480 points: the list
// beside the page is longer than the screen and scrolls to its last row.
func TestTheListBesideThePageScrollsOnAShortScreen(t *testing.T) {
	f := newKiosk(t, geom.Sz(853, 480), func(c *kiosk.Config) {
		for _, title := range []string{"A", "B", "C", "D", "E"} {
			c.Pages = append(c.Pages, kiosk.Page{Title: title, View: func(*gift.Context, *kiosk.Kiosk) gift.View { return ui.Text(title) }})
		}
	})
	f.tap(t, "kiosk.dock.settings")
	f.until(t, "the last row", f.shows("kiosk.row.appe"))
	f.settle()
	last := f.h.Find(gifttest.ByKey("kiosk.row.appe"))
	if info := last.ScrollInfo(); info.MaxOffset <= 0 {
		t.Fatalf("the list does not scroll: %+v", info)
	}
	if last.IsVisible() {
		t.Fatal("the last row is in sight before the list scrolled")
	}
	last.ScrollIntoView()
	f.settle()
	if b := last.Bounds(); !last.IsVisible() || b.Max.Y > 480 {
		t.Fatalf("the last row is not in sight after scrolling: %v", b)
	}
}

func TestASecuredNetworkAsksForItsPasswordAgainWhenItIsWrong(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	f.tap(t, "kiosk.dock.settings")
	f.tap(t, "kiosk.wifi.Halle 2")
	f.until(t, "the password field", f.shows("kiosk.wifi.password"))
	f.h.Find(gifttest.ByKey("kiosk.wifi.password")).Focus()
	f.h.TypeText("short")
	f.tap(t, "kiosk.wifi.join")
	f.until(t, "the password asked again", f.shows("kiosk.wifi.password"))
	f.h.Find(gifttest.ByKey("kiosk.wifi.password")).Focus()
	f.h.TypeText("a long password")
	f.tap(t, "kiosk.wifi.join")
	f.until(t, "joined", func() bool {
		ifs, _ := f.sys.Interfaces(context.Background())
		return ifs[1].SSID == "Halle 2"
	})
}

func TestAFixedAddressIsAppliedAndKeptOnlyWhenConfirmed(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	f.tap(t, "kiosk.dock.settings")
	f.tap(t, "kiosk.row.ethernet")
	f.tap(t, "kiosk.eth.eth0")
	f.until(t, "the address field", f.shows("kiosk.ip.ipaddress"))
	set := func(key, text string) {
		f.h.Find(gifttest.ByKey(key)).ScrollIntoView().Focus()
		f.h.Key(gift.KeyA, gift.ShortcutModifier)
		f.h.SetModifiers() // the shortcut is let go before typing
		f.h.TypeText(text)
	}
	set("kiosk.ip.ipaddress", "10.20.1.50")
	set("kiosk.ip.subnetmask", "255.255.0.0")
	set("kiosk.ip.router", "10.20.0.1")
	f.tap(t, "kiosk.action.apply")
	f.until(t, "the question to keep", func() bool { return f.h.Exists(gifttest.ByText("Keep")) })
	ifs, _ := f.sys.Interfaces(context.Background())
	if want := netip.MustParsePrefix("10.20.1.50/16"); ifs[0].Config.Address != want {
		t.Fatalf("eth0 is configured with %v, want %v", ifs[0].Config.Address, want)
	}
	f.h.Find(gifttest.ByText("Keep")).Click()
	f.h.AdvanceTicks(4, gifttest.FrameInterval)
	f.h.AssertNone(gifttest.ByText("Keep"))
}

func TestThePasscodeGuardsTheSettings(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) { c.PIN = "1357" })
	f.tap(t, "kiosk.dock.settings")
	f.until(t, "the passcode", f.shows("kiosk.pin"))
	for _, d := range "2468" {
		f.tap(t, "kiosk.pin."+string(d))
	}
	f.until(t, "the failure", func() bool {
		return f.h.Find(gifttest.ByKey("kiosk.pin.message")).Text() != ""
	})
	f.h.AssertNone(gifttest.ByKey("kiosk.row.wifi"))
	for _, d := range "1357" {
		f.tap(t, "kiosk.pin."+string(d))
	}
	f.until(t, "the settings", f.shows("kiosk.row.wifi"))
}

func TestSystemUpdatesAreListedAndInstalled(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	f.tap(t, "kiosk.dock.settings")
	f.tap(t, "kiosk.row.general")
	f.tap(t, "kiosk.row.updates")
	f.tap(t, "kiosk.action.check")
	f.until(t, "the packages", f.shows("kiosk.pkg.libc6"))
	// The installation asks first; cancelled, nothing is installed.
	f.tap(t, "kiosk.action.install")
	f.until(t, "the warning", f.shows("kiosk.updates.warning"))
	f.tap(t, "alert-button-0")
	f.settle()
	if f.h.Exists(gifttest.ByKey("kiosk.update.progress")) || !f.h.Exists(gifttest.ByKey("kiosk.pkg.libc6")) {
		t.Fatal("the cancelled installation started")
	}
	f.tap(t, "kiosk.action.install")
	f.tap(t, "alert-button-1")
	f.until(t, "the updates installed", func() bool { return f.h.Exists(gifttest.ByText("The updates are installed.")) })
}

// The distribution upgrade lists what it installs and what it removes, and
// asks with a warning of its own before it runs.
func TestTheDistributionUpgradeIsListedAndInstalledAfterAWarning(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) { c.Updates = kiosk.Updates{Distribution: true} })
	f.tap(t, "kiosk.dock.settings")
	f.tap(t, "kiosk.row.general")
	f.tap(t, "kiosk.row.updates")
	f.tap(t, "kiosk.action.dist.check")
	f.until(t, "the kernel", f.shows("kiosk.dist.pkg.linux-image-6.18.50+rpt-rpi-2712"))
	if !f.h.Exists(gifttest.ByTextContains("removed")) {
		t.Fatal("the package the upgrade removes is not named as removed")
	}
	f.tap(t, "kiosk.action.dist.install")
	f.until(t, "the warning", func() bool { return f.h.Exists(gifttest.ByText("Upgrade the Distribution?")) })
	f.tap(t, "alert-button-1")
	f.until(t, "the upgrade installed", func() bool { return f.h.Exists(gifttest.ByText("The updates are installed.")) })
}

// pullDown drags a finger from the status bar down to y, where it rests a
// moment before it lifts, so that it throws nothing.
func (f *fixture) pullDown(y float32) {
	f.h.FingerDown(1, geom.Pt(300, 12))
	for p := float32(30); p <= y; p += 30 {
		f.h.FingerMove(1, geom.Pt(300, p))
		f.h.AdvanceTicks(1, gifttest.FrameInterval)
	}
	f.h.AdvanceTicks(8, gifttest.FrameInterval)
	f.h.FingerUp(1, geom.Pt(300, y))
	f.settle()
}

func TestControlCenterIsPulledDownFromTheClockAndSwitchesWifi(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	f.h.AssertNone(gifttest.ByKey("kiosk.cc"))
	f.pullDown(420)
	f.until(t, "Control Center", f.shows("kiosk.cc.wifi"))
	f.tap(t, "kiosk.cc.wifi")
	f.until(t, "Wi-Fi switched off", func() bool {
		ifs, _ := f.sys.Interfaces(context.Background())
		return !ifs[1].Enabled
	})
	// A tap on the scrim below the panel closes it.
	f.h.TapAt(geom.Pt(550, 700))
	f.settle()
	f.h.AssertNone(gifttest.ByKey("kiosk.cc"))
	f.h.AssertExists(gifttest.ByKey("program"))
}

func TestAPullTooShortSpringsBackAndAFlickOpens(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	f.pullDown(60)
	f.h.AssertNone(gifttest.ByKey("kiosk.cc"))
	// The same way down, thrown, goes on to the end.
	f.h.FingerDown(1, geom.Pt(300, 12))
	for _, y := range []float32{30, 60} {
		f.h.FingerMove(1, geom.Pt(300, y))
		f.h.AdvanceTicks(1, gifttest.FrameInterval)
	}
	f.h.FingerUp(1, geom.Pt(300, 60))
	f.settle()
	f.h.AssertExists(gifttest.ByKey("kiosk.cc.wifi"))
}

func TestControlCenterOpensTheSettingsAtTheirPage(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	f.h.TapAt(geom.Pt(40, 12)) // a tap on the clock opens it too
	f.settle()
	f.tap(t, "kiosk.cc.ethernet.name")
	f.settle()
	f.until(t, "the page of Ethernet", f.shows("kiosk.eth.eth0"))
	f.h.AssertNone(gifttest.ByKey("kiosk.cc"))
}

func TestAnAppOpensFromTheDockAndKeepsWhatItShowed(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Apps = []kiosk.App{{Title: "Counter", View: func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
			n := ctx.State("n", 0)
			ctx.Read(n)
			return ui.Button(ui.Text(fmt.Sprint(n.Get())), func() { n.Set(n.Get() + 1) }).Key("app.button")
		}}}
	})
	f.tap(t, "kiosk.dock.0")
	f.settle()
	f.tap(t, "app.button")
	f.tap(t, "app.button")
	f.home()
	if f.h.Find(gifttest.ByKey("app.button")).IsVisible() {
		t.Fatal("the app is still in sight")
	}
	f.tap(t, "kiosk.dock.0")
	f.settle()
	if !f.h.Exists(gifttest.ByText("2")) {
		t.Fatalf("the app does not show its count after it was opened again:\n%s", f.h.Dump())
	}
}

// An app's backdrop reaches under the status bar and the home bar, as a
// background reaches past the safe area on iPadOS; the app itself stays
// between them.
func TestTheBackdropOfAnAppReachesUnderTheBars(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Apps = []kiosk.App{{
			Title: "Photo",
			View: func(*gift.Context, *kiosk.Kiosk) gift.View {
				return ui.VStack(ui.Spacer()).Key("app.body").Flex(1)
			},
			Backdrop: func(*gift.Context, *kiosk.Kiosk) gift.View {
				return ui.Box().Background(ui.RGB(120, 60, 30)).Key("app.backdrop")
			},
		}}
	})
	f.tap(t, "kiosk.dock.0")
	f.settle()
	bd := f.h.Find(gifttest.ByKey("app.backdrop")).Bounds()
	if bd != geom.Rc(0, 0, 1100, 720) {
		t.Errorf("the backdrop is %v, want the whole window", bd)
	}
	body := f.h.Find(gifttest.ByKey("app.body")).Bounds()
	if body.Min.Y <= 0 || body.Max.Y >= 720 {
		t.Errorf("the app is %v, want it between the status bar and the home bar", body)
	}
}

func TestThePasscodeGuardsTheSwitchesOfControlCenter(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) { c.PIN = "1357"; c.Protect = kiosk.AreaNetwork })
	f.pullDown(420)
	f.tap(t, "kiosk.cc.wifi")
	f.until(t, "the passcode", f.shows("kiosk.pin"))
	for _, d := range "1357" {
		f.tap(t, "kiosk.pin."+string(d))
	}
	f.until(t, "Wi-Fi switched off", func() bool {
		ifs, _ := f.sys.Interfaces(context.Background())
		return !ifs[1].Enabled
	})
}

// testDensity is the density of the windows of the tests.
var testDensity = 1.0

// An app growing out of the dock is drawn whole on a screen of density 2,
// its clip in device pixels as large as its picture, and as a tile with the
// round corners of its icon: the corners of its square background used to
// stand out white around the icon.
func TestAnAppGrowsAsARoundTileAtDensityTwo(t *testing.T) {
	testDensity = 2
	defer func() { testDensity = 1 }()
	f := newKiosk(t, geom.Sz(1280, 800), func(c *kiosk.Config) {
		c.Apps = []kiosk.App{{Title: "Counter", View: func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
			return ui.Text("the app").Key("app")
		}}}
	})
	f.settle()
	f.h.Find(gifttest.ByKey("kiosk.dock.0")).Click()
	frames := 0
	for ; frames < 60; frames++ {
		f.h.AdvanceTicks(1, gifttest.FrameInterval)
		l := f.h.List()
		var layer render.Op
		for _, op := range l.Ops() {
			// The app: a layer as large as the window, moved and scaled.
			if op.Kind == render.OpLayer && op.Bounds.Size() == geom.Sz(1280, 800) {
				layer = op
			}
		}
		if layer.Kind != render.OpLayer {
			break // at rest, drawn as it is
		}
		pic := l.Xform(layer.Xform).TransformRect(layer.Bounds)
		if clip := l.Clip(layer.Clip); clip.Width() < pic.Width()-2 || clip.Height() < pic.Height()-2 {
			t.Fatalf("the picture of the app %v is cut to %v", pic, clip)
		}
		// In device pixels, two to a point.
		radius := layer.CornerRadius * pic.Width() / layer.Bounds.Width()
		if pic.Width() < 1280 && radius < 2*8 {
			t.Fatalf("frame %d: the app %v has corners of %v pixels", frames, pic, radius)
		}
	}
	if frames == 0 || frames == 60 {
		t.Fatalf("the app grew in %d frames", frames)
	}
}

// counterApp is an app that counts its taps.
func counterApp(hidden bool) kiosk.App {
	return kiosk.App{Title: "Counter", Hidden: hidden, View: func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
		n := ctx.State("n", 0)
		ctx.Read(n)
		return ui.Button(ui.Text(fmt.Sprint(n.Get())), func() { n.Set(n.Get() + 1) }).Key("app.button")
	}}
}

func TestAnAppFollowsTheHomeBarUpAndGoesBackShortOfIt(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) { c.Apps = []kiosk.App{counterApp(false)} })
	f.tap(t, "kiosk.dock.0")
	f.settle()
	f.swipeUp(40)
	if !f.h.Find(gifttest.ByKey("app.button")).IsVisible() {
		t.Fatal("a short pull sent the app into the dock")
	}
	f.swipeUp(300)
	if f.h.Find(gifttest.ByKey("app.button")).IsVisible() {
		t.Fatal("a long pull left the app in front")
	}
	f.h.AssertExists(gifttest.ByKey("program"))
}

// Guided access keeps the kiosk on one app: Control Center comes down with
// nothing but the time, the program's controls for it and the button that
// ends it, and the button asks for the passcode.
func TestGuidedAccessEndsThroughControlCenterAfterThePasscode(t *testing.T) {
	ended := 0
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.PIN = "1357"
		c.Apps = []kiosk.App{counterApp(true)}
		c.Controls = []kiosk.Control{{Title: "Machine", Icon: outline.Cog}}
	})
	// A hidden app is not in the dock.
	f.h.AssertNone(gifttest.ByKey("kiosk.dock.0"))
	f.h.App().Post(func() {
		f.k.StartGuidedAccess(0, kiosk.GuidedAccess{End: "End the Party", Ended: func() { ended++ }})
	})
	f.settle()
	f.until(t, "the app", f.shows("app.button"))
	for _, key := range []string{"kiosk.dock", "program"} {
		f.h.AssertNone(gifttest.ByKey(key))
	}
	f.pullDown(420)
	f.until(t, "Control Center", f.shows("kiosk.cc.guided.end"))
	for _, key := range []string{"kiosk.cc.wifi", "kiosk.cc.settings", "kiosk.cc.appearance", "kiosk.cc.control.0"} {
		f.h.AssertNone(gifttest.ByKey(key))
	}
	f.h.AssertExists(gifttest.ByText("End the Party"))
	f.tap(t, "kiosk.cc.guided.end")
	f.until(t, "the passcode", f.shows("kiosk.pin"))
	for _, d := range "1357" {
		f.tap(t, "kiosk.pin."+string(d))
	}
	f.until(t, "the home screen", f.shows("program"))
	if _, ok := f.k.GuidedApp(); ok {
		t.Fatal("guided access did not end")
	}
	if ended != 1 {
		t.Fatalf("the program was told %d times that guided access ended", ended)
	}
}

func TestGuidedAccessWithoutAPasscodeAsks(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) { c.Apps = []kiosk.App{counterApp(true)} })
	f.h.App().Post(func() { f.k.StartGuidedAccess(0, kiosk.GuidedAccess{StatusBar: true}) })
	f.settle()
	f.until(t, "the status bar", f.shows("kiosk.clock"))
	f.pullDown(420)
	f.tap(t, "kiosk.cc.guided.end")
	f.until(t, "the question", func() bool { return f.h.Exists(gifttest.ByText("End")) })
	f.h.First(gifttest.ByText("End")).Click()
	f.until(t, "the home screen", f.shows("program"))
}

// A program that keeps the code itself checks it, and its controls for
// guided access run behind it; the code is asked for every time.
func TestGuidedAccessTakesTheCodeOfTheProgram(t *testing.T) {
	var tried []string
	cared := 0
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.PIN = "1357" // not the code of guided access
		c.Apps = []kiosk.App{counterApp(true)}
		c.Controls = []kiosk.Control{{Title: "Care", Icon: outline.Cog, Guided: true, Action: func(*kiosk.Kiosk) { cared++ }}}
	})
	g := kiosk.GuidedAccess{Digits: 6, Unlock: func(code string) error {
		tried = append(tried, code)
		if code != "246802" {
			return errors.New("wrong code")
		}
		return nil
	}}
	f.h.App().Post(func() { f.k.StartGuidedAccess(0, g) })
	f.settle()
	f.pullDown(420)
	f.tap(t, "kiosk.cc.control.0")
	f.until(t, "the code", f.shows("kiosk.pin"))
	for _, d := range "111111" {
		f.tap(t, "kiosk.pin."+string(d))
	}
	f.until(t, "the error", func() bool { return f.h.Exists(gifttest.ByText("wrong code")) })
	for _, d := range "246802" {
		f.tap(t, "kiosk.pin."+string(d))
	}
	f.until(t, "the control", func() bool { return cared == 1 })
	f.until(t, "the app again", func() bool { return !f.h.Exists(gifttest.ByKey("kiosk.pin")) })
	if _, ok := f.k.GuidedApp(); !ok {
		t.Fatal("a control of guided access ended it")
	}
	if len(tried) != 2 {
		t.Fatalf("the program checked %v", tried)
	}
	f.h.AssertNone(gifttest.ByKey("kiosk.cc"))
}

// The overlay of the program lies over the apps and in guided access too,
// and lets through what it does not cover.
func TestTheOverlayOfTheProgramLiesOverEverything(t *testing.T) {
	var shown *gift.State[bool]
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Apps = []kiosk.App{counterApp(false)}
		c.Root = func(ctx *gift.Context, k *kiosk.Kiosk) { shown = ctx.State("shown", false) }
		c.Overlay = func(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
			var sheet gift.View
			if ctx.Read(shown) {
				sheet = ui.Text("the sheet").Key("sheet")
			}
			return ui.Modal(ui.Spacer(), sheet).Presented(sheet != nil)
		}
	})
	f.tap(t, "kiosk.dock.0")
	f.settle()
	// Nothing presented, a tap reaches the app.
	f.tap(t, "app.button")
	f.until(t, "a count", func() bool { return f.h.Exists(gifttest.ByText("1")) })
	f.h.App().Post(func() { shown.Set(true) })
	f.until(t, "the sheet", f.shows("sheet"))
	// The scrim of the sheet takes a tap on the app.
	f.h.TapAt(geom.Pt(550, 360))
	f.h.AdvanceTicks(2, gifttest.FrameInterval)
	f.h.AssertNone(gifttest.ByText("2"))
	// In guided access the overlay is still there, with its state.
	f.h.App().Post(func() { f.k.StartGuidedAccess(0, kiosk.GuidedAccess{}) })
	f.settle()
	f.until(t, "the sheet in guided access", f.shows("sheet"))
}

func TestTheKioskSpeaksGerman(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) { c.Language = language.German })
	if f.k.Language() != language.German {
		t.Fatalf("the language is %v", f.k.Language())
	}
	f.until(t, "the dock in German", func() bool { return f.h.Exists(gifttest.ByText("Einstellungen")) })
	f.tap(t, "kiosk.dock.settings")
	f.until(t, "the settings in German", func() bool { return f.h.Exists(gifttest.ByText("WLAN")) })
	f.h.AssertExists(gifttest.ByText("Allgemein"))
}

// The appearance the settings choose installs the program's theme, and the
// glass the settings choose reaches the program and the dock.
func TestTheSettingsChooseTheAppearanceAndTheGlass(t *testing.T) {
	var themes []bool
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Theme = func(k *kiosk.Kiosk, dark bool) ui.Theme {
			themes = append(themes, dark)
			if dark {
				return ui.DarkTheme()
			}
			return ui.LightTheme()
		}
	})
	f.pullDown(420)
	f.tap(t, "kiosk.cc.appearance")
	if len(themes) == 0 || !themes[len(themes)-1] || !f.k.Appearance(nil).Dark {
		t.Fatalf("Dark Mode installed %v", themes)
	}
	f.h.TapAt(geom.Pt(550, 700))
	f.settle()
	f.tap(t, "kiosk.dock.settings")
	f.settle()
	f.tap(t, "kiosk.row.display")
	f.tap(t, "kiosk.solid")
	f.until(t, "reduced transparency", func() bool { return f.k.Appearance(nil).ReduceTransparency })
	if bg := f.k.GlassBackground(nil); bg != ui.Background(ui.ColorSurface) {
		t.Fatalf("glass with reduced transparency is %v", bg)
	}
}

func TestOpenPageOpensAPageOfTheProgram(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Pages = []kiosk.Page{
			{Title: "First", View: func(*gift.Context, *kiosk.Kiosk) gift.View { return ui.Text("first").Key("first") }},
			{Title: "Second", View: func(*gift.Context, *kiosk.Kiosk) gift.View { return ui.Text("second").Key("second") }},
		}
	})
	f.h.App().Post(func() { f.k.OpenPage(1) })
	f.settle()
	f.until(t, "the second page", f.shows("second"))
}

// The program comes from the kiosk installer: Software Update shows from
// where, and updating is restarting the device.
func TestSoftwareUpdateShowsTheSourceOfTheProgram(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) { c.Updates = kiosk.Updates{} })
	f.tap(t, "kiosk.dock.settings")
	f.tap(t, "kiosk.row.general")
	f.tap(t, "kiosk.row.updates")
	f.until(t, "the source", func() bool { return f.h.Exists(gifttest.ByText("example.com/werkbank/cmd/werkbank@main")) })
	f.h.AssertExists(gifttest.ByText("5f3c2a9e8b71, Mon 30 Nov"))
	f.tap(t, "kiosk.action.update")
	f.tap(t, "kiosk.action.update.restart")
	f.until(t, "the restart", func() bool { return f.h.Exists(gifttest.ByText("Restarting…")) })
}

// notInstalled is a system on which the program is not the kiosk yet.
type notInstalled struct{ system.System }

func (notInstalled) Startup(context.Context) (system.Startup, error) {
	return system.Startup{Desktop: true}, nil
}

// There is one way to install a program as the kiosk, the kiosk installer,
// and Startup says how.
func TestStartupNamesTheCommandThatInstallsTheKiosk(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) { c.System = notInstalled{c.System} })
	f.tap(t, "kiosk.dock.settings")
	f.tap(t, "kiosk.row.general")
	f.tap(t, "kiosk.row.startup")
	f.until(t, "the command", f.shows("kiosk.install.command"))
	if !f.h.Exists(gifttest.ByText(system.InstallCommand("example.com/app/cmd/app"))) {
		t.Fatalf("the command is missing:\n%s", f.h.Dump())
	}
}

// Reset to factory settings asks first, then empties the private directory
// of the program, leaves the mark for the next start and restarts; the next
// start empties what was written since.
func TestAFactoryResetEmptiesTheDataDirectoryAfterAWarning(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	dir := f.k.Config().DataDir
	photo := filepath.Join(dir, "photos", "a.jpg")
	if err := os.MkdirAll(filepath.Dir(photo), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(photo, []byte("jpeg"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.tap(t, "kiosk.dock.settings")
	f.tap(t, "kiosk.row.general")
	f.tap(t, "kiosk.action.factory-reset")
	f.until(t, "the warning", f.shows("kiosk.factory-reset.ask"))
	f.tap(t, "alert-button-0")
	if _, err := os.Stat(photo); err != nil {
		t.Fatal("cancelled, the reset deleted the photo")
	}
	f.tap(t, "kiosk.action.factory-reset")
	f.tap(t, "alert-button-1")
	// The reset runs in the background: the directory emptied, then the
	// mark for the next start left, then the restart.
	f.until(t, "the mark for the next start", func() bool {
		_, err := os.Stat(filepath.Join(dir, ".factory-reset"))
		return err == nil
	})
	if _, err := os.Stat(photo); !os.IsNotExist(err) {
		t.Fatal("the reset left the photo")
	}

	// What the program writes before the restart goes at the next start.
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if did, err := kiosk.ResetIfRequested(dir); !did || err != nil {
		t.Fatalf("the next start did not reset: %v %v", did, err)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatalf("left after the reset: %v", left)
	}
	if did, _ := kiosk.ResetIfRequested(dir); did {
		t.Fatal("a start after the reset resets again")
	}
}

// A new device greets with its setup, which asks for the language; the
// choice is the language of the device at once, kept, and the device starts
// into its home screen.
func TestANewDeviceAsksForItsLanguageFirst(t *testing.T) {
	dir := t.TempDir()
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Setup = kiosk.Setup{}
		c.DataDir = dir
	})
	f.until(t, "the setup", f.shows("kiosk.setup.language.de"))
	if f.h.Exists(gifttest.ByKey("program")) {
		t.Fatal("the home screen shows during the setup")
	}
	f.tap(t, "kiosk.setup.language.de")
	f.until(t, "the home screen", f.shows("program"))
	if f.k.Language() != language.German {
		t.Fatalf("the language is %v after choosing Deutsch", f.k.Language())
	}
	f.until(t, "the dock in German", func() bool { return f.h.Exists(gifttest.ByText("Einstellungen")) })

	// The next start remembers both.
	g := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Setup = kiosk.Setup{}
		c.DataDir = dir
	})
	g.until(t, "the home screen at once", g.shows("program"))
	if g.k.Language() != language.German {
		t.Fatalf("the next start speaks %v", g.k.Language())
	}
}

// A program brings its own steps; each goes on to the next, and Back
// returns.
func TestTheSetupTakesTheStepsOfTheProgram(t *testing.T) {
	step := func(key string) kiosk.SetupStep {
		return kiosk.SetupStep{View: func(ctx *gift.Context, k *kiosk.Kiosk, next func()) gift.View {
			return k.SetupScreen(ui.Symbol{}, key, "", ui.Text(key).Key(key), next)
		}}
	}
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Setup = kiosk.Setup{Steps: []kiosk.SetupStep{kiosk.LanguageStep(), step("printer"), step("upload")}}
	})
	f.until(t, "the language", f.shows("kiosk.setup.language.en"))
	f.tap(t, "kiosk.setup.language.en")
	f.until(t, "the printer", f.shows("printer"))
	f.tap(t, "kiosk.setup.continue")
	f.until(t, "the upload", f.shows("upload"))
	f.tap(t, "kiosk.setup.back")
	f.until(t, "the printer again", f.shows("printer"))
	f.tap(t, "kiosk.setup.continue")
	f.until(t, "the upload again", f.shows("upload"))
	f.tap(t, "kiosk.setup.continue")
	f.until(t, "the home screen", f.shows("program"))
}

// General → Language changes the language of the device while it runs.
func TestTheSettingsChangeTheLanguage(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), nil)
	f.tap(t, "kiosk.dock.settings")
	f.until(t, "the settings", f.shows("kiosk.row.general"))
	f.tap(t, "kiosk.row.general")
	f.until(t, "General", f.shows("kiosk.row.language"))
	f.tap(t, "kiosk.row.language")
	f.until(t, "the languages", f.shows("kiosk.language.de"))
	f.tap(t, "kiosk.language.de")
	f.until(t, "the settings in German", func() bool { return f.h.Exists(gifttest.ByText("Sprache")) })
	if ui.Language() != language.German || ui.KeyboardLanguage() != "de" {
		t.Fatalf("gift speaks %v and types %s", ui.Language(), ui.KeyboardLanguage())
	}
}

var txtTestPhotos = i18n.MustString("test.kiosk.photos", i18n.Values{language.English: "Photos", language.German: "Fotos"})

// A title the program gives as the handle of an i18n text follows the
// language of the device.
func TestTheTitlesOfTheProgramFollowTheLanguage(t *testing.T) {
	f := newKiosk(t, geom.Sz(1100, 720), func(c *kiosk.Config) {
		c.Language = language.German
		c.Apps = []kiosk.App{{Title: txtTestPhotos.String(), Icon: outline.Image,
			View: func(*gift.Context, *kiosk.Kiosk) gift.View { return ui.Text("photos") }}}
	})
	f.until(t, "the app in German", func() bool { return f.h.Exists(gifttest.ByText("Fotos")) })
	f.h.App().Post(func() { f.k.SetLanguage(language.English) })
	f.until(t, "the app in English", func() bool { return f.h.Exists(gifttest.ByText("Photos")) })
}
