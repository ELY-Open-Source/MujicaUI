# 249 CapabilityCards · 能力卡片

## 用途

用卡片说明助手能做什么，每张卡片附示例提示，点击示例交给调用方。

## 最小示例

```go
cards := []chat.CapabilityCard{{ID: "plan", Title: "Plan", Icon: icons.Must("calendar"), Examples: []string{"Plan a ball"}}}
view := func() {
	chat.CapabilityCards(cards, func(text string) { log.Println("ask", text) }, chat.CapabilityCardsOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CapabilityCards(cards []CapabilityCard, onExample func(text string), opts CapabilityCardsOptions) ui.Element

type CapabilityCardsOptions struct {
	// Columns is the most cards per row; zero is 3.
	Columns int
}
```

`CapabilityCard`：`Title`（必填）、`Description`、`Icon`、`Examples`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Columns` | `int` | 0 → 3 | 每行卡片数；负数 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

卡片（衬线标题、酒红图标）、示例按钮（悬停、按下、聚焦）、禁用。

## 事件

`Example`：点击的示例文字。

## 键盘操作

- Tab 在各卡片示例组间移动；组内 ↑/↓；Enter/Space 选择。

## 限制

- 卡片等宽分栏，不随窗口宽度自动减少列数；窄窗口时请调用方传入较小的 `Columns`。
