# 409 CallControls 通话控制

## 用途

提供静音、摄像头、屏幕共享和挂断操作，状态由调用方回传。

## 最小示例

```go
st := ui.NewSignal(messaging.CallState{})
set := func(change func(*messaging.CallState)) {
	next := st.Peek()
	change(&next)
	st.Set(next)
}
view := func() {
	core.Use(nil, func() {
		messaging.CallControls(st.Get, messaging.CallControlsOptions{
			OnMute:   func(on bool) { set(func(s *messaging.CallState) { s.Muted = on }) },
			OnCamera: func(off bool) { set(func(s *messaging.CallState) { s.CameraOff = off }) },
			OnShare:  func(on bool) { set(func(s *messaging.CallState) { s.Sharing = on }) },
			OnHangUp: func() {}, // leave the call
		})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CallControls(state func() CallState, opts CallControlsOptions) ui.Element

type CallControlsOptions struct {
	OnMute, OnCamera, OnShare func(on bool)
	OnHangUp                  func()
}
```

`CallState` 包含 `Muted`、`CameraOff`、`Sharing`。`OnMute`、`OnCamera`、`OnShare`、`OnHangUp` 均必填。摄像头回调参数表示是否关闭。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

交互动作由选项中的回调处理：`OnMute`、`OnCamera`、`OnShare`、`OnHangUp`。

每次操作调用对应回调一次；调用方回传更新后的 CallState。

## 键盘操作

Tab 进入工具栏；左右方向键移动；Enter / Space 激活。Cmd/Ctrl+D 静音，Cmd/Ctrl+E 摄像头，Cmd/Ctrl+Shift+S 共享，Cmd/Ctrl+Shift+H 挂断。

## 限制

通话、设备和屏幕采集由调用方处理；快捷键作用于当前窗口。
