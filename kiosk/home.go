package kiosk

import (
	"fmt"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/render"
	"github.com/worldiety/gift/ui"
)

// metrics are the measures of the frame in a size class: a 7 or 10 inch
// panel in Regular, a 5 inch one in Compact.
type metrics struct {
	// status is the height of the status bar, and text the size of its
	// text.
	status, text float32
	// icon is the size of an icon in the dock, cell the width of its place
	// with the title under it, label the height of the title, zero without
	// titles; gap is between two places, pad around them, dockBottom below
	// the dock.
	icon, cell, label, gap, pad, dockBottom float32
	// homeBar is the height of the strip at the bottom of an app that holds
	// the home bar.
	homeBar float32
	// panel is the width of Control Center, zero for the width of the
	// window less a margin.
	panel float32
}

func metricsOf(sc SizeClass) metrics {
	if sc == Compact {
		return metrics{status: 28, text: 13, icon: 46, cell: 46, gap: 14, pad: 10, dockBottom: 8, homeBar: 18}
	}
	return metrics{status: 34, text: 15, icon: 58, cell: 82, label: 18, gap: 6, pad: 12, dockBottom: 14, homeBar: 22, panel: 600}
}

// dockSize is the size of the dock of n apps.
func (m metrics) dockSize(n int) geom.Size {
	w := 2*m.pad + float32(n)*m.cell + float32(max(n-1, 0))*m.gap
	h := 2*m.pad + m.icon
	if m.label > 0 {
		h += m.label + 4
	}
	return geom.Sz(w, h)
}

// iconRect is where the icon of app i of n sits in a window of size w,
// which an app grows out of when it opens and shrinks into when it closes.
func (m metrics) iconRect(w geom.Size, i, n int) geom.Rect {
	d := m.dockSize(n)
	x := (w.W-d.W)/2 + m.pad + float32(i)*(m.cell+m.gap) + (m.cell-m.icon)/2
	y := w.H - m.dockBottom - d.H + m.pad
	return geom.Rc(x, y, x+m.icon, y+m.icon)
}

// The colours of the default wallpaper, from the top to the bottom.
var (
	wallLight = [2]ui.Color{ui.RGB(0xB4, 0xCB, 0xE8), ui.RGB(0xF4, 0xDD, 0xCB)}
	wallDark  = [2]ui.Color{ui.RGB(0x14, 0x1A, 0x2E), ui.RGB(0x3D, 0x27, 0x35)}
)

// wallpaper is the program's, or a gradient in the colours of the theme in
// force, which a change of the theme builds again.
func (k *Kiosk) wallpaper(ctx *gift.Context) gift.View {
	if k.cfg.Wallpaper != nil {
		return k.cfg.Wallpaper(ctx, k)
	}
	c := wallLight
	if ui.CurrentTheme().IsDark() {
		c = wallDark
	}
	return ui.Box().Background(ui.LinearGradient(c[0], c[1]))
}

// home is the program's home screen.
func (k *Kiosk) home(ctx *gift.Context) gift.View {
	if k.cfg.Home == nil {
		return ui.Spacer()
	}
	return k.cfg.Home(ctx, k)
}

// dockApp is an app as the dock and Control Center show it: the program's,
// or Settings.
func (k *Kiosk) dockApp(i int) App {
	if i < len(k.cfg.Apps) {
		a := k.cfg.Apps[i]
		if a.Tint == (ui.Color{}) {
			a.Tint = tintTeal
		}
		return a
	}
	return App{Title: "Settings", Icon: outline.Cog, Tint: tintGray}
}

// dock is the glass shelf at the bottom of the home screen with the icons of
// the apps and of Settings.
func (k *Kiosk) dock(ctx *gift.Context, m metrics) gift.View {
	n := k.settingsApp() + 1
	var items []gift.View
	for i := range n {
		a := k.dockApp(i)
		cell := []gift.View{appIcon(a.Icon, a.Tint, m.icon)}
		if m.label > 0 {
			cell = append(cell, ui.Text(a.Title).FontSize(12).MaxLines(1).Foreground(ui.ColorLabel))
		}
		items = append(items, ui.Button(ui.VStack(cell...).Gap(4).Align(geom.Center), func() { k.Open(i) }).
			Background(ui.ColorClear).Border(ui.Border{}).Padding(0).Frame(m.cell, m.dockSize(n).H-2*m.pad).
			Label(a.Title).Key(dockKey(i, n)))
	}
	return ui.HStack(items...).Gap(m.gap).Padding(m.pad).
		Background(ui.Glass()).
		Border(ui.Border{Width: 1, Color: ui.RGBA(255, 255, 255, 90)}).
		CornerRadius(m.icon*0.45 + m.pad).
		Shadow(ui.Shadow{Blur: 24, OffsetY: 6, Color: ui.RGBA(0, 0, 0, 40)}).
		Key("kiosk.dock")
}

