package kiosk

import (
	"context"
	"io/fs"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/worldiety/i18n"
	"github.com/worldiety/i18n/date"

	"github.com/worldiety/gift"
	backend "github.com/worldiety/gift/backend/ebiten"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/ui"
)

// value is a row of a label and a value, as the About page has them.
func value(title, v string) gift.View { return ui.Row(title).Value(v) }

// status is a line under a section that says what happened, or nothing.
func status(msg string, bad bool) gift.View {
	if msg == "" {
		return ui.Box().Frame(0, 0)
	}
	fg := ui.ColorSecondaryLabel
	if bad {
		fg = ui.ColorDanger
	}
	return ui.Text(msg).FontSize(13).Foreground(fg).PaddingInsets(geom.Insets{Left: 16, Right: 16}).Key("kiosk.status")
}

// action is a row that runs something, in the colour of a link, or red when
// it destroys; key names it kiosk.action.<key> whatever the language.
func action(key, title string, destructive, disabled bool, fn func()) gift.View {
	fg := ui.ColorAccent
	if destructive {
		fg = ui.ColorDanger
	}
	if disabled {
		fg = ui.ColorSecondaryLabel
		fn = nil
	}
	r := ui.Row("").Accessory(ui.Text(title).FontSize(17).Foreground(fg)).Key("kiosk.action." + key)
	if fn != nil {
		r = r.OnTap(fn)
	}
	return r
}

// byteSize is a size of storage, with its decimal separator in the
// language of the kiosk.
func (k *Kiosk) byteSize(n uint64) string {
	switch {
	case n >= 1<<40:
		return k.number(float64(n)/(1<<40), 1) + " TB"
	case n >= 1<<30:
		return k.number(float64(n)/(1<<30), 1) + " GB"
	case n >= 1<<20:
		return k.number(float64(n)/(1<<20), 0) + " MB"
	case n >= 1<<10:
		return k.number(float64(n)/(1<<10), 0) + " KB"
	}
	return k.trv(txtBytes, i18n.Int("n", int(n)))
}

func (k *Kiosk) uptime(d time.Duration) string {
	days := int(d / (24 * time.Hour))
	h := int(d/time.Hour) % 24
	m := int(d/time.Minute) % 60
	switch {
	case days > 0:
		return k.trv(txtUptimeDays, i18n.Int("d", days), i18n.Int("h", h))
	case h > 0:
		return k.trv(txtUptimeHours, i18n.Int("h", h), i18n.Int("m", m))
	}
	return k.trv(txtUptimeMinutes, i18n.Int("m", m))
}

