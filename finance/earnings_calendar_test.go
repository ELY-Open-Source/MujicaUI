package finance

import (
	"math"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestEarningsCalendarTimingActualAndKeys(t *testing.T) {
	selected := ui.NewSignal("")
	changes := 0
	rows := []EarningsEvent{{ID: "a", Symbol: "AAPL", Date: core.Date{Year: 2026, Month: 10, Day: 30}, Timing: EarningsAfterClose, EPSEstimate: 1.6, EPSActual: 1.64}, {ID: "b", Symbol: "JPM", Date: core.Date{Year: 2026, Month: 10, Day: 11}, Timing: EarningsBeforeOpen, EPSEstimate: 4, EPSActual: math.NaN()}}
	tt := chatTester(t, 960, 420, func() {
		EarningsCalendar(selected, rows, EarningsCalendarOptions{}).Style(s.Height(380)).OnChange(func() { changes++ })
	})
	if !tt.HasText("Before open") || !tt.HasText("After close") || !tt.HasText("+0.04 (+2.5%)") || !tt.HasText("—") {
		t.Fatalf("texts %q", tt.Texts())
	}
	_ = tt.Click("AAPL")
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != "b" || changes != 2 {
		t.Fatalf("selected %q after %d changes", selected.Peek(), changes)
	}
	if earningsSurpriseText(EarningsEvent{EPSEstimate: 0, EPSActual: 2}) != "+2.00" {
		t.Fatal("zero estimate")
	}
	marketsPanic(t, func() {
		EarningsCalendar(selected, []EarningsEvent{{ID: "x", Timing: 99}}, EarningsCalendarOptions{})
	})
}

func TestEarningsCalendarSnapshot(t *testing.T) {
	snapshot(t, "earnings_calendar", 900, 300, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			EarningsCalendar(ui.NewSignal(""), []EarningsEvent{{ID: "1", Symbol: "AAPL", Name: "Apple", Date: core.Date{Year: 2026, Month: 10, Day: 30}, Timing: EarningsAfterClose, EPSEstimate: 1.6, EPSActual: 1.64},
				{ID: "2", Symbol: "JPM", Name: "JPMorgan", Date: core.Date{Year: 2026, Month: 10, Day: 11}, Timing: EarningsBeforeOpen, EPSEstimate: 4.0, EPSActual: math.NaN()}}, EarningsCalendarOptions{}).Style(s.Height(240))
		})
	})
}

// Only the rows in view are built.
func TestEarningsCalendarLarge(t *testing.T) {
	rows := make([]EarningsEvent, 100000)
	for i := range rows {
		rows[i] = EarningsEvent{ID: strconv.Itoa(i), Symbol: "S" + strconv.Itoa(i)}
	}
	tt := chatTester(t, 960, 400, func() {
		EarningsCalendar(ui.NewSignal(""), rows, EarningsCalendarOptions{}).Style(s.Height(350))
	})
	if n := len(tt.Texts()); n > 300 {
		t.Fatalf("built %d texts", n)
	}
}
