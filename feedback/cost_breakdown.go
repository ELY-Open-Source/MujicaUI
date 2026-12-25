package feedback

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CostItem is the usage and cost of one call.
type CostItem struct {
	Model, Tool, Step string
	InputTokens       int
	OutputTokens      int
	Cost              float64
}

// CostGroup chooses what a CostBreakdown sums by.
type CostGroup int

const (
	CostByModel CostGroup = iota
	CostByTool
	CostByStep
)

// CostBreakdownOptions configure a CostBreakdown.
type CostBreakdownOptions struct {
	// GroupBy follows; nil is CostByModel.
	GroupBy func() CostGroup
	// Version follows and changes when items are edited in place.
	Version func() int
	// Currency precedes amounts; empty means "$".
	Currency string
	// Decimals of amounts; zero means 2.
	Decimals int
	// Sort is the table's order; nil is the table's own.
	Sort *ui.Signal[ui.SortOrder]
	// OnSubmit runs on Enter or a double click on a group.
	OnSubmit func(name string)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}

type costRow struct {
	name          string
	calls         int
	input, output int
	cost          float64
}

type costSums struct {
	rows  []costRow
	total costRow
}

// CostBreakdown totals grouped costs; selected is the chosen group. Give the element a height.
func CostBreakdown[V ui.ListValue[CostItem]](selected *ui.Signal[string], items V, opts CostBreakdownOptions) ui.Element {
	const invalid = "mujica: CostBreakdown needs a known GroupBy and non-negative Decimals"
	if opts.Decimals < 0 {
		panic(invalid)
	}
	if selected == nil {
		panic("mujica: CostBreakdown requires non-nil selected")
	}
	if core.IsNil(items) {
		panic("mujica: CostBreakdown requires non-nil items")
	}
	cur, dec := opts.Currency, opts.Decimals
	if cur == "" {
		cur = "$"
	}
	if dec == 0 {
		dec = 2
	}
	read, group, version := core.List[CostItem](items), option(opts.GroupBy), option(opts.Version)
	by := ui.NewMemo(func() CostGroup {
		g := group()
		if g < CostByModel || g > CostByStep {
			panic(invalid)
		}
		return g
	})
	unnamed := core.Msg("cost_breakdown.unnamed")
	sums := ui.NewMemoFunc(func() *costSums {
		version()
		all := read()
		rows, total := costSum(all, by.Get(), unnamed)
		slog.Debug("mujica: cost breakdown sum", "items", len(all), "groups", len(rows))
		return &costSums{rows, total}
	}, nil)
	money := func(v float64) string { return cur + strconv.FormatFloat(v, 'f', dec, 64) }
	count := func(n int) string { return strconv.Itoa(n) }
	share := func(r costRow) float64 {
		total := ui.Untrack(sums.Get).total.cost
		if total == 0 {
			return 0
		}
		return r.cost / total
	}
	k := core.Tokens()
	u := core.Density().Unit()
	titles := []string{core.Msg("cost_breakdown.model"), core.Msg("cost_breakdown.tool"), core.Msg("cost_breakdown.step")}
	calls, input, output, cost := core.Msg("cost_breakdown.calls"), core.Msg("cost_breakdown.input"), core.Msg("cost_breakdown.output"), core.Msg("cost_breakdown.cost")
	empty, totalName := core.Msg("cost_breakdown.empty"), core.Msg("cost_breakdown.total_name")
	totalWord, tokens := core.Msg("cost_breakdown.total"), core.Msg("cost_breakdown.tokens")
	cell := func(r costRow) {
		ui.Row().Style(s.Grow(1), s.Gap(u*2), s.Align(s.Center)).Children(func() {
			f := share(r)
			ui.Box().Style(s.Height(6), s.Grow(1), s.Radius(1), s.Background(k.Border)).Role(ui.RoleNone).Draw(func(p *ui.Painter, b ui.Rect) {
				p.Fill(ui.Rect{X: b.X, Y: b.Y, W: b.W * float32(f), H: b.H}, k.AccentText, 1)
			})
			ui.Text(money(r.cost)).Style(s.FontFeatures("tnum"), s.Shrink(0))
			ui.Text(fmt.Sprintf("%.0f%%", 100*f)).Style(s.FontFeatures("tnum"), s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.Width(36), s.TextAlign(s.End), s.Shrink(0))
		})
	}
	var submit func(costRow)
	if opts.OnSubmit != nil {
		submit = func(r costRow) { opts.OnSubmit(r.name) }
	}
	col := ui.Column().Style(s.Align(s.Stretch), s.Gap(u*2))
	return col.Children(func() {
		ui.DynamicOn(by.Get, func(g CostGroup) {
			cols := []data.DataColumn[costRow]{
				{ID: "name", Title: titles[g], Sortable: true, Compare: func(a, b costRow) int { return cmp.Compare(a.name, b.name) }, Text: func(r costRow) string { return r.name }},
				{ID: "calls", Title: calls, Width: 80, Align: s.End, Sortable: true, Compare: func(a, b costRow) int { return cmp.Compare(a.calls, b.calls) }, Text: func(r costRow) string { return count(r.calls) }},
				{ID: "input", Title: input, Width: 120, Align: s.End, Sortable: true, Compare: func(a, b costRow) int { return cmp.Compare(a.input, b.input) }, Text: func(r costRow) string { return count(r.input) }},
				{ID: "output", Title: output, Width: 130, Align: s.End, Sortable: true, Compare: func(a, b costRow) int { return cmp.Compare(a.output, b.output) }, Text: func(r costRow) string { return count(r.output) }},
				{ID: "cost", Title: cost, Width: 160, Sortable: true, Compare: func(a, b costRow) int { return cmp.Compare(a.cost, b.cost) },
					Text: func(r costRow) string { return money(r.cost) }, Cell: cell},
			}
			t := data.DataTable(selected, func() []costRow { return sums.Get().rows }, data.DataTableOptions[costRow, string]{Columns: cols,
				Key: func(r costRow) string { return r.name }, Empty: func() string { return empty }, Sort: opts.Sort,
				OnSubmit: submit, OnSort: opts.OnSort})
			t.Style(s.Grow(1))
			t.OnChange(func() { col.SetChanged() })
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(u*4), s.Padding(u*2, u*3), s.Background(k.Background), s.Radius(theme.ControlRadius)).Role(ui.RoleStatus).
			Label(func() string {
				t := sums.Get().total
				return fmt.Sprintf(totalName, money(t.cost), t.calls)
			}).Children(func() {
			ui.Text(totalWord).Style(s.Font(theme.SerifFont), s.FontWeight(600), s.Grow(1))
			ui.Text(func() string {
				t := sums.Get().total
				return fmt.Sprintf(tokens, t.input, t.output)
			}).Style(s.FontFeatures("tnum"), s.TextColor(k.TextMuted))
			ui.Text(func() string { return money(sums.Get().total.cost) }).Style(s.FontWeight(700), s.FontFeatures("tnum"))
		})
	})
}

// costSum totals items per group, in order of first appearance.
func costSum(items []CostItem, by CostGroup, unnamed string) ([]costRow, costRow) {
	var rows []costRow
	at := map[string]int{}
	var total costRow
	for _, it := range items {
		if it.InputTokens < 0 || it.OutputTokens < 0 || it.Cost < 0 || math.IsNaN(it.Cost) || math.IsInf(it.Cost, 0) {
			panic("mujica: CostItem needs non-negative, finite counts and cost")
		}
		name := []string{it.Model, it.Tool, it.Step}[by]
		if name == "" {
			name = unnamed
		}
		i, ok := at[name]
		if !ok {
			i = len(rows)
			at[name] = i
			rows = append(rows, costRow{name: name})
		}
		for _, r := range []*costRow{&rows[i], &total} {
			if r.input > math.MaxInt-it.InputTokens || r.output > math.MaxInt-it.OutputTokens || math.IsInf(r.cost+it.Cost, 0) {
				panic("mujica: CostBreakdown total exceeds numeric range")
			}
			r.calls++
			r.input += it.InputTokens
			r.output += it.OutputTokens
			r.cost += it.Cost
		}
	}
	return rows, total
}
