# 492 ColorPalette 预设色板

## 用途

从预设色块中选择颜色，可附带自定义颜色入口（复用 ColorPicker）。选中色块有内框与对勾，标记颜色按对比度自动取深或浅。

## 最小示例

```go
color := ui.NewSignal(s.Hex("#7D2034"))
view := func() {
	input.ColorPalette(color, []input.ColorSwatch{
		{Color: s.Hex("#7D2034"), Name: "Wine"},
		{Color: s.Hex("#AD9164"), Name: "Old gold"},
		{Color: s.Hex("#355E80"), Name: "Slate blue"},
	}, input.ColorPaletteOptions{Custom: true, Label: "Tag color"})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ColorPalette[V ui.ListValue[ColorSwatch]](value *ui.Signal[s.Color], swatches V, opts ColorPaletteOptions) ui.Element

type ColorPaletteOptions struct {
	// Columns is the grid width in swatches; zero is 8.
	Columns int
	// Custom adds a ColorPicker after the swatches for any other color.
	Custom bool
	// Label names the palette for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Columns` | `int` | 8 | 每行色块数；负数 panic。 |
| `Custom` | `bool` | `false` | 显示自定义颜色入口。 |
| `Label` | `string` | `""` | 组名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

悬停加深边框；选中有内框与对勾；每个色块提示其名称。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

色板是一个 Tab 停靠点；左右键逐个移动，上下键跨行，Enter/Space 选择。

## 限制

无。
