// Command example-kiosk is a gift program as the operating system of a
// device, after iPadOS: a workbench that counts finished workpieces. Its home
// screen shows the count of the shift, the shift and the machine on a
// wallpaper; the dock opens the counter, the history of the shifts and the
// settings of the device; the status bar at the top shows the time, the
// count and the network, and pulled down, or tapped, it opens Control Center
// with Wi-Fi, the appearance, the brightness and the controls of the
// workbench.
//
//	go run ./cmd/example-kiosk -simulate            # a simulated Raspberry Pi
//	go run ./cmd/example-kiosk                      # the system it runs on
//
// Started on the desktop of a Raspberry Pi or of Ubuntu, it runs in a window
// without root and only shows the system; Settings, General, Startup offers
// to install it as the kiosk, after which the device starts into it full
// screen, as root. -simulate pretends instead, on any system, and changes
// nothing. -compact and -regular fix the layout, as on a 5 inch and a 7 inch
// panel, and -width and -height give the window the size of one.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/text/language"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/font/inter"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/internal/example"
	"github.com/worldiety/gift/kiosk"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/ui"
)

func main() {
	simulate := flag.Bool("simulate", false, "pretend to run on a Raspberry Pi, changing nothing")
	compact := flag.Bool("compact", false, "lay the kiosk out as on a 5 inch panel")
	regular := flag.Bool("regular", false, "lay the kiosk out as on a 7 inch panel")
	pin := flag.String("pin", "", "a passcode set by the program, which protects the settings")
	width := flag.Int("width", 0, "width of the window on a desktop, 1100 if 0")
	height := flag.Int("height", 0, "height of the window on a desktop, 720 if 0")
	lang := flag.String("lang", "", "the language of the kiosk, en or de; empty for that of the system")
	flag.Parse()

	if err := example.LoadFont(); err != nil {
		fmt.Fprintln(os.Stderr, "example-kiosk:", err)
		os.Exit(1)
	}
	w := &workbench{goal: 120, started: time.Now().Add(-2*time.Hour - 10*time.Minute)}
	cfg := kiosk.Config{
		Name: "werkbank", Title: "Werkbank", Version: "1.0.0",
		Home: w.home,
		Apps: []kiosk.App{
			{Title: "Counter", Icon: outline.ChartMixed, Tint: ui.RGB(0xFF, 0x9F, 0x0A), View: w.counter},
			{Title: "History", Icon: outline.ClipboardList, Tint: ui.RGB(0x30, 0xD1, 0x58), View: w.history},
			// The display of the shop floor, not in the dock: Control Center
			// starts it in guided access.
			{Title: "Shop Floor", Hidden: true, Dark: true, View: w.floor},
		},
		Status: w.status,
		Controls: []kiosk.Control{
			{Title: "Machine", Icon: outline.Pause, Tint: ui.RGB(0xFF, 0x9F, 0x0A),
				On: func() bool { return w.paused != nil && w.paused.Get() }, Action: w.togglePause},
			{Title: "New Shift", Icon: outline.Refresh, Protected: true, Action: w.newShift},
			{Title: "Shop Floor", Icon: outline.Users, Tint: ui.RGB(0x5E, 0x5C, 0xE6), Protected: true,
				Action: func(k *kiosk.Kiosk) {
					k.StartGuidedAccess(2, kiosk.GuidedAccess{StatusBar: true, End: "End Shop Floor"})
				}},
			// In guided access, behind the passcode: the foreman starts a
			// new shift without leaving the shop floor.
			{Title: "New Shift", Icon: outline.Refresh, Guided: true, Action: w.newShift},
		},
		Updates: kiosk.Updates{System: true, Distribution: true, Release: true},
		PIN:     *pin,
		Width:   *width, Height: *height,
		Language: language.Make(*lang),
		Pages: []kiosk.Page{{
			Title: "Counter", Icon: outline.ChartMixed, Protected: true,
			View: w.settings,
		}},
	}
	switch {
	case *compact:
		cfg.SizeClass = kiosk.Compact
	case *regular:
		cfg.SizeClass = kiosk.Regular
	}
	if *simulate {
		cfg.System = system.Simulated(300 * time.Millisecond)
	}
	// docs/capture sets GIFT_CAPTURE, so that a passcode or an appearance
	// chosen in an earlier run does not end up in the screenshots. It ends
	// the program by killing it, so the state is cleared before, not after.
	if os.Getenv("GIFT_CAPTURE") != "" {
		cfg.DataDir = filepath.Join(os.TempDir(), "example-kiosk-capture")
		_ = os.RemoveAll(cfg.DataDir)
	}
	if err := kiosk.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "example-kiosk:", err)
		os.Exit(1)
	}
}

