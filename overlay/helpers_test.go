package overlay

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// open shows view with the zero settings.
func open(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{ReduceMotion: true}, view)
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

func fixed(v string) func() string { return func() string { return v } }

func yes() bool { return true }

func nothing() {}

// padded is a column with room around it, its children at their own width.
func padded(pad, gap float32, view func()) {
	ui.Column().Style(s.Padding(pad), s.Gap(gap), s.Align(s.Start)).Children(view)
}

// opener is a button setting open.
func opener(label string, open *ui.Signal[bool]) ui.Element {
	return input.Button(label, func() { open.Set(true) }, input.ButtonOptions{})
}

func button(label string, v input.ButtonVariant) ui.Element {
	return input.Button(label, nothing, input.ButtonOptions{Variant: variant(v)})
}

// bounds is where the element named label is, whole.
func bounds(t *testing.T, tt *ui.Tester, role ui.AccessRole, label string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("no role %v named %q in %q", role, label, tt.Texts())
	}
	return info.Bounds
}

// near moves the pointer just inside the element showing label.
func near(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q in %q", label, tt.Texts())
	}
	tt.MoveTo(ui.Point{X: r.X + 5, Y: r.Y + 5})
}

// overlayUntil draws frames until cond holds, for at most 5 s of the window's time.
func overlayUntil(tt *ui.Tester, cond func() bool) bool {
	for end := tt.Now().Add(5 * time.Second); !cond(); tt.Advance(2 * time.Millisecond) {
		if tt.Now().After(end) {
			return false
		}
	}
	return true
}

// viewPanics fails t unless making view panics with want.
func viewPanics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	ui.Render(func() { core.Use(nil, view) }, 300, 300, 1)
}

// snapshotAfterZero is snapshotAfter under the zero settings.
func snapshotAfterZero(t *testing.T, name string, w, h float32, view func(), drive func(tt *ui.Tester)) {
	t.Helper()
	snapshotAfter(t, name, w, h, core.Settings{}, view, drive)
}
