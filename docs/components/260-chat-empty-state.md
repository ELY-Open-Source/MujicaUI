# 260 ChatEmptyState · 会话空状态

## 用途

会话界面的三种空状态：新会话、无搜索结果、离线，并给出下一步操作。

## 最小示例

```go
view := func() {
	chat.ChatEmptyState(chat.ChatEmptyStateOptions{Kind: chat.ChatEmptyOffline, OnAction: func() { log.Println("reconnect") }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChatEmptyState(opts ChatEmptyStateOptions) ui.Element

type ChatEmptyStateOptions struct {
	Kind ChatEmptyKind
	// Query, for ChatEmptyNoResults, is named in the description.
	Query       func() string
	Title       string
	Description string
	// Action replaces the kind's built-in button text.
	Action string
	// OnAction runs as the user clicks the button.
	OnAction func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Kind` | `ChatEmptyKind` | `ChatEmptyNew` | `ChatEmptyNew`、`ChatEmptyNoResults`、`ChatEmptyOffline`；越界 panic。 |
| `Query` | `func() string` | "" | 无结果时在说明中显示的查询。 |
| `Title`, `Description` | `string` | 内置 | 替换文案。 |
| `Action` | `string` | 内置 | 按钮文字：新建对话、清除搜索、重试。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

新会话（星形图标）、无结果（搜索图标）、离线（断网图标）。

## 事件

交互动作由选项中的回调处理：`OnAction`。

## 键盘操作

- Tab 聚焦按钮；Enter/Space 触发。

## 限制

- 基于 EmptyState 组件，布局与其一致。
