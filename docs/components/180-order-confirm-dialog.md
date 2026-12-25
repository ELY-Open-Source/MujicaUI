# 180 OrderConfirmDialog

下单确认对话框。

## 用途

以模态对话框展示下单摘要与风险提示，默认聚焦取消；可要求勾选确认后才能下单。

## 最小示例

```go
open := ui.NewSignal(true)
view := func() {
	core.Use(nil, func() {
		finance.OrderConfirmDialog(open, finance.OrderConfirmDialogOptions{
			Lines: func() []finance.OrderSummaryLine {
				return []finance.OrderSummaryLine{{Label: "Symbol", Value: "MUJC"}, {Label: "Quantity", Value: "100"}}
			},
			Risk:        func() string { return "Leveraged products can lose more than the deposit." },
			Acknowledge: func() string { return "I understand the risk" },
			OnAction:    func(string) { fmt.Println("send order") },
		})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func OrderConfirmDialog(open *ui.Signal[bool], opts OrderConfirmDialogOptions)

type OrderConfirmDialogOptions struct {
	// Title follows and is "Confirm order" when empty.
	Title func() string
	Lines func() []OrderSummaryLine
	// Risk follows: a warning shown above the actions.
	Risk func() string
	// Acknowledge follows; when set, it must be ticked before confirming.
	Acknowledge func() string
	// ConfirmLabel follows and is "Place order" when empty.
	ConfirmLabel func() string
	// OnAction runs with overlay.ActionConfirm as the user confirms, which closes the dialog.
	OnAction func(id string)
	// OnClose runs as the user cancels, by the button or Escape.
	OnClose func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Lines` | `func() []OrderSummaryLine` | 必填 | 摘要行，空值 panic。 |
| `Title` | `func() string` | 内置“Confirm order” | 标题。 |
| `Risk` | `func() string` | "" | 风险提示。 |
| `Acknowledge` | `func() string` | "" | 二次确认复选框文字；设置后须勾选才能下单。 |
| `ConfirmLabel` | `func() string` | 内置“Place order” | 确认按钮文字。 |

## 状态

打开、未勾选（下单按钮禁用）、已勾选。

## 事件

交互动作由选项中的回调处理：`OnAction`、`OnClose`。

## 键盘操作

打开时焦点在取消上；Tab 在复选框与按钮间移动；Escape 取消。点击遮罩不关闭。

## 限制

- 每次打开都需重新勾选。
