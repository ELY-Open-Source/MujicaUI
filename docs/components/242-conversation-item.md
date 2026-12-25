# 242 ConversationItem · 会话条目

## 用途

一行会话：标题、时间、置顶标记，以及菜单中的重命名（行内编辑）、置顶、导出、删除。删除与导出只回调，由调用方执行。

## 最小示例

```go
conv := ui.NewSignal(chat.ChatConversation{ID: "1", Title: "Court etiquette", Updated: time.Now()})
view := func() {
	chat.ConversationItem(conv, chat.ConversationItemOptions{OnOpen: func() {
		fmt.Println("open", conv.Peek().ID)
	}})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ConversationItem(conv *ui.Signal[ChatConversation], opts ConversationItemOptions) ui.Element

type ConversationItemOptions struct {
	// Today decides the time stamp; zero uses the clock.
	Today core.Date
	// Selected follows; nil is not selected.
	Selected func() bool
	// Draggable lets the row be dropped on a ProjectList.
	Draggable bool
	// OnOpen, OnDelete, OnExport and OnPin are requests for the caller.
	OnOpen, OnDelete, OnExport, OnPin func()
	// OnRename reports a confirmed new title, already in conv.
	OnRename func(title string)
}
```

`conv` 不能为 nil，`ID` 不能为空。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Today` | `core.Date` | 零值（窗口时钟） | 决定时间显示为时刻、“昨天”或日期。 |
| `Selected` | `func() bool` | false | 显示为当前会话。 |
| `Draggable` | `bool` | false | 允许拖到 `ProjectList` 的项目上，携带 `ConversationDrag`。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、选中（Selection 底色 + 酒红标题）、置顶（星形图标）、行内编辑（输入框酒红边框）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnOpen`、`OnDelete`、`OnExport`、`OnPin`、`OnRename`。

## 键盘操作

- Enter/Space：打开会话。
- F2：行内重命名；输入框中 Enter 确认，Escape 取消；空白标题不会被接受。
- Delete：请求删除。
- 菜单按钮：Enter、Space 或 ↓ 打开，方向键移动，Escape 关闭。

## 限制

- 删除没有内置确认；需要确认时由调用方弹出 AlertDialog。
- 菜单按钮不在条目的 Tab 位之外另设快捷键。
