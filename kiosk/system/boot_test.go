package system

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestThePanelOrientationFollowsTheTurnOfTheScreen(t *testing.T) {
	pi := "console=serial0,115200 console=tty1 root=PARTUUID=4e639091-02 rootfstype=ext4 fsck.repair=yes rootwait quiet splash plymouth.ignore-serial-consoles\n"
	got, ok := withPanelOrientation(pi, "DSI-2", Rotate90)
	if !ok || !strings.HasSuffix(got, " video=DSI-2:panel_orientation=left_side_up\n") {
		t.Fatalf("turned 90: %q %v", got, ok)
	}
	again, _ := withPanelOrientation(got, "DSI-2", Rotate270)
	if strings.Count(again, "video=") != 1 || !strings.Contains(again, "panel_orientation=right_side_up") {
		t.Fatalf("turned again: %q", again)
	}
	upright, _ := withPanelOrientation(again, "DSI-2", Rotate0)
	if upright != pi {
		t.Fatalf("upright again:\n%q\nwant\n%q", upright, pi)
	}
	// Somebody else's option for the screen stays as it is.
	theirs := "root=/dev/mmcblk0p2 video=DSI-2:800x480@60,rotate=90\n"
	if got, ok := withPanelOrientation(theirs, "DSI-2", Rotate90); ok || got != theirs {
		t.Fatalf("their option: %q %v", got, ok)
	}
	// A start without a splash asks for one.
	if got, _ := withPanelOrientation("root=/dev/sda2 rootwait\n", "HDMI-A-1", Rotate0); got != "root=/dev/sda2 rootwait quiet splash\n" {
		t.Fatalf("no splash: %q", got)
	}
}

func TestTheSplashCoversTheScreenWithThePicture(t *testing.T) {
	files := splashFiles([]byte("png"))
	for _, f := range []string{"gift-kiosk.plymouth", "gift-kiosk.script", "splash.png"} {
		if len(files[f]) == 0 {
			t.Fatalf("no %s", f)
		}
	}
	if !strings.Contains(string(files["gift-kiosk.plymouth"]), "ScriptFile=/usr/share/plymouth/themes/gift-kiosk/gift-kiosk.script") {
		t.Errorf("the theme names no script: %s", files["gift-kiosk.plymouth"])
	}
	if !strings.Contains(string(files["gift-kiosk.script"]), "Math.Max(sw / picture.GetWidth(), sh / picture.GetHeight())") {
		t.Error("the script does not cover the screen")
	}
}

// Cover fills the screen and keeps the middle of a picture of another shape.
func TestCoverKeepsTheMiddle(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 300, 100))
	for y := range 100 {
		for x := range 300 {
			c := color.NRGBA{A: 255}
			if x >= 100 && x < 200 {
				c.R = 255
			}
			src.Set(x, y, c)
		}
	}
	out := Cover(src, 50, 50)
	if out.Bounds().Dx() != 50 || out.Bounds().Dy() != 50 {
		t.Fatalf("covered %v", out.Bounds())
	}
	if r := out.NRGBAAt(25, 25).R; r != 255 {
		t.Errorf("the middle is %d, want the red of the middle third", r)
	}
}
