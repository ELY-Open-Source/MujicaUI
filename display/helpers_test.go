package display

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

// open shows view with zero settings.
func open(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

// fixed is an option that never changes.
func fixed[T any](v T) func() T { return func() T { return v } }

// panics fails t unless making view panics with want.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	open(t, 100, 100, view).Frame()
}

// panicsLater fails t unless set, a change under the shown tt, panics with want.
func panicsLater(t *testing.T, tt *ui.Tester, want string, set func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic %v after a change, want %q", got, want)
		}
	}()
	set()
	tt.Frame()
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// scaled is the size of what view returns, at text scale 1 and 2.
func scaled(t *testing.T, view func() ui.Element) (one, two ui.Rect) {
	t.Helper()
	var got [2]ui.Rect
	for i, scale := range []float32{1, 2} {
		var e ui.Element
		tt := open(t, 400, 400, func() {
			ui.Column().Children(func() { e = view() })
		})
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		tt.Frame()
		got[i] = e.LayoutBounds()
	}
	return got[0], got[1]
}
