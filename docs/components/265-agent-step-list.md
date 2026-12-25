# 265 AgentStepList 执行步骤列表

## 用途

以时间线显示 Agent 的执行步骤：当前步加框标出，步骤可展开详情，失败步提供重试。

## 最小示例

```go
steps := []agent.AgentStep{
	{ID: "read", Title: "Read the guest list", State: agent.AgentDone, Duration: time.Second},
	{ID: "seat", Title: "Assign the seats", State: agent.AgentFailed, Detail: "Table 4 is full."},
	{ID: "send", Title: "Send invitations", State: agent.AgentPending},
}
view := func() {
	agent.AgentStepList(steps, agent.AgentStepListOptions{
		OnRetry: func(id string) { fmt.Println("retry", id) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AgentStepList[V ui.ListValue[AgentStep]](steps V, opts AgentStepListOptions) ui.Element

type AgentStepListOptions struct {
	Still bool
	// OnRetry hears the failed step to retry.
	OnRetry func(id string)
	// OnToggle hears the step whose detail toggled.
	OnToggle func(id string)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Still` | `bool` | `false` | 停止执行中动画；系统减少动画时也自动静止。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `AgentStep` 字段：`ID`、`Title`、`Detail`、`State`、`Duration`。
- `AgentState`：`AgentPending`、`AgentPlanning`、`AgentRunning`、`AgentWaiting`、`AgentDone`、`AgentFailed`、`AgentSkipped`，越界 panic。状态同时由图标形状和文字表达，不只靠颜色。
- 当前步是第一个执行中、等待或规划中的步骤，用选中底色、边框和“当前”文字标出。
- 失败步下方显示“重试”。

## 事件

交互动作由选项中的回调处理：`OnRetry`、`OnToggle`。

## 键盘操作

- Tab 进入列表；↑ ↓ 在步骤与重试按钮间移动；Enter / Space 展开详情或重试。

## 限制

- 步骤数量较少时使用；列表不虚拟化。
