package kiosk

import (
	"context"
	"os"
	"path/filepath"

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

func (k *Kiosk) updatesPage(ctx *gift.Context, n *navigator, _ string) gift.View {
	var kids []gift.View
	if k.cfg.Updates.App && k.cfg.AppUpdater != nil {
		kids = append(kids, gift.Component("app", k.appUpdates))
	}
	if k.cfg.Updates.System {
		kids = append(kids, gift.Component("system", k.systemUpdates))
	}
	if k.cfg.Updates.Release {
		kids = append(kids, gift.Component("release", k.releaseUpgrade))
	}
	if len(kids) == 0 {
		kids = append(kids, status(k.tr(txtSupplier), false))
	}
	return scroll(kids...)
}

// appUpdates looks for a new version of the program and installs it in its
// place, then starts it again.
func (k *Kiosk) appUpdates(ctx *gift.Context) gift.View {
	rel := ctx.State("release", (*AppRelease)(nil))
	msg := ctx.State("msg", "")
	busy := ctx.State("busy", false)
	frac := ctx.State("frac", -1.0)
	ctx.Read(rel)
	ctx.Read(msg)
	ctx.Read(busy)
	ctx.Read(frac)
	check := func() {
		busy.Set(true)
		msg.Set(k.tr(txtChecking))
		go func() {
			r, err := k.cfg.AppUpdater.Check(context.Background())
			k.post(func() {
				busy.Set(false)
				if err != nil {
					msg.Set(k.errText(err))
					return
				}
				if !newer(r.Version, k.cfg.Version) {
					msg.Set(k.trv(txtUpToDate, i18n.String("name", k.cfg.Title)))
					rel.Set(nil)
					return
				}
				msg.Set("")
				rel.Set(&r)
			})
		}()
	}
	install := func() {
		r := rel.Get()
		busy.Set(true)
		go func() {
			err := k.installApp(context.Background(), *r, func(f float64) { k.post(func() { frac.Set(f) }) })
			k.post(func() {
				busy.Set(false)
				frac.Set(-1)
				if err != nil {
					msg.Set(k.errText(err))
				}
			})
		}()
	}
	rows := []gift.View{value(k.cfg.Title, k.cfg.Version)}
	if r := rel.Get(); r != nil {
		rows = append(rows, ui.Row(k.trv(txtVersion, i18n.String("v", r.Version))).Subtitle(r.Notes).Key("kiosk.app.release"))
		if f := frac.Get(); f >= 0 {
			rows = append(rows, ui.Row("").Accessory(ui.ProgressBar(f).Flex(1)))
		}
		rows = append(rows, action("download", k.tr(txtDownload), false, busy.Get(), install))
	} else {
		rows = append(rows, action("check", k.tr(txtCheckUpdates), false, busy.Get(), check))
	}
	return ui.VStack(section(k.tr(txtThisProgram), "", rows...), status(msg.Get(), false)).Gap(6)
}

// installApp downloads a version of the program, puts it in the place of
// the running one and restarts the kiosk.
func (k *Kiosk) installApp(ctx context.Context, r AppRelease, progress func(float64)) error {
	st, err := k.sys.Startup(ctx)
	if err != nil {
		return err
	}
	if !st.Installed || st.Executable == "" {
		return errNotInstalled
	}
	path, err := k.cfg.AppUpdater.Download(ctx, r, filepath.Dir(st.Executable), progress)
	if err != nil {
		return err
	}
	if err := os.Chmod(path, 0o755); err != nil {
		return err
	}
	if err := os.Rename(path, st.Executable); err != nil {
		os.Remove(path)
		return err
	}
	// The unit starts the program again when it ends.
	if st.Kiosk {
		k.post(func() { os.Exit(0) })
	}
	return nil
}

// systemUpdates checks for and installs the updates of the packages of the
// operating system.
func (k *Kiosk) systemUpdates(ctx *gift.Context) gift.View {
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
	check := func() {
		busy.Set(true)
		msg.Set(k.tr(txtCheckingUpd))
		go func() {
			p, err := k.sys.CheckUpdates(context.Background())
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
			err := k.sys.InstallUpdates(context.Background(), func(p system.Progress) {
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
	rows := []gift.View{value(plat.Name, plat.Version)}
	if r := run.Get(); r != nil && !r.done {
		rows = append(rows, ui.Row(r.progress.Status).Key("kiosk.update.status"),
			ui.Row("").Accessory(ui.ProgressBar(r.progress.Fraction).Flex(1).Key("kiosk.update.progress")))
	} else if p := pkgs.Get(); p != nil && len(*p) > 0 {
		for _, pk := range *p {
			rows = append(rows, ui.Row(pk.Name).Subtitle(pk.Current+" → "+pk.Candidate).Key("kiosk.pkg."+pk.Name))
		}
		rows = append(rows, action("install", k.trn(txtInstallUpdates, len(*p)), false, busy.Get() || !can, install))
	} else {
		rows = append(rows, action("check", k.tr(txtCheckUpdates), false, busy.Get() || !can, check))
	}
	footer := ""
	if plat.Kind == system.RaspberryPiOS {
		footer = k.tr(txtPiFooter)
	}
	kids := []gift.View{section(k.tr(txtSystem), footer, rows...)}
	if r := run.Get(); r != nil && r.done {
		if r.err != nil {
			kids = append(kids, status(k.errText(r.err), true))
		} else {
			kids = append(kids, status(k.tr(txtUpdatesDone), false))
		}
	}
	if info.val.RebootRequired {
		kids = append(kids, section("", k.tr(txtAfterRestart),
			action("restart", k.tr(txtRestartNow), false, !k.sys.Can(system.CanPower), func() {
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
				Disabled(!k.canInstall() || busy.Get()).OnTap(setBoot(system.BootKiosk, false)).Key("kiosk.boot.kiosk"),
			ui.Row(k.tr(txtDesktop)).Subtitle(k.trv(txtDesktopOf, i18n.String("name", k.sys.Platform().Name))).Accessory(check(s.Boot == system.BootDesktop)).
				Disabled(!k.canInstall() || busy.Get() || !s.Desktop).OnTap(setBoot(system.BootDesktop, false)).Key("kiosk.boot.desktop"),
		))
		if s.Kiosk {
			kids = append(kids, section("", k.tr(txtToDesktopNote),
				action("desktop", k.tr(txtToDesktop), false, !k.canInstall() || !s.Desktop || busy.Get(), setBoot(system.BootDesktop, true))))
		} else {
			kids = append(kids, section("", k.tr(txtToKioskNote),
				action("kiosk", k.tr(txtToKiosk), false, !k.canInstall() || busy.Get(), setBoot(system.BootKiosk, true))))
		}
		kids = append(kids, section(k.tr(txtInstalled), "", value(k.tr(txtProgram), s.Executable)))
	} else {
		footer := k.trv(txtInstallNote, i18n.String("title", k.cfg.Title))
		install := func() {
			busy.Set(true)
			msg.Set(k.tr(txtInstalling))
			go func() {
				err := k.install(context.Background())
				k.post(func() {
					busy.Set(false)
					msg.Set(k.errText(err))
					if err == nil {
						msg.Set(k.tr(txtInstalledNow))
					}
					st.reload()
				})
			}()
		}
		kids = append(kids, section(k.tr(txtKiosk), footer,
			action("install", k.tr(txtInstallKiosk), false, busy.Get() || !k.canInstall(), install)))
		if !k.canInstall() {
			kids = append(kids, status(k.tr(txtNeedsLinux), false))
		}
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
