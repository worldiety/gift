package kiosk

import (
	"fmt"
	"math"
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
	dark := ui.CurrentTheme().IsDark()
	c := wallLight
	if dark {
		c = wallDark
	}
	return wallView{top: c[0], bottom: c[1]}
}

// wallView is the default wallpaper: a vertical gradient drawn as a
// picture, a texture two pixels wide that the GPU stretches to the screen.
// The glass of the dock and of the program's cards blurs a picture once and
// keeps it (see backend/ebiten/backdrop.go); over a gradient drawn as a
// gradient every pane read the screen back every frame, which on a Raspberry
// Pi 5 with a 10 inch panel cost a third of the frame. Until the texture is
// resident it draws the gradient itself.
type wallView struct{ top, bottom ui.Color }

var wallType = gift.RegisterType("kiosk.wall")

func (wallView) ViewType() gift.TypeID { return wallType }

func (v wallView) Build(*gift.BuildContext) gift.Element {
	n := &wallNode{v: v}
	return gift.Element{Layouter: n, Painter: n}
}

type wallNode struct{ v wallView }

// wallTextures are the uploaded gradients by their colours, one per
// appearance, so that a wallpaper built again finds its texture and the
// glass its blurred copy.
var wallTextures = map[[2]ui.Color]render.ImageHandle{}

// wallSteps is the height of the texture: steps of the colour, not of the
// screen; the linear filter blends between them.
const wallSteps = 256

func (n *wallNode) Layout(_ *gift.LayoutContext, c geom.Constraints) geom.Size {
	return c.Constrain(c.Max)
}

func (n *wallNode) Paint(ctx *gift.PaintContext) {
	b := ctx.Bounds()
	if id, ok := n.texture(ctx.Images()); ok {
		ctx.Add(render.Op{Kind: render.OpImage, Bounds: b, Color: render.RGB(255, 255, 255), Image: id})
		return
	}
	ctx.Add(render.Op{Kind: render.OpFillRect, Bounds: b, Color: n.v.top,
		Material: ctx.AddMaterial(render.LinearGradient(n.v.top, n.v.bottom).Material())})
}

// texture uploads the gradient once and returns it while it is resident.
func (n *wallNode) texture(im render.Images) (render.ImageID, bool) {
	if im == nil {
		return 0, false
	}
	key := [2]ui.Color{n.v.top, n.v.bottom}
	if h, ok := wallTextures[key]; ok {
		if id, ok := im.Resolve(h); ok {
			return id, true
		}
		delete(wallTextures, key)
	}
	px := make([]byte, 2*4*wallSteps)
	ch := func(a, b float32, t float32) byte { return byte(math.Round(float64(a+(b-a)*t) * 255)) }
	for y := range wallSteps {
		t := float32(y) / (wallSteps - 1)
		r, g, bl := ch(n.v.top.R, n.v.bottom.R, t), ch(n.v.top.G, n.v.bottom.G, t), ch(n.v.top.B, n.v.bottom.B, t)
		copy(px[y*8:], []byte{r, g, bl, 255, r, g, bl, 255})
	}
	h, ok := im.Acquire(render.Pixels{Pix: px, W: 2, H: wallSteps, Stride: 8})
	if !ok {
		return 0, false
	}
	wallTextures[key] = h
	return h.ID, true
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
	return App{Title: k.tr(txtSettings), Icon: outline.Cog, Tint: tintGray}
}

// dock is the glass shelf at the bottom of the home screen with the icons of
// the apps and of Settings.
func (k *Kiosk) dock(ctx *gift.Context, m metrics) gift.View {
	_, n, _ := k.dockSlot(k.settingsApp())
	var items []gift.View
	for i := 0; i <= k.settingsApp(); i++ {
		if _, _, ok := k.dockSlot(i); !ok {
			continue
		}
		a := k.dockApp(i)
		cell := []gift.View{appIcon(a.Icon, a.Tint, m.icon)}
		if m.label > 0 {
			cell = append(cell, ui.Text(k.text(a.Title)).FontSize(12).MaxLines(1).Foreground(ui.ColorLabel))
		}
		items = append(items, ui.Button(ui.VStack(cell...).Gap(4).Align(geom.Center), func() { k.Open(i) }).
			Background(ui.ColorClear).Border(ui.Border{}).Padding(0).Frame(m.cell, m.dockSize(n).H-2*m.pad).
			Label(k.text(a.Title)).Key(k.dockKey(i)))
	}
	border := ui.RGBA(255, 255, 255, 90)
	if k.Appearance(ctx).ReduceTransparency {
		border = ui.ColorSeparator
	}
	return ui.HStack(items...).Gap(m.gap).Padding(m.pad).
		Background(k.GlassBackground(ctx)).
		Border(ui.Border{Width: 1, Color: border}).
		CornerRadius(m.icon*0.45 + m.pad).
		Shadow(ui.Shadow{Blur: 24, OffsetY: 6, Color: ui.RGBA(0, 0, 0, 40)}).
		Key("kiosk.dock")
}

