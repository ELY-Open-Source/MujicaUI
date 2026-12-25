package finance

import (
	"cmp"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// FillRow is one of the account's fills; ID is stable.
type FillRow struct {
	ID       string
	Time     time.Time
	Symbol   string
	Side     OrderSide
	Price    float64
	Quantity float64
	Fee      float64
}

// TradeHistoryTableOptions configure a TradeHistoryTable.
type TradeHistoryTableOptions struct {
	// Decimals of prices and quantities; zero means 2 and 0.
	Decimals, QuantityDecimals int
	// Version must change when rows change in place.
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r FillRow)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
	// Selected, Sort, Hidden and Layout are the table's state; nil keeps it inside.
	Selected *ui.Signal[string]
	Sort     *ui.Signal[ui.SortOrder]
	Hidden   *ui.Set[string]
	Layout   *ui.Signal[ui.TableLayout]
	// OnExport takes the range's fills.
	OnExport func(rows []FillRow)
}

// TradeHistoryTable lists fills by date range, with export; a zero range keeps all.
func TradeHistoryTable[V ui.ListValue[FillRow]](dates *ui.Signal[datetime.DateRange], rows V, opts TradeHistoryTableOptions) ui.Element {
	if dates == nil {
		panic("mujica: TradeHistoryTable requires non-nil dates")
	}
	dec := core.PriceDecimals("TradeHistoryTable", opts.Decimals)
	if opts.QuantityDecimals < 0 {
		panic("mujica: TradeHistoryTable with negative QuantityDecimals")
	}
	if core.IsNil(rows) {
		panic("mujica: TradeHistoryTable requires non-nil rows")
	}
	read := core.List[FillRow](rows)
	shown := ui.NewMemoFunc(func() []FillRow {
		if opts.Version != nil {
			opts.Version()
		}
		all, rng := read(), dates.Get()
		out := make([]FillRow, 0, len(all))
		for _, f := range all {
			if d := core.DateOf(f.Time); rng.IsZero() || d.Compare(rng.Start) >= 0 && d.Compare(rng.End) <= 0 {
				out = append(out, f)
			}
		}
		return out
	}, nil)
	num := func(id, key string, dp int, v func(FillRow) float64) data.DataColumn[FillRow] {
		return data.DataColumn[FillRow]{ID: id, Title: core.Msg(key), Align: s.End, Sortable: true,
			Compare: func(a, b FillRow) int { return cmp.Compare(v(a), v(b)) },
			Text:    func(f FillRow) string { return data.StatisticFormat(v(f), dp) }}
	}
	sides := map[OrderSide]string{SideBuy: core.Msg("order_entry.side1"), SideSell: core.Msg("order_entry.side2")}
	cols := []data.DataColumn[FillRow]{
		{ID: "time", Title: core.Msg("trade_history_table.time"), Sortable: true, Width: 180,
			Compare: func(a, b FillRow) int { return a.Time.Compare(b.Time) },
			Text:    func(f FillRow) string { return f.Time.Format("2006-01-02 15:04:05") }},
		{ID: "symbol", Title: core.Msg("position_table.symbol"), Sortable: true,
			Compare: func(a, b FillRow) int { return cmp.Compare(a.Symbol, b.Symbol) },
			Text:    func(f FillRow) string { return f.Symbol }},
		{ID: "side", Title: core.Msg("order_table.side"), Text: func(f FillRow) string { return sides[f.Side] },
			Cell: func(f FillRow) { tradingSide(f.Side) }},
		num("price", "order_book.price", dec, func(f FillRow) float64 { return f.Price }),
		num("qty", "order_entry.quantity", opts.QuantityDecimals, func(f FillRow) float64 { return f.Quantity }),
		num("fee", "trade_history_table.fee", dec, func(f FillRow) float64 { return f.Fee }),
	}
	selected := opts.Selected
	if selected == nil {
		selected = ui.NewSignal("")
	}
	d := core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()*2), s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	secondary := func() input.ButtonVariant { return input.Secondary }
	ghost := func() input.ButtonVariant { return input.Ghost }
	upload := icons.Must("upload")
	empty := core.Msg("trade_history_table.empty")
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
			datetime.DateRangePicker(dates, datetime.DateRangePickerOptions{Label: core.Msg("trade_history_table.range")}).OnChange(func() {
				slog.Debug("mujica: trade_history_table range", "days", dates.Peek().Days())
				root.SetChanged()
			})
			all := core.Msg("trade_history_table.all")
			ui.Show(func() bool { return !dates.Get().IsZero() }, func() {
				input.Button(all, func() {
					dates.Set(datetime.DateRange{})
					root.SetChanged()
				}, input.ButtonOptions{Variant: ghost})
			})
			ui.Box().Style(s.Grow(1))
			input.Button(core.Msg("trade_history_table.export"), func() {
				out := shown.Get()
				slog.Debug("mujica: trade_history_table export", "rows", len(out))
				if opts.OnExport != nil {
					opts.OnExport(out)
				}
			}, input.ButtonOptions{Variant: secondary, Icon: func() *ui.SVG { return upload }}).Disabled(func() bool { return len(shown.Get()) == 0 })
		})
		t := data.DataTable(selected, shown, data.DataTableOptions[FillRow, string]{Columns: cols, Key: func(f FillRow) string { return f.ID },
			Sort: opts.Sort, Hidden: opts.Hidden, Layout: opts.Layout, Version: opts.Version,
			Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
			OnSubmit: opts.OnSubmit, OnSort: opts.OnSort, OnRetry: opts.OnRetry})
		t.Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
	})
}
