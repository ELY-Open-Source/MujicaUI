package finance

import (
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func economicSignals() (*ui.Signal[[]string], *ui.Signal[int], *ui.Signal[string]) {
	return ui.NewSignalFunc([]string(nil), nil), ui.NewSignal(0), ui.NewSignal("")
}

func TestEconomicCalendarCountryAndImportance(t *testing.T) {
	countries, least, selected := economicSignals()
	changes := 0
	rows := []EconomicEvent{{ID: "us", Country: "US", Title: "Payrolls", Time: mktNow, Importance: 3, Forecast: "150K", Previous: "142K", Actual: "254K"}, {ID: "eu", Country: "EU", Title: "CPI", Time: mktNow, Importance: 1}}
	tt := chatTester(t, 960, 420, func() {
		EconomicCalendar(countries, least, selected, rows, EconomicCalendarOptions{}).Style(s.Height(380)).OnChange(func() { changes++ })
	})
	if !tt.HasText("Payrolls") || !tt.HasText("CPI") || !tt.HasText("254K") || !tt.HasText("150K") || !tt.HasText("142K") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("High")
	if least.Peek() != 3 || changes != 1 || tt.HasText("CPI") || !tt.HasText("Payrolls") {
		t.Fatalf("importance %d changes %d %q", least.Peek(), changes, tt.Texts())
	}
	least.Set(0)
	countries.Set([]string{"EU"})
	tt.Frame()
	if !tt.HasText("CPI") || tt.HasText("Payrolls") {
		t.Fatalf("country %q", tt.Texts())
	}
	marketsPanic(t, func() {
		EconomicCalendar(countries, least, selected, []EconomicEvent{{ID: "x", Importance: 4}}, EconomicCalendarOptions{})
	})
}

func TestEconomicCalendarSnapshot(t *testing.T) {
	countries, least, selected := economicSignals()
	snapshot(t, "economic_calendar", 900, 360, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			EconomicCalendar(countries, least, selected, []EconomicEvent{{ID: "1", Country: "US", Title: "Nonfarm payrolls", Time: mktNow, Importance: 3, Forecast: "150K", Previous: "142K", Actual: "254K"},
				{ID: "2", Country: "EU", Title: "CPI", Time: mktNow, Importance: 2, Forecast: "1.8%", Previous: "2.2%"}}, EconomicCalendarOptions{}).Style(s.Height(300))
		})
	})
}

// Only the rows in view are built.
func TestEconomicCalendarLarge(t *testing.T) {
	rows := make([]EconomicEvent, 100000)
	for i := range rows {
		rows[i] = EconomicEvent{ID: strconv.Itoa(i), Country: "US", Title: "Event " + strconv.Itoa(i), Importance: 3}
	}
	countries, least, selected := economicSignals()
	tt := chatTester(t, 960, 400, func() {
		EconomicCalendar(countries, least, selected, rows, EconomicCalendarOptions{}).Style(s.Height(350))
	})
	if n := len(tt.Texts()); n > 300 {
		t.Fatalf("built %d texts", n)
	}
}
