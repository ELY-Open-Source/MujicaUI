# 491 VerticalSlider 纵向滑块

## 用途

纵向放置的 Slider：上大下小，规则与 Slider 相同（步长网格、刻度、数值气泡）。

## 最小示例

```go
level := ui.NewSignal(40.0)
view := func() {
	input.VerticalSlider(level, input.VerticalSliderOptions{Step: 10, Label: "Level"})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func VerticalSlider(value *ui.Signal[float64], opts VerticalSliderOptions) ui.Element

type VerticalSliderOptions struct {
	Min, Max float64
	// Step snaps the value; zero is continuous.
	Step  float64
	Marks []SliderMark
	// Height is the track length; zero is 160.
	Height float32
	// ShowValue shows the value beside the thumb while hovered, dragged or focused.
	ShowValue bool
	Format    func(float64) string
	Label     string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Min`, `Max` | `float64` | 0–100 | 范围。 |
| `Step` | `float64` | 连续 | 步长。 |
| `Marks` | `[]SliderMark` | `nil` | 刻度与标签。 |
| `Height` | `float32` | 160 | 轨道长度；负数 panic。 |
| `ShowValue` | `bool` | `false` | 悬停、拖动或聚焦时显示数值。 |
| `Format` | `func(float64) string` | 自动 | 数值文字。 |
| `Label` | `string` | `""` | 名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

菱形滑块，悬停与拖动放大；填充段为 AccentText。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Up/Right 增大，Down/Left 减小，Home/End 到两端；点击或拖动设置。

## 限制

无。
