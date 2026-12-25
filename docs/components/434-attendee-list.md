# 434 AttendeeList · 参与者列表

## 用途

列出参与者、头像、邮箱与回复状态（文字 + 图标），顶部汇总各状态人数。

## 最小示例

```go
people := ui.NewSignalFunc([]datetime.Attendee{
	{ID: "sakiko", Name: "Sakiko", Status: datetime.AttendeeAccepted, Organizer: true},
	{ID: "mutsumi", Name: "Mutsumi"},
}, nil)
view := func() {
	datetime.AttendeeList(people, datetime.AttendeeListOptions{Removable: true, OnRemove: func(id string) {
		people.Set(slices.DeleteFunc(slices.Clone(people.Peek()), func(a datetime.Attendee) bool { return a.ID == id }))
	}})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AttendeeList[V ui.ListValue[Attendee]](attendees V, opts AttendeeListOptions) ui.Element

type AttendeeListOptions struct {
	// Removable shows a remove button on everyone but the organizer.
	Removable bool
	// OnRemove gets the ID of the attendee whose remove button the user clicks; the caller removes it.
	OnRemove func(id string)
	Label    string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Removable` | `bool` | false | 除组织者外显示移除按钮。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

接受、待定、拒绝、未回复（各有图标与文字）、组织者、可选、空状态、禁用。

## 事件

交互动作由选项中的回调处理：`OnRemove`。

## 键盘操作

- Tab 到达各移除按钮，Enter 移除。

## 限制

- 回复状态不由组件修改。
