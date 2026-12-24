package chat

import (
	"fmt"
	"log/slog"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ErrorMessageOptions configure an ErrorMessage.
type ErrorMessageOptions struct {
	// Title sums the failure up; empty uses the built-in "Something went wrong".
	Title string
	// RetryAt is when a rate limit lifts; until then retry waits with a countdown.
	RetryAt func() time.Time
}

// ErrorMessage shows a failed reply with the original error text, selectable, and retry.
func ErrorMessage[S ui.StringValue](text S, onRetry func(), opts ErrorMessageOptions) ui.Element {
	if core.IsNil(text) {
		panic("mujica: ErrorMessage requires non-nil text")
	}
	read := core.Str(text)
	body := ui.NewMemo(func() string {
		t := read()
		if t == "" {
			panic("mujica: ErrorMessage needs the error text")
		}
		return t
	})
	title := opts.Title
	if title == "" {
		title = core.Msg("error_message.title")
	}
	if onRetry == nil {
		panic(fmt.Sprintf("mujica: ErrorMessage %q requires non-nil onRetry", title))
	}
	c, k := ui.Current(), core.Tokens()
	u := core.Density().Unit()
	// wait is the whole seconds left of the limit.
	wait := ui.NewSignal(0)
	var until time.Time
	var stop func()
	halt := func() {
		if stop != nil {
			stop()
			stop = nil
		}
	}
	var tick func()
	tick = func() {
		halt()
		left := until.Sub(c.Now())
		if left <= 0 {
			wait.Set(0)
			return
		}
		secs := int(math.Ceil(left.Seconds()))
		wait.Set(secs)
		// Wake when the shown second changes.
		stop = c.After(left-time.Duration(secs-1)*time.Second, tick)
	}
	ui.OnCleanup(halt)
	if opts.RetryAt != nil {
		until = ui.Untrack(opts.RetryAt)
		if left := until.Sub(c.Now()); left > 0 {
			wait = ui.NewSignal(int(math.Ceil(left.Seconds())))
			stop = c.After(left-time.Duration(wait.Peek()-1)*time.Second, tick)
		}
		ui.Watch(opts.RetryAt, func(next, _ time.Time) {
			until = next
			tick()
		})
	}
	waiting := func() bool { return wait.Get() > 0 }
	root := ui.Column().Style(s.Gap(u*2), s.Padding(u*3, u*4), s.MaxWidth(560), s.Radius(theme.CardRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Danger)).Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Icon(icons.Must("circle-alert")).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(k.Danger))
			ui.Text(title).Style(s.FontWeight(600), s.TextColor(k.Danger))
		})
		ui.Text(body).Selectable().Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.Text))
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Children(func() {
			label := func() string {
				if n := wait.Get(); n > 0 {
					return fmt.Sprintf(core.Msg("error_message.wait"), n)
				}
				return core.Msg("error_message.retry")
			}
			input.Button(label, func() {
				slog.Debug("mujica: error_message retry")
				onRetry()
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }, Icon: func() *ui.SVG { return icons.Must("refresh-cw") }}).
				Disabled(waiting)
			ui.Show(waiting, func() {
				ui.Text(core.Msg("error_message.limited")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
			})
		})
	})
}
