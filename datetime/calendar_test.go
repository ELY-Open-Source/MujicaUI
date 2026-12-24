package datetime

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var calendarToday = core.Date{Year: 2026, Month: time.October, Day: 5}

// datetimeTestLabel is the en-US spoken name of a day cell.
func datetimeTestLabel(d core.Date) string {
	return fmt.Sprintf("%v, %v %d, %d", d.Weekday(), d.Month, d.Day, d.Year)
}

func calendarTester(t *testing.T, value *ui.Signal[core.Date], opts CalendarOptions, disabled bool, changes *int) *ui.Tester {
	t.Helper()
	opts.Today = calendarToday
	return calendarOpen(t, 400, 400, func() {
		Calendar(value, opts).Disabled(disabled).OnChange(func() { *changes++ })
	})
}

func TestCalendarClickChoosesDay(t *testing.T) {
	v, n := ui.NewSignal(core.Date{}), 0
	tt := calendarTester(t, v, CalendarOptions{}, false, &n)
	if !tt.HasText("October 2026") {
		t.Fatalf("empty value should show today's month, got %v", tt.Texts())
	}
	calendarClick(t, tt, "Monday, October 12, 2026")
	if v.Peek() != (core.Date{Year: 2026, Month: time.October, Day: 12}) || n != 1 {
		t.Fatalf("value %v changes %d", v.Peek(), n)
	}
	calendarClick(t, tt, "Monday, October 12, 2026")
	if n != 1 {
		t.Fatalf("same day reported change again: %d", n)
	}
}

func TestCalendarFollowsValue(t *testing.T) {
	v, n := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 12}), 0
	tt := calendarTester(t, v, CalendarOptions{}, false, &n)
	v.Set(core.Date{Year: 2027, Month: time.March, Day: 3})
	tt.Frame()
	if !tt.HasText("March 2027") || !tt.Checked("Wednesday, March 3, 2027") || tt.HasText("October 2026") || n != 0 {
		t.Fatalf("set from outside: %v, %d changes", tt.Texts()[:3], n)
	}
	v.Set(core.Date{})
	if tt.Frame(); !tt.HasText("October 2026") {
		t.Fatal("an emptied value should show today's month")
	}
	defer func() {
		if got := fmt.Sprint(recover()); got != "mujica: Calendar value 2027-02-30 is not a calendar date" {
			t.Errorf("a bad later value: %s", got)
		}
	}()
	v.Set(core.Date{Year: 2027, Month: time.February, Day: 30})
	tt.Frame()
}

func TestCalendarKeyboard(t *testing.T) {
	v, n := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 15}), 0
	tt := calendarTester(t, v, CalendarOptions{}, false, &n)
	for range 5 {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Thursday, October 15, 2026") {
		t.Fatal("Tab should land on the chosen day")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Friday, October 23, 2026") {
		t.Fatal("arrows should move the focus by day and week")
	}
	tt.Key(0, ui.KeyPageDown)
	if !tt.HasText("November 2026") || !tt.Focused("Monday, November 23, 2026") {
		t.Fatalf("PageDown should move a month: %v", tt.Texts()[:3])
	}
	tt.Key(ui.Shift, ui.KeyPageUp)
	if !tt.HasText("November 2025") {
		t.Fatal("Shift+PageUp should move a year")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != (core.Date{Year: 2025, Month: time.November, Day: 30}) || n != 1 {
		t.Fatalf("Enter chose %v (%d changes)", v.Peek(), n)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	if v.Peek() != (core.Date{Year: 2025, Month: time.November, Day: 1}) || n != 2 {
		t.Fatalf("Space chose %v", v.Peek())
	}
}

// TestCalendarRing wants the ring after an arrow, though a click gave the focus.
func TestCalendarRing(t *testing.T) {
	v := ui.NewSignal(core.Date{})
	tt := calendarTester(t, v, CalendarOptions{}, false, new(int))
	ring := func(label string) bool {
		r, _ := tt.Find(label)
		img := tt.Image()
		for y := int(r.Y) - 5; y < int(r.Y)+3; y++ {
			if datetimeNear(img.RGBAAt(int(r.X+r.W/2), y), theme.Light().Focus) {
				return true
			}
		}
		return false
	}
	calendarClick(t, tt, "Monday, October 12, 2026")
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !ring("Tuesday, October 13, 2026") {
		t.Error("no ring on the day an arrow moved to")
	}
}

func TestCalendarLimits(t *testing.T) {
	v, n := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 10}), 0
	last := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 20})
	opts := CalendarOptions{
		Min:         func() core.Date { return core.Date{Year: 2026, Month: time.October, Day: 5} },
		Max:         last.Get,
		DisableDate: func(d core.Date) bool { return d.Weekday() == time.Sunday },
	}
	tt := calendarTester(t, v, opts, false, &n)
	for _, label := range []string{"Thursday, October 1, 2026", "Sunday, October 11, 2026", "Wednesday, October 21, 2026"} {
		calendarClick(t, tt, label)
	}
	if v.Peek() != (core.Date{Year: 2026, Month: time.October, Day: 10}) || n != 0 {
		t.Fatalf("disabled days changed the value to %v", v.Peek())
	}
	calendarClick(t, tt, "Saturday, October 10, 2026")
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Monday, October 12, 2026") {
		t.Fatal("arrows should skip the disabled Sunday")
	}
	last.Set(core.Date{Year: 2026, Month: time.October, Day: 22})
	tt.Frame()
	calendarClick(t, tt, "Wednesday, October 21, 2026")
	if v.Peek() != (core.Date{Year: 2026, Month: time.October, Day: 21}) || n != 1 {
		t.Fatalf("a later Max is not followed: %v", v.Peek())
	}
}

