# 411 IncomingCallDialog 来电对话框

## 用途

显示语音或视频来电，提供接听、拒绝与可配置的初始焦点。

## 最小示例

```go
ringing := ui.NewSignal(true)
call := func() messaging.IncomingCall { return messaging.IncomingCall{Caller: "Sakiko", Video: true} }
view := func() {
	core.Use(nil, func() {
		messaging.IncomingCallDialog(ringing, call, messaging.IncomingCallOptions{
			OnAccept:  func(video bool) {}, // join, with the camera on when video
			OnDecline: func() {},
		})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func IncomingCallDialog(open *ui.Signal[bool], call func() IncomingCall, opts IncomingCallOptions)

type IncomingCallOptions struct {
	// FocusAccept focuses Accept instead of the default Decline.
	FocusAccept bool
	// Disabled follows and closes the dialog.
	Disabled func() bool
	// OnAccept answers; OnDecline refuses or handles Escape.
	OnAccept  func(video bool)
	OnDecline func()
}
```

`OnAccept func(video bool)` 与 `OnDecline func()` 必填。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

交互动作由选项中的回调处理：`OnAccept`、`OnDecline`。

接听调用 `OnAccept`，视频接听参数为 true；拒绝和 Escape 调用 `OnDecline`。完成后设置 `*open=false`。

## 键盘操作

默认焦点为拒绝；Tab 循环访问操作；Enter / Space 激活；Escape 拒绝；关闭后恢复焦点。

## 限制

来电数据和通话连接由调用方处理；点击遮罩保持来电显示；禁用关闭时回调保持静默。
