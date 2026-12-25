# 254 SystemPromptEditor · 系统提示编辑器

## 用途

多行编辑系统提示，显示字数，可恢复默认，有未保存标记，Cmd/Ctrl+S 保存。

## 最小示例

```go
prompt, saved := ui.NewSignal("You are helpful."), ui.NewSignal("You are helpful.")
view := func() {
	chat.SystemPromptEditor(prompt, chat.SystemPromptEditorOptions{Default: "You are helpful.", Saved: saved.Get,
		OnSave: func() { saved.Set(prompt.Peek()) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SystemPromptEditor(value *ui.Signal[string], opts SystemPromptEditorOptions) ui.Element

type SystemPromptEditorOptions struct {
	// Default is what Restore default puts back.
	Default string
	// Saved is the text last saved; differences show as unsaved.
	Saved func() string
	// MaxLength limits characters, blocking Save beyond it; zero is none.
	MaxLength int
	// Saving shows the caller's save in progress and blocks editing.
	Saving func() bool
	// OnSave asks to save the value.
	OnSave func()
	// OnRestore runs after the default is put back.
	OnRestore func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Default` | `string` | "" | 恢复默认时写回的文字。 |
| `Saved` | `func() string` | "" | 最近一次保存的文字；与当前值不同即显示“未保存”。 |
| `MaxLength` | `int` | 0 | 字数上限：显示 n / 上限，超出时提示并禁止保存。 |
| `Saving` | `func() bool` | false | 调用方正在保存，编辑被阻止。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

已保存、未保存（警告色菱形 + 文字）、超出上限（错误提示）、保存中、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSave`、`OnRestore`。

`Save`：请求保存当前值；`Restored`：已恢复默认。

## 键盘操作

- Tab：进入文本框，再到恢复默认与保存按钮。
- Cmd+S（macOS）/ Ctrl+S：保存（有改动且未超限时）。

## 限制

- 超出上限不会截断文字，只阻止保存。
