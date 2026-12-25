# 243 ConversationSearch · 会话搜索

## 用途

按标题与内容搜索会话。查询交给调用方异步执行，结果回传后高亮匹配文字。

## 最小示例

```go
query := ui.NewSignal("")
hits := ui.NewSignalFunc([]chat.ConversationSearchHit(nil), nil)
view := func() {
	chat.ConversationSearch(query, hits, func(id string) {
		fmt.Println("open", id)
	}, chat.ConversationSearchOptions{}).OnChange(func() {
		hits.Set([]chat.ConversationSearchHit{{ID: "1", Title: query.Peek()}})
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ConversationSearch[V ui.ListValue[ConversationSearchHit]](query *ui.Signal[string], hits V, onChoose func(id string), opts ConversationSearchOptions) ui.Element

type ConversationSearchOptions struct {
	// Loading follows the caller's search under way.
	Loading func() bool
	// Error follows and describes a failed search, shown with a retry button.
	Error       func() string
	Placeholder string
	Label       string
	OnRetry     func()
}
```

`ConversationSearchHit`：`ID`、`Title`、`Snippet`（匹配的消息片段）。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Loading` | `func() bool` | false | 调用方正在搜索。 |
| `Error` | `func() string` | "" | 搜索失败的说明，附重试按钮。 |
| `Placeholder` | `string` | 内置“搜索” | 输入框占位。 |
| `Label` | `string` | "" | 无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

空查询、搜索中（旋转标记）、有结果（匹配处加粗、下划线、Selection 底）、无结果、失败（错误文字 + 重试）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRetry`。

`Chosen`：点击或 Enter 打开的会话 ID。`Retry`：点击重试。

## 键盘操作

- 输入框中 ↓：进入结果列表。
- 列表中 ↑/↓ 移动，Enter 打开。
- Escape：清空查询（SearchInput 行为）。

## 限制

- 匹配高亮为不区分大小写的逐字符匹配，不做分词、拼音或模糊匹配；排序完全由调用方决定。
- 结果行固定高度（标题一行、片段一行），片段超长时截断。
