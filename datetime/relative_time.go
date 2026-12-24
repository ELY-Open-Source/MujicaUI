package datetime

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// RelativeTimeOptions configure a RelativeTime.
type RelativeTimeOptions struct {
	// Location is the tooltip's zone; required.
	Location *time.Location
	// Now follows and stops the updates; nil is the window's clock.
	Now    func() time.Time
	Hour12 bool
}

// RelativeTime shows t, which follows, as "3 minutes ago", refreshing while shown.
func RelativeTime(t func() time.Time, opts RelativeTimeOptions) ui.Element {
	loc := eventLocation("RelativeTime", opts.Location)
	if t == nil {
		panic("mujica: RelativeTime requires non-nil t")
	}
	now := tickingClock(opts.Now, t, func(at time.Time) time.Duration { return relativeTimeNext(at.Sub(t())) })
	text := func() string { return RelativeTimeText(now().Sub(t())) }
	exact := func() string { return runText(t().In(loc), opts.Hour12) }
	return ui.Text(text).Label(func() string { return text() + ", " + exact() }).Tooltip(exact).Style(s.FontFeatures("tnum"))
}

// runText words a wall time as its date, clock and zone.
func runText(w time.Time, hour12 bool) string {
	return core.DateOf(w).String() + " " + timeText(TimeOfDay{w.Hour(), w.Minute(), 0}, timeConfig{hour12: hour12}) + " " + w.Format("MST")
}

// RelativeTimeText words d ago (positive) or ahead (negative).
func RelativeTimeText(d time.Duration) string {
	past := d >= 0
	if !past {
		d = -d
	}
	var key string
	var n int
	switch {
	case d < 45*time.Second:
		return core.Msg("relative_time.now")
	case d < 45*time.Minute:
		key, n = "minutes", max(1, int(d/time.Minute))
	case d < 22*time.Hour:
		key, n = "hours", max(1, int(d/time.Hour))
	case d < 26*24*time.Hour:
		key, n = "days", max(1, int(d/(24*time.Hour)))
	case d < 320*24*time.Hour:
		key, n = "months", max(1, int(d/(30*24*time.Hour)))
	default:
		key, n = "years", max(1, int(d/(365*24*time.Hour)))
	}
	unit := core.CalendarCount("relative_time."+key, n)
	if past {
		return fmt.Sprintf(core.Msg("relative_time.ago"), unit)
	}
	return fmt.Sprintf(core.Msg("relative_time.in"), unit)
}

// relativeTimeNext is how long until the wording may change.
func relativeTimeNext(d time.Duration) time.Duration {
	if d < 0 {
		d = -d
	}
	step := time.Hour
	switch {
	case d < 2*time.Minute:
		step = time.Second
	case d < 2*time.Hour:
		step = time.Minute
	}
	return step - d%step
}
