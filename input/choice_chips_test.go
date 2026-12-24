package input

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chipItems = []ToggleItem[string]{{Value: "open", Label: "Open"}, {Value: "draft", Label: "Draft"}, {Value: "closed", Label: "Closed", Disabled: true}, {Value: "merged", Label: "Merged"}}

func chipTester(t *testing.T, v *ui.Signal[[]string], opts ChoiceChipsOptions, off *ui.Signal[bool], n *int) *ui.Tester {
	return open(t, 600, 200, func() { ChoiceChips(v, chipItems, opts).Disabled(off).OnChange(func() { *n++ }) })
}

func TestChoiceChipsSingleAndMultiple(t *testing.T) {
	v, n := toggleValues(), 0
	tt := chipTester(t, v, ChoiceChipsOptions{}, ui.NewSignal(false), &n)
	must(t, tt.Click("Open"))
	must(t, tt.Click("Draft"))
	toggleWant(t, v, n, 2, "draft")
	must(t, tt.Click("Draft"))
	toggleWant(t, v, n, 3)
	_ = tt.Click("Closed")
	toggleWant(t, v, n, 3)
	v, n = toggleValues(), 0
	tt = chipTester(t, v, ChoiceChipsOptions{Multiple: true}, ui.NewSignal(false), &n)
	must(t, tt.Click("Open"))
	must(t, tt.Click("Merged"))
	toggleWant(t, v, n, 2, "open", "merged")
}

func TestChoiceChipsKeyboard(t *testing.T) {
	v, n, off := toggleValues(), 0, ui.NewSignal(false)
	tt := chipTester(t, v, ChoiceChipsOptions{Multiple: true}, off, &n)
	keys(tt, ui.KeyTab, ui.KeyRight, ui.KeySpace, ui.KeyRight, ui.KeySpace) // the second Right skips the disabled chip
	toggleWant(t, v, n, 2, "draft", "merged")
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Open")
	toggleWant(t, v, n, 2, "draft", "merged")
}

func TestChoiceChipsFollowValue(t *testing.T) {
	v, n := toggleValues(), 0
	tt := chipTester(t, v, ChoiceChipsOptions{}, ui.NewSignal(false), &n)
	before := picture(t, tt)
	v.Set([]string{"draft"})
	if bytes.Equal(before, picture(t, tt)) || !access(t, tt, "Draft").Checked || n != 0 {
		t.Errorf("a value set from outside does not show, or OnChange ran %d times", n)
	}
}

func TestChoiceChipsPanics(t *testing.T) {
	const two = "mujica: single ChoiceChips holds more than one value"
	panics(t, two, func() { ChoiceChips(toggleValues("open", "draft"), chipItems, ChoiceChipsOptions{}) })
	panics(t, "mujica: ChoiceChips needs a value", func() { ChoiceChips((*ui.Signal[[]string])(nil), chipItems, ChoiceChipsOptions{}) })
	panics(t, `mujica: ChoiceChips "State" requires non-nil items`, func() {
		ChoiceChips(toggleValues(), (func() []ToggleItem[string])(nil), ChoiceChipsOptions{Label: "State"})
	})
	twin := []ToggleItem[string]{chipItems[0], chipItems[0]}
	panics(t, `mujica: ChoiceChips "State" duplicate key open (keys must be unique)`, func() { ChoiceChips(toggleValues(), twin, ChoiceChipsOptions{Label: "State"}) })
}

func TestChoiceChipsSnapshot(t *testing.T) {
	snapshot(t, "choice_chips", 480, 80, func() {
		ui.Row().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			ChoiceChips(toggleValues("open", "merged"), chipItems, ChoiceChipsOptions{Multiple: true})
		})
	})
}
