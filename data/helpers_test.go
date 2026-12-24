package data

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

// showLight is show in the light theme.
func showLight(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{Mode: core.Light}, ui.TesterOptions{}, view)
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

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func still(tt *ui.Tester) { tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1}) }

// clickWith clicks label with mods held.
func clickWith(t *testing.T, tt *ui.Tester, mods ui.Modifiers, label string) {
	t.Helper()
	tt.HoldModifiers(mods)
	must(t, tt.Click(label))
	tt.HoldModifiers(0)
}
