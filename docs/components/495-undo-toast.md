# 495 UndoToast 撤销提示

## 用途

在窗口底部显示可撤销操作的消息与倒计时；撤销时调用回调。悬停或焦点在其中时暂停计时，从不抢夺焦点。

## 最小示例

```go
open := ui.NewSignal(true)
view := func() {
	feedback.UndoToast(open, "Note deleted", feedback.UndoToastOptions{
		OnUndo: func() {
			// restore the note
		},
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func UndoToast[V ui.StringValue](open *ui.Signal[bool], message V, opts UndoToastOptions)

type UndoToastOptions struct {
	// OnUndo is required; it runs when the user undoes.
	OnUndo func()
	// OnExpire runs as the countdown ends, or the user closes the toast; the action stands.
	OnExpire func()
	// Duration is the countdown; zero is ToastDuration.
	Duration time.Duration
	// Action labels the button; empty uses "Undo".
	Action string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `OnUndo` | `func()` | 必填 | 撤销回调。 |
| `Duration` | `time.Duration` | 5 秒 | 倒计时；负数 panic。 |
| `Action` | `string` | “Undo” | 按钮文字。 |

## 状态

按钮显示剩余秒数，下方细条随时间缩短；减少动画时不画细条，只更新秒数。

## 事件

交互动作由选项中的回调处理：`OnUndo`、`OnExpire`。

`Undone`：已撤销（回调已执行）；`Expired`：倒计时结束或用户关闭，操作生效。

## 键盘操作

Tab 到“撤销”与关闭按钮；焦点在其中时 Escape 关闭。

## 限制

每个窗口同时只显示一条。
