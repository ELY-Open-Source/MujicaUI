# 166 Level2Quotes

多档行情。

## 用途

并排显示买卖各 N 档的价格、数量与委托笔数；档位变化时高亮一次，并以箭头标出数量增减。

## 最小示例

```go
book := finance.Level2Data{Bids: []finance.L2Level{{Price: 100, Size: 500, Orders: 12}}, Asks: []finance.L2Level{{Price: 100.01, Size: 200, Orders: 3}}}
view := func() {
	core.Use(nil, func() {
		finance.Level2Quotes(func() finance.Level2Data { return book }, finance.Level2QuotesOptions{})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Level2Quotes(levels func() Level2Data, opts Level2QuotesOptions) ui.Element

type Level2QuotesOptions struct {
	// Decimals of prices and sizes; zero means 2 and 0.
	Decimals, SizeDecimals int
	// Levels shown each side; zero means 5.
	Levels int
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Decimals / SizeDecimals` | `int` | 2 / 0 | 价格与数量小数位。 |
| `Levels` | `int` | 5 | 每侧档数；不足的档位显示“—”。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、档位变化高亮（减少动画时只显示箭头）、空档。

## 事件

无。

## 键盘操作

不获取焦点；每行有包含档位、价格、数量和笔数的无障碍名称。

## 限制

- 价格变化视为新档位，不标增减箭头。
- 涨跌颜色由 `UseTrend(c, GreenUp|RedUp)` 按窗口设置，默认绿涨红跌；方向同时用箭头与正负号表达，不只靠颜色。
