package datetime

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func availabilityGrid(days, slots int) [][]bool {
	v := make([][]bool, days)
	for i := range v {
		v[i] = make([]bool, slots)
	}
	return v
}

var availabilityDays = []core.Date{oct(12), oct(13), oct(14)}

func availabilityTester(t *testing.T, v *ui.Signal[[][]bool], opts AvailabilityPickerOptions, disabled bool, n *int) *ui.Tester {
	t.Helper()
	opts.Days, opts.From, opts.To = availabilityDays, 9, 12
	return calendarOpen(t, 560, 360, calendarPage(func() {
		AvailabilityPicker(v, opts).Disabled(disabled).OnChange(func() { *n++ })
	}))
}

func availabilitySignal(days, slots int) *ui.Signal[[][]bool] {
	return ui.NewSignalFunc(availabilityGrid(days, slots), nil)
}

func TestAvailabilityPickerPaintDrag(t *testing.T) {
	v, n := availabilitySignal(3, 6), 0
	tt := availabilityTester(t, v, AvailabilityPickerOptions{}, false, &n)
	a, _ := tt.Find("Monday, October 12, 2026 09:00")
	b, _ := tt.Find("Monday, October 12, 2026 10:30")
	calDrag(tt, a.X+a.W/2, a.Y+a.H/2, b.X+b.W/2, b.Y+b.H/2)
	for s := range 6 {
		if v.Peek()[0][s] != (s <= 3) {
			t.Fatalf("painted %v", v.Peek()[0])
		}
	}
	if n == 0 || !tt.HasText("Monday, October 12, 2026 10:00, you are free") {
		t.Fatal("no change or label")
	}
	// Starting on a free slot erases.
	calDrag(tt, a.X+a.W/2, a.Y+a.H/2, a.X+a.W/2, a.Y+a.H*1.5)
	if v.Peek()[0][0] || v.Peek()[0][1] || !v.Peek()[0][2] {
		t.Fatalf("erase stroke %v", v.Peek()[0])
	}
}

func TestAvailabilityPickerOthersAndKeyboard(t *testing.T) {
	v, n := availabilitySignal(3, 6), 0
	free := availabilityGrid(3, 6)
	free[1][0] = true
	other := availabilityGrid(3, 6)
	other[1][0], other[1][1] = true, true
	others := []AvailabilityPerson{{Name: "Mutsumi", Free: free}, {Name: "Uika", Free: other}}
	opts := AvailabilityPickerOptions{Others: func() []AvailabilityPerson { return others }}
	tt := availabilityTester(t, v, opts, false, &n)
	if !tt.HasText("Tuesday, October 13, 2026 09:00, 2 of 2 others free") || !tt.HasText("Tuesday, October 13, 2026 09:30, 1 of 2 others free") {
		t.Fatalf("overlap counts: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !v.Peek()[1][0] || !v.Peek()[1][1] || n != 2 {
		t.Fatalf("keyboard toggles %v", v.Peek()[1])
	}
}

func TestAvailabilityPickerDisabledAndInvalid(t *testing.T) {
	v, n := availabilitySignal(3, 6), 0
	tt := availabilityTester(t, v, AvailabilityPickerOptions{}, true, &n)
	a, _ := tt.Find("Monday, October 12, 2026 09:00")
	calDrag(tt, a.X+a.W/2, a.Y+a.H/2, a.X+a.W/2, a.Y+a.H*2.5)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if v.Peek()[0][0] || n != 0 {
		t.Fatal("disabled picker painted")
	}
	calendarPanics(t, "mujica: AvailabilityPicker SlotMinutes 7 must divide an hour", func() {
		AvailabilityPicker(availabilitySignal(3, 6), AvailabilityPickerOptions{Days: availabilityDays, From: 9, To: 12, SlotMinutes: 7})
	})
	calendarPanics(t, "mujica: AvailabilityPicker X has 2 days, want 3", func() {
		AvailabilityPicker(availabilitySignal(3, 6), AvailabilityPickerOptions{Days: availabilityDays, From: 9, To: 12,
			Others: func() []AvailabilityPerson { return []AvailabilityPerson{{Name: "X", Free: availabilityGrid(2, 6)}} }})
	})
}

func TestAvailabilityPickerFollowsValueAndOthers(t *testing.T) {
	v, n := availabilitySignal(3, 6), 0
	others := ui.NewSignalFunc([]AvailabilityPerson(nil), nil)
	tt := availabilityTester(t, v, AvailabilityPickerOptions{Others: others.Get}, false, &n)
	next := availabilityGrid(3, 6)
	next[0][0] = true
	v.Set(next)
	others.Set([]AvailabilityPerson{{Name: "Mutsumi", Free: next}})
	if tt.Frame(); !tt.HasText("Monday, October 12, 2026 09:00, you are free, 1 of 1 others free") || n != 0 {
		t.Fatalf("set from outside: %v, %d changes", tt.Texts(), n)
	}
}

func TestAvailabilityPickerSnapshot(t *testing.T) {
	v := availabilityGrid(3, 6)
	v[0][1], v[0][2], v[1][2] = true, true, true
	free := availabilityGrid(3, 6)
	free[0][2], free[1][2], free[2][0] = true, true, true
	others := []AvailabilityPerson{{Name: "Mutsumi", Free: free}}
	snapshot(t, "availability_picker", 520, 300, calendarPage(func() {
		AvailabilityPicker(ui.NewSignalFunc(v, nil), AvailabilityPickerOptions{Days: availabilityDays, From: 9, To: 12,
			Others: func() []AvailabilityPerson { return others }})
	}))
}
