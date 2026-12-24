package media

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func cameraTester(t *testing.T, frame *ui.Signal[CameraFrame], mirror *ui.Signal[bool], disabled bool, n *int) *ui.Tester {
	return snaptest.Open(t, 400, 260, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(320)).Disabled(disabled).Children(func() {
			CameraPreview(frame.Get, mirror, CameraPreviewOptions{}).OnChange(func() { *n++ })
		})
	})
}

func TestCameraPreviewNoSignalAndMirror(t *testing.T) {
	frame, mirror, n := ui.NewSignal(CameraFrame{}), ui.NewSignal(false), 0
	tt := cameraTester(t, frame, mirror, false, &n)
	if !tt.HasText("No signal") {
		t.Fatalf("texts %v", tt.Texts())
	}
	if err := tt.Click("Mirror"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Camera") {
		t.Fatal("preview not focusable")
	}
	tt.Key(0, ui.KeyM)
	if mirror.Peek() || n != 2 {
		t.Fatalf("mirror %v changes %d", mirror.Peek(), n)
	}
	mirror.Set(true)
	tt.Frame()
	if !tt.Checked("Mirror") || n != 2 {
		t.Fatalf("the app's mirror changed %d", n)
	}
	frame.Set(CameraFrame{Image: mediaTestImage(32, 18), Seq: 1})
	tt.Frame()
	if tt.HasText("No signal") {
		t.Fatal("frame did not replace No signal")
	}
}

func TestCameraPreviewDisabled(t *testing.T) {
	frame, mirror, n := ui.NewSignal(CameraFrame{}), ui.NewSignal(false), 0
	tt := cameraTester(t, frame, mirror, true, &n)
	_ = tt.Click("Mirror")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyM)
	if mirror.Peek() || n != 0 {
		t.Fatal("disabled preview flipped")
	}
}

func TestCameraBitmapMirrors(t *testing.T) {
	img := mediaTestImage(8, 8)
	flipped := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := range 8 {
		for x := range 8 {
			flipped.Set(7-x, y, img.At(x, y))
		}
	}
	got := ui.Render(func() {
		ui.Image(cameraBitmap(img, true)).Style(s.Size(8, 8))
	}, 8, 8, 1)
	want := ui.Render(func() {
		ui.Image(ui.NewBitmap(flipped)).Style(s.Size(8, 8))
	}, 8, 8, 1)
	if got.RGBAAt(1, 6) != want.RGBAAt(1, 6) || got.RGBAAt(1, 6) == ui.Render(func() {
		ui.Image(ui.NewBitmap(img)).Style(s.Size(8, 8))
	}, 8, 8, 1).RGBAAt(1, 6) {
		t.Fatal("mirrored bitmap is not flipped")
	}
}

func TestCameraPreviewSnapshot(t *testing.T) {
	img := mediaTestImage(160, 90)
	m1, m2 := ui.NewSignal(true), ui.NewSignal(false)
	live, none := ui.NewSignal(CameraFrame{Image: img}), ui.NewSignal(CameraFrame{})
	snapshot(t, "camera_preview", 560, 180, func() {
		ui.Row().Style(s.Padding(20), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Grow(1)).Children(func() { CameraPreview(live.Get, m1, CameraPreviewOptions{}) })
			ui.Column().Style(s.Grow(1)).Children(func() { CameraPreview(none.Get, m2, CameraPreviewOptions{}) })
		})
	})
}
