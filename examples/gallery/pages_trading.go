package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/finance"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

const tradingCategory = "Trading"

// tradingTrend shows the rise-color switch and applies it to view.
func tradingTrend(redUp *ui.Signal[bool], log func(string), view func()) {
	input.Checkbox(redUp, "Red means up (China)", input.CheckboxOptions{}).OnChange(func() { log(fmt.Sprintf("red up %v", redUp.Peek())) })
	core.UseTrend(func() core.Trend {
		if redUp.Get() {
			return core.RedUp
		}
		return core.GreenUp
	}, view)
}

// tradingAction is a demo button at its natural width.
func tradingAction(label string, action func()) {
	ui.Row().Children(func() { input.Button(label, action, input.ButtonOptions{Variant: c1Secondary}) })
}

// tradingSlider is a labelled slider that logs its value with format.
func tradingSlider(value *ui.Signal[float64], label, format string, lo, hi, step float64, log func(string)) {
	input.Slider(value, input.SliderOptions{Min: lo, Max: hi, Step: step, Label: label, ShowValue: true}).
		OnChange(func() { log(fmt.Sprintf(format, value.Peek())) })
}

// tradingWidth holds body at width DIPs.
func tradingWidth(width float32, body func()) {
	ui.Box().Style(s.Width(width)).Children(body)
}

// tradingBook is a deterministic book around mid, moved by step.
func tradingBook(mid float64, step int) finance.OrderBookData {
	var b finance.OrderBookData
	for i := range 12 {
		w := float64((i*7+step*3)%11 + 1)
		b.Bids = append(b.Bids, finance.BookLevel{Price: math.Round((mid-0.01*float64(i+1))*100) / 100, Size: w * 10})
		b.Asks = append(b.Asks, finance.BookLevel{Price: math.Round((mid+0.01*float64(i))*100) / 100, Size: float64((i*5+step)%9+1) * 10})
	}
	b.Version = step
	return b
}

