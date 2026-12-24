package chat

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ThinkingBlockOptions configure a ThinkingBlock.
type ThinkingBlockOptions struct {
	// Thinking shows the spinner and a running timer from Started.
	Thinking func() bool
	Started  func() time.Time
	// Elapsed is the final thinking time, shown once Thinking is false.
	Elapsed func() time.Duration
}

// ThinkingBlock folds a model's reasoning under a header with its time; open's first value sets the default.
func ThinkingBlock(open *ui.Signal[bool], opts ThinkingBlockOptions, content func()) ui.Element {
	if open == nil {
		panic("mujica: ThinkingBlock requires non-nil open")
	}
	if content == nil {
		panic("mujica: ThinkingBlock requires non-nil content")
	}
	c, k := ui.Current(), core.Tokens()
	u := core.Density().Unit()
	thinking := func() bool { return opts.Thinking != nil && opts.Thinking() }
	now := ui.NewSignal(c.Now())
	title := ui.NewMemo(func() string {
		var elapsed time.Duration
		var started time.Time
		if opts.Elapsed != nil {
			elapsed = opts.Elapsed()
		}
		if opts.Started != nil {
			started = opts.Started()
		}
		if elapsed < 0 || thinking() && started.IsZero() {
			panic("mujica: ThinkingBlock needs Started while Thinking and a non-negative Elapsed")
		}
		if !thinking() {
			return fmt.Sprintf(core.Msg("thinking_block.done"), int(elapsed.Round(time.Second).Seconds()))
		}
		now.Get()
		return fmt.Sprintf(core.Msg("thinking_block.thinking"), int(max(c.Now().Sub(started), 0)/time.Second))
	})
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
		if !ui.Untrack(thinking) || opts.Started == nil {
			return
		}
		run := c.Now().Sub(ui.Untrack(opts.Started))
		stop = c.After(time.Second-run%time.Second, func() {
			now.Set(c.Now())
			tick()
		})
	}
	tick()
	if opts.Thinking != nil {
		ui.Watch(thinking, func(bool, bool) { tick() })
	}
	ui.OnCleanup(halt)
	return data.Collapsible(open, data.CollapsibleOptions{Title: title.Get, Trigger: func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.TextColor(k.TextMuted)).Children(func() {
			ui.Show(thinking, func() {
				core.Spinner(core.SpinnerOptions{Size: 14, Label: title.Get})
			}, func() {
				ui.Icon(icons.Must("brain")).Style(s.Size(16, 16))
			})
			ui.Text(title).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.SingleLine(true))
		})
	}}, func() {
		ui.Column().Style(s.Gap(u*2), s.Padding(0, 0, 0, u*3), s.BorderWidth(0, 0, 0, theme.BorderWidth), s.BorderColor(k.Border),
			s.TextColor(k.TextMuted)).Children(content)
	})
}
