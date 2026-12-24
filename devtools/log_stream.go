package devtools

import (
	"fmt"
	"log/slog"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// LogStreamState is a LogStream's pause and level filter.
type LogStreamState struct {
	Paused bool
	// MinLevel hides lines below it.
	MinLevel code.LogLevel
}

// LogStreamOptions configure a LogStream.
type LogStreamOptions struct {
	// Height of the line well; zero means 320.
	Height float32
}

// LogStream shows virtualized ANSI logs with pause and level filters.
func LogStream[V ui.ListValue[code.LogLine]](lines V, state *ui.Signal[LogStreamState], opts LogStreamOptions) ui.Element {
	if state == nil {
		panic("mujica: LogStream needs a state")
	}
	read := core.List[code.LogLine](lines)
	if read == nil {
		panic("mujica: LogStream requires non-nil lines")
	}
	const bad = "mujica: LogStream needs Height >= 0 and a known MinLevel"
	if opts.Height < 0 {
		panic(bad)
	}
	ui.Effect(func() {
		if lv := state.Get().MinLevel; lv < code.LogDebug || lv > code.LogError {
			panic(bad)
		}
	})
	h := opts.Height
	if h == 0 {
		h = 320
	}
	id := func(l code.LogLine) string { return l.ID }
	// frozen holds the paused line count; later lines wait.
	frozen := len(ui.Untrack(read))
	type view struct {
		shown   []code.LogLine
		waiting int
	}
	now := ui.NewMemoFunc(func() view {
		all, st := read(), state.Get()
		core.Unique(all, id, "mujica: LogStream")
		if !st.Paused {
			frozen = len(all)
		}
		var v view
		for i, l := range all {
			if l.Level < code.LogDebug || l.Level > code.LogError {
				panic("mujica: LogLine level out of range")
			}
			if i < frozen && l.Level >= st.MinLevel {
				v.shown = append(v.shown, l)
			}
		}
		if st.Paused {
			v.waiting = max(len(all)-frozen, 0)
		}
		return v
	}, nil)
	ui.Effect(func() { now.Get() })
	d := core.Density()
	root := code.CodePanel().Style(s.Height(h))
	store := func(change func(*LogStreamState)) {
		v := state.Peek()
		change(&v)
		if v == state.Peek() {
			return
		}
		state.Set(v)
		root.SetChanged()
		slog.Debug("mujica: log_stream change", "paused", v.Paused, "min_level", v.MinLevel)
	}
	return root.Children(func() {
		code.CodeHeader(func() {
			paused := devtoolsMirror(func() bool { return state.Get().Paused })
			label := func() string {
				if paused.Get() {
					return core.Msg("log_stream.resume")
				}
				return core.Msg("log_stream.pause")
			}
			input.Toggle(paused, label, input.ToggleOptions{}).
				OnChange(func() { store(func(v *LogStreamState) { v.Paused = paused.Peek() }) })
			levels := make([]navigation.Segment, 4)
			for lv := code.LogDebug; lv <= code.LogError; lv++ {
				levels[lv] = navigation.Segment{ID: strconv.Itoa(int(lv)), Label: code.LogViewerName(lv)}
			}
			pick := devtoolsMirror(func() string { return strconv.Itoa(int(state.Get().MinLevel)) })
			navigation.SegmentedControl(pick, levels, navigation.SegmentedControlOptions{Label: core.Msg("log_stream.level")}).
				OnChange(func() {
					n, err := strconv.Atoi(pick.Peek())
					if err != nil {
						panic(err)
					}
					store(func(v *LogStreamState) { v.MinLevel = code.LogLevel(n) })
				})
			ui.Box().Style(s.Grow(1))
			ui.Show(func() bool { return now.Get().waiting > 0 }, func() {
				code.CodeCaption(func() string { return fmt.Sprintf(core.Msg("log_stream.waiting"), now.Get().waiting) }).Role(ui.RoleStatus)
			})
		})
		ui.Show(func() bool { return len(now.Get().shown) == 0 }, func() {
			code.CodeCaption(core.Msg("log_stream.empty")).Style(s.Padding(d.Unit() * 4))
		}, func() {
			list := ui.List(func() []code.LogLine { return now.Get().shown }, id, func(l code.LogLine, _ ui.ListRow) { logStreamRow(l) })
			list.Style(s.Grow(1), s.Padding(d.Unit(), 0))
			if !state.Peek().Paused {
				list.FollowEnd()
			}
			ui.Watch(func() bool { return state.Get().Paused }, func(on, _ bool) {
				if on {
					list.HoldPlace()
				} else {
					list.FollowEnd()
					list.ScrollToEnd()
				}
			})
		})
	})
}

// logStreamRow shows one line: time, level word and ANSI text.
func logStreamRow(l code.LogLine) {
	k := core.Tokens()
	d := core.Density()
	col := [...]s.Color{k.TextMuted, k.Info, k.Warning, k.Danger}[l.Level]
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Gap(d.Unit()*3), s.Align(s.Center)).Children(func() {
		if !l.Time.IsZero() {
			code.CodeMono(l.Time.Format("15:04:05.000")).Style(s.TextColor(k.TextMuted), s.NoShrink(true))
		}
		ui.Text(fmt.Sprintf("%-5s", code.LogViewerName(l.Level))).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(code.CodeSize)),
			s.FontWeight(700), s.TextColor(col), s.SingleLine(true), s.NoShrink(true))
		ui.RichText(func() {
			ui.Spans(func() []ui.Span { return code.CodeAnsiSpans(l.Text) })
		}).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(code.CodeSize)), s.Grow(1), s.MinWidth(0))
	})
}
