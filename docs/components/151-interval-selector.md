# 151 IntervalSelector

## 用途

1m 至 1M 周期；分组；收藏周期。

## 最小示例

```go
value := ui.NewSignal(chart.Interval("1h"))
favorites := ui.NewSignalFunc([]chart.Interval{"1m", "1h", "1D"}, slices.Equal[[]chart.Interval])
view := func() {
	chart.IntervalSelector(value, favorites)
}
ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func IntervalSelector(value *ui.Signal[Interval], favorites *ui.Signal[[]Interval]) ui.Element
```

value 为 Intervals 中的周期；favorites 保存收藏列表；Disabled 禁用选择与收藏。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浅深主题沿用窗口设置；交互组件遵循祖先 Disabled；调用方持有选择及展开状态。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入收藏组，方向键移动焦点，Space 选择；Tab 遍历弹层周期和收藏按钮，Enter 激活，Escape 关闭。

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
