# 082 AlertDialog 警示对话框

## 用途

确认危险操作。默认聚焦“取消”，点击遮罩无效，Escape 等同取消；可要求先输入目标名称，未输入前确认按钮禁用；输入框中的 Enter 从不确认。

## 最小示例

```go
open := ui.NewSignal(true)
view := func() {
	input.Button("Delete archive", func() { open.Set(true) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Danger }})
	overlay.AlertDialog(open, overlay.AlertDialogOptions{
		Title:       func() string { return "Delete the archive?" },
		Description: func() string { return "Twelve letters will be destroyed." },
		ConfirmText: func() string { return "archive" },
		OnAction:    func(string) { fmt.Println("deleted") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AlertDialog(open *ui.Signal[bool], opts AlertDialogOptions)

type AlertDialogOptions struct {
	// Title and Description follow.
	Title       func() string
	Description func() string
	// ConfirmLabel follows and is "Delete" when empty; CancelLabel is "Cancel".
	ConfirmLabel func() string
	CancelLabel  func() string
	// ConfirmText follows; when set, it must be typed before Confirm unlocks.
	ConfirmText func() string
	// OnAction runs with ActionConfirm as the user confirms, which closes the alert.
	OnAction func(id string)
	// OnClose runs as the user cancels, by the button or Escape; setting open again keeps the alert.
	OnClose func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `func() string` | 必填 | 标题与无障碍名称；为空时 panic。 |
| `Description` | `func() string` | `""` | 后果说明，同时作为无障碍描述。 |
| `ConfirmLabel` | `func() string` | 内置“删除 / Delete” | 危险按钮文字。 |
| `CancelLabel` | `func() string` | 内置“取消 / Cancel” | 取消按钮文字。 |
| `ConfirmText` | `func() string` | `""` | 非空时显示输入框，输入内容与之完全相同后确认按钮才可用。 |

## 状态

- 确认按钮使用 Danger 变体；`ConfirmText` 未匹配时禁用（MyGo 统一变暗）。
- 输入框有边框与焦点环；内容保留在对话框打开期间，关闭后清空。

## 事件

交互动作由选项中的回调处理：`OnAction`、`OnClose`。

- `Confirmed`：点击确认，或焦点在已解锁的确认按钮上按 Enter / Space。
- `Canceled`：点击取消、在取消上按 Enter / Space、或按 Escape。
- 点击遮罩不产生事件。

## 键盘操作

| 按键 | 行为 |
| --- | --- |
| 打开时 | 焦点在“取消”。 |
| Enter | 触发聚焦的按钮；在输入框中不确认，Tab 到确认按钮后再按。 |
| Escape | 取消并关闭。 |
| Tab | 在对话框内循环。 |
