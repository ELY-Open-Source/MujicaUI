package code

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
)

// HistoryEntry is one command a shell ran.
type HistoryEntry struct {
	ID       string
	Command  string
	Time     time.Time
	ExitCode int
}

// CommandHistory lists commands newest first with search by query; onReplay gets the entry to run again.
func CommandHistory[V ui.ListValue[HistoryEntry]](entries V, query *ui.Signal[string], onReplay func(HistoryEntry)) ui.Element {
	read := core.List[HistoryEntry](entries)
	if read == nil {
		panic("mujica: CommandHistory requires non-nil entries")
	}
	if query == nil {
		panic("mujica: CommandHistory needs a state")
	}
	if onReplay == nil {
		panic("mujica: CommandHistory requires non-nil onReplay")
	}
	id := func(e HistoryEntry) string { return e.ID }
	shown := ui.NewMemoFunc(func() []HistoryEntry {
		all := read()
		core.Unique(all, id, "mujica: CommandHistory")
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		var out []HistoryEntry
		for i := len(all) - 1; i >= 0; i-- {
			if q == "" || strings.Contains(strings.ToLower(all[i].Command), q) {
				out = append(out, all[i])
			}
		}
		return out
	}, nil)
	ui.Effect(func() { shown.Get() })
	start := ""
	if first := shown.Peek(); len(first) > 0 {
		start = first[0].ID
	}
	chosen := ui.NewSignal(start)
	root := CodePanel()
	replay := func(e HistoryEntry) {
		slog.Debug("mujica: command_history replay", "id", e.ID)
		onReplay(e)
	}
	return root.Children(func() {
		CodeHeader(func() {
			search, _ := input.SearchInput(query, input.SearchInputOptions{Placeholder: core.Msg("command_history.search")})
			search.Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
		})
		ui.Show(func() bool { return len(shown.Get()) == 0 }, func() {
			CodeCaption(func() string {
				if len(read()) > 0 {
					return core.Msg("command_history.none")
				}
				return core.Msg("command_history.empty")
			}).Style(s.Padding(core.Density().Unit() * 4))
		}, func() {
			list := CodeRows(shown, id, chosen, func(e HistoryEntry) {
				commandHistoryRow(e)
				core.IconAction(icons.Must("refresh-cw"), fmt.Sprintf(core.Msg("command_history.replay"), e.Command), func() { replay(e) })
			})
			list.RowLabel(func(e HistoryEntry) string { return e.Command }).OnActivate(replay)
		})
	})
}

func commandHistoryRow(e HistoryEntry) {
	k := core.Tokens()
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		CodeMono(e.Command)
		ui.Row().Style(s.Gap(core.Density().Unit() * 2)).Children(func() {
			if !e.Time.IsZero() {
				CodeCaption(e.Time.Format("15:04:05"))
			}
			if e.ExitCode != 0 {
				CodeCaption(fmt.Sprintf(core.Msg("command_history.exit"), e.ExitCode)).Style(s.TextColor(k.Danger))
			}
		})
	})
}
