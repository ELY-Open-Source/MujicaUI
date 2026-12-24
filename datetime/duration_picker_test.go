package datetime

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func durationTester(t *testing.T, value *ui.Signal[time.Duration], opts DurationPickerOptions, changes *int, off ...*ui.Signal[bool]) *ui.Tester {
	t.Helper()
	return pickerOpen(t, 640, 200, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			pickerProbe(DurationPicker(value, opts), changes, off)
		})
	})
}

func TestDurationPickerEditsFields(t *testing.T) {
	v, n := ui.NewSignal(90*time.Minute), 0
	opts := DurationPickerOptions{Seconds: true}
	tt := durationTester(t, v, opts, &n)
	_ = tt.Click("Hours")
	tt.Key(0, ui.KeyUp)
	_ = tt.Click("Seconds")
	tt.Command("selectAll")
	tt.Type("45")
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != 2*time.Hour+30*time.Minute+45*time.Second || n != 2 {
		t.Fatalf("value %v (%d)", v.Peek(), n)
	}
}

func TestDurationPickerRangeReported(t *testing.T) {
	v, n := ui.NewSignal(30*time.Minute), 0
	opts := DurationPickerOptions{Min: 15 * time.Minute, Max: 2 * time.Hour}
	tt := durationTester(t, v, opts, &n)
	_ = tt.Click("Hours")
	tt.Key(0, ui.KeyUp)
	if v.Peek() != 90*time.Minute || n != 1 {
		t.Fatalf("1 h 30 min should fit the range: %v", v.Peek())
	}
	tt.Key(0, ui.KeyUp)
	if v.Peek() != 90*time.Minute || !tt.HasText("Choose a duration from 15 min to 2 h.") {
		t.Fatalf("over Max accepted: %v %v", v.Peek(), tt.Texts())
	}
	_ = tt.Click("Minutes")
	tt.Command("selectAll")
	tt.Type("0")
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != 2*time.Hour || n != 2 || tt.HasText("Choose a duration") {
		t.Fatalf("fixing the minutes: %v", v.Peek())
	}
	if tt.HasText("Seconds") {
		t.Fatal("seconds field without Seconds")
	}
}

func TestDurationPickerDisabledAndInvalid(t *testing.T) {
	v, n := ui.NewSignal(time.Hour), 0
	tt := durationTester(t, v, DurationPickerOptions{}, &n, ui.NewSignal(true))
	_ = tt.Click("Hours")
	tt.Key(0, ui.KeyUp)
	if v.Peek() != time.Hour || n != 0 {
		t.Fatal("disabled picker changed")
	}
	for _, c := range []struct {
		v    time.Duration
		opts DurationPickerOptions
	}{{30 * time.Second, DurationPickerOptions{}}, {0, DurationPickerOptions{Min: time.Hour, Max: time.Minute}}, {-time.Minute, DurationPickerOptions{}}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%v %+v.Peek(): expected panic", c.v, c.opts)
				}
			}()
			durationTester(t, ui.NewSignal(c.v), c.opts, &n)
		}()
	}
}

func TestDurationPickerSnapshot(t *testing.T) {
	v := ui.NewSignal(2*time.Hour + 15*time.Minute + 30*time.Second)
	snapshot(t, "duration_picker", 640, 80, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { DurationPicker(v, DurationPickerOptions{Seconds: true}) })
	})
}
