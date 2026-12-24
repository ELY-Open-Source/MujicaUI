package code

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// SearchMatch is a hit; Start and End index Text.
type SearchMatch struct {
	Line       int
	Text       string
	Start, End int
}

// SearchFileResult is a file and its hits; Path identifies it.
type SearchFileResult struct {
	Path    string
	Matches []SearchMatch
}

// SearchPanelState is a SearchPanel's query, patterns and folded files.
type SearchPanelState struct {
	Query, Include, Exclude string
	// Collapsed holds the paths of folded files.
	Collapsed []string
}

// SearchPanelOptions configure a SearchPanel.
type SearchPanelOptions struct {
	// Status follows and shows a search in progress or failed; nil is DataReady.
	Status func() data.DataStatus
	// Error follows and describes a failed search.
	Error func() string
	// OnSearch asks the caller to search again.
	OnSearch func()
	// OnOpen runs on a hit the user opened.
	OnOpen func(SearchOpen)
}

// SearchOpen is a hit the user opened.
type SearchOpen struct {
	Path string
	Line int
}

// searchKey names a row; match is -1 for a file's header.
type searchKey struct {
	path  string
	match int
}

type searchRow struct {
	searchKey
	hit   SearchMatch
	count int
}

// SearchPanel shows search results grouped by file; the caller makes state with ui.NewSignalFunc.
func SearchPanel[V ui.ListValue[SearchFileResult]](results V, state *ui.Signal[SearchPanelState], opts SearchPanelOptions) ui.Element {
	read := core.List[SearchFileResult](results)
	if read == nil {
		panic("mujica: SearchPanel requires non-nil results")
	}
	if state == nil {
		panic("mujica: SearchPanel needs a state")
	}
	files := ui.NewMemoFunc(func() []SearchFileResult {
		all := read()
		core.Unique(all, func(f SearchFileResult) string { return f.Path }, "mujica: SearchPanel")
		for _, f := range all {
			for _, m := range f.Matches {
				if m.Start < 0 || m.End > len(m.Text) || m.Start > m.End {
					panic("mujica: SearchMatch range outside its Text")
				}
			}
		}
		return all
	}, nil)
	rows := ui.NewMemoFunc(func() []searchRow {
		folded := state.Get().Collapsed
		var out []searchRow
		for _, f := range files.Get() {
			out = append(out, searchRow{searchKey: searchKey{f.Path, -1}, count: len(f.Matches)})
			if !slices.Contains(folded, f.Path) {
				for i, m := range f.Matches {
					out = append(out, searchRow{searchKey: searchKey{f.Path, i}, hit: m})
				}
			}
		}
		return out
	}, nil)
	ui.Effect(func() { rows.Get() })
	// The chosen row outlives a search in progress.
	chosen := ui.NewSignal(searchKey{match: -2})
	d := core.Density()
	root := CodePanel()
	search := func() {
		if opts.OnSearch != nil {
			opts.OnSearch()
		}
	}
	// edited gives the caller what one field now holds.
	edited := func(set func(*SearchPanelState)) {
		st := state.Peek()
		set(&st)
		state.Set(st)
		root.SetChanged()
		slog.Debug("mujica: search_panel query", "query", st.Query, "include", st.Include, "exclude", st.Exclude)
		search()
	}
	fold := func(path string, fold bool) {
		st := state.Peek()
		if slices.Contains(st.Collapsed, path) == fold {
			return
		}
		if fold {
			st.Collapsed = append(slices.Clone(st.Collapsed), path)
		} else {
			st.Collapsed = slices.DeleteFunc(slices.Clone(st.Collapsed), func(p string) bool { return p == path })
		}
		state.Set(st)
		root.SetChanged()
		slog.Debug("mujica: search_panel fold", "folded", fold)
	}
	return root.Children(func() {
		ui.Column().Style(s.NoShrink(true), s.Padding(d.Unit()*2), s.Gap(d.Unit()*2)).Children(func() {
			query := codeField(state, func(st SearchPanelState) string { return st.Query })
			in, _ := input.SearchInput(query, input.SearchInputOptions{})
			in.OnChange(func() { edited(func(st *SearchPanelState) { st.Query = query.Peek() }) })
			ui.Row().Style(s.Gap(d.Unit() * 2)).Children(func() {
				for _, f := range []struct {
					get func(SearchPanelState) string
					set func(*SearchPanelState, string)
					key string
				}{
					{func(st SearchPanelState) string { return st.Include }, func(st *SearchPanelState, v string) { st.Include = v }, "search_panel.include"},
					{func(st SearchPanelState) string { return st.Exclude }, func(st *SearchPanelState, v string) { st.Exclude = v }, "search_panel.exclude"},
				} {
					value := codeField(state, f.get)
					box, _ := input.TextInput(value, input.TextInputOptions{Placeholder: core.Msg(f.key), Label: core.Msg(f.key)})
					box.Style(s.Grow(1), s.MinWidth(0)).OnChange(func() { edited(func(st *SearchPanelState) { f.set(st, value.Peek()) }) })
				}
			})
		})
		status := func() data.DataStatus {
			if opts.Status == nil {
				return data.DataReady
			}
			return opts.Status()
		}
		ui.Show(func() bool { return len(files.Get()) == 0 || status() != data.DataReady }, func() {
			idle, none := core.Msg("search_panel.idle"), core.Msg("search_panel.none")
			text := func() string {
				if state.Get().Query != "" {
					return none
				}
				return idle
			}
			data.DataPlaceholder(status, opts.Error, text, idle, search)
		}, func() {
			summary := core.Msg("search_panel.summary")
			CodeCaption(func() string {
				total := 0
				for _, f := range files.Get() {
					total += len(f.Matches)
				}
				return fmt.Sprintf(summary, total, len(files.Get()))
			}).Style(s.Padding(0, d.Unit()*3, d.Unit(), d.Unit()*3))
			list := CodeRows(rows, func(r searchRow) searchKey { return r.searchKey }, chosen, func(r searchRow) {
				searchPanelRow(r, state, fold)
			})
			list.RowLabel(searchPanelLabel).OnActivate(func(r searchRow) {
				if r.match < 0 {
					fold(r.path, !slices.Contains(state.Peek().Collapsed, r.path))
					return
				}
				slog.Debug("mujica: search_panel open", "line", r.hit.Line)
				if opts.OnOpen != nil {
					opts.OnOpen(SearchOpen{Path: r.path, Line: r.hit.Line})
				}
			})
			list.OnKey(func(ev ui.KeyEvent) bool {
				at := chosen.Peek()
				if ev.Mods != 0 || at.match != -1 || ev.Key != ui.KeyLeft && ev.Key != ui.KeyRight {
					return false
				}
				fold(at.path, ev.Key == ui.KeyLeft)
				return true
			})
		})
	})
}

