package datetime

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestTimePickerDisabledIgnoresSegmentKeys(t *testing.T) {
	v, n := ui.NewSignal(TimeOfDay{9, 30, 0}), 0
	off := ui.NewSignal(false)
	tt := timePickerTester(t, v, TimePickerOptions{}, &n, off)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Alarm: Hours") {
		t.Fatal("setup: hours not focused")
	}
	off.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.Key1)
	tt.Key(0, ui.Key5)
	if v.Peek() != (TimeOfDay{9, 30, 0}) || n != 0 {
		t.Fatalf("disabled picker took keys: %v (%d)", v.Peek(), n)
	}
}

func TestTimeRangePickerDisabledIgnoresSegmentKeys(t *testing.T) {
	v, n := ui.NewSignal(TimeRange{TimeOfDay{9, 0, 0}, TimeOfDay{17, 0, 0}}), 0
	off := ui.NewSignal(false)
	tt := timeRangeTester(t, v, TimeRangePickerOptions{}, &n, off)
	_ = tt.Click("End time: Hours")
	off.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if v.Peek() != (TimeRange{TimeOfDay{9, 0, 0}, TimeOfDay{17, 0, 0}}) || n != 0 {
		t.Fatalf("disabled range took keys: %v (%d)", v.Peek(), n)
	}
}

func TestDatePickerDisabledBlurDoesNotCommit(t *testing.T) {
	v, n := ui.NewSignal(oct(5)), 0
	off := ui.NewSignal(false)
	tt := datePickerLive(t, v, ui.NewSignal(""), off, &n)
	datePickerType(tt, "Due", "2026-10-20")
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Open calendar")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if v.Peek() != oct(5) || n != 0 {
		t.Fatalf("disabled picker committed its draft on blur: %v (%d)", v.Peek(), n)
	}
}

func TestTimePickerSegmentErrorSurvivesOtherSegments(t *testing.T) {
	v, n := ui.NewSignal(TimeOfDay{9, 30, 0}), 0
	tt := timePickerTester(t, v, TimePickerOptions{}, &n)
	_ = tt.Click("Alarm: Hours")
	tt.Key(0, ui.Key2)
	tt.Key(0, ui.Key9)
	_ = tt.Click("Alarm: Minutes")
	tt.Key(0, ui.KeyUp)
	if !tt.HasText("29") || !tt.HasText("Hours must be from 0 to 23.") {
		t.Fatalf("editing minutes cleared the hour error: %v", tt.Texts())
	}
	if v.Peek() != (TimeOfDay{2, 30, 0}) {
		t.Fatalf("value written while a segment is invalid: %v", v.Peek())
	}
	_ = tt.Click("Alarm: Hours")
	tt.Key(0, ui.Key0)
	tt.Key(0, ui.Key8)
	if v.Peek() != (TimeOfDay{8, 31, 0}) || tt.HasText("Hours must be") {
		t.Fatalf("fixing the hour should commit both: %v", v.Peek())
	}
}

func TestDateTimePickerBlocksConfirmWithInvalidSegment(t *testing.T) {
	v := ui.NewSignal(time.Date(2026, time.October, 5, 9, 30, 0, 0, time.UTC))
	n, x := 0, 0
	tt := dateTimeTester(t, v, DateTimePickerOptions{Location: time.UTC}, &n, &x)
	_ = tt.Click("Meeting")
	_ = tt.Click("Time: Hours")
	tt.Key(0, ui.Key2)
	tt.Key(0, ui.Key9)
	_ = tt.Click("Time: Minutes")
	tt.Key(0, ui.KeyUp)
	_ = tt.Click("Confirm")
	if n != 0 || !v.Peek().Equal(time.Date(2026, time.October, 5, 9, 30, 0, 0, time.UTC)) {
		t.Fatalf("confirmed with an invalid hour: %v", v.Peek())
	}
	if !tt.HasText("Hours must be from 0 to 23.") || !tt.HasText("Confirm") {
		t.Fatalf("expected the popup to stay with the error: %v", tt.Texts())
	}
}

