package messaging

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// mediaOpen builds view in a window and checks MyGo's reports as the test ends.
func mediaOpen(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return snaptest.Open(t, w, h, core.Settings{}, ui.TesterOptions{}, view)
}

// mediaPanics fails t unless view panics with a message holding want.
func mediaPanics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil {
			t.Errorf("%s: no panic", want)
		} else if msg, ok := r.(string); !ok || !strings.Contains(msg, want) {
			t.Errorf("panic %v, want %s", r, want)
		}
	}()
	tt := ui.NewTester(func() { core.Use(nil, view) }, 400, 300)
	tt.Frame()
}

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(nil, view) }, nil)
}

func mediaTestBitmap(w, h int) *ui.Bitmap { return ui.NewBitmap(mediaTestImage(w, h)) }

// mediaTestImage is a w×h picture whose left half is wine and right half ivory.
func mediaTestImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{125, 32, 52, 255}
			if x >= w/2 {
				c = color.RGBA{242, 235, 221, 255}
			}
			if y < h/8 {
				c = color.RGBA{173, 145, 100, 255}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

// mediaTextCount counts texts equal to s.
func mediaTextCount(tt *ui.Tester, s string) int {
	n := 0
	for _, x := range tt.Texts() {
		if x == s {
			n++
		}
	}
	return n
}