var tradingPages = []page{
	{ID: "161", Name: "TickerTape", ZhName: "行情滚动条", Category: tradingCategory, Code: tradingCode["TickerTape"], Demo: tradingTickerDemo,
		Keys: "Tab focuses the tape, which pauses it. With reduced motion, Left and Right turn pages."},
	{ID: "162", Name: "QuoteCard", ZhName: "报价卡片", Category: tradingCategory, Code: tradingCode["QuoteCard"], Demo: tradingQuoteDemo,
		Keys: "The card takes no focus; controls in its chart slot do."},
	{ID: "163", Name: "PriceText", ZhName: "价格文本", Category: tradingCategory, Code: tradingCode["PriceText"], Demo: tradingPriceDemo,
		Keys: "Display only."},
	{ID: "164", Name: "PriceChangeBadge", ZhName: "涨跌徽标", Category: tradingCategory, Code: tradingCode["PriceChangeBadge"], Demo: tradingBadgeDemo,
		Keys: "Display only; the name reads the direction and values."},
	{ID: "165", Name: "OrderBook", ZhName: "盘口", Category: tradingCategory, Code: tradingCode["OrderBook"], Demo: tradingBookDemo,
		Keys: "Tab into the levels, Up and Down move, Enter picks a price."},
	{ID: "166", Name: "Level2Quotes", ZhName: "多档行情", Category: tradingCategory, Code: tradingCode["Level2Quotes"], Demo: tradingLevel2Demo,
		Keys: "Display only; each row reads its level, price, size and orders."},
	{ID: "167", Name: "TimeAndSales", ZhName: "逐笔成交", Category: tradingCategory, Code: tradingCode["TimeAndSales"], Demo: tradingTapeDemo,
		Keys: "Tab to Pause and the list; Up and Down move in the list."},
	{ID: "168", Name: "DepthLadder", ZhName: "价格阶梯", Category: tradingCategory, Code: tradingCode["DepthLadder"], Demo: tradingLadderDemo,
		Keys: "Arrows move between cells, Enter orders, Page Up and Page Down scroll, the wheel steps a tick."},
	{ID: "169", Name: "SpreadIndicator", ZhName: "价差指示", Category: tradingCategory, Code: tradingCode["SpreadIndicator"], Demo: tradingSpreadDemo,
		Keys: "Display only."},
	{ID: "170", Name: "BidAskBar", ZhName: "买卖力量条", Category: tradingCategory, Code: tradingCode["BidAskBar"], Demo: tradingBarDemo,
		Keys: "Display only; read as a meter."},
	{ID: "171", Name: "OrderEntry", ZhName: "下单面板", Category: tradingCategory, Code: tradingCode["OrderEntry"], Demo: tradingEntryDemo,
		Keys: "Tab through side, type and fields; Up and Down step numbers; a failed submit focuses the first error."},
	{ID: "172", Name: "QuickTradeButtons", ZhName: "快速交易按钮", Category: tradingCategory, Code: tradingCode["QuickTradeButtons"], Demo: tradingQuickDemo,
		Keys: "Enter or Space trades; with Confirm, Enter in the popup cancels and Escape closes it."},
	{ID: "173", Name: "PositionTable", ZhName: "持仓表", Category: tradingCategory, Code: tradingCode["PositionTable"], Demo: tradingPositionsDemo,
		Keys: "DataTable keys; Tab reaches each Close button."},
	{ID: "174", Name: "OrderTable", ZhName: "委托表", Category: tradingCategory, Code: tradingCode["OrderTable"], Demo: tradingOrdersDemo,
		Keys: "Arrows switch the status filter; DataTable keys; Tab reaches Cancel."},
	{ID: "175", Name: "TradeHistoryTable", ZhName: "成交记录表", Category: tradingCategory, Code: tradingCode["TradeHistoryTable"], Demo: tradingHistoryDemo,
		Keys: "Tab to the range picker, Export and the table."},
	{ID: "176", Name: "PnLDisplay", ZhName: "盈亏显示", Category: tradingCategory, Code: tradingCode["PnLDisplay"], Demo: tradingPnLDemo,
		Keys: "Tab to the eye button; Enter or Space masks the amounts."},
	{ID: "177", Name: "LeverageSlider", ZhName: "杠杆滑块", Category: tradingCategory, Code: tradingCode["LeverageSlider"], Demo: tradingLeverageDemo,
		Keys: "Arrows step levels, Home and End jump; Apply sets the value."},
	{ID: "178", Name: "MarginIndicator", ZhName: "保证金率指示", Category: tradingCategory, Code: tradingCode["MarginIndicator"], Demo: tradingMarginDemo,
		Keys: "Display only; read as a meter with its lines."},
	{ID: "179", Name: "RiskMeter", ZhName: "风险等级", Category: tradingCategory, Code: tradingCode["RiskMeter"], Demo: tradingRiskDemo,
		Keys: "Display only."},
	{ID: "180", Name: "OrderConfirmDialog", ZhName: "下单确认对话框", Category: tradingCategory, Code: tradingCode["OrderConfirmDialog"], Demo: tradingConfirmDemo,
		Keys: "Cancel has the focus; Escape cancels; the backdrop does not close it."},
}

func tradingTickerDemo(log func(string)) {
	var start []finance.TickerItem
	for _, v := range []finance.TickerItem{{Symbol: "MUJC", Price: 412.08, ChangePercent: -1.35}, {Symbol: "AVE", Price: 88.2, ChangePercent: 2.1}, {Symbol: "OBLV", Price: 1204.5, ChangePercent: 0.4},
		{Symbol: "DOLO", Price: 7.25, ChangePercent: -0.8}, {Symbol: "MORT", Price: 33.1, ChangePercent: 1.2}, {Symbol: "TIMR", Price: 61.9, ChangePercent: -2.3}} {
		v.ID = v.Symbol
		start = append(start, v)
	}
	redUp, items := ui.NewSignal(false), ui.NewSignalFunc(start, slices.Equal[[]finance.TickerItem])
	tradingTrend(redUp, log, func() {
		tradingAction("Move prices", func() {
			next := slices.Clone(items.Peek())
			for i := range next {
				next[i].ChangePercent = -next[i].ChangePercent
			}
			items.Set(next)
			log("prices moved")
		})
		tradingWidth(560, func() { finance.TickerTape(items, finance.TickerTapeOptions{}) })
		formStates(func() {
			tradingWidth(280, func() {
				finance.TickerTape(func() []finance.TickerItem { return items.Get()[:2] }, finance.TickerTapeOptions{Speed: 15})
			})
		})
	})
}

