package navigation

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// settle outlasts the color fades.
const settle = 400 * time.Millisecond

// open shows view with the zero settings.
func open(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snapshotAfter(t, name, w, h, core.Settings{}, view, nil)
}

// snapshotAfter is snapshot under set, with drive sending input before the capture.
func snapshotAfter(t *testing.T, name string, w, h float32, set core.Settings, view func(), drive func(tt *ui.Tester)) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(func() core.Settings { return set }, view) }, drive)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func keys(tt *ui.Tester, of ...ui.Key) {
	for _, k := range of {
		tt.Key(0, k)
	}
}

// center is the middle of the element showing label.
func center(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q in %q", label, tt.Texts())
	}
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

// hover moves the pointer onto the element showing label, and rests there.
func hover(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	at := center(t, tt, label)
	tt.MoveTo(at)
	tt.MoveTo(ui.Point{X: at.X + 1, Y: at.Y})
	tt.Advance(settle)
}

// visible is the part of the element named label that shows, empty for one scrolled away.
func visible(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessNamed(label)
	if !ok {
		t.Fatalf("no %q in %q", label, tt.Texts())
	}
	return info.Bounds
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

// viewPanics fails t unless making view panics with want.
func viewPanics(t *testing.T, want string, view func()) {
	t.Helper()
	panics(t, want, func() { ui.Render(func() { core.Use(nil, view) }, 300, 300, 1) })
}

// laterPanics fails t unless view stands, setting v to bad panics with want, and the good value works again.
func laterPanics[T any](t *testing.T, want string, v *ui.Signal[T], bad T, view func()) {
	t.Helper()
	good := v.Peek()
	tt := ui.NewTester(func() { core.Use(nil, view) }, 400, 300)
	defer tt.Close()
	texts := tt.Texts()
	panics(t, want, func() { v.Set(bad) })
	v.Set(good)
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, texts) {
		t.Errorf("after %q the good value shows %q, want %q", want, got, texts)
	}
}
