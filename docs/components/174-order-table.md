# 174 OrderTable

委托表。

## 用途

委托列表：方向、类型、价格、成交进度与状态，按状态筛选；进行中的委托提供撤单。基于 DataTable。

## 最小示例

```go
filter, selected := ui.NewSignal(finance.OrdersAll), ui.NewSignal("")
rows := []finance.OrderRow{{ID: "o1", Symbol: "MUJC", Side: finance.SideBuy, Price: 99.5, Quantity: 100, Filled: 40, Status: finance.OrderPartial}}
view := func() {
	core.Use(nil, func() {
		finance.OrderTable(filter, selected, rows, finance.OrderTableOptions{OnAction: func(id string) { fmt.Println("cancel", id) }})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func OrderTable[V ui.ListValue[OrderRow]](filter *ui.Signal[OrderFilter], selected *ui.Signal[string], rows V, opts OrderTableOptions) ui.Element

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
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Decimals / QuantityDecimals` | `int` | 2 / 0 | 小数位。 |
| `Version` | `func() int` | 0 | 原地修改行时递增。 |
| `Status / Error` | `DataStatus / string` | Ready | 加载与失败状态。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

全部、进行中、已成交、已关闭四种筛选；部分成交进度条；禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAction`、`OnSubmit`、`OnSort`、`OnRetry`。

## 键盘操作

筛选分段用方向键切换；表格沿用 DataTable 键盘操作；Tab 到达撤单按钮。

## 限制

- 筛选只在数据或条件变化时执行。
