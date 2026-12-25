# 286 ToolRegistryPanel 工具注册面板

## 用途

列出智能体可用的工具与启停开关，并预览所选工具的参数模式。

## 最小示例

```go
selected := ui.NewSignal("")
tools := ui.NewSignalFunc([]feedback.AgentTool{{Name: "web_search", Description: "Search the web", Enabled: true,
	Params: []feedback.ToolParam{{Name: "query", Type: "string", Required: true}}}}, nil)
view := func() {
	feedback.ToolRegistryPanel(selected, tools, feedback.ToolRegistryPanelOptions{OnToggle: func(name string, on bool) {
		next := slices.Clone(tools.Peek())
		for i := range next {
			if next[i].Name == name {
				next[i].Enabled = on
			}
		}
		tools.Set(next)
	}}).Style(s.Height(260))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ToolRegistryPanel[V ui.ListValue[AgentTool]](selected *ui.Signal[string], tools V, opts ToolRegistryPanelOptions) ui.Element

type ToolRegistryPanelOptions struct {
	// Version follows and changes when tools are edited in place.
	Version func() int
	// OnToggle runs as a tool is switched; the caller applies it.
	OnToggle func(name string, on bool)
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item AgentTool)
}
```

`AgentTool`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Name | string | 必填 | 唯一名称；重复 panic。 |
| Description | string | "" | 说明。 |
| Enabled | bool | false | 是否启用，由调用方持有。 |
| Params | []ToolParam | nil | 参数：名称、类型、必填、说明。 |

`ToolRegistryPanelOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Disabled | bool | false | 禁用开关。 |
| Version | int | 0 | 原地修改数据时递增；新切片或长度变化自动刷新。 |

名称索引按数据版本缓存，参数预览独立滚动，按可见行虚拟化。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 开关使用 Switch，名称为“启用 工具名”。
- 参数以等宽名称、Info 色类型与“必填”描边标签显示。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnToggle`、`OnSubmit`。

- 列表选择变化时右侧预览随之更新。

## 键盘操作

- 列表 ↑/↓ 选择工具；开关用 Tab 到达，Space 切换。

## 限制

- 参数只做平铺预览，不展开嵌套对象。
