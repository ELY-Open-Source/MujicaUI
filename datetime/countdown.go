package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CountdownFormat chooses how the time left reads.
type CountdownFormat int

const (
	// CountdownClock reads 01:02:03, with days as "2d" first.
	CountdownClock CountdownFormat = iota
	// CountdownWords reads "1 h 2 min 3 s".
	CountdownWords
)

// CountdownOptions configure a Countdown.
type CountdownOptions struct {
	// Format follows; nil is CountdownClock.
	Format func() CountdownFormat
	// Now follows and stops the ticking; nil is the window's clock.
	Now   func() time.Time
	Label string
	// OnFinish runs as the time reaches zero, once per deadline.
	OnFinish func()
}

// Countdown shows the time left to deadline, which follows, ticking each second while shown.
func Countdown(deadline func() time.Time, opts CountdownOptions) ui.Element {
	if deadline == nil {
		panic(fmt.Sprintf("mujica: Countdown %q requires non-nil deadline", opts.Label))
	}
	c, k := ui.Current(), core.Tokens()
	now := tickingClock(opts.Now, deadline, func(at time.Time) time.Duration {
		left := deadline().Sub(at)
		if left > 0 && left%time.Second == 0 {
			return time.Second
		}
		return max(left%time.Second, 0)
	})
	// left counts a second begun as whole.
	left := func() time.Duration {
		v := max(deadline().Sub(now()), 0)
		return (v + time.Second - 1).Truncate(time.Second)
	}
	text := func() string {
		f := followed(opts.Format)()
		if f < CountdownClock || f > CountdownWords {
			panic(fmt.Sprintf("mujica: Countdown Format %d out of range", f))
		}
		return CountdownText(left(), f)
	}
	label := cmp.Or(opts.Label, core.Msg("countdown.label"))
	fired := ui.NewSignal(time.Time{})
	ui.Watch(func() bool { return !fired.Get().Equal(deadline()) && left() == 0 }, func(due, _ bool) {
		if !due {
			return
		}
		at := deadline()
		fired.Set(at)
		slog.Debug("mujica: countdown finished", "deadline", at)
		c.Announce(fmt.Sprintf(core.Msg("countdown.done"), label))
		if opts.OnFinish != nil {
			opts.OnFinish()
		}
	})
	return ui.Text(text).Label(func() string { return label + ", " + CountdownText(left(), CountdownWords) }).
		Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.H2Size)), s.TextColor(k.Text), s.FontFeatures("tnum"),
			s.When(func() bool { return left() == 0 }, s.TextColor(k.AccentText)))
}

// CountdownText formats a non-negative duration in whole seconds.
func CountdownText(d time.Duration, f CountdownFormat) string {
	s := int(d / time.Second)
	days, h, m, sec := s/86400, s%86400/3600, s%3600/60, s%60
	if f == CountdownClock {
		t := fmt.Sprintf("%02d:%02d:%02d", h, m, sec)
		if days > 0 {
			t = fmt.Sprintf(core.Msg("countdown.days_clock"), days) + " " + t
		}
		return t
	}
	out := ""
	for i, v := range []int{days, h, m, sec} {
		if v > 0 || i == 3 && out == "" {
			if out != "" {
				out += " "
			}
			out += fmt.Sprintf(core.Msg([]string{"countdown.d", "countdown.h", "countdown.m", "countdown.s"}[i]), v)
		}
	}
	return out
}
