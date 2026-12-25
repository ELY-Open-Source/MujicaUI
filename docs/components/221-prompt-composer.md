# 221 PromptComposer 提示编辑器

## 用途

多行输入；Enter 发送、Shift+Enter 换行可配置；输入法组合期间不发送；附件与工具插槽。

## 最小示例

```go
prompt := ui.NewSignal("")
view := func() {
	chat.PromptComposer(prompt, func() {
		fmt.Println("send", prompt.Get())
		prompt.Set("")
	}, chat.PromptComposerOptions{Placeholder: "Ask the herald"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PromptComposer(value *ui.Signal[string], onSubmit func(), opts PromptComposerOptions) (root, in ui.Element)

type PromptComposerOptions struct {
	Placeholder string
	// Label names the field; empty uses the built-in "Message".
	Label string
	// CmdEnterSends sends with Cmd+Enter (Ctrl+Enter) and makes Enter a newline.
	CmdEnterSends bool
	// Composing follows and blocks submission while the caller's input method composes.
	Composing func() bool
	// MaxHeight caps input height; zero means 200 DIPs.
	MaxHeight float32
	// Attachments builds the row above the field, as AttachmentChips.
	Attachments func()
	// Tools and Actions build opposite ends of the toolbar.
	Tools, Actions func()
}
```

`value` 为调用方持有的文本指针。`Placeholder`、`Label` 配置占位与名称；`CmdEnterSends=false` 使用 Enter 发送；`Composing=false`，调用方在组合输入时设为 true；`MaxHeight=0` 使用 200 DIP。`Attachments`、`Tools`、`Actions` 为内容插槽；`Disabled=false`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Enter 发送，Shift+Enter 换行；CmdEnterSends 下使用 Command/Ctrl+Enter；组合保护期间 Enter 留给输入法。

## 限制

MyGo v0.2.10 的 ui/input.go:688–708 将组合事件直接送到私有编辑器，公开 HandleInput 无法观察组合状态。自动检测组合输入仍需上游 API；调用方须设置 Composing。