// dockKey is the key of the icon of app i in the dock, that of Settings
// kiosk.dock.settings.
func (k *Kiosk) dockKey(i int) string {
	if i == k.settingsApp() {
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
	v := ui.VStack(
		ui.Box().Frame(1, m.status),
		fill{body},
		ui.Box().Frame(1, m.homeBar),
	).Gap(0)
	return k.withBackdrop(i, v)
}

// withBackdrop lays v over the backdrop of app i on the whole screen, see
// [App.Backdrop], or over the background colour of the theme.
func (k *Kiosk) withBackdrop(i int, v ui.Stack) gift.View {
	if i >= len(k.cfg.Apps) || k.cfg.Apps[i].Backdrop == nil {
		return v.Background(ui.ColorBackground)
	}
	a := k.cfg.Apps[i]
	return ui.ZStack(
		fill{gift.Component(fmt.Sprintf("kiosk.backdrop.%d", i), func(ctx *gift.Context) gift.View { return a.Backdrop(ctx, k) })},
		fill{v},
	).Align(geom.TopLeading).Background(ui.ColorBackground)
}

// The durations of an app growing out of the dock, shrinking back, and
// going back to its place when the home bar was not pulled far enough.
const (
	appOpen   = 380 * time.Millisecond
	appClose  = 300 * time.Millisecond
	appReturn = 260 * time.Millisecond
)

// dockSlot is the place of app i in the dock and how many apps the dock
// has; ok is false for an app the dock does not show.
func (k *Kiosk) dockSlot(i int) (slot, n int, ok bool) {
	for j := 0; j <= k.settingsApp(); j++ {
		if j < len(k.cfg.Apps) && k.cfg.Apps[j].Hidden {
			continue
		}
		if j == i {
			slot, ok = n, true
		}
		n++
	}
	return slot, n, ok
}

// appLayer is app i over the home screen: growing out of its icon when it
// comes to the front, shrinking into it when it goes back, hidden behind
// the home screen otherwise. In front, it has the home bar at its bottom.
func (k *Kiosk) appLayer(i int, front, shown bool, m metrics) gift.View {
	slot, n, ok := k.dockSlot(i)
	return appLayer{i: i, slot: slot, n: n, inDock: ok, front: front, shown: shown, m: m, tint: k.dockApp(i).Tint,
		label: k.tr(txtHome), home: k.Home, dark: i < len(k.cfg.Apps) && k.cfg.Apps[i].Dark,
		closed: func() {
			if k.nav.closing.Get() == i {
				k.nav.closing.Set(-1)
			}
		},
		child: k.appView(i, m)}
}

type appLayer struct {
	i, slot, n   int
	inDock       bool
	front, shown bool
	m            metrics
	tint         ui.Color
	dark         bool
	label        string
	home, closed func()
	child        gift.View
}

var appLayerType = gift.RegisterType("kiosk.appLayer")

func (appLayer) ViewType() gift.TypeID { return appLayerType }

func (a appLayer) Build(*gift.BuildContext) gift.Element {
	n := &appNode{a: a, bar: ui.ResolveColor(ui.ColorLabel)}
	if a.dark {
		n.bar = ui.RGB(255, 255, 255)
	}
	return gift.Element{Key: fmt.Sprintf("kiosk.layer.%d", a.i), Label: a.label, Layouter: n, Painter: n, Interactor: n,
		Hidden: !a.shown, Children: []gift.View{a.child}, Flex: 1}
}

// pic is where the picture of an app is: its centre, and its scale against
// the whole window.
type pic struct {
	c geom.Point
	s float32
}

func (p pic) lerp(q pic, f float32) pic {
	return pic{c: geom.Pt(lerp(p.c.X, q.c.X, f), lerp(p.c.Y, q.c.Y, f)), s: lerp(p.s, q.s, f)}
}

// appState is what a layer keeps across builds: whether it was in front at
// the last layout, the movement of its picture, and the finger on its home
// bar.
type appState struct {
	seen  bool
	front bool

	from, to pic
	since    time.Duration
	dur      time.Duration

	pressed, dragging bool
	start, last       geom.Point
	lastT             time.Duration
	vel               float32 // upwards, in pixels a second
	cur               pic
}

type appNode struct {
	a   appLayer
	bar ui.Color
}

// full is the picture on the whole window b, icon that of the icon in the
// dock, or a small one in the middle for an app the dock does not show.
func (n *appNode) full(b geom.Rect) pic {
	return pic{c: geom.Pt(b.Min.X+b.Width()/2, b.Min.Y+b.Height()/2), s: 1}
}

func (n *appNode) icon(b geom.Rect) pic {
	if !n.a.inDock {
		return pic{c: n.full(b).c, s: 0.3}
	}
	r := n.a.m.iconRect(b.Size(), n.a.slot, n.a.n).Translate(b.Min)
	return pic{c: geom.Pt(r.Min.X+r.Width()/2, r.Min.Y+r.Height()/2), s: r.Width() / b.Width()}
}

// at is where the picture is at now.
func (n *appNode) at(st *appState, now time.Duration) pic {
	if st.dragging {
		return st.cur
	}
	if st.dur <= 0 {
		return st.to
	}
	t := min(float32(now-st.since)/float32(st.dur), 1)
	e := 1 - (1-t)*(1-t)*(1-t) // ease out
	return st.from.lerp(st.to, e)
}

// move starts the movement of the picture from where it is to to.
func (n *appNode) move(st *appState, now time.Duration, from, to pic, d time.Duration) {
	st.from, st.to, st.since, st.dur = from, to, max(now, 1), d
}

func (n *appNode) Layout(ctx *gift.LayoutContext, c geom.Constraints) geom.Size {
	st := ctx.Retained[appState]()
	size := c.Constrain(c.Max)
	b := geom.Rect{Max: geom.Pt(size.W, size.H)}
	now := ctx.Now()
	switch {
	case !st.seen && n.a.front:
		n.move(st, now, n.icon(b), n.full(b), appOpen)
		ctx.Animate(appOpen)
	case !st.seen:
		n.move(st, now, n.icon(b), n.icon(b), 0)
	case st.front != n.a.front && n.a.front:
		from := n.icon(b)
		if now-st.since < st.dur {
			from = n.at(st, now) // turned round on its way into the dock
		}
		n.move(st, now, from, n.full(b), appOpen)
		ctx.Animate(appOpen)
	case st.front != n.a.front:
		st.dragging, st.pressed = false, false
		n.move(st, now, n.at(st, now), n.icon(b), appClose)
		ctx.Animate(appClose)
		ctx.After(appClose)
	}
	st.seen, st.front = true, n.a.front
	ctx.Measure(0, geom.Tight(size))
	ctx.Place(0, geom.Point{})
	return size
}

func (n *appNode) Paint(ctx *gift.PaintContext) {
	st := ctx.Retained[appState]()
	b := ctx.Bounds()
	now := ctx.Now()
	// The pictures are relative to the node, as the layout computed them.
	lb := geom.Rect{Max: geom.Pt(b.Width(), b.Height())}
	p := n.at(st, now)
	full := n.full(lb)
	if !st.dragging && now-st.since >= st.dur && p.s >= 1 {
		ctx.PaintChildren()
		n.paintBar(ctx, b)
		return
	}
	icon := n.icon(lb)
	// How far the picture is from the icon, 0 there and 1 on the window.
	f := min(max((p.s-icon.s)/max(full.s-icon.s, 1e-3), 0), 1)
	w, h := b.Width()*p.s, b.Height()*p.s
	r := geom.Rc(p.c.X-w/2, p.c.Y-h/2, p.c.X+w/2, p.c.Y+h/2).Translate(b.Min)
	iconR := n.a.m.icon * 0.225
	radius := iconR*(1-f) + 30*min(1, 4*(1-f))*f
	ctx.Add(render.Op{Kind: render.OpShadow, Bounds: r.Translate(geom.Pt(0, 8)), Color: ui.Fade(ui.RGBA(0, 0, 0, 60), f), CornerRadius: radius, Blur: 30})
	// The app is a layer with the corners of the tile: without them the
	// corners of its square background stood out around the icon. The
	// rectangle clip is for a layer drawn through, which has no corners; a
	// clip is in device pixels, the rectangle in the node's.
	db := ctx.DeviceBounds()
	k := db.Width() / b.Width()
	ctx.PushClip(geom.Rc(db.Min.X+(r.Min.X-b.Min.X)*k, db.Min.Y+(r.Min.Y-b.Min.Y)*k,
		db.Min.X+(r.Max.X-b.Min.X)*k, db.Min.Y+(r.Max.Y-b.Min.Y)*k))
	ctx.PushTransform(geom.Translate(geom.Pt(-b.Min.X, -b.Min.Y)).Mul(geom.Scale(p.s, p.s)).Mul(geom.Translate(r.Min)))
	// Under the zoom the layer is the whole node, its radius that of the
	// tile before the zoom.
	ctx.PushLayer(b, radius/max(p.s, 1e-3))
	ctx.PaintChildren()
	ctx.PopLayer()
	ctx.PopTransform()
	ctx.PopClip()
	if tint := 1 - min(f*2.5, 1); tint > 0 {
		ctx.Add(render.Op{Kind: render.OpFillRoundRect, Bounds: r, Color: ui.Fade(n.a.tint, tint), CornerRadius: radius})
	}
	if !st.dragging {
		ctx.Animate(16 * time.Millisecond)
	}
}

// paintBar draws the home bar at the bottom of the app in front.
func (n *appNode) paintBar(ctx *gift.PaintContext, b geom.Rect) {
	if !n.a.front {
		return
	}
	w := min(b.Width()*0.4, 140)
	y := b.Max.Y - n.a.m.homeBar/2
	r := geom.Rc(b.Min.X+(b.Width()-w)/2, y-2.5, b.Min.X+(b.Width()+w)/2, y+2.5)
	ctx.Add(render.Op{Kind: render.OpFillRoundRect, Bounds: r, Color: ui.Fade(n.bar, 0.55), CornerRadius: 2.5})
}

// HandleEvent follows the finger on the home bar, at the bottom of the app
// in front: the picture of the app shrinks and goes up with it. Let go far
// enough up, or thrown up, the app goes back into the dock, and short of
// that it goes back to its place; a tap on the bar sends it to the dock too.
// Once the app is back in the dock, it tells the kiosk.
func (n *appNode) HandleEvent(ctx *gift.EventContext, e gift.Event) bool {
	st := ctx.Retained[appState]()
	now := ctx.Now()
	db := ctx.DeviceBounds()
	b := ctx.Bounds()
	switch e.Kind {
	case gift.EventTimer:
		if !st.front && now-st.since >= appClose-time.Millisecond {
			n.a.closed()
		}
		return true
	case gift.EventPointerDown:
		if !n.a.front || e.Pos.Y < db.Max.Y-n.a.m.homeBar-10 {
			return false
		}
		st.pressed, st.dragging = true, false
		st.start, st.last, st.lastT, st.vel = e.Pos, e.Pos, now, 0
		return true
	case gift.EventPointerMove:
		if !st.pressed {
			return false
		}
		up := st.start.Y - e.Pos.Y
		if !st.dragging {
			if up < 10 && up > -10 {
				return true
			}
			st.dragging = true
		}
		if dt := now - st.lastT; dt > 0 {
			v := (st.last.Y - e.Pos.Y) / float32(dt.Seconds())
			st.vel = 0.6*v + 0.4*st.vel
		}
		st.last, st.lastT = e.Pos, now
		up = max(up, 0)
		w, h := b.Width(), b.Height()
		s := 1 - 0.55*min(up/(h*0.7), 1)
		// The bottom of the picture stays under the finger.
		st.cur = pic{c: geom.Pt(w/2+(e.Pos.X-st.start.X)*0.5, h-up-s*h/2), s: s}
		ctx.Repaint()
		return true
	case gift.EventPointerUp, gift.EventPointerCancel:
		if !st.pressed {
			return false
		}
		st.pressed = false
		if !st.dragging {
			if e.Kind == gift.EventPointerUp {
				n.a.home()
			}
			return true
		}
		st.dragging = false
		if now-st.lastT > 80*time.Millisecond {
			st.vel = 0
		}
		up := st.start.Y - st.last.Y
		local := geom.Rect{Max: geom.Pt(b.Width(), b.Height())}
		if e.Kind == gift.EventPointerUp && (up > 0.12*b.Height() || st.vel > 600) {
			// The layout that the kiosk's state brings sends the picture from
			// where the finger left it into the dock.
			n.move(st, now, st.cur, st.cur, 0)
			n.a.home()
		} else {
			n.move(st, now, st.cur, n.full(local), appReturn)
			ctx.Animate(appReturn)
		}
		ctx.Repaint()
		return true
	}
	return false
}

func lerp(a, b, f float32) float32 { return a + (b-a)*f }

// statusBar is the time and the date on the left, the program's items and
// the network on the right, in light text over a dark app.
func (k *Kiosk) statusBar(ctx *gift.Context, m metrics, light bool) gift.View {
	tick := ctx.Read(k.nav.tick)
	ifs := use(ctx, k, "ifaces", k.sys.Interfaces)
	seen := ctx.State("seen", tick)
	if seen.Get() != tick {
		seen.Set(tick)
		ifs.reload()
	}
	now := time.Now()
	fg := ui.ColorLabel
	if light {
		fg = ui.RGB(255, 255, 255)
	}
	left := ui.HStack(
		ui.Text(now.Format("15:04")).FontSize(m.text).Font(bold()).Foreground(fg).Key("kiosk.clock"),
		ui.Text(k.dateShort(now)).FontSize(m.text).Foreground(fg),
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
				kids = append(kids, ui.Text(k.text(it.Text)).FontSize(m.text).Font(bold()).Foreground(fg).MaxLines(1))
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
		ticker{minute: now.Unix() / 60, fire: func() {
			k.nav.tick.Set(k.nav.tick.Get() + 1)
			k.followClock()
		}},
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
