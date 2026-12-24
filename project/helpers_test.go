package project

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(nil, view) }, nil)
}

func oct(day int) core.Date { return core.Date{Year: 2026, Month: time.October, Day: day} }

var calendarToday = core.Date{Year: 2026, Month: time.October, Day: 5}

// datetimeTestLabel is the en-US spoken name of a day cell.
func datetimeTestLabel(d core.Date) string {
	return fmt.Sprintf("%v, %v %d, %d", d.Weekday(), d.Month, d.Day, d.Year)
}

func datetimeNear(c color.RGBA, w s.Color) bool {
	d := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	return d(c.R, w.R)+d(c.G, w.G)+d(c.B, w.B) < 60
}

// sig makes a signal of a slice or struct.
func sig[T any](v T) *ui.Signal[T] { return ui.NewSignalFunc(v, nil) }

func mustPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func calDrag(tt *ui.Tester, x0, y0, x1, y1 float32) {
	tt.Press(ui.Point{X: x0, Y: y0}, 0)
	for i := 1; i <= 4; i++ {
		f := float32(i) / 4
		tt.MoveTo(ui.Point{X: x0 + (x1-x0)*f, Y: y0 + (y1-y0)*f})
	}
	tt.Release(ui.Point{X: x1, Y: y1})
}