func TestDateRangePickerConfirmChecksCurrentBounds(t *testing.T) {
	v, n := ui.NewSignal(DateRange{}), 0
	limit, blocked := ui.NewSignal(core.Date{}), ui.NewSignal(core.Date{})
	tt := dateRangeTester(t, v, DateRangePickerOptions{Max: limit.Get,
		DisableDate: func(d core.Date) bool { return d == blocked.Get() }}, &n, new(int))
	_ = tt.Click("Stay")
	_ = tt.Click(datetimeTestLabel(oct(10)))
	_ = tt.Click(datetimeTestLabel(oct(15)))
	limit.Set(oct(12))
	tt.Frame()
	_ = tt.Click("Confirm")
	if n != 0 || !v.Peek().IsZero() || !tt.HasText("Choose 2026-10-12 or earlier.") {
		t.Fatalf("out-of-range draft committed: %v %v", v.Peek(), tt.Texts())
	}
	limit.Set(core.Date{})
	blocked.Set(oct(11))
	tt.Frame()
	_ = tt.Click("Confirm")
	if n != 0 || !tt.HasText("The range cannot include 2026-10-11.") {
		t.Fatalf("draft over a newly disabled day committed: %v", v.Peek())
	}
	blocked.Set(core.Date{})
	tt.Frame()
	_ = tt.Click("Confirm")
	if n != 1 || v.Peek() != (DateRange{oct(10), oct(15)}) {
		t.Fatalf("valid draft not committed: %v", v.Peek())
	}
}

func TestTimePickerPopupPickClearsSegmentError(t *testing.T) {
	v, n := ui.NewSignal(TimeOfDay{9, 30, 0}), 0
	tt := timePickerTester(t, v, TimePickerOptions{}, &n)
	_ = tt.Click("Alarm: Hours")
	tt.Key(0, ui.Key2)
	tt.Key(0, ui.Key9)
	if v.Peek() != (TimeOfDay{2, 30, 0}) || !tt.HasText("Hours must be from 0 to 23.") {
		t.Fatalf("setup: %v %v", v.Peek(), tt.Texts())
	}
	n = 0
	_ = tt.Click("Choose time")
	if err := tt.Click("03"); err != nil {
		t.Fatal(err)
	}
	if v.Peek() != (TimeOfDay{3, 30, 0}) || n != 1 || tt.HasText("Hours must be") {
		t.Fatalf("popup pick: value %v, %d changes, %v", v.Peek(), n, tt.Texts())
	}
}

func TestFormFocusesDatePickerInput(t *testing.T) {
	var st input.FormState
	day := ui.NewSignal(core.Date{})
	var field ui.Element
	tt := pickerOpen(t, 600, 500, func() {
		input.Form(&st, func() {}, input.FormOptions{}, func(f *input.FormScope) {
			input.FormItem(f, "debut", day, input.FormItemOptions[core.Date]{Label: "Debut date", Required: true}, func() ui.Element {
				_, field = DatePicker(day, DatePickerOptions{Today: calendarToday})
				return field
			})
		})
	})
	if err := tt.Click("Submit"); err != nil {
		t.Fatal(err)
	}
	if !field.Focused() || !tt.Focused("Debut date") {
		t.Fatal("a failed submit should focus the DatePicker's text box")
	}
	tt.Type("2026-10-12")
	tt.Key(0, ui.KeyEnter)
	if day.Peek() != oct(12) {
		t.Fatalf("typing after the focus jump gave %v", day.Peek())
	}
}

func TestSelectedCellsHaveTheirOwnMark(t *testing.T) {
	k := theme.Light()
	check := func(name string, tt *ui.Tester, label string, shift int) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s: no cell %q", name, label)
		}
		r.X += float32(shift) * r.W
		img := tt.Image()
		y := int(r.Y + r.H/2)
		frame, fill := img.RGBAAt(int(r.X)+2, y), img.RGBAAt(int(r.X)+5, y)
		if !datetimeNear(frame, k.OnAccent) || !datetimeNear(fill, k.Accent) {
			t.Fatalf("%s: selected cell frame %v fill %v", name, frame, fill)
		}
	}
	tt := pickerOpen(t, 400, 400, func() { Calendar(ui.NewSignal(oct(14)), CalendarOptions{Today: calendarToday}) })
	tt.SetReduceMotion(true)
	check("calendar", tt, datetimeTestLabel(oct(14)), 0)
	ty := yearPickerTester(t, ui.NewSignal(2024), YearPickerOptions{}, new(int))
	ty.SetReduceMotion(true)
	_ = ty.Click("Vintage")
	// The field also shows "2024", so locate the cell beside 2023.
	check("year", ty, "2023", 1)
}
