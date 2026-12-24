package input

import (
	"bytes"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var toggleGroupTestItems = []ToggleItem[string]{
	{Value: "left", Label: "Left"},
	{Value: "center", Label: "Center"},
	{Value: "right", Label: "Right"},
	{Value: "justify", Label: "Justify", Disabled: true},
}

func toggleValues(v ...string) *ui.Signal[[]string] {
	return ui.NewSignalFunc(v, slices.Equal[[]string])
}

func toggleGroupTester(t *testing.T, value *ui.Signal[[]string], opts ToggleGroupOptions, changes *int) *ui.Tester {
	return open(t, 500, 120, func() {
		ToggleGroup(value, toggleGroupTestItems, opts).OnChange(func() { *changes++ })
	})
}

func toggleWant(t *testing.T, value *ui.Signal[[]string], changes, n int, want ...string) {
	t.Helper()
	if !slices.Equal(value.Peek(), want) || changes != n {
		t.Fatalf("value %v changes %d, want %v and %d", value.Peek(), changes, want, n)
	}
}

func TestToggleGroupSingle(t *testing.T) {
	value, changes := toggleValues("left"), 0
	tt := toggleGroupTester(t, value, ToggleGroupOptions{}, &changes)
	must(t, tt.Click("Center"))
	toggleWant(t, value, changes, 1, "center")
	// The pressed item stays without AllowEmpty.
	must(t, tt.Click("Center"))
	toggleWant(t, value, changes, 1, "center")
}

func TestToggleGroupAllowEmpty(t *testing.T) {
	value, changes := toggleValues("left"), 0
	tt := toggleGroupTester(t, value, ToggleGroupOptions{AllowEmpty: true}, &changes)
	must(t, tt.Click("Left"))
	toggleWant(t, value, changes, 1)
}

func TestToggleGroupMultiple(t *testing.T) {
	start := []string{"left"}
	value, changes := toggleValues(start...), 0
	tt := toggleGroupTester(t, value, ToggleGroupOptions{Multiple: true}, &changes)
	must(t, tt.Click("Right"))
	toggleWant(t, value, changes, 1, "left", "right")
	must(t, tt.Click("Left"))
	must(t, tt.Click("Right"))
	toggleWant(t, value, changes, 2, "right")
	_ = tt.Click("Justify")
	toggleWant(t, value, changes, 2, "right")
	if start[0] != "left" {
		t.Error("the caller's slice was written in place")
	}
}

func TestToggleGroupKeyboard(t *testing.T) {
	value, changes := toggleValues("left"), 0
	tt := toggleGroupTester(t, value, ToggleGroupOptions{}, &changes)
	keys(tt, ui.KeyTab)
	if !tt.Focused("Left") {
		t.Fatal("Tab did not enter at the pressed item")
	}
	keys(tt, ui.KeyRight, ui.KeyRight, ui.KeySpace)
	toggleWant(t, value, changes, 1, "right")
	// The disabled item is skipped: Right wraps to the first.
	keys(tt, ui.KeyRight)
	if !tt.Focused("Left") {
		t.Fatal("arrow did not skip the disabled item")
	}
}

// TestToggleGroupFollows changes value and items from outside; an item that stays keeps the focus.
func TestToggleGroupFollows(t *testing.T) {
	value, changes, items := toggleValues("left"), 0, ui.NewSignalFunc(toggleGroupTestItems, nil)
	tt := open(t, 500, 120, func() {
		ToggleGroup(value, items, ToggleGroupOptions{}).OnChange(func() { changes++ })
	})
	before := picture(t, tt)
	value.Set([]string{"right"})
	if bytes.Equal(before, picture(t, tt)) || !access(t, tt, "Right").Checked || access(t, tt, "Left").Checked {
		t.Error("a value set from outside does not show")
	}
	must(t, tt.Focus("Right"))
	items.Set([]ToggleItem[string]{{Value: "start", Label: "Start"}, {Value: "right", Label: "End"}})
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"Start", "End"}) || !tt.Focused("End") {
		t.Errorf("shows %q, End focused %v", got, tt.Focused("End"))
	}
	if changes != 0 {
		t.Errorf("OnChange ran %d times for the app's own Set", changes)
	}
}

func TestToggleGroupPanics(t *testing.T) {
	const two = "mujica: single ToggleGroup holds more than one value"
	view := func(v *ui.Signal[[]string], items []ToggleItem[string]) func() {
		return func() { ToggleGroup(v, items, ToggleGroupOptions{Label: "Align"}) }
	}
	panics(t, two, view(toggleValues("left", "right"), toggleGroupTestItems))
	panics(t, `mujica: ToggleGroup "Align" requires non-nil value signal`, view(nil, toggleGroupTestItems))
	twin := []ToggleItem[string]{{Value: "left", Label: "A"}, {Value: "left", Label: "B"}}
	panics(t, `mujica: ToggleGroup "Align" duplicate key left (keys must be unique)`, view(toggleValues(), twin))
	panics(t, `mujica: ToggleGroup "Align" requires non-nil items`, func() {
		ToggleGroup(toggleValues(), (func() []ToggleItem[string])(nil), ToggleGroupOptions{Label: "Align"})
	})
	value := toggleValues("left")
	tt := open(t, 300, 100, view(value, toggleGroupTestItems))
	panicsLater(t, tt, two, func() { value.Set([]string{"left", "right"}) })
	value.Set(nil)
}

func TestToggleGroupSnapshot(t *testing.T) {
	snapshot(t, "toggle_group", 520, 150, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			ToggleGroup(toggleValues("center"), toggleGroupTestItems, ToggleGroupOptions{Label: "Align"})
			ToggleGroup(toggleValues("left", "right"), toggleGroupTestItems, ToggleGroupOptions{Multiple: true})
		})
	})
}
