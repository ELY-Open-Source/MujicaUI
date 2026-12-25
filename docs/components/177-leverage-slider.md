# 177 LeverageSlider

杠杆滑块。

## 用途

在预设杠杆档位间选择草稿值，显示高风险与极高风险区间提示，按“确认”后才写入值。

## 最小示例

```go
leverage := ui.NewSignal(5.0)
view := func() {
	core.Use(nil, func() {
		finance.LeverageSlider(leverage, finance.LeverageSliderOptions{Warning: 10, Danger: 50}).OnChange(func() {
			fmt.Println("leverage", leverage.Peek())
		})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func LeverageSlider(value *ui.Signal[float64], opts LeverageSliderOptions) ui.Element

type LeverageSliderOptions struct {
	// Levels are the rising leverages; nil means 1× to 100×.
	Levels []float64
	// Warning and Danger start the risk zones; zero omits one.
	Warning, Danger float64
	// Label names the slider; empty uses the built-in "Leverage".
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Levels` | `[]float64` | 1–100 八档 | 递增档位，至少两档。 |
| `Warning / Danger` | `float64` | 0 | 高风险与极高风险起点；Danger 须大于 Warning。 |
| `Label` | `string` | 内置“Leverage” | 名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦、拖动、高风险、极高风险、草稿未确认、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦滑块：←/↓ 与 →/↑ 逐档、Home/End 到两端；Tab 到达确认按钮。

## 限制

- 滑块命中区高 44 DIP；风险区间以色带、图标和文字共同表达。
