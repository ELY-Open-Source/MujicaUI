package chart

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CandleCountdownOptions configure a CandleCountdown.
type CandleCountdownOptions struct {
	// Location defaults to UTC.
	Location *time.Location
	// Now freezes the clock; zero uses the frame time.
	Now time.Time
}

// CandleCountdown displays closing time and schedules updates; interval follows.
func CandleCountdown[V ui.StringValue](interval V, opts CandleCountdownOptions) ui.Element {
	loc := opts.Location
	if loc == nil {
		loc = time.UTC
	}
	c := ui.Current()
	period := core.Str(interval)
	tick := ui.NewSignal(0)
	left := func() time.Duration {
		tick.Get()
		now := opts.Now
		if now.IsZero() {
			now = c.Now()
		}
		return Interval(period()).Close(now, loc).Sub(now)
	}
	if opts.Now.IsZero() {
		// The next whole second, so the text never skips one.
		ui.Effect(func() {
			d := left()
			stop := c.After(d-d.Truncate(time.Second)+time.Millisecond, func() { tick.Set(tick.Peek() + 1) })
			ui.OnCleanup(stop)
		})
	}
	k := core.Tokens()
	text := func() string { return candleCountdownText(left()) }
	e := ui.Row().Style(s.Gap(core.Density().Unit()), s.Align(s.Center)).Role(ui.RoleText).
		Label(func() string { return fmt.Sprintf(core.Msg("candle_countdown.label"), period(), text()) })
	return e.Children(func() {
		ui.Text(period).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		ui.Text(text).Style(s.FontFeatures("tnum"), s.FontWeight(500), s.TextColor(k.Text), s.SingleLine(true))
	})
}

// candleCountdownText writes d as 59:58, 3:59:58 or 2d 03:59:58.
func candleCountdownText(d time.Duration) string {
	s := int(d.Seconds())
	days, h, m, sec := s/86400, s/3600%24, s/60%60, s%60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %02d:%02d:%02d", days, h, m, sec)
	case h > 0:
		return fmt.Sprintf("%d:%02d:%02d", h, m, sec)
	}
	return fmt.Sprintf("%02d:%02d", m, sec)
}
