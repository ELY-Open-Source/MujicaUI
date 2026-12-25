# 215 MessageEditor 消息编辑器

## 用途

编辑已发送的消息：多行文本框加取消与保存。保存时调用方据草稿产生新分支（配合 BranchNavigator）。

## 最小示例

```go
draft := ui.NewSignal("Hello")
view := func() {
	chat.MessageEditor(draft, chat.MessageEditorOptions{Original: "Hello", OnSave: func() { fmt.Println("new branch from", draft.Peek()) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MessageEditor(draft *ui.Signal[string], opts MessageEditorOptions) ui.Element

type MessageEditorOptions struct {
	// Original is the sent text; saving it unchanged is not allowed.
	Original string
	// OnSave runs on a save; the caller makes a new branch from the draft.
	OnSave func()
	// OnCancel runs on Cancel or Escape.
	OnCancel func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Original` | `string` | "" | 原文；草稿与原文相同或只有空白时不能保存。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

保存按钮在内容无效时禁用；文本框保留输入法、撤销与剪贴板行为。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSave`、`OnCancel`。

## 键盘操作

Cmd/Ctrl+Enter 保存，Escape 取消；Tab 依次到文本框、取消、保存。

## 限制

- 不保存历史：分支与原文由调用方保存。