// dockKey is the key of the icon of app i of n in the dock, that of
// Settings kiosk.dock.settings.
func dockKey(i, n int) string {
	if i == n-1 {
		return "kiosk.dock.settings"
	}
	return fmt.Sprintf("kiosk.dock.%d", i)
}

// appIcon is the white symbol on a coloured, rounded square of an app.
func appIcon(sym ui.Symbol, tint ui.Color, size float32) gift.View {
	return ui.ZStack(ui.Icon(sym).Size(size*0.5).Foreground(ui.RGB(255, 255, 255))).
		Align(geom.Center).Frame(size, size).Background(tint).CornerRadius(size * 0.225)
}

// appView is app i in the room an app has: below the status bar and above
// the home bar, on its own background.
func (k *Kiosk) appView(i int, m metrics) gift.View {
	var body gift.View
	if i == k.settingsApp() {
		body = gift.Component("kiosk.settings", func(ctx *gift.Context) gift.View {
			ctx.Read(k.nav.path)
			sc := Compact
			if m.panel > 0 {
				sc = Regular
			}
			return k.settings(ctx, k.nav.navi, sc)
		})
	} else {
		a := k.cfg.Apps[i]
		body = gift.Component(fmt.Sprintf("kiosk.app.%d", i), func(ctx *gift.Context) gift.View { return a.View(ctx, k) })
	}
	return ui.VStack(
		ui.Box().Frame(1, m.status),
		fill{body},
		ui.Box().Frame(1, m.homeBar),
	).Gap(0).Background(ui.ColorBackground)
}

// The durations of an app growing out of the dock and shrinking back.
const (
	appOpen  = 380 * time.Millisecond
	appClose = 300 * time.Millisecond
)

// appLayer is app i over the home screen: growing out of its icon when it
// comes to the front, shrinking into it when it goes back, hidden behind
// the home screen otherwise.
func (k *Kiosk) appLayer(i int, front, shown bool, m metrics) gift.View {
	return appLayer{i: i, n: k.settingsApp() + 1, front: front, shown: shown, m: m, tint: k.dockApp(i).Tint,
		closed: func() {
			if k.nav.closing.Get() == i {
				k.nav.closing.Set(-1)
			}
		},
		child: k.appView(i, m)}
}

type appLayer struct {
	i, n         int
	front, shown bool
	m            metrics
	tint         ui.Color
	closed       func()
	child        gift.View
}

var appLayerType = gift.RegisterType("kiosk.appLayer")

func (appLayer) ViewType() gift.TypeID { return appLayerType }

func (a appLayer) Build(*gift.BuildContext) gift.Element {
	n := &appNode{a: a}
	return gift.Element{Key: fmt.Sprintf("kiosk.layer.%d", a.i), Layouter: n, Painter: n, Interactor: n,
		Hidden: !a.shown, Children: []gift.View{a.child}, Flex: 1}
}

// appState is what a layer keeps across builds: whether it was in front at
// the last layout, and since when.
type appState struct {
	seen  bool
	front bool
	since time.Duration
}

type appNode struct{ a appLayer }

func (n *appNode) Layout(ctx *gift.LayoutContext, c geom.Constraints) geom.Size {
	st := ctx.Retained[appState]()
	if !st.seen || st.front != n.a.front {
		st.seen, st.front, st.since = true, n.a.front, max(ctx.Now(), 1)
		if n.a.front {
			ctx.Animate(appOpen)
		} else {
			ctx.Animate(appClose)
			ctx.After(appClose)
		}
	}
	size := c.Constrain(c.Max)
	ctx.Measure(0, geom.Tight(size))
	ctx.Place(0, geom.Point{})
	return size
}

// phase is how far the app is out of its icon, from 0 in the dock to 1 on
// the whole screen, eased.
func (n *appNode) phase(now time.Duration, st *appState) float32 {
	d := appOpen
	if !st.front {
		d = appClose
	}
	t := min(float32(now-st.since)/float32(d), 1)
	e := 1 - (1-t)*(1-t)*(1-t) // ease out
	if !st.front {
		e = 1 - e
	}
	return e
}

