# 196 SentimentGauge

## 用途

情绪仪表。

## 最小示例

```go
value := ui.NewSignal(72.0)
view := func() {
	finance.SentimentGauge(value, finance.SentimentGaugeOptions{Label: "Fear & Greed"})
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SentimentGauge[V ui.FloatValue](value V, opts SentimentGaugeOptions) ui.Element

type SentimentGaugeOptions struct {
	// Label names the index, such as "Fear & Greed".
	Label string
	// Size is the dial width; zero is 240 DIPs.
	Size float32
	// Status, Error and Empty follow the caller's loading.
	Status  func() data.DataStatus
	Error   func() string
	Empty   func() bool
	OnRetry func()
}
```

`value` 范围 0—100；`Label` 默认空；`Size` 默认 240 DIP，指定值至少 48 DIP。`Status/Error/Empty` 默认就绪、空文本、false，保留同一尺寸的加载、失败与空占位。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认与数据边界。

## 事件

交互动作由选项中的回调处理：`OnRetry`。

`Retry` 回调报告错误占位的重试请求；数值由调用方更新。

## 键盘操作

Tab 聚焦仪表；方向键和 Home/End 朗读当前数值与区间文字。

## 限制

区间边界为 20、40、60、80；值域错误触发 panic。
