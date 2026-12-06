package system

import (
	"image"
	_ "image/jpeg" // the formats of a background
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A kiosk can have pictures behind the program, which swaybg draws from
// the start of the session: while the program starts, while an installer
// brings it up to date first and whenever it restarts. Of several pictures
// each screen gets the one closest to its shape and then to its size.

// backgroundDir holds the pictures of a kiosk.
func backgroundDir(name string) string { return configDir(name) + "/backgrounds" }

// bgImage is a picture of the background and its size in pixels.
type bgImage struct {
	path string
	w, h int
}

// screen is a connected screen and its size in pixels as the program sees
// it, turned.
type screen struct {
	name string
	w, h int
}

// loadBackgrounds reads the sizes of the pictures in dir, in the order of
// their names; a file that is not a picture is left out.
func loadBackgrounds(dir string) []bgImage {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []bgImage
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		p := filepath.Join(dir, e.Name())
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		c, _, err := image.DecodeConfig(f)
		f.Close()
		if err == nil && c.Width > 0 && c.Height > 0 {
			out = append(out, bgImage{path: p, w: c.Width, h: c.Height})
		}
	}
	return out
}

// pickBackground returns the picture for a screen of w by h pixels: the
// one closest to its shape, of those the smallest that covers it, and if
// none covers it the largest.
func pickBackground(imgs []bgImage, w, h int) (bgImage, bool) {
	if len(imgs) == 0 {
		return bgImage{}, false
	}
	best := imgs[0]
	for _, im := range imgs[1:] {
		if betterBackground(im, best, w, h) {
			best = im
		}
	}
	return best, true
}

func betterBackground(a, b bgImage, w, h int) bool {
	if w <= 0 || h <= 0 {
		return a.w*a.h > b.w*b.h
	}
	// The shape counts first: a picture of another shape loses its edges
	// to fill the screen. Shapes closer than 2 % count as the same.
	shape := math.Log(float64(w) / float64(h))
	da := math.Abs(math.Log(float64(a.w)/float64(a.h)) - shape)
	db := math.Abs(math.Log(float64(b.w)/float64(b.h)) - shape)
	if math.Abs(da-db) > 0.02 {
		return da < db
	}
	ca, cb := a.w >= w && a.h >= h, b.w >= w && b.h >= h
	if ca != cb {
		return ca
	}
	if ca {
		return a.w*a.h < b.w*b.h
	}
	return a.w*a.h > b.w*b.h
}

// renderBackground is the line of the labwc autostart that draws the
// background: swaybg with a picture for every screen and, for a screen
// connected later, the one of the first. Empty without pictures.
func renderBackground(imgs []bgImage, screens []screen) string {
	if len(imgs) == 0 {
		return ""
	}
	first := screen{}
	if len(screens) > 0 {
		first = screens[0]
	}
	im, _ := pickBackground(imgs, first.w, first.h)
	args := []string{"swaybg", "-o", "*", "-i", im.path, "-m", "fill"}
	for _, s := range screens {
		if im, _ := pickBackground(imgs, s.w, s.h); s.name != "" {
			args = append(args, "-o", s.name, "-i", im.path, "-m", "fill")
		}
	}
	return shellQuote(args) + " &"
}

// connectedScreens returns the screens connected to the cards of the DRM
// directory, such as /sys/class/drm, with the size of their preferred mode;
// the screen named output first and turned by r.
func connectedScreens(drm, output string, r Rotation) []screen {
	matches, _ := filepath.Glob(filepath.Join(drm, "card*-*"))
	var out []screen
	for _, m := range matches {
		_, name, _ := strings.Cut(filepath.Base(m), "-")
		status, _ := os.ReadFile(m + "/status")
		if strings.HasPrefix(name, "Writeback") || strings.TrimSpace(string(status)) != "connected" {
			continue
		}
		s := screen{name: name}
		if b, err := os.ReadFile(m + "/modes"); err == nil {
			mode, _, _ := strings.Cut(string(b), "\n")
			ws, hs, _ := strings.Cut(strings.TrimSpace(mode), "x")
			s.w, s.h = atoi(ws), atoi(hs)
		}
		if name == output && (r == Rotate90 || r == Rotate270) {
			s.w, s.h = s.h, s.w
		}
		out = append(out, s)
	}
	slices.SortStableFunc(out, func(a, b screen) int {
		switch {
		case a.name == output && b.name != output:
			return -1
		case b.name == output && a.name != output:
			return 1
		}
		return strings.Compare(a.name, b.name)
	})
	return out
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// startRotation is the rotation an installation that wants o starts the
// panel, the first of screens, with; false if it is to stay as it is built.
func startRotation(o Orientation, screens []screen) (Rotation, bool) {
	if len(screens) == 0 || screens[0].w <= 0 || screens[0].h <= 0 {
		return Rotate0, false
	}
	upright := screens[0].h > screens[0].w
	switch {
	case o == Landscape && upright:
		return Rotate270, true
	case o == Portrait && !upright:
		return Rotate90, true
	}
	return Rotate0, false
}

// ScreenSize returns the size in pixels of the screen of the kiosk name as
// its program sees it, turned as its settings turn it, from what the kiosk
// wrote and the screens the kernel reports; zeros where it knows none. It
// does not ask the compositor, which may not have turned the screen yet.
func ScreenSize(name string) (w, h int) {
	conf := map[string]string{}
	if b, err := os.ReadFile(configDir(name) + "/kiosk.conf"); err == nil {
		conf = parseKeyFile(string(b))
	}
	s := connectedScreens("/sys/class/drm", conf["output"], rotationOf(conf["rotation"]))
	if len(s) == 0 {
		return 0, 0
	}
	return s[0].w, s[0].h
}
