# 176 PnLDisplay

盈亏显示。

## 用途

并列显示已实现、未实现与当日盈亏，带正负号、箭头与语义色；可切换隐私遮蔽。

## 最小示例

```go
hidden := ui.NewSignal(false)
view := func() {
	core.Use(nil, func() {
		finance.PnLDisplay(func() finance.PnL { return finance.PnL{Realized: 1200.5, Unrealized: -340.2, Today: 88} }, hidden, finance.PnLDisplayOptions{Currency: "$"})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PnLDisplay(pnl func() PnL, hidden *ui.Signal[bool], opts PnLDisplayOptions) ui.Element

type PnLDisplayOptions struct {
	// Decimals of the amounts; zero means 2.
	Decimals int
	// Currency prefixes each amount, as "$".
	Currency string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Decimals` | `int` | 2 | 小数位。 |
| `Currency` | `string` | "" | 金额前缀，例如 "$"。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

正、负、零；已遮蔽。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 到达遮蔽按钮，Enter/Space 切换。

## 限制

- 遮蔽时无障碍名称只读出“已隐藏”，不读出金额。
- 涨跌颜色由 `UseTrend(c, GreenUp|RedUp)` 按窗口设置，默认绿涨红跌；方向同时用箭头与正负号表达，不只靠颜色。
