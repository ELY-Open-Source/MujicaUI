package project

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// projectClock follows fixed, else the window's clock; look runs tick and waits delay, zero for never.
func projectClock(fixed func() time.Time, delay func(now time.Time) time.Duration, tick func(now time.Time)) (now *ui.Signal[time.Time], current func() time.Time, look func()) {
	c := ui.Current()
	given := func() time.Time {
		if fixed == nil {
			return time.Time{}
		}
		return fixed()
	}
	read := func() time.Time {
		if t := given(); !t.IsZero() {
			return t
		}
		return c.Now()
	}
	now = ui.NewSignal(read())
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	look = func() {
		stop()
		stop = func() {}
		at := read()
		now.Set(at)
		if tick != nil {
			tick(at)
		}
		if wait := delay(at); wait > 0 && given().IsZero() {
			stop = c.After(wait, look)
		}
	}
	ui.Watch(ui.NewMemo(given).Get, func(time.Time, time.Time) { look() })
	c.Post(look)
	return now, read, look
}
