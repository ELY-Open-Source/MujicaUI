package data

import (
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ViewerImage is one picture of an ImageViewer.
type ViewerImage struct {
	// ID identifies the picture; required, unique.
	ID string
	// Source is a *ui.Bitmap or *ui.SVG; required.
	Source ui.ImageSource
	// Alt describes the picture for assistive technology and the caption.
	Alt string
}

// Zoom limits, as multiples of the fitted size.
const (
	viewerMinZoom  = 0.25
	viewerMaxZoom  = 8
	viewerZoomStep = 1.25
	viewerPanStep  = 48
)

// ImageViewerOptions configure an ImageViewer.
type ImageViewerOptions struct {
	// OnChange runs as the user moves to the picture at index.
	OnChange func(index int)
	// OnClose runs as the user closes the viewer; setting open again keeps it.
	OnClose func()
}

// viewerPose is how the picture shows: its zoom, and how far it is moved from the middle.
type viewerPose struct{ zoom, x, y float32 }

// imageViewer is one opening of an ImageViewer.
type imageViewer struct {
	c        *ui.Context
	index    *ui.Signal[int]
	all      *ui.Memo[[]ViewerImage]
	pose     *ui.Signal[viewerPose]
	stage    ui.Element
	buttons  []viewerButton
	position string
	onChange func(index int)
}

// viewerButton is a button and when it is off.
type viewerButton struct {
	ui.Element
	off func() bool
}

// ImageViewer shows the image at index over the window while open, with zoom, pan and switching.
func ImageViewer[V ui.ListValue[ViewerImage]](open *ui.Signal[bool], index *ui.Signal[int], images V, opts ImageViewerOptions) {
	need(open, "ImageViewer", "open signal")
	if index == nil {
		panic("mujica: ImageViewer requires non-nil value signal")
	}
	all := itemsOf[ViewerImage](images, func(img ViewerImage) string { return img.ID }, "ImageViewer")
	c, k, u := ui.Current(), core.Tokens(), core.Density().Unit()
	window, shown := c.Size(), viewerShown(open, opts.OnClose)
	core.OverlaySite(shown)
	ui.DialogBase(shown, func(back, panel ui.Element) {
		v := &imageViewer{c: c, index: index, all: all, pose: ui.NewSignal(viewerPose{zoom: 1}), position: core.Msg("image_viewer.position"), onChange: opts.OnChange}
		back.Style(s.Background(s.RGBA(0, 0, 0, 0.55)))
		panel.Style(s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.PopupRadius), s.LineHeight(theme.LineHeight),
			s.Width(func() float32 { return window.Get().Width - u*12 }), s.Height(func() float32 { return window.Get().Height - u*12 }),
			s.Padding(u*3), s.Gap(u*3)).Label(core.Msg("image_viewer.title")).OnKey(v.keys())
		ui.Watch(index.Get, func(_, _ int) { v.pose.Set(viewerPose{zoom: 1}) })
		v.tools(func() { shown.Set(false) })
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Gap(u*2)).Children(func() {
			v.button("chevron-left", "image_viewer.prev", func() { v.goTo(index.Peek() - 1) }, func() bool { return index.Get() == 0 })
			v.picture()
			v.button("chevron-right", "image_viewer.next", func() { v.goTo(index.Peek() + 1) }, func() bool { return index.Get() == len(all.Get())-1 })
		})
		alt := func() string { return v.image().Alt }
		ui.Show(func() bool { return alt() != "" }, func() {
			ui.Text(alt).Style(s.TextColor(k.TextMuted), s.TextAlign(s.Center), s.Width(s.Fill))
		})
	})
}

// viewerShown drives the dialog for open, telling a close by the user from the app's own.
func viewerShown(open *ui.Signal[bool], onClose func()) *ui.Signal[bool] {
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		slog.Debug("mujica: image_viewer close")
		open.Set(false)
		if onClose != nil {
			onClose()
		}
		// The caller refuses by setting open again.
		shown.Set(open.Peek())
	})
	return shown
}

