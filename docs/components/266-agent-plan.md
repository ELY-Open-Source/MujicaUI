# 266 AgentPlan 执行计划

## 用途

显示 Agent 的计划清单与进度：随 Agent 实时勾选，用户可勾选、跳过、恢复和新增项。

## 最小示例

```go
items := ui.NewSignalFunc([]agent.PlanItem{
	{ID: "a", Text: "Read the guest list", State: agent.AgentDone},
	{ID: "b", Text: "Assign the seats", State: agent.AgentRunning},
	{ID: "c", Text: "Order the flowers"},
}, nil)
view := func() {
	agent.AgentPlan(items, agent.AgentPlanOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AgentPlan(items *ui.Signal[[]PlanItem], opts AgentPlanOptions) ui.Element

type AgentPlanOptions struct {
	// Title heads the checklist; empty uses "Plan".
	Title string
	Still bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `string` | “计划” | 标题。 |
| `Still` | `bool` | `false` | 停止执行中动画；系统减少动画时也自动静止。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `PlanItem` 字段：`ID`、`Text`、`State`（`AgentPending`、`AgentRunning`、`AgentDone`、`AgentSkipped`）。
- 进度为“已完成 / 未跳过总数”，以文字和细进度条显示。
- 跳过的项加删除线并禁用勾选；进行中的项显示“进行中”。
- 新增项的 ID 自动生成为未使用的 `item-N`。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 到每项的勾选框（Space 切换）、跳过或恢复按钮；在新增输入框中按 Enter 添加。

## 限制

- 空白内容不会被添加。
