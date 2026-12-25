# 199 PerformanceChart

## 用途

收益曲线。

## 最小示例

```go
values := []float64{100, 110, 95, 120}
benchmark := []float64{100, 105, 108, 112}
times := []time.Time{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)}
view := func() {
	core.Use(nil, func() {
		frame := chart.ChartFrame{Label: "Performance",
			OnPoint:  func(i int) { fmt.Println(i) },
			OnToggle: func(name string) { fmt.Println(name) }}
		finance.PerformanceChart(values, finance.PerformanceChartOptions{Frame: frame,
			Times:     func() []time.Time { return times },
			Benchmark: func() []float64 { return benchmark }})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PerformanceChart[V ui.ListValue[float64]](values V, opts PerformanceChartOptions) ui.Element

type PerformanceChartOptions struct {
	Frame chart.ChartFrame
	// Version follows and must change when values change in place.
	Version func() int
	// Times follows and dates each value; required, ascending.
	Times func() []time.Time
	// Benchmark follows and is compared against the portfolio; nil shows none.
	Benchmark           func() []float64
	Name, BenchmarkName string
}
```

`Version` 在原地修改净值或基准时递增。

`values` 为正净值；`Times` 必填且递增；`Benchmark` nil 隐藏或与净值等长。`Frame.Label` 必填；`Name/BenchmarkName` 默认本地化名称。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认与数据边界；图表的 Frame 支持加载、空、失败占位。

## 事件

无。

## 键盘操作

Tab 聚焦图和图例；方向键读数；Space 切换序列。

## 限制

净值先归一化为累计收益；最大回撤取峰值到谷值；日期与报价由调用方提供。
