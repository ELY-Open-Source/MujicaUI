//go:build mujica_old

package messaging

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

// mediaPanics fails t unless view panics.
func mediaPanics(t *testing.T, name string, view func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s: no panic", name)
		}
	}()
	tt := ui.NewTester(func() { core.Use(func() core.Settings { return core.Settings{} }, view) }, 400, 300)
	tt.Frame()
}

// snapshot compares view in both themes with testdata/snapshots/<os>/<name>-<mode>.png.
func snapshot(t *testing.T, name string, w, h float32, view func()) {
	t.Helper()
	snaptest.Run(t, name, w, h, func() { core.Use(func() core.Settings { return core.Settings{} }, view) }, nil)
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
