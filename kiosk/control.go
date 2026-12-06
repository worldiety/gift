package kiosk

import (
	"context"
	"fmt"
	"time"

	"github.com/worldiety/gift"
	backend "github.com/worldiety/gift/backend/ebiten"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/render"
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/gift/ui/gesture"
)

// pull is Control Center and the strip of the status bar it is pulled down
// from. Closed, it is that strip and nothing else, so that it takes no tap
// from the screen below; pulled, open or on its way, it is the whole window:
// the panel following the finger down from above the top edge, over a scrim
// that darkens as far as it has come.
//
// A tap on the strip opens it as well, for a mouse and for those who do not
// know to pull. It closes when it is pushed back up, when the scrim is
// tapped, and on [Kiosk.ShowControlCenter].
type pull struct {
	k     *Kiosk
	req   ccRequest
	strip float32
	m     metrics
}

var pullType = gift.RegisterType("kiosk.pull")

func (pull) ViewType() gift.TypeID { return pullType }

func (p pull) Build(bc *gift.BuildContext) gift.Element {
	n := &pullNode{p: p, scrim: ui.RGBA(8, 8, 12, 175)}
	e := gift.Element{Key: "kiosk.pull", Label: p.k.tr(txtControlCenter), Layouter: n, Painter: n, Interactor: n}
	if shown := p.k.nav.ccShown; shown != nil && shown.Get() {
		e.Children = []gift.View{gift.Component("kiosk.cc", func(ctx *gift.Context) gift.View {
			return p.k.controlCenter(ctx, p.m)
		})}
	}
	return e
}

// pullState is what Control Center keeps across builds. Its position is a
// fraction of the panel's height: 0 above the top edge, 1 all the way down.
type pullState struct {
	gen int // the last request of the program seen

	pressed, dragging bool
	startY            float32
	base              float32 // the position when the finger went down
	pos               float32 // the position while the finger moves
	lastY             float32
	lastT             time.Duration
	vel               float32 // in heights a second

	// The movement after the finger, towards open or closed.
	open         bool
	from         float32
	since        time.Duration
	travel       float32 // the panel's height
	panel        geom.Rect
	tappedInside bool
}

type pullNode struct {
	p     pull
	scrim ui.Color
}

// The movement of Control Center after the finger.
const ccSettle = 320 * time.Millisecond

func (n *pullNode) shown() bool { return n.p.k.nav.ccShown.Get() }

func (n *pullNode) Layout(ctx *gift.LayoutContext, c geom.Constraints) geom.Size {
	st := ctx.Retained[pullState]()
	if r := n.p.req; r.gen != st.gen {
		st.gen = r.gen
		if r.open != st.open || r.open && !n.shown() {
			n.settle(st, ctx.Now(), n.position(ctx.Now(), st), r.open)
			if r.open && !n.shown() {
				n.p.k.post(func() { n.p.k.nav.ccShown.Set(true) })
			}
			ctx.Animate(ccSettle)
			if !r.open {
				ctx.After(ccSettle)
			}
		}
	}
	full := c.Constrain(c.Max)
	if !n.shown() {
		return geom.Sz(full.W, n.p.strip)
	}
	w := n.p.m.panel
	if w == 0 || w > full.W-24 {
		w = full.W - 24
	}
	s := ctx.Measure(0, geom.Constraints{Min: geom.Sz(w, 0), Max: geom.Sz(w, full.H)})
	x := (full.W - s.W) / 2
	ctx.Place(0, geom.Pt(x, 0))
	st.travel = max(s.H, 1)
	st.panel = geom.Rc(x, 0, x+s.W, s.H)
	return full
}

// settle starts the movement from position from towards open or closed.
func (n *pullNode) settle(st *pullState, now time.Duration, from float32, open bool) {
	st.open, st.from, st.since = open, from, max(now, 1)
}

// position is where the panel is at now.
func (n *pullNode) position(now time.Duration, st *pullState) float32 {
	if st.dragging {
		return st.pos
	}
	to := float32(0)
	if st.open {
		to = 1
	}
	if st.since == 0 {
		return to
	}
	t := min(float32(now-st.since)/float32(ccSettle), 1)
	e := 1 - (1-t)*(1-t)*(1-t)
	return st.from + (to-st.from)*e
}

func (n *pullNode) Paint(ctx *gift.PaintContext) {
	st := ctx.Retained[pullState]()
	if !n.shown() {
		return
	}
	b := ctx.Bounds()
	p := n.position(ctx.Now(), st)
	f := min(max(p, 0), 1)
	ctx.Add(render.Op{Kind: render.OpFillRect, Bounds: b, Color: ui.Fade(n.scrim, f)})
	ctx.PushTransform(geom.Translate(geom.Pt(0, (p-1)*st.travel)))
	ctx.PaintChildren()
	ctx.PopTransform()
	if !st.dragging && ctx.Now()-st.since < ccSettle {
		ctx.Animate(16 * time.Millisecond)
	}
}

