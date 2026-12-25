# 369 BurndownChart · 燃尽图

## 用途

燃尽图用于项目管理界面。

## 最小示例

```go
remaining := []float64{40, 32, 25, 18}
opts := project.BurndownChartOptions{Frame: chart.ChartFrame{
	Label:    "Release burndown",
	OnPoint:  func(i int) { log.Println("point", i) },
	OnToggle: func(name string) { log.Println("series", name) },
	OnRetry:  func() { log.Println("retry") },
}, Start: core.Date{Year: 2026, Month: 10, Day: 1}, End: core.Date{Year: 2026, Month: 10, Day: 14}, Total: 40}
view := func() {
	core.Use(nil, func() {
		project.BurndownChart(remaining, opts)
	})
}
ui.Render(view, 1000, 700, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func BurndownChart[V ui.ListValue[float64]](remaining V, opts BurndownChartOptions) ui.Element

type BurndownChartOptions struct {
	Frame chart.ChartFrame
	// Start and End are the sprint's first and last days.
	Start, End core.Date
	// Total starts the ideal line, which reaches zero.
	Total float64
	// Format writes amounts; nil uses up to two decimals.
	Format func(v float64) string
}
```

`Frame` 提供必填 `Label`、默认 240 DIP `Height`、`Status/Error/Empty`；`Start < End`，`Total > 0`；`Format` 自定义读数；`Version` 刷新原地修改。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

业务状态由调用方持有；主题、密度与文本缩放遵循窗口设置。交互控件提供焦点、悬停和禁用状态；展示组件保留语义名称。

## 事件

无。

## 键盘操作

Tab 聚焦图例与图表；Space 切换图例；方向键逐日读取；Home/End 首尾；Escape 清除读数。

## 限制

实际值以 `NaN` 表示缺失；数组从 Start 连续对应日期。数据加载与失败由调用方提供；数值须有限且非负。
