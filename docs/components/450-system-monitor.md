# 450 SystemMonitor · 系统监视器

## 用途

在同一时间轴上组合多资源折线，展示最新采样值。

## 最小示例

```go
times := []time.Time{time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC), time.Date(2026, 10, 5, 9, 0, 5, 0, time.UTC)}
metrics := []devtools.MonitorMetric{{ID: "cpu", Name: "CPU", Unit: "%", Samples: []float64{42, 51}}, {ID: "memory", Name: "Memory", Unit: "GB", Samples: []float64{3.2, 3.4}}}
view := func() {
	core.Use(nil, func() {
		devtools.SystemMonitor(times, metrics, devtools.SystemMonitorOptions{OnRetry: func() { fmt.Println("retry") }})
	})
}
ui.Render(view, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SystemMonitor[T ui.ListValue[time.Time], M ui.ListValue[MonitorMetric]](times T, metrics M, opts SystemMonitorOptions) ui.Element

type SystemMonitorOptions struct {
	// Height of each chart; zero means 110.
	Height float32
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}
```

Height 为单图高度，默认 110 DIP；Status、Error 控制加载与失败；每个 MonitorMetric.Name 必填，Samples 与 times 等长。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

实时采样、空资源、加载、失败、父级禁用。

## 事件

交互动作由选项中的回调处理：`OnRetry`。

## 键盘操作

Tab 到图例及图；方向键读取采样点；Home、End 到边界。

## 限制

采样由调用方提供；更新采样提交新切片；NaN 表示缺测。