// image follows and returns the picture shown.
func (v *imageViewer) image() ViewerImage {
	i, all := v.index.Get(), v.all.Get()
	if i < 0 || i >= len(all) {
		panic("mujica: ImageViewer index out of range")
	}
	return all[i]
}

func (v *imageViewer) goTo(i int) {
	n := len(v.all.Peek())
	if i < 0 || i >= n || i == v.index.Peek() {
		return
	}
	v.index.Set(i)
	v.keepFocus()
	v.c.Announce(fmt.Sprintf(v.position, i+1, n))
	slog.Debug("mujica: image_viewer image", "index", i)
	if v.onChange != nil {
		v.onChange(i)
	}
}

func (v *imageViewer) button(icon, label string, onClick func(), off func() bool) {
	b := iconButton(icon, core.Msg(label), onClick).Disabled(off)
	v.buttons = append(v.buttons, viewerButton{b, off})
}

// keepFocus gives the focus of a button about to turn off, which would drop it, to the stage.
func (v *imageViewer) keepFocus() {
	for _, b := range v.buttons {
		if b.Focused() && ui.Untrack(b.off) {
			v.stage.Focus()
		}
	}
}

// tools is the position, the zoom buttons and the close button.
func (v *imageViewer) tools(shut func()) {
	k, u := core.Tokens(), core.Density().Unit()
	ui.Row().Style(s.Gap(u), s.NoShrink(true)).Children(func() {
		ui.Text(func() string { v.image(); return fmt.Sprintf(v.position, v.index.Get()+1, len(v.all.Get())) }).Style(s.TextColor(k.TextMuted), s.Grow(1))
		v.button("zoom-out", "image_viewer.zoomOut", func() { v.zoom(1 / viewerZoomStep) }, func() bool { return v.pose.Get().zoom <= viewerMinZoom })
		ui.Text(func() string { return fmt.Sprintf("%d%%", int(math.Round(float64(v.pose.Get().zoom*100)))) }).
			Style(s.Width(48), s.TextAlign(s.Center), s.SingleLine(true))
		v.button("zoom-in", "image_viewer.zoomIn", func() { v.zoom(viewerZoomStep) }, func() bool { return v.pose.Get().zoom >= viewerMaxZoom })
		v.button("maximize", "image_viewer.fit", func() { v.show(viewerPose{zoom: 1}) }, func() bool { return v.pose.Get() == viewerPose{zoom: 1} })
		iconButton("x", core.Msg("image_viewer.close"), shut)
	})
}

// picture is the stage: it draws the picture, which the pointer drags and the wheel zooms.
func (v *imageViewer) picture() {
	k := core.Tokens()
	var from ui.Point
	drag := false
	v.stage = ui.Box().Focusable().AutoFocus().Role(ui.RoleImage).Label(func() string { return v.image().Alt }).
		Style(s.Grow(1), s.AlignSelf(s.Stretch), s.MinWidth(0), s.Overflow(s.Clip), s.Radius(theme.ControlRadius), s.Background(k.Background), s.Cursor(s.CursorGrab)).
		OnPointer(func(e ui.PointerEvent) {
			switch e.Kind {
			case ui.PointerPress:
				drag, from = e.Button == 0, e.Window
			case ui.PointerMove:
				if drag {
					v.pan(e.Window.X-from.X, e.Window.Y-from.Y)
					from = e.Window
				}
			default:
				drag = false
			}
		}).
		OnScroll(func(e ui.ScrollEvent) bool {
			switch {
			case e.DY < 0:
				v.zoom(viewerZoomStep)
			case e.DY > 0:
				v.zoom(1 / viewerZoomStep)
			default:
				return false
			}
			return true
		})
	v.stage.Draw(func(p *ui.Painter, r ui.Rect) {
		img, pose := ui.Untrack(v.image), v.pose.Peek()
		dw, dh, mx, my := viewerPlace(img, pose.zoom, r)
		ox, oy := min(mx, max(-mx, pose.x)), min(my, max(-my, pose.y))
		p.Clip(r, theme.ControlRadius, func() {
			p.Image(img.Source, ui.Rect{X: r.X + (r.W-dw)/2 + ox, Y: r.Y + (r.H-dh)/2 + oy, W: dw, H: dh}, ui.FillBox)
		})
	})
	ui.Effect(func() {
		v.image()
		v.pose.Get()
		v.stage.Repaint()
	})
}

