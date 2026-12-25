# 485 ScrubInput 拖动数值输入

## 用途

按住标签左右拖动调整数值，每 4 DIP 一步；旁边的 NumberInput 可直接输入。范围、步长与精度规则与 NumberInput 相同。

## 最小示例

```go
opacity := ui.NewSignal(0.6)
view := func() {
	input.ScrubInput("Opacity", opacity, input.ScrubInputOptions{Max: 1, Step: 0.1})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ScrubInput(label string, value *ui.Signal[float64], opts ScrubInputOptions) (root, in ui.Element)

type ScrubInputOptions struct {
	Min, Max  float64
	Step      float64
	Precision int
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Min`, `Max` | `float64` | 无界 | 相等表示无界。 |
| `Step` | `float64` | 1 | 每一步的增量。 |
| `Precision` | `int` | 取自 Step | 保留小数位。 |

## 状态

标签悬停或拖动时变为强调色；拖到边界即停止。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

标签不可聚焦；键盘在输入框内用 Up/Down 步进或直接输入。

## 限制

拖动只对指针可用。
