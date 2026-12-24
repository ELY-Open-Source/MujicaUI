package git

import (
	"context"
	"log/slog"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snapshotAfter(t, name, w, h, view, nil)
}

// snapshotAfter is snapshot with drive sending input before the capture.
func snapshotAfter(t *testing.T, name string, w, h float32, view func(), drive func(tt *ui.Tester)) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(nil, view) }, drive)
}

// show opens view with the zero settings; what MyGo reports of it fails t.
func show(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

// render draws view once, for the panics of a first frame.
func render(view func()) {
	ui.Render(func() { core.Use(nil, view) }, 300, 120, 1)
}

type logCount struct {
	slog.Handler
	msg string
	n   *int
}

func (l logCount) Enabled(context.Context, slog.Level) bool { return true }

func (l logCount) Handle(_ context.Context, r slog.Record) error {
	if r.Message == l.msg {
		*l.n++
	}
	return nil
}

// countLogs counts the records of msg until t ends.
func countLogs(t *testing.T, msg string) *int {
	n, old := new(int), slog.Default()
	slog.SetDefault(slog.New(logCount{slog.DiscardHandler, msg, n}))
	t.Cleanup(func() { slog.SetDefault(old) })
	return n
}