func (k *Kiosk) aboutPage(ctx *gift.Context, n *navigator, _ string) gift.View {
	info := use(ctx, k, "info", k.sys.Info)
	st := use(ctx, k, "storage", k.sys.Storage)
	ifs := use(ctx, k, "ifaces", k.sys.Interfaces)
	in := info.val
	name := ui.Row(k.tr(txtName)).Value(in.Hostname).Key("kiosk.row.name")
	if k.sys.Can(system.CanHostname) {
		name = name.Chevron(outline.AngleRight).OnTap(func() { n.push("name") })
	}
	rows := []gift.View{
		value(k.tr(txtOperatingSystem), in.OS),
		value(k.tr(txtKernel), in.Kernel),
		value(k.tr(txtModel), in.Model),
	}
	if in.Serial != "" {
		rows = append(rows, value(k.tr(txtSerial), in.Serial))
	}
	cpu := in.CPU
	if in.Cores > 0 {
		cpu = strings.TrimSpace(k.trv(txtCores, i18n.String("cpu", cpu), i18n.Int("n", in.Cores)))
	}
	rows = append(rows, value(k.tr(txtProcessor), cpu), value(k.tr(txtMemory), k.byteSize(in.Memory)))
	if len(st.val.Volumes) > 0 {
		v := st.val.Volumes[0]
		rows = append(rows, value(k.tr(txtCapacity), k.byteSize(v.Total)), value(k.tr(txtAvailable), k.byteSize(v.Free)))
	}
	rows = append(rows, value(k.tr(txtUptime), k.uptime(in.Uptime)))
	if !math.IsNaN(in.Temperature) && in.Temperature != 0 {
		rows = append(rows, value(k.tr(txtTemperature), k.number(in.Temperature, 0)+" °C"))
	}
	if in.Undervoltage {
		rows = append(rows, value(k.tr(txtPowerSupply), k.tr(txtUndervoltage)))
	} else if in.Throttled {
		rows = append(rows, value(k.tr(txtProcessorSpeed), k.tr(txtThrottled)))
	}
	var net []gift.View
	for _, i := range ifs.val {
		label := k.tr(txtEthernet)
		if i.Kind == system.Wifi {
			label = k.tr(txtWifi)
		}
		if i.MAC != "" {
			net = append(net, value(k.trv(txtMACAddress, i18n.String("iface", label)), i.MAC))
		}
		if i.Addr.Address.IsValid() {
			net = append(net, value(k.trv(txtIPAddressOf, i18n.String("iface", label)), i.Addr.Address.Addr().String()))
		}
	}
	kids := []gift.View{
		section("", "", name),
		section("", "", rows...),
	}
	if len(net) > 0 {
		kids = append(kids, section(k.tr(txtNetwork), "", net...))
	}
	kids = append(kids, section(k.tr(txtProgram), "", value(k.cfg.Title, k.cfg.Version), value(k.tr(txtData), k.cfg.DataDir)))
	return scroll(kids...)
}

func (k *Kiosk) namePage(ctx *gift.Context, n *navigator, _ string) gift.View {
	info := use(ctx, k, "info", k.sys.Info)
	ed := ui.Editor(ctx, "name", info.val.Hostname)
	msg := ctx.State("msg", "")
	ctx.Read(msg)
	if ed.Text() == "" && info.val.Hostname != "" {
		ed.SetText(info.val.Hostname)
	}
	save := func() {
		name := strings.TrimSpace(ed.Text())
		k.do(background(func(ctx context.Context) error { return k.sys.SetHostname(ctx, name) }), func(err error) {
			if err != nil {
				msg.Set(k.errText(err))
				return
			}
			n.pop()
		})
	}
	return scroll(
		section("", k.tr(txtNameFooter),
			ui.TextField(ed).Placeholder(k.tr(txtName)).OnSubmit(func(string) { save() }).
				Border(ui.Border{Width: 1, Color: ui.ColorClear}).Background(ui.ColorClear).Key("kiosk.name.field"),
		),
		status(msg.Get(), true),
		section("", "", action("save", k.tr(txtSave), false, false, save)),
	)
}

