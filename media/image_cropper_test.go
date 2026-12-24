package media

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func cropperTester(t *testing.T, src image.Image, crop *ui.Signal[ImageCrop], opts ImageCropperOptions, disabled bool, n *int) *ui.Tester {
	return snaptest.Open(t, 500, 420, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(440)).Disabled(disabled).Children(func() {
			ImageCropper(src, crop, opts).OnChange(func() { *n++ })
		})
	})
}

func TestImageCropperDefaultAndKeys(t *testing.T) {
	crop, n := ui.NewSignal(ImageCrop{}), 0
	tt := cropperTester(t, mediaTestImage(400, 200), crop, ImageCropperOptions{Aspect: 1, Height: 200}, false, &n)
	if crop.Peek().Rect != image.Rect(100, 0, 300, 200) {
		t.Fatalf("default %v", crop.Peek().Rect)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if crop.Peek().Rect != image.Rect(104, 0, 304, 200) {
		t.Fatalf("Right: %v", crop.Peek().Rect)
	}
	tt.Key(ui.Shift, ui.KeyLeft)
	if r := crop.Peek().Rect; r.Dx() != r.Dy() || r.Dx() != 196 {
		t.Fatalf("Shift+Left keeps 1:1: %v", r)
	}
	if n != 2 || !tt.HasText("104, 0 · 196 × 196 · 0°") {
		t.Fatalf("changes %d, texts %v", n, tt.Texts())
	}
	crop.Set(ImageCrop{Rect: image.Rect(0, 0, 50, 50)})
	tt.Frame()
	if n != 2 || !tt.HasText("0, 0 · 50 × 50 · 0°") {
		t.Fatalf("the app's crop: changes %d, texts %v", n, tt.Texts())
	}
}

func TestImageCropperRotate(t *testing.T) {
	crop, n := ui.NewSignal(ImageCrop{Rect: image.Rect(10, 20, 110, 70)}), 0
	tt := cropperTester(t, mediaTestImage(400, 200), crop, ImageCropperOptions{Height: 200}, false, &n)
	if err := tt.Click("Rotate right"); err != nil {
		t.Fatal(err)
	}
	if v := crop.Peek(); v.Rotation != 90 || v.Rect != image.Rect(130, 10, 180, 110) {
		t.Fatalf("rotated %+v", v)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyR)
	if v := crop.Peek(); v.Rotation != 0 || v.Rect != image.Rect(10, 20, 110, 70) {
		t.Fatalf("rotated back %+v", v)
	}
}

func TestImageCropperDragCorner(t *testing.T) {
	crop, n := ui.NewSignal(ImageCrop{Rect: image.Rect(0, 0, 200, 100)}), 0
	tt := cropperTester(t, mediaTestImage(400, 200), crop, ImageCropperOptions{Aspect: 2, Height: 200}, false, &n)
	r, _ := tt.Find("Crop area")
	scale := min(r.W/400, r.H/200)
	ox, oy := r.X+(r.W-400*scale)/2, r.Y+(r.H-200*scale)/2
	cx, cy := ox+200*scale, oy+100*scale
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.MoveTo(ui.Point{X: cx + 50*scale, Y: cy + 5*scale})
	tt.MoveTo(ui.Point{X: cx + 100*scale, Y: cy + 10*scale})
	tt.Release(ui.Point{X: cx + 100*scale, Y: cy + 10*scale})
	if r := crop.Peek().Rect; r.Min != (image.Point{}) || r.Dx() < 290 || r.Dx() > 310 || r.Dx() != 2*r.Dy() {
		t.Fatalf("corner drag %v", r)
	}
}

func TestImageCropperDisabledAndBad(t *testing.T) {
	crop, n := ui.NewSignal(ImageCrop{}), 0
	tt := cropperTester(t, mediaTestImage(100, 100), crop, ImageCropperOptions{}, true, &n)
	start := crop.Peek()
	_ = tt.Click("Rotate right")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if crop.Peek() != start || n != 0 {
		t.Fatalf("disabled cropper changed %+v", crop.Peek())
	}
	img := mediaTestImage(100, 100)
	mediaPanics(t, "outside", func() {
		ImageCropper(img, ui.NewSignal(ImageCrop{Rect: image.Rect(0, 0, 200, 10)}), ImageCropperOptions{})
	})
	mediaPanics(t, "rotation", func() { ImageCropper(img, ui.NewSignal(ImageCrop{Rotation: 45}), ImageCropperOptions{}) })
	mediaPanics(t, "aspect", func() {
		ImageCropper(img, ui.NewSignal(ImageCrop{Rect: image.Rect(0, 0, 50, 10)}), ImageCropperOptions{Aspect: 1})
	})
}

func TestImageCropperSnapshot(t *testing.T) {
	img := mediaTestImage(320, 180)
	crop := ui.NewSignal(ImageCrop{Rect: image.Rect(60, 30, 220, 150)})
	snapshot(t, "image_cropper", 440, 300, func() {
		ui.Column().Style(s.Padding(20), s.Width(400)).Children(func() {
			ImageCropper(img, crop, ImageCropperOptions{Height: 220})
		})
	})
}
