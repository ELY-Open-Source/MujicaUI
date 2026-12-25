# 175 TradeHistoryTable

成交记录表。

## 用途

成交记录：时间、代码、方向、价格、数量与手续费；按日期范围筛选；导出当前范围的记录交给调用方。

## 最小示例

```go
dates := ui.NewSignal(datetime.DateRange{})
rows := []finance.FillRow{{ID: "f1", Time: time.Date(2026, 10, 5, 9, 30, 0, 0, time.UTC), Symbol: "MUJC", Side: finance.SideBuy, Price: 400, Quantity: 10, Fee: 1.2}}
view := func() {
	finance.TradeHistoryTable(dates, rows, finance.TradeHistoryTableOptions{
		OnExport: func(fills []finance.FillRow) { fmt.Println("export", len(fills)) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TradeHistoryTable[V ui.ListValue[FillRow]](dates *ui.Signal[datetime.DateRange], rows V, opts TradeHistoryTableOptions) ui.Element

type TradeHistoryTableOptions struct {
	// Decimals of prices and quantities; zero means 2 and 0.
	Decimals, QuantityDecimals int
	// Version must change when rows change in place.
	Version func() int
	Status  func() data.DataStatus
	Error   func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// OnSubmit runs on Enter or a double click on a row.
	OnSubmit func(r FillRow)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
	// Selected, Sort, Hidden and Layout are the table's state; nil keeps it inside.
	Selected *ui.Signal[string]
	Sort     *ui.Signal[ui.SortOrder]
	Hidden   *ui.Set[string]
	Layout   *ui.Signal[ui.TableLayout]
	// OnExport takes the range's fills.
	OnExport func(rows []FillRow)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Decimals / QuantityDecimals` | `int` | 2 / 0 | 小数位。 |
| `Version` | `func() int` | 0 | 原地修改行时递增。 |
| `Status / Error` | `DataStatus / string` | Ready | 加载与失败状态。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

全部日期、指定范围、空范围、加载、失败、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRetry`、`OnSubmit`、`OnSort`、`OnExport`。

## 键盘操作

日期范围选择器与按钮按 Tab 顺序；表格沿用 DataTable 键盘操作。

## 限制

- 只回传数据，不生成文件：导出格式与写入由调用方负责。
- 日期按每条记录自身时区的日期比较。