func (k *Kiosk) generalPage(ctx *gift.Context, n *navigator, _ string) gift.View {
	msg := ctx.State("msg", "")
	confirm := ctx.State("confirm", "")
	ctx.Read(msg)
	ctx.Read(confirm)
	nav := func(key, value string) gift.View {
		p, _ := k.page(key)
		return ui.Row(p.title).Value(value).Chevron(outline.AngleRight).OnTap(func() { n.push(key) }).Key("kiosk.row." + key)
	}
	// Software Update shows the updates of the system the program allows,
	// and where the kiosk installer updates the program from.
	st := use(ctx, k, "startup", k.sys.Startup)
	rows := []gift.View{nav("about", "")}
	if k.cfg.Updates.System || k.cfg.Updates.Distribution || k.cfg.Updates.Release || st.val.Source != nil {
		rows = append(rows, nav("updates", ""))
	}
	rows2 := []gift.View{nav("storage", ""), nav("datetime", ""), nav("language", languageName(k.want)), nav("startup", "")}
	power := k.sys.Can(system.CanPower)
	run := func(what string, fn func(context.Context) error) func() {
		return func() {
			confirm.Set("")
			k.do(background(fn), func(err error) { msg.Set(k.errText(err)) })
			msg.Set(what)
		}
	}
	page := scroll(
		section("", "", rows...),
		section("", "", rows2...),
		section("", "",
			action("restart", k.tr(txtRestart), false, !power, func() { confirm.Set("restart") }),
			action("shutdown", k.tr(txtShutDown), true, !power, func() { confirm.Set("shutdown") }),
		),
		section("", k.trv(txtFactoryResetFooter, i18n.String("title", k.cfg.Title)),
			action("factory-reset", k.tr(txtFactoryReset), true, !power, func() { confirm.Set("factory-reset") }),
		),
		status(msg.Get(), false),
	)
	var alert gift.View = ui.Box()
	switch confirm.Get() {
	case "restart":
		alert = ui.Alert(k.tr(txtRestartAsk), k.tr(txtRestartDetail),
			ui.AlertCancel(k.tr(txtCancel), func() { confirm.Set("") }),
			ui.AlertAction(k.tr(txtRestart), run(k.tr(txtRestarting), k.sys.Reboot)))
	case "shutdown":
		alert = ui.Alert(k.tr(txtShutDownAsk), k.tr(txtShutDownDetail),
			ui.AlertCancel(k.tr(txtCancel), func() { confirm.Set("") }),
			ui.AlertDestructive(k.tr(txtShutDown), run(k.tr(txtShuttingDown), k.sys.PowerOff)))
	case "factory-reset":
		alert = ui.Alert(k.tr(txtFactoryResetAsk), k.trv(txtFactoryResetDetail, i18n.String("title", k.cfg.Title)),
			ui.AlertCancel(k.tr(txtCancel), func() { confirm.Set("") }),
			ui.AlertDestructive(k.tr(txtReset), run(k.tr(txtResetting), k.factoryReset))).Key("kiosk.factory-reset.ask")
	}
	return ui.Modal(page, alert).Presented(confirm.Get() != "").OnDismiss(func() { confirm.Set("") })
}

// languagePage chooses the language of the device among those the program
// offers, each in its own name.
func (k *Kiosk) languagePage(ctx *gift.Context, n *navigator, _ string) gift.View {
	rows := make([]gift.View, 0, len(k.cfg.Languages))
	for _, t := range k.cfg.Languages {
		tag := t
		r := ui.Row(languageName(tag)).Key("kiosk.language." + tag.String()).OnTap(func() { k.SetLanguage(tag) })
		if sameLanguage(tag, k.want) {
			r = r.Accessory(ui.Icon(outline.Check).Size(18).Foreground(ui.ColorAccent))
		}
		rows = append(rows, r)
	}
	return scroll(section("", k.tr(txtLanguageNote), rows...))
}

