package files

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(nil, view) }, nil)
}

// show opens view with the zero settings; what MyGo reports of it fails t.
func show(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

// panics fails t unless fn panics with want.
func panics(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	fn()
}

// clickWith clicks label with mods held.
func clickWith(tt *ui.Tester, mods ui.Modifiers, label string) error {
	tt.HoldModifiers(mods)
	defer tt.HoldModifiers(0)
	return tt.Click(label)
}

// used is view inside core.Use.
func used(view func()) func() { return func() { core.Use(nil, view) } }

// doubleClick presses twice at p.
func doubleClick(tt *ui.Tester, p ui.Point) {
	tt.ClickAt(p)
	tt.PressButton(p, 0, 2)
	tt.ReleaseButton(p, 0)
}
