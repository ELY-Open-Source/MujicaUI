//go:build mujica_old

package finance

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func chatTester(w, h float32, view func()) *ui.Tester {
	return ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			ui.Column().Style(s.Padding(10), s.Width(s.Fill), s.Height(s.Fill)).Children(view)
		})
	}, w, h)
}

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(func() core.Settings { return core.Settings{} }, view) }, nil)
}
