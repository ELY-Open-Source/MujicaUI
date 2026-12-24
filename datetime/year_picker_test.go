package datetime

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func yearPickerTester(t *testing.T, value *ui.Signal[int], opts YearPickerOptions, changes *int, off ...*ui.Signal[bool]) *ui.Tester {
	t.Helper()
	opts.Today, opts.Label = calendarToday, "Vintage"
	return pickerOpen(t, 420, 420, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			pickerProbe(YearPicker(value, opts), changes, off)
		})
	})
}

func TestYearPickerClickAndDecade(t *testing.T) {
	v, n := ui.NewSignal(0), 0
	tt := yearPickerTester(t, v, YearPickerOptions{}, &n)
	_ = tt.Click("Vintage")
	if !tt.HasText("2020 – 2029") || !tt.HasText("2019") || !tt.HasText("2030") {
		t.Fatalf("decade page: %v", tt.Texts())
	}
	_ = tt.Click("Previous decade")
	if err := tt.Click("2014"); err != nil {
		t.Fatal(err)
	}
	if v.Peek() != 2014 || n != 1 || tt.HasText("2015") {
		t.Fatalf("picked %d", v.Peek())
	}
}

func TestYearPickerKeyboard(t *testing.T) {
	v, n := ui.NewSignal(2026), 0
	tt := yearPickerTester(t, v, YearPickerOptions{}, &n)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("2026") {
		t.Fatal("popup should focus the chosen year")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("2030 – 2039") || !tt.Focused("2030") {
		t.Fatalf("crossing the decade should turn the page: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyPageUp)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeySpace)
	if v.Peek() != 2017 || n != 1 {
		t.Fatalf("Space chose %d", v.Peek())
	}
}

func TestYearPickerLimitsAndClear(t *testing.T) {
	v, n := ui.NewSignal(2024), 0
	opts := YearPickerOptions{Min: 2022, Max: 2027, Clearable: true, DisableYear: func(y int) bool { return y == 2025 }}
	tt := yearPickerTester(t, v, opts, &n)
	_ = tt.Click("Vintage")
	for _, y := range []string{"2021", "2025", "2028"} {
		_ = tt.Click(y)
	}
	if v.Peek() != 2024 || n != 0 {
		t.Fatalf("disabled year chosen: %d", v.Peek())
	}
	_ = tt.Click("2026")
	_ = tt.Click("Clear")
	if v.Peek() != 0 || n != 2 {
		t.Fatalf("clear left %d (%d)", v.Peek(), n)
	}
}

func TestYearPickerSnapshot(t *testing.T) {
	a, b := ui.NewSignal(2026), ui.NewSignal(0)
	snapshot(t, "year_picker", 520, 80, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			YearPicker(b, YearPickerOptions{Today: calendarToday})
			YearPicker(a, YearPickerOptions{Today: calendarToday, Clearable: true})
		})
	})
}
