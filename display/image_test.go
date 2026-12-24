package display

import (
	"errors"
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// noImage is a src with no picture.
var noImage *ui.Bitmap

func imageTestBitmap() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 80, 40))
	for y := range 40 {
		for x := range 80 {
			img.Set(x, y, color.RGBA{uint8(100 + x), 32, 52, 255})
		}
	}
	return ui.NewBitmap(img)
}

func TestImageLoadedSizes(t *testing.T) {
	bmp := imageTestBitmap()
	var natural, sized ui.Element
	tt := open(t, 300, 300, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			natural = Image(bmp, ImageOptions{Alt: "Gallery"})
			sized = Image(bmp, ImageOptions{Width: 50, Height: 50, Crop: true})
		})
	})
	tt.Frame()
	if r := natural.LayoutBounds(); r.W != 80 || r.H != 40 {
		t.Fatalf("natural %v", r)
	}
	if r := sized.LayoutBounds(); r.W != 50 || r.H != 50 {
		t.Fatalf("sized %v", r)
	}
	if _, ok := tt.Find("Gallery"); !ok {
		t.Fatal("alt text not exposed")
	}
}

func TestImageStates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		opts  ImageOptions
		role  ui.AccessRole
		label string
	}{
		{"placeholder", ImageOptions{}, ui.RoleImage, "No image"},
		{"loading", ImageOptions{Loading: fixed(true)}, ui.RoleImage, "Loading image"},
		{"error", ImageOptions{Loading: fixed(true), Err: fixed(errors.New("404"))}, ui.RoleGroup, "Image failed to load"},
	} {
		var e ui.Element
		tt := open(t, 300, 300, func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() { e = Image(noImage, tc.opts) })
		})
		tt.Frame()
		if r := e.LayoutBounds(); r.W != 160 || r.H != 120 {
			t.Errorf("%s: size %v", tc.name, r)
		}
		if _, ok := tt.AccessByRole(tc.role, tc.label); !ok {
			t.Errorf("%s: no %q", tc.name, tc.label)
		}
	}
}

func TestImageRetry(t *testing.T) {
	retries := 0
	tt := open(t, 300, 300, func() {
		Image(noImage, ImageOptions{Width: 200, Height: 140, Err: fixed(errors.New("timeout")), OnRetry: func() { retries++ }})
	})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Retry") {
		t.Fatal("retry not focused by Tab")
	}
	tt.Key(0, ui.KeyEnter)
	must(t, tt.Click("Retry"))
	if retries != 2 {
		t.Fatalf("retries %d, want 2", retries)
	}
}

func TestImagePanics(t *testing.T) {
	panics(t, "mujica: Image Width and Height must not be negative", func() { Image(noImage, ImageOptions{Width: -1}) })
	panics(t, "mujica: Image requires non-nil src", func() { Image((func() ui.ImageSource)(nil), ImageOptions{}) })
	panics(t, "mujica: Image requires non-nil src", func() { Image((*ui.Signal[ui.ImageSource])(nil), ImageOptions{}) })
}

func TestImageSnapshot(t *testing.T) {
	bmp, missing := imageTestBitmap(), fixed(errors.New("404"))
	snapshot(t, "image", 820, 170, func() {
		ui.Row().Style(s.Padding(20), s.Gap(12), s.Align(s.Start)).Children(func() {
			Image(bmp, ImageOptions{Width: 120, Height: 120, Crop: true, Alt: "Cropped"})
			Image(noImage, ImageOptions{Width: 120, Height: 120})
			Image(noImage, ImageOptions{Width: 120, Height: 120, Loading: fixed(true)})
			Image(noImage, ImageOptions{Width: 200, Height: 120, Err: missing})
			Image(bmp, ImageOptions{Err: missing})
			ui.Row().Style(s.Width(40), s.Align(s.Start), s.MarginTop(20)).Children(func() { Image(bmp, ImageOptions{Err: missing}) })
		})
	})
}

func TestImageKeepsSizeWhileLoading(t *testing.T) {
	bmp := imageTestBitmap()
	for _, tc := range []struct {
		name string
		opts ImageOptions
		w, h float32
	}{
		{"loading", ImageOptions{Loading: fixed(true)}, 80, 40},
		{"loading, wide", ImageOptions{Width: 160, Loading: fixed(true)}, 160, 80},
		{"error", ImageOptions{Err: fixed(errors.New("x"))}, 80, 40},
	} {
		var e ui.Element
		tt := open(t, 400, 400, func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() { e = Image(bmp, tc.opts) })
		})
		tt.Frame()
		if r := e.LayoutBounds(); r.W != tc.w || r.H != tc.h {
			t.Errorf("%s: %v, want %vx%v", tc.name, r, tc.w, tc.h)
		}
	}
}

func TestImageRetryInSmallBox(t *testing.T) {
	retries := 0
	tt := open(t, 300, 300, func() {
		ui.Row().Style(s.Width(40), s.Align(s.Start)).Children(func() {
			Image(imageTestBitmap(), ImageOptions{Err: fixed(errors.New("timeout")), OnRetry: func() { retries++ }})
		})
	})
	tt.Frame()
	must(t, tt.Click("Retry"))
	if retries != 1 {
		t.Fatalf("retries %d, want 1", retries)
	}
}