func tradingQuoteDemo(log func(string)) {
	redUp, price := ui.NewSignal(false), ui.NewSignal(412.08)
	tradingTrend(redUp, log, func() {
		tradingSlider(price, "Price", "price %.2f", 380, 440, 0.01, log)
		ui.Row().Style(s.Gap(16), s.Wrap(true)).Children(func() {
			quote := func() finance.Quote {
				change := price.Get() - 417.7
				return finance.Quote{Symbol: "MUJC", Name: "Ave Mujica Holdings", Price: price.Get(), Change: change, ChangePercent: change / 417.7 * 100}
			}
			finance.QuoteCard(quote, finance.QuoteCardOptions{Chart: func() {
				k := core.Tokens()
				line := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
				line.Draw(func(p *ui.Painter, r ui.Rect) {
					change := price.Peek() - 417.7
					p.Line(r.X, r.Y+r.H*0.7, r.X+r.W/2, r.Y+r.H*0.3, 1.5, k.Info)
					p.Line(r.X+r.W/2, r.Y+r.H*0.3, r.X+r.W, r.Y+r.H*(0.5-float32(change)/40), 1.5, k.Info)
				})
				ui.Effect(func() {
					price.Get()
					line.Repaint()
				})
			}})
			finance.QuoteCard(func() finance.Quote { return finance.Quote{Symbol: "AVE", Price: 88.2} }, finance.QuoteCardOptions{})
		})
	})
}

func tradingPriceDemo(log func(string)) {
	redUp, noFlash, grouping := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	price := ui.NewSignal(18234.5)
	move := func(by float64) {
		price.Set(price.Peek() + by)
		log(fmt.Sprintf("price %.2f", price.Peek()))
	}
	tradingTrend(redUp, log, func() {
		formToggles([]string{"Thousands separators", "No flash"}, grouping, noFlash)
		ui.Row().Style(s.Gap(8)).Children(func() {
			input.Button("Tick up", func() { move(12.5) }, input.ButtonOptions{Variant: c1Secondary})
			input.Button("Tick down", func() { move(-12.5) }, input.ButtonOptions{Variant: c1Secondary})
		})
		type look struct{ noFlash, grouping bool }
		ui.DynamicOn(func() look { return look{noFlash.Get(), grouping.Get()} }, func(l look) {
			finance.PriceText(price, finance.PriceTextOptions{Size: 28, Compare: true, Reference: 18234.5, NoFlash: l.noFlash, NoGrouping: !l.grouping})
		})
		formStates(func() {
			finance.PriceText(0.004521, finance.PriceTextOptions{Decimals: 6})
			finance.PriceText(100.0, finance.PriceTextOptions{Compare: true, Reference: 100})
		})
	})
}

func tradingBadgeDemo(log func(string)) {
	redUp, hidePercent, change := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(1.25)
	tradingTrend(redUp, log, func() {
		formToggles([]string{"Hide percent"}, hidePercent)
		tradingSlider(change, "Change", "change %.2f", -5, 5, 0.05, log)
		ui.DynamicOn(hidePercent.Get, func(hide bool) {
			finance.PriceChangeBadge(change, func() float64 { return change.Get() / 1.47 }, finance.PriceChangeBadgeOptions{HidePercent: hide})
		})
		formStates(func() {
			finance.PriceChangeBadge(2.4, 1.2, finance.PriceChangeBadgeOptions{})
			finance.PriceChangeBadge(-2.4, -1.2, finance.PriceChangeBadgeOptions{})
			finance.PriceChangeBadge(0.0, 0.0, finance.PriceChangeBadgeOptions{})
		})
	})
}

