//go:build linux

package system

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// plymouthTheme is the tool that chooses Plymouth's theme and, with -R,
// puts it into the initramfs, from which Plymouth starts.
const plymouthTheme = "/usr/sbin/plymouth-set-default-theme"

// setBootLook gives the next start of the device the turn r of output and
// the background of the kiosk name, on a screen s, as its splash; see
// boot.go. What a device has not, it leaves: without Plymouth there is no
// splash, and without the command line of a Raspberry Pi the console keeps
// its turn.
func setBootLook(ctx context.Context, name, output string, r Rotation, s screen) error {
	if b, err := os.ReadFile(cmdlinePath); err == nil {
		if c, ok := withPanelOrientation(string(b), output, r); ok && c != string(b) {
			if err := writeAtomic(cmdlinePath, []byte(c), 0o755); err != nil {
				return err
			}
		}
	}
	if !fileExists(plymouthTheme) {
		return nil
	}
	pic, err := splashPicture(name, s.w, s.h)
	if err != nil {
		return err
	}
	changed := false
	for rel, b := range splashFiles(pic) {
		p := filepath.Join(splashDir, rel)
		if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, b) {
			continue
		}
		if err := writeAtomic(p, b, 0o644); err != nil {
			return err
		}
		changed = true
	}
	cur, _ := run(ctx, nil, plymouthTheme)
	if !changed && strings.TrimSpace(cur) == splashTheme {
		return nil
	}
	_, err = run(ctx, nil, plymouthTheme, "-R", splashTheme)
	return err
}

// writeDefaultBackgrounds puts gift's background into dir for each screen,
// upright and turned, so that a kiosk whose program brings no picture has
// one behind it too.
func writeDefaultBackgrounds(dir string, screens []screen) error {
	if len(screens) == 0 {
		screens = []screen{{w: 1920, h: 1080}}
	}
	done := map[[2]int]bool{}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	for _, s := range screens {
		for _, wh := range [][2]int{{s.w, s.h}, {s.h, s.w}} {
			if wh[0] <= 0 || wh[1] <= 0 || done[wh] {
				continue
			}
			done[wh] = true
			var buf bytes.Buffer
			if err := enc.Encode(&buf, DefaultBackground(wh[0], wh[1])); err != nil {
				return err
			}
			p := filepath.Join(dir, fmt.Sprintf("gift-%dx%d.png", wh[0], wh[1]))
			if err := writeAtomic(p, buf.Bytes(), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// refreshBootLook is [setBootLook] for a turn of the settings: in the
// background, as putting a theme into the initramfs takes a minute on a
// Raspberry Pi, and without an answer, as the turn of the session is done
// and the start only follows at the next one.
func refreshBootLook(name, output string, r Rotation) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		first := screen{}
		if s := connectedScreens("/sys/class/drm", output, r); len(s) > 0 {
			first = s[0]
		}
		setBootLook(ctx, name, output, r, first)
	}()
}

// ResetBootLook undoes what a kiosk did to the start of the device, for an
// uninstall: the panel orientations it put on the command line go, and
// Plymouth gets the theme of Raspberry Pi OS back where it had the kiosk's.
func ResetBootLook(ctx context.Context) error {
	if b, err := os.ReadFile(cmdlinePath); err == nil {
		var out []string
		for _, f := range strings.Fields(string(b)) {
			if out2, ok := strings.CutPrefix(f, "video="); ok {
				if _, o, found := strings.Cut(out2, ":panel_orientation="); found && !strings.Contains(o, ",") {
					continue
				}
			}
			out = append(out, f)
		}
		if c := strings.Join(out, " ") + "\n"; c != string(b) {
			if err := writeAtomic(cmdlinePath, []byte(c), 0o755); err != nil {
				return err
			}
		}
	}
	if !fileExists(plymouthTheme) {
		return nil
	}
	if cur, _ := run(ctx, nil, plymouthTheme); strings.TrimSpace(cur) == splashTheme {
		if _, err := run(ctx, nil, plymouthTheme, "-R", "pix"); err != nil {
			return err
		}
	}
	return os.RemoveAll(splashDir)
}
