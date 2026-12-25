# 427 EventEditor · 事件编辑器

## 用途

编辑事件的标题、时间、地点、参与者、提醒与重复规则。编辑的是副本，点击保存并校验通过后才写回。

## 最小示例

```go
loc := time.Local
ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
view := func() {
	datetime.EventEditor(ev, datetime.EventEditorOptions{Location: loc, OnSave: func() {
		fmt.Println("saved", ev.Peek().Title, ev.Peek().Start)
	}})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func EventEditor(ev *ui.Signal[CalendarEvent], opts EventEditorOptions) ui.Element

type EventEditorOptions struct {
	// Location is the zone times are edited in; required.
	Location  *time.Location
	Hour12    bool
	WeekStart WeekStart
	Label     string
	// OnSave runs once a valid draft is written to the event.
	OnSave func()
	// OnCancel runs as the user discards the draft.
	OnCancel func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 切分日期与显示时间所用的时区；为 nil 时 panic，不做隐式 UTC 转换。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `WeekStart` | `WeekStart` | `WeekStartLocale` | 周起始日：跟随语言或周日、周一、周六。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、字段错误（保存后显示：缺少标题、结束早于开始、重复规则问题）、全天模式（只选日期）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSave`、`OnCancel`。

## 键盘操作

- Tab 在字段间移动，各字段保留自身按键；保存与取消为按钮。

## 限制

- 全天事件保存时规整为当天零点到次日零点。
- 参与者按姓名添加，新参与者状态为“未回复”。
