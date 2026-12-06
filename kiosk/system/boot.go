package system

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"

	"golang.org/x/image/draw"
)

// A kiosk looks like itself from the moment the device starts: the kernel
// turns its console and Plymouth its boot splash as the kiosk turns its
// screen, and the splash is the kiosk's background. Both are set where the
// kiosk is installed and where the settings turn the screen, and take
// effect at the next start.
//
// The turn is the panel orientation of the screen on the kernel's command
// line, video=DSI-2:panel_orientation=left_side_up say, which the kernel
// gives its console and Plymouth reads from the screen. It is the setting
// for a panel that is built into its housing turned, which is what a kiosk
// is, and the compositor is not bound by it: the kiosk turns the screen of
// its session itself, as before. The command line is that of a Raspberry
// Pi, /boot/firmware/cmdline.txt; elsewhere the boot loader's is left
// alone.

// cmdlinePath is the kernel command line of a Raspberry Pi.
const cmdlinePath = "/boot/firmware/cmdline.txt"

// panelOrientation is the panel orientation of the kernel that turns the
// console as the compositor's transform r turns the session: a transform
// of 90, counter-clockwise, is the panel whose left side is up.
func panelOrientation(r Rotation) string {
	switch r {
	case Rotate90:
		return "left_side_up"
	case Rotate180:
		return "upside_down"
	case Rotate270:
		return "right_side_up"
	}
	return ""
}

// withPanelOrientation returns cmdline with the panel orientation of
// output set for r: the option of an earlier call is replaced, and none is
// left for an upright screen. It also asks for the quiet start with a
// splash, where neither is asked for. It reports false, and changes
// nothing, where cmdline has another video option for output, which is
// someone else's to change.
func withPanelOrientation(cmdline, output string, r Rotation) (string, bool) {
	fields := strings.Fields(cmdline)
	ours := "video=" + output + ":panel_orientation="
	out := make([]string, 0, len(fields)+3)
	quiet, splash := false, false
	for _, f := range fields {
		switch {
		case strings.HasPrefix(f, ours) && !strings.Contains(f[len(ours):], ","):
			continue
		case strings.HasPrefix(f, "video="+output+":"):
			return cmdline, false
		case f == "quiet":
			quiet = true
		case f == "splash":
			splash = true
		}
		out = append(out, f)
	}
	if !quiet && !splash {
		out = append(out, "quiet", "splash")
	}
	if o := panelOrientation(r); o != "" && output != "" {
		out = append(out, ours+o)
	}
	return strings.Join(out, " ") + "\n", true
}

// splashTheme is the Plymouth theme of a kiosk.
const splashTheme = "gift-kiosk"

// splashDir holds the theme.
const splashDir = "/usr/share/plymouth/themes/" + splashTheme

// splashFiles are the files of the Plymouth theme: its description, the
// script, which covers the screen with the picture as swaybg's fill does,
// and the picture.
func splashFiles(picture []byte) map[string][]byte {
	c := DefaultBackgroundColor
	rgb := fmt.Sprintf("%.3f, %.3f, %.3f", float64(c.R)/255, float64(c.G)/255, float64(c.B)/255)
	return map[string][]byte{
		splashTheme + ".plymouth": []byte(`[Plymouth Theme]
Name=gift kiosk
Description=The background of the kiosk while the device starts
ModuleName=script

[script]
ImageDir=` + splashDir + `
ScriptFile=` + splashDir + `/` + splashTheme + `.script
`),
		splashTheme + ".script": []byte(`# ` + strings.TrimPrefix(kioskMarker, "# ") + `
Window.SetBackgroundTopColor(` + rgb + `);
Window.SetBackgroundBottomColor(` + rgb + `);
picture = Image("splash.png");
sw = Window.GetWidth();
sh = Window.GetHeight();
scale = Math.Max(sw / picture.GetWidth(), sh / picture.GetHeight());
cover = picture.Scale(picture.GetWidth() * scale, picture.GetHeight() * scale);
sprite = Sprite(cover);
sprite.SetX(Window.GetX() + (sw - cover.GetWidth()) / 2);
sprite.SetY(Window.GetY() + (sh - cover.GetHeight()) / 2);
sprite.SetZ(-100);
`),
		"splash.png": picture,
	}
}

// Background returns the picture behind the kiosk name on a screen of w by
// h pixels, turned as the program sees it: of the pictures of its
// install.yml the one closest to the screen's shape, or gift's
// [DefaultBackground] where it has none. It is what the installer draws
// its progress on while it brings the kiosk up to date.
func Background(name string, w, h int) (image.Image, error) {
	if im, ok := pickBackground(loadBackgrounds(backgroundDir(name)), w, h); ok {
		f, err := os.Open(im.path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			return nil, fmt.Errorf("system: background %s: %w", im.path, err)
		}
		return img, nil
	}
	return DefaultBackground(w, h), nil
}

// Cover scales img to cover w by h pixels and cuts off what is beyond, as
// swaybg's fill does.
func Cover(img image.Image, w, h int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	b := img.Bounds()
	if b.Dx() == w && b.Dy() == h {
		draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
		return out
	}
	s := max(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
	sw, sh := float64(w)/s, float64(h)/s
	x0 := int(float64(b.Min.X) + (float64(b.Dx())-sw)/2)
	y0 := int(float64(b.Min.Y) + (float64(b.Dy())-sh)/2)
	src := image.Rect(x0, y0, x0+int(sw+0.5), y0+int(sh+0.5))
	draw.CatmullRom.Scale(out, out.Bounds(), img, src.Intersect(b), draw.Src, nil)
	return out
}

// splashPicture is the boot splash of the kiosk name for a screen of w by
// h pixels, as a PNG.
func splashPicture(name string, w, h int) ([]byte, error) {
	if w <= 0 || h <= 0 {
		w, h = 1920, 1080
	}
	img, err := Background(name, w, h)
	if err != nil {
		img = DefaultBackground(w, h)
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, Cover(img, w, h)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
