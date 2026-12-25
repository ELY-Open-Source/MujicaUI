# 126 ChartBrush 区间刷选

## 用途

选择图表可见区间，支持移动窗口、调整两端和拖动新建范围。

## 最小示例

```go
value := ui.NewSignal([2]float64{20, 60})
view := func() {
	chart.ChartBrush(value, chart.ChartBrushOptions{Label: "Months", Max: 100, Step: 1, Values: []float64{2, 4, 3, 8, 5}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 160, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChartBrush(value *ui.Signal[[2]float64], opts ChartBrushOptions) ui.Element

type ChartBrushOptions struct {
	// Label names the brush for assistive technology; required.
	Label string
	// Min and Max span the track; Min < Max.
	Min, Max float64
	// Step defaults to one hundredth of the span.
	Step float64
	// Values draws a preview line across the track.
	Values []float64
	// Height is the track height; 0 means 48 DIPs.
	Height float32
	Format func(v float64) string
}
```

`value *[2]float64` 为域内严格递增区间；`Label` 必填；有限 `Min < Max`。`Step` 默认跨度的 1/100，负值 panic。`Values` 为预览折线。`Height` 默认 48 DIP，显式高度至少 28 DIP。`Format` 自定义值文本。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

显示选区边框与两端手柄；自身或祖先禁用时保持区间。拖动窗口到边缘保持跨度。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 按起点、窗口、终点顺序聚焦；方向键移动一个步长；手柄 PageUp/PageDown 移动十个步长；Home/End 到域边界。

## 限制

范围至少保留一个 Step。预览切片按身份缓存，更新数据时替换切片。调用方负责图表缩放和查询。
