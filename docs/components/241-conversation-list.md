# 241 ConversationList · 会话列表

## 用途

按“置顶、今天、昨天、7 天内、更早”分组显示历史会话，只构建可见行，适合十万条以上的会话历史。

## 最小示例

```go
selected := ui.NewSignal("")
items := []chat.ChatConversation{{ID: "1", Title: "Court etiquette", Updated: time.Now()}}
view := func() {
	chat.ConversationList(selected, items, chat.ConversationListOptions{}, nil).OnChange(func() {
		fmt.Println(selected.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ConversationList[V ui.ListValue[ChatConversation]](selected *ui.Signal[string], items V, opts ConversationListOptions, row func(conv ChatConversation)) ui.Element

type ConversationListOptions struct {
	// Now dates the groups; zero uses the window clock.
	Now time.Time
	// Label names the list for assistive technology.
	Label string
	// OnSubmit runs on Enter or a double click on a conversation.
	OnSubmit func(id string)
}
```

`row` 为 nil 时显示标题；传入时可放 `ConversationItem` 等自定义内容。

`ChatConversation`：`ID`（唯一）、`Title`、`Updated`、`Pinned`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Now` | `time.Time` | 零值（窗口时钟） | 分组用的当前时间。 |
| `Label` | `string` | "" | 列表的无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

分组标题（衬线小字、旧金色）、普通行、悬停、选中（Selection 底色 + 左侧菱形）、聚焦（列表焦点环）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`。

## 键盘操作

- Tab：聚焦列表。
- ↑/↓、Home、End：在会话间移动并选择，跳过分组标题；输入首字母定位。
- Enter：打开当前会话。

## 限制

- 分组与排序只在 `items` 切片（首元素地址或长度）或当天日期变化时重算。原地修改切片元素后，请传入新切片以触发重新分组。
- 自定义 `row` 中若含按钮（如 `ConversationItem`），点击由按钮处理，不会改变列表选择；请在按钮事件里设置 `State.Selected`。
