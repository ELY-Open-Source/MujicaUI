# 193 EconomicCalendar

## 用途

经济日历。

## 最小示例

```go
countries := ui.NewSignalFunc([]string(nil), nil)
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
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func EconomicCalendar[V ui.ListValue[EconomicEvent]](countries *ui.Signal[[]string], minImportance *ui.Signal[int], selected *ui.Signal[string], events V, opts EconomicCalendarOptions) ui.Element

type EconomicCalendarOptions struct {
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r EconomicEvent)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦、禁用；异步结果支持加载、失败和空。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRetry`、`OnSubmit`、`OnSort`。

## 键盘操作

Tab 到达国家过滤、重要性和表格；方向键选择；Enter 提交行。

## 限制

事件数据与发布结果由调用方提供；过滤与排序缓存直到数据或条件变更。
