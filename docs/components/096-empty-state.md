# 096 EmptyState 空状态

## 用途

说明视图为何为空并给出下一步。区分“无数据”（集合本身为空）与“无搜索结果”（筛选没有匹配），两者使用不同的默认图标与文案。

## 最小示例

```go
query := ui.NewSignal("quarterly")
feedback.EmptyState(feedback.EmptyStateOptions{
	Kind:     feedback.EmptyNoResults,
	Query:    query.Get,
	Action:   "Clear search",
	OnAction: func() { query.Set("") },
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func EmptyState(opts EmptyStateOptions) ui.Element

type EmptyStateOptions struct {
	Kind        EmptyKind
	Title       string
	Description string
	// Query follows; EmptyNoResults names it in the default description.
	Query func() string
	// Icon replaces the kind's icon (inbox or search); NoIcon shows none.
	Icon   *ui.SVG
	NoIcon bool
	// Action labels a button, such as "Clear search"; empty shows none.
	Action string
	// OnAction runs as the user clicks the Action button.
	OnAction func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Kind` | `EmptyKind` | `EmptyNoData` | `EmptyNoData` 或 `EmptyNoResults`。 |
| `Title` | `string` | 按类型的内置文案 | 衬线标题。 |
| `Description` | `string` | 按类型的内置文案 | 说明。 |
| `Query` | `func() string` | `""` | 仅 `EmptyNoResults`：默认说明写出该关键词。用于 `EmptyNoData` 时 panic。 |
| `Icon` | `*ui.SVG` | inbox / search | 替换图标。 |
| `NoIcon` | `bool` | `false` | 不显示图标；与 `Icon` 同时设置时 panic。 |
| `Action` | `string` | `""` | 次按钮文字。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

静态展示；操作按钮有悬停、按下与焦点状态。

## 事件

交互动作由选项中的回调处理：`OnAction`。

## 键盘操作

Tab 聚焦操作按钮；Enter 或 Space 触发。

## 限制

- 只有一个操作；需要多个下一步时使用 Result。
