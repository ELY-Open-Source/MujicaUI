# 445 UptimeBar · 可用性条

## 用途

按日展示可用性，以条高与文字区分状态。

## 最小示例

```go
days := []devtools.UptimeDay{{Date: core.Date{Year: 2026, Month: 10, Day: 1}, Uptime: 1}, {Date: core.Date{Year: 2026, Month: 10, Day: 2}, Uptime: 0.91, Note: "Recovery"}}
view := func() {
	core.Use(nil, func() {
		devtools.UptimeBar(days, devtools.UptimeBarOptions{Frame: chart.ChartFrame{
			Label:   "API uptime",
			OnPoint: func(i int) { fmt.Println("day", i) },
			OnRetry: func() { fmt.Println("retry") },
		}})
	})
}
ui.Render(view, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func UptimeBar[V ui.ListValue[UptimeDay]](days V, opts UptimeBarOptions) ui.Element

type UptimeBarOptions struct {
	Frame chart.ChartFrame
	// Degraded and Down default to 0.999 and 0.95.
	Degraded, Down float64
}
```

Frame.Label 必填；Frame.Height 默认 36 DIP；Frame.Status、Error 控制状态；Degraded 默认 0.999，Down 默认 0.95；Uptime 为 0 到 1，NaN 表示缺少数据。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

正常、降级、中断、缺测、空数据、加载、失败、父级禁用。

## 事件

无。

## 键盘操作

Tab 聚焦图；方向键逐日移动；Home、End 到边界；Escape 清除读取。

## 限制

大数据按像素列汇总；更新数据时提交新切片。
