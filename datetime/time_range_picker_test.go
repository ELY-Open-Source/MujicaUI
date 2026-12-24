package datetime

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func timeRangeTester(t *testing.T, value *ui.Signal[TimeRange], opts TimeRangePickerOptions, changes *int, off ...*ui.Signal[bool]) *ui.Tester {
	t.Helper()
	return pickerOpen(t, 520, 420, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			pickerProbe(TimeRangePicker(value, opts), changes, off)
		})
	})
}

func TestTimeRangePickerOrder(t *testing.T) {
	v, n := ui.NewSignal(TimeRange{TimeOfDay{9, 0, 0}, TimeOfDay{17, 0, 0}}), 0
	tt := timeRangeTester(t, v, TimeRangePickerOptions{}, &n)
	_ = tt.Click("End time: Hours")
	tt.Key(0, ui.Key0)
	tt.Key(0, ui.Key8)
	if v.Peek().End != (TimeOfDay{17, 0, 0}) || n != 0 {
		t.Fatalf("end before start accepted: %v", v.Peek())
	}
	if !tt.HasText("End must be after start; overnight ranges are off.") {
		t.Fatalf("missing order error: %v", tt.Texts())
	}
	_ = tt.Click("Start time: Hours")
	tt.Key(0, ui.Key0)
	tt.Key(0, ui.Key7)
	if v.Peek() != (TimeRange{TimeOfDay{7, 0, 0}, TimeOfDay{8, 0, 0}}) || n != 2 || tt.HasText("End must be") {
		t.Fatalf("fixing the start should commit both: %v", v.Peek())
	}
	_ = tt.Click("End time: Hours")
	tt.Key(0, ui.KeyDown)
	if v.Peek().End != (TimeOfDay{8, 0, 0}) || !tt.HasText("Start and end must differ.") {
		t.Fatalf("equal ends accepted: %v", v.Peek())
	}
}

func TestTimeRangePickerOvernight(t *testing.T) {
	v, n := ui.NewSignal(TimeRange{TimeOfDay{22, 0, 0}, TimeOfDay{23, 0, 0}}), 0
	tt := timeRangeTester(t, v, TimeRangePickerOptions{AllowOvernight: true}, &n)
	_ = tt.Click("End time: Hours")
	tt.Key(0, ui.Key0)
	tt.Key(0, ui.Key6)
	if v.Peek().End != (TimeOfDay{6, 0, 0}) || n != 2 || !v.Peek().Overnight() || !tt.HasText("+1 day") {
		t.Fatalf("overnight not accepted: %v %v", v.Peek(), tt.Texts())
	}
}

func TestTimeRangePickerRejectsOvernightValue(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	v := ui.NewSignal(TimeRange{TimeOfDay{22, 0, 0}, TimeOfDay{6, 0, 0}})
	timeRangeTester(t, v, TimeRangePickerOptions{}, new(int))
}

func TestTimeRangePickerSnapshot(t *testing.T) {
	a := ui.NewSignal(TimeRange{TimeOfDay{9, 0, 0}, TimeOfDay{17, 30, 0}})
	b := ui.NewSignal(TimeRange{TimeOfDay{22, 0, 0}, TimeOfDay{6, 0, 0}})
	snapshot(t, "time_range_picker", 420, 120, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			TimeRangePicker(a, TimeRangePickerOptions{})
			TimeRangePicker(b, TimeRangePickerOptions{AllowOvernight: true})
		})
	})
}
