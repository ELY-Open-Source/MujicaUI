package media

import (
	"fmt"
	"image"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ImageCrop is Rect in pixels of the turned image.
type ImageCrop struct {
	Rect image.Rectangle
	// Rotation is 0, 90, 180 or 270.
	Rotation int
}

// ImageCropperOptions configure an ImageCropper.
type ImageCropperOptions struct {
	// Aspect locks width over height; zero is free.
	Aspect float64
	// Height is the stage's height; zero means 320.
	Height float32
	Label  string
}

type cropperDrag struct {
	mode  int // 0 none, 1 move, 2-5 corners
	start image.Rectangle
	x, y  float32
}

// ImageCropper edits crop over src; an empty Rect starts fitted.
func ImageCropper(src image.Image, crop *ui.Signal[ImageCrop], opts ImageCropperOptions) ui.Element {
	if src == nil || src.Bounds().Empty() || opts.Aspect < 0 || opts.Height < 0 {
		panic("mujica: ImageCropper needs an image, Aspect >= 0 and Height >= 0")
	}
	need(crop, "mujica: ImageCropper requires non-nil value signal")
	ui.Watch(crop.Get, func(v, _ ImageCrop) { cropperCheck(crop, v, src, opts.Aspect) })
	h := opts.Height
	if h == 0 {
		h = 320
	}
	k := core.Tokens()
	u := core.Density().Unit()
	label := opts.Label
	if label == "" {
		label = core.Msg("image_cropper.label")
	}
	col := ui.Column().Style(s.Gap(u * 2))
	size := func() image.Point { return cropperSize(src, crop.Peek().Rotation) }
	edit := func(v ImageCrop) {
		if v != crop.Peek() {
			crop.Set(v)
			slog.Debug("mujica: image_cropper changed", "rect", v.Rect, "rotation", v.Rotation)
			col.SetChanged()
		}
	}
	turn := func(d int) {
		v := crop.Peek()
		cropperRotate(&v, size(), d, opts.Aspect)
		edit(v)
	}
	// Turned pixels are copied only when the rotation changes.
	rotation := ui.NewMemo(func() int { return crop.Get().Rotation })
	bmp := ui.NewMemo(func() *ui.Bitmap { return ui.NewBitmap(cropperTurn(src, rotation.Get())) })
	readout := func() string { return cropperReadout(crop.Get()) }
	return col.Children(func() {
		stage := ui.Box().Focusable().Label(label).Description(readout)
		stage.Style(s.Width(s.Fill), s.Height(h), s.Overflow(s.Clip), s.Radius(theme.ControlRadius), s.Background(VideoBlack), s.Cursor(s.CursorMove))
		cropperPointer(stage, crop, size, edit, opts.Aspect)
		stage.OnKey(func(ev ui.KeyEvent) bool {
			v := crop.Peek()
			if !cropperKeys(ev, &v, size(), opts.Aspect) {
				return false
			}
			edit(v)
			return true
		})
		stage.OnShortcut(0, ui.KeyR, func() { turn(90) }).OnShortcut(ui.Shift, ui.KeyR, func() { turn(270) })
		stage.Draw(func(p *ui.Painter, r ui.Rect) {
			v := crop.Peek()
			size := cropperSize(src, v.Rotation)
			scale, ox, oy := cropperPlace(r, size)
			img := ui.Rect{X: ox, Y: oy, W: float32(size.X) * scale, H: float32(size.Y) * scale}
			p.Image(bmp.Peek(), img, ui.FillBox)
			rect := v.Rect
			f := ui.Rect{X: ox + float32(rect.Min.X)*scale, Y: oy + float32(rect.Min.Y)*scale,
				W: float32(rect.Dx()) * scale, H: float32(rect.Dy()) * scale}
			shade := s.RGBA(0, 0, 0, 0.55)
			p.Fill(ui.Rect{X: img.X, Y: img.Y, W: img.W, H: f.Y - img.Y}, shade, 0)
			p.Fill(ui.Rect{X: img.X, Y: f.Y + f.H, W: img.W, H: img.Y + img.H - f.Y - f.H}, shade, 0)
			p.Fill(ui.Rect{X: img.X, Y: f.Y, W: f.X - img.X, H: f.H}, shade, 0)
			p.Fill(ui.Rect{X: f.X + f.W, Y: f.Y, W: img.X + img.W - f.X - f.W, H: f.H}, shade, 0)
			light := s.Hex("#F2EBDD")
			p.Border(f, light, 1, 0)
			for i := 1; i < 3; i++ {
				p.Fill(ui.Rect{X: f.X + f.W*float32(i)/3, Y: f.Y, W: 1, H: f.H}, light.Alpha(0.4), 0)
				p.Fill(ui.Rect{X: f.X, Y: f.Y + f.H*float32(i)/3, W: f.W, H: 1}, light.Alpha(0.4), 0)
			}
			for _, pt := range [4][2]float32{{f.X, f.Y}, {f.X + f.W, f.Y}, {f.X, f.Y + f.H}, {f.X + f.W, f.Y + f.H}} {
				p.FillPath(internal.Diamond(pt[0], pt[1], 12), light)
			}
		})
		ui.Effect(func() {
			crop.Get()
			bmp.Get()
			stage.Repaint()
		})
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			core.IconAction(core.MediaRotateLeft, core.Msg("image_cropper.rotateLeft"), func() { turn(270) })
			core.IconAction(core.MediaRotate, core.Msg("image_cropper.rotateRight"), func() { turn(90) })
			ui.Text(readout).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
		})
	})
}

