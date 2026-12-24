package datetime

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
)

// CurrentTimeIndicatorOptions configure a CurrentTimeIndicator.
type CurrentTimeIndicatorOptions struct {
	// Location is the zone of the day shown; required.
	Location *time.Location
	// Day is the day the parent spans; zero means today.
	Day core.Date
	// Now overrides the clock; zero uses the window's clock.
	Now    time.Time
	Hour12 bool
}

// CurrentTimeIndicator rules the current time across its parent, and nothing on another day.
func CurrentTimeIndicator(opts CurrentTimeIndicatorOptions) ui.Element {
	loc := eventLocation("CurrentTimeIndicator", opts.Location)
	core.DatetimeCheckDate("CurrentTimeIndicator Day", opts.Day)
	return currentTimeLine(loc, opts.Day, calendarNow(opts.Now), opts.Hour12)
}

// currentTimeLine is the indicator of day, or of any day when zero, at now.
func currentTimeLine(loc *time.Location, day core.Date, now *ui.Signal[time.Time], hour12 bool) ui.Element {
	k, label := core.Tokens(), core.Msg("current_time_indicator.label")
	wall := func(t time.Time) TimeOfDay {
		at := t.In(loc)
		return TimeOfDay{at.Hour(), at.Minute(), 0}
	}
	cover := s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0))
	return ui.Box().Style(cover).PassThrough(true).Role(ui.RoleNone).Children(func() {
		ui.Show(func() bool { return day.IsZero() || core.DateOf(now.Get().In(loc)) == day }, func() {
			line := ui.Box().Style(cover).PassThrough(true).Role(ui.RoleStatus).Label(func() string {
				return fmt.Sprintf(label, timeText(wall(now.Get()), timeConfig{hour12: hour12}))
			})
			line.Draw(func(p *ui.Painter, r ui.Rect) {
				at := wall(now.Peek())
				snap := func(v float32) float32 {
					g := 4 * p.Scale()
					return float32(math.Round(float64(v*g))) / g
				}
				y := snap(r.Y + r.H*float32(at.Hour*60+at.Minute)/(24*60))
				p.Line(r.X, y, r.X+r.W, y, 2, k.Danger)
				p.FillPath(internal.Diamond(snap(r.X+4), y, 8), k.Danger)
			})
			ui.Effect(func() {
				now.Get()
				line.Repaint()
			})
		})
	})
}

// calendarNow is the time shown: fixed, or the window's clock, looked at again each minute.
func calendarNow(fixed time.Time) *ui.Signal[time.Time] {
	if !fixed.IsZero() {
		return ui.NewSignal(fixed)
	}
	c := ui.Current()
	now := ui.NewSignal(c.Now())
	var stop func()
	var wait func()
	wait = func() {
		t := c.Now()
		stop = c.After(t.Truncate(time.Minute).Add(time.Minute).Sub(t), func() {
			now.Set(c.Now())
			wait()
		})
	}
	wait()
	ui.OnCleanup(func() { stop() })
	return now
}
