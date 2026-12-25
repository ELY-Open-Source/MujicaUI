# 478 Coachmark

功能提示。

## 用途

在锚点元素旁显示提示，锚点加框；多步导航；Escape 或点击外部关闭。

## 最小示例

```go
open, step := ui.NewSignal(true), ui.NewSignal(0)
render(func() {
	compose := input.Button("Compose", func() {}, input.ButtonOptions{})
	account.Coachmark(open, step, []account.CoachmarkStep{{Anchor: compose, Title: "Write here", Body: "Start a new letter."}},
		account.CoachmarkOptions{})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Coachmark(open *ui.Signal[bool], step *ui.Signal[int], steps []CoachmarkStep, opts CoachmarkOptions)

type CoachmarkOptions struct {
	// OnAction runs with CoachmarkDone as the user finishes the tour.
	OnAction func(id string)
	// OnClose runs as the user dismisses it: Escape, a click outside or Skip.
	OnClose func()
}
```

## 状态

显示、各步骤、最后一步（完成）、关闭。

## 事件

交互动作由选项中的回调处理：`OnAction`、`OnClose`。

## 键盘操作

下一步按钮自动聚焦；Escape 关闭。

## 限制

- 弹层沿用 Popover 定位，空间不足时翻转到锚点上方。