// viewerPlace is the size img is drawn at in r, and how far it may move: not past its edges.
func viewerPlace(img ViewerImage, zoom float32, r ui.Rect) (dw, dh, mx, my float32) {
	iw, ih := ViewerSize(img.Source)
	fit := min(r.W/iw, r.H/ih)
	dw, dh = iw*fit*zoom, ih*fit*zoom
	return dw, dh, max(0, (dw-r.W)/2), max(0, (dh-r.H)/2)
}

// show sets the pose, the picture kept within its edges.
func (v *imageViewer) show(p viewerPose) {
	if b := v.stage.Bounds(); b.W > 0 {
		_, _, mx, my := viewerPlace(ui.Untrack(v.image), p.zoom, b)
		p.x, p.y = min(mx, max(-mx, p.x)), min(my, max(-my, p.y))
	}
	v.pose.Set(p)
	v.keepFocus()
}

func (v *imageViewer) zoom(by float32) {
	p := v.pose.Peek()
	p.zoom = max(viewerMinZoom, min(viewerMaxZoom, p.zoom*by))
	v.show(p)
}

func (v *imageViewer) pan(dx, dy float32) {
	p := v.pose.Peek()
	p.x, p.y = p.x+dx, p.y+dy
	v.show(p)
}

// keys, anywhere in the panel, zooms with + - 0, switches with Left and Right, and pans with Shift+arrows.
func (v *imageViewer) keys() func(ui.KeyEvent) bool {
	held := true
	return func(e ui.KeyEvent) bool {
		// A key held since before the viewer opened is not meant for it.
		held = held && e.Repeat
		if held {
			return true
		}
		type press struct {
			mods ui.Modifiers
			key  ui.Key
		}
		switch (press{e.Mods, e.Key}) {
		case press{0, ui.KeyEqual}, press{ui.Shift, ui.KeyEqual}:
			v.zoom(viewerZoomStep)
		case press{0, ui.KeyMinus}:
			v.zoom(1 / viewerZoomStep)
		case press{0, ui.Key0}:
			v.show(viewerPose{zoom: 1})
		case press{0, ui.KeyLeft}:
			v.goTo(v.index.Peek() - 1)
		case press{0, ui.KeyRight}:
			v.goTo(v.index.Peek() + 1)
		case press{ui.Shift, ui.KeyLeft}:
			v.pan(viewerPanStep, 0)
		case press{ui.Shift, ui.KeyRight}:
			v.pan(-viewerPanStep, 0)
		case press{ui.Shift, ui.KeyUp}:
			v.pan(0, viewerPanStep)
		case press{ui.Shift, ui.KeyDown}:
			v.pan(0, -viewerPanStep)
		default:
			return false
		}
		return true
	}
}

// ViewerSize returns a picture's own size in DIPs.
func ViewerSize(src ui.ImageSource) (float32, float32) {
	var w, h float32
	switch s := src.(type) {
	case *ui.Bitmap:
		iw, ih := s.Size()
		w, h = float32(iw), float32(ih)
	case *ui.SVG:
		w, h = s.Size()
	default:
		panic(fmt.Sprintf("mujica: ImageViewer source %T is not a *ui.Bitmap or *ui.SVG", src))
	}
	if w <= 0 || h <= 0 {
		panic("mujica: ImageViewer source without a size")
	}
	return w, h
}
