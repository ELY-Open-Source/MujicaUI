package datetime

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func weekPickerTester(t *testing.T, value *ui.Signal[core.Date], opts WeekPickerOptions, changes *int, off ...*ui.Signal[bool]) *ui.Tester {
	t.Helper()
	opts.Today, opts.Label = calendarToday, "Sprint"
	return pickerOpen(t, 480, 480, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			pickerProbe(WeekPicker(value, opts), changes, off)
		})
	})
}

func TestWeekPickerPicksWeekStart(t *testing.T) {
	v, n := ui.NewSignal(core.Date{}), 0
	start := ui.NewSignal(WeekStartLocale)
	opts := WeekPickerOptions{WeekStart: start.Get}
	tt := weekPickerTester(t, v, opts, &n)
	_ = tt.Click("Sprint")
	_ = tt.Click(datetimeTestLabel(oct(15)))
	if v.Peek() != oct(11) || n != 1 || !tt.HasText("October 11 – October 17, 2026") {
		t.Fatalf("Sunday-start week of Oct 15: %v %v", v.Peek(), tt.Texts())
	}
	v.Set(core.Date{})
	start.Set(WeekStartMonday)
	v.Set(oct(12))
	tt.Frame()
	_ = tt.Click("Sprint")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != oct(19) || n != 2 {
		t.Fatalf("Monday-start keyboard pick %v", v.Peek())
	}
}

func TestWeekPickerBoundsClearDisabled(t *testing.T) {
	v, n := ui.NewSignal(oct(11)), 0
	opts := WeekPickerOptions{Min: func() core.Date { return oct(4) }, Max: func() core.Date { return oct(24) }, Clearable: true}
	off := ui.NewSignal(false)
	tt := weekPickerTester(t, v, opts, &n, off)
	_ = tt.Click("Sprint")
	_ = tt.Click(datetimeTestLabel(oct(26)))
	_ = tt.Click(datetimeTestLabel(oct(2)))
	if v.Peek() != oct(11) || n != 0 {
		t.Fatalf("out-of-range week chosen: %v", v.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	_ = tt.Click("Clear")
	if !v.Peek().IsZero() || n != 1 {
		t.Fatalf("clear left %v", v.Peek())
	}
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Sprint")
	if tt.HasText("October 2026") {
		t.Fatal("disabled picker opened")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for a mid-week value")
		}
	}()
	weekPickerTester(t, ui.NewSignal(oct(14)), WeekPickerOptions{}, &n)
}

func TestWeekPickerSnapshot(t *testing.T) {
	v := ui.NewSignal(oct(11))
	snapshot(t, "week_picker", 400, 80, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { WeekPicker(v, WeekPickerOptions{Today: calendarToday, Clearable: true}) })
	})
}
