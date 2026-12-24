package chart

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func calendarValues() map[core.Date]float64 {
	m := map[core.Date]float64{}
	d := core.Date{Year: 2026, Month: time.January, Day: 1}
	for i := range 365 {
		if i%3 == 0 {
			m[d.AddDays(i)] = float64(i % 11)
		}
	}
	return m
}

func TestCalendarHeatmapKeysAndYear(t *testing.T) {
	year := ui.NewSignal(2026)
	values := 0
	start := datetime.WeekStartMonday
	h := &chartHarness{build: func(on func(int)) ui.Element {
		return CalendarHeatmap(year, calendarValues, CalendarHeatmapOptions{Frame: ChartFrame{Label: "Prayers", OnPoint: on}, WeekStart: start}).OnChange(func() { values++ })
	}}
	tt := ui.NewTester(h.view, 560, 420)
	tabTo(t, tt, "Prayers")
	tt.Key(0, ui.KeyRight)
	if got := chartReadout(tt); got != "2026-01-01 · 0" {
		t.Fatalf("first day %q", got)
	}
	tt.Key(0, ui.KeyRight) // a week later
	tt.Key(0, ui.KeyDown)  // a day later
	if got := chartReadout(tt); got != "2026-01-09 · no value" {
		t.Fatalf("week and day %q", got)
	}
	tt.Key(0, ui.KeyEnd)
	if got := chartReadout(tt); got != "2026-12-31 · no value" {
		t.Fatalf("End %q", got)
	}
	if err := tt.Click("Next year"); err != nil {
		t.Fatal(err)
	}
	if year.Peek() != 2027 || values != 1 || !tt.HasText("2027") {
		t.Fatalf("year %d events %d", year.Peek(), values)
	}
	year.Set(2030)
	tt.Frame()
	if !tt.HasText("2030") || values != 1 {
		t.Fatalf("set from outside: events %d, %q", values, tt.Texts())
	}
}

func TestCalendarHeatmapWeekStartHover(t *testing.T) {
	year := ui.NewSignal(2026) // 1 January 2026 is a Thursday
	for _, tc := range []struct {
		start datetime.WeekStart
		row   int
	}{{datetime.WeekStartSunday, 4}, {datetime.WeekStartMonday, 3}} {
		h := &chartHarness{build: func(on func(int)) ui.Element {
			return CalendarHeatmap(year, calendarValues, CalendarHeatmapOptions{Frame: ChartFrame{Label: "Prayers", OnPoint: on}, WeekStart: tc.start})
		}}
		tt := ui.NewTester(h.view, 560, 420)
		b := h.box(tt)
		plotY := b.Y + b.H - 20 - 8 - 240 // above the readout line and gap
		step := min((b.W-36)/53, float32(240-48)/7)
		tt.MoveTo(ui.Point{X: b.X + 32 + step/2, Y: plotY + 18 + float32(tc.row)*step + step/2})
		if got := chartReadout(tt); got != "2026-01-01 · 0" {
			t.Fatalf("start %d: row %d reads %q", tc.start, tc.row, got)
		}
	}
}

func TestCalendarHeatmapBadYear(t *testing.T) {
	marketsPanic(t, func() {
		CalendarHeatmap(ui.NewSignal(0), nil, CalendarHeatmapOptions{Frame: ChartFrame{Label: "x"}})
	})
	marketsPanic(t, func() { CalendarHeatmap(nil, nil, CalendarHeatmapOptions{Frame: ChartFrame{Label: "x"}}) })
}

func TestCalendarHeatmapSnapshot(t *testing.T) {
	snapshot(t, "calendar_heatmap", 600, 260, func() {
		year := ui.NewSignal(2026)
		ui.Column().Style(s.Padding(16)).Children(func() {
			CalendarHeatmap(year, calendarValues, CalendarHeatmapOptions{Frame: ChartFrame{Label: "Prayers", Height: 150}, WeekStart: datetime.WeekStartMonday})
		})
	})
}
