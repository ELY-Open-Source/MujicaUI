package agent

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// HumanInputRequestOptions configure a HumanInputRequest. Question is required.
type HumanInputRequestOptions struct {
	Question string
	// Options are suggested answers; AllowFree adds a free one.
	Options   []string
	AllowFree bool
	// Deadline is when the agent stops waiting; zero waits forever.
	Deadline time.Time
	// OnTimeout hears that the deadline passed.
	OnTimeout func()
}

// HumanInputRequest asks the user a question before a deadline.
func HumanInputRequest(answer *ui.Signal[string], onSubmit func(), opts HumanInputRequestOptions) ui.Element {
	if answer == nil || opts.Question == "" {
		panic("mujica: HumanInputRequest needs an answer and a Question")
	}
	if onSubmit == nil {
		panic(fmt.Sprintf("mujica: %s %q requires non-nil %s", "HumanInputRequest", opts.Question, "onSubmit"))
	}
	if len(opts.Options) == 0 && !opts.AllowFree {
		panic("mujica: HumanInputRequest needs Options or AllowFree")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	left := agentCountdown(func() time.Time { return opts.Deadline }, false, func() {
		slog.Debug("mujica: human_input_request event", "timed_out", true)
		if opts.OnTimeout != nil {
			opts.OnTimeout()
		}
	})
	expired := func() bool { return !opts.Deadline.IsZero() && left() <= 0 }
	draft := ui.NewSignal("")
	blank := func() bool { return strings.TrimSpace(answer.Get()) == "" }
	ui.Effect(func() {
		if v := answer.Get(); len(opts.Options) > 0 && !opts.AllowFree && v != "" && !slices.Contains(opts.Options, v) {
			panic(fmt.Sprintf("mujica: HumanInputRequest answer %q is not an option", v))
		}
	})
	root := AgentCard().Style(s.BorderColor(k.Info)).Role(ui.RoleGroup).Label(opts.Question)
	submit := func() {
		if !expired() && strings.TrimSpace(answer.Peek()) != "" {
			slog.Debug("mujica: human_input_request event", "submitted", true)
			onSubmit()
		}
	}
	return root.Children(func() {
		ui.Column().Style(s.Gap(u * 2)).Disabled(expired).Children(func() {
			ui.Row().Style(s.Gap(u*2), s.Align(s.Start)).Children(func() {
				ui.Icon(icons.Must("user")).Style(s.Size(18, 18), s.TextColor(k.Info), s.NoShrink(true), s.Margin(2, 0, 0, 0))
				ui.Text(opts.Question).Style(s.FontWeight(600), s.Grow(1), s.Shrink(1))
			})
			if len(opts.Options) > 0 {
				items := make([]input.RadioItem[string], len(opts.Options))
				for i, o := range opts.Options {
					items[i] = input.RadioItem[string]{Value: o, Label: o}
				}
				input.RadioGroup(answer, items, input.RadioGroupOptions{Label: opts.Question}).OnChange(func() {
					draft.Set("")
					root.SetChanged()
				})
			}
			if opts.AllowFree {
				hint := core.Msg("human_input_request.free")
				_, in := input.TextInput(draft, input.TextInputOptions{Placeholder: hint, Label: hint, OnSubmit: submit})
				in.OnChange(func() {
					if answer.Peek() != draft.Peek() {
						answer.Set(draft.Peek())
						root.SetChanged()
					}
				})
			}
			ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
				humanInputClock(opts.Deadline, left)
				input.Button(core.Msg("human_input_request.send"), submit, input.ButtonOptions{}).Disabled(blank)
			})
		})
	})
}

// agentCountdown follows the time left to deadline, a second at a time, and calls done as it passes.
func agentCountdown(deadline func() time.Time, follows bool, done func()) (left func() time.Duration) {
	c := ui.Current()
	now := ui.NewSignal(c.Now())
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	var tick func()
	tick = func() {
		now.Set(c.Now())
		end := deadline()
		if end.IsZero() {
			return
		}
		rest := end.Sub(c.Now())
		if rest <= 0 {
			if done != nil {
				done()
			}
			return
		}
		wait := rest % time.Second
		if wait == 0 {
			wait = time.Second
		}
		stop = c.After(wait, tick)
	}
	start := func() {
		stop()
		stop = c.After(0, tick)
	}
	if follows {
		ui.Watch(deadline, func(time.Time, time.Time) { start() })
	}
	start()
	return func() time.Duration { return deadline().Sub(now.Get()) }
}

// humanInputClock shows the time left, or that it ran out.
func humanInputClock(deadline time.Time, left func() time.Duration) {
	k := core.Tokens()
	timeout, format := core.Msg("human_input_request.timeout"), core.Msg("human_input_request.left")
	text := func() string {
		switch {
		case deadline.IsZero():
			return ""
		case left() <= 0:
			return timeout
		}
		return fmt.Sprintf(format, AgentDuration(left().Truncate(time.Second)))
	}
	tone := func() s.Color {
		if !deadline.IsZero() && left() <= 0 {
			return k.Warning
		}
		return k.TextMuted
	}
	ui.Row().Style(s.Grow(1), s.Gap(core.Density().Unit()), s.Align(s.Center)).Role(ui.RoleStatus).Label(text).Children(func() {
		if deadline.IsZero() {
			return
		}
		ui.Icon(icons.Must("clock")).Style(s.Size(14, 14), s.TextColor(tone))
		ui.Text(text).Style(s.TextColor(tone), s.FontSize(core.FontSize(theme.CaptionSize+1)))
	})
}