func tradingBookDemo(log func(string)) {
	redUp, disabled := ui.NewSignal(false), ui.NewSignal(false)
	step, group := ui.NewSignal(0), ui.NewSignal(0.0)
	tradingTrend(redUp, log, func() {
		formToggles([]string{"Disabled"}, disabled)
		tradingAction("Next update", func() {
			step.Set(step.Peek() + 1)
			log(fmt.Sprintf("book update %d", step.Peek()))
		})
		tradingWidth(320, func() {
			finance.OrderBook(group, func() finance.OrderBookData { return tradingBook(100, step.Get()) }, finance.OrderBookOptions{Depth: 6, Groups: []float64{0.01, 0.05, 0.1},
				OnClick: func(price float64, side finance.OrderSide) { log(fmt.Sprintf("level %v at %.2f", side, price)) }}).Disabled(disabled)
		})
	})
}

func tradingLevel2Demo(log func(string)) {
	redUp, step := ui.NewSignal(false), ui.NewSignal(0)
	levels := func() finance.Level2Data {
		book := tradingBook(100, step.Get())
		var data finance.Level2Data
		for i := range 5 {
			data.Bids = append(data.Bids, finance.L2Level{Price: book.Bids[i].Price, Size: book.Bids[i].Size, Orders: int(book.Bids[i].Size / 10)})
			data.Asks = append(data.Asks, finance.L2Level{Price: book.Asks[i].Price, Size: book.Asks[i].Size, Orders: int(book.Asks[i].Size / 10)})
		}
		return data
	}
	tradingTrend(redUp, log, func() {
		tradingAction("Next update", func() {
			step.Set(step.Peek() + 1)
			log(fmt.Sprintf("level 2 update %d", step.Peek()))
		})
		tradingWidth(620, func() { finance.Level2Quotes(levels, finance.Level2QuotesOptions{}) })
	})
}

func tradingTapeDemo(log func(string)) {
	redUp, paused := ui.NewSignal(false), ui.NewSignal(false)
	trades := ui.NewSignalFunc([]finance.TradePrint(nil), slices.Equal[[]finance.TradePrint])
	tradingTrend(redUp, log, func() {
		tradingAction("Add 20 trades", func() {
			at := time.Date(2026, 10, 5, 9, 30, 0, 0, time.Local)
			list := slices.Clone(trades.Peek())
			for range 20 {
				n := len(list)
				side := finance.SideBuy
				if n%3 == 1 {
					side = finance.SideSell
				}
				list = append(list, finance.TradePrint{ID: fmt.Sprint(n), Time: at.Add(time.Duration(n) * time.Second),
					Price: 100 + float64(n%17)/100, Size: float64((n*37)%1500 + 1), Side: side})
			}
			trades.Set(list)
			log(fmt.Sprintf("%d trades", len(list)))
		})
		tradingWidth(460, func() {
			finance.TimeAndSales(paused, trades, finance.TimeAndSalesOptions{LargeSize: 1000}).
				OnChange(func() { log(fmt.Sprintf("paused %v", paused.Peek())) })
		})
	})
}

func tradingLadderDemo(log func(string)) {
	redUp, disabled := ui.NewSignal(false), ui.NewSignal(false)
	last, offset := ui.NewSignal(100.0), ui.NewSignal(0)
	tradingTrend(redUp, log, func() {
		formToggles([]string{"Disabled"}, disabled)
		tradingSlider(last, "Last price", "last %.2f", 99.9, 100.1, 0.01, log)
		tradingWidth(360, func() {
			book := tradingBook(100, 0)
			finance.DepthLadder(offset, last, func() finance.OrderBookData { return book }, finance.DepthLadderOptions{TickSize: 0.01, Rows: 11,
				OnOrder: func(price float64, side finance.OrderSide) { log(fmt.Sprintf("order %v at %.2f", side, price)) }}).Disabled(disabled)
		})
	})
}
