# 268 AgentProgress Agent 进度

## 用途

显示整体进度和当前动作文字；时长未知时用不确定模式。

## 最小示例

```go
done := ui.NewSignal(0.4)
view := func() {
	agent.AgentProgress(done, agent.AgentProgressOptions{
		Action: func() string { return "Reading ledger.md" },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

确定模式下 `value` 不在 0 到 1 时 panic。

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AgentProgress[V ui.FloatValue](value V, opts AgentProgressOptions) ui.Element

type AgentProgressOptions struct {
	// Label names the work; empty uses "Progress".
	Label string
	// Action follows and is what the agent does now.
	Action func() string
	// Indeterminate follows and shows work of unknown length; the value is ignored.
	Indeterminate func() bool
	Still         bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `string` | “进度” | 进度名称。 |
| `Action` | `func() string` | `""` | 当前动作，如“正在读取 ledger.md”。 |
| `Indeterminate` | `func() bool` | `false` | 不确定模式，忽略 value。 |
| `Still` | `bool` | `false` | 停止执行中动画；系统减少动画时也自动静止。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 确定模式显示百分比；不确定模式显示流动条，减少动画时为静态条加“进行中”。

## 事件

- 无事件；当前动作以状态角色读出。

## 键盘操作

- 不获取焦点。

## 限制

- 进度值由调用方计算。