// HandleEvent follows the finger: down from the strip while closed, up and
// down while open. Let go, the panel goes on to whichever end it was nearer
// or was thrown towards.
func (n *pullNode) HandleEvent(ctx *gift.EventContext, e gift.Event) bool {
	st := ctx.Retained[pullState]()
	now := ctx.Now()
	switch e.Kind {
	case gift.EventTimer:
		if !st.open && !st.pressed && n.shown() && now-st.since >= ccSettle-time.Millisecond {
			f := n.p.k.nav
			f.ccShown.Set(false)
			// The PIN given for a control is asked again next time, unless
			// it opened an app, which keeps it until it goes home.
			if f.front.Get() < 0 {
				f.unlocked.Set(false)
			}
			ctx.RequestLayout()
		}
		return true
	case gift.EventPointerDown:
		st.pressed, st.dragging = true, false
		st.startY, st.lastY, st.lastT, st.vel = e.Pos.Y, e.Pos.Y, now, 0
		st.base = n.position(now, st)
		local := geom.Pt(e.Pos.X-ctx.DeviceBounds().Min.X, e.Pos.Y-ctx.DeviceBounds().Min.Y)
		st.tappedInside = n.shown() && st.panel.Contains(local)
		return true
	case gift.EventPointerMove:
		if !st.pressed {
			return false
		}
		d := e.Pos.Y - st.startY
		if !st.dragging {
			if d < gesture.Slop && d > -gesture.Slop {
				return true
			}
			st.dragging = true
			if !n.shown() {
				n.p.k.nav.ccShown.Set(true)
				st.travel = max(st.travel, 400)
				ctx.RequestLayout()
			}
		}
		if dt := now - st.lastT; dt > 0 {
			v := (e.Pos.Y - st.lastY) / st.travel / float32(dt.Seconds())
			st.vel = 0.6*v + 0.4*st.vel
		}
		st.lastY, st.lastT = e.Pos.Y, now
		pos := st.base + d/st.travel
		if pos > 1 {
			over := (pos - 1) * st.travel
			pos = 1 + over/(1+over/40)/st.travel // past the bottom: a rubber band
		}
		st.pos = max(pos, 0)
		ctx.Repaint()
		return true
	case gift.EventPointerUp, gift.EventPointerCancel:
		if !st.pressed {
			return false
		}
		st.pressed = false
		var open bool
		switch {
		case st.dragging:
			st.dragging = false
			// A finger that stood still before it lifted threw nothing.
			if now-st.lastT > 80*time.Millisecond {
				st.vel = 0
			}
			switch {
			case st.vel > 1.2:
				open = true
			case st.vel < -1.2:
				open = false
			default:
				open = st.pos > 0.5
			}
			n.settle(st, now, st.pos, open)
		case e.Kind == gift.EventPointerCancel:
			return true
		case !n.shown():
			// A tap on the strip opens it.
			open = true
			n.p.k.nav.ccShown.Set(true)
			st.travel = max(st.travel, 400)
			n.settle(st, now, 0, true)
			ctx.RequestLayout()
		case st.tappedInside:
			// A tap on the panel between its controls changes nothing.
			return true
		default:
			// A tap on the scrim closes it.
			n.settle(st, now, n.position(now, st), false)
		}
		ctx.Animate(ccSettle)
		if !open {
			ctx.After(ccSettle)
		}
		ctx.Repaint()
		return true
	}
	return false
}

// The colours of Control Center, which is dark in either appearance, as on
// iPadOS.
var (
	ccText    = ui.RGB(255, 255, 255)
	ccSubtext = ui.RGBA(235, 235, 245, 160)
	ccModule  = ui.RGBA(44, 44, 50, 235)
	ccOff     = ui.RGBA(255, 255, 255, 46)
)

