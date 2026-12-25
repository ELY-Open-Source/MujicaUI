# 178 MarginIndicator

保证金率指示。

## 用途

显示保证金率（维持保证金 / 权益）及其与警戒线、强平线的关系。

## 最小示例

```go
view := func() {
	core.Use(nil, func() {
		finance.MarginIndicator(0.62, finance.MarginIndicatorOptions{})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MarginIndicator[V ui.FloatValue](ratio V, opts MarginIndicatorOptions) ui.Element

type MarginIndicatorOptions struct {
	// Warning and Liquidation are margin ratios, Warning below Liquidation.
	Warning, Liquidation float64
	// Label names the indicator; empty uses the built-in "Margin ratio".
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Warning / Liquidation` | `float64` | 0.8 / 1 | 警戒与强平线；须 0 < Warning < Liquidation。 |
| `Label` | `string` | 内置“Margin ratio” | 名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

安全、追加保证金、强制平仓。

## 事件

无。

## 键盘操作

不获取焦点；以计量角色读出比率、状态与两条线。

## 限制

- 状态同时用图标、文字与颜色表达；两条线粗细不同，并在下方以文字标注。
