//go:build linux

package system

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// KeepKiosk takes back what the scripts of a package took from the kiosk
// installed on this system, and names what it took back. It needs root and
// does nothing without a kiosk.
//
// An upgrade of Raspberry Pi OS takes two things. The script of lightdm
// points display-manager.service at lightdm again, after which the device
// starts lightdm's login beside the kiosk, and the one of rpd-plym-splash
// makes pix Plymouth's theme again. The kiosk is wanted as long as its unit
// is enabled for graphical.target, which [System.SetBoot] undoes for the
// desktop and no package touches; the look of the start belongs to every
// installed kiosk, as [System.Install] gave it.
//
// Where everything is as the kiosk left it, it costs a look at two links,
// the command line and Plymouth's theme. Where the desktop's display
// manager already runs beside the kiosk, it stops it and restarts the
// kiosk.
//
// [System.InstallUpdates] calls it after apt, and the installer of
// cmd/kiosk-installer at every start and after every run of dpkg.
func KeepKiosk(ctx context.Context) ([]string, error) {
	s, ok := open().(*linuxSystem)
	if !ok || !s.plat.Root {
		return nil, nil
	}
	defer func() {
		if s.bus != nil {
			s.bus.Close()
		}
	}()
	return s.keepKiosk(ctx)
}

func (s *linuxSystem) keepKiosk(ctx context.Context) ([]string, error) {
	name, _ := installedKiosk()
	if name == "" || !s.plat.Root {
		return nil, nil
	}
	var kept []string
	if kioskWanted(name) && currentManager() != unitName(name) {
		desktop := desktopManager(name)
		_, err := run(ctx, nil, "systemctl", "is-active", "--quiet", desktop)
		running := desktop != "" && err == nil
		if err := s.SetBoot(ctx, BootKiosk, false); err != nil {
			return kept, err
		}
		kept = append(kept, "display-manager.service from "+cmpOr(desktop, "the desktop"))
		// The kiosk starts anew rather than getting its terminal back: on
		// the way back from another terminal labwc turns the screens back
		// to their natural turn, and only a new session turns them as the
		// kiosk wants. A kiosk that calls this ends here; the restart is
		// queued without waiting for it.
		if running {
			run(ctx, nil, "systemctl", "stop", desktop)
			run(ctx, nil, "systemctl", "--no-block", "restart", unitName(name))
		}
	}
	conf := map[string]string{}
	if b, err := os.ReadFile(configDir(name) + "/kiosk.conf"); err == nil {
		conf = parseKeyFile(string(b))
	}
	output, r := conf["output"], rotationOf(conf["rotation"])
	if bootLookLost(ctx, output, r) {
		first := screen{}
		if sc := connectedScreens("/sys/class/drm", output, r); len(sc) > 0 {
			first = sc[0]
		}
		if err := setBootLook(ctx, name, output, r, first); err != nil {
			return kept, err
		}
		kept = append(kept, "the look of the start")
	}
	return kept, nil
}

// keepAfterApt is [KeepKiosk] after a run of apt by the kiosk, the reason
// of a failed run included, as a package may have been configured before
// another one failed. Putting a theme into the initramfs takes a while; the
// caller holds its inhibitor until it is done.
func (s *linuxSystem) keepAfterApt(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
	defer cancel()
	s.keepKiosk(ctx)
}

// kioskWanted reports whether the unit of the kiosk name is enabled, which
// is what [System.SetBoot] makes it for the kiosk and undoes for the
// desktop.
func kioskWanted(name string) bool {
	_, err := os.Lstat(filepath.Join("/etc/systemd/system/graphical.target.wants", unitName(name)))
	return err == nil
}

// bootLookLost reports whether the start of the device lost the look of the
// kiosk: its turn on the command line, or Plymouth's theme.
func bootLookLost(ctx context.Context, output string, r Rotation) bool {
	if b, err := os.ReadFile(cmdlinePath); err == nil {
		if c, ok := withPanelOrientation(string(b), output, r); ok && c != string(b) {
			return true
		}
	}
	if !fileExists(plymouthTheme) {
		return false
	}
	if !fileExists(filepath.Join(splashDir, splashTheme+".plymouth")) {
		return true
	}
	cur, err := run(ctx, nil, plymouthTheme)
	return err == nil && strings.TrimSpace(cur) != splashTheme
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
