# 246 WelcomeScreen · 欢迎页

## 用途

新会话的欢迎页：衬线问候、菱形分隔、副标题、能力卡片，以及放置起始提示的插槽。

## 最小示例

```go
cards := []chat.CapabilityCard{{ID: "write", Title: "Write", Examples: []string{"Draft a decree"}}}
view := func() {
	chat.WelcomeScreen(chat.WelcomeScreenOptions{Greeting: "Good evening", Cards: cards,
		OnExample: func(text string) { log.Println("ask", text) }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func WelcomeScreen(opts WelcomeScreenOptions) ui.Element

type WelcomeScreenOptions struct {
	Greeting string
	Subtitle string
	Cards    []CapabilityCard
	// Prompts is the slot for starter prompts, such as SuggestionChips.
	Prompts func()
	// OnExample hears the card example clicked.
	OnExample func(text string)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Greeting` | `string` | 必填 | 问候语，空时 panic。 |
| `Subtitle` | `string` | "" | 副标题。 |
| `Cards` | `[]CapabilityCard` | nil | 能力卡片，最多三列。 |
| `Prompts` | `func()` | nil | 起始提示插槽，例如 `SuggestionChips`。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、禁用（由 MyGo 置灰）。卡片与示例按钮的状态见 249 CapabilityCards。

## 事件

交互动作由选项中的回调处理：`OnExample`。

插槽内组件的事件由调用方自行读取。

## 键盘操作

- Tab 依次经过各卡片的示例与插槽内控件；卡片内 ↑/↓ 在示例间移动；Enter/Space 选择。

## 限制

- 问候语按纯文本显示，不解析 Markdown。
