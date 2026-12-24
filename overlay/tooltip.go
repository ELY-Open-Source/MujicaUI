package overlay

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TooltipOptions configure a Tooltip.
type TooltipOptions struct {
	// Delay is how long hover or focus rests before the tip shows: 500 ms when zero.
	Delay time.Duration
}

const tooltipMaxWidth = 240

// Tooltip shows a non-interactive tip by anchor after hover or keyboard focus rests on it for Delay, and returns anchor, which cannot be a Text.
func Tooltip[T ui.StringValue](anchor ui.Element, text T, opts TooltipOptions) ui.Element {
	if !anchor.Valid() {
		panic("mujica: Tooltip needs an anchor")
	}
	if opts.Delay < 0 {
		panic("mujica: Tooltip Delay is negative")
	}
	delay := opts.Delay
	if delay == 0 {
		delay = 500 * time.Millisecond
	}
	tip := core.Str(text)
	anchor.Description(tip)
	over, later, shown := hovering(anchor), newTimer(), ui.NewSignal(false)
	ui.Watch(func() bool { return over() || anchor.FocusVisible() }, func(hot, _ bool) {
		later.stop()
		shown.Set(false)
		if hot {
			later.start(delay, func() { shown.Set(true) })
		}
	})
	u, k := core.Density().Unit(), core.Tokens()
	padX, padY := u*2.5, u*1.5
	ui.Show(func() bool { return shown.Get() && tip() != "" }, func() {
		ui.AttachTo(anchor, ui.Placement{Align: s.Center, Offset: 6}, func(panel ui.Element) {
			panel.Role(ui.RoleTooltip).IgnoreInput(true).OverlayShortcut(0, ui.KeyEscape, func() {
				slog.Debug("mujica: tooltip dismiss")
				shown.Set(false)
			})
			panel.Style(s.MaxWidth(tooltipMaxWidth+2*(padX+theme.BorderWidth)), s.Padding(padY, padX), s.Radius(theme.ControlRadius),
				s.Background(k.Text), s.TextColor(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Text), s.LineHeight(theme.LineHeight))
			ui.Text(tip).Style(s.FontSize(core.FontSize(theme.CaptionSize + 1)))
		})
	})
	return anchor
}

// hovering tells whether the pointer is on el without its OnHover, which its maker owns: a probe in el takes a width then.
func hovering(el ui.Element) func() bool {
	var probe ui.Element
	el.Group().Children(func() {
		probe = ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Size(0, 0), s.GroupHover(s.Width(1))).PassThrough(true).Role(ui.RoleNone)
	})
	ui.OnCleanup(probe.Remove)
	size := probe.Size()
	return func() bool { return size.Get().Width > 0 }
}

// timer runs one func later, until its component goes.
type timer struct {
	c      *ui.Context
	cancel func()
}

func newTimer() *timer {
	t := &timer{c: ui.Current()}
	ui.OnCleanup(t.stop)
	return t
}

func (t *timer) start(d time.Duration, fn func()) {
	t.stop()
	t.cancel = t.c.After(d, fn)
}

func (t *timer) stop() {
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
}
