package kiosk

import (
	"context"
	"runtime/debug"
	"strings"

	"github.com/worldiety/i18n"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/ui"
)

// updateRun is an installation under way or finished.
type updateRun struct {
	progress system.Progress
	done     bool
	err      error
}

// pendingInstall is an installation of updates that waits for the warning
// to be answered.
type pendingInstall struct {
	kind system.UpdateKind
	run  func()
}

func (k *Kiosk) updatesPage(ctx *gift.Context, n *navigator, _ string) gift.View {
	st := use(ctx, k, "startup", k.sys.Startup)
	ask := ctx.State("ask", (*pendingInstall)(nil))
	ctx.Read(ask)
	var kids []gift.View
	if src := st.val.Source; src != nil {
		kids = append(kids, gift.Component("program", func(ctx *gift.Context) gift.View { return k.programUpdates(ctx, *src) }))
	}
	if k.cfg.Updates.System {
		kids = append(kids, gift.Component("system", func(ctx *gift.Context) gift.View {
			return k.systemUpdates(ctx, system.PackageUpdates, ask)
		}))
	}
	if k.cfg.Updates.Distribution {
		kids = append(kids, gift.Component("distribution", func(ctx *gift.Context) gift.View {
			return k.systemUpdates(ctx, system.DistributionUpgrade, ask)
		}))
	}
	if k.cfg.Updates.Release {
		kids = append(kids, gift.Component("release", k.releaseUpgrade))
	}
	if len(kids) == 0 && st.done {
		kids = append(kids, status(k.tr(txtSupplier), false))
	}
	// Updates of the operating system can break the programs on it: the
	// installation asks first, with the warning of its kind.
	var alert gift.View = ui.Box()
	if p := ask.Get(); p != nil {
		title, detail, verb := k.tr(txtInstallAsk), k.trv(txtInstallWarning, i18n.String("title", k.cfg.Title)), k.tr(txtInstall)
		if p.kind == system.DistributionUpgrade {
			title, detail, verb = k.tr(txtDistAsk), k.trv(txtDistWarning, i18n.String("title", k.cfg.Title)), k.tr(txtUpgrade)
		}
		alert = ui.Alert(title, detail,
			ui.AlertCancel(k.tr(txtCancel), func() { ask.Set(nil) }),
			ui.AlertDestructive(verb, func() {
				ask.Set(nil)
				p.run()
			})).Key("kiosk.updates.warning")
	}
	return ui.Modal(scroll(kids...), alert).Presented(ask.Get() != nil).OnDismiss(func() { ask.Set(nil) })
}

// programUpdates shows where cmd/kiosk-installer updates the program from.
// It does so at every start of the device, so updating is restarting.
func (k *Kiosk) programUpdates(ctx *gift.Context, src system.Source) gift.View {
	msg := ctx.State("msg", "")
	confirm := ctx.State("confirm", false)
	ctx.Read(msg)
	ctx.Read(confirm)
	rev := src.Revision
	if len(rev) > 12 {
		rev = rev[:12]
	}
	rows := []gift.View{
		value(k.cfg.Title, k.cfg.Version),
		value(k.tr(txtSource), src.Package+"@"+src.Branch),
		value(k.tr(txtRevision), rev+", "+k.dateShort(src.Installed)),
	}
	footer := k.trv(txtSourceNote, i18n.String("title", k.cfg.Title))
	if confirm.Get() {
		footer = k.trv(txtRestartUpdateDetail, i18n.String("title", k.cfg.Title))
		rows = append(rows,
			action("update.restart", k.tr(txtRestart), false, false, func() {
				confirm.Set(false)
				msg.Set(k.tr(txtRestarting))
				k.do(background(k.sys.Reboot), func(err error) {
					if err != nil {
						msg.Set(k.errText(err))
					}
				})
			}),
			action("update.cancel", k.tr(txtCancel), false, false, func() { confirm.Set(false) }))
	} else {
		rows = append(rows, action("update", k.tr(txtRestartUpdate), false, !k.sys.Can(system.CanPower), func() { confirm.Set(true) }))
	}
	return ui.VStack(section(k.tr(txtThisProgram), footer, rows...), status(msg.Get(), false)).Gap(6)
}

