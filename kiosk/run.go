package kiosk

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/worldiety/gift"
	backend "github.com/worldiety/gift/backend/ebiten"
	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/gift/ui"
)

// actionEnv names what the program does as root instead of opening a
// window: what the settings run through pkexec when the program runs on the
// desktop without root, which is choosing what the device starts into.
// pkexec passes no environment of the caller, so it runs env with the
// variable set, and no argument reaches the flags of the program.
const actionEnv = "GIFT_KIOSK_ACTION"

// The actions of actionEnv.
const (
	actionKiosk      = "kiosk"
	actionDesktop    = "desktop"
	actionKioskNow   = "kiosk-now"
	actionDesktopNow = "desktop-now"
)

// Run runs the kiosk: full screen when it runs as the kiosk of the device,
// in a window on a desktop otherwise. It returns when the window closes.
//
// On a desktop the program runs without root. Its settings then only show
// the system; to choose what the device starts into, Startup asks for the
// password of an administrator through pkexec and runs the program again as
// root, without a window. Run is where that run ends, so a program calls it
// before it does anything else that needs a display. The program is
// installed as the kiosk by cmd/kiosk-installer.
func Run(cfg Config) error {
	if a := os.Getenv(actionEnv); a != "" {
		return actHere(cfg, a)
	}
	k, err := New(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	st, _ := k.sys.Startup(ctx)
	disp, _ := k.sys.Display(ctx)
	cancel()

	bc := backend.Config{Title: cfg.Title, Width: cmp.Or(cfg.Width, 1100), Height: cmp.Or(cfg.Height, 720),
		X11ClassName: cfg.Name, X11InstanceName: cfg.Name, DrawOnDemand: true, IdleTPS: 30}
	// A simulated system only pretends to be the kiosk; the program runs in
	// a window like any other.
	if st.Kiosk && k.sys.Platform().Kind != system.SimulatedKind {
		// A kiosk has a touch screen and no keyboard, shows nothing but the
		// program, and has a screen whose size says how dense it is.
		ui.SetOnScreenKeyboard(nil, true)
		ebiten.SetFullscreen(true)
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
		bc.DirectToScreen = true
		bc.Density = cmp.Or(k.store.scale(), densityFor(disp))
		k.scaled = true
		// The touch panel reports where a finger is on the glass, which does
		// not turn with the picture; the settings turn the screen. Once more
		// a moment later, in case labwc's autostart turned it after this
		// asked.
		backend.SetTouchscreenRotation(int(disp.Rotation))
		go func() {
			time.Sleep(2 * time.Second)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if d, err := k.sys.Display(ctx); err == nil {
				backend.SetTouchscreenRotation(int(d.Rotation))
			}
		}()
	}
	// The keyboard starts in the language of the device; a program that
	// offers its visitors a choice sets the hint with ui.SetKeyboardHint, and
	// one that wants other layouts calls ui.SetKeyboardLanguages from Start.
	ui.SetKeyboardLanguages(nil, ui.KeyboardLanguages{Default: keyboardLanguage(cfg.Language)})
	app := gift.New(gift.Options{Root: k.View})
	k.Attach(app)
	k.applyAppearance()
	if cfg.Start != nil {
		cfg.Start(app)
	}
	if cfg.Window != nil {
		cfg.Window(&bc)
	}
	return backend.Run(app, bc)
}

// densityFor is the density that suits a panel, by how fine it is: one
// logical pixel to every 1/132 inch, the 1x of an iPad, rounded to a
// quarter, so that a finger's 44 points are a little over 8 millimetres on
// any panel. A 7 inch panel of 800 by 480 pixels and 133 per inch is 1, a
// 10 inch one of 1280 by 800 is 1.25, and one of 1920 by 1200 and 226 per
// inch is 1.75. Never below 1, and never so far up that the shorter side of
// the screen is less than 360 logical pixels, the width of a phone: a 5
// inch panel of 1280 by 720 pixels is 2. Unknown sizes keep the monitor's.
func densityFor(d system.Display) float64 {
	ppi := d.PixelsPerInch()
	if ppi <= 0 {
		return 0
	}
	dens := float64(gift.StepDensity(ppi / pointsPerInch))
	if short := float64(min(d.Width, d.Height)); short > 0 {
		for dens > 1 && short/dens < minShortSide {
			dens -= gift.DensityStep
		}
	}
	return dens
}

// scaleSteps are the densities the settings offer for d, whose own is
// auto: two quarters below and above it, as macOS offers "Larger Text" and
// "More Space" for a panel, from 1 and as far as the shorter side keeps
// minShortSide logical pixels.
func scaleSteps(d system.Display, auto float64) []float64 {
	short := float64(min(d.Width, d.Height))
	var out []float64
	for i := -2; i <= 2; i++ {
		s := auto + float64(i)*gift.DensityStep
		if s < 1 || s > gift.MaxDensity || (short > 0 && short/s < minShortSide) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// pointsPerInch is how many logical pixels of a panel at its own density
// make an inch: the 132 of an iPad at 1x.
const pointsPerInch = 132

// minShortSide is the fewest logical pixels the shorter side of the screen
// is laid out in, at any density the kiosk chooses or offers.
const minShortSide = 360

// actHere does an action as root and returns: the second half of
// [Kiosk.privileged] when the program runs on a desktop.
func actHere(cfg Config, action string) error {
	if err := system.CheckName(cfg.Name); err != nil {
		return err
	}
	sys := cfg.System
	if sys == nil {
		sys = system.Open()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	switch action {
	case actionKiosk:
		return sys.SetBoot(ctx, system.BootKiosk, false)
	case actionDesktop:
		return sys.SetBoot(ctx, system.BootDesktop, false)
	case actionKioskNow:
		return sys.SetBoot(ctx, system.BootKiosk, true)
	case actionDesktopNow:
		return sys.SetBoot(ctx, system.BootDesktop, true)
	}
	return fmt.Errorf("kiosk: unknown action %q", action)
}

// canSetBoot reports whether the settings can choose what the device
// starts into: as root through the system, or on a Linux desktop through
// pkexec.
func (k *Kiosk) canSetBoot() bool {
	if k.sys.Platform().Kind == system.SimulatedKind {
		return true
	}
	if k.sys.Platform().Root {
		return k.sys.Can(system.CanInstall)
	}
	if runtime.GOOS != "linux" {
		return false
	}
	_, err := exec.LookPath("pkexec")
	return err == nil
}

// setBoot chooses what the device starts into: directly as root, or
// through pkexec.
func (k *Kiosk) setBoot(ctx context.Context, b system.Boot, now bool) error {
	if k.sys.Platform().Root || k.sys.Platform().Kind == system.SimulatedKind {
		return k.sys.SetBoot(ctx, b, now)
	}
	a := map[[2]bool]string{{false, false}: actionDesktop, {false, true}: actionDesktopNow,
		{true, false}: actionKiosk, {true, true}: actionKioskNow}[[2]bool{b == system.BootKiosk, now}]
	return k.privileged(ctx, a)
}

// privileged runs the program again as root through pkexec, which asks for
// the password of an administrator, to do action; see actionEnv.
func (k *Kiosk) privileged(ctx context.Context, action string) error {
	if !k.canSetBoot() {
		return system.ErrReadOnly
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "pkexec", "/usr/bin/env", actionEnv+"="+action, exe)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && (ee.ExitCode() == 126 || ee.ExitCode() == 127) {
			return errNeedsAdmin
		}
		msg := strings.TrimSpace(out.String())
		if i := strings.LastIndexByte(msg, '\n'); i >= 0 {
			msg = msg[i+1:]
		}
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(msg)
	}
	return nil
}

// applyAppearance installs the theme of the appearance in force: the
// program's, see [Config.Theme], or the light or the dark theme of gift.
func (k *Kiosk) applyAppearance() {
	k.mu.Lock()
	app := k.app
	k.mu.Unlock()
	if app == nil {
		return
	}
	dark := k.Appearance(nil).Dark
	k.dark = dark
	switch {
	case k.cfg.Theme != nil:
		ui.SetTheme(app, k.cfg.Theme(k, dark))
	case dark:
		ui.SetTheme(app, ui.DarkTheme())
	default:
		ui.SetTheme(app, ui.LightTheme())
	}
}

// followClock installs the other theme when the automatic appearance turns
// dark or light with the time.
func (k *Kiosk) followClock() {
	if k.Appearance(nil).Dark != k.dark {
		k.applyAppearance()
	}
}
