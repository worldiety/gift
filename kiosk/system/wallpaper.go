package system

import (
	"image"
	"image/color"
	"math"
	"os"
	"strings"

	"golang.org/x/text/language"
)

// DefaultBackground draws gift's background of a kiosk, w by h pixels: a
// deep blue night that turns aubergine towards the lower right, lit by four
// soft lights in teal, violet, blue and rose, and darker at its edges. It
// is what a kiosk shows behind its program, while it starts and while the
// installer brings it up to date, where the program brings no picture of
// its own, and what the device shows while it boots.
//
// It is drawn and not shipped, so that it fits any screen at its own
// pixels, upright or turned: the lights sit at fractions of the picture.
// The lights are computed at a quarter of the size and enlarged, as there
// is nothing in them a quarter would lose, and the full size gets a
// dither of one step of eight bits, which keeps a slow gradient from
// breaking into bands.
func DefaultBackground(w, h int) *image.NRGBA {
	w, h = max(w, 1), max(h, 1)
	const q = 4
	lw, lh := (w+q-1)/q+1, (h+q-1)/q+1
	low := make([][3]float64, lw*lh)
	diag := math.Hypot(float64(w), float64(h))
	type light struct {
		x, y, r, a float64
		c          [3]float64
	}
	lights := []light{
		{0.12, 0.10, 0.34, 0.62, rgb(0x1F, 0xB5, 0xA8)},
		{0.88, 0.22, 0.30, 0.70, rgb(0x6A, 0x4B, 0xFF)},
		{0.22, 1.02, 0.30, 0.48, rgb(0x2D, 0x6B, 0xFF)},
		{0.80, 0.92, 0.34, 0.52, rgb(0xE0, 0x45, 0x7B)},
	}
	top, bottom := rgb(0x08, 0x0C, 0x22), rgb(0x17, 0x0B, 0x26)
	for j := range lh {
		for i := range lw {
			x, y := float64(i*q), float64(j*q)
			u, v := x/float64(w), y/float64(h)
			t := clamp01(0.65*v + 0.35*u)
			var c [3]float64
			for k := range c {
				c[k] = top[k] + (bottom[k]-top[k])*t
			}
			for _, l := range lights {
				dx, dy := x-l.x*float64(w), y-l.y*float64(h)
				d := math.Hypot(dx, dy) / (l.r * diag)
				g := l.a * math.Exp(-2.6*d*d)
				for k := range c {
					// The screen blend: a light brightens what lies under
					// it and never past white.
					c[k] = 1 - (1-c[k])*(1-l.c[k]*g)
				}
			}
			// The edges fall off, as a picture does under a lens.
			ex, ey := 2*u-1, 2*v-1
			vig := 1 - 0.28*clamp01((ex*ex+ey*ey-0.35)/1.65)
			for k := range c {
				c[k] *= vig
			}
			low[j*lw+i] = c
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		fy := float64(y) / q
		j := min(int(fy), lh-2)
		ty := fy - float64(j)
		for x := range w {
			fx := float64(x) / q
			i := min(int(fx), lw-2)
			tx := fx - float64(i)
			a, b := low[j*lw+i], low[j*lw+i+1]
			c, d := low[(j+1)*lw+i], low[(j+1)*lw+i+1]
			n := dither(x, y)
			o := img.PixOffset(x, y)
			for k := range 3 {
				top := a[k] + (b[k]-a[k])*tx
				bot := c[k] + (d[k]-c[k])*tx
				v := (top+(bot-top)*ty)*255 + n
				img.Pix[o+k] = uint8(max(0, min(255, math.Round(v))))
			}
			img.Pix[o+3] = 255
		}
	}
	return img
}

// DefaultBackgroundColor is the colour of [DefaultBackground] where it has
// no light, for what shows before the picture: a boot splash's border.
var DefaultBackgroundColor = color.NRGBA{R: 0x08, G: 0x0C, B: 0x22, A: 255}

func rgb(r, g, b uint8) [3]float64 {
	return [3]float64{float64(r) / 255, float64(g) / 255, float64(b) / 255}
}

func clamp01(v float64) float64 { return max(0, min(1, v)) }

// dither is a value from -0.5 to 0.5 that looks random and is the same for
// the same pixel: the sum of two hashes, which makes it triangular.
func dither(x, y int) float64 {
	h := func(s uint32) float64 {
		s ^= s >> 16
		s *= 0x7feb352d
		s ^= s >> 15
		s *= 0x846ca68b
		s ^= s >> 16
		return float64(s) / float64(^uint32(0))
	}
	k := uint32(x)*0x9E3779B1 ^ uint32(y)*0x85EBCA77
	return (h(k) + h(k^0xA5A5A5A5)) - 1
}

// Locale returns the language of the system's locale: that of LC_ALL,
// LC_MESSAGES or LANG, and where none is set, as for a service of systemd,
// that of /etc/locale.conf or /etc/default/locale. It is [language.Und]
// where none names one, or where it is C or POSIX.
func Locale() language.Tag {
	env := func(k string) string { return os.Getenv(k) }
	if t := localeOf(env); t != language.Und {
		return t
	}
	for _, f := range []string{"/etc/locale.conf", "/etc/default/locale"} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		m := parseKeyFile(strings.ReplaceAll(string(b), `"`, ""))
		if t := localeOf(func(k string) string { return m[k] }); t != language.Und {
			return t
		}
	}
	return language.Und
}

// localeOf is the language of the first of LC_ALL, LC_MESSAGES and LANG
// that get names.
func localeOf(get func(string) string) language.Tag {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := get(k)
		if v == "" || v == "C" || v == "POSIX" || strings.HasPrefix(v, "C.") {
			continue
		}
		v, _, _ = strings.Cut(v, ".")
		v, _, _ = strings.Cut(v, "@")
		if t, err := language.Parse(strings.ReplaceAll(v, "_", "-")); err == nil {
			return t
		}
	}
	return language.Und
}
