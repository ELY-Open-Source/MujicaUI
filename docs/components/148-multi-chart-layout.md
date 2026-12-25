# 148 MultiChartLayout

## 用途

1、2、4、6 宫格多图；独立品种与周期；布局切换不丢状态。

## 最小示例

```go
state := ui.NewSignal(chart.MultiChartState{Count: 2})
view := func() {
	chart.MultiChartLayout(state, chart.MultiChartLayoutOptions{Height: 200}, func(i int, cell *ui.Signal[chart.ChartCell]) {
		symbol := ui.NewSignal(cell.Peek().Symbol)
		ui.Watch(func() string { return cell.Get().Symbol }, func(v, _ string) { symbol.Set(v) })
		field, _ := input.TextInput(symbol, input.TextInputOptions{Label: "Symbol"})
		field.OnChange(func() {
			v := cell.Peek()
			v.Symbol = symbol.Peek()
			cell.Set(v)
		})
	})
}
ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MultiChartLayout(state *ui.Signal[MultiChartState], opts MultiChartLayoutOptions, cell func(i int, cell *ui.Signal[ChartCell])) ui.Element

type MultiChartLayoutOptions struct {
	// Height of the grid; zero is 480.
	Height float32
}
```

Count 支持 1、2、4、6，零值为 1；Cells 保存六个独立品种、周期与窗口；Active 指向可见单元。Height 默认 480。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浅深主题沿用窗口设置；交互组件遵循祖先 Disabled；调用方持有选择及展开状态。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入布局组，方向键移动焦点，Space 切换；Tab 进入各图表独立操作。

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