// workbench is the program: a counter of finished workpieces in a shift.
// Its states are made by the home screen, which is built first and stays,
// and read by the apps, the status bar and Control Center.
type workbench struct {
	goal    int
	started time.Time
	count   *gift.State[int]
	paused  *gift.State[bool]
	shifts  []shift
}

// shift is a shift of the history.
type shift struct {
	day   string
	name  string
	count int
}

func (w *workbench) states(ctx *gift.Context) {
	w.count = ctx.State("count", 37)
	w.paused = ctx.State("paused", false)
}

// home is the home screen: the count of the shift, large, with the buttons
// that count, and beside it the shift and the machine.
func (w *workbench) home(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
	w.states(ctx)
	count := ctx.Read(w.count)
	paused := ctx.Read(w.paused)
	compact := k.SizeClass(ctx) == kiosk.Compact
	pad, big, title := float32(22), float32(88), float32(24)
	if compact {
		pad, big, title = 14, 56, 18
	}
	glass := func(kids ...gift.View) gift.View {
		return ui.VStack(kids...).Gap(6).Padding(pad).Align(geom.Alignment{X: 0, Y: 0}).
			Background(k.GlassBackground(ctx)).Border(ui.Border{Width: 1, Color: ui.RGBA(255, 255, 255, 80)}).CornerRadius(26)
	}
	caption := func(s string) gift.View {
		return ui.Text(s).FontSize(13).Font(bold()).Foreground(ui.ColorSecondaryLabel)
	}
	frac := float64(count) / float64(w.goal)
	counter := glass(
		caption("WORKPIECES"),
		ui.HStack(
			ui.Text(fmt.Sprint(count)).FontSize(big).Font(bold()).Key("count"),
			ui.Text(fmt.Sprintf("of %d", w.goal)).FontSize(20).Foreground(ui.ColorSecondaryLabel),
		).Gap(12).Align(geom.Alignment{X: 0, Y: 0.8}),
		ui.ProgressBar(min(frac, 1)),
		ui.Text(fmt.Sprintf("%d%% of the shift's goal", int(frac*100))).FontSize(15).Foreground(ui.ColorSecondaryLabel),
		ui.Spacer(),
		ui.HStack(
			ui.Button(ui.Text("−").FontSize(30), func() { w.count.Set(max(w.count.Get()-1, 0)) }).Frame(88, 56).Key("minus"),
			ui.Button(ui.Text("+").FontSize(30), func() { w.count.Set(w.count.Get() + 1) }).Frame(160, 56).Key("plus"),
		).Gap(14),
	)
	elapsed := time.Since(w.started).Round(time.Minute)
	state, dot := "Running", ui.RGB(0x30, 0xD1, 0x58)
	if paused {
		state, dot = "Paused", ui.RGB(0xFF, 0x9F, 0x0A)
	}
	side := []gift.View{
		fill{child: glass(
			caption("SHIFT"),
			ui.Text("Early Shift").FontSize(title).Font(bold()),
			ui.Text(fmt.Sprintf("Since %s, %dh %02dm", w.started.Format("15:04"), int(elapsed.Hours()), int(elapsed.Minutes())%60)).
				FontSize(15).Foreground(ui.ColorSecondaryLabel),
		)},
		fill{child: glass(
			caption("MACHINE"),
			ui.HStack(ui.Box().Frame(10, 10).CornerRadius(5).Background(dot), ui.Text(state).FontSize(title).Font(bold())).
				Gap(10).Align(geom.Center),
			ui.Text("Pull down from the clock for its switch.").FontSize(15).Foreground(ui.ColorSecondaryLabel),
		)},
	}
	if compact {
		// Upright on a 5 inch panel: the counter over the machine.
		return ui.VStack(fill{child: counter}, side[1].(fill).child).Gap(12).
			PaddingInsets(geom.Insets{Left: 14, Right: 14, Top: 10, Bottom: 14})
	}
	return ui.HStack(fill{child: counter}.Flex(1.6), fill{child: ui.VStack(side...).Gap(18)}).Gap(18).
		PaddingInsets(geom.Insets{Left: 28, Right: 28, Top: 18, Bottom: 22})
}

// counter is the counter as an app, larger, with the goal of the shift.
func (w *workbench) counter(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
	count := ctx.Read(w.count)
	return ui.ZStack(ui.VStack(
		ui.Text("Workpieces").FontSize(22).Foreground(ui.ColorSecondaryLabel),
		ui.Text(fmt.Sprint(count)).FontSize(120).Font(bold()).Key("app.count"),
		ui.Text(fmt.Sprintf("of %d this shift", w.goal)).FontSize(17).Foreground(ui.ColorSecondaryLabel),
		ui.HStack(
			ui.Button(ui.Text("−").FontSize(32), func() { w.count.Set(max(w.count.Get()-1, 0)) }).Frame(96, 72).Key("app.minus"),
			ui.Button(ui.Text("+").FontSize(32), func() { w.count.Set(w.count.Get() + 1) }).Frame(200, 72).Key("app.plus"),
		).Gap(16),
	).Gap(12).Align(geom.Center)).Align(geom.Center).Background(ui.ColorBackground)
}

