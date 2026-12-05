package system

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEachScreenGetsTheBackgroundClosestToItsShapeAndSize(t *testing.T) {
	imgs := []bgImage{
		{path: "16x9-hd.jpg", w: 1280, h: 720},
		{path: "16x9-fhd.jpg", w: 1920, h: 1080},
		{path: "16x9-uhd.jpg", w: 3840, h: 2160},
		{path: "9x16-fhd.jpg", w: 1080, h: 1920},
		{path: "16x10.jpg", w: 1920, h: 1200},
	}
	for _, c := range []struct {
		w, h int
		want string
	}{
		{1920, 1080, "16x9-fhd.jpg"}, // the same
		{1366, 768, "16x9-fhd.jpg"},  // the smallest that covers it
		{1280, 720, "16x9-hd.jpg"},
		{7680, 4320, "16x9-uhd.jpg"}, // none covers it: the largest
		{1200, 1920, "9x16-fhd.jpg"}, // an upright panel
		{720, 1280, "9x16-fhd.jpg"},
		{1280, 800, "16x10.jpg"},
		{1024, 768, "16x10.jpg"}, // 4:3 is closest to 16:10
		{0, 0, "16x9-uhd.jpg"},   // unknown: the largest
	} {
		got, ok := pickBackground(imgs, c.w, c.h)
		if !ok || got.path != c.want {
			t.Errorf("%dx%d got %s, want %s", c.w, c.h, got.path, c.want)
		}
	}
	if _, ok := pickBackground(nil, 1920, 1080); ok {
		t.Error("a background without pictures")
	}
}

func TestTheBackgroundIsDrawnBySwaybgForEveryScreen(t *testing.T) {
	imgs := []bgImage{{path: "/etc/k/backgrounds/wide.jpg", w: 1920, h: 1080}, {path: "/etc/k/backgrounds/tall.jpg", w: 1080, h: 1920}}
	got := renderBackground(imgs, []screen{{name: "DSI-2", w: 1200, h: 1920}, {name: "HDMI-A-1", w: 1920, h: 1080}})
	want := "swaybg -o '*' -i /etc/k/backgrounds/tall.jpg -m fill -o DSI-2 -i /etc/k/backgrounds/tall.jpg -m fill -o HDMI-A-1 -i /etc/k/backgrounds/wide.jpg -m fill &"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	if got := renderBackground(nil, []screen{{name: "DSI-2"}}); got != "" {
		t.Fatalf("without pictures: %s", got)
	}
	a := renderAutostart("DSI-2", Rotate90, "swaybg &")
	if !strings.HasSuffix(a, "--transform 90\nswaybg &\n") {
		t.Fatalf("the background is not drawn after the screen is turned:\n%s", a)
	}
}

// The screens are read from sysfs, the panel first and turned.
func TestTheConnectedScreensAreReadFromTheCards(t *testing.T) {
	drm := t.TempDir()
	for name, c := range map[string][2]string{
		"card0-DSI-2":       {"connected", "1200x1920\n"},
		"card2-HDMI-A-1":    {"connected", "1920x1080\n1280x720\n"},
		"card2-HDMI-A-2":    {"disconnected", ""},
		"card2-Writeback-1": {"unknown", ""},
	} {
		dir := filepath.Join(drm, name)
		os.MkdirAll(dir, 0o755)
		os.WriteFile(filepath.Join(dir, "status"), []byte(c[0]+"\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "modes"), []byte(c[1]), 0o644)
	}
	got := connectedScreens(drm, "DSI-2", Rotate270)
	want := []screen{{"DSI-2", 1920, 1200}, {"HDMI-A-1", 1920, 1080}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := connectedScreens(drm, "", Rotate0); got[0].name != "DSI-2" || got[0].w != 1200 {
		t.Fatalf("without a panel: %v", got)
	}
}

func TestTheBackgroundsAreReadWithTheirSizes(t *testing.T) {
	dir := t.TempDir()
	for name, size := range map[string][2]int{"b-wide.png": {64, 36}, "a-tall.png": {36, 64}} {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		img := image.NewPaletted(image.Rect(0, 0, size[0], size[1]), color.Palette{color.Black})
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not a picture"), 0o644)
	got := loadBackgrounds(dir)
	if len(got) != 2 || filepath.Base(got[0].path) != "a-tall.png" || got[0].w != 36 || got[1].h != 36 {
		t.Fatalf("%+v", got)
	}
}

// An installation that wants landscape turns a panel built upright, and
// leaves one alone that is wide already.
func TestAnInstallationTurnsAPanelToTheShapeItWants(t *testing.T) {
	upright := []screen{{"DSI-2", 1200, 1920}}
	wide := []screen{{"HDMI-A-1", 1920, 1080}}
	for _, c := range []struct {
		o       Orientation
		screens []screen
		want    Rotation
		turn    bool
	}{
		{Landscape, upright, Rotate270, true},
		{Landscape, wide, Rotate0, false},
		{Portrait, wide, Rotate90, true},
		{Portrait, upright, Rotate0, false},
		{AnyOrientation, upright, Rotate0, false},
		{Landscape, nil, Rotate0, false},
	} {
		if r, ok := startRotation(c.o, c.screens); r != c.want || ok != c.turn {
			t.Errorf("%d on %v: %d %v, want %d %v", c.o, c.screens, r, ok, c.want, c.turn)
		}
	}
}
