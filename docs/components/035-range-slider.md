# 035 RangeSlider · 范围滑块

## 用途

用两个菱形滑块选择一个区间，如价格范围。两端不会交叉（允许相等）。

## 最小示例

```go
low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
view := func() {
	core.Use(nil, func() {
		input.RangeSlider(low, high, input.RangeSliderOptions{Step: 10, Label: "Price"})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func RangeSlider(low, high *ui.Signal[float64], opts RangeSliderOptions) ui.Element

type RangeSliderOptions struct {
	Min, Max float64
	// Step snaps both ends to Min plus multiples of it; zero is continuous.
	Step  float64
	Marks []SliderMark
	// ShowValue shows both values above the thumbs while hovered, dragged or focused.
	ShowValue bool
	// Format writes a value; nil prints as many decimals as Min and Step need.
	Format func(float64) string
	// Label names the range; the thumbs read "<Label> minimum/maximum, value".
	Label string
}
```

`*low > *high` 时两者交换；超出范围的值被夹回并对齐步长。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Min`, `Max` | `float64` | 0, 0 → 0–100 | 范围。 |
| `Step` | `float64` | 0 | 步长，0 为连续。 |
| `Marks` | `[]SliderMark` | nil | 刻度与文字。 |
| `ShowValue` | `bool` | false | 悬停、拖动或聚焦时显示两端数值；低端提示向左、高端向右，互不遮挡。 |
| `Format` | `func(float64) string` | 按 `Min`、`Step` 所需小数位（连续时至少 1 位） | 数值文字。 |
| `Label` | `string` | "" | 区间名称；两个滑块分别名为“`Label` 最小值”“`Label` 最大值”，数值与范围由 Slider 角色报告。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、拖动、聚焦（各滑块独立焦点环）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab：依次聚焦低端、高端滑块。
- ←/↓、→/↑：一个步长；不能越过另一端。
- Home / End：到范围端点或另一端所在位置。
- 指针按下轨道任意处：移动较近的一端，并把焦点交给它。

## 限制

- MyGo 自带的 `ui.RangeSlider` 使用玻璃质感滑块（ui/widgets.go:419），不符合本库风格；MyGo 也没有双滑块 Base，故每个滑块各是一个 `SliderBase`（报告 Slider 角色、范围与当前值，ui/base.go:128），拖动由外层的 `Dragged`、`PointerPosition` 处理。
- 两个滑块的范围都报告为整条轨道 `Min`–`Max`；“不能越过另一端”这一动态上下限无法告诉辅助技术。
- 按键处理与 Slider 相同：方向取自松开的键，在松开时移动（见 034 限制）。
