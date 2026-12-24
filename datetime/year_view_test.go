package datetime

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func yearViewTester[V ui.ListValue[CalendarEvent]](t *testing.T, year *ui.Signal[int], events V, disabled bool, days *[]core.Date) *ui.Tester {
	t.Helper()
	return calendarOpen(t, 900, 1200, func() {
		YearView(year, events, YearViewOptions{Location: calTokyo, Today: calendarToday, OnDay: func(d core.Date) { *days = append(*days, d) }}).Disabled(disabled)
	})
}

func TestYearViewDensityMarks(t *testing.T) {
	var evs []CalendarEvent
	for i := range 4 {
		evs = append(evs, calEvent(fmt.Sprint(i), 14, 9+i, 0, 30))
	}
	evs = append(evs, calEvent("x", 20, 9, 0, 30))
	year := ui.NewSignal(2026)
	var days []core.Date
	tt := yearViewTester(t, year, evs, false, &days)
	if !tt.HasText("Wednesday, October 14, 2026, 4 events") || !tt.HasText("Tuesday, October 20, 2026, 1 event") {
		t.Fatalf("labels lack counts: %v", tt.Texts()[:5])
	}
	img := tt.Image()
	dotsAt := func(label string) int {
		r, _ := tt.Find(label)
		n, prev := 0, false
		for x := int(r.X); x < int(r.X+r.W); x++ {
			on := datetimeNear(img.RGBAAt(x, int(r.Y+r.H-5)), theme.Light().AccentText)
			if on && !prev {
				n++
			}
			prev = on
		}
		return n
	}
	if a, b, z := dotsAt("Wednesday, October 14, 2026, 4 events"), dotsAt("Tuesday, October 20, 2026, 1 event"), dotsAt(datetimeTestLabel(oct(21))); a != 2 || b != 1 || z != 0 {
		t.Fatalf("dots %d %d %d", a, b, z)
	}
	if yearDots(6) != 3 {
		t.Fatal("6 events should show three dots")
	}
}

func TestYearViewClickKeysAndYearChange(t *testing.T) {
	year := ui.NewSignal(2026)
	var days []core.Date
	tt := yearViewTester(t, year, []CalendarEvent(nil), false, &days)
	_ = tt.Click(datetimeTestLabel(core.Date{Year: 2026, Month: time.March, Day: 3}))
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(days) != 2 || days[0] != (core.Date{Year: 2026, Month: time.March, Day: 3}) || days[1] != (core.Date{Year: 2026, Month: time.March, Day: 11}) {
		t.Fatalf("days %v", days)
	}
	_ = tt.Click(datetimeTestLabel(core.Date{Year: 2026, Month: time.December, Day: 31}))
	tt.Key(0, ui.KeyRight)
	if year.Peek() != 2027 || !tt.Focused(datetimeTestLabel(core.Date{Year: 2027, Month: time.January, Day: 1})) {
		t.Fatalf("crossing the year: %d", year.Peek())
	}
	_ = tt.Click("Previous year")
	if year.Peek() != 2026 {
		t.Fatalf("year %d", year.Peek())
	}
}

func TestYearViewDisabledAndInvalid(t *testing.T) {
	year := ui.NewSignal(2026)
	var days []core.Date
	tt := yearViewTester(t, year, []CalendarEvent(nil), true, &days)
	_ = tt.Click(datetimeTestLabel(oct(3)))
	_ = tt.Click("Next year")
	if len(days) != 0 || year.Peek() != 2026 {
		t.Fatal("disabled year view reacted")
	}
	calendarPanics(t, "mujica: YearView year 0 is not valid", func() {
		YearView(ui.NewSignal(0), []CalendarEvent(nil), YearViewOptions{Location: calTokyo})
	})
}

func TestYearViewFollowsEventsAndYear(t *testing.T) {
	year, events := ui.NewSignal(2026), ui.NewSignalFunc([]CalendarEvent(nil), nil)
	var days []core.Date
	tt := yearViewTester(t, year, events, false, &days)
	events.Set([]CalendarEvent{calEvent("a", 14, 9, 0, 30)})
	if tt.Frame(); !tt.HasText("Wednesday, October 14, 2026, 1 event") {
		t.Fatal("a new event should be counted")
	}
	year.Set(2028)
	if tt.Frame(); !tt.HasText(datetimeTestLabel(core.Date{Year: 2028, Month: time.February, Day: 29})) || tt.HasText("October 14, 2026") {
		t.Fatal("a year set from outside should show")
	}
}

func TestYearViewSnapshot(t *testing.T) {
	var evs []CalendarEvent
	for i := range 40 {
		evs = append(evs, calEvent(fmt.Sprint(i), 1+i%28, 9+i%5, 0, 30))
	}
	year := ui.NewSignal(2026)
	snapshot(t, "year_view", 680, 960, calendarPage(func() {
		YearView(year, evs, YearViewOptions{Location: calTokyo, Today: calendarToday})
	}))
}
