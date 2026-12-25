# 173 PositionTable

持仓表。

## 用途

持仓列表：数量、成本、现价、市值、浮动盈亏与比例，每行提供平仓操作。基于 DataTable，以稳定行 ID 保存选择与排序。

## 最小示例

```go
selected := ui.NewSignal("")
rows := []finance.PositionRow{{ID: "p1", Symbol: "MUJC", Quantity: 100, AvgCost: 400, Price: 412.08}}
view := func() {
	core.Use(nil, func() {
		finance.PositionTable(selected, rows, finance.PositionTableOptions{OnAction: func(id string) { fmt.Println("close", id) }})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PositionTable[V ui.ListValue[PositionRow]](selected *ui.Signal[string], rows V, opts PositionTableOptions) ui.Element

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
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Decimals` | `int` | 2 | 小数位。 |
| `Version` | `func() int` | 0 | 原地修改行时递增。 |
| `Status / Error` | `DataStatus / string` | Ready | 加载与失败状态。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、排序、选中、加载、失败、空、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`、`OnSubmit`、`OnSort`、`OnRetry`。

## 键盘操作

沿用 DataTable 的键盘操作；Tab 到达各行的平仓按钮。

## 限制

- 只构建可见行。
- 涨跌颜色由 `UseTrend(c, GreenUp|RedUp)` 按窗口设置，默认绿涨红跌；方向同时用箭头与正负号表达，不只靠颜色。
