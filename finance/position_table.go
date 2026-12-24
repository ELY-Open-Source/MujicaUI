package finance

import (
	"cmp"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// PositionRow is one holding; ID must be stable across updates.
type PositionRow struct {
	ID, Symbol string
	Quantity   float64
	AvgCost    float64
	Price      float64
}

// MarketValue is the quantity at the last price.
func (p PositionRow) MarketValue() float64 { return p.Quantity * p.Price }

// Unrealized is the floating profit against the average cost.
func (p PositionRow) Unrealized() float64 { return (p.Price - p.AvgCost) * p.Quantity }

// UnrealizedPercent is the floating profit as a percent of cost.
func (p PositionRow) UnrealizedPercent() float64 {
	if p.AvgCost == 0 {
		return 0
	}
	return (p.Price - p.AvgCost) / p.AvgCost * 100
}

// PositionTableOptions configure a PositionTable.
type PositionTableOptions struct {
	// Decimals of prices and amounts; zero means 2.
	Decimals int
	// Version follows and must change when rows change in place.
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// Sort, Filter, Hidden and Layout are the table's, as a DataTable's.
	Sort   *ui.Signal[ui.SortOrder]
	Filter func() string
	Hidden *ui.Set[string]
	Layout *ui.Signal[ui.TableLayout]
	// OnAction runs with the ID of the row to close.
	OnAction func(id string)
	OnSubmit func(r PositionRow)
	OnSort   func(order ui.SortOrder)
	OnRetry  func()
}

// PositionTable lists holdings with floating profit and Close.
func PositionTable[V ui.ListValue[PositionRow]](selected *ui.Signal[string], rows V, opts PositionTableOptions) ui.Element {
	dec := core.PriceDecimals("PositionTable", opts.Decimals)
	if selected == nil {
		panic("mujica: PositionTable requires non-nil selected")
	}
	num := func(id, key string, v func(PositionRow) float64) data.DataColumn[PositionRow] {
		return data.DataColumn[PositionRow]{ID: id, Title: core.Msg(key), Align: s.End, Sortable: true,
			Compare: func(a, b PositionRow) int { return cmp.Compare(v(a), v(b)) },
			Text:    func(p PositionRow) string { return data.StatisticFormat(v(p), dec) }}
	}
	pnl := num("pnl", "position_table.pnl", PositionRow.Unrealized)
	pnl.Cell = func(p PositionRow) { tradingSigned(p.Unrealized(), data.StatisticSigned(p.Unrealized(), dec)) }
	pct := num("pct", "position_table.pnl_percent", PositionRow.UnrealizedPercent)
	pct.Cell = func(p PositionRow) {
		tradingSigned(p.UnrealizedPercent(), data.StatisticSigned(p.UnrealizedPercent(), 2)+"%")
	}
	closing := core.Msg("position_table.close")
	cols := []data.DataColumn[PositionRow]{
		{ID: "symbol", Title: core.Msg("position_table.symbol"), Sortable: true,
			Compare: func(a, b PositionRow) int { return cmp.Compare(a.Symbol, b.Symbol) },
			Text:    func(p PositionRow) string { return p.Symbol }},
		num("qty", "position_table.quantity", func(p PositionRow) float64 { return p.Quantity }),
		num("cost", "position_table.cost", func(p PositionRow) float64 { return p.AvgCost }),
		num("price", "position_table.price", func(p PositionRow) float64 { return p.Price }),
		num("value", "position_table.value", PositionRow.MarketValue),
		pnl, pct,
		{ID: "action", Title: core.Msg("position_table.action"), Width: 96,
			Text: func(PositionRow) string { return "" },
			Cell: func(p PositionRow) {
				input.Button(closing, func() {
					slog.Debug("mujica: position_table close")
					if opts.OnAction != nil {
						opts.OnAction(p.ID)
					}
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}).Label(closing + " " + p.Symbol)
			}},
	}
	empty := core.Msg("position_table.empty")
	root := ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	return root.Children(func() {
		t := data.DataTable(selected, rows, data.DataTableOptions[PositionRow, string]{Columns: cols, Key: func(p PositionRow) string { return p.ID },
			Version: opts.Version, Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
			Sort: opts.Sort, Filter: opts.Filter, Hidden: opts.Hidden, Layout: opts.Layout,
			OnSubmit: opts.OnSubmit, OnSort: opts.OnSort, OnRetry: opts.OnRetry})
		t.Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
	})
}

// tradingSigned shows a signed amount with its arrow.
func tradingSigned(v float64, text string) {
	sign := core.TrendSign(v)
	ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Justify(s.End), s.Width(s.Fill), s.TextColor(core.TrendColor(sign))).Children(func() {
		ui.Icon(core.TrendIcon(sign)).Style(s.Size(s.Length(12), s.Length(12)))
		ui.Text(text).Style(s.FontFeatures("tnum"), s.FontWeight(600), s.SingleLine(true))
	})
}