// cropperCheck refuses a bad crop and fits an empty one.
func cropperCheck(crop *ui.Signal[ImageCrop], v ImageCrop, src image.Image, aspect float64) {
	if v.Rotation%90 != 0 || v.Rotation < 0 || v.Rotation >= 360 {
		panic(fmt.Sprintf("mujica: ImageCropper Rotation %d is not 0, 90, 180 or 270", v.Rotation))
	}
	size := cropperSize(src, v.Rotation)
	if v.Rect.Empty() {
		v.Rect = cropperFit(size, aspect)
		crop.Set(v)
	}
	if !v.Rect.In(image.Rectangle{Max: size}) {
		panic(fmt.Sprintf("mujica: ImageCropper Rect %v outside the %v image", v.Rect, size))
	}
	if aspect > 0 && math.Abs(float64(v.Rect.Dx())-float64(v.Rect.Dy())*aspect) > 1+aspect {
		panic(fmt.Sprintf("mujica: ImageCropper Rect %v does not keep Aspect %v", v.Rect, aspect))
	}
}

func cropperReadout(cr ImageCrop) string {
	r := cr.Rect
	return fmt.Sprintf("%d, %d · %d × %d · %d°", r.Min.X, r.Min.Y, r.Dx(), r.Dy(), cr.Rotation)
}

// cropperSize is src's size after turning it rot degrees.
func cropperSize(src image.Image, rot int) image.Point {
	s := src.Bounds().Size()
	if rot == 90 || rot == 270 {
		return image.Pt(s.Y, s.X)
	}
	return s
}

// cropperFit is the largest centered aspect rectangle inside size.
func cropperFit(size image.Point, aspect float64) image.Rectangle {
	w, h := size.X, size.Y
	if aspect > 0 {
		if float64(w) > float64(h)*aspect {
			w = int(math.Round(float64(h) * aspect))
		} else {
			h = int(math.Round(float64(w) / aspect))
		}
	}
	x, y := (size.X-w)/2, (size.Y-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// cropperPlace fits size in r: scale and top-left corner.
func cropperPlace(r ui.Rect, size image.Point) (scale, x, y float32) {
	if r.W <= 0 {
		return 0, 0, 0
	}
	scale = min(r.W/float32(size.X), r.H/float32(size.Y))
	return scale, r.X + (r.W-float32(size.X)*scale)/2, r.Y + (r.H-float32(size.Y)*scale)/2
}

// cropperTurn copies src turned rot degrees clockwise.
func cropperTurn(src image.Image, rot int) image.Image {
	if rot == 0 {
		return src
	}
	b := src.Bounds()
	size := cropperSize(src, rot)
	out := image.NewRGBA(image.Rectangle{Max: size})
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			var nx, ny int
			switch rot {
			case 90:
				nx, ny = b.Dy()-1-y, x
			case 180:
				nx, ny = b.Dx()-1-x, b.Dy()-1-y
			case 270:
				nx, ny = y, b.Dx()-1-x
			}
			out.Set(nx, ny, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

// cropperRotate turns the crop d degrees; locked aspects refit.
func cropperRotate(cr *ImageCrop, size image.Point, d int, aspect float64) {
	r := cr.Rect
	for range d / 90 {
		r = image.Rect(size.Y-r.Max.Y, r.Min.X, size.Y-r.Min.Y, r.Max.X)
		size = image.Pt(size.Y, size.X)
	}
	cr.Rotation = (cr.Rotation + d) % 360
	cr.Rect = r
	if aspect > 0 {
		cr.Rect = cropperFit(size, aspect)
	}
}

// cropperPointer moves the frame, or resizes it by a corner.
func cropperPointer(stage ui.Element, crop *ui.Signal[ImageCrop], size func() image.Point, edit func(ImageCrop), aspect float64) {
	d := cropperDrag{}
	stage.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		box := stage.Bounds()
		scale, ox, oy := cropperPlace(ui.Rect{W: box.W, H: box.H}, size())
		if scale <= 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			r := crop.Peek().Rect
			d = cropperDrag{cropperHit(r, (ev.X-ox)/scale, (ev.Y-oy)/scale, 14/scale), r, ev.X, ev.Y}
		case ui.PointerMove:
			if d.mode != 0 {
				v := crop.Peek()
				dx, dy := int(math.Round(float64((ev.X-d.x)/scale))), int(math.Round(float64((ev.Y-d.y)/scale)))
				v.Rect = cropperDragRect(d.start, d.mode, dx, dy, size(), aspect)
				edit(v)
			}
		case ui.PointerRelease, ui.PointerCancel:
			d.mode = 0
		}
	})
}

// cropperHit says what a press grabs: corner, inside or nothing.
func cropperHit(r image.Rectangle, x, y, slop float32) int {
	corners := [4][2]int{{r.Min.X, r.Min.Y}, {r.Max.X, r.Min.Y}, {r.Min.X, r.Max.Y}, {r.Max.X, r.Max.Y}}
	for i, c := range corners {
		if core.Abs32(x-float32(c[0])) <= slop && core.Abs32(y-float32(c[1])) <= slop {
			return 2 + i
		}
	}
	if x >= float32(r.Min.X) && x <= float32(r.Max.X) && y >= float32(r.Min.Y) && y <= float32(r.Max.Y) {
		return 1
	}
	return 0
}
