package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func monthPickerTester(t *testing.T, value *ui.Signal[YearMonth], opts MonthPickerOptions, changes *int, off ...*ui.Signal[bool]) *ui.Tester {
	t.Helper()
	opts.Today, opts.Label = calendarToday, "Billing month"
	return pickerOpen(t, 420, 420, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			pickerProbe(MonthPicker(value, opts), changes, off)
		})
	})
}

func TestMonthPickerClickAndYear(t *testing.T) {
	v, n := ui.NewSignal(YearMonth{}), 0
	tt := monthPickerTester(t, v, MonthPickerOptions{}, &n)
	_ = tt.Click("Billing month")
	if !tt.HasText("2026") {
		t.Fatalf("popup should open on the current year: %v", tt.Texts())
	}
	_ = tt.Click("Next year")
	if err := tt.Click("March 2027"); err != nil {
		t.Fatal(err)
	}
	if v.Peek() != (YearMonth{2027, time.March}) || n != 1 || tt.HasText("April 2027") {
		t.Fatalf("picked %v, popup closed %v", v.Peek(), !tt.HasText("April 2027"))
	}
}

func TestMonthPickerKeyboard(t *testing.T) {
	v, n := ui.NewSignal(YearMonth{2026, time.May}), 0
	tt := monthPickerTester(t, v, MonthPickerOptions{}, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("May 2026") {
		t.Fatal("popup should focus the chosen month")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyPageUp)
	if !tt.Focused("September 2025") {
		t.Fatal("arrows and PageUp should move the cursor")
	}
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != (YearMonth{2025, time.September}) || n != 1 {
		t.Fatalf("Enter chose %v", v.Peek())
	}
}

func TestMonthPickerLimitsAndClear(t *testing.T) {
	v, n := ui.NewSignal(YearMonth{2026, time.June}), 0
	opts := MonthPickerOptions{Min: YearMonth{2026, time.March}, Max: YearMonth{2026, time.October}, Clearable: true,
		DisableMonth: func(m YearMonth) bool { return m.Month == time.August }}
	tt := monthPickerTester(t, v, opts, &n)
	_ = tt.Click("Billing month")
	for _, m := range []string{"February 2026", "August 2026", "November 2026"} {
		_ = tt.Click(m)
	}
	if v.Peek() != (YearMonth{2026, time.June}) || n != 0 {
		t.Fatalf("disabled month chosen: %v", v.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if !v.Peek().IsZero() || n != 1 {
		t.Fatalf("clear left %v", v.Peek())
	}
}

func TestYearMonthOrdinal(t *testing.T) {
	for _, m := range []YearMonth{{2026, time.January}, {2026, time.December}, {1, time.March}} {
		if got := yearMonthOf(m.ordinal()); got != m {
			t.Fatalf("%v round-tripped to %v", m, got)
		}
	}
}

func TestMonthPickerSnapshot(t *testing.T) {
	a, b := ui.NewSignal(YearMonth{2026, time.October}), ui.NewSignal(YearMonth{})
	snapshot(t, "month_picker", 520, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			MonthPicker(b, MonthPickerOptions{Today: calendarToday})
			MonthPicker(a, MonthPickerOptions{Today: calendarToday, Clearable: true})
		})
	})
}
