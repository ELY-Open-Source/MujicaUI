package chat

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// sourceRow is a source and its 1-based number, which citations name.
type sourceRow struct {
	n   int
	src Source
}

// SourcesPanel lists citations and scrolls to activated sources; onOpen takes the opened 1-based number. It grows to fill its container, which needs a height.
func SourcesPanel[V ui.ListValue[Source]](sources V, st *CitationState, onOpen func(n int)) ui.Element {
	if st == nil {
		panic("mujica: SourcesPanel needs a state whose Active is 0 or a listed source")
	}
	if core.IsNil(sources) {
		panic("mujica: SourcesPanel requires non-nil sources")
	}
	if onOpen == nil {
		panic("mujica: SourcesPanel requires non-nil onOpen")
	}
	read := core.List[Source](sources)
	rows := ui.NewMemoFunc(func() []sourceRow {
		all := read()
		out := make([]sourceRow, len(all))
		for i, src := range all {
			out[i] = sourceRow{i + 1, src}
		}
		return out
	}, func(_, _ []sourceRow) bool { return false })
	count := func() int { return len(rows.Get()) }
	ui.Effect(func() {
		if a := st.Active.Get(); a < 0 || a > count() {
			panic("mujica: SourcesPanel needs a state whose Active is 0 or a listed source")
		}
	})
	k := core.Tokens()
	u := core.Density().Unit()
	root := ui.Column().Style(s.Gap(u*2), s.Grow(1), s.MinHeight(0)).Role(ui.RoleList).Label(core.Msg("sources_panel.label"))
	return root.Children(func() {
		ui.Text(func() string { return fmt.Sprintf("%s (%d)", core.Msg("sources_panel.label"), count()) }).
			Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600))
		ui.Show(func() bool { return count() == 0 }, func() {
			ui.Text(core.Msg("sources_panel.empty")).Style(s.TextColor(k.TextMuted))
		}, func() {
			list := ui.List(rows, func(r sourceRow) int { return r.n }, func(r sourceRow, _ ui.ListRow) {
				card := SourceCard(r.n, r.src, st, func() { onOpen(r.n) })
				card.Style(s.MinHeight(core.Density().ControlHeight())).Role(ui.RoleListItem)
			})
			list.Style(s.Grow(1), s.MinHeight(0), s.Gap(u*2))
			type spot struct {
				active int
				click  uint64
			}
			ui.Watch(func() spot { return spot{st.Active.Get(), st.locate.Get()} }, func(now, _ spot) {
				if now.active > 0 && now.active <= ui.Untrack(count) {
					list.ScrollTo(now.active-1, 0)
					slog.Debug("mujica: sources_panel locate", "source", now.active)
				}
			})
		})
	})
}
