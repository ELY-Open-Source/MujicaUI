# 262 ToolCallGroup 工具调用组

## 用途

把连续的工具调用折叠成一组，标题行显示调用次数、总耗时与失败数。

## 最小示例

```go
open := ui.NewSignal(false)
calls := []agent.ToolCall{
	{ID: "a", Name: "list_dir", State: agent.AgentDone, Duration: 300 * time.Millisecond},
	{ID: "b", Name: "read_file", State: agent.AgentFailed, Error: "not found"},
}
view := func() {
	agent.ToolCallGroup(open, calls, agent.ToolCallGroupOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ToolCallGroup[V ui.ListValue[ToolCall]](open *ui.Signal[bool], calls V, opts ToolCallGroupOptions) ui.Element

type ToolCallGroupOptions struct {
	// Title replaces the built-in "N tool calls".
	Title string
	Still bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `string` | “N 次工具调用” | 替换内置标题。 |
| `Still` | `bool` | `false` | 停止执行中动画；系统减少动画时也自动静止。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 组的状态：有调用执行中为执行中，否则有失败为失败，否则为完成。
- 失败数以文字“N 次失败”显示。
- 展开后每次调用用 ToolCallCard 显示。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 到组标题，Enter / Space 展开或折叠；组内卡片各自可折叠。

## 限制

- 总耗时是各调用耗时之和，不扣除并行重叠。