func searchPanelLabel(r searchRow) string {
	if r.match < 0 {
		return r.path
	}
	return fmt.Sprintf("%d %s", r.hit.Line, strings.TrimSpace(r.hit.Text))
}

func searchPanelRow(r searchRow, state *ui.Signal[SearchPanelState], fold func(string, bool)) {
	k := core.Tokens()
	if r.match < 0 {
		folded := func() bool { return slices.Contains(state.Get().Collapsed, r.path) }
		shut, open := core.Msg("search_panel.fold"), core.Msg("search_panel.unfold")
		core.IconAction(func() *ui.SVG {
			if folded() {
				return icons.Must("chevron-right")
			}
			return icons.Must("chevron-down")
		}, func() string {
			if folded() {
				return fmt.Sprintf(open, r.path)
			}
			return fmt.Sprintf(shut, r.path)
		}, func() { fold(r.path, !slices.Contains(state.Peek().Collapsed, r.path)) })
		ui.Icon(icons.Must("file-text")).Style(s.Size(16, 16), s.NoShrink(true), s.TextColor(k.TextMuted))
		ui.Text(r.path).Style(s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		CodeCaption(fmt.Sprint(r.count)).Style(s.NoShrink(true))
		return
	}
	m := r.hit
	CodeMono(fmt.Sprint(m.Line)).Style(s.Width(codeTextWidth("99999")), s.TextColor(k.TextMuted), s.NoShrink(true), s.Margin(0, 0, 0, 28))
	from := max(0, m.Start-40)
	before := strings.TrimLeft(m.Text[from:m.Start], " \t")
	if from > 0 {
		before = "…" + before
	}
	ui.RichText(func() {
		ui.Spans(func() []ui.Span {
			return []ui.Span{{Text: before}, {Text: m.Text[m.Start:m.End], Style: codeMatchLook()}, {Text: m.Text[m.End:]}}
		})
	}).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
}
