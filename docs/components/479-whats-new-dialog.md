# 479 WhatsNewDialog

更新内容。

## 用途

以带饰边的对话框列出各版本的更新（新增、改进、修复），提供“不再显示”。

## 最小示例

```go
open, hide := ui.NewSignal(true), ui.NewSignal(false)
releases := []account.Release{{ID: "1.1", Version: "1.1", Changes: []account.ReleaseChange{{ID: "c", Kind: account.ChangeNew, Text: "500 components."}}}}
render(func() {
	account.WhatsNewDialog(open, hide, releases, account.WhatsNewDialogOptions{})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func WhatsNewDialog[V ui.ListValue[Release]](open, hide *ui.Signal[bool], releases V, opts WhatsNewDialogOptions)

type WhatsNewDialogOptions struct {
	// Title replaces the built-in "What's new".
	Title string
	// OnAction runs with WhatsNewHide after the user changed the hide choice.
	OnAction func(id string)
	// OnClose runs as the user closes the dialog.
	OnClose func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `string` | 内置“What's new” | 标题。 |

## 状态

显示、勾选不再显示。

## 事件

交互动作由选项中的回调处理：`OnAction`、`OnClose`。

## 键盘操作

“知道了”自动聚焦；Escape 关闭。

## 限制

- 无。
