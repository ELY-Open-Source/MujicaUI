package datetime

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(func() core.Settings { return core.Settings{} }, view) }, nil)
}

// calendarOpen shows view in light colors without motion; its reports must end empty.
func calendarOpen(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{Mode: core.Light}, ui.TesterOptions{ReduceMotion: true}, view)
}

// calendarPanics wants view to panic with a text that holds want.
func calendarPanics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := fmt.Sprint(recover()); !strings.Contains(got, want) {
			t.Errorf("panic %q, want %q", got, want)
		}
	}()
	ui.NewTester(func() { core.Use(nil, view) }, 400, 400)
}

// calendarClick clicks label, which must be there and uncovered.
func calendarClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

// calendarPage pads view as a page does.
func calendarPage(view func()) func() {
	return func() { ui.Column().Style(s.Padding(16)).Children(view) }
}
