# 486 CurrencyInput 货币输入

## 用途

以最小单位（分）的整数保存金额，避免浮点误差；显示币种符号，未聚焦时按千分位分组，聚焦后显示纯数字便于编辑。

## 最小示例

```go
cents := ui.NewSignal(int64(123450))
view := func() {
	core.Use(nil, func() {
		input.CurrencyInput(cents, input.CurrencyInputOptions{Symbol: "$", Label: "Price"})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CurrencyInput(value *ui.Signal[int64], opts CurrencyInputOptions) (root, in ui.Element)

type CurrencyInputOptions struct {
	// Symbol goes before the amount, as "$" or "¥"; empty shows none.
	Symbol string
	// Decimals is the minor unit digits; zero is 2. NoFraction makes it 0, as for JPY.
	Decimals   int
	NoFraction bool
	// Label names the field for assistive technology.
	Label string
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Symbol` | `string` | `""` | 前缀符号，如 `$`、`¥`。 |
| `Decimals` | `int` | 2 | 小数位，0–6，越界 panic。 |
| `NoFraction` | `bool` | `false` | 无小数（如日元）；与 `Decimals` 同设 panic。 |
| `Label` | `string` | `""` | 无障碍名称。 |
| `Error` | `func() string` | `""` | 调用方错误信息。 |

## 状态

非法输入或小数位过多时保留输入并显示具体错误，值不变。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦；文本编辑、选择、剪贴板与撤销由 MyGo 编辑器提供。

## 限制

千分位与小数点固定为 `,` 与 `.`。
