# 217 ErrorMessage 错误消息

## 用途

显示失败的回复：标题、原始错误文本（等宽、可选择复制，不改写、不截断）与重试按钮；限流时显示倒计时，倒计时结束前不能重试。

## 最小示例

```go
until := time.Now().Add(30 * time.Second)
view := func() {
	opts := chat.ErrorMessageOptions{RetryAt: func() time.Time { return until }}
	chat.ErrorMessage("429 Too Many Requests", func() { fmt.Println("send again") }, opts)
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ErrorMessage[S ui.StringValue](text S, onRetry func(), opts ErrorMessageOptions) ui.Element

type ErrorMessageOptions struct {
	// Title sums the failure up; empty uses the built-in "Something went wrong".
	Title string
	// RetryAt is when a rate limit lifts; until then retry waits with a countdown.
	RetryAt func() time.Time
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `string` | “出错了” | 概括失败原因。 |
| `RetryAt` | `func() time.Time` | 零值 | 限流解除时间；之前重试按钮禁用并显示“n 秒后重试”与“已限流”。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

可重试 / 限流倒计时；Danger 边框、图标与标题文字共同表示错误。倒计时只在秒数变化时重绘。

## 事件

无。

## 键盘操作

Tab 到错误文本（可用 Shift+方向键选择、Cmd/Ctrl+C 复制）与重试按钮。

## 限制

- 倒计时依据窗口时钟；调用方的 RetryAt 应来自服务端的 Retry-After。