// systemUpdates checks for and installs the updates of kind of the
// packages of the operating system; ask holds the installation until the
// warning is answered.
func (k *Kiosk) systemUpdates(ctx *gift.Context, kind system.UpdateKind, ask *gift.State[*pendingInstall]) gift.View {
	pkgs := ctx.State("pkgs", (*[]system.Package)(nil))
	run := ctx.State("run", (*updateRun)(nil))
	msg := ctx.State("msg", "")
	busy := ctx.State("busy", false)
	ctx.Read(pkgs)
	ctx.Read(run)
	ctx.Read(msg)
	ctx.Read(busy)
	info := use(ctx, k, "info", k.sys.Info)
	can := k.sys.Can(system.CanUpdates)
	dist := kind == system.DistributionUpgrade
	key := func(s string) string {
		if dist {
			return "dist." + s
		}
		return s
	}
	check := func() {
		busy.Set(true)
		msg.Set(k.tr(txtCheckingUpd))
		go func() {
			p, err := k.sys.CheckUpdates(context.Background(), kind)
			k.post(func() {
				busy.Set(false)
				msg.Set(k.errText(err))
				if err == nil {
					pkgs.Set(&p)
					if len(p) == 0 {
						msg.Set(k.trv(txtUpToDate, i18n.String("name", k.sys.Platform().Name)))
					}
				}
			})
		}()
	}
	install := func() {
		r := &updateRun{}
		run.Set(r)
		busy.Set(true)
		go func() {
			err := k.sys.InstallUpdates(context.Background(), kind, func(p system.Progress) {
				k.post(func() { run.Set(&updateRun{progress: p}) })
			})
			k.post(func() {
				busy.Set(false)
				run.Set(&updateRun{done: true, err: err, progress: system.Progress{Fraction: 1}})
				if err == nil {
					pkgs.Set(nil)
				}
				info.reload()
			})
		}()
	}
	plat := k.sys.Platform()
	var rows []gift.View
	if !dist {
		rows = append(rows, value(plat.Name, plat.Version))
	}
	if r := run.Get(); r != nil && !r.done {
		rows = append(rows, ui.Row(k.progressText(r.progress)).Key("kiosk."+key("update.status")),
			ui.Row("").Accessory(ui.ProgressBar(r.progress.Fraction).Flex(1).Key("kiosk."+key("update.progress"))))
	} else if p := pkgs.Get(); p != nil && len(*p) > 0 {
		for _, pk := range *p {
			sub := pk.Current + " → " + pk.Candidate
			if pk.Remove {
				sub = pk.Current + " · " + k.tr(txtRemoved)
			}
			rows = append(rows, ui.Row(pk.Name).Subtitle(sub).Key("kiosk."+key("pkg."+pk.Name)))
		}
		verb := k.trn(txtInstallUpdates, len(*p))
		if dist {
			verb = k.trn(txtDistInstall, len(*p))
		}
		rows = append(rows, action(key("install"), verb, false, busy.Get() || !can, func() {
			ask.Set(&pendingInstall{kind: kind, run: install})
		}))
	} else {
		verb := k.tr(txtCheckUpdates)
		if dist {
			verb = k.tr(txtDistCheck)
		}
		rows = append(rows, action(key("check"), verb, false, busy.Get() || !can, check))
	}
	title, footer := k.tr(txtPackages), k.tr(txtPackagesFooter)
	if dist {
		title, footer = k.tr(txtDistribution), k.tr(txtDistFooter)
		if plat.Kind == system.RaspberryPiOS {
			footer += " " + k.tr(txtPiFooter)
		}
	}
	kids := []gift.View{section(title, footer, rows...)}
	if r := run.Get(); r != nil && r.done {
		if r.err != nil {
			kids = append(kids, status(k.errText(r.err), true))
		} else {
			kids = append(kids, status(k.tr(txtUpdatesDone), false))
		}
	}
	if info.val.RebootRequired {
		kids = append(kids, section("", k.tr(txtAfterRestart),
			action(key("restart"), k.tr(txtRestartNow), false, !k.sys.Can(system.CanPower), func() {
				k.do(background(k.sys.Reboot), func(err error) { msg.Set(k.errText(err)) })
			})))
	}
	kids = append(kids, status(msg.Get(), false))
	return ui.VStack(kids...).Gap(6)
}

