# 194 EarningsCalendar

## 用途

财报日历。

## 最小示例

```go
selected := ui.NewSignal("")
rows := []finance.EarningsEvent{{ID: "aapl", Symbol: "AAPL", Name: "Apple", Date: core.Date{Year: 2026, Month: 10, Day: 30}, Timing: finance.EarningsAfterClose, EPSEstimate: 1.6, EPSActual: 1.64}}
view := func() {
	core.Use(nil, func() {
		finance.EarningsCalendar(selected, rows, finance.EarningsCalendarOptions{}).OnChange(func() {
			fmt.Println(selected.Peek())
		})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func EarningsCalendar[V ui.ListValue[EarningsEvent]](selected *ui.Signal[string], events V, opts EarningsCalendarOptions) ui.Element

type EarningsCalendarOptions struct {
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r EarningsEvent)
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

Tab 聚焦表格；方向键及 Home/End 选择；Enter 提交；表头支持键盘排序。

## 限制

NaN 表示待公布；零预期仅显示金额差；财报数据由调用方提供。
