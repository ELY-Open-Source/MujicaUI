package media

import (
	"image"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CameraFrame is the caller's latest camera picture.
type CameraFrame struct {
	// Image is the frame; nil shows "No signal".
	Image image.Image
	// Seq numbers frames; a new number redraws a reused Image.
	Seq uint64
}

// CameraPreviewOptions configure a CameraPreview.
type CameraPreviewOptions struct {
	// Label names the camera for assistive technology.
	Label string
}

// CameraPreview shows the frame at 16:9, mirrored while mirrored is set.
func CameraPreview(frame func() CameraFrame, mirrored *ui.Signal[bool], opts CameraPreviewOptions) ui.Element {
	need(frame, "mujica: CameraPreview requires non-nil frame")
	need(mirrored, "mujica: CameraPreview requires non-nil value signal")
	label := opts.Label
	if label == "" {
		label = core.Msg("camera_preview.label")
	}
	// Copies are made once per frame number, not per paint.
	type shot struct {
		frame  CameraFrame
		mirror bool
	}
	now := ui.NewMemoFunc(func() shot { return shot{frame(), mirrored.Get()} }, func(a, b shot) bool { return a == b })
	bmp := ui.NewMemo(func() *ui.Bitmap {
		v := now.Get()
		if v.frame.Image == nil {
			return nil
		}
		return cameraBitmap(v.frame.Image, v.mirror)
	})
	empty := func() bool { return frame().Image == nil }
	noSignal := core.Msg("camera_preview.noSignal")
	box := ui.Box().Focusable().Role(ui.RoleImage).Label(label).Description(func() string {
		if empty() {
			return noSignal
		}
		return ""
	})
	box.Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Background(VideoBlack), s.Radius(theme.CardRadius), s.Overflow(s.Clip),
		s.Align(s.Center), s.Justify(s.Center))
	flip := func() {
		mirrored.Set(!mirrored.Peek())
		slog.Debug("mujica: camera_preview mirror", "on", mirrored.Peek())
		box.SetChanged()
	}
	box.OnShortcut(0, ui.KeyM, flip)
	grey := s.Hex("#BCAEAA")
	return box.Children(func() {
		ui.Show(empty, func() {
			ui.Column().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Icon(core.MediaCamera).Style(s.Size(28, 28), s.TextColor(grey))
				ui.Text(noSignal).Style(s.TextColor(grey))
			})
		}, func() {
			ui.Image(func() ui.ImageSource {
				if b := bmp.Get(); b != nil {
					return b
				}
				return nil
			}).Fit(ui.Contain).Style(s.Size(s.Fill, s.Fill))
		})
		ui.Box().Style(s.Position(s.Absolute), s.Top(8), s.Right(8), s.Background(s.RGBA(0, 0, 0, 0.5)), s.Radius(theme.ControlRadius)).Children(func() {
			MediaToggleAction(core.MediaMirror, core.Msg("camera_preview.mirror"), mirrored.Get, flip)
		})
	})
}

// cameraBitmap copies img into a bitmap, flipped when mirror.
func cameraBitmap(img image.Image, mirror bool) *ui.Bitmap {
	if !mirror {
		return ui.NewBitmap(img)
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.Set(b.Max.X-1-x, y-b.Min.Y, img.At(x, y))
		}
	}
	return ui.NewBitmap(out)
}
