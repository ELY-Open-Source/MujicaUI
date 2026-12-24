package code

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LogLevel is a log line's severity.
type LogLevel int

const (
	LogDebug LogLevel = iota
	LogInfo
	LogWarn
	LogError
)

// LogLine is one entry of a LogViewer.
type LogLine struct {
	ID    string
	Time  time.Time
	Level LogLevel
	Text  string
}

// LogViewer shows log lines without the hidden levels, with query highlighted, virtualized.
func LogViewer[V ui.ListValue[LogLine]](lines V, hidden *ui.Signal[[4]bool], query *ui.Signal[string], follow *ui.Signal[bool]) ui.Element {
	read := core.List[LogLine](lines)
	if read == nil {
		panic("mujica: LogViewer requires non-nil lines")
	}
	if hidden == nil || query == nil || follow == nil {
		panic("mujica: LogViewer needs a state")
	}
	id := func(l LogLine) string { return l.ID }
	shown := ui.NewMemoFunc(func() []LogLine {
		all, off := read(), hidden.Get()
		core.Unique(all, id, "mujica: LogViewer")
		out := make([]LogLine, 0, len(all))
		for _, l := range all {
			if l.Level < LogDebug || l.Level > LogError {
				panic("mujica: LogLine level out of range")
			}
			if !off[l.Level] {
				out = append(out, l)
			}
		}
		return out
	}, nil)
	ui.Effect(func() { shown.Get() })
	d := core.Density()
	root := CodePanel()
	return root.Children(func() {
		CodeHeader(func() {
			for lv := LogDebug; lv <= LogError; lv++ {
				on := ui.NewSignal(!hidden.Peek()[lv])
				ui.Watch(func() bool { return !hidden.Get()[lv] }, func(now, _ bool) { on.Set(now) })
				input.Toggle(on, LogViewerName(lv), input.ToggleOptions{}).OnChange(func() {
					off := hidden.Peek()
					off[lv] = !on.Peek()
					hidden.Set(off)
					root.SetChanged()
					slog.Debug("mujica: log_viewer level", "level", lv, "shown", on.Peek())
				})
			}
			search, _ := input.SearchInput(query, input.SearchInputOptions{Placeholder: core.Msg("log_viewer.highlight")})
			search.Style(s.Grow(1), s.MinWidth(0)).OnChange(func() { root.SetChanged() })
			input.Toggle(follow, core.Msg("log_viewer.follow"), input.ToggleOptions{}).OnChange(func() {
				root.SetChanged()
				slog.Debug("mujica: log_viewer follow", "on", follow.Peek())
			})
		})
		ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
			CodeCaption(core.Msg("log_viewer.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() {
			list := ui.List(shown, id, func(l LogLine, _ ui.ListRow) { logViewerRow(l, query) })
			list.RowLabel(func(l LogLine) string { return l.Text }).Style(s.Grow(1), s.MinHeight(d.ControlHeight()*3), s.Padding(d.Unit(), 0))
			codeFollow(list, follow, func() int { return len(shown.Get()) })
		})
	})
}

// LogViewerName is the shown name of a level.
func LogViewerName(lv LogLevel) string {
	return core.Msg([...]string{"log_viewer.debug", "log_viewer.info", "log_viewer.warn", "log_viewer.error"}[lv])
}

func logViewerRow(l LogLine, query *ui.Signal[string]) {
	k := core.Tokens()
	d := core.Density()
	col := [...]s.Color{k.TextMuted, k.Info, k.Warning, k.Danger}[l.Level]
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*3), s.Align(s.Center)).Children(func() {
		if !l.Time.IsZero() {
			CodeMono(l.Time.Format("15:04:05.000")).Style(s.TextColor(k.TextMuted), s.NoShrink(true))
		}
		ui.Text(fmt.Sprintf("%-5s", LogViewerName(l.Level))).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(CodeSize)),
			s.FontWeight(700), s.TextColor(col), s.SingleLine(true), s.NoShrink(true))
		ui.RichText(func() {
			ui.Spans(func() []ui.Span { return CodeMatchSpans(l.Text, query.Get()) })
		}).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(CodeSize)), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	})
}
