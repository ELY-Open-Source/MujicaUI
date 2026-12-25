# 417 MailComposer 邮件编辑器

## 用途

编辑收件人、抄送、密送、主题、正文和附件，将草稿交给调用方保存。

## 最小示例

```go
draft := ui.NewSignalFunc(messaging.MailDraft{To: []string{"uika@example.com"}},
	func(_, _ messaging.MailDraft) bool { return false })
view := func() {
	core.Use(nil, func() {
		messaging.MailComposer(draft, messaging.MailComposerOptions{
			OnSaveDraft: func(d messaging.MailDraft) {}, // store d
			OnSend:      func() { draft.Set(messaging.MailDraft{}) },
		})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MailComposer(draft *ui.Signal[MailDraft], opts MailComposerOptions) ui.Element

type MailComposerOptions struct {
	// Contacts follows; nil is none.
	Contacts func() []Contact
	// OnSaveDraft saves rested edits or manual requests; required.
	OnSaveDraft func(MailDraft)
	// OnAttach asks the caller to pick files; nil hides Attach.
	OnAttach func()
	// OnSend requests sending; OnDiscard requests discarding the draft.
	OnSend, OnDiscard func()
}
```

`MailDraft` 保存 `To`、`Cc`、`Bcc`、`Subject`、`Body`、`Attachments`。`Contacts` 提供联系人。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

载入含抄送、密送地址的草稿时自动显示对应字段；点击地址字段标签会聚焦编辑器。

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSaveDraft`、`OnAttach`、`OnSend`、`OnDiscard`。

`Sent` 表示发送请求，`Discarded` 表示舍弃请求。编辑后静置两秒调用 OnSaveDraft；手动保存立即回调。

## 键盘操作

Tab 访问字段与操作；Cmd/Ctrl+S 保存草稿；组件内 Cmd/Ctrl+Enter 发送；正文 Enter 换行。

## 限制

邮箱语法由 net/mail.ParseAddress 校验；实际发送、附件选择与存储由调用方处理；保存回调在界面线程运行。
