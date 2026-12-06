package kiosk

import (
	"golang.org/x/text/language"
	"net/netip"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/worldiety/gift/kiosk/system"
)

func TestThePINLocksOutAsIOSDoesAndSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kiosk.json")
	s := openStore(path)
	if err := s.setPIN("1111"); err == nil {
		t.Fatal("a PIN of one digit repeated is accepted")
	}
	if err := s.setPIN("2580"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	for i := 1; i <= 3; i++ {
		if v := s.tryPIN("0000", "", now); v.ok || v.wait != 0 {
			t.Fatalf("attempt %d: %+v", i, v)
		}
	}
	if v := s.tryPIN("0000", "", now); v.wait != time.Minute {
		t.Fatalf("the fourth wrong attempt waits %v", v.wait)
	}
	// Restarting the program does not reset the count.
	s = openStore(path)
	if v := s.tryPIN("2580", "", now.Add(30*time.Second)); v.ok {
		t.Fatal("the right PIN is taken while locked out")
	}
	if v := s.tryPIN("2580", "", now.Add(61*time.Second)); !v.ok {
		t.Fatalf("the right PIN after the lockout: %+v", v)
	}
	if s.digits("") != 4 || s.digits("123456") != 6 {
		t.Error("digits")
	}
}

func TestAConfigurationIsReadFromItsFields(t *testing.T) {
	c, err := parseConfig(true, "10.6.6.247", "255.255.255.0", "10.6.6.1", "10.6.6.1, 1.1.1.1")
	if err != nil {
		t.Fatal(err)
	}
	if c.Address != netip.MustParsePrefix("10.6.6.247/24") || len(c.DNS) != 2 {
		t.Fatalf("%+v", c)
	}
	if c, err := parseConfig(true, "10.6.6.247", "/22", "", ""); err != nil || c.Address.Bits() != 22 {
		t.Fatalf("a prefix length as the mask: %+v %v", c, err)
	}
	for _, bad := range [][4]string{{"10.6.6", "255.255.255.0", "", ""}, {"10.6.6.2", "255.0.255.0", "", ""},
		{"10.6.6.2", "24", "10.7.0.1", ""}, {"10.6.6.2", "24", "", "dns"}} {
		if _, err := parseConfig(true, bad[0], bad[1], bad[2], bad[3]); err == nil {
			t.Errorf("%q is accepted", bad)
		}
	}
	if c, err := parseConfig(false, "", "", "", ""); err != nil || c.Address.IsValid() {
		t.Fatalf("automatic: %+v %v", c, err)
	}
}

func TestTheLanguageComesFromTheChoiceTheConfigurationOrTheLocale(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	speaks := func(cfg Config, chosen string) string {
		k := &Kiosk{cfg: cfg, store: openStore(filepath.Join(t.TempDir(), "kiosk.json"))}
		if chosen != "" {
			k.store.setLanguage(chosen)
		}
		b, _ := matchLanguage(k.deviceLanguage()).Base()
		return b.String()
	}
	for _, c := range []struct{ lang, want string }{
		{"de_AT.UTF-8", "de"}, {"de_DE@euro", "de"}, {"en_GB.UTF-8", "en"},
		{"fr_FR.UTF-8", "en"}, {"C.UTF-8", "en"}, {"", "en"},
	} {
		t.Setenv("LANG", c.lang)
		if got := speaks(Config{}, ""); got != c.want {
			t.Errorf("LANG=%q speaks %v, want %s", c.lang, got, c.want)
		}
	}
	t.Setenv("LANG", "en_US.UTF-8")
	if got := speaks(Config{Language: language.German}, ""); got != "de" {
		t.Errorf("the configured language is not taken: %s", got)
	}
	if got := speaks(Config{Language: language.English}, "de"); got != "de" {
		t.Errorf("the language chosen on the device does not win: %s", got)
	}
}

func TestTheAutomaticAppearanceIsDarkAtNight(t *testing.T) {
	at := func(h int) time.Time { return time.Date(2026, 12, 1, h, 30, 0, 0, time.Local) }
	for h, want := range map[int]bool{6: true, 7: false, 12: false, 19: false, 20: true, 23: true} {
		if got := darkAt("auto", at(h)); got != want {
			t.Errorf("automatic at %d:30 is dark %v", h, got)
		}
	}
	if darkAt("light", at(23)) || !darkAt("dark", at(12)) {
		t.Error("a chosen appearance follows the clock")
	}
}

func TestTheGlassIsKeptInPercent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kiosk.json")
	s := openStore(path)
	if g := s.glass(); g.tint != defaultGlass || g.solid {
		t.Fatalf("the glass starts as %+v", g)
	}
	if err := s.setGlass(glassPref{tint: 0, solid: true}); err != nil {
		t.Fatal(err)
	}
	// Clear is the least tint there is, not the default.
	if g := openStore(path).glass(); g.tint != 0.01 || !g.solid {
		t.Fatalf("the glass came back as %+v", g)
	}
}

// A panel gets the density of how fine it is, one logical pixel to every
// 1/132 inch, rounded to a quarter, and no less than 360 logical pixels on
// its shorter side.
func TestAPanelGetsTheDensityOfHowFineItIs(t *testing.T) {
	for _, c := range []struct {
		name string
		d    system.Display
		want float64
	}{
		{"7 inch, 800 by 480", system.Display{Width: 800, Height: 480, WidthMM: 154, HeightMM: 86}, 1},
		{"10 inch, 1280 by 800", system.Display{Width: 1280, Height: 800, WidthMM: 217, HeightMM: 136}, 1.25},
		{"10 inch, 1200 by 1920", system.Display{Width: 1920, Height: 1200, WidthMM: 216, HeightMM: 135}, 1.75},
		{"7 inch, 720 by 1280", system.Display{Width: 1280, Height: 720, WidthMM: 155, HeightMM: 87}, 1.5},
		{"5 inch, 720 by 1280", system.Display{Width: 720, Height: 1280, WidthMM: 62, HeightMM: 110}, 2},
		{"unknown size", system.Display{Width: 1920, Height: 1080}, 0},
	} {
		if got := densityFor(c.d); got != c.want {
			t.Errorf("%s: %v pixels per inch give %v, want %v", c.name, c.d.PixelsPerInch(), got, c.want)
		}
	}
}

// The settings offer two quarters on either side of the panel's own, as
// long as the screen keeps 360 logical pixels on its shorter side.
func TestTheSettingsOfferQuartersAroundThePanelsOwnScale(t *testing.T) {
	panel := system.Display{Width: 1920, Height: 1200, WidthMM: 216, HeightMM: 135}
	if got, want := scaleSteps(panel, 1.75), []float64{1.25, 1.5, 1.75, 2, 2.25}; !slices.Equal(got, want) {
		t.Errorf("10 inch at 1.75: %v, want %v", got, want)
	}
	small := system.Display{Width: 800, Height: 480, WidthMM: 154, HeightMM: 86}
	if got, want := scaleSteps(small, 1), []float64{1, 1.25}; !slices.Equal(got, want) {
		t.Errorf("7 inch at 1: %v, want %v", got, want)
	}
}
