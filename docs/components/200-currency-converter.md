# 200 CurrencyConverter

## 用途

货币换算。

## 最小示例

```go
amount, from, to := ui.NewSignal(100.0), ui.NewSignal("USD"), ui.NewSignal("JPY")
rate := ui.NewSignal(149.37)
currencies := []finance.Currency{{Code: "USD", Name: "US Dollar", Decimals: 2}, {Code: "JPY", Name: "Yen"}}
view := func() {
	core.Use(nil, func() {
		finance.CurrencyConverter(amount, from, to, currencies, finance.CurrencyConverterOptions{Rate: rate.Get,
			OnPairChange: func(from, to string) { rate.Set(0) }})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CurrencyConverter(amount *ui.Signal[float64], from, to *ui.Signal[string], currencies []Currency, opts CurrencyConverterOptions) ui.Element

type CurrencyConverterOptions struct {
	Rate func() float64
	// RateFrom and RateTo identify refreshed rates, including equal rates.
	RateFrom, RateTo func() string
	RateTime         func() time.Time
	// OnPairChange asks the caller for the new pair's rate.
	OnPairChange func(from, to string)
	// OnResult runs with the converted amount as it changes; NaN while there is no rate.
	OnResult func(result float64)
}
```

`RateFrom/RateTo` 指定汇率所属货币对，支持数值相同的刷新结果；货币小数位范围 0—12。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认；交互区域支持聚焦与选中，Disabled 参数控制禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnPairChange`、`OnResult`。

## 键盘操作

Tab 到达金额、币种和互换；方向键步进、选择；Enter/Space 互换。

## 限制

币种切换产生 PairChanged，调用方立即将 Rate 置 0 并获取新汇率；结果按目标货币精度取整。
