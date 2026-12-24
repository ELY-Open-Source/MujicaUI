package devtools

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// RefreshIntervalSelectorOptions configure a RefreshIntervalSelector.
type RefreshIntervalSelectorOptions struct {
	// Intervals defaults to 5s, 10s, 30s, 1m and 5m.
	Intervals []time.Duration
	// Refreshing follows: it shows the refresh in progress and holds the timer.
	Refreshing func() bool
}

var refreshDefaults = []time.Duration{5 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute, 5 * time.Minute}

// RefreshIntervalSelector selects timed refresh intervals; onRefresh runs on a manual request and after each interval.
func RefreshIntervalSelector(interval *ui.Signal[time.Duration], onRefresh func(), opts RefreshIntervalSelectorOptions) ui.Element {
	if interval == nil {
		panic("mujica: RefreshIntervalSelector needs an interval")
	}
	if onRefresh == nil {
		panic("mujica: RefreshIntervalSelector requires non-nil onRefresh")
	}
	choices := opts.Intervals
	if choices == nil {
		choices = refreshDefaults
	}
	options := []input.SelectOption[time.Duration]{{Value: 0, Label: core.Msg("refresh_interval_selector.off")}}
	seen := map[time.Duration]bool{}
	for _, d := range choices {
		if d < time.Second || d%time.Second != 0 || seen[d] {
			panic("mujica: RefreshIntervalSelector intervals must be whole seconds")
		}
		seen[d] = true
		label := fmt.Sprintf(core.Msg("refresh_interval_selector.seconds"), int(d/time.Second))
		if d%time.Minute == 0 {
			label = fmt.Sprintf(core.Msg("refresh_interval_selector.minutes"), int(d/time.Minute))
		}
		options = append(options, input.SelectOption[time.Duration]{Value: d, Label: label})
	}
	ui.Effect(func() {
		if d := interval.Get(); d != 0 && !seen[d] {
			panic("mujica: RefreshIntervalSelector interval is not offered")
		}
	})
	c := ui.Current()
	u := core.Density().Unit()
	busy := func() bool { return opts.Refreshing != nil && opts.Refreshing() }
	root := ui.Row().Style(s.NoShrink(true), s.Gap(u*2), s.Align(s.Center)).Busy(busy)
	// No signal tells that the selector turned off, so each frame looks.
	off, probe := ui.NewSignal(false), core.Disabled(root)
	ui.AfterFrame(func() { off.Set(probe()) })
	last := c.Now()
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	refresh := func() {
		last = c.Now()
		slog.Debug("mujica: refresh_interval_selector refresh", "interval", interval.Peek())
		onRefresh()
	}
	var arm func()
	arm = func() {
		stop()
		stop = func() {}
		every := interval.Peek()
		if every <= 0 || probe() || busy() {
			return
		}
		wait := every - c.Now().Sub(last)
		if wait <= 0 {
			refresh()
			wait = every
		}
		stop = c.After(wait, arm)
	}
	ui.Watch(interval.Get, func(time.Duration, time.Duration) { arm() })
	ui.Watch(off.Get, func(bool, bool) { arm() })
	if opts.Refreshing != nil {
		ui.Watch(busy, func(bool, bool) {
			last = c.Now()
			arm()
		})
	}
	c.Post(arm)
	return root.Children(func() {
		ui.Show(busy, func() {
			core.Spinner(core.SpinnerOptions{Size: 14, Label: func() string { return core.Msg("refresh_interval_selector.refreshing") }})
		})
		input.Button(core.Msg("refresh_interval_selector.refresh"), func() {
			if !busy() {
				refresh()
				arm()
			}
		}, input.ButtonOptions{
			Variant: func() input.ButtonVariant { return input.Secondary },
			Icon:    func() *ui.SVG { return icons.Must("refresh-cw") },
		})
		sel := input.Select(interval, options, input.SelectOptions{Label: core.Msg("refresh_interval_selector.label")})
		sel.OnChange(func() {
			last = c.Now()
			root.SetChanged()
			arm()
		})
	})
}