func (k *Kiosk) storagePage(ctx *gift.Context, n *navigator, _ string) gift.View {
	st := use(ctx, k, "storage", k.sys.Storage)
	data := use(ctx, k, "data", func(context.Context) (int64, error) { return dirSize(k.cfg.DataDir), nil })
	msg := ctx.State("msg", "")
	busy := ctx.State("busy", false)
	ctx.Read(msg)
	ctx.Read(busy)
	if !st.done {
		return scroll(ui.ProgressBar(0).Indeterminate().Key("kiosk.loading"))
	}
	if st.err != nil {
		return scroll(status(k.errText(st.err), true))
	}
	s := st.val
	var kids []gift.View
	if len(s.Volumes) > 0 {
		v := s.Volumes[0]
		usage := s.Usage
		// The data of the program is part of what the system reports as its
		// own; it is shown on its own.
		if d := data.val; d > 0 && len(usage) > 0 && usage[0].Name == "System" {
			usage = append([]system.Usage{{Name: "System", Bytes: max(usage[0].Bytes-d, 0)}, {Name: k.cfg.Title, Bytes: d}}, usage[1:]...)
		}
		colors := []ui.Color{tintGray, tintBlue, tintOrange, tintGreen, tintIndigo}
		var bar, legend []gift.View
		used := int64(0)
		for i, u := range usage {
			used += u.Bytes
			w := float32(float64(u.Bytes) / float64(max(v.Total, 1)))
			bar = append(bar, ui.Box().Frame(geom.Unbounded(), 14).Background(colors[i%len(colors)]).Flex(max(w, 0.002)))
			legend = append(legend, ui.HStack(ui.Box().Frame(10, 10).CornerRadius(5).Background(colors[i%len(colors)]),
				ui.Text(k.systemText(u.Name)).FontSize(13).Foreground(ui.ColorSecondaryLabel)).Gap(6).Align(geom.Center))
		}
		if free := float32(float64(v.Free) / float64(max(v.Total, 1))); free > 0 {
			bar = append(bar, ui.Box().Frame(geom.Unbounded(), 14).Background(ui.ColorControl).Flex(free))
		}
		head := ui.VStack(
			ui.HStack(ui.Text(v.Path).FontSize(17), ui.Spacer(),
				ui.Text(k.trv(txtUsedOf, i18n.String("used", k.byteSize(v.Total-v.Free)), i18n.String("total", k.byteSize(v.Total)))).FontSize(15).Foreground(ui.ColorSecondaryLabel)),
			ui.HStack(bar...).Gap(0).CornerRadius(4).Clip(true),
			ui.HStack(legend...).Gap(14),
		).Gap(10).Padding(16).Background(ui.ColorSurface).CornerRadius(10)
		kids = append(kids, head)
		var rows []gift.View
		for _, u := range usage {
			rows = append(rows, value(k.systemText(u.Name), k.byteSize(uint64(u.Bytes))))
		}
		rows = append(rows, value(k.tr(txtFree), k.byteSize(v.Free)))
		kids = append(kids, section("", "", rows...))
	}
	clean := func() {
		busy.Set(true)
		k.do(background(func(ctx context.Context) error {
			freed, err := k.sys.CleanTemporary(ctx)
			if err == nil {
				k.post(func() { msg.Set(k.trv(txtFreed, i18n.String("size", k.byteSize(uint64(freed))))) })
			}
			return err
		}), func(err error) {
			busy.Set(false)
			if err != nil {
				msg.Set(k.errText(err))
			}
			st.reload()
		})
	}
	label := k.tr(txtCleanUp)
	if busy.Get() {
		label = k.tr(txtCleaningUp)
	}
	kids = append(kids, section("", k.trv(txtCleanFooter, i18n.String("size", k.byteSize(uint64(s.Cleanable)))),
		action("clean", label, false, busy.Get() || !k.sys.Can(system.CanClean), clean)))
	kids = append(kids, status(msg.Get(), false))
	if len(s.Volumes) > 1 {
		var rows []gift.View
		for _, v := range s.Volumes[1:] {
			rows = append(rows, value(v.Path, k.trv(txtFreeOf, i18n.String("free", k.byteSize(v.Free)), i18n.String("total", k.byteSize(v.Total)))))
		}
		kids = append(kids, section(k.tr(txtOtherVolumes), "", rows...))
	}
	return scroll(kids...)
}

// dirSize is the size of the files under dir.
func dirSize(dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if fi, err := d.Info(); err == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}

