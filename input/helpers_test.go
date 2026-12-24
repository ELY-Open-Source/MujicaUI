package input

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// settle outlasts the color fades.
const settle = 400 * time.Millisecond

// open shows view with the zero settings; what MyGo reports of it fails t.
func open(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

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

func encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	return snaptest.Encode(t, img)
}

// fixed is an option that never changes.
func fixed[T any](v T) func() T { return func() T { return v } }

// panics fails t unless making view panics with want.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	panicsIn(t, want, func() { open(t, 300, 200, view).Frame() })
}

// panicsLater fails t unless set, a change under the shown tt, panics with want.
func panicsLater(t *testing.T, tt *ui.Tester, want string, set func()) {
	t.Helper()
	panicsIn(t, want, func() {
		set()
		tt.Frame()
	})
}

// panicsIn fails t unless fn panics with want.
func panicsIn(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	fn()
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

// access is what assistive technology reads of the element named label.
func access(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessNamed(label)
	if !ok {
		t.Fatalf("no %q in %q", label, tt.Texts())
	}
	return info
}

// picture is the settled frame of tt.
func picture(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	tt.Advance(settle)
	return encode(t, tt.Image())
}
