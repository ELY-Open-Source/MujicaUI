package media

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LightboxOptions configure a Lightbox.
type LightboxOptions struct {
	// OnChange runs as the user moves to the picture at index.
	OnChange func(index int)
	// OnClose runs as the user closes the lightbox.
	OnClose func()
}

// Lightbox fills the window with images[index] while open.
func Lightbox[V ui.ListValue[data.ViewerImage]](open *ui.Signal[bool], index *ui.Signal[int], images V, opts LightboxOptions) {
	const outside = "mujica: Lightbox index out of range"
	need(open, "mujica: Lightbox requires non-nil value signal")
	need(index, "mujica: Lightbox requires non-nil value signal")
	need(images, outside)
	read := core.List[data.ViewerImage](images)
	all := checked(read, func(list []data.ViewerImage) {
		for _, im := range list {
			data.ViewerSize(im.Source)
		}
		core.Unique(list, func(im data.ViewerImage) string { return im.ID }, "mujica: Lightbox")
	})
	// shown drives the dialog, so that a close by the user is told from the app's own.
	shown := ui.NewSignal(open.Peek())
	ui.Watch(open.Get, func(on, _ bool) { shown.Set(on) })
	ui.Watch(shown.Get, func(on, _ bool) {
		if on || !open.Peek() {
			return
		}
		slog.Debug("mujica: lightbox close")
		open.Set(false)
		if opts.OnClose != nil {
			opts.OnClose()
		}
	})
	ui.Effect(func() {
		if open.Get() {
			if n := len(all.Get()); n == 0 || index.Get() < 0 || index.Get() >= n {
				panic(outside)
			}
		}
	})
	c, u := ui.Current(), core.Density().Unit()
	window := c.Size()
	light := s.Hex("#F2EBDD")
	core.OverlaySite(shown)
	ui.DialogBase(shown, func(back, panel ui.Element) {
		held := true
		position := core.Msg("lightbox.position")
		goTo := func(i int) {
			if i < 0 || i >= len(all.Peek()) || i == index.Peek() {
				return
			}
			index.Set(i)
			c.Announce(fmt.Sprintf(position, i+1, len(all.Peek())))
			slog.Debug("mujica: lightbox image", "index", i)
			if opts.OnChange != nil {
				opts.OnChange(i)
			}
		}
		back.Style(s.Background(s.RGBA(0, 0, 0, 0.92)))
		panel.Label(core.Msg("lightbox.title")).OnKey(func(ev ui.KeyEvent) bool {
			// A key held since before the lightbox opened is not meant for it.
			held = held && ev.Repeat
			if held {
				return true
			}
			if ev.Mods != 0 {
				return false
			}
			i, ok := chartCursor(ev.Key, index.Peek(), len(all.Peek()))
			if ok {
				goTo(i)
			}
			return ok
		})
		panel.Style(s.Width(func() float32 { return window.Get().Width }), s.Height(func() float32 { return window.Get().Height }),
			s.Padding(u*4), s.Gap(u*3), s.TextColor(light), s.LineHeight(theme.LineHeight), s.Enter(s.Opacity(0)),
			core.Motion(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: theme.PopupDuration, Ease: ui.EaseOut}}))
		// The picture at index, or the last one while the index is being changed.
		var last data.ViewerImage
		img := func() data.ViewerImage {
			if list, i := all.Get(), index.Get(); i >= 0 && i < len(list) {
				last = list[i]
			}
			return last
		}
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf(position, index.Get()+1, len(all.Get())) }).Style(s.FontFeatures("tnum"), s.Grow(1))
			lightboxButton("x", "lightbox.close", func() { shown.Set(false) })
		})
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Gap(u*3), s.Align(s.Center)).Children(func() {
			lightboxButton("chevron-left", "lightbox.previous", func() { goTo(index.Peek() - 1) }).
				Disabled(func() bool { return index.Get() == 0 })
			ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Image(func() ui.ImageSource { return img().Source }).Fit(ui.Contain).
					Style(s.Size(s.Fill, s.Fill)).Label(func() string { return img().Alt })
			})
			lightboxButton("chevron-right", "lightbox.next", func() { goTo(index.Peek() + 1) }).
				Disabled(func() bool { return index.Get() == len(all.Get())-1 })
		})
		alt := func() string { return img().Alt }
		ui.Show(func() bool { return alt() != "" }, func() {
			ui.Text(alt).Style(s.TextAlign(s.Center), s.Width(s.Fill), s.MaxLines(3))
		})
	})
}

// lightboxButton is a 40 DIP icon button on the backdrop.
func lightboxButton(icon, key string, onClick func()) ui.Element {
	light := s.Hex("#F2EBDD")
	b := core.IconAction(icons.Must(icon), core.Msg(key), onClick).FocusRing(false)
	b.Style(s.Size(40, 40), s.TextColor(light), s.Hover(s.Background(s.RGBA(255, 255, 255, 0.12)), s.TextColor(s.Hex("#FFFFFF"))))
	// The theme's focus color is too dark on the backdrop.
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if b.FocusVisible() {
			out := float32(theme.FocusGap + theme.FocusWidth)
			p.Border(ui.Rect{X: r.X - out, Y: r.Y - out, W: r.W + 2*out, H: r.H + 2*out}, light, theme.FocusWidth, theme.ControlRadius+out)
		}
	})
	return b
}