// releaseUpgrade offers the upgrade to the next release of the operating
// system, where it is supported in place.
func (k *Kiosk) releaseUpgrade(ctx *gift.Context) gift.View {
	rel := use(ctx, k, "release", k.sys.Release)
	msg := ctx.State("msg", "")
	confirm := ctx.State("confirm", false)
	busy := ctx.State("busy", false)
	ctx.Read(msg)
	ctx.Read(confirm)
	ctx.Read(busy)
	r := rel.val
	var rows []gift.View
	switch {
	case !rel.done:
		rows = append(rows, ui.Row(k.tr(txtChecking)))
	case r.Available:
		rows = append(rows, value(k.tr(txtAvailable), r.Name),
			action("upgrade", k.trv(txtUpgradeTo, i18n.String("name", r.Name)), false, busy.Get() || !r.Supported || !k.sys.Can(system.CanReleaseUpgrade),
				func() { confirm.Set(true) }))
	default:
		rows = append(rows, value(k.tr(txtNewRelease), k.tr(txtNone)))
	}
	if confirm.Get() {
		rows = []gift.View{
			ui.Row(k.trv(txtUpgradeAsk, i18n.String("name", r.Name))).Subtitle(k.tr(txtUpgradeDetail)),
			action("upgrade", k.tr(txtUpgrade), false, false, func() {
				confirm.Set(false)
				busy.Set(true)
				msg.Set(k.tr(txtUpgrading))
				k.do(background(func(ctx context.Context) error { return k.sys.UpgradeRelease(ctx, nil) }), func(err error) {
					busy.Set(false)
					if err != nil {
						msg.Set(k.errText(err))
						return
					}
					msg.Set(k.tr(txtUpgradeDone))
				})
			}),
			action("cancel", k.tr(txtCancel), false, false, func() { confirm.Set(false) }),
		}
	}
	return ui.VStack(section(k.tr(txtReleaseUpgrade), k.systemText(r.Note), rows...), status(msg.Get(), false)).Gap(6)
}

func (k *Kiosk) startupPage(ctx *gift.Context, n *navigator, _ string) gift.View {
	st := use(ctx, k, "startup", k.sys.Startup)
	msg := ctx.State("msg", "")
	busy := ctx.State("busy", false)
	ctx.Read(msg)
	ctx.Read(busy)
	s := st.val
	setBoot := func(b system.Boot, now bool) func() {
		return func() {
			busy.Set(true)
			k.do(background(func(ctx context.Context) error { return k.setBoot(ctx, b, now) }), func(err error) {
				busy.Set(false)
				msg.Set(k.errText(err))
				st.reload()
			})
		}
	}
	check := func(on bool) gift.View {
		if !on {
			return ui.Box().Frame(18, 18)
		}
		return ui.Text("✓").FontSize(17).Foreground(ui.ColorAccent)
	}
	var kids []gift.View
	if s.Installed {
		kids = append(kids, section(k.tr(txtStartInto), "",
			ui.Row(k.cfg.Title).Subtitle(k.tr(txtFullScreen)).Accessory(check(s.Boot == system.BootKiosk)).
				Disabled(!k.canSetBoot() || busy.Get()).OnTap(setBoot(system.BootKiosk, false)).Key("kiosk.boot.kiosk"),
			ui.Row(k.tr(txtDesktop)).Subtitle(k.trv(txtDesktopOf, i18n.String("name", k.sys.Platform().Name))).Accessory(check(s.Boot == system.BootDesktop)).
				Disabled(!k.canSetBoot() || busy.Get() || !s.Desktop).OnTap(setBoot(system.BootDesktop, false)).Key("kiosk.boot.desktop"),
		))
		if s.Kiosk {
			kids = append(kids, section("", k.tr(txtToDesktopNote),
				action("desktop", k.tr(txtToDesktop), false, !k.canSetBoot() || !s.Desktop || busy.Get(), setBoot(system.BootDesktop, true))))
		} else {
			kids = append(kids, section("", k.tr(txtToKioskNote),
				action("kiosk", k.tr(txtToKiosk), false, !k.canSetBoot() || busy.Get(), setBoot(system.BootKiosk, true))))
		}
		rows := []gift.View{value(k.tr(txtProgram), s.Executable)}
		if s.Source != nil {
			rows = append(rows, value(k.tr(txtSource), s.Source.Package+"@"+s.Source.Branch))
		}
		kids = append(kids, section(k.tr(txtInstalled), "", rows...))
	} else {
		// One way installs a program as the kiosk: the kiosk installer,
		// from the repository of its main package.
		kids = append(kids, section(k.tr(txtKiosk), k.trv(txtInstallNote, i18n.String("title", k.cfg.Title)),
			ui.Row(k.tr(txtInstaller)).Subtitle(system.InstallCommand(mainPackage())).Key("kiosk.install.command")))
	}
	kids = append(kids, status(msg.Get(), false))
	return scroll(kids...)
}

