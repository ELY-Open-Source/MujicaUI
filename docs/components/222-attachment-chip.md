# 222 AttachmentChip 附件标签

## 用途

附件名、类型、大小、上传进度、移除；失败重试。

## 最小示例

```go
file := chat.Attachment{Name: "guests.csv", Size: 4096, Uploading: true, Progress: 0.4}
view := func() {
	chat.AttachmentChip(func() chat.Attachment { return file }, chat.AttachmentChipOptions{
		OnRemove: func() { fmt.Println("cancel the upload") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AttachmentChip(file func() Attachment, opts AttachmentChipOptions) ui.Element

type AttachmentChipOptions struct {
	// OnRemove runs on a press of the remove button.
	OnRemove func()
	// OnRetry runs on a press of retry on a failed upload.
	OnRetry func()
}
```

`Attachment.Name` 必填；`Type` 为 MIME 类型，空值按扩展名选择图标；`Size` 为非负字节数；`Uploading` 默认 false，`Progress` 为 0–1；`Err` 表示上传失败。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

交互动作由选项中的回调处理：`OnRemove`、`OnRetry`。

## 键盘操作

Tab 到移除与重试；Enter、Space 激活。

## 限制

上传由调用方执行，组件只展示进度与结果。