func (k *Kiosk) dateTimePage(ctx *gift.Context, n *navigator, _ string) gift.View {
	clock := use(ctx, k, "clock", k.sys.Clock)
	msg := ctx.State("msg", "")
	ctx.Read(msg)
	c := clock.val
	can := k.sys.Can(system.CanClock)
	ntp := ui.Row(k.tr(txtSetAutomatically)).Accessory(ui.Toggle(c.NTP, func(on bool) {
		k.do(background(func(ctx context.Context) error { return k.sys.SetNTP(ctx, on) }), func(err error) {
			msg.Set(k.errText(err))
			clock.reload()
		})
	}).Disabled(!can).Key("kiosk.ntp"))
	sync := k.tr(txtNo)
	if c.Synchronized {
		sync = k.tr(txtYes)
	}
	zone := ui.Row(k.tr(txtTimeZone)).Value(c.Zone).Key("kiosk.row.zone")
	if can {
		zone = zone.Chevron(outline.AngleRight).OnTap(func() { n.push("zone") })
	}
	now := time.Now()
	if loc, err := time.LoadLocation(c.Zone); err == nil {
		now = now.In(loc)
	}
	return scroll(
		section("", k.tr(txtClockFooter), ntp, value(k.tr(txtSynchronized), sync)),
		section("", "", zone, value(k.tr(txtTime), date.Format(k.lang, date.TimeMinute, now))),
		status(msg.Get(), true),
	)
}

func (k *Kiosk) zonePage(ctx *gift.Context, n *navigator, _ string) gift.View {
	zones := use(ctx, k, "zones", k.sys.TimeZones)
	clock := use(ctx, k, "clock", k.sys.Clock)
	q := ui.Editor(ctx, "q", "")
	query := ctx.State("query", "")
	ctx.Read(query)
	var rows []gift.View
	needle := strings.ToLower(strings.TrimSpace(query.Get()))
	for _, z := range zones.val {
		if needle != "" && !strings.Contains(strings.ToLower(z), needle) {
			continue
		}
		zone := z
		r := ui.Row(strings.ReplaceAll(z, "_", " ")).Key("kiosk.zone." + z).OnTap(func() {
			k.do(background(func(ctx context.Context) error { return k.sys.SetTimeZone(ctx, zone) }), func(err error) {
				if err == nil {
					n.pop()
				}
			})
		})
		if z == clock.val.Zone {
			r = r.Accessory(ui.Icon(outline.Check).Size(18).Foreground(ui.ColorAccent))
		}
		rows = append(rows, r)
		if len(rows) >= 200 {
			break
		}
	}
	return scroll(
		ui.SearchField(q).Placeholder(k.tr(txtSearch)).Bind(query.Binding()).Key("kiosk.zone.search"),
		section("", "", rows...),
	)
}

