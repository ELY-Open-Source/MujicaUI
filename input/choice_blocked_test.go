package input

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// choiceBetween builds control between two buttons, for Tab order checks.
func choiceBetween(t *testing.T, control func()) *ui.Tester {
	t.Helper()
	return open(t, 400, 400, func() {
		ui.Column().Style(s.Padding(10), s.Gap(10), s.Width(300)).Children(func() {
			Button("Before", func() {}, ButtonOptions{})
			control()
			Button("After", func() {}, ButtonOptions{})
		})
	})
}

// choiceTabSkips reports whether Tab from Before lands on After.
func choiceTabSkips(t *testing.T, tt *ui.Tester) bool {
	t.Helper()
	must(t, tt.Click("Before"))
	tt.Key(0, ui.KeyTab)
	return tt.Focused("After")
}

func TestToggleDisabledInTabOrder(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		on := ui.NewSignal(false)
		tt := choiceBetween(t, func() { Toggle(on, "Italic", ToggleOptions{}).Disabled(disabled) })
		must(t, tt.Click("Italic"))
		if on.Peek() == disabled {
			t.Fatalf("disabled=%v: click left on=%v", disabled, on.Peek())
		}
		if choiceTabSkips(t, tt) != disabled {
			t.Fatalf("disabled=%v: Tab skip wrong", disabled)
		}
	}
}

func TestSliderDisabled(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		v := ui.NewSignal(30.0)
		tt := choiceBetween(t, func() { Slider(v, SliderOptions{Step: 1, Label: "Volume"}).Disabled(disabled) })
		must(t, tt.Click("Volume"))
		if (v.Peek() != 30) == disabled {
			t.Fatalf("disabled=%v: click left %v", disabled, v.Peek())
		}
		if choiceTabSkips(t, tt) != disabled {
			t.Fatalf("disabled=%v: Tab skip wrong", disabled)
		}
	}
}

func TestRangeSliderDisabledInTabOrder(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		low, high := ui.NewSignal(20.0), ui.NewSignal(40.0)
		tt := choiceBetween(t, func() { RangeSlider(low, high, RangeSliderOptions{Step: 1, Label: "Price"}).Disabled(disabled) })
		must(t, tt.Click("Price"))
		if (high.Peek() != 40) == disabled || low.Peek() != 20 {
			t.Fatalf("disabled=%v: click left %v..%v", disabled, low.Peek(), high.Peek())
		}
		if choiceTabSkips(t, tt) != disabled {
			t.Fatalf("disabled=%v: Tab skip wrong", disabled)
		}
	}
}

// Disabling a focused control in the frame a key arrives must block the key.
func TestChoiceDisabledWhileFocused(t *testing.T) {
	ran := 0
	for _, name := range []string{"switch", "toggle", "group"} {
		t.Run(name, func(t *testing.T) {
			ran++
			off, on, pressed, group := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), toggleValues("left")
			tt := choiceBetween(t, func() {
				switch name {
				case "switch":
					Switch(on, "Sync", SwitchOptions{}).Disabled(off)
				case "toggle":
					Toggle(pressed, "Bold", ToggleOptions{}).Disabled(off)
				case "group":
					ToggleGroup(group, func() []ToggleItem[string] {
						return []ToggleItem[string]{{Value: "left", Label: "Left"}, {Value: "right", Label: "Right", Disabled: off.Get()}}
					}, ToggleGroupOptions{})
				}
			})
			keys(tt, ui.KeyTab, ui.KeyTab)
			label := map[string]string{"switch": "Sync", "toggle": "Bold", "group": "Right"}[name]
			if name == "group" {
				tt.Key(0, ui.KeyRight)
			}
			if !tt.Focused(label) {
				t.Fatalf("%q not focused", label)
			}
			off.Set(true)
			tt.Key(0, ui.KeySpace)
			if on.Peek() || pressed.Peek() || group.Peek()[0] != "left" {
				t.Errorf("Space changed a disabled control: %v %v %v", on.Peek(), pressed.Peek(), group.Peek())
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}
