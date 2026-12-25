# LiveIndicator

## 用途

显示实时同步状态、离线说明和重试。

## 最小示例

```go
view := func() {
	core.Use(nil, func() {
		files.LiveIndicator(func() files.LiveStatus { return files.LiveOffline }, files.LiveIndicatorOptions{})
	})
}
ui.Render(view, 500, 100, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func LiveIndicator(status func() LiveStatus, opts LiveIndicatorOptions) ui.Element

type LiveIndicatorOptions struct {
	// LastSynced follows and dates the last good sync; nil or zero hides it.
	LastSynced func() time.Time
	// Now measures LastSynced; nil or zero uses the frame's time.
	Now func() time.Time
	// Error follows and explains LiveError.
	Error func() string
	// OnRetry runs as the user asks to retry.
	OnRetry func()
}
```

LastSynced 可选；Now 默认帧时间；Error 补充失败原因。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

已同步、同步中、重连、离线、失败。

## 事件

交互动作由选项中的回调处理：`OnRetry`。

## 键盘操作

Tab 到重试；Enter / Space 激活。

## 限制

同步由调用方执行；状态变化会朗读，减少动画使用静态说明。
