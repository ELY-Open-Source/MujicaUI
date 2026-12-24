package input

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var radioGroupTestItems = []RadioItem[string]{
	{Value: "s", Label: "Small"},
	{Value: "m", Label: "Medium", Disabled: true},
	{Value: "l", Label: "Large"},
}

func radioGroupTester(t *testing.T, v *ui.Signal[string], n *int, off bool, opts RadioGroupOptions) *ui.Tester {
	return open(t, 400, 300, func() {
		RadioGroup(v, radioGroupTestItems, opts).Disabled(off).OnChange(func() { *n++ })
		Button("After", func() {}, ButtonOptions{})
	})
}

func radioWant(t *testing.T, step string, v *ui.Signal[string], n int, want string, changes int) {
	t.Helper()
	if v.Peek() != want || n != changes {
		t.Fatalf("%s: %q changes %d, want %q and %d", step, v.Peek(), n, want, changes)
	}
}

func TestRadioGroupClickAndArrows(t *testing.T) {
	v, n := ui.NewSignal("s"), 0
	tt := radioGroupTester(t, v, &n, false, RadioGroupOptions{Label: "Size"})
	_ = tt.Click("Medium")
	radioWant(t, "disabled item", v, n, "s", 0)
	must(t, tt.Click("Large"))
	radioWant(t, "click", v, n, "l", 1)
	keys(tt, ui.KeyDown)
	radioWant(t, "Down wraps past the disabled item", v, n, "s", 2)
	keys(tt, ui.KeyUp)
	radioWant(t, "Up", v, n, "l", 3)
	keys(tt, ui.KeyHome)
	radioWant(t, "Home", v, n, "s", 4)
}

func TestRadioGroupTabStopsAtChosen(t *testing.T) {
	v, n := ui.NewSignal("l"), 0
	tt := radioGroupTester(t, v, &n, false, RadioGroupOptions{Horizontal: true})
	keys(tt, ui.KeyTab)
	if !tt.Focused("Large") {
		t.Fatal("Tab did not go to the chosen radio")
	}
	keys(tt, ui.KeyLeft)
	radioWant(t, "Left in a row", v, n, "s", 1)
	keys(tt, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab did not leave the group")
	}
}

func TestRadioGroupDisabledGroup(t *testing.T) {
	v, n := ui.NewSignal("s"), 0
	tt := radioGroupTester(t, v, &n, true, RadioGroupOptions{})
	_ = tt.Click("Large")
	keys(tt, ui.KeyTab, ui.KeyDown)
	radioWant(t, "disabled group", v, n, "s", 0)
}

// TestRadioGroupFollows changes value and items from outside; an item that stays keeps the focus.
func TestRadioGroupFollows(t *testing.T) {
	v, n, items := ui.NewSignal("s"), 0, ui.NewSignalFunc(radioGroupTestItems, nil)
	tt := open(t, 400, 300, func() { RadioGroup(v, items, RadioGroupOptions{}).OnChange(func() { n++ }) })
	before := picture(t, tt)
	v.Set("l")
	if bytes.Equal(before, picture(t, tt)) || !access(t, tt, "Large").Checked || access(t, tt, "Small").Checked {
		t.Error("a value set from outside does not show")
	}
	must(t, tt.Focus("Large"))
	items.Set([]RadioItem[string]{{Value: "xs", Label: "Tiny"}, {Value: "l", Label: "Big"}})
	tt.Frame()
	if !tt.Focused("Big") || tt.HasText("Small") || !tt.HasText("Tiny") {
		t.Errorf("shows %q, Big focused %v", tt.Texts(), tt.Focused("Big"))
	}
	if n != 0 {
		t.Errorf("OnChange ran %d times for the app's own Set", n)
	}
}

func TestRadioGroupPanics(t *testing.T) {
	v := ui.NewSignal(1)
	twins := []RadioItem[int]{{Value: 1, Label: "A"}, {Value: 1, Label: "B"}}
	const twice = "mujica: RadioGroup has a duplicate value"
	panics(t, twice, func() { RadioGroup(v, twins, RadioGroupOptions{}) })
	panics(t, "mujica: RadioGroup needs a value", func() { RadioGroup((*ui.Signal[int])(nil), twins, RadioGroupOptions{}) })
	panics(t, "mujica: RadioGroup needs items", func() { RadioGroup(v, []RadioItem[int]{}, RadioGroupOptions{}) })
	nan := []RadioItem[float64]{{Value: math.NaN(), Label: "None"}}
	panics(t, `mujica: RadioGroup "Rate" invalid key NaN (key must equal itself)`, func() { RadioGroup(ui.NewSignal(1.0), nan, RadioGroupOptions{Label: "Rate"}) })
	items := ui.NewSignalFunc(twins[:1], nil)
	tt := open(t, 200, 100, func() { RadioGroup(v, items, RadioGroupOptions{}) })
	panicsLater(t, tt, twice, func() { items.Set(twins) })
	items.Set(twins[:1])
}

func TestRadioGroupSnapshot(t *testing.T) {
	snapshot(t, "radio_group", 460, 220, func() {
		ui.Column().Style(s.Padding(24), s.Gap(16)).Children(func() {
			RadioGroup(ui.NewSignal("m"), []RadioItem[string]{{Value: "s", Label: "Sonnet"}, {Value: "m", Label: "Madrigal"}, {Value: "o", Label: "Ode", Disabled: true}}, RadioGroupOptions{})
			RadioGroup(ui.NewSignal(2), []RadioItem[int]{{Value: 1, Label: "Matins"}, {Value: 2, Label: "Vespers"}, {Value: 3, Label: "Compline"}}, RadioGroupOptions{Horizontal: true})
		})
	})
}
