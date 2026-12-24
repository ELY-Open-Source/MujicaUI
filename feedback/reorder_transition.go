package feedback

import (
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ReorderTransitionOptions configure a ReorderTransition.
type ReorderTransitionOptions struct {
	// Duration of a move; zero means StateDuration.
	Duration time.Duration
	// Gap between items in DIPs.
	Gap float32
}

// ReorderTransition slides keyed items to their new places.
func ReorderTransition[K comparable, V ui.ListValue[K]](keys V, opts ReorderTransitionOptions, item func(key K)) ui.Element {
	if opts.Duration < 0 || !(opts.Gap >= 0) || math.IsInf(float64(opts.Gap), 0) {
		panic("mujica: ReorderTransition Duration and Gap must not be negative")
	}
	if item == nil {
		panic("mujica: ReorderTransition requires non-nil item")
	}
	d := opts.Duration
	if d == 0 {
		d = theme.StateDuration
	}
	read := core.List[K](keys)
	key := func(k K) K { return k }
	c := ui.Current()
	var last []K
	var exitsUntil time.Time
	all := func() []K {
		items := read()
		core.Unique(items, key, "mujica: ReorderTransition")
		if slices.ContainsFunc(last, func(k K) bool { return !slices.Contains(items, k) }) {
			exitsUntil = c.Now().Add(d)
		}
		last = append(last[:0], items...)
		return items
	}
	// MyGo cannot restyle a leaving row: only making the list anew ends its exit.
	cut := ui.NewSignal(0)
	ui.Watch(func() bool { return c.Preferences().ReduceMotion }, func(reduce, _ bool) {
		if reduce && c.Now().Before(exitsUntil) {
			exitsUntil = time.Time{}
			cut.Set(cut.Peek() + 1)
		}
	})
	move := s.Of(s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
		core.Motion(&ui.Transition{Position: true, Opacity: true, Animation: ui.Animation{Duration: d}}))
	return ui.Column().Style(s.Align(s.Stretch)).Children(func() {
		ui.DynamicOn(cut.Get, func(int) {
			ui.Column().Style(s.Align(s.Stretch), s.Gap(opts.Gap)).Children(func() {
				ui.For(all, key, func(k K) {
					ui.Column().Style(s.Align(s.Stretch), move).Children(func() { item(k) })
				})
			})
		})
	})
}