func (k *Kiosk) displayPage(ctx *gift.Context, n *navigator, _ string) gift.View {
	disp := use(ctx, k, "display", k.sys.Display)
	msg := ctx.State("msg", "")
	appearance := k.nav.appearance
	ctx.Read(msg)
	ctx.Read(appearance)
	glass := ctx.Read(k.nav.glass)
	d := disp.val
	var kids []gift.View
	modes := []string{"auto", "light", "dark"}
	kids = append(kids, section(k.tr(txtAppearance), k.tr(txtAutomaticDetail), ui.Row("").Accessory(
		ui.SegmentedControl(max(slices.Index(modes, appearance.Get()), 0), []string{k.tr(txtAutomatic), k.tr(txtLight), k.tr(txtDark)},
			func(i int) { k.setAppearance(modes[i]) }).Flex(1).Key("kiosk.appearance"))))
	kids = append(kids, section(k.tr(txtGlass), "",
		ui.Row("").Accessory(ui.HStack(
			ui.Text(k.tr(txtClear)).FontSize(13).Foreground(ui.ColorSecondaryLabel),
			ui.Slider(float64(glass.tint), func(v float64) {
				k.setGlass(glassPref{tint: float32(v), solid: glass.solid})
			}).Range(0.01, 1).Step(0.05).Label(k.tr(txtGlassTint)).Disabled(glass.solid).Flex(1).Key("kiosk.glass"),
			ui.Text(k.tr(txtTinted)).FontSize(13).Foreground(ui.ColorSecondaryLabel),
		).Gap(12).Align(geom.Center).Flex(1)),
		ui.Row(k.tr(txtReduceTransparency)).Subtitle(k.tr(txtReduceTransparencyDetail)).Accessory(
			ui.Toggle(glass.solid, func(v bool) { k.setGlass(glassPref{tint: glass.tint, solid: v}) }).Key("kiosk.solid")),
	))
	if d.HasBrightness {
		kids = append(kids, section(k.tr(txtBrightness), "", ui.Row("").Accessory(
			ui.HStack(ui.Icon(outline.Sun).Size(16).Foreground(ui.ColorSecondaryLabel),
				ui.Slider(d.Brightness, func(v float64) {
					d.Brightness = v
					disp.set(d)
					go k.sys.SetBrightness(context.Background(), v)
				}).Range(0.05, 1).Disabled(!k.sys.Can(system.CanBrightness)).Flex(1).Key("kiosk.brightness"),
				ui.Icon(outline.Sun).Size(22).Foreground(ui.ColorSecondaryLabel),
			).Gap(12).Align(geom.Center).Flex(1))))
	}
	if d.Output != "" {
		labels := []string{"0°", "90°", "180°", "270°"}
		cur := int(d.Rotation / 90)
		kids = append(kids, section(k.tr(txtRotation), k.trv(txtScreenSize, i18n.String("output", d.Output), i18n.Int("w", d.Width), i18n.Int("h", d.Height))+k.diagonal(d),
			ui.Row("").Accessory(ui.SegmentedControl(cur, labels, func(i int) {
				r := system.Rotation(i * 90)
				k.do(background(func(ctx context.Context) error {
					err := k.sys.SetRotation(ctx, r)
					if err == nil && k.sys.Platform().Kind != system.SimulatedKind {
						backend.SetTouchscreenRotation(int(r))
					}
					return err
				}), func(err error) {
					msg.Set(k.errText(err))
					disp.reload()
				})
			}).Disabled(!k.sys.Can(system.CanRotation)).Flex(1).Key("kiosk.rotation"))))
	}
	if auto := densityFor(d); auto > 0 {
		kids = append(kids, k.scaleSection(d, auto, ctx.Read(k.nav.scale)))
	}
	if !disp.done {
		kids = append(kids, ui.ProgressBar(0).Indeterminate())
	}
	kids = append(kids, status(msg.Get(), true))
	return scroll(kids...)
}

// scaleSection offers the densities of scaleSteps for the screen d, whose
// own is auto; chosen is the one the settings keep, 0 for auto.
func (k *Kiosk) scaleSection(d system.Display, auto, chosen float64) gift.View {
	steps := scaleSteps(d, auto)
	cur := auto
	if chosen > 0 {
		cur = float64(gift.StepDensity(chosen))
	}
	labels := make([]string, len(steps))
	for i, s := range steps {
		labels[i] = k.percent(s)
	}
	// A size in pixels, as the screen size above it: 1097 × 686, without
	// the separator of thousands a number has in the language.
	px := func(v float64) string { return strconv.Itoa(int(math.Round(v))) }
	footer := k.trv(txtScaleFooter,
		i18n.String("w", px(float64(d.Width)/cur)), i18n.String("h", px(float64(d.Height)/cur)),
		i18n.String("std", k.percent(auto)))
	return section(k.tr(txtScale), footer, ui.Row("").Accessory(ui.HStack(
		ui.Text(k.tr(txtMoreSpace)).FontSize(13).Foreground(ui.ColorSecondaryLabel),
		ui.SegmentedControl(slices.Index(steps, cur), labels, func(i int) { k.setScale(steps[i], auto) }).
			Flex(1).Key("kiosk.scale"),
		ui.Text(k.tr(txtLarger)).FontSize(13).Foreground(ui.ColorSecondaryLabel),
	).Gap(12).Align(geom.Center).Flex(1)))
}

// percent is a density as the percent of a scale.
func (k *Kiosk) percent(d float64) string {
	return k.trv(txtPercent, i18n.String("n", k.number(d*100, 0)))
}

func (k *Kiosk) diagonal(d system.Display) string {
	if in := d.Diagonal(); in > 0 {
		return k.trv(txtInches, i18n.String("in", k.number(in, 1)))
	}
	return ""
}
