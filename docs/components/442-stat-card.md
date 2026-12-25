# 442 StatCard · 统计卡片

## 用途

展示调用方统计值、变化率和迷你趋势图。

## 最小示例

```go
value := "12,480"
opts := devtools.StatCardOptions{
	Label:     "Requests",
	Change:    func() float64 { return 0.12 },
	HasChange: func() bool { return true },
	Trend:     func() []float64 { return []float64{3, 5, 4, 8} },
	OnRetry:   func() { fmt.Println("retry") },
}
view := func() {
	core.Use(nil, func() { devtools.StatCard(value, opts) })
}
ui.Render(view, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func StatCard[V ui.StringValue](value V, opts StatCardOptions) ui.Element

type StatCardOptions struct {
	Label string
	// Change follows and is relative; 0.12 means +12%, shown with HasChange.
	Change    func() float64
	HasChange func() bool
	// LowerIsBetter colors a fall as good, as for latency.
	LowerIsBetter bool
	// Trend follows and draws a sparkline; nil hides it.
	Trend  func() []float64
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}
```

Label 必填；Change 是相对变化；HasChange 开启变化说明；LowerIsBetter 反转好坏；Trend 为趋势值；Status、Error 控制加载与错误。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

值与变化率、趋势、加载、失败、父级禁用。

## 事件

交互动作由选项中的回调处理：`OnRetry`。

## 键盘操作

Tab 聚焦趋势或重试；方向键读取数据；Enter 激活重试。

## 限制

卡片最小高度 116 DIP，随桌面文本缩放增长；统计值由调用方计算。
