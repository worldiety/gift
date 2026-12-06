package filedialog

import (
	"testing"

	"golang.org/x/text/language"

	"github.com/worldiety/gift/ui"
)

// TestTheDialogSpeaksTheLanguageOfTheDevice opens dialogs on a German device:
// the title, the primary button and the name of the filter the system is
// handed are German, and a title the application set is kept as it is. The
// language is process wide, so the test does not run in parallel.
func TestTheDialogSpeaksTheLanguageOfTheDevice(t *testing.T) {
	ui.SetLanguage(nil, language.German)
	t.Cleanup(func() { ui.SetLanguage(nil, language.English) })

	pick := func([]string) {}
	if r := New(pick, nil).Extensions(".txt").request(); r.title != "Öffnen" || r.accept != "Öffnen" || r.filterName != "Unterstützte Dateien" {
		t.Errorf("open: %+v", r)
	}
	if r := New(pick, nil).Mode(Directory).request(); r.title != "Ordner auswählen" || r.accept != "Auswählen" {
		t.Errorf("directory: %+v", r)
	}
	if r := New(pick, nil).Mode(Save).Title("Export").request(); r.title != "Export" || r.accept != "Speichern" {
		t.Errorf("save with a title: %+v", r)
	}
	if label, _ := filterSpec("  ", []string{".txt"}); label != "Unterstützte Dateien (*.txt)" {
		t.Errorf("the Windows filter without a name is %q", label)
	}
}
