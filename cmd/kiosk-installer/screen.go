package main

import (
	"encoding/json"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"time"

	"github.com/worldiety/i18n"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/language"

	"github.com/worldiety/gift/font/inter/ttf"
	"github.com/worldiety/gift/kiosk/system"
)

// While the installer brings a kiosk up to date at the start of the
// device, the screen shows the kiosk's background, and in its lower third
// what the installer does, in the language of the device — the one its
// setup chose, else that of the system: the update
// writes its phase into statusPath, and the session's launcher, which
// waits for it, draws each phase on the background and lets swaybg show
// it.

// statusDir holds the phase of the update and the pictures of it, in /run,
// which a start empties.
const statusDir = "/run/gift-kiosk-installer"

// statusPath is the phase of the update.
var statusPath = filepath.Join(statusDir, "status.json")

// Phase is what the update does.
type Phase string

// The phases of an update, in their order.
const (
	PhaseChecking   Phase = "checking"
	PhasePreparing  Phase = "preparing"
	PhasePackages   Phase = "packages"
	PhaseBuilding   Phase = "building"
	PhaseScript     Phase = "script"
	PhaseInstalling Phase = "installing"
	PhaseStarting   Phase = "starting"
	PhaseWaiting    Phase = "waiting"
	PhaseFailed     Phase = "failed"
)

// Status is the phase of the update and the kiosk it is about.
type Status struct {
	Phase Phase     `json:"phase"`
	Name  string    `json:"name,omitempty"`
	At    time.Time `json:"at"`
}

// report writes the phase of the update for the launcher. A failure only
// costs the line on the screen.
func report(p Phase, name string) {
	b, _ := json.Marshal(Status{Phase: p, Name: name, At: time.Now().UTC()})
	if err := os.MkdirAll(statusDir, 0o755); err != nil {
		return
	}
	tmp := statusPath + ".new"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, statusPath)
	}
}

// readStatus is the phase the update wrote last, or false.
func readStatus() (Status, bool) {
	b, err := os.ReadFile(statusPath)
	if err != nil {
		return Status{}, false
	}
	var st Status
	return st, json.Unmarshal(b, &st) == nil && st.Phase != ""
}

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.installer."+key), i18n.Values{language.English: en, language.German: de})
}

func vstr(key, en, de string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("gift.installer."+key), i18n.Values{language.English: en, language.German: de})
}

// The phases as the screen says them.
var phaseTexts = map[Phase]i18n.VarStrHnd{
	PhaseChecking:   vstr("checking", "Checking for updates …", "Suche nach Updates …"),
	PhasePreparing:  vstr("preparing", "Preparing the update …", "Bereite das Update vor …"),
	PhasePackages:   vstr("packages", "Installing the packages of the system …", "Installiere die Pakete des Systems …"),
	PhaseBuilding:   vstr("building", "Building {name}. This takes a few minutes …", "Baue {name}. Das dauert einige Minuten …"),
	PhaseScript:     vstr("script", "Setting up {name} …", "Richte {name} ein …"),
	PhaseInstalling: vstr("installing", "Installing {name} …", "Installiere {name} …"),
	PhaseStarting:   vstr("starting", "Starting {name} …", "Starte {name} …"),
	PhaseWaiting:    vstr("waiting", "Waiting for {name} …", "Warte auf {name} …"),
	PhaseFailed:     vstr("failed", "The update did not work. {name} starts as it was.", "Das Update hat nicht geklappt. {name} startet wie bisher."),
}

var txtDoNotTurnOff = str("keep-on", "Please do not turn the device off.", "Bitte das Gerät nicht ausschalten.")

// texts is the bundle of the language of the device: the one its kiosk
// name was set up in, else that of the system's locale.
func texts(name string) *i18n.Bundle {
	tag := system.KioskLanguage(name)
	if tag == language.Und {
		tag = system.Locale()
	}
	if b, ok := i18n.Default.MatchBundle(tag); ok && tag != language.Und {
		return b
	}
	return i18n.Default.MustMatchBundle(language.English)
}

// phaseLines are the two lines the screen shows for st: what happens, and
// below it, while it changes the device, the request to leave it on.
func phaseLines(st Status, b *i18n.Bundle) (string, string) {
	h, ok := phaseTexts[st.Phase]
	if !ok {
		return "", ""
	}
	line := h.Get(b, i18n.String("name", st.Name))
	switch st.Phase {
	case PhasePackages, PhaseBuilding, PhaseScript, PhaseInstalling:
		return line, txtDoNotTurnOff.Get(b)
	}
	return line, ""
}

// statusPicture is base covering w by h pixels, darker towards the foot,
// with line and under it sub centred in its lower third.
func statusPicture(base image.Image, w, h int, line, sub string) *image.NRGBA {
	img := system.Cover(base, w, h)
	// A shade over the lower half, so that the text reads on any picture.
	for y := h / 2; y < h; y++ {
		t := float64(y-h/2) / float64(h-h/2)
		k := 1 - 0.42*t*t*(3-2*t)
		row := img.Pix[y*img.Stride : y*img.Stride+4*w]
		for i := 0; i < len(row); i += 4 {
			row[i] = uint8(float64(row[i]) * k)
			row[i+1] = uint8(float64(row[i+1]) * k)
			row[i+2] = uint8(float64(row[i+2]) * k)
		}
	}
	short := float64(min(w, h))
	y := float64(h) * 0.80
	if line != "" {
		size := short * 0.036
		drawCentred(img, ttf.Bold, line, size, y, color.NRGBA{255, 255, 255, 255})
		y += size * 1.7
	}
	if sub != "" {
		drawCentred(img, ttf.Regular, sub, short*0.024, y, color.NRGBA{255, 255, 255, 190})
	}
	return img
}

// drawCentred draws s centred on the baseline y, with a soft shadow, and
// smaller where it would not fit nine tenths of the width.
func drawCentred(img *image.NRGBA, face []byte, s string, size, y float64, c color.NRGBA) {
	f, err := opentype.Parse(face)
	if err != nil {
		return
	}
	w := float64(img.Bounds().Dx())
	for range 4 {
		ff, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
		if err != nil {
			return
		}
		d := font.Drawer{Dst: img, Face: ff}
		adv := float64(d.MeasureString(s)) / 64
		if adv > 0.9*w && size > 10 {
			size *= 0.9 * w / adv
			ff.Close()
			continue
		}
		x := (w - adv) / 2
		d.Src = image.NewUniform(color.NRGBA{0, 0, 0, 90})
		d.Dot = fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6((y + size*0.06) * 64)}
		d.DrawString(s)
		d.Src = image.NewUniform(c)
		d.Dot = fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(y * 64)}
		d.DrawString(s)
		ff.Close()
		return
	}
}
