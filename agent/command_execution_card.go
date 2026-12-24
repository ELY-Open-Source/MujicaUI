package agent

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CommandRun is a command run; the caller appends Output.
type CommandRun struct {
	Command string
	Dir     string
	// Output is the raw terminal output; ANSI colors are kept.
	Output   string
	Running  bool
	ExitCode int
	Duration time.Duration
}

// CommandExecutionCardOptions configure a CommandExecutionCard.
type CommandExecutionCardOptions struct {
	// Height of the output well; 240 DIPs when zero.
	Height float32
	Still  bool
	// OnAbort hears the request to abort a running command.
	OnAbort func()
}

// commandOutput keeps parsed lines; appends parse only new lines.
type commandOutput struct {
	src   string
	lines [][]internal.AnsiSpan
	style internal.AnsiStyle
}

func (o *commandOutput) update(out string) {
	if out == o.src {
		return
	}
	if !strings.HasPrefix(out, o.src) || o.src != "" && !strings.HasSuffix(o.src, "\n") {
		o.lines, o.style = nil, internal.AnsiStyle{}
		o.src = ""
	}
	for _, line := range internal.SplitLines(out[len(o.src):]) {
		var spans []internal.AnsiSpan
		spans, o.style = internal.ParseAnsi(line, o.style)
		o.lines = append(o.lines, spans)
	}
	o.src = out
}

// CommandExecutionCard shows a command run.
func CommandExecutionCard(run func() CommandRun, opts CommandExecutionCardOptions) ui.Element {
	if run == nil {
		panic("mujica: CommandExecutionCard requires non-nil run")
	}
	if opts.Height < 0 {
		panic("mujica: CommandExecutionCard Height is negative")
	}
	h := opts.Height
	if h == 0 {
		h = 240
	}
	now := ui.NewMemo(func() CommandRun {
		v := run()
		if v.Command == "" {
			panic("mujica: CommandExecutionCard needs a Command")
		}
		return v
	})
	o := &commandOutput{}
	lines := ui.NewMemoFunc(func() [][]internal.AnsiSpan {
		o.update(now.Get().Output)
		return o.lines
	}, nil)
	places := func() []int {
		out := make([]int, len(lines.Get()))
		for i := range out {
			out[i] = i
		}
		return out
	}
	k := core.Tokens()
	u := core.Density().Unit()
	command := func() string { return now.Get().Command }
	root := AgentCard().Label(command)
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.MinHeight(theme.MinHitSize)).Children(func() {
			ui.Text("$").Style(s.Font(theme.MonoFont), s.TextColor(k.TextMuted), s.NoShrink(true))
			ui.Text(command).Style(s.Font(theme.MonoFont), s.FontWeight(600), s.Grow(1), s.Shrink(1)).Selectable()
			ui.Show(func() bool { return now.Get().Running }, func() {
				agentFixed(AgentRunning, 16, opts.Still)
				AgentCaption(core.Msg("agent_status.running"))
				input.Button(core.Msg("command_execution_card.abort"), func() {
					slog.Debug("mujica: command_execution_card abort", "command", now.Peek().Command)
					if opts.OnAbort != nil {
						opts.OnAbort()
					}
				}, input.ButtonOptions{Variant: agentVariant(input.Outline)})
			}, func() {
				commandExit(func() int { return now.Get().ExitCode })
				AgentCaption(func() string { return AgentDuration(now.Get().Duration) })
			})
		})
		ui.Show(func() bool { return now.Get().Dir != "" }, func() {
			ui.Row().Style(s.Gap(u*1.5), s.Align(s.Center)).Children(func() {
				ui.Icon(icons.Must("folder")).Style(s.Size(14, 14), s.TextColor(k.TextMuted))
				AgentCaption(func() string { return now.Get().Dir }).Style(s.Font(theme.MonoFont))
			})
		})
		ui.Column().Style(agentWell(h), s.Height(h)).Label(core.Msg("command_execution_card.output")).Children(func() {
			ui.Show(func() bool { return len(lines.Get()) == 0 }, func() {
				AgentCaption(core.Msg("command_execution_card.no_output"))
			})
			ui.List(places, func(i int) int { return i }, func(i int, _ ui.ListRow) {
				ui.RichText(func() {
					ui.Spans(func() []ui.Span {
						all := lines.Get()
						if i >= len(all) {
							return nil
						}
						return agentAnsiSpans(k, all[i])
					})
				})
			}).FollowEnd().Style(s.Grow(1)).Label(core.Msg("command_execution_card.output")).Element.Focusable().FocusRingOffset(-2)
		})
	})
}

// commandExit shows the exit code by icon and word.
func commandExit(code func() int) {
	k := core.Tokens()
	format := core.Msg("command_execution_card.exit")
	ui.Row().Style(s.Gap(core.Density().Unit()), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.DynamicOn(code, func(v int) {
			tone, icon := k.Success, "circle-check"
			if v != 0 {
				tone, icon = k.Danger, "circle-x"
			}
			ui.Icon(icons.Must(icon)).Style(s.Size(14, 14), s.TextColor(tone))
			ui.Text(fmt.Sprintf(format, v)).Style(s.TextColor(tone), s.FontSize(core.FontSize(theme.CaptionSize+1)), s.SingleLine(true))
		})
	})
}
