package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/text/language"

	"github.com/worldiety/gift/kiosk/system"
	"github.com/worldiety/i18n"
)

// The screen of an update says what happens in the language of the system,
// with the request to leave the device on while it changes it.
func TestThePhasesSpeakTheLanguageOfTheSystem(t *testing.T) {
	de := i18n.Default.MustMatchBundle(language.German)
	line, sub := phaseLines(Status{Phase: PhaseBuilding, Name: "eventprint"}, de)
	if line != "Baue eventprint. Das dauert einige Minuten …" || sub != "Bitte das Gerät nicht ausschalten." {
		t.Fatalf("building in German: %q / %q", line, sub)
	}
	en := i18n.Default.MustMatchBundle(language.English)
	if line, sub := phaseLines(Status{Phase: PhaseChecking}, en); line != "Checking for updates …" || sub != "" {
		t.Fatalf("checking in English: %q / %q", line, sub)
	}
	for p := range phaseTexts {
		if l, _ := phaseLines(Status{Phase: p, Name: "x"}, de); l == "" {
			t.Errorf("%s says nothing", p)
		}
	}
}

// The picture is the size of the screen and has its text in the lower
// third: lighter pixels there than on the background alone.
func TestTheStatusIsDrawnInTheLowerThird(t *testing.T) {
	base := system.DefaultBackground(480, 300)
	img := statusPicture(base, 480, 300, "Suche nach Updates …", "Bitte das Gerät nicht ausschalten.")
	if img.Bounds().Dx() != 480 || img.Bounds().Dy() != 300 {
		t.Fatalf("the picture is %v", img.Bounds())
	}
	bright := func(y0, y1 int) int {
		n := 0
		for y := y0; y < y1; y++ {
			for x := 0; x < 480; x++ {
				if c := img.NRGBAAt(x, y); c.R > 200 && c.G > 200 && c.B > 200 {
					n++
				}
			}
		}
		return n
	}
	if top, low := bright(0, 200), bright(200, 300); top != 0 || low < 200 {
		t.Fatalf("white pixels: %d above the lower third, %d in it", top, low)
	}
	if dir := os.Getenv("GIFT_STATUS_PREVIEW"); dir != "" {
		f, _ := os.Create(filepath.Join(dir, "status.png"))
		png.Encode(f, statusPicture(system.DefaultBackground(1920, 1200), 1920, 1200,
			"Baue eventprint. Das dauert einige Minuten …", "Bitte das Gerät nicht ausschalten."))
		f.Close()
	}
}
