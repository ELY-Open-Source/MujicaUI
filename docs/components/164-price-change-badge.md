# 164 PriceChangeBadge

涨跌徽标。

## 用途

显示涨跌额与涨跌幅，带箭头、正负号与语义底色。

## 最小示例

```go
view := func() {
	core.Use(nil, func() {
		finance.PriceChangeBadge(-5.62, -1.35, finance.PriceChangeBadgeOptions{})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PriceChangeBadge[V, W ui.FloatValue](change V, percent W, opts PriceChangeBadgeOptions) ui.Element

type PriceChangeBadgeOptions struct {
	// Decimals of the amount, zero meaning 2; percents show 2.
	Decimals int
	// HidePercent shows only the amount.
	HidePercent bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Decimals` | `int` | 2 | 涨跌额小数位。 |
| `HidePercent` | `bool` | false | 只显示涨跌额。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

上涨、下跌、持平。

## 事件

无。

## 键盘操作

不获取焦点；无障碍名称含方向词与数值。

## 限制

- 涨跌颜色由 `UseTrend(c, GreenUp|RedUp)` 按窗口设置，默认绿涨红跌；方向同时用箭头与正负号表达，不只靠颜色。
