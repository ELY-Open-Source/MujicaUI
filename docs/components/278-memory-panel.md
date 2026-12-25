# 278 MemoryPanel 记忆面板

## 用途

列出 Agent 的记忆条目，支持搜索、行内编辑和确认后删除。

## 最小示例

```go
entries := ui.NewSignalFunc([]agent.MemoryEntry{{ID: "1", Text: "Lady Sakiko prefers the east wing.", Source: "Chat"}}, nil)
view := func() {
	agent.MemoryPanel(entries, agent.MemoryPanelOptions{
		OnDelete: func(id string) { fmt.Println("forget", id) },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MemoryPanel(entries *ui.Signal[[]MemoryEntry], opts MemoryPanelOptions) ui.Element

type MemoryPanelOptions struct {
	// MaxHeight caps the scrolling list; zero means 360.
	MaxHeight float32
	// OnEdit and OnDelete hear the ID the user changed.
	OnEdit, OnDelete func(id string)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `MaxHeight` | `float32` | 360 | 列表最大高度。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- `MemoryEntry` 字段：`ID`、`Text`、`Source`。
- 搜索不区分大小写，匹配内容与来源；只在搜索词或条目变化时重新筛选。
- 编辑时出现文本框和保存、取消；删除前用 Popconfirm 确认，确认按钮为危险样式且默认聚焦取消。
- 条目超过 200 条时虚拟化。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnEdit`、`OnDelete`。

## 键盘操作

- Tab 到搜索框、各条的编辑与删除；删除确认中 Escape 取消。

## 限制

- 调用方原地修改条目文本而不改变切片长度时，筛选结果到下次搜索变化才更新。
