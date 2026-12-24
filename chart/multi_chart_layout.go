package chart

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChartCell holds one chart's symbol, interval, and window.
type ChartCell struct {
	Symbol   string
	Interval Interval
	View     MarketView
}

// MultiChartState preserves six cells across layout changes.
type MultiChartState struct {
	// Count is 1, 2, 4 or 6; zero is 1.
	Count int
	// Cells preserve their settings while hidden.
	Cells  [6]ChartCell
	Active int
}

// MultiChartLayoutOptions configure a MultiChartLayout.
type MultiChartLayoutOptions struct {
	// Height of the grid; zero is 480.
	Height float32
}

// multiChartColumns is the grid's width for each Count.
var multiChartColumns = map[int]int{1: 1, 2: 2, 4: 2, 6: 3}

// MultiChartLayout builds 1, 2, 4, or 6 independent charts; cell edits its cell's signal.
func MultiChartLayout(state *ui.Signal[MultiChartState], opts MultiChartLayoutOptions, cell func(i int, cell *ui.Signal[ChartCell])) ui.Element {
	if state == nil || cell == nil {
		panic("mujica: MultiChartLayout needs a state and a cell builder")
	}
	if opts.Height < 0 {
		panic("mujica: MultiChartLayout Height must be non-negative")
	}
	count := func() int { return cmp.Or(state.Get().Count, 1) }
	ui.Effect(func() {
		n := count()
		if multiChartColumns[n] == 0 {
			panic(fmt.Sprintf("mujica: MultiChartLayout Count %d must be 1, 2, 4 or 6", n))
		}
		if a := state.Get().Active; a < 0 || a >= n {
			panic(fmt.Sprintf("mujica: MultiChartLayout Active %d outside %d cells", a, n))
		}
	})
	u := core.Density().Unit()
	h := cmp.Or(opts.Height, 480)
	root := ui.Column().Style(s.Gap(u*2), s.Width(s.Fill))
	return root.Children(func() {
		sel := ui.NewSignalFunc([]int{cmp.Or(state.Peek().Count, 1)}, slices.Equal[[]int])
		ui.Watch(count, func(n, _ int) { sel.Set([]int{n}) })
		var items []input.ToggleItem[int]
		for _, n := range []int{1, 2, 4, 6} {
			items = append(items, input.ToggleItem[int]{Value: n, Label: fmt.Sprint(n), Name: fmt.Sprintf(core.Msg("multi_chart_layout.count"), n)})
		}
		ui.Row().Children(func() {
			group := input.ToggleGroup(sel, items, input.ToggleGroupOptions{Label: core.Msg("multi_chart_layout.label")})
			group.OnChange(func() {
				st := state.Peek()
				st.Count = sel.Peek()[0]
				st.Active = min(st.Active, st.Count-1)
				state.Set(st)
				slog.Debug("mujica: multi_chart_layout count", "count", st.Count)
				root.SetChanged()
			})
		})
		grid := ui.Box().Style(s.Columns(func() s.TrackList { return s.Repeat(multiChartColumns[count()], s.Fr(1)) }),
			s.Gap(u*2), s.Height(h), s.Width(s.Fill))
		grid.Children(func() {
			cells := func() []int { return []int{0, 1, 2, 3, 4, 5}[:count()] }
			ui.For(cells, func(i int) int { return i }, func(i int) {
				height := func() float32 {
					cols := multiChartColumns[count()]
					rows := (count() + cols - 1) / cols
					return (h - u*2*float32(rows-1)) / float32(rows)
				}
				multiChartCell(root, state, i, height, cell)
			})
		})
	})
}

// multiChartCell frames cell i and marks it active as it is used.
func multiChartCell(root ui.Element, state *ui.Signal[MultiChartState], i int, height func() float32, cell func(int, *ui.Signal[ChartCell])) {
	k := core.Tokens()
	u := core.Density().Unit()
	own := ui.NewSignal(state.Peek().Cells[i])
	ui.Watch(func() ChartCell { return state.Get().Cells[i] }, func(v, _ ChartCell) { own.Set(v) })
	ui.Watch(own.Get, func(v, _ ChartCell) {
		st := state.Peek()
		st.Cells[i] = v
		state.Set(st)
	})
	active := func() bool { return state.Get().Active == i && state.Get().Count > 1 }
	box := ui.Column().Role(ui.RoleGroup).
		Label(func() string { return fmt.Sprintf(core.Msg("multi_chart_layout.cell"), i+1, own.Get().Symbol) })
	box.Style(s.MinWidth(0), s.MinHeight(0), s.Height(height), s.Padding(u*2), s.Background(k.Surface), s.Radius(theme.CardRadius), s.Overflow(s.Clip),
		s.BorderWidth(func() float32 {
			if active() {
				return 2
			}
			return theme.BorderWidth
		}),
		s.BorderColor(func() s.Color {
			if active() {
				return k.AccentText
			}
			return k.Border
		}))
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if st := state.Peek(); st.Active == i && st.Count > 1 {
			internal.Frame(p, r, 3, 5, k.Ornament)
		}
	})
	ui.Effect(func() {
		active()
		box.Repaint()
	})
	off := core.Disabled(box)
	use := func() {
		if st := state.Peek(); !off() && st.Active != i {
			st.Active = i
			state.Set(st)
			root.SetChanged()
		}
	}
	box.OnClick(use)
	ui.Watch(box.FocusWithin, func(in, _ bool) {
		if in {
			use()
		}
	})
	box.Children(func() { cell(i, own) })
}
