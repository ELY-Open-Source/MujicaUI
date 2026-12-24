package datetime

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// TestPickersFollowTheirSignal sets each value from outside: it shows, and the caller hears no edit.
func TestPickersFollowTheirSignal(t *testing.T) {
	zero := func() core.Date { return core.Date{} }
	utc := time.UTC
	cases := []struct {
		name string
		make func() (root ui.Element, set func())
		want string
	}{
		{"DatePicker", func() (ui.Element, func()) {
			v := ui.NewSignal(zero())
			root, _ := DatePicker(v, DatePickerOptions{})
			return root, func() { v.Set(oct(9)) }
		}, "2026-10-09"},
		{"DateRangePicker", func() (ui.Element, func()) {
			v := ui.NewSignal(DateRange{})
			return DateRangePicker(v, DateRangePickerOptions{}), func() { v.Set(DateRange{oct(8), oct(9)}) }
		}, "2026-10-08 – 2026-10-09"},
		{"DateTimePicker", func() (ui.Element, func()) {
			v := ui.NewSignal(time.Time{})
			return DateTimePicker(v, DateTimePickerOptions{Location: utc}), func() { v.Set(time.Date(2026, 10, 9, 8, 7, 0, 0, utc)) }
		}, "2026-10-09 08:07 UTC"},
		{"TimePicker", func() (ui.Element, func()) {
			v := ui.NewSignal(TimeOfDay{})
			return TimePicker(v, TimePickerOptions{}), func() { v.Set(TimeOfDay{Minute: 47}) }
		}, "47"},
		{"TimeRangePicker", func() (ui.Element, func()) {
			v := ui.NewSignal(TimeRange{End: TimeOfDay{Hour: 1}})
			return TimeRangePicker(v, TimeRangePickerOptions{}), func() { v.Set(TimeRange{End: TimeOfDay{Hour: 13}}) }
		}, "13"},
		{"MonthPicker", func() (ui.Element, func()) {
			v := ui.NewSignal(YearMonth{})
			return MonthPicker(v, MonthPickerOptions{}), func() { v.Set(YearMonth{2027, time.March}) }
		}, "March 2027"},
		{"YearPicker", func() (ui.Element, func()) {
			v := ui.NewSignal(0)
			return YearPicker(v, YearPickerOptions{}), func() { v.Set(2031) }
		}, "2031"},
		{"WeekPicker", func() (ui.Element, func()) {
			v := ui.NewSignal(zero())
			return WeekPicker(v, WeekPickerOptions{}), func() { v.Set(oct(11)) }
		}, "October 11 – October 17, 2026"},
		{"DurationPicker", func() (ui.Element, func()) {
			v := ui.NewSignal(time.Duration(0))
			return DurationPicker(v, DurationPickerOptions{}), func() { v.Set(37 * time.Minute) }
		}, "37"},
		{"TimezoneSelect", func() (ui.Element, func()) {
			v := ui.NewSignal("")
			return TimezoneSelect(v, TimezoneSelectOptions{}), func() { v.Set("Asia/Tokyo") }
		}, "UTC+09:00 · Asia/Tokyo"},
		{"CronEditor", func() (ui.Element, func()) {
			v := ui.NewSignal("* * * * *")
			return CronEditor(v, CronEditorOptions{Location: utc}), func() { v.Set("*/17 * * * *") }
		}, "Every 17"},
		{"RecurrenceEditor", func() (ui.Element, func()) {
			v := recurrences(Recurrence{})
			return RecurrenceEditor(v, RecurrenceEditorOptions{}), func() { v.Set(Recurrence{Unit: RepeatDaily, Interval: 1, End: RepeatCount, Count: 4}) }
		}, "Daily, 4 times"},
		{"Stopwatch", func() (ui.Element, func()) {
			v := ui.NewSignalFunc(StopwatchState{}, nil)
			return Stopwatch(v, StopwatchOptions{}), func() { v.Set(StopwatchState{base: 5 * time.Second}) }
		}, "00:05.0"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var set func()
			edits := 0
			tt := pickerOpen(t, 700, 500, func() {
				root, change := c.make()
				root.OnChange(func() { edits++ })
				set = change
			})
			if tt.HasText(c.want) {
				t.Fatalf("setup: %q shows already", c.want)
			}
			set()
			tt.Frame()
			if !tt.HasText(c.want) || edits != 0 {
				t.Fatalf("missing %q after %d edits: %v", c.want, edits, tt.Texts())
			}
		})
	}
	v := reminders()
	tt := reminderTester(t, v, ReminderPickerOptions{}, new(int))
	v.Set([]time.Duration{time.Hour})
	tt.Frame()
	if !tt.Checked("1 hour before") || tt.Checked("At start") {
		t.Fatal("ReminderPicker keeps the old look")
	}
}

// TestPickersCheckLaterValues sets bad values after the first frame.
func TestPickersCheckLaterValues(t *testing.T) {
	bad := core.Date{Year: 2026, Month: time.February, Day: 30}
	date, clock := ui.NewSignal(core.Date{}), ui.NewSignal(TimeOfDay{})
	span, month, year := ui.NewSignal(DateRange{}), ui.NewSignal(YearMonth{}), ui.NewSignal(0)
	length, zone := ui.NewSignal(time.Duration(0)), ui.NewSignal("")
	rule := recurrences(Recurrence{})
	pickerOpen(t, 900, 900, func() {
		DatePicker(date, DatePickerOptions{})
		TimePicker(clock, TimePickerOptions{})
		DateRangePicker(span, DateRangePickerOptions{})
		MonthPicker(month, MonthPickerOptions{})
		YearPicker(year, YearPickerOptions{})
		DurationPicker(length, DurationPickerOptions{})
		TimezoneSelect(zone, TimezoneSelectOptions{})
		RecurrenceEditor(rule, RecurrenceEditorOptions{})
	})
	for name, set := range map[string]func(){
		"date": func() { date.Set(bad) }, "time": func() { clock.Set(TimeOfDay{Hour: 24}) }, "range": func() { span.Set(DateRange{Start: oct(3)}) },
		"month": func() { month.Set(YearMonth{2026, 13}) }, "year": func() { year.Set(-1) }, "duration": func() { length.Set(time.Second) },
		"zone": func() { zone.Set("Mars/Olympus") }, "rule": func() { rule.Set(Recurrence{Unit: RepeatDaily}) },
	} {
		if !pickerPanics(set) {
			t.Errorf("%s: a bad later value passes", name)
		}
	}
}
