package feedback

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snapshotAfter(t, name, w, h, view, nil)
}

func encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	return snaptest.Encode(t, img)
}

// snapshotAfter is snapshot with drive sending input before the capture.
func snapshotAfter(t *testing.T, name string, w, h float32, view func(), drive func(tt *ui.Tester)) {
	t.Helper()
	snaptest.Run(t, name, w, h, used(view), drive)
}

// used wraps view in the default look.
func used(view func()) func() {
	return func() { core.Use(func() core.Settings { return core.Settings{} }, view) }
}

// tabTo presses Tab until the element labeled label has the focus.
func tabTo(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	for range 60 {
		if tt.Focused(label) {
			return
		}
		tt.Key(0, ui.KeyTab)
	}
	t.Fatalf("Tab never reached %q", label)
}

// chartHarness shows the chart build makes and counts its OnChange.
type chartHarness struct {
	changes  int
	disabled bool
	build    func() ui.Element
}

// chartReadout returns the readout line, the text after the plot.
func chartReadout(tt *ui.Tester) string {
	texts := tt.Texts()
	return texts[len(texts)-1]
}

func (h *chartHarness) view() {
	core.Use(func() core.Settings { return core.Settings{Mode: core.Light} }, func() {
		ui.Column().Style(s.Padding(16), s.Width(480)).Disabled(func() bool { return h.disabled }).Children(func() {
			h.build().OnChange(func() { h.changes++ })
		})
	})
}
