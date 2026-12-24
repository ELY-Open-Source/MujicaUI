package account

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// accountTester runs a themed view inside a padded column.
func accountTester(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{ReduceMotion: true}, func() {
		ui.Column().Style(s.Padding(10), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(view)
	})
}

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(func() core.Settings { return core.Settings{} }, view) }, nil)
}

// padded is the column the snapshots are taken in.
func padded(view func()) {
	ui.Column().Style(s.Padding(16), s.Gap(12), s.Align(s.Stretch)).Children(view)
}

func accountPanics(t *testing.T, view func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("invalid options accepted")
		}
	}()
	accountTester(t, 600, 500, view)
}

// has reports whether an element is named or reads label.
func has(tt *ui.Tester, label string) bool {
	_, ok := tt.Find(label)
	return ok || tt.HasText(label)
}
