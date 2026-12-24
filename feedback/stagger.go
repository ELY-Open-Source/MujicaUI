package feedback

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// StaggerOptions configure a Stagger.
type StaggerOptions struct {
	// Interval between items; zero means 60 ms.
	Interval time.Duration
	// Duration of each item's entry; zero means PopupDuration.
	Duration time.Duration
	// Horizontal lays items in a row.
	Horizontal bool
}

// Stagger builds the items entering one after another, once.
func Stagger[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, opts StaggerOptions, item func(item T)) ui.Element {
	if opts.Interval < 0 || opts.Duration < 0 {
		panic("mujica: Stagger needs non-negative n, Interval and Duration")
	}
	if key == nil || item == nil {
		panic("mujica: Stagger requires non-nil key and item")
	}
	every, d := opts.Interval, opts.Duration
	if every == 0 {
		every = 60 * time.Millisecond
	}
	if d == 0 {
		d = theme.PopupDuration
	}
	read := core.List[T](items)
	all := func() []T {
		list := read()
		core.Unique(list, key, "mujica: Stagger")
		return list
	}
	box := ui.Column().Style(s.Align(s.Stretch))
	if opts.Horizontal {
		box.Style(s.Direction(s.Horizontal), s.Align(s.Start))
	}
	from := s.Y(8)
	if opts.Horizontal {
		from = s.X(8)
	}
	move := s.Of(s.Enter(from, s.Opacity(0)),
		core.Motion(&ui.Transition{Pose: true, Opacity: true, Animation: ui.Animation{Duration: d}}))
	c := ui.Current()
	born := c.Now()
	upto := ui.NewSignal(0)
	done := false
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	var step func()
	step = func() {
		stop()
		n := len(ui.Untrack(all))
		if n == 0 {
			return
		}
		next := n
		if !done && !c.Preferences().ReduceMotion {
			next = min(n, 1+int(c.Now().Sub(born)/every))
		}
		upto.Set(next)
		if next < n {
			stop = c.After(born.Add(time.Duration(next)*every).Sub(c.Now()), step)
		} else if !done {
			done = true
			slog.Debug("mujica: stagger done", "items", n)
		}
	}
	follow(items, func() int { return len(all()) }, func(int, int) { step() })
	seen := func() []T {
		list := all()
		if n := upto.Get(); n < len(list) && !done {
			return list[:n]
		}
		return list
	}
	return box.Children(func() {
		ui.For(seen, key, func(it T) {
			ui.Column().Style(s.Align(s.Stretch), move).Children(func() { item(it) })
		})
	})
}
