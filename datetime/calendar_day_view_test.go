package datetime

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func dayViewTester(t *testing.T, day *ui.Signal[core.Date], events []CalendarEvent, opts CalendarDayViewOptions, disabled bool, changes *[]CalendarChange) *ui.Tester {
	t.Helper()
	opts.Location, opts.Today = calTokyo, calendarToday
	opts.Now = time.Date(2026, time.October, 14, 10, 30, 0, 0, calTokyo)
	opts.OnEventChange = func(ch CalendarChange) { *changes = append(*changes, ch) }
	return calendarOpen(t, 600, 900, func() { CalendarDayView(day, events, opts).Disabled(disabled) })
}

func TestCalendarDayViewOverlapSideBySide(t *testing.T) {
	day := ui.NewSignal(oct(14))
	evs := []CalendarEvent{calEvent("a", 14, 9, 0, 120), calEvent("b", 14, 9, 30, 60), calEvent("c", 14, 10, 0, 60), calEvent("d", 14, 12, 0, 30)}
	var ch []CalendarChange
	tt := dayViewTester(t, day, evs, CalendarDayViewOptions{}, false, &ch)
	a, _ := tt.Find("Event a, 09:00 – 11:00")
	b, _ := tt.Find("Event b, 09:30 – 10:30")
	c, _ := tt.Find("Event c, 10:00 – 11:00")
	d, _ := tt.Find("Event d, 12:00 – 12:30")
	if !(a.X < b.X && b.X < c.X) || a.W > d.W/2 || d.X != a.X {
		t.Fatalf("three overlapping events need three columns, the lone one the full width: %v %v %v %v", a, b, c, d)
	}
}

func TestCalendarDayViewNavigationSlotAndDisabled(t *testing.T) {
	day := ui.NewSignal(oct(14))
	var ch []CalendarChange
	tt := dayViewTester(t, day, nil, CalendarDayViewOptions{SlotMinutes: 15}, false, &ch)
	if !tt.HasText("Wednesday, October 14, 2026") {
		t.Fatalf("title %v", tt.Texts()[:4])
	}
	_ = tt.Click("Schedule, Wednesday, October 14, 2026")
	tt.Key(0, ui.KeyEnter)
	if len(ch) != 1 || ch[0].End.Sub(ch[0].Start) != 15*time.Minute {
		t.Fatalf("15-minute slot create %+v", ch)
	}
	_ = tt.Click("Next day")
	if day.Peek() != oct(15) {
		t.Fatalf("day %v", day.Peek())
	}
	day.Set(oct(20))
	if tt.Frame(); !tt.HasText("Tuesday, October 20, 2026") {
		t.Fatalf("a day set from outside: %v", tt.Texts()[:4])
	}
	d := ui.NewSignal(oct(14))
	ch = nil
	tt = dayViewTester(t, d, nil, CalendarDayViewOptions{}, true, &ch)
	_ = tt.Click("Schedule, Wednesday, October 14, 2026")
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("Previous day")
	if len(ch) != 0 || d.Peek() != oct(14) {
		t.Fatal("disabled day view reacted")
	}
	calendarPanics(t, "mujica: CalendarDayView needs a day", func() {
		CalendarDayView(ui.NewSignal(core.Date{}), []CalendarEvent(nil), CalendarDayViewOptions{Location: calTokyo})
	})
}

func TestCalendarDayViewSnapshot(t *testing.T) {
	day := ui.NewSignal(oct(14))
	evs := []CalendarEvent{calEvent("a", 14, 9, 0, 120), calEvent("b", 14, 9, 30, 60), calEvent("c", 14, 10, 0, 60), calEvent("d", 14, 12, 0, 30)}
	evs[1].Color, evs[2].Color = EventInfo, EventSuccess
	snapshot(t, "calendar_day_view", 560, 860, calendarPage(func() {
		CalendarDayView(day, evs, CalendarDayViewOptions{Location: calTokyo, Today: calendarToday,
			Now: time.Date(2026, time.October, 14, 10, 30, 0, 0, calTokyo)})
	}))
}
