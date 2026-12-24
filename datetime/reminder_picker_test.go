package datetime

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// reminders makes the signal of a caller.
func reminders(v ...time.Duration) *ui.Signal[[]time.Duration] { return ui.NewSignalFunc(v, nil) }

func reminderTester(t *testing.T, value *ui.Signal[[]time.Duration], opts ReminderPickerOptions, changes *int, off ...*ui.Signal[bool]) *ui.Tester {
	t.Helper()
	return pickerOpen(t, 640, 400, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			pickerProbe(ReminderPicker(value, opts), changes, off)
		})
	})
}

func TestReminderPickerTogglesInChoiceOrder(t *testing.T) {
	v, n := reminders(), 0
	tt := reminderTester(t, v, ReminderPickerOptions{}, &n)
	_ = tt.Click("1 day before")
	_ = tt.Click("15 minutes before")
	_ = tt.Click("At start")
	if !slices.Equal(v.Peek(), []time.Duration{0, 15 * time.Minute, 24 * time.Hour}) || n != 3 {
		t.Fatalf("value %v (%d)", v.Peek(), n)
	}
	_ = tt.Click("15 minutes before")
	if !slices.Equal(v.Peek(), []time.Duration{0, 24 * time.Hour}) {
		t.Fatalf("untoggle left %v", v.Peek())
	}
}

func TestReminderPickerMaxKeyboardDisabled(t *testing.T) {
	v, n := reminders(time.Hour), 0
	tt := reminderTester(t, v, ReminderPickerOptions{Max: 2}, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	_ = tt.Click("1 week before")
	_ = tt.Click("5 minutes before")
	if !slices.Equal(v.Peek(), []time.Duration{0, time.Hour}) {
		t.Fatalf("Max ignored: %v", v.Peek())
	}
	d := reminders()
	tt = reminderTester(t, d, ReminderPickerOptions{}, &n, ui.NewSignal(true))
	_ = tt.Click("At start")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if len(d.Peek()) != 0 {
		t.Fatal("disabled picker changed")
	}
}

func TestReminderTextAndInvalid(t *testing.T) {
	var got []string
	snaptest.Open(t, 10, 10, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		got = []string{ReminderText(time.Minute), ReminderText(2 * time.Hour), ReminderText(14 * 24 * time.Hour)}
	})
	if !slices.Equal(got, []string{"提前 1 分钟", "提前 2 小时", "提前 2 周"}) {
		t.Fatalf("texts %q", got)
	}
	for _, opts := range []ReminderPickerOptions{{Choices: []time.Duration{30 * time.Second}}, {Choices: []time.Duration{0, 0}}, {Max: -1}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v: expected panic", opts)
				}
			}()
			reminderTester(t, reminders(), opts, new(int))
		}()
	}
}

func TestReminderPickerSnapshot(t *testing.T) {
	v := reminders(15*time.Minute, 24*time.Hour)
	snapshot(t, "reminder_picker", 300, 330, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ReminderPicker(v, ReminderPickerOptions{}) })
	})
}
