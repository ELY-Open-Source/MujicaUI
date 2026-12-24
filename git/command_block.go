package git

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CommandBlockOptions configure a CommandBlock.
type CommandBlockOptions struct {
	// Prompt precedes the command; empty means "$".
	Prompt string
	// MaxOutputHeight scrolls longer output; zero means 320 DIPs.
	MaxOutputHeight float32
	// OnCopy runs after "command" or "output" is copied.
	OnCopy func(what string)
}

// CommandBlock shows a command run; open shows its output.
func CommandBlock(run func() agent.CommandRun, open *ui.Signal[bool], opts CommandBlockOptions) ui.Element {
	if run == nil {
		panic("mujica: CommandBlock requires non-nil run")
	}
	if open == nil {
		panic("mujica: CommandBlock requires non-nil open")
	}
	if opts.MaxOutputHeight < 0 {
		panic("mujica: CommandBlock Duration and MaxOutputHeight must not be negative")
	}
	get := func() agent.CommandRun {
		r := run()
		if r.Command == "" {
			panic("mujica: CommandBlock needs a Command")
		}
		if r.Duration < 0 {
			panic("mujica: CommandBlock Duration and MaxOutputHeight must not be negative")
		}
		return r
	}
	ui.Untrack(get)
	prompt := opts.Prompt
	if prompt == "" {
		prompt = "$"
	}
	maxH := opts.MaxOutputHeight
	if maxH == 0 {
		maxH = 320
	}
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	box := ui.Column().Style(s.Align(s.Stretch), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
		s.Radius(theme.CardRadius), s.Overflow(s.Clip))
	clip := func(what, text string) {
		ui.Current().WriteClipboard(text)
		slog.Debug("mujica: command block copy", "what", what)
		if opts.OnCopy != nil {
			opts.OnCopy(what)
		}
	}
	command := func() string { return get().Command }
	noOutput := func() bool { return get().Output == "" }
	return box.Children(func() {
		var p *ui.CollapsibleParts
		ui.Row().Style(s.Align(s.Center), s.Gap(u), s.Padding(0, u*2, 0, 0), s.MinHeight(d.ControlHeight())).Children(func() {
			p = ui.CollapsibleBase(open)
			tr := p.Trigger.Style(s.Grow(1), s.MinWidth(0), s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.Justify(s.Start), s.Gap(u*2),
				s.Padding(0, u*3), s.Radius(theme.ControlRadius), s.Cursor(s.CursorPointer), s.Hover(s.Background(k.SurfaceHover))).
				Label(func() string { return prompt + " " + command() })
			tr.OnChange(func() {
				slog.Debug("mujica: command block toggle", "open", open.Peek())
				box.SetChanged()
			}).Children(func() {
				ui.Icon(icons.Must("chevron-right")).Style(s.Size(14, 14), s.NoShrink(true), s.TextColor(k.TextMuted),
					core.Motion(&ui.Transition{Pose: true, Animation: ui.Animation{Duration: theme.StateDuration}}), s.When(open, s.Rotate(90)))
				ui.Text(prompt).Style(s.Font(theme.MonoFont), s.TextColor(gitOrnamentText), s.NoShrink(true))
				ui.Spans(func() []ui.Span {
					spans, _ := internal.CodeSpans(k, "shell", command(), false)
					return spans
				}).Style(s.Font(theme.MonoFont), s.SingleLine(true), s.MinWidth(0))
			})
			commandBlockStatus(get)
			core.IconAction(icons.Must("copy"), core.Msg("command_block.copy_command"), func() { clip("command", get().Command) })
			core.IconAction(icons.Must("file-text"), core.Msg("command_block.copy_output"), func() { clip("output", internal.StripAnsi(get().Output)) }).
				Disabled(noOutput)
		})
		p.Panel(func(panel ui.Element) {
			ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(k.Border)).Role(ui.RoleNone)
			ui.ScrollView().Style(s.MaxHeight(s.Length(maxH)), s.Padding(u*3, u*4), s.Background(k.Background), s.Overflow(s.Scroll)).
				Focusable().FocusRingOffset(-2).Label(core.Msg("command_block.output")).Children(func() {
				ui.Show(noOutput, func() {
					ui.Text(core.Msg("command_block.no_output")).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)))
				}, func() { AnsiText(func() string { return get().Output }, AnsiTextOptions{}) })
			})
		})
	})
}

func gitOrnamentText() s.Color {
	r := core.Resolved()
	return r.Ornament.Mix(r.Text, 0.35)
}

// commandBlockStatus shows running, success or failure with icon and words.
func commandBlockStatus(get func() agent.CommandRun) {
	k := core.Tokens()
	u := core.Density().Unit()
	type status struct {
		running bool
		exit    int
		d       time.Duration
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(u*1.5), s.NoShrink(true), s.FontSize(core.FontSize(theme.CaptionSize))).Children(func() {
		ui.DynamicOn(func() status { r := get(); return status{r.Running, r.ExitCode, r.Duration} }, func(st status) {
			if st.running {
				label := core.Msg("command_block.running")
				core.Spinner(core.SpinnerOptions{Label: func() string { return label }, ShowLabel: true, Size: 12})
				return
			}
			icon, col := "circle-check", k.Success
			if st.exit != 0 {
				icon, col = "circle-x", k.Danger
			}
			ui.Row().Style(s.Gap(u), s.Align(s.Center), s.TextColor(col)).Children(func() {
				ui.Icon(icons.Must(icon)).Style(s.Size(14, 14))
				ui.Text(fmt.Sprintf(core.Msg("command_block.exit"), st.exit)).Style(s.FontFeatures("tnum"), s.SingleLine(true))
			})
			ui.Text(commandBlockDuration(st.d)).Style(s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.SingleLine(true))
		})
	})
}

// commandBlockDuration prints milliseconds, seconds or minutes.
func commandBlockDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1f s", d.Seconds())
	}
	return fmt.Sprintf("%dm %02ds", int(d.Minutes()), int(d.Seconds())%60)
}
