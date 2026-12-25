# 225 VoiceInputButton 语音输入按钮

## 用途

录音开始与停止；录音时长；权限失败提示；录音由调用方实现。

## 最小示例

```go
recording, started := ui.NewSignal(false), ui.NewSignal(time.Time{})
view := func() {
	chat.VoiceInputButton(func() {
		started.Set(time.Now())
		recording.Set(!recording.Peek())
	}, chat.VoiceInputOptions{Recording: recording.Get, Started: started.Get})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func VoiceInputButton(onPress func(), opts VoiceInputOptions) ui.Element

type VoiceInputOptions struct {
	// Recording shows the stop state and the time since Started.
	Recording func() bool
	Started   func() time.Time
	// Denied shows that microphone access failed; the button then retries.
	Denied func() bool
}
```

`Recording=false`；录音时 `Started` 必填；`Denied=false`，表示权限失败；`Disabled=false`。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

无。

## 键盘操作

Tab 到按钮；Enter、Space 开始或停止。

## 限制

录音与权限请求由调用方实现。
