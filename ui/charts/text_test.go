package charts

import (
	"slices"
	"testing"
	"time"

	"github.com/worldiety/gift/ui"
	"golang.org/x/text/language"
)

// A chart writes its dates, numbers and status in the language of the
// device: in German the day before the month with a dot, and a decimal
// comma.
func TestAChartSpeaksTheLanguageOfTheDevice(t *testing.T) {
	ui.SetLanguage(nil, language.German)
	t.Cleanup(func() { ui.SetLanguage(nil, language.English) })

	zone := time.FixedZone("CET", 3600)
	if got := timeValue(time.Date(2026, 10, 30, 13, 40, 0, 0, zone), 86400); got != "30. Okt. 2026, 13:40" {
		t.Errorf("an inspected time is %q, want 30. Okt. 2026, 13:40", got)
	}
	at := func(d, h int) float64 { return Seconds(time.Date(2026, 10, d, h, 0, 0, 0, zone)) }
	if day := labels(timeTicks(at(30, 0), at(31, 0), 600, 72, zone, nil)); day[0] != "30. Okt." {
		t.Errorf("a day: %q", day)
	}
	if morning := labels(timeTicks(at(30, 2), at(30, 5), 600, 72, zone, nil)); morning[0] != "30. Okt., 02:00" {
		t.Errorf("a morning without its midnight: %q", morning)
	}
	if got := labels(numberTicks(-0.3, 0.3, 300, 60, nil)); !slices.Equal(got, []string{"-0,2", "0", "0,2"}) {
		t.Errorf("-0.3 to 0.3: %q", got)
	}
	if got := tr(txtNoData); got != "Keine Daten" {
		t.Errorf("an empty chart says %q, want Keine Daten", got)
	}
}
