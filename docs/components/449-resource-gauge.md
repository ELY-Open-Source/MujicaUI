# 449 ResourceGauge · 资源仪表

## 用途

展示 CPU、内存与磁盘使用量和阈值状态。

## 最小示例

```go
readings := []devtools.ResourceReading{{ID: "cpu", Name: "CPU", Used: 45, Total: 100}, {ID: "memory", Name: "Memory", Used: 6.4, Total: 8, Unit: "GB"}, {ID: "disk", Name: "Disk", Used: 470, Total: 500, Unit: "GB"}}
view := func() {
	core.Use(nil, func() {
		devtools.ResourceGauge(readings, devtools.ResourceGaugeOptions{OnRetry: func() { fmt.Println("retry") }})
	})
}
ui.Render(view, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ResourceGauge[V ui.ListValue[ResourceReading]](readings V, opts ResourceGaugeOptions) ui.Element

type ResourceGaugeOptions struct {
	// Warn and Critical default to 0.7 and 0.9.
	Warn, Critical float64
	// Height of each dial; zero means 150.
	Height float32
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}
```

Warn 默认 0.7，Critical 默认 0.9，须 0 < Warn < Critical < 1；Height 默认 150 DIP；Status、Error 控制加载与失败；Name 必填，Total 为有限正数，Used 在 0 到 Total 内。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

正常、偏高、危险、空资源、加载、失败、父级禁用。

## 事件

交互动作由选项中的回调处理：`OnRetry`。

## 键盘操作

Tab 聚焦仪表；方向键读取数值与阈值文字。

## 限制

资源采样与容量换算由调用方完成。
