# 123 ChartCrosshair 十字光标

## 用途

绘制横纵十字线和轴侧读数标签，提供最近数据点吸附。

## 最小示例

```go
view := func() {
	x := chart.ChartAxis(chart.ChartAxisOptions{Max: 10})
	y := chart.ChartAxis(chart.ChartAxisOptions{Side: chart.SideLeft, Max: 100})
	hair := chart.ChartCrosshair(chart.ChartCrosshairOptions{X: &x, Y: &y})
	ui.Box().Style(s.Size(s.Fill, s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
		plot := ui.Rect{X: r.X + 60, Y: r.Y + 20, W: r.W - 80, H: r.H - 60}
		x.Draw(p, plot)
		y.Draw(p, plot)
		hair.Draw(p, plot, x.Map(plot, 5), y.Map(plot, 70))
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChartCrosshair(opts ChartCrosshairOptions) ChartCrosshairPart

type ChartCrosshairOptions struct {
	// X draws vertical lines; Y draws horizontal lines.
	X, Y *ChartAxisPart
	// Reach defaults to 24 DIPs for point snapping.
	Reach float32
}
```

`X, Y *ChartAxisPart`：至少提供一条轴。`Reach` 默认 24 DIP，负值 panic。

## 状态

静态部件；随调用方传入的坐标变化。移动路径使用像素网格对齐。

## 事件

无。

## 键盘操作

与 Chart 的 `Pick`、`Anchor`、`Readout` 组合，方向键逐点显示并朗读数值。
