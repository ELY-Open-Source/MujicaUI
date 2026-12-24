package core

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestBasesBlockedByDisabledWrapper disables a focused MyGo base's wrapper just before Space arrives.
func TestBasesBlockedByDisabledWrapper(t *testing.T) {
	for name, base := range map[string]func(on *ui.Signal[bool]) ui.Element{
		"CheckboxBase": ui.CheckboxBase,
		"RadioBase":    func(on *ui.Signal[bool]) ui.Element { return ui.RadioBase(on, true) },
		"SwitchBase":   ui.SwitchBase,
		"ToggleBase":   ui.ToggleBase,
	} {
		for _, disable := range []bool{false, true} {
			on, off, edits := ui.NewSignal(false), ui.NewSignal(false), 0
			tt := open(t, 200, 100, func() {
				ui.Row().Disabled(off).Children(func() {
					base(on).Label("Target").Style(s.Size(40, 20)).OnChange(func() { edits++ })
				})
			})
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Target") {
				t.Fatalf("%s: not focused", name)
			}
			off.Set(disable)
			tt.Key(0, ui.KeySpace)
			if on.Peek() == disable || edits != map[bool]int{false: 1, true: 0}[disable] {
				t.Errorf("%s: disabled=%v, Space left the value %v after %d edits", name, disable, on.Peek(), edits)
			}
			// The app's own change is no edit: OnChange does what ChoiceResult did before 1.0.
			edits = 0
			on.Set(!on.Peek())
			if tt.Frame(); edits != 0 {
				t.Errorf("%s: the app's change was reported as %d edits", name, edits)
			}
		}
	}
}

// TestComboboxBaseBlockedByDisabledWrapper guards Combobox, which binds its base directly: a focused one takes no typing.
func TestComboboxBaseBlockedByDisabledWrapper(t *testing.T) {
	q, off := ui.NewSignal(""), ui.NewSignal(false)
	tt := open(t, 200, 100, func() {
		ui.Row().Disabled(off).Children(func() {
			ui.ComboboxBase(q).Input.Label("Target").Style(s.Width(120))
		})
	})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Target") {
		t.Fatal("not focused")
	}
	tt.Type("a")
	if q.Peek() != "a" {
		t.Fatalf("typing set %q, want a", q.Peek())
	}
	off.Set(true)
	tt.Frame()
	tt.Type("b")
	if q.Peek() != "a" {
		t.Fatalf("typing under a disabled wrapper set %q; Combobox must edit a copy again", q.Peek())
	}
}