func TestCalendarWeekStart(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		ws    WeekStart
		loc   core.Locale
		first string
	}{{WeekStartLocale, core.EnUS, "Sunday"}, {WeekStartLocale, core.ZhCN, "星期一"}, {WeekStartMonday, core.EnUS, "Monday"}, {WeekStartSaturday, core.EnUS, "Saturday"}} {
		ran++
		v := ui.NewSignal(calendarToday)
		tt := snaptest.Open(t, 400, 400, core.Settings{Locale: tc.loc}, ui.TesterOptions{}, func() {
			Calendar(v, CalendarOptions{WeekStart: tc.ws, Today: calendarToday})
		})
		texts := tt.Texts()
		var first string
		for i, text := range texts {
			if text == "2026年10月" || text == "October 2026" {
				first = texts[i+3]
				break
			}
		}
		if first != tc.first {
			t.Errorf("%v %v: first column %q, want %q in %q", tc.ws, tc.loc, first, tc.first, texts[:8])
		}
	}
	if ran != 4 {
		t.Fatalf("%d cases ran", ran)
	}
}

func TestCalendarDisabled(t *testing.T) {
	v, n := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 10}), 0
	tt := calendarTester(t, v, CalendarOptions{}, true, &n)
	_ = tt.Click("Monday, October 12, 2026")
	_ = tt.Click("Next month")
	if v.Peek() != (core.Date{Year: 2026, Month: time.October, Day: 10}) || n != 0 || !tt.HasText("October 2026") {
		t.Fatalf("disabled calendar changed: %v", v.Peek())
	}
}

func TestCalendarRejects(t *testing.T) {
	calendarPanics(t, "mujica: Calendar value 2026-02-30 is not a calendar date", func() {
		Calendar(ui.NewSignal(core.Date{Year: 2026, Month: time.February, Day: 30}), CalendarOptions{})
	})
	calendarPanics(t, "mujica: Calendar requires non-nil value signal", func() { Calendar(nil, CalendarOptions{}) })
	calendarPanics(t, "mujica: Calendar Min 2026-10-05 is after Max 2026-10-04", func() {
		Calendar(ui.NewSignal(core.Date{}), CalendarOptions{Min: func() core.Date { return calendarToday },
			Max: func() core.Date { return calendarToday.AddDays(-1) }})
	})
}

func TestCalendarSelectedCellHasItsOwnMark(t *testing.T) {
	v, k := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 14}), theme.Light()
	tt := calendarTester(t, v, CalendarOptions{}, false, new(int))
	r, ok := tt.Find("Wednesday, October 14, 2026")
	if !ok {
		t.Fatal("no cell")
	}
	img, y := tt.Image(), int(r.Y+r.H/2)
	frame, fill := img.RGBAAt(int(r.X)+2, y), img.RGBAAt(int(r.X)+5, y)
	if !datetimeNear(frame, k.OnAccent) || !datetimeNear(fill, k.Accent) {
		t.Fatalf("selected cell frame %v fill %v", frame, fill)
	}
}

func TestCalendarSnapshot(t *testing.T) {
	v := ui.NewSignal(core.Date{Year: 2026, Month: time.October, Day: 14})
	snapshot(t, "calendar", 320, 340, calendarPage(func() {
		Calendar(v, CalendarOptions{Today: calendarToday, Max: func() core.Date { return core.Date{Year: 2026, Month: time.October, Day: 28} },
			DisableDate: func(d core.Date) bool { return d.Day == 20 }})
	}))
}
