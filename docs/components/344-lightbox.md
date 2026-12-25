# 344 Lightbox 灯箱

## 用途

全窗口浏览图片：左右切换、显示说明文字，Escape 关闭后焦点回到触发控件。

## 最小示例

```go
images := []data.ViewerImage{{ID: "hall", Source: ui.NewBitmap(examplePhoto), Alt: "The grand hall"}}
open, index := ui.NewSignal(false), ui.NewSignal(0)
view := func() {
	input.Button("View photos", func() { open.Set(true) }, input.ButtonOptions{})
	media.Lightbox(open, index, images, media.LightboxOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Lightbox[V ui.ListValue[data.ViewerImage]](open *ui.Signal[bool], index *ui.Signal[int], images V, opts LightboxOptions)

type LightboxOptions struct {
	// OnChange runs as the user moves to the picture at index.
	OnChange func(index int)
	// OnClose runs as the user closes the lightbox.
	OnClose func()
}
```

与 ImageViewer 共用 `ViewerImage`（`Source`、`Alt`）。`Alt` 同时是说明文字。

## 状态

- 黑色遮罩铺满窗口，图片按 Contain 居中；首尾时对应切换按钮禁用。
- 打开时按弹层时长淡入，减少动画时直接出现。

## 事件

交互动作由选项中的回调处理：`OnChange`、`OnClose`。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| ← / → | 上一张 / 下一张 |
| Home / End | 第一张 / 最后一张 |
| Escape | 关闭并把焦点还给打开它的控件 |

## 限制

- 不提供缩放与平移；需要时请用 ImageViewer。
