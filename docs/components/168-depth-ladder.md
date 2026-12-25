# 168 DepthLadder

价格阶梯。

## 用途

按最小变动价位排列的价格阶梯（DOM）：买量、价格、卖量三列，最新价居中并加框；点击买量或卖量单元格回调下单。

## 最小示例

```go
offset := ui.NewSignal(0)
book := finance.OrderBookData{Bids: []finance.BookLevel{{Price: 100, Size: 5}}, Asks: []finance.BookLevel{{Price: 100.01, Size: 2}}}
view := func() {
	core.Use(nil, func() {
		finance.DepthLadder(offset, 100.0, func() finance.OrderBookData { return book }, finance.DepthLadderOptions{TickSize: 0.01,
			OnOrder: func(price float64, side finance.OrderSide) { fmt.Println(price, side) }})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DepthLadder[L ui.FloatValue](offset *ui.Signal[int], last L, book func() OrderBookData, opts DepthLadderOptions) ui.Element

type DepthLadderOptions struct {
	TickSize float64
	// Decimals of prices and sizes; zero means 2 and 0.
	Decimals, SizeDecimals int
	// Rows shown; zero means 15.
	Rows int
	// OnOrder runs with the clicked cell's price and side.
	OnOrder func(price float64, side OrderSide)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `TickSize` | `float64` | 必填 | 最小变动价位，须为价格精度的整数倍，否则 panic。 |
| `Decimals / SizeDecimals` | `int` | 2 / 0 | 小数位。 |
| `Rows` | `int` | 15 | 显示的行数。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、最新价行（底色、框线与菱形）、已滚动（显示回到最新价按钮）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOrder`。

## 键盘操作

Tab 进入阶梯，方向键在单元格间移动，Enter/Space 下单；PageUp/PageDown 滚动半屏；滚轮逐档滚动。

## 限制

- 只构建可见行；按价位建立的数量索引只在数据变化时重建。
- 涨跌颜色由 `UseTrend(c, GreenUp|RedUp)` 按窗口设置，默认绿涨红跌；方向同时用箭头与正负号表达，不只靠颜色。
