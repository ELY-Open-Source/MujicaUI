# 480 FeedbackWidget

反馈组件。

## 用途

选择反馈类型、填写内容、附件插槽，提交一次后等待调用方完成。基于 Form。

## 最小示例

```go
var state account.FeedbackWidgetState
render(func() {
	account.FeedbackWidget(&state, func(f account.Feedback) {
		fmt.Println("send", f.Kind)
		state.EndSubmit("")
	}, account.FeedbackWidgetOptions{})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FeedbackWidget(st *FeedbackWidgetState, onSubmit func(f Feedback), opts FeedbackWidgetOptions) ui.Element

type FeedbackWidgetOptions struct {
	// Attachments builds the caller-provided screenshot or file slot.
	Attachments func()
	// MinLength is the fewest characters accepted; zero means 10.
	MinLength int
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Attachments` | `func()` | nil | 截图或文件插槽。 |
| `MinLength` | `int` | 10 | 最少字数。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

填写、过短错误、提交中、失败、禁用。提交中锁定类型、正文与附件控件，失败保留原稿。

## 事件

无。

## 键盘操作

类型分段用方向键切换；Tab 到内容与按钮。

## 限制

- 截图采集由调用方完成。
