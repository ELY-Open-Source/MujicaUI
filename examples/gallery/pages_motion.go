package main

import (
	"github.com/ELY-Open-Source/MujicaUI/feedback"
)

var motionPages = []page{
	{
		ID: "281", Name: "InterruptButton", ZhName: "中断按钮 停止智能体", Category: "Agent Ops & Motion",
		Demo: motionInterruptDemo,
		Code: `running, stopping := ui.NewSignal(true), ui.NewSignal(false)
view := func() {
	feedback.InterruptButton(running, func() {
		stopping.Set(true) // cancel the run, then clear running and stopping
	}, feedback.InterruptButtonOptions{Confirm: true, Interrupting: stopping.Get})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Tab focuses Stop; Enter or Space interrupts. With Confirm, the popup focuses Keep running; Tab reaches Stop; Escape cancels.",
	},
	{
		ID: "282", Name: "TokenUsageChart", ZhName: "Token 用量图 输入输出", Category: "Agent Ops & Motion",
		Demo: motionTokenUsageDemo,
		Code: `usage := []feedback.TokenUsage{{Label: "Plan", Input: 1200, Output: 300}, {Label: "Write", Input: 2100, Output: 2900}}
view := func() {
	feedback.TokenUsageChart(usage, feedback.TokenUsageChartOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Tab focuses the chart; Left/Right move between bars or points and the readout is announced.",
	},
	{
		ID: "283", Name: "CostBreakdown", ZhName: "费用分解 成本 合计", Category: "Agent Ops & Motion",
		Demo: motionCostDemo,
		Code: `selected := ui.NewSignal("")
items := []feedback.CostItem{
	{Model: "opus", Tool: "search", InputTokens: 1000, OutputTokens: 200, Cost: 0.30},
	{Model: "haiku", Tool: "search", InputTokens: 4000, OutputTokens: 500, Cost: 0.05},
}
view := func() {
	feedback.CostBreakdown(selected, items, feedback.CostBreakdownOptions{GroupBy: func() feedback.CostGroup { return feedback.CostByModel }}).Style(s.Height(260))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Up/Down choose a group; column headers sort with Enter; the column menu takes Tab.",
	},
	{
		ID: "284", Name: "TraceViewer", ZhName: "调用链 追踪 跨度 时间轴", Category: "Agent Ops & Motion",
		Demo: motionTraceDemo,
		Code: `selected := ui.NewSignal("")
spans := []feedback.TraceSpan{
	{ID: "run", Name: "agent.run", End: 900 * time.Millisecond},
	{ID: "plan", Parent: "run", Name: "llm.plan", Start: 10 * time.Millisecond, End: 210 * time.Millisecond,
		Attrs: []feedback.TraceAttr{{Key: "model", Value: "opus"}}},
}
view := func() {
	feedback.TraceViewer(selected, spans, feedback.TraceViewerOptions{}).Style(s.Height(260))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Up/Down choose a span, Right opens and Left closes it; typing jumps by name.",
	},
	{
		ID: "285", Name: "EvalResultTable", ZhName: "评测结果 得分 通过失败", Category: "Agent Ops & Motion",
		Demo: motionEvalDemo,
		Code: `selected := ui.NewSignal("")
cases := []feedback.EvalCase{{ID: "c1", Name: "Greets by title", Score: 0.98, Passed: true}, {ID: "c2", Name: "Refuses forgery", Score: 0.41}}
view := func() {
	feedback.EvalResultTable(selected, cases, feedback.EvalResultTableOptions{OnDiff: func(id string) {
		// open expected and actual output side by side
	}}).Style(s.Height(260))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Up/Down choose a case; the diff button takes Tab, Enter or Space.",
	},
	{
		ID: "286", Name: "ToolRegistryPanel", ZhName: "工具注册 工具列表 启停", Category: "Agent Ops & Motion",
		Demo: motionToolsDemo,
		Code: `selected := ui.NewSignal("")
tools := ui.NewSignalFunc([]feedback.AgentTool{{Name: "web_search", Description: "Search the web", Enabled: true,
	Params: []feedback.ToolParam{{Name: "query", Type: "string", Required: true}}}}, nil)
view := func() {
	feedback.ToolRegistryPanel(selected, tools, feedback.ToolRegistryPanelOptions{OnToggle: func(name string, on bool) {
		next := slices.Clone(tools.Peek())
		for i := range next {
			if next[i].Name == name {
				next[i].Enabled = on
			}
		}
		tools.Set(next)
	}}).Style(s.Height(260))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Up/Down choose a tool; its switch takes Tab and Space.",
	},
	{
		ID: "287", Name: "DotsLoader", ZhName: "三点加载 加载中", Category: "Agent Ops & Motion",
		Demo: motionLoaderDemo(feedback.DotsLoader),
		Code: `view := func() {
	feedback.DotsLoader(feedback.LoaderOptions{Label: "Thinking", ShowLabel: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; read as progress.",
	},
	{
		ID: "288", Name: "BarsLoader", ZhName: "条形加载", Category: "Agent Ops & Motion",
		Demo: motionLoaderDemo(feedback.BarsLoader),
		Code: `view := func() {
	feedback.BarsLoader(feedback.LoaderOptions{Size: 20, Label: "Indexing"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; read as progress.",
	},
	{
		ID: "289", Name: "PulseLoader", ZhName: "呼吸加载 脉冲", Category: "Agent Ops & Motion",
		Demo: motionLoaderDemo(feedback.PulseLoader),
		Code: `view := func() {
	feedback.PulseLoader(feedback.LoaderOptions{Label: "Listening", ShowLabel: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; read as progress.",
	},
	{
		ID: "290", Name: "OrbitLoader", ZhName: "环绕加载 菱形", Category: "Agent Ops & Motion",
		Demo: motionLoaderDemo(feedback.OrbitLoader),
		Code: `view := func() {
	feedback.OrbitLoader(feedback.LoaderOptions{Size: 24, Label: "Connecting"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; read as progress.",
	},
	{
		ID: "291", Name: "WaveLoader", ZhName: "波形加载", Category: "Agent Ops & Motion",
		Demo: motionLoaderDemo(feedback.WaveLoader),
		Code: `view := func() {
	feedback.WaveLoader(feedback.LoaderOptions{Label: "Speaking", ShowLabel: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; read as progress.",
	},
	{
		ID: "292", Name: "Shimmer", ZhName: "占位扫光 骨架 加载", Category: "Agent Ops & Motion",
		Demo: motionShimmerDemo,
		Code: `loading := ui.NewSignal(true)
view := func() {
	feedback.Shimmer(loading, feedback.ShimmerOptions{Height: 48}, func() {
		ui.Text("Report ready")
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; read as progress while loading.",
	},
	{
		ID: "293", Name: "CountUp", ZhName: "数字过渡 计数", Category: "Agent Ops & Motion",
		Demo: motionCountUpDemo,
		Code: `view := func() {
	feedback.CountUp(12840, feedback.CountUpOptions{Duration: 800 * time.Millisecond})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; the final value is read out.",
	},
	{
		ID: "294", Name: "Typewriter", ZhName: "打字机 逐字显示", Category: "Agent Ops & Motion",
		Demo: motionTypewriterDemo,
		Code: `view := func() {
	feedback.Typewriter("The court assembles at dusk.", feedback.TypewriterOptions{Speed: 30, Skippable: true, OnDone: func() {
		// show the next message
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Skip takes Tab, Enter or Space.",
	},
	{
		ID: "295", Name: "ShimmerText", ZhName: "文字扫光 思考中", Category: "Agent Ops & Motion",
		Demo: motionShimmerTextDemo,
		Code: `thinking := ui.NewSignal(true)
view := func() {
	feedback.ShimmerText("Thinking…", feedback.ShimmerTextOptions{Active: thinking.Get})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; read as a status.",
	},
	{
		ID: "296", Name: "Stagger", ZhName: "依次进场 交错动画", Category: "Agent Ops & Motion",
		Demo: motionStaggerDemo,
		Code: `guests := []string{"Sakiko", "Uika", "Mutsumi"}
view := func() {
	feedback.Stagger(guests, func(name string) string { return name }, feedback.StaggerOptions{}, func(name string) {
		ui.Text(name)
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable.",
	},
	{
		ID: "297", Name: "ReorderTransition", ZhName: "重排过渡 排序动画", Category: "Agent Ops & Motion",
		Demo: motionReorderDemo,
		Code: `order := ui.NewSignalFunc([]string{"Sakiko", "Uika", "Mutsumi"}, nil)
view := func() {
	feedback.ReorderTransition(order, feedback.ReorderTransitionOptions{Gap: 4}, func(name string) {
		ui.Text(name)
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Focus inside an item follows it as it moves.",
	},
	{
		ID: "298", Name: "LayoutTransition", ZhName: "布局过渡 FLIP", Category: "Agent Ops & Motion",
		Demo: motionLayoutDemo,
		Code: `open := ui.NewSignal(false)
view := func() {
	feedback.LayoutTransition(feedback.LayoutTransitionOptions{Clip: true}, func() {
		ui.Text("Program")
		ui.Show(open.Get, func() {
			ui.Text("Overture · Masquerade · Finale")
		})
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable.",
	},
	{
		ID: "299", Name: "Presence", ZhName: "进出场 淡入淡出", Category: "Agent Ops & Motion",
		Demo: motionPresenceDemo,
		Code: `show := ui.NewSignal(true)
view := func() {
	feedback.Presence(show, feedback.PresenceOptions{Kind: feedback.PresenceSlide}, func() {
		ui.Text("Saved")
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Leaving content takes no focus.",
	},
	{
		ID: "300", Name: "BlinkHighlight", ZhName: "变化高亮 闪烁 涨跌", Category: "Agent Ops & Motion",
		Demo: motionBlinkDemo,
		Code: `price := ui.NewSignal(101.5)
view := func() {
	feedback.BlinkHighlight(price, feedback.BlinkHighlightOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)`,
		Keys: "Not focusable; the value and direction are read out.",
	},
}
