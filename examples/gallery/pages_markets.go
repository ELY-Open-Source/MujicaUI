package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

var marketsPages = []page{
	{ID: "181", Name: "OptionChain", ZhName: "期权链", Category: "Markets", Demo: marketsOptionChainDemo, Code: `state := ui.NewSignal(finance.OptionChainState{})
rows := []finance.OptionStrike{{Strike: 100, Call: finance.OptionQuote{Bid: 3, Ask: 3.2, Last: 3.1}, Put: finance.OptionQuote{Bid: 2, Ask: 2.2, Last: 2.1}}}
view := func() {
	core.Use(nil, func() {
		finance.OptionChain(state, []string{"Oct 17", "Nov 21"}, rows, finance.OptionChainOptions{Spot: func() float64 { return 100.4 },
			OnSubmit: func() { fmt.Println(state.Peek()) }})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 切换到期日或列表；上下、Home/End 选择行；左右切换认购认沽；Enter 确认。"},
	{ID: "182", Name: "GreeksTable", ZhName: "希腊值表", Category: "Markets", Demo: marketsGreeksTableDemo, Code: `rows := []finance.GreeksRow{{ID: "c100", Label: "AAPL 100 C", Greeks: finance.OptionGreeks{Delta: 0.5, Gamma: 0.03, Theta: -0.1, Vega: 0.2, Rho: 0.05}}}
view := func() {
	core.Use(nil, func() {
		finance.GreeksTable(rows, finance.GreeksTableOptions{Notes: true})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "展示组件；表头提供说明和悬停提示。"},
	{ID: "183", Name: "PayoffDiagram", ZhName: "到期损益图", Category: "Markets", Demo: marketsPayoffDiagramDemo, Code: `legs := []finance.OptionLeg{{Kind: finance.LegCall, Strike: 100, Premium: 3, Quantity: 1}}
view := func() {
	core.Use(nil, func() {
		finance.PayoffDiagram(legs, finance.PayoffDiagramOptions{Frame: chart.ChartFrame{Label: "Call payoff", OnPoint: func(i int) { fmt.Println(i) }},
			Spot: func() float64 { return 103 }})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 聚焦；方向键、Home/End 逐点读数；Escape 清除。"},
	{ID: "184", Name: "Watchlist", ZhName: "自选列表", Category: "Markets", Demo: marketsWatchlistDemo, Code: `selected := ui.NewSignal("")
groups := []finance.WatchGroup{
	{ID: "tech", Name: "Technology", Items: []finance.WatchItem{{ID: "AAPL", Symbol: "AAPL", Name: "Apple", Price: 227.5, Change: 2.7, ChangePercent: 1.2}}},
	{ID: "energy", Name: "Energy", Items: []finance.WatchItem{{ID: "XOM", Symbol: "XOM", Price: 117.4}}},
}
view := func() {
	finance.Watchlist(selected, groups, finance.WatchlistOptions{
		OnSubmit: func(item finance.WatchItem) { fmt.Println("open", item.Symbol) },
		OnMove:   func(rows []int, to int) { fmt.Println("move", rows, to) },
	}).OnChange(func() { fmt.Println(selected.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
`, Keys: "Tab 切换分组或列菜单；上下、Home/End 选择；Enter 确认；菜单 Space 开关列。"},
	{ID: "185", Name: "SymbolSearch", ZhName: "代码搜索", Category: "Markets", Demo: marketsSymbolSearchDemo, Code: `query, market := ui.NewSignal(""), ui.NewSignal("")
rows := []finance.MarketSymbol{{ID: "AAPL", Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}}
view := func() {
	finance.SymbolSearch(query, rows, func(picked finance.MarketSymbol) { fmt.Println(picked.Code) }, finance.SymbolSearchOptions{
		Markets: []string{"NASDAQ", "NYSE"}, Market: market, Recent: func() []finance.MarketSymbol { return rows },
	}).OnChange(func() { fmt.Println(query.Peek(), market.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
`, Keys: "Tab 聚焦输入与市场；Down 进入结果；Tab 到达结果按钮，Enter 选择。"},
	{ID: "186", Name: "SymbolBadge", ZhName: "代码徽标", Category: "Markets", Demo: marketsSymbolBadgeDemo, Code: `symbol := finance.MarketSymbol{Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}
view := func() {
	finance.SymbolBadge(symbol, finance.SymbolBadgeOptions{OnClick: func() { fmt.Println(symbol.Code) }})
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
`, Keys: "Clickable 开启时 Tab 聚焦，Enter/Space 激活。"},
	{ID: "187", Name: "MarketHeatmap", ZhName: "市场热力图", Category: "Markets", Demo: marketsMarketHeatmapDemo, Code: `path := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
root := chart.HeatNode{Name: "Market", Children: []chart.HeatNode{{Name: "Technology", Children: []chart.HeatNode{{Name: "AAPL", Cap: 3000, Change: 1.2}, {Name: "MSFT", Cap: 2800, Change: -0.6}}}, {Name: "Energy", Cap: 450, Change: -2.1}}}
view := func() {
	heat := chart.MarketHeatmap(path, func() chart.HeatNode { return root }, chart.MarketHeatmapOptions{Frame: chart.ChartFrame{Label: "Market"}})
	heat.OnChange(func() { fmt.Println(path.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
`, Keys: "Tab 聚焦图；方向键逐块读数；Enter 下钻；Backspace 返回；路径按钮可用 Tab。"},
	{ID: "188", Name: "Screener", ZhName: "选股器", Category: "Markets", Demo: marketsScreenerDemo, Code: `conditions := ui.NewSignalFunc([]finance.ScreenerCondition{}, slices.Equal[[]finance.ScreenerCondition])
fields := []finance.ScreenerField{{ID: "pe", Label: "P/E", Decimals: 1}}
rows := []finance.ScreenerRow{{ID: "AAPL", Symbol: "AAPL", Values: map[string]float64{"pe": 34}}, {ID: "XOM", Symbol: "XOM", Values: map[string]float64{"pe": 13}}}
view := func() {
	finance.Screener(conditions, fields, rows, finance.ScreenerOptions{}).OnChange(func() { fmt.Println(conditions.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
`, Keys: "Tab 到达字段、比较、数值和保存；Select 方向键选择；NumberInput 方向键步进；表格方向键选择。"},
	{ID: "189", Name: "MarketOverview", ZhName: "市场概览", Category: "Markets", Demo: marketsMarketOverviewDemo, Code: `indices := []finance.IndexQuote{{ID: "spx", Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9}}
view := func() {
	core.Use(nil, func() {
		finance.MarketOverview(indices, finance.MarketOverviewOptions{
			Breadth: func() finance.MarketBreadth {
				return finance.MarketBreadth{Advancing: 2100, Declining: 1400, Unchanged: 300}
			},
			OnChoose: func(id string) { fmt.Println(id) }})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 到达指数卡片；Enter/Space 选择。"},
	{ID: "190", Name: "IndexCard", ZhName: "指数卡片", Category: "Markets", Demo: marketsIndexCardDemo, Code: `q := finance.IndexQuote{Name: "S&P 500", Price: 5751.07, Change: 51.13, ChangePercent: 0.9}
view := func() {
	core.Use(nil, func() {
		finance.IndexCard(func() finance.IndexQuote { return q }, finance.IndexCardOptions{OnClick: func() { fmt.Println(q.Name) }})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 聚焦卡片或迷你图；Enter/Space 激活卡片，图表方向键读数。"},
	{ID: "191", Name: "MarketStatus", ZhName: "市场状态", Category: "Markets", Demo: marketsMarketStatusDemo, Code: `now := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC)
view := func() {
	core.Use(nil, func() {
		finance.MarketStatus(func() finance.MarketPhase { return finance.MarketOpen }, finance.MarketStatusOptions{Market: "NYSE",
			Now:       func() time.Time { return now },
			Next:      func() time.Time { return now.Add(5 * time.Hour) },
			NextPhase: func() finance.MarketPhase { return finance.MarketAfterHours }})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "展示组件。"},
	{ID: "192", Name: "TradingSessionClock", ZhName: "交易时段时钟", Category: "Markets", Demo: marketsTradingSessionClockDemo, Code: `now := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC)
markets := []finance.SessionMarket{{ID: "nyse", Name: "NYSE", Location: time.FixedZone("EDT", -4*3600), Sessions: []finance.TradingSession{{Phase: finance.MarketOpen, Start: 570, End: 960}}}}
view := func() {
	finance.TradingSessionClock(markets, finance.TradingSessionClockOptions{Now: func() time.Time { return now }})
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
`, Keys: "展示组件。"},
	{ID: "193", Name: "EconomicCalendar", ZhName: "经济日历", Category: "Markets", Demo: marketsEconomicCalendarDemo, Code: `countries := ui.NewSignalFunc([]string(nil), nil)
minImportance, selected := ui.NewSignal(0), ui.NewSignal("")
rows := []finance.EconomicEvent{{ID: "jobs", Country: "US", Title: "Payrolls", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Importance: 3, Forecast: "150K", Previous: "142K", Actual: "254K"}}
view := func() {
	core.Use(nil, func() {
		finance.EconomicCalendar(countries, minImportance, selected, rows, finance.EconomicCalendarOptions{}).OnChange(func() {
			fmt.Println(selected.Peek())
		})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 到达国家过滤、重要性和表格；方向键选择；Enter 提交行。"},
	{ID: "194", Name: "EarningsCalendar", ZhName: "财报日历", Category: "Markets", Demo: marketsEarningsCalendarDemo, Code: `selected := ui.NewSignal("")
rows := []finance.EarningsEvent{{ID: "aapl", Symbol: "AAPL", Name: "Apple", Date: core.Date{Year: 2026, Month: 10, Day: 30}, Timing: finance.EarningsAfterClose, EPSEstimate: 1.6, EPSActual: 1.64}}
view := func() {
	core.Use(nil, func() {
		finance.EarningsCalendar(selected, rows, finance.EarningsCalendarOptions{}).OnChange(func() {
			fmt.Println(selected.Peek())
		})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 聚焦表格；方向键及 Home/End 选择；Enter 提交；表头支持键盘排序。"},
	{ID: "195", Name: "NewsFeed", ZhName: "新闻流", Category: "Markets", Demo: marketsNewsFeedDemo, Code: `read := ui.NewSignalFunc(map[string]bool{}, nil)
rows := []finance.NewsItem{{ID: "a", Title: "Apple unveils new chips", Source: "Wire", Time: time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC), Symbols: []string{"AAPL"}}}
view := func() {
	core.Use(nil, func() {
		finance.NewsFeed(read, rows, finance.NewsFeedOptions{
			OnOpen:   func(id string) { fmt.Println(id) },
			OnSymbol: func(code string) { fmt.Println(code) },
		})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 聚焦列表或相关代码；上下选择；Enter 打开并标记已读。"},
	{ID: "196", Name: "SentimentGauge", ZhName: "情绪仪表", Category: "Markets", Demo: marketsSentimentGaugeDemo, Code: `value := ui.NewSignal(72.0)
view := func() {
	finance.SentimentGauge(value, finance.SentimentGaugeOptions{Label: "Fear & Greed"})
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
`, Keys: "展示组件，数值与文字同时呈现。"},
	{ID: "197", Name: "PortfolioSummary", ZhName: "资产总览", Category: "Markets", Demo: marketsPortfolioSummaryDemo, Code: `account := ui.NewSignal("")
accounts := []finance.PortfolioAccount{{ID: "a", Name: "Brokerage", Total: 120000, DayPnL: 1250, TotalReturn: 20000, Cost: 100000}, {ID: "b", Name: "Retirement", Total: 80000, DayPnL: -300, TotalReturn: 5000, Cost: 75000}}
view := func() {
	core.Use(nil, func() {
		finance.PortfolioSummary(account, accounts, finance.PortfolioSummaryOptions{}).OnChange(func() {
			fmt.Println(account.Peek())
		})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 聚焦账户组；方向键切换账户。"},
	{ID: "198", Name: "AssetAllocationChart", ZhName: "资产配置图", Category: "Markets", Demo: marketsAssetAllocationChartDemo, Code: `items := []finance.AllocationItem{{ID: "stocks", Name: "Stocks", Value: 60, Target: 50}, {ID: "bonds", Name: "Bonds", Value: 40, Target: 50}}
view := func() {
	core.Use(nil, func() {
		finance.AssetAllocationChart(items, finance.AssetAllocationChartOptions{Frame: chart.ChartFrame{Label: "Allocation"}})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 聚焦环形图；方向键逐项读数；Home/End 到首尾。"},
	{ID: "199", Name: "PerformanceChart", ZhName: "收益曲线", Category: "Markets", Demo: marketsPerformanceChartDemo, Code: `values := []float64{100, 110, 95, 120}
benchmark := []float64{100, 105, 108, 112}
times := []time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)}
view := func() {
	core.Use(nil, func() {
		frame := chart.ChartFrame{Label: "Performance",
			OnPoint:  func(i int) { fmt.Println(i) },
			OnToggle: func(name string) { fmt.Println(name) }}
		finance.PerformanceChart(values, finance.PerformanceChartOptions{Frame: frame,
			Times:     func() []time.Time { return times },
			Benchmark: func() []float64 { return benchmark }})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 聚焦图和图例；方向键读数；Space 切换序列。"},
	{ID: "200", Name: "CurrencyConverter", ZhName: "货币换算", Category: "Markets", Demo: marketsCurrencyConverterDemo, Code: `amount, from, to := ui.NewSignal(100.0), ui.NewSignal("USD"), ui.NewSignal("JPY")
rate := ui.NewSignal(149.37)
currencies := []finance.Currency{{Code: "USD", Name: "US Dollar", Decimals: 2}, {Code: "JPY", Name: "Yen"}}
view := func() {
	core.Use(nil, func() {
		finance.CurrencyConverter(amount, from, to, currencies, finance.CurrencyConverterOptions{Rate: rate.Get,
			OnPairChange: func(from, to string) { rate.Set(0) }})
	})
}
ui.Render(view, 960, 440, 1)
`, Keys: "Tab 到达金额、币种和互换；方向键步进、选择；Enter/Space 互换。"},
}

// marketsDataState shows the state picker and follows its choice.
func marketsDataState(log func(string)) (status func() data.DataStatus, empty func() bool, failure func() string) {
	state := marketsStatusPicker(log)
	status = func() data.DataStatus {
		switch state.Get() {
		case 1:
			return data.DataLoading
		case 3:
			return data.DataFailed
		}
		return data.DataReady
	}
	return status, func() bool { return state.Get() == 2 }, func() string {
		if state.Get() == 3 {
			return "Sample failed"
		}
		return ""
	}
}

// marketsStatusPicker is the Ready, Loading, Empty and Error choice.
func marketsStatusPicker(log func(string)) *ui.Signal[int] {
	state := ui.NewSignal(0)
	input.RadioGroup(state, []input.RadioItem[int]{{Value: 0, Label: "Ready"}, {Value: 1, Label: "Loading"}, {Value: 2, Label: "Empty"}, {Value: 3, Label: "Error"}}, input.RadioGroupOptions{Horizontal: true}).
		OnChange(func() { log(fmt.Sprint("status ", state.Peek())) })
	return state
}

// marketsRows follows rows, and is empty while the data is empty or not ready.
func marketsRows[T any](status func() data.DataStatus, empty func() bool, rows []T) func() []T {
	return c1Fixed(func() bool { return !empty() && status() == data.DataReady }, rows)
}

// marketsCheck is a check box that logs "name value".
func marketsCheck(label, name string, initial bool, log func(string)) *ui.Signal[bool] {
	value := ui.NewSignal(initial)
	input.Checkbox(value, label, input.CheckboxOptions{}).OnChange(func() { log(fmt.Sprint(name, value.Peek())) })
	return value
}

// marketsSlider is a labelled slider that logs prefix and its value.
func marketsSlider(label, prefix string, initial, lo, hi, step float64, log func(string)) *ui.Signal[float64] {
	value := ui.NewSignal(initial)
	input.Slider(value, input.SliderOptions{Min: lo, Max: hi, Step: step, Label: label, ShowValue: true}).
		OnChange(func() { log(fmt.Sprint(prefix, value.Peek())) })
	return value
}

// marketsBody holds a component in the demo's box.
func marketsBody(disabled *ui.Signal[bool], body func()) {
	ui.Column().Style(s.MinHeight(0), s.Height(400)).Disabled(disabled).Children(body)
}
