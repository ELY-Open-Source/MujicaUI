# 490 Knob 旋钮

## 用途

圆形旋钮：上下拖动或方向键调整数值，显示刻度、数值弧和菱形指针。

## 最小示例

```go
gain := ui.NewSignal(35.0)
view := func() {
	input.Knob(gain, input.KnobOptions{Label: "Gain", Ticks: 11})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Knob(value *ui.Signal[float64], opts KnobOptions) ui.Element

type KnobOptions struct {
	Min, Max float64
	// Step snaps the value; zero is continuous, moving 1% per arrow press.
	Step float64
	// Ticks draws that many evenly spaced marks around the dial; zero draws none.
	Ticks int
	// Size is the dial diameter; zero is 56.
	Size float32
	// Format writes the value under the dial; nil prints as many decimals as Min and Step need.
	Format func(float64) string
	// Label names the knob and shows above it.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Min`, `Max` | `float64` | 0–100 | 范围；`Max <= Min` panic。 |
| `Step` | `float64` | 连续 | 步长，按 NumberInput 网格吸附。 |
| `Ticks` | `int` | 0 | 刻度数；负数 panic。 |
| `Size` | `float32` | 56 | 直径。 |
| `Format` | `func(float64) string` | 自动 | 数值文字。 |
| `Label` | `string` | “Knob” | 名称与标题。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

悬停与拖动时表盘变亮；焦点环为圆形。基于 MyGo SliderBase，读屏视为滑块。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

方向键按步调整（连续时每步 1%），Home/End 到两端；上拖增大，160 DIP 走完全程。

## 限制

无。