func (n *appNode) Paint(ctx *gift.PaintContext) {
	st := ctx.Retained[appState]()
	b := ctx.Bounds()
	f := n.phase(ctx.Now(), st)
	if f >= 1 && st.front {
		ctx.PaintChildren()
		return
	}
	icon := n.a.m.iconRect(b.Size(), n.a.i, n.a.n).Translate(b.Min)
	// The picture of the app grows from the icon, in the proportions of the
	// screen, its centre moving from the icon's to the screen's; the icon's
	// colour lies over it and fades as it grows.
	s := lerp(icon.Width()/b.Width(), 1, f)
	c := geom.Pt(lerp(icon.Min.X+icon.Width()/2, b.Min.X+b.Width()/2, f), lerp(icon.Min.Y+icon.Height()/2, b.Min.Y+b.Height()/2, f))
	w, h := b.Width()*s, b.Height()*s
	r := geom.Rc(c.X-w/2, c.Y-h/2, c.X+w/2, c.Y+h/2)
	radius := lerp(n.a.m.icon*0.225, 0, f)
	ctx.Add(render.Op{Kind: render.OpShadow, Bounds: r.Translate(geom.Pt(0, 8)), Color: ui.Fade(ui.RGBA(0, 0, 0, 60), f), CornerRadius: radius, Blur: 30})
	// A clip is in device pixels, the rectangle in the node's.
	db := ctx.DeviceBounds()
	k := db.Width() / b.Width()
	ctx.PushClip(geom.Rc(db.Min.X+(r.Min.X-b.Min.X)*k, db.Min.Y+(r.Min.Y-b.Min.Y)*k,
		db.Min.X+(r.Max.X-b.Min.X)*k, db.Min.Y+(r.Max.Y-b.Min.Y)*k))
	ctx.PushTransform(geom.Translate(geom.Pt(-b.Min.X, -b.Min.Y)).Mul(geom.Scale(s, s)).Mul(geom.Translate(r.Min)))
	ctx.PaintChildren()
	ctx.PopTransform()
	ctx.PopClip()
	if tint := 1 - min(f*2.5, 1); tint > 0 {
		ctx.Add(render.Op{Kind: render.OpFillRoundRect, Bounds: r, Color: ui.Fade(n.a.tint, tint), CornerRadius: radius})
	}
	ctx.Animate(16 * time.Millisecond)
}

// HandleEvent tells the kiosk that the app is back in the dock, once it has
// shrunk into it.
func (n *appNode) HandleEvent(ctx *gift.EventContext, e gift.Event) bool {
	st := ctx.Retained[appState]()
	if e.Kind == gift.EventTimer && !st.front && ctx.Now()-st.since >= appClose-time.Millisecond {
		n.a.closed()
		return true
	}
	return false
}

func lerp(a, b, f float32) float32 { return a + (b-a)*f }

// statusBar is the time and the date on the left, the program's items and
// the network on the right. Over an app the text is that of the app's
// background.
func (k *Kiosk) statusBar(ctx *gift.Context, m metrics, inApp bool) gift.View {
	tick := ctx.Read(k.nav.tick)
	ifs := use(ctx, k, "ifaces", k.sys.Interfaces)
	seen := ctx.State("seen", tick)
	if seen.Get() != tick {
		seen.Set(tick)
		ifs.reload()
	}
	now := time.Now()
	fg := ui.ColorLabel
	left := ui.HStack(
		ui.Text(now.Format("15:04")).FontSize(m.text).Font(bold()).Foreground(fg).Key("kiosk.clock"),
		ui.Text(now.Format("Mon 2 Jan")).FontSize(m.text).Foreground(fg),
	).Gap(8).Align(geom.Center)
	var right []gift.View
	if k.cfg.Status != nil {
		for _, it := range k.cfg.Status(ctx, k) {
			var kids []gift.View
			if !it.Icon.IsZero() {
				tint := it.Tint
				if tint == (ui.Color{}) {
					tint = fg
				}
				kids = append(kids, ui.Icon(it.Icon).Size(m.text+1).Foreground(tint))
			}
			if it.Text != "" {
				kids = append(kids, ui.Text(it.Text).FontSize(m.text).Font(bold()).Foreground(fg).MaxLines(1))
			}
			right = append(right, ui.HStack(kids...).Gap(4).Align(geom.Center))
		}
	}
	for _, i := range ifs.val {
		switch {
		case i.Kind == system.Ethernet && i.State == system.Connected:
			right = append(right, ui.Icon(networkSymbol).Size(m.text+1).Foreground(fg).Key("kiosk.status.ethernet"))
		case i.Kind == system.Wifi && i.Enabled:
			c := fg
			if i.SSID == "" {
				c = ui.Fade(fg, 0.35)
			}
			right = append(right, ui.Icon(wifiSymbol).Size(m.text+3).Foreground(c).Key("kiosk.status.wifi"))
		}
	}
	return ui.HStack(
		left, ui.Spacer(),
		ui.HStack(right...).Gap(14).Align(geom.Center),
		ticker{minute: now.Unix() / 60, fire: func() { k.nav.tick.Set(k.nav.tick.Get() + 1) }},
	).Align(geom.Center).PaddingInsets(geom.Insets{Left: 22, Right: 22}).Frame(geom.Unbounded(), m.status)
}