func (k *Kiosk) passcodePage(ctx *gift.Context, n *navigator, _ string) gift.View {
	setting := ctx.State("setting", false)
	msg := ctx.State("msg", "")
	rev := ctx.State("rev", 0)
	ctx.Read(setting)
	ctx.Read(msg)
	ctx.Read(rev)
	if k.cfg.PIN != "" {
		return scroll(section("", k.tr(txtPINFixed),
			value(k.tr(txtPasscode), k.trv(txtDigits, i18n.Int("n", len(k.cfg.PIN))))))
	}
	has := k.store.digits("") > 0
	var kids []gift.View
	if has {
		kids = append(kids, section("", "", action("change-pin", k.tr(txtChangePIN), false, false, func() { setting.Set(true) }),
			action("pin-off", k.tr(txtPINOff), true, false, func() {
				msg.Set(k.errText(k.store.setPIN("")))
				rev.Set(rev.Get() + 1)
			})))
		prot := k.store.protects()
		toggle := func(key, label string, a Area) gift.View {
			return ui.Row(label).Accessory(ui.Toggle(prot&a != 0, func(on bool) {
				p := k.store.protects()
				if on {
					p |= a
				} else {
					p &^= a
				}
				if p == 0 {
					p = AreaSettings
				}
				msg.Set(k.errText(k.store.setProtects(p)))
				rev.Set(rev.Get() + 1)
			}).Key("kiosk.protect." + key))
		}
		rows := []gift.View{toggle("settings", k.tr(txtSettings), AreaSettings), toggle("network", k.tr(txtNetwork), AreaNetwork),
			toggle("updates", k.tr(txtSoftwareUpdate), AreaUpdates), toggle("system", k.tr(txtSystem), AreaSystem)}
		if len(k.cfg.Pages) > 0 || k.protectsApps() {
			rows = append(rows, toggle("app", k.cfg.Title, AreaApp))
		}
		kids = append(kids, section(k.tr(txtRequirePIN), k.tr(txtRequireFooter), rows...))
	} else {
		kids = append(kids, section("", k.tr(txtPINFooter),
			action("pin-on", k.tr(txtPINOn), false, false, func() { setting.Set(true) })))
	}
	kids = append(kids, status(msg.Get(), true))
	page := scroll(kids...)
	if !setting.Get() {
		return page
	}
	return ui.ZStack(fill{page}, fill{gift.Component("setup", func(ctx *gift.Context) gift.View {
		return k.pinSetup(ctx, func(pin string) {
			setting.Set(false)
			if pin != "" {
				msg.Set(k.errText(k.store.setPIN(pin)))
			}
			rev.Set(rev.Get() + 1)
		})
	})})
}

// mainPackage is the main package of the program, as the kiosk installer
// takes it, or a stand-in if the build does not say.
func mainPackage() string {
	if bi, ok := debug.ReadBuildInfo(); ok && strings.Contains(bi.Path, ".") && !strings.HasSuffix(bi.Path, ".test") {
		return bi.Path
	}
	return "example.com/app/cmd/app"
}
