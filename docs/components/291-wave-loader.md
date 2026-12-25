# 291 WaveLoader 波形加载

## 用途

一条向右流动的正弦线加载标记。

## 最小示例

```go
view := func() {
	feedback.WaveLoader(feedback.LoaderOptions{Label: "Speaking", ShowLabel: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func WaveLoader(opts LoaderOptions) ui.Element

type LoaderOptions struct {
	// Size is the mark's height in DIPs; zero means 16.
	Size float32
	// Label is read out; empty means "Loading".
	Label     string
	ShowLabel bool
	// Color paints the mark; zero uses AccentText.
	Color s.Color
}
```

`LoaderOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Size | float32 | 0（即 16） | 标记高度，宽为 2.5 倍。 |
| Label | string | 内置“加载中” | 朗读文字。 |
| ShowLabel | bool | false | 显示文字。 |
| Color | ui.Color | AccentText | 颜色。 |

见 DotsLoader。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 路径点吸附像素。
- 减少动画：静止的波形并显示文字。

## 事件

- 无。

## 键盘操作

- 无。

## 限制

- 无。