// history is the list of the shifts before this one.
func (w *workbench) history(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
	if w.shifts == nil {
		w.shifts = []shift{{"Yesterday", "Late Shift", 112}, {"Yesterday", "Early Shift", 126},
			{"Monday", "Late Shift", 98}, {"Monday", "Early Shift", 121}, {"Friday", "Early Shift", 117}}
	}
	var rows []gift.View
	for i, s := range w.shifts {
		rows = append(rows, ui.Row(s.name).Subtitle(s.day).Value(fmt.Sprintf("%d of %d", s.count, w.goal)).
			Key(fmt.Sprintf("shift.%d", i)))
	}
	return ui.VScroll(
		ui.Text("History").FontSize(28).Font(bold()),
		ui.List(rows...).Background(ui.ColorSurface).CornerRadius(12).Clip(true),
	).Gap(16).PaddingInsets(geom.Insets{Left: 24, Right: 24, Top: 12, Bottom: 24}).Background(ui.ColorBackground)
}

// status is the count in the status bar.
func (w *workbench) status(ctx *gift.Context, k *kiosk.Kiosk) []kiosk.StatusItem {
	if w.count == nil {
		return nil
	}
	return []kiosk.StatusItem{{Icon: outline.ChartMixed, Text: fmt.Sprintf("%d/%d", ctx.Read(w.count), w.goal)}}
}

func (w *workbench) togglePause(k *kiosk.Kiosk) { w.paused.Set(!w.paused.Get()) }

// floor is the count on the display of the shop floor, large and dark, in
// guided access: Control Center ends it, or starts a new shift, after the
// passcode.
func (w *workbench) floor(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
	count := ctx.Read(w.count)
	frac := float64(count) / float64(w.goal)
	white, grey := ui.RGB(255, 255, 255), ui.RGB(0x9A, 0x9A, 0xA4)
	return ui.ZStack(ui.VStack(
		ui.Text("EARLY SHIFT").FontSize(18).Font(bold()).Foreground(grey),
		ui.Text(fmt.Sprint(count)).FontSize(200).Font(bold()).Foreground(white).Key("floor.count"),
		ui.Text(fmt.Sprintf("of %d workpieces", w.goal)).FontSize(28).Foreground(grey),
		ui.ProgressBar(min(frac, 1)).Frame(480, geom.Unbounded()),
	).Gap(10).Align(geom.Center)).Align(geom.Center).Background(ui.RGB(0x10, 0x12, 0x18))
}

func (w *workbench) newShift(k *kiosk.Kiosk) {
	w.shifts = append([]shift{{"Today", "Early Shift", w.count.Get()}}, w.shifts...)
	w.count.Set(0)
	w.started = time.Now()
}

// settings is the page of the program in the settings.
func (w *workbench) settings(ctx *gift.Context, k *kiosk.Kiosk) gift.View {
	g := ctx.State("goal", w.goal)
	ctx.Read(g)
	return ui.VStack(
		ui.Text("GOAL").FontSize(13).Foreground(ui.ColorSecondaryLabel),
		ui.List(ui.Row("Workpieces per Shift").Accessory(ui.Stepper(float64(g.Get()), func(v float64) {
			w.goal = int(v)
			g.Set(w.goal)
			// The home screen shows the goal too.
			w.count.Set(w.count.Get())
		}).Range(10, 500).Step(10))).Background(ui.ColorSurface).CornerRadius(10),
	).Gap(6).Align(geom.Alignment{X: 0, Y: 0})
}

// fill lays its child out in all the room a stack offers it, along and
// across, where the child would take only what it needs.
type fill struct {
	child gift.View
	flex  float32
}

var fillType = gift.RegisterType("example-kiosk.fill")

func (fill) ViewType() gift.TypeID { return fillType }

func (f fill) Build(*gift.BuildContext) gift.Element {
	return gift.Element{Layouter: fillLayout{}, Children: []gift.View{f.child}, Flex: max(f.flex, 1)}
}

// Flex sets the share of the room it takes beside others that fill.
func (f fill) Flex(v float32) fill { f.flex = v; return f }

type fillLayout struct{}

func (fillLayout) Layout(ctx *gift.LayoutContext, c geom.Constraints) geom.Size {
	size := c.Constrain(c.Max)
	ctx.Measure(0, geom.Tight(size))
	ctx.Place(0, geom.Point{})
	return size
}

// bold is the bold face of the default font.
func bold() ui.Font {
	if f, ok := ui.ResolveFont(ui.FontQuery{Family: inter.Family, Weight: ui.WeightBold}); ok {
		return f
	}
	return ui.DefaultFont()
}
