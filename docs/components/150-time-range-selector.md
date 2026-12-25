# 150 TimeRangeSelector

## 用途

1D、5D、1M、3M、YTD、1Y、5Y、自定义；键盘导航。

## 最小示例

```go
value := ui.NewSignal(chart.MarketRange{Preset: chart.Range1M})
view := func() {
	chart.TimeRangeSelector(value, chart.TimeRangeSelectorOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TimeRangeSelector(value *ui.Signal[MarketRange], opts TimeRangeSelectorOptions) ui.Element

type TimeRangeSelectorOptions struct {
	// Today marks the calendar's today; zero uses the clock.
	Today core.Date
}
```

MarketRange.Preset 默认 Range1D；Custom 保存 DateRange。Today 零值跟随系统日期，Bounds 使用调用方时间和时区。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浅深主题沿用窗口设置；交互组件遵循祖先 Disabled；调用方持有选择及展开状态。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入预设组，左右方向键移动焦点，Space 选择；自定义日期通过 DateRangePicker 键盘操作。

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
