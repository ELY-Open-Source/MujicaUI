# 167 TimeAndSales

逐笔成交。

## 用途

逐笔成交列表，最新在上，只构建可见行；大单以菱形与粗体标记；可暂停跟随。

## 最小示例

```go
paused := ui.NewSignal(false)
trades := []finance.TradePrint{{ID: "1", Time: time.Date(2026, 10, 5, 9, 30, 0, 0, time.UTC), Price: 100.01, Size: 300, Side: finance.SideBuy}}
view := func() {
	finance.TimeAndSales(paused, trades, finance.TimeAndSalesOptions{LargeSize: 1000})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TimeAndSales[V ui.ListValue[TradePrint]](paused *ui.Signal[bool], trades V, opts TimeAndSalesOptions) ui.Element

type TimeAndSalesOptions struct {
	// Decimals of prices and sizes; zero means 2 and 0.
	Decimals, SizeDecimals int
	// LargeSize marks trades at or above it; zero marks none.
	LargeSize float64
	// Height of the list in DIPs; zero means 320.
	Height float32
	Status func() data.DataStatus
	Error  func() string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Decimals / SizeDecimals` | `int` | 2 / 0 | 价格与数量小数位。 |
| `LargeSize` | `float64` | 0 | 数量达到即标记为大单。 |
| `Height` | `float32` | 320 | 高度（DIP）。 |
| `Status / Error` | `DataStatus / string` | Ready | 加载、失败等状态。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

跟随、暂停（显示新成交数量）、加载、失败、空列表。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 到达暂停按钮（Enter/Space 切换）与列表；列表内 ↑/↓ 移动。

## 限制

- 基于 List 虚拟化，100,000 条成交只构建可见行。
- 暂停时冻结显示的条数，新成交不打断阅读。
- 涨跌颜色由 `UseTrend(c, GreenUp|RedUp)` 按窗口设置，默认绿涨红跌；方向同时用箭头与正负号表达，不只靠颜色。
