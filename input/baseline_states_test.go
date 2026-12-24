package input

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// baselineAt returns the center of the element whose text is label.
func baselineAt(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("%q not found in %q", label, tt.Texts())
	}
	return r.Center()
}

func TestBaselineButtonStates(t *testing.T) {
	view := func() {
		ui.Row().Style(s.Padding(24), s.Gap(12)).Children(func() {
			Button("Save", func() {}, ButtonOptions{})
			Button("Cancel", func() {}, ButtonOptions{Variant: fixed(Secondary)})
		})
	}
	snapshotAfter(t, "button-hover", 300, 90, view, func(tt *ui.Tester) { tt.MoveTo(baselineAt(t, tt, "Save")) })
	snapshotAfter(t, "button-pressed", 300, 90, view, func(tt *ui.Tester) { tt.Press(baselineAt(t, tt, "Save"), 0) })
	snapshotAfter(t, "button-focus", 300, 90, view, func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) })
}

func TestBaselineTextInputStates(t *testing.T) {
	view := func() {
		ui.Column().Style(s.Padding(24), s.Gap(12), s.Width(360)).Children(func() {
			TextInput(ui.NewSignal("Uika"), TextInputOptions{Label: "Name"})
			TextInput(ui.NewSignal("1789-13-01"), TextInputOptions{Label: "Date", Error: fixed("No such date")})
		})
	}
	snapshotAfter(t, "text_input-focus", 400, 170, view, func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) })
	snapshotAfter(t, "text_input-error-focus", 400, 170, view, func(tt *ui.Tester) { keys(tt, ui.KeyTab, ui.KeyTab) })
}

func TestBaselineCheckboxStates(t *testing.T) {
	view := func() {
		ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() {
			Checkbox(ui.NewSignal(true), "Sealed", CheckboxOptions{})
			Checkbox(ui.NewSignal(false), "Open", CheckboxOptions{})
		})
	}
	snapshotAfter(t, "checkbox-hover", 240, 110, view, func(tt *ui.Tester) { tt.MoveTo(baselineAt(t, tt, "Open")) })
	snapshotAfter(t, "checkbox-focus", 240, 110, view, func(tt *ui.Tester) { tt.Key(0, ui.KeyTab) })
	snapshotAfter(t, "checkbox-pressed", 240, 110, view, func(tt *ui.Tester) { tt.Press(baselineAt(t, tt, "Sealed"), 0) })
}
