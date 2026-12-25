# 172 QuickTradeButtons

快速交易按钮。

## 用途

以预设数量一键市价买入或卖出；可配置在发送前就近确认。

## 最小示例

```go
quantity := ui.NewSignal(10.0)
view := func() {
	finance.QuickTradeButtons(quantity, func(side finance.OrderSide, q float64) { fmt.Println(side, q) },
		finance.QuickTradeButtonsOptions{Symbol: "MUJC", Confirm: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func QuickTradeButtons(quantity *ui.Signal[float64], onTrade func(side OrderSide, quantity float64), opts QuickTradeButtonsOptions) ui.Element

type QuickTradeButtonsOptions struct {
	Symbol string
	// Presets are the quantities offered; nil means 1, 10, 100.
	Presets []float64
	// Decimals of the quantities shown.
	Decimals int
	// Confirm asks before sending, by the button pressed.
	Confirm bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Symbol` | `string` | 必填 | 代码。 |
| `Presets` | `[]float64` | 1, 10, 100 | 数量预设。 |
| `Decimals` | `int` | 0 | 数量小数位。 |
| `Confirm` | `bool` | false | 发送前弹出确认，默认聚焦取消。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、按下、聚焦、确认中、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 到达数量分段与买卖按钮；Enter/Space 触发；确认浮层中 Enter 默认取消，Escape 关闭。

## 限制

- 涨跌颜色由 `UseTrend(c, GreenUp|RedUp)` 按窗口设置，默认绿涨红跌；方向同时用箭头与正负号表达，不只靠颜色。
