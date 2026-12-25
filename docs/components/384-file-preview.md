# FilePreview

## 用途

展示图片、文本、代码和不支持类型说明。

## 最小示例

```go
file := files.PreviewFile{Name: "seal.go", Text: "package court\nfunc Seal() {}"}
view := func() {
	core.Use(nil, func() {
		files.FilePreview(func() files.PreviewFile { return file }, files.FilePreviewOptions{}).Style(s.Height(240))
	})
}
ui.Render(view, 500, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FilePreview(file func() PreviewFile, opts FilePreviewOptions) ui.Element

type FilePreviewOptions struct {
	// Status follows and shows the caller's read in progress or failed.
	Status func() data.DataStatus
	Error  func() string
	// OnClose, OnOpen and OnRetry run as the user asks for them.
	OnClose, OnOpen, OnRetry func()
}
```

Name 必填；Image、Text、Language、Size 为调用方数据；Status、Error 描述加载状态。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

内容就绪、加载、失败、不支持类型。

## 事件

交互动作由选项中的回调处理：`OnClose`、`OnOpen`、`OnRetry`。

## 键盘操作

Escape 关闭；Tab 到操作；文本支持选择与复制。

## 限制

读取和解码由调用方提供；预览作为内嵌面板布局。
