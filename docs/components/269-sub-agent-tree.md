# 269 SubAgentTree 子 Agent 树

## 用途

以树显示子 Agent 层级、各自任务与状态，可展开查看下级。

## 最小示例

```go
agents := []agent.SubAgent{{ID: "lead", Name: "Steward", State: agent.AgentRunning, Children: []agent.SubAgent{
	{ID: "cook", Name: "Cook", Task: "Plan the menu", State: agent.AgentWaiting},
}}}
view := func() {
	agent.SubAgentTree(agents, agent.SubAgentTreeOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SubAgentTree[V ui.ListValue[SubAgent]](roots V, opts SubAgentTreeOptions) ui.Element

type SubAgentTreeOptions struct {
	Still bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Still` | `bool` | `false` | 停止执行中动画；系统减少动画时也自动静止。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `SubAgent` 字段：`ID`、`Name`、`Task`、`State`、`Children`。
- `AgentState`：`AgentPending`、`AgentPlanning`、`AgentRunning`、`AgentWaiting`、`AgentDone`、`AgentFailed`、`AgentSkipped`，越界 panic。状态同时由图标形状和文字表达，不只靠颜色。
- 有下级的行显示箭头和“N 个子智能体”。

## 事件

无。

## 键盘操作

- Tab 进入树；↑ ↓ 移动；→ 展开，← 折叠；Enter / Space 切换。

## 限制

- 树不虚拟化，适合几十到几百个 Agent。
