# 250 FeedbackForm · 反馈表单

## 用途

在点赞或点踩之后询问原因：原因标签多选与补充文字，然后提交或取消。

## 最小示例

```go
value := ui.NewSignalFunc(chat.FeedbackValue{}, nil)
view := func() {
	chat.FeedbackForm(value, func() {
		log.Println("reasons", value.Peek().Reasons)
	}, chat.FeedbackFormOptions{Rating: func() chat.FeedbackRating { return chat.FeedbackDown }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FeedbackForm(value *ui.Signal[FeedbackValue], onSubmit func(), opts FeedbackFormOptions) ui.Element

type FeedbackFormOptions struct {
	// Rating follows; nil is FeedbackUp.
	Rating func() FeedbackRating
	// Reasons replaces the built-in reasons for the rating.
	Reasons []string
	// Submitting follows the caller sending; it blocks the form.
	Submitting func() bool
	OnCancel   func()
}
```

`FeedbackValue`：`Reasons`、`Comment`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Rating` | `func() FeedbackRating` | `FeedbackUp` | 赞（`FeedbackUp`）或踩（`FeedbackDown`），决定标题与内置原因。 |
| `Reasons` | `[]string` | nil（内置） | 替换内置原因。 |
| `Submitting` | `func() bool` | false | 调用方正在提交：提交按钮显示加载，表单不可编辑。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

原因标签（按下：Selection 底 + 下划条）、文字框、提交中、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnCancel`。

## 键盘操作

- Tab 依次经过原因组、文字框、取消、提交；原因组内 ←/→；Space 切换原因。
- Escape：取消。

## 限制

- 表单不发送任何数据；提交由调用方完成。