// ticker fires at the start of the next minute: the clock of the status
// bar, which changes nothing else and is new each minute.
type ticker struct {
	minute int64
	fire   func()
}

var tickerType = gift.RegisterType("kiosk.ticker")

func (ticker) ViewType() gift.TypeID { return tickerType }

func (t ticker) Build(*gift.BuildContext) gift.Element {
	n := &tickerNode{t: t}
	return gift.Element{Layouter: n, Interactor: n}
}

type tickerNode struct{ t ticker }

func (n *tickerNode) Layout(ctx *gift.LayoutContext, c geom.Constraints) geom.Size {
	next := time.Unix((n.t.minute+1)*60, 0)
	ctx.After(max(time.Until(next), 0) + 50*time.Millisecond)
	return c.Constrain(geom.Size{})
}

func (n *tickerNode) HandleEvent(_ *gift.EventContext, e gift.Event) bool {
	if e.Kind == gift.EventTimer && time.Now().Unix()/60 > n.t.minute {
		n.t.fire()
		return true
	}
	return false
}

// homeBar is the bar at the bottom of an app: swiped up, or tapped, it
// sends the app back into the dock.
type homeBar struct {
	k *Kiosk
	m metrics
}

var homeBarType = gift.RegisterType("kiosk.homeBar")

func (homeBar) ViewType() gift.TypeID { return homeBarType }

func (h homeBar) Build(*gift.BuildContext) gift.Element {
	n := &homeBarNode{h: h, c: ui.ResolveColor(ui.ColorLabel)}
	return gift.Element{Key: "kiosk.homebar", Label: "Home", Layouter: n, Painter: n, Interactor: n}
}

type homeBarState struct {
	pressed bool
	from    float32
	done    bool
}

type homeBarNode struct {
	h homeBar
	c ui.Color
}

func (n *homeBarNode) Layout(_ *gift.LayoutContext, c geom.Constraints) geom.Size {
	return c.Constrain(geom.Sz(min(c.Max.W, 320), n.h.m.homeBar))
}

func (n *homeBarNode) Paint(ctx *gift.PaintContext) {
	b := ctx.Bounds()
	w := min(b.Width()*0.5, 140)
	y := b.Min.Y + b.Height()/2
	r := geom.Rc(b.Min.X+(b.Width()-w)/2, y-2.5, b.Min.X+(b.Width()+w)/2, y+2.5)
	ctx.Add(render.Op{Kind: render.OpFillRoundRect, Bounds: r, Color: ui.Fade(n.c, 0.55), CornerRadius: 2.5})
}

func (n *homeBarNode) HandleEvent(ctx *gift.EventContext, e gift.Event) bool {
	st := ctx.Retained[homeBarState]()
	switch e.Kind {
	case gift.EventPointerDown:
		st.pressed, st.from, st.done = true, e.Pos.Y, false
		return true
	case gift.EventPointerMove:
		if st.pressed && !st.done && st.from-e.Pos.Y > 24 {
			st.done = true
			n.h.k.Home()
		}
		return st.pressed
	case gift.EventPointerUp, gift.EventPointerCancel:
		if !st.pressed {
			return false
		}
		st.pressed = false
		if !st.done && e.Kind == gift.EventPointerUp && e.Inside {
			n.h.k.Home()
		}
		return true
	}
	return false
}
