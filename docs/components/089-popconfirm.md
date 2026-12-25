# 089 Popconfirm 气泡确认

## 用途

在触发控件旁做轻量确认（归档、移出列表等可撤销操作）。说明与面板关联，确认与取消都可聚焦。高风险操作请用 AlertDialog。

## 最小示例

```go
open := ui.NewSignal(false)
view := func() {
	b := input.Button("Archive", func() { open.Set(true) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
	overlay.Popconfirm(b, open, overlay.PopconfirmOptions{
		Title:    func() string { return "Archive this letter?" },
		OnAction: func(string) { fmt.Println("archived") },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Popconfirm(anchor ui.Element, open *ui.Signal[bool], opts PopconfirmOptions)

type PopconfirmOptions struct {
	// Title and Description follow.
	Title       func() string
	Description func() string
	// ConfirmLabel and CancelLabel follow; they are "Confirm" and "Cancel" when empty.
	ConfirmLabel func() string
	CancelLabel  func() string
	// Danger paints the confirm button as destructive.
	Danger bool
	// OnAction runs with ActionConfirm as the user confirms, which closes the panel.
	OnAction func(id string)
	// OnClose runs as the user cancels, by the button, Escape or a press outside; setting open again keeps the panel.
	OnClose func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `func() string` | 必填 | 问题，也是面板的无障碍名称。 |
| `Description` | `func() string` | `""` | 补充说明，作为面板的无障碍描述。 |
| `ConfirmLabel` | `func() string` | 内置“确定 / Confirm” | 确认按钮文字。 |
| `CancelLabel` | `func() string` | 内置“取消 / Cancel” | 取消按钮文字。 |
| `Danger` | `bool` | `false` | 确认按钮使用危险变体，图标改为 Danger 色，打开时焦点改在取消。 |

## 状态

与 Popover 相同的面板；下方放不下时翻到上方。

## 事件

交互动作由选项中的回调处理：`OnAction`、`OnClose`。

- `Confirmed`：点击确认或在其上按 Enter / Space。
- `Canceled`：点击取消、Escape、外部点击。

## 键盘操作

| 按键 | 行为 |
| --- | --- |
| 打开时 | 焦点在确认按钮；`Danger` 时在取消按钮，连按 Enter 不会执行危险操作。 |
| Enter | 触发聚焦的按钮。 |
| Tab | 在取消与确认间移动，焦点顺序紧跟锚点。 |
| Escape | 取消并把焦点还给锚点。 |

## 限制

- 打开期间外部点击只用于关闭，不传给下方控件：`PopoverBase` 用覆盖整窗的背板接收点击（`ui/base.go:373`）。
- 位置只有下方与上方（`ui/widgets.go:689`）；宽度不超过窗口，说明过长时滚动，按钮始终可见。
