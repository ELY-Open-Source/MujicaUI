package media

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ImageThumbnailOptions configure an ImageThumbnail.
type ImageThumbnailOptions struct {
	// Width is the thumbnail's width; zero means 96.
	Width float32
	// Aspect is width over height, cropped; zero is 1.
	Aspect float32
	// Selected follows; nil is not selected.
	Selected func() bool
	// Loading and Err follow and show the load state at one size.
	Loading func() bool
	Err     func() error
	// Alt names the picture; required.
	Alt string
	// OnClick runs as the thumbnail is activated.
	OnClick func()
}

// ImageThumbnail is a cropped picture that can be activated.
func ImageThumbnail(src ui.ImageSource, opts ImageThumbnailOptions) ui.Element {
	if opts.Width < 0 || opts.Aspect < 0 {
		panic("mujica: ImageThumbnail needs Width and Aspect >= 0")
	}
	if opts.Alt == "" {
		panic("mujica: ImageThumbnail needs Alt")
	}
	w, aspect := opts.Width, opts.Aspect
	if w == 0 {
		w = 96
	}
	if aspect == 0 {
		aspect = 1
	}
	k := core.Tokens()
	h := w / aspect
	selected, loading, failed := opt(opts.Selected), opt(opts.Loading), opt(opts.Err)
	text := func() string {
		if err := failed(); err != nil {
			return err.Error()
		}
		return ""
	}
	b := ui.ButtonBase().Label(opts.Alt).Selected(selected).Description(text).Tooltip(text).OnClick(func() {
		slog.Debug("mujica: image_thumbnail click", "alt", opts.Alt)
		if opts.OnClick != nil {
			opts.OnClick()
		}
	})
	b.Style(s.Size(s.Length(w), s.Length(h)), s.Radius(theme.ControlRadius), s.Overflow(s.Clip), s.Background(k.SurfaceHover), s.Checked(s.Background(k.SurfaceHover)), s.Dynamic(func() s.Attr {
		if selected() {
			return s.Of(s.BorderWidth(2), s.BorderColor(k.AccentText))
		}
		return s.Of(s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Hover(s.BorderColor(k.ControlBorder)))
	}), core.ColorFade)
	failure, busy := core.Msg("image_thumbnail.failed"), core.Msg("image_thumbnail.loading")
	state := func() int {
		switch {
		case failed() != nil:
			return 1
		case loading():
			return 2
		case src == nil:
			return 3
		}
		return 0
	}
	return b.Children(func() {
		ui.DynamicOn(state, func(kind int) {
			switch kind {
			case 1:
				ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Icon(icons.Must("circle-alert")).Style(s.Size(20, 20), s.TextColor(k.Danger))
					if h >= 64 {
						ui.Text(failure).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.Danger), s.SingleLine(true))
					}
				})
			case 2:
				core.Spinner(core.SpinnerOptions{Size: min(20, h/2), Label: func() string { return busy }})
			case 3:
				ui.Icon(icons.Must("image")).Style(s.Size(20, 20), s.TextColor(k.TextMuted))
			default:
				ui.Image(func() ui.ImageSource { return src }).Fit(ui.Cover).Style(s.Size(s.Length(w), s.Length(h)))
			}
		})
		ui.Show(selected, func() {
			// A diamond mark, so selection never rests on color alone.
			mark := ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Top(4), s.Right(4), s.Size(14, 14))
			mark.Draw(func(p *ui.Painter, r ui.Rect) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				p.FillPath(internal.Diamond(cx, cy, 14), k.Surface)
				p.FillPath(internal.Diamond(cx, cy, 10), k.AccentText)
			})
		})
	})
}
