package finance

import (
	"cmp"
	"fmt"
	"log/slog"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// OrderStatus is where an order stands.
type OrderStatus int

const (
	OrderOpen OrderStatus = iota
	OrderPartial
	OrderFilled
	OrderCanceled
	OrderRejected
)

// working reports an order that can still fill.
func (s OrderStatus) working() bool { return s == OrderOpen || s == OrderPartial }

// OrderRow is one order; ID must be stable across updates.
type OrderRow struct {
	ID, Symbol string
	Side       OrderSide
	Type       OrderType
	Price      float64
	Quantity   float64
	Filled     float64
	Status     OrderStatus
}

// OrderFilter picks which orders an OrderTable shows.
type OrderFilter int

const (
	OrdersAll OrderFilter = iota
	OrdersWorking
	OrdersFilled
	OrdersClosed
)

func (f OrderFilter) keeps(s OrderStatus) bool {
	switch f {
	case OrdersWorking:
		return s.working()
	case OrdersFilled:
		return s == OrderFilled
	case OrdersClosed:
		return s == OrderCanceled || s == OrderRejected
	}
	return true
}

// OrderTableOptions configure an OrderTable.
type OrderTableOptions struct {
	// Decimals of prices and quantities; zero means 2 and 0.
	Decimals, QuantityDecimals int
	// Version follows and must change when rows change in place.
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// Sort, Search, Hidden and Layout are the table's, as a DataTable's.
	Sort   *ui.Signal[ui.SortOrder]
	Search func() string
	Hidden *ui.Set[string]
	Layout *ui.Signal[ui.TableLayout]
	// OnAction runs with the ID of the order to cancel.
	OnAction func(id string)
	OnSubmit func(r OrderRow)
	OnSort   func(order ui.SortOrder)
	OnRetry  func()
}

// OrderTable lists orders with filter, progress and Cancel.
func OrderTable[V ui.ListValue[OrderRow]](filter *ui.Signal[OrderFilter], selected *ui.Signal[string], rows V, opts OrderTableOptions) ui.Element {
	dec := core.PriceDecimals("OrderTable", opts.Decimals)
	if opts.QuantityDecimals < 0 {
		panic("mujica: OrderTable with negative QuantityDecimals")
	}
	if filter == nil {
		panic("mujica: OrderTable requires non-nil filter")
	}
	if selected == nil {
		panic("mujica: OrderTable requires non-nil selected")
	}
	qd := opts.QuantityDecimals
	read, version := core.List[OrderRow](rows), opts.Version
	shown := ui.NewMemoFunc(func() []OrderRow {
		if version != nil {
			version()
		}
		f := filter.Get()
		var out []OrderRow
		if read == nil {
			return out
		}
		for _, o := range read() {
			if o.Quantity <= 0 || o.Filled < 0 || o.Filled > o.Quantity {
				panic(fmt.Sprintf("mujica: OrderTable order %s fills %v of %v", o.ID, o.Filled, o.Quantity))
			}
			if f.keeps(o.Status) {
				out = append(out, o)
			}
		}
		return out
	}, nil)
	text := func(id, key string, t func(OrderRow) string) data.DataColumn[OrderRow] {
		return data.DataColumn[OrderRow]{ID: id, Title: core.Msg(key), Sortable: true, Text: t,
			Compare: func(a, b OrderRow) int { return cmp.Compare(t(a), t(b)) }}
	}
	sides := map[OrderSide]string{SideBuy: core.Msg("order_entry.side1"), SideSell: core.Msg("order_entry.side2")}
	var types [4]string
	for t := range types {
		types[t] = core.Msg(fmt.Sprintf("order_entry.type%d", t))
	}
	var statuses [5]string
	for t := range statuses {
		statuses[t] = core.Msg(fmt.Sprintf("order_table.status%d", t))
	}
	market, cancel := core.Msg("order_table.market"), core.Msg("order_table.cancel")
	filled := func(o OrderRow) string {
		return data.StatisticFormat(o.Filled, qd) + " / " + data.StatisticFormat(o.Quantity, qd)
	}
	cols := []data.DataColumn[OrderRow]{
		text("symbol", "position_table.symbol", func(o OrderRow) string { return o.Symbol }),
		{ID: "side", Title: core.Msg("order_table.side"), Text: func(o OrderRow) string { return sides[o.Side] },
			Cell: func(o OrderRow) { tradingSide(o.Side) }},
		text("type", "order_entry.type", func(o OrderRow) string { return types[o.Type] }),
		{ID: "price", Title: core.Msg("order_book.price"), Align: s.End, Sortable: true,
			Compare: func(a, b OrderRow) int { return cmp.Compare(a.Price, b.Price) },
			Text: func(o OrderRow) string {
				if o.Type == OrderMarket {
					return market
				}
				return data.StatisticFormat(o.Price, dec)
			}},
		{ID: "filled", Title: core.Msg("order_table.filled"), Width: 140, Text: filled,
			Cell: func(o OrderRow) { orderTableProgress(o, filled(o)) }},
		text("status", "order_table.status", func(o OrderRow) string { return statuses[o.Status] }),
		{ID: "action", Title: core.Msg("position_table.action"), Width: 96, Text: func(OrderRow) string { return "" },
			Cell: func(o OrderRow) {
				if !o.Status.working() {
					return
				}
				input.Button(cancel, func() {
					slog.Debug("mujica: order_table cancel")
					if opts.OnAction != nil {
						opts.OnAction(o.ID)
					}
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}).Label(cancel + " " + o.Symbol).Style(s.NoShrink(true))
			}},
	}
	var segs []navigation.Segment
	for f := OrdersAll; f <= OrdersClosed; f++ {
		segs = append(segs, navigation.Segment{ID: strconv.Itoa(int(f)), Label: core.Msg(fmt.Sprintf("order_table.filter%d", f))})
	}
	at := ui.NewSignal(strconv.Itoa(int(filter.Peek())))
	ui.Watch(filter.Get, func(f, _ OrderFilter) { at.Set(strconv.Itoa(int(f))) })
	empty := core.Msg("order_table.empty")
	root := ui.Column().Style(s.Gap(core.Density().Unit()*2), s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	return root.Children(func() {
		seg := navigation.SegmentedControl(at, segs, navigation.SegmentedControlOptions{Label: core.Msg("order_table.filter")})
		seg.OnChange(func() {
			n, err := strconv.Atoi(at.Peek())
			if err != nil {
				panic(err)
			}
			filter.Set(OrderFilter(n))
			slog.Debug("mujica: order_table filter", "filter", n)
			root.SetChanged()
		})
		t := data.DataTable(selected, shown.Get, data.DataTableOptions[OrderRow, string]{Columns: cols, Key: func(o OrderRow) string { return o.ID },
			Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
			Sort: opts.Sort, Filter: opts.Search, Hidden: opts.Hidden, Layout: opts.Layout,
			OnSubmit: opts.OnSubmit, OnSort: opts.OnSort, OnRetry: opts.OnRetry})
		t.Style(s.Grow(1)).OnChange(func() { root.SetChanged() })
	})
}

// orderTableProgress shows the filled share as bar and count.
func orderTableProgress(o OrderRow, count string) {
	k := core.Tokens()
	share := float32(o.Filled / o.Quantity)
	ui.Row().Style(s.Gap(core.Density().Unit()*2), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		ui.Box().Style(s.Size(s.Length(48), s.Length(6)), s.NoShrink(true)).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(r, k.SurfaceHover, theme.ControlRadius)
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * share, H: r.H}, k.AccentText, theme.ControlRadius)
		})
		ui.Text(count).Style(s.FontFeatures("tnum"), s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
	})
}

// tradingSide names a side with its arrow and trend color.
func tradingSide(side OrderSide) {
	ui.Row().Style(s.Gap(2), s.Align(s.Center), s.TextColor(core.TrendColor(side.sign()))).Children(func() {
		ui.Icon(core.TrendIcon(side.sign())).Style(s.Size(s.Length(12), s.Length(12)))
		ui.Text(core.Msg(fmt.Sprintf("order_entry.side%d", side))).Style(s.FontWeight(600), s.SingleLine(true))
	})
}
