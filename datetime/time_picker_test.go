package datetime

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// pickerOpen shows view with the zero settings; what MyGo reports of it fails t.
func pickerOpen(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

// pickerProbe counts the caller's edits of root, which off turns off.
func pickerProbe(root ui.Element, changes *int, off []*ui.Signal[bool]) {
	root.OnChange(func() { *changes++ })
	for _, o := range off {
		root.Disabled(o)
	}
}

// pickerPanics reports whether fn panics.
func pickerPanics(fn func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	fn()
	return false
}

func timePickerTester(t *testing.T, value *ui.Signal[TimeOfDay], opts TimePickerOptions, changes *int, off ...*ui.Signal[bool]) *ui.Tester {
	t.Helper()
	opts.Label = "Alarm"
	return pickerOpen(t, 420, 420, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			pickerProbe(TimePicker(value, opts), changes, off)
		})
	})
}

func TestTimePickerArrowsAndTyping(t *testing.T) {
	v, n := ui.NewSignal(TimeOfDay{9, 30, 0}), 0
	tt := timePickerTester(t, v, TimePickerOptions{}, &n)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Alarm: Hours") {
		t.Fatal("Tab should focus the hours")
	}
	tt.Key(0, ui.KeyUp)
	if v.Peek() != (TimeOfDay{10, 30, 0}) || n != 1 {
		t.Fatalf("Up gave %v", v.Peek())
	}
	tt.Key(0, ui.Key1)
	tt.Key(0, ui.Key7)
	if v.Peek() != (TimeOfDay{17, 30, 0}) || !tt.Focused("Alarm: Minutes") {
		t.Fatalf("typed hours %v, focus moved %v", v.Peek(), tt.Focused("Alarm: Minutes"))
	}
	tt.Key(0, ui.Key0)
	tt.Key(0, ui.Key5)
	if v.Peek() != (TimeOfDay{17, 5, 0}) {
		t.Fatalf("typed minutes %v", v.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyDown)
	if v.Peek() != (TimeOfDay{16, 5, 0}) {
		t.Fatalf("Left then Down gave %v", v.Peek())
	}
	tt.Key(0, ui.Key0)
	tt.Key(0, ui.KeyDown)
	if v.Peek() != (TimeOfDay{23, 5, 0}) {
		t.Fatalf("Down should wrap round the clock: %v", v.Peek())
	}
}

func TestTimePickerHour12AndSeconds(t *testing.T) {
	v, n := ui.NewSignal(TimeOfDay{9, 0, 0}), 0
	tt := timePickerTester(t, v, TimePickerOptions{Hour12: true, Seconds: true}, &n)
	if !tt.HasText("AM") || !tt.HasText(" 9") {
		t.Fatalf("12-hour display: %v", tt.Texts())
	}
	_ = tt.Click("Alarm: AM/PM")
	tt.Key(0, ui.KeyP)
	if v.Peek() != (TimeOfDay{21, 0, 0}) {
		t.Fatalf("P gave %v", v.Peek())
	}
	_ = tt.Click("Alarm: Hours")
	tt.Key(0, ui.Key1)
	tt.Key(0, ui.Key2)
	if v.Peek() != (TimeOfDay{12, 0, 0}) {
		t.Fatalf("12 PM is noon, got %v", v.Peek())
	}
	_ = tt.Click("Alarm: Seconds")
	tt.Key(0, ui.Key4)
	tt.Key(0, ui.Key5)
	if v.Peek() != (TimeOfDay{12, 0, 45}) {
		t.Fatalf("seconds %v", v.Peek())
	}
}

func TestTimePickerRangeAndStep(t *testing.T) {
	v, n := ui.NewSignal(TimeOfDay{9, 0, 0}), 0
	opts := TimePickerOptions{Min: TimeOfDay{9, 0, 0}, Max: TimeOfDay{17, 0, 0}, MinuteStep: 15}
	tt := timePickerTester(t, v, opts, &n)
	_ = tt.Click("Alarm: Hours")
	tt.Key(0, ui.KeyDown)
	if v.Peek() != (TimeOfDay{9, 0, 0}) || n != 0 || !tt.HasText("Choose a time from 09:00 to 17:00.") {
		t.Fatalf("out of range accepted: %v %v", v.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	if v.Peek() != (TimeOfDay{10, 0, 0}) || tt.HasText("Choose a time") {
		t.Fatalf("back in range: %v", v.Peek())
	}
	_ = tt.Click("Alarm: Minutes")
	tt.Key(0, ui.KeyUp)
	if v.Peek() != (TimeOfDay{10, 15, 0}) {
		t.Fatalf("step 15 gave %v", v.Peek())
	}
	tt.Key(0, ui.Key0)
	tt.Key(0, ui.Key7)
	if v.Peek() != (TimeOfDay{10, 0, 0}) || !tt.HasText("Minutes must be a multiple of 15.") {
		t.Fatalf("off-step minute accepted: %v", v.Peek())
	}
}

func TestTimePickerPopup(t *testing.T) {
	v, n := ui.NewSignal(TimeOfDay{9, 30, 0}), 0
	opts := TimePickerOptions{Min: TimeOfDay{9, 0, 0}, MinuteStep: 5}
	tt := timePickerTester(t, v, opts, &n)
	if err := tt.Click("Choose time"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("25"); err != nil {
		t.Fatal(err)
	}
	if v.Peek() != (TimeOfDay{9, 25, 0}) || n != 1 {
		t.Fatalf("minute pick %v", v.Peek())
	}
	if err := tt.Click("08"); err != nil {
		t.Fatal(err)
	}
	if v.Peek().Hour != 9 || n != 1 {
		t.Fatalf("hour before Min was chosen: %v", v.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("05") {
		t.Fatal("Escape should close the popup")
	}
}

func TestTimePickerRejectsBadOptions(t *testing.T) {
	for _, opts := range []TimePickerOptions{{MinuteStep: 7}, {Min: TimeOfDay{10, 0, 0}, Max: TimeOfDay{9, 0, 0}}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v: expected panic", opts)
				}
			}()
			timePickerTester(t, ui.NewSignal(TimeOfDay{}), opts, new(int))
		}()
	}
}

func TestTimePickerSnapshot(t *testing.T) {
	a, b := ui.NewSignal(TimeOfDay{9, 30, 0}), ui.NewSignal(TimeOfDay{21, 5, 40})
	snapshot(t, "time_picker", 520, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			TimePicker(a, TimePickerOptions{})
			TimePicker(b, TimePickerOptions{Hour12: true, Seconds: true})
			TimePicker(a, TimePickerOptions{}).Disabled(true)
		})
	})
}
