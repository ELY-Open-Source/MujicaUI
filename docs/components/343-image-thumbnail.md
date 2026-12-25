# 343 ImageThumbnail 缩略图

## 用途

固定尺寸、按比例裁切的可点击缩略图，带选中、加载中和加载失败状态。

## 最小示例

```go
photo := ui.NewBitmap(examplePhoto)
selected := ui.NewSignal(false)
view := func() {
	media.ImageThumbnail(photo, media.ImageThumbnailOptions{Alt: "Grand hall", Aspect: 4.0 / 3, Selected: selected.Get,
		OnClick: func() { selected.Set(!selected.Peek()) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ImageThumbnail(src ui.ImageSource, opts ImageThumbnailOptions) ui.Element

type ImageThumbnailOptions struct {
	// Width is the thumbnail's width; zero means 96.
	Width float32
	// Aspect is width over height, cropped; zero is 1.
	Aspect float32
	// Selected follows; nil is not selected.
	Selected func() bool
	// Loading and Err follow and show the load state at one size.
	Loading func() bool
	Err     func() error
	// Alt names the picture; required.
	Alt string
	// OnClick runs as the thumbnail is activated.
	OnClick func()
}
```

`src` 为 nil 时显示占位图标。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Width` | `float32` | 0（即 96） | 宽度。 |
| `Aspect` | `float32` | 0（即 1） | 宽除以高，图片按 Cover 裁切填满。 |
| `Selected` | `func() bool` | false | 选中：2 DIP 强调边框加右上角菱形。 |
| `Loading` | `func() bool` | false | 显示加载标记，尺寸不变。 |
| `Err` | `func() error` | nil | 显示失败图标；错误文字作为提示与描述。 |
| `Alt` | `string` | 必填 | 替代说明，为空时 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停（边框加深）、聚焦、选中、加载、失败、禁用，所有状态尺寸相同。

## 事件

交互动作由选项中的回调处理：`OnClick`。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 聚焦缩略图 |
| Enter / Space | 激活 |

## 限制

- 选中状态由调用方保存；组件只报告点击。
