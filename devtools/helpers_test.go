package devtools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snapshotAfter(t, name, w, h, view, nil)
}

// overlayUntil advances the Tester clock until cond holds, for at most 5 s.
func overlayUntil(tt *ui.Tester, cond func() bool) bool {
	end := tt.Now().Add(5 * time.Second)
	for !cond() {
		if tt.Now().After(end) {
			return false
		}
		tt.Advance(2 * time.Millisecond)
	}
	return true
}

// snapshotAfter is snapshot with drive sending input before the capture.
func snapshotAfter(t *testing.T, name string, w, h float32, view func(), drive func(tt *ui.Tester)) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(func() core.Settings { return core.Settings{} }, view) }, drive)
}

// devtoolsTester opens view under default settings and checks MyGo's reports as the test ends.
func devtoolsTester(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}
