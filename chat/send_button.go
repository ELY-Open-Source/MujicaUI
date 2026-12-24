package chat

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SendButtonOptions configure a SendButton.
type SendButtonOptions struct {
	// Streaming selects Stop while the caller generates a reply.
	Streaming func() bool
	// Disabled blocks sending; Stop remains available.
	Disabled func() bool
	// Shortcut supplies tooltip text; empty hides the hint.
	Shortcut string
	// OnStop asks to cancel the generation.
	OnStop func()
}

// SendButton sends the prompt, or stops the reply while streaming.
func SendButton(onSend func(), opts SendButtonOptions) ui.Element {
	if onSend == nil {
		panic("mujica: SendButton requires non-nil onSend")
	}
	k := core.Tokens()
	h := core.Density().ControlHeight()
	streaming := func() bool { return opts.Streaming != nil && opts.Streaming() }
	label := func() string {
		if streaming() {
			return core.Msg("send_button.stop")
		}
		return core.Msg("send_button.send")
	}
	tip := func() string {
		if opts.Shortcut != "" && !streaming() {
			return label() + " (" + opts.Shortcut + ")"
		}
		return label()
	}
	return ui.Row().Style(s.NoShrink(true)).Children(func() {
		b := ui.ButtonBase().Style(s.Width(h), s.Height(h), s.Align(s.Center), s.Justify(s.Center), s.Radius(h/2), core.ColorFade,
			s.Background(k.Accent), s.TextColor(k.OnAccent), s.Hover(s.Background(k.AccentHover)), s.Pressed(s.Background(k.AccentPressed)),
			s.When(streaming, s.Background(k.Surface), s.TextColor(k.Text), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder),
				s.Hover(s.Background(k.SurfaceHover)), s.Pressed(s.Background(k.SurfaceHover)))).Label(label).Tooltip(tip)
		if opts.Disabled != nil {
			b.Disabled(func() bool { return opts.Disabled() && !streaming() })
		}
		b.OnClick(func() {
			stop := streaming()
			slog.Debug("mujica: send_button press", "stop", stop)
			switch {
			case !stop:
				onSend()
			case opts.OnStop != nil:
				opts.OnStop()
			}
		})
		b.Children(func() {
			ui.Icon(func() *ui.SVG {
				if streaming() {
					return icons.Must("square")
				}
				return icons.Must("arrow-up")
			}).Style(s.Size(16, 16))
		})
	})
}