// controlCenter is the panel: the time and the date, the network, the
// appearance, Settings, the brightness, and the program's controls.
func (k *Kiosk) controlCenter(ctx *gift.Context, m metrics) gift.View {
	if k.nav.guided.Get().app >= 0 {
		return k.guidedCenter(ctx, m)
	}
	ifs := use(ctx, k, "ifaces", k.sys.Interfaces)
	disp := use(ctx, k, "display", k.sys.Display)
	// Read so that a change of the appearance builds the panel again.
	ctx.Read(k.nav.appearance)
	msg := ctx.State("msg", "")
	ctx.Read(msg)
	compact := m.panel == 0
	clock := k.ccClock(compact)

	// The network: Wi-Fi switches on and off, Ethernet only tells; the
	// names open their pages of the settings.
	var wifi, eth *system.Interface
	for i := range ifs.val {
		switch it := &ifs.val[i]; {
		case it.Kind == system.Wifi && wifi == nil:
			wifi = it
		case it.Kind == system.Ethernet && (eth == nil || it.State == system.Connected):
			eth = it
		}
	}
	var net []gift.View
	if wifi != nil {
		value := k.tr(txtOff)
		switch {
		case wifi.Enabled && wifi.SSID != "":
			value = wifi.SSID
		case wifi.Enabled:
			value = k.tr(txtNotConnected)
		}
		on := wifi.Enabled
		net = append(net, ccRow(compact, wifiSymbol, on, tintBlue, k.tr(txtWifi), value, "wifi",
			func() {
				k.unlockThen(AreaNetwork, func() {
					k.do(background(func(ctx context.Context) error { return k.sys.SetWifi(ctx, !on) }), func(err error) {
						msg.Set(k.errText(err))
						ifs.reload()
					})
				})
			},
			func() { k.openSettingsAt("wifi") }))
	}
	if eth != nil {
		value := k.tr(txtNotConnected)
		if eth.State == system.Connected {
			value = k.tr(txtConnected)
		}
		net = append(net, ccRow(compact, networkSymbol, eth.State == system.Connected, tintGreen, k.tr(txtEthernet), value, "ethernet",
			func() { k.openSettingsAt("ethernet") }, func() { k.openSettingsAt("ethernet") }))
	}

	// The switch shows the appearance in force; a tap fixes the other.
	dark := k.Appearance(nil).Dark
	mode := k.tr(txtOff)
	if dark {
		mode = k.tr(txtOn)
	}
	side := []gift.View{
		module(ccRow(compact, outline.Moon, dark, tintIndigo, k.tr(txtDarkMode), mode, "appearance", func() {
			k.unlockThen(AreaSystem, func() {
				a := "dark"
				if dark {
					a = "light"
				}
				k.setAppearance(a)
			})
		}, nil)),
		module(ccRow(compact, outline.Cog, false, tintGray, k.tr(txtSettings), "", "settings", func() { k.OpenSettings() }, func() { k.OpenSettings() })),
	}

	var rows []gift.View
	if len(net) > 0 {
		left := module(ui.VStack(net...).Gap(14).Align(geom.Alignment{X: 0, Y: 0}))
		if compact {
			rows = append(rows, left)
			rows = append(rows, ui.HStack(fill{side[0]}, fill{side[1]}).Gap(12))
		} else {
			rows = append(rows, ui.HStack(fill{left}, ui.VStack(side...).Gap(12).Flex(1)).Gap(12))
		}
	} else {
		rows = append(rows, ui.HStack(fill{side[0]}, fill{side[1]}).Gap(12))
	}
	if d := disp.val; d.HasBrightness {
		rows = append(rows, module(ui.HStack(
			ui.Icon(outline.Sun).Size(16).Foreground(ccSubtext),
			ui.Slider(d.Brightness, func(v float64) {
				d.Brightness = v
				disp.set(d)
				go k.sys.SetBrightness(context.Background(), v)
			}).Range(0.05, 1).Disabled(!k.sys.Can(system.CanBrightness) || k.guarded(AreaSystem) && !k.nav.unlocked.Get()).
				Flex(1).Key("kiosk.cc.brightness"),
			ui.Icon(outline.Sun).Size(24).Foreground(ccText),
		).Gap(12).Align(geom.Center)))
	}
	rows = append(rows, k.controlRows(compact, false)...)
	if s := msg.Get(); s != "" {
		rows = append(rows, ui.Text(s).FontSize(13).Foreground(ccSubtext))
	}
	return k.ccPanel(m, clock, rows)
}

// ccPanel lays out the panel: the time below the status bar, which stays
// in sight, and the rows below it.
func (k *Kiosk) ccPanel(m metrics, clock gift.View, rows []gift.View) gift.View {
	return ui.VStack(append([]gift.View{clock}, rows...)...).Gap(12).
		PaddingInsets(geom.Insets{Top: m.status + 8, Bottom: 24}).Align(geom.Alignment{X: 0, Y: 0}).Key("kiosk.cc")
}

// ccClock is the time and the date at the top of Control Center.
func (k *Kiosk) ccClock(compact bool) gift.View {
	now := time.Now()
	return ui.VStack(
		ui.Text(now.Format("15:04")).FontSize(map[bool]float32{true: 40, false: 56}[compact]).Font(bold()).Foreground(ccText),
		ui.Text(k.dateLong(now)).FontSize(15).Foreground(ccSubtext),
	).Gap(0).Align(geom.Alignment{X: 0, Y: 0.5})
}

