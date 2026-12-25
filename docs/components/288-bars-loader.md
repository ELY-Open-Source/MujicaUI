# 288 BarsLoader 条形加载

## 用途

四根竖条依次升降的加载标记。

## 最小示例

```go
view := func() {
	feedback.BarsLoader(feedback.LoaderOptions{Size: 20, Label: "Indexing"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func BarsLoader(opts LoaderOptions) ui.Element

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
| Size | float32 | 0（即 16） | 标记高度。 |
| Label | string | 内置“加载中” | 朗读文字。 |
| ShowLabel | bool | false | 显示文字。 |
| Color | ui.Color | AccentText | 颜色。 |

见 DotsLoader。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 条高吸附像素；只在绘制时动画。
- 减少动画：静止并显示文字。

## 事件

- 无。

## 键盘操作

- 无。

## 限制

- 无。
