# 247 SuggestionChips · 建议标签

## 用途

起始提示或追问建议。点击可填入输入框，或配置为直接发送。

## 最小示例

```go
input := ui.NewSignal("")
view := func() {
	chat.SuggestionChips(input, []chat.Suggestion{{ID: "ball", Text: "Plan a ball"}, {ID: "sonnet", Text: "Write a sonnet"}},
		chat.SuggestionChipsOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SuggestionChips[V ui.ListValue[Suggestion]](input *ui.Signal[string], suggestions V, opts SuggestionChipsOptions) ui.Element

type SuggestionChipsOptions struct {
	// Send makes a click send instead of filling the input.
	Send bool
	// OnSend sends the chosen text; required with Send.
	OnSend func(text string)
	// Label names the group, such as "Follow-up questions".
	Label string
}
```

建议不能为空字符串。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `string` | "" | 组名称，如“追问建议”。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认（右箭头）、发送模式（上箭头）、悬停、按下、聚焦、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSend`。

`Chosen`：点击的建议。

## 键盘操作

- Tab 进入组；←/→ 在建议间移动；Enter/Space 选择。

## 限制

- 建议换行排列；数量很多时请调用方截取。
