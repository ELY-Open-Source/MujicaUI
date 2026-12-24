// Package snaptest compares rendered views with the PNG goldens in testdata/snapshots.
package snaptest

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/reports"
)

var update = flag.Bool("update", false, "rewrite snapshots")

// settle outlasts the color fades and ends before the caret blinks.
const settle = 400 * time.Millisecond

// dir is the module's testdata/snapshots/<os>, whatever package runs the test.
var dir = func() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("snaptest: no caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "snapshots", runtime.GOOS)
}()

// Run compares view, on a light and on a dark desktop, with testdata/snapshots/<os>/<name>-<light|dark>.png. drive, when non-nil, sends input before the capture. Every view passes Clean.
func Run(t *testing.T, name string, w, h float32, view func(), drive func(tt *ui.Tester)) {
	t.Helper()
	for _, mode := range []string{"light", "dark"} {
		img, err := capture(w, h, mode == "dark", view, drive)
		if err != nil {
			t.Errorf("%s-%s: %v", name, mode, err)
		}
		if err := compare(filepath.Join(dir, name+"-"+mode+".png"), Encode(t, img)); err != nil {
			t.Error(err)
		}
	}
}

// capture draws view without motion and returns its settled frame, and what MyGo reported of it.
func capture(w, h float32, dark bool, view func(), drive func(tt *ui.Tester)) (image.Image, error) {
	tt := ui.NewTesterWith(view, w, h, ui.TesterOptions{Dark: dark, ReduceMotion: true})
	defer tt.Close()
	if drive != nil {
		drive(tt)
	}
	tt.Advance(settle)
	return tt.Image(), reports.Of(tt)
}

// compare checks got against the golden at path, or writes it with -update.
func compare(path string, got []byte) error {
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, got, 0o644)
	}
	want, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%w (run go test -update)", err)
	}
	if bytes.Equal(got, want) {
		return nil
	}
	if err := os.WriteFile(path+".got.png", got, 0o644); err != nil {
		return err
	}
	return fmt.Errorf("%s differs; see %s.got.png", path, path)
}

// Clean fails t when tt's view read, wrote or watched signals where MyGo cannot follow them.
func Clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := reports.Of(tt); err != nil {
		t.Error(err)
	}
}

// Open shows view under set; its reports must end empty.
func Open(t *testing.T, w, h float32, set core.Settings, o ui.TesterOptions, view func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(func() { core.Use(func() core.Settings { return set }, view) }, w, h, o)
	t.Cleanup(func() {
		t.Helper()
		Clean(t, tt)
		tt.Close()
	})
	return tt
}

// Encode returns img as PNG bytes.
func Encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
