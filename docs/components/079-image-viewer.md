# 079 ImageViewer · 图片查看器

## 用途

在窗口上方的模态层中查看图片：放大、缩小、平移、适应窗口、上一张/下一张，以及键盘操作与关闭。

## 最小示例

```go
picture := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="240" height="160"><rect width="240" height="160" fill="#AD9164"/><path d="M120 20 L200 80 L120 140 L40 80 Z" fill="#7D2034"/></svg>`))
open, index := ui.NewSignal(true), ui.NewSignal(0)
view := func() {
	data.ImageViewer(open, index, []data.ViewerImage{{ID: "rose", Source: picture, Alt: "Rose window"}}, data.ImageViewerOptions{})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ImageViewer[V ui.ListValue[ViewerImage]](open *ui.Signal[bool], index *ui.Signal[int], images V, opts ImageViewerOptions)

type ImageViewerOptions struct {
	// OnChange runs as the user moves to the picture at index.
	OnChange func(index int)
	// OnClose runs as the user closes the viewer; setting open again keeps it.
	OnClose func()
}
```

`ViewerImage` 字段：`Source`（`*ui.Bitmap` 或 `*ui.SVG`，必填）、`Alt`（说明文字与无障碍名称）。

## 状态

缩放 25%–800%（相对适应窗口），按钮在边界处禁用；适应窗口时“适应”按钮禁用；首张/末张时上一张/下一张禁用。

## 事件

交互动作由选项中的回调处理：`OnChange`、`OnClose`。

## 键盘操作

- + / -：放大、缩小；0：适应窗口。
- ←/→：上一张、下一张；Shift+方向键：平移。
- 滚轮：缩放；拖动图片：平移。
- Escape：关闭；Tab 在工具按钮与图片之间移动。

## 限制

- 基于 MyGo `ui.DialogBase`，焦点限制与关闭后的焦点恢复由 MyGo 处理。
- 图片解码由调用方完成（`ui.DecodeBitmap`），组件不读取文件或网络。
- 不支持旋转与触控板捏合手势。
