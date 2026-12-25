# 294 Typewriter 打字机

## 用途

逐字显示文本，可调速度、可跳过、完成时通知；文本增长时从当前位置继续。

## 最小示例

```go
view := func() {
	feedback.Typewriter("The court assembles at dusk.", feedback.TypewriterOptions{Speed: 30, Skippable: true, OnDone: func() {
		// show the next message
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Typewriter[V ui.StringValue](text V, opts TypewriterOptions) ui.Element

type TypewriterOptions struct {
	// Speed is characters per second; zero means 40.
	Speed float64
	// Skippable adds a Skip button.
	Skippable bool
	// OnDone runs each time the whole text shows.
	OnDone func()
}
```

`TypewriterOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Speed | float64 | 0（即每秒 40 字） | 速度；须为有限值，并产生 1 ns 到 time.Duration 上限之间的正间隔。非法值 panic。 |
| Skippable | bool | false | 显示“跳过”按钮。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 按定时请求帧，不连续重绘。
- 整段文本作为名称朗读，不逐字朗读。
- 减少动画：直接显示全文。

## 事件

交互动作由选项中的回调处理：`OnDone`。

## 键盘操作

- “跳过”按钮用 Tab 到达，Enter 或 Space 跳过。

## 限制

- 文本被替换为不以旧文本开头的内容时从头开始。
