# 261 ToolCallCard 工具调用卡片

## 用途

显示一次工具调用：工具名、状态、耗时，参数与结果可折叠，JSON 自动格式化并高亮。

## 最小示例

```go
call := agent.ToolCall{ID: "1", Name: "read_file", Args: "{\"path\":\"ledger.md\"}",
	Result: "{\"lines\":40}", State: agent.AgentDone, Duration: 420 * time.Millisecond}
view := func() {
	agent.ToolCallCard(func() agent.ToolCall { return call }, agent.ToolCallCardOptions{OpenArgs: true})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ToolCallCard(call func() ToolCall, opts ToolCallCardOptions) ui.Element

type ToolCallCardOptions struct {
	// OpenArgs and OpenResult start the sections expanded.
	OpenArgs, OpenResult bool
	// Still stops the running animation.
	Still bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `OpenArgs` | `bool` | `false` | 参数区初始展开。 |
| `OpenResult` | `bool` | `false` | 结果区初始展开。 |
| `Still` | `bool` | `false` | 停止执行中动画；系统减少动画时也自动静止。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `ToolCall` 字段：`ID`、`Name`、`Args`（JSON 或纯文本）、`Result`、`Error`（非空时替代结果并以错误色显示）、`State`、`Duration`。
- `AgentState`：`AgentPending`、`AgentPlanning`、`AgentRunning`、`AgentWaiting`、`AgentDone`、`AgentFailed`、`AgentSkipped`，越界 panic。状态同时由图标形状和文字表达，不只靠颜色。
- 仅完成或失败时显示耗时；合法 JSON 以两格缩进格式化，非 JSON 原样显示。
- 结果超过 200 行时虚拟化，只构建可见行。

## 事件

无。

## 键盘操作

- Tab 到“参数”“结果”折叠按钮，Enter / Space 展开或折叠。

## 限制

- 展开状态保存在卡片元素上；在列表中请用稳定 `Key` 包裹每张卡片。
- 高亮只区分关键字、字符串、数字和标点，不做 JSON 结构校验提示。
