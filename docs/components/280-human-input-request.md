# 280 HumanInputRequest 人工输入请求

## 用途

Agent 向用户提问：显示问题、可选答案与自由回答，并提示剩余时间与超时。

## 最小示例

```go
answer := ui.NewSignal("")
view := func() {
	agent.HumanInputRequest(answer, func() { fmt.Println("reply", answer.Peek()) }, agent.HumanInputRequestOptions{
		Question: "Which hall?", Options: []string{"East wing", "Great hall"}, AllowFree: true,
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func HumanInputRequest(answer *ui.Signal[string], onSubmit func(), opts HumanInputRequestOptions) ui.Element

type HumanInputRequestOptions struct {
	Question string
	// Options are suggested answers; AllowFree adds a free one.
	Options   []string
	AllowFree bool
	// Deadline is when the agent stops waiting; zero waits forever.
	Deadline time.Time
	// OnTimeout hears that the deadline passed.
	OnTimeout func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Question` | `string` | 必填 | 问题。 |
| `Options` | `[]string` | `nil` | 可选答案。 |
| `AllowFree` | `bool` | `false` | 允许自由回答。 |
| `Deadline` | `time.Time` | 零值 | 截止时间；零值不限时。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 选择选项会清空自由回答；输入自由回答会取代所选选项。
- 剩余时间每秒刷新；到时显示“智能体已停止等待”并禁用。
- 回答为空白时“发送回答”禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnTimeout`。

## 键盘操作

- Tab 进入选项组，方向键选择；Tab 到输入框，Enter 发送；或 Tab 到“发送回答”。

## 限制

- 超时只在界面帧中检测，窗口隐藏期间推迟到重新显示。
