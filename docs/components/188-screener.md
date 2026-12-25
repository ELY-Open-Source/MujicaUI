# 188 Screener

## 用途

选股器。

## 最小示例

```go
conditions := ui.NewSignalFunc([]finance.ScreenerCondition{}, slices.Equal[[]finance.ScreenerCondition])
fields := []finance.ScreenerField{{ID: "pe", Label: "P/E", Decimals: 1}}
rows := []finance.ScreenerRow{{ID: "AAPL", Symbol: "AAPL", Values: map[string]float64{"pe": 34}}, {ID: "XOM", Symbol: "XOM", Values: map[string]float64{"pe": 13}}}
view := func() {
	finance.Screener(conditions, fields, rows, finance.ScreenerOptions{}).OnChange(func() { fmt.Println(conditions.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Screener[V ui.ListValue[ScreenerRow]](conditions *ui.Signal[[]ScreenerCondition], fields []ScreenerField, rows V, opts ScreenerOptions) ui.Element

type ScreenerOptions struct {
	// Version must change when rows change in place.
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r ScreenerRow)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
	// Selected, Sort, Hidden and Layout are the table's state; nil keeps it inside.
	Selected *ui.Signal[string]
	Sort     *ui.Signal[ui.SortOrder]
	Hidden   *ui.Set[string]
	Layout   *ui.Signal[ui.TableLayout]
	// OnSave runs as the user saves the conditions.
	OnSave func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦、禁用；异步结果支持加载、失败和空。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRetry`、`OnSubmit`、`OnSort`、`OnSave`。

## 键盘操作

Tab 到达字段、比较、数值和保存；Select 方向键选择；NumberInput 方向键步进；表格方向键选择。

## 限制

全部条件取交集；保存由调用方处理；缺失值无法通过条件。