// guidedCenter is Control Center in guided access: the time, the
// program's controls for it, and the button that ends it, each behind the
// code.
func (k *Kiosk) guidedCenter(ctx *gift.Context, m metrics) gift.View {
	compact := m.panel == 0
	rows := k.controlRows(compact, true)
	end := k.text(k.nav.guidedCfg.End)
	if end == "" {
		end = k.tr(txtEndGuidedAccess)
	}
	rows = append(rows, ui.HStack(fill{module(ccRow(compact, outline.Lock, false, tintRed, end, "", "guided.end", k.askEndGuided, nil))},
		fill{ui.Spacer()}).Gap(12))
	return k.ccPanel(m, k.ccClock(compact), rows)
}

// controlRows are the program's controls, two to a row: those for guided
// access or the others.
func (k *Kiosk) controlRows(compact, guided bool) []gift.View {
	var rows, pair []gift.View
	var cs []int
	for i, c := range k.cfg.Controls {
		if c.Guided == guided {
			cs = append(cs, i)
		}
	}
	for j, i := range cs {
		c := k.cfg.Controls[i]
		on := c.On != nil && c.On()
		value := ""
		if c.On != nil {
			value = map[bool]string{true: k.tr(txtOn), false: k.tr(txtOff)}[on]
		}
		tint := c.Tint
		if tint == (ui.Color{}) {
			tint = tintBlue
		}
		act := func() {
			switch {
			case c.Action == nil:
			case guided:
				// What the control opens comes up below Control Center.
				k.ShowControlCenter(false)
				k.guidedThen(func() { c.Action(k) })
			case c.Protected:
				k.unlockThen(AreaApp, func() { c.Action(k) })
			default:
				c.Action(k)
			}
		}
		pair = append(pair, fill{module(ccRow(compact, c.Icon, on, tint, k.text(c.Title), value, fmt.Sprintf("control.%d", i), act, nil))})
		if len(pair) == 2 || j == len(cs)-1 {
			if len(pair) == 1 {
				pair = append(pair, fill{ui.Spacer()})
			}
			rows = append(rows, ui.HStack(pair...).Gap(12))
			pair = nil
		}
	}
	return rows
}

// module is a group of Control Center on its rounded, translucent plate.
func module(content gift.View) gift.View {
	return ui.VStack(content).Padding(14).Background(ccModule).CornerRadius(22).Align(geom.Alignment{X: 0, Y: 0.5})
}

// ccRow is a control of Control Center: a round button, white on its tint
// while on, and its name and value beside it. tap is the button's, open the
// name's; without open the name does what the button does.
func ccRow(compact bool, sym ui.Symbol, on bool, tint ui.Color, title, value, key string, tap, open func()) gift.View {
	bg := ccOff
	if on {
		bg = tint
	}
	d, size, gap := float32(48), float32(15), float32(12)
	if compact {
		d, size, gap = 42, 14, 9
	}
	button := ui.Button(ui.Icon(sym).Size(d*0.46).Foreground(ccText), tap).
		Frame(d, d).CornerRadius(d / 2).Background(bg).Border(ui.Border{}).Label(title).Key("kiosk.cc." + key)
	text := []gift.View{ui.Text(title).FontSize(size).Font(bold()).Foreground(ccText).MaxLines(1)}
	if value != "" {
		text = append(text, ui.Text(value).FontSize(13).Foreground(ccSubtext).MaxLines(1))
	}
	if open == nil {
		open = tap
	}
	name := ui.Button(ui.VStack(text...).Gap(1).Align(geom.Alignment{X: 0, Y: 0.5}), open).
		Background(ui.ColorClear).Border(ui.Border{}).Padding(0).Align(geom.Alignment{X: 0, Y: 0.5}).
		Key("kiosk.cc." + key + ".name").Flex(1)
	return ui.HStack(button, name).Gap(gap).Align(geom.Center)
}

// setAppearance makes the kiosk "light", "dark" or "auto", following the
// clock, and keeps it.
func (k *Kiosk) setAppearance(a string) {
	k.store.setAppearance(a)
	if k.nav != nil {
		k.nav.appearance.Set(a)
	}
	k.applyAppearance()
}

// setScale makes v the density of the screen and keeps it; auto is the
// panel's own, which is kept as 0, so that another panel gets its own.
func (k *Kiosk) setScale(v, auto float64) {
	keep := v
	if v == auto {
		keep = 0
	}
	k.store.setScale(keep)
	if k.nav != nil {
		k.nav.scale.Set(keep)
	}
	if k.scaled {
		backend.SetDensity(v)
	}
}

// setGlass sets how glass looks and keeps it.
func (k *Kiosk) setGlass(g glassPref) {
	k.store.setGlass(g)
	if k.nav != nil {
		k.nav.glass.Set(k.store.glass())
	}
	k.applyAppearance()
}
