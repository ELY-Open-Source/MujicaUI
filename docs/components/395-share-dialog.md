# ShareDialog

## 用途

邀请成员、调整权限、移除成员与复制链接回调。

## 最小示例

```go
open := ui.NewSignal(false)
members := ui.NewSignalFunc([]files.ShareMember{{ID: "ada", Name: "Ada", Permission: files.PermissionEdit, Owner: true}}, nil)
view := func() {
	core.Use(nil, func() {
		input.Button("Share", func() { open.Set(true) }, input.ButtonOptions{})
		files.ShareDialog(open, members, files.ShareDialogOptions{Title: "Ledger", Link: "https://court.org/ledger"})
	})
}
ui.Render(view, 600, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ShareDialog(open *ui.Signal[bool], members *ui.Signal[[]ShareMember], opts ShareDialogOptions)

type ShareDialogOptions struct {
	// Title names what is shared.
	Title string
	// Link is the item's address; empty hides the link row.
	Link string
	// Disabled follows and keeps the dialog closed.
	Disabled func() bool
	// OnCopy handles copying the link; nil uses the clipboard.
	OnCopy func(link string)
	// OnCopied runs after the link was copied.
	OnCopied func()
	// OnInvite requests membership.
	OnInvite func(i ShareInvite)
	// OnPermission and OnRemove identify changes already made to members.
	OnPermission, OnRemove func(id string)
	// OnClose runs as the user closes the dialog.
	OnClose func()
}
```

Title 必填；Link 为空隐藏复制；OnCopy 可覆盖剪贴板动作；Disabled 或祖先禁用关闭弹层。

## 状态

默认、焦点、禁用；空数据按组件内容展示。

## 事件

交互动作由选项中的回调处理：`OnCopy`、`OnCopied`、`OnInvite`、`OnPermission`、`OnRemove`、`OnClose`。

## 键盘操作

Tab 在对话框内移动；Enter 邀请或激活操作；Escape 关闭并恢复焦点。

## 限制

权限和成员由调用方持有；网络与链接有效性校验由业务负责。
