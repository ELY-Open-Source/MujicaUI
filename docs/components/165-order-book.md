# 165 OrderBook

盘口。

## 用途

按价格显示卖档（上）与买档（下），带累计深度条与价差；可按价格步长合并档位；点击档位回传价格。

## 最小示例

```go
group := ui.NewSignal(0.0)
book := finance.OrderBookData{
	Bids: []finance.BookLevel{{Price: 100.00, Size: 5}, {Price: 99.99, Size: 3}},
	Asks: []finance.BookLevel{{Price: 100.01, Size: 1}, {Price: 100.02, Size: 2}},
}
view := func() {
	core.Use(nil, func() {
		finance.OrderBook(group, func() finance.OrderBookData { return book }, finance.OrderBookOptions{Groups: []float64{0.01, 0.05},
			OnClick: func(price float64, side finance.OrderSide) { fmt.Println("order at", price, side) }})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func OrderBook(group *ui.Signal[float64], book func() OrderBookData, opts OrderBookOptions) ui.Element

type OrderBookOptions struct {
	// Decimals of prices and sizes; zero means 2 and 0.
	Decimals, SizeDecimals int
	// Depth is the levels shown each side; zero means 8.
	Depth int
	// Groups are the offered aggregation steps; nil shows raw levels.
	Groups []float64
	// OnClick runs with the clicked level's price and side.
	OnClick func(price float64, side OrderSide)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Decimals / SizeDecimals` | `int` | 2 / 0 | 价格与数量小数位。 |
| `Depth` | `int` | 8 | 每侧档数。 |
| `Groups` | `[]float64` | nil | 可选合并步长，须为价格精度的整数倍，否则 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、禁用；空盘口时只显示表头。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnClick`。

## 键盘操作

Tab 进入档位列表，↑/↓ 在档位间移动，Enter/Space 选中价格。

## 限制

- 合并以整数价格单位计算：买档向下取整、卖档向上取整。只在数据或步长变化时重新聚合。
- 涨跌颜色由 `UseTrend(c, GreenUp|RedUp)` 按窗口设置，默认绿涨红跌；方向同时用箭头与正负号表达，不只靠颜色。
