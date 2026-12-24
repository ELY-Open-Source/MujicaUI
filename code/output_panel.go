package code

import (
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// OutputChannel is a named stream of ANSI lines.
type OutputChannel struct {
	ID    string
	Name  string
	Lines []string
}

// OutputPanelOptions configure an OutputPanel.
type OutputPanelOptions struct {
	// OnClear runs with the name of the channel to clear.
	OnClear func(name string)
}

// OutputPanel shows the chosen channel, keeping its tail in view while follow is on.
func OutputPanel[V ui.ListValue[OutputChannel]](channels V, channel *ui.Signal[string], follow *ui.Signal[bool], opts OutputPanelOptions) ui.Element {
	read := core.List[OutputChannel](channels)
	if read == nil {
		panic("mujica: OutputPanel requires non-nil channels")
	}
	if channel == nil || follow == nil {
		panic("mujica: OutputPanel needs a state and a channel")
	}
	at := ui.NewMemoFunc(func() OutputChannel {
		all := read()
		if len(all) == 0 {
			panic("mujica: OutputPanel needs a state and a channel")
		}
		core.Unique(all, func(ch OutputChannel) string { return ch.ID }, "mujica: OutputPanel")
		i := slices.IndexFunc(all, func(ch OutputChannel) bool { return ch.ID == channel.Get() })
		if i < 0 {
			panic("mujica: OutputPanel Channel out of range")
		}
		return all[i]
	}, nil)
	ui.Effect(func() { at.Get() })
	d := core.Density()
	root := CodePanel()
	var list *ui.ListElement[int, int]
	return root.Children(func() {
		CodeHeader(func() {
			options := func() []input.SelectOption[string] {
				var out []input.SelectOption[string]
				for _, ch := range read() {
					out = append(out, input.SelectOption[string]{Value: ch.ID, Label: ch.Name})
				}
				return out
			}
			input.Select(channel, options, input.SelectOptions{Label: core.Msg("output_panel.channel")}).OnChange(func() {
				root.SetChanged()
				slog.Debug("mujica: output_panel channel", "channel", channel.Peek())
			})
			ui.Spacer()
			input.Toggle(follow, core.Msg("log_viewer.follow"), input.ToggleOptions{}).OnChange(func() { root.SetChanged() })
			core.IconAction(icons.Must("trash-2"), core.Msg("output_panel.clear"), func() {
				slog.Debug("mujica: output_panel clear", "channel", channel.Peek())
				if opts.OnClear != nil {
					opts.OnClear(at.Peek().Name)
				}
			})
		})
		empty := func() bool { return len(at.Get().Lines) == 0 }
		ui.Show(empty, func() {
			CodeCaption(core.Msg("output_panel.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() {
			ui.DynamicOn(channel.Get, func(string) {
				list = ui.List(func() []int { return codeIndexes(len(at.Get().Lines)) }, func(i int) int { return i }, func(i int, _ ui.ListRow) {
					line := func() string {
						if lines := at.Get().Lines; i < len(lines) {
							return lines[i]
						}
						return ""
					}
					ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Align(s.Center)).Children(func() {
						ui.RichText(func() {
							ui.Spans(func() []ui.Span { return CodeAnsiSpans(line()) })
						}).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(CodeSize)), s.Grow(1), s.MinWidth(0))
					})
				})
				list.RowLabel(func(i int) string {
					if lines := at.Peek().Lines; i < len(lines) {
						return lines[i]
					}
					return ""
				}).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3), s.Padding(d.Unit(), 0))
				codeFollow(list, follow, func() int { return len(at.Get().Lines) })
			})
		})
	})
}
