# 430 RecurrenceEditor · 重复规则编辑器

## 用途

选择每天、每周、每月、每年或自定义间隔，每周可选星期，并设置结束条件（永不、次数、日期）。

## 最小示例

```go
rule := ui.NewSignalFunc(datetime.Recurrence{Unit: datetime.RepeatWeekly, Interval: 1, Weekdays: []time.Weekday{time.Monday}}, nil)
start := core.Date{Year: 2026, Month: time.October, Day: 5}
view := func() {
	opts := datetime.RecurrenceEditorOptions{Start: func() core.Date { return start }}
	datetime.RecurrenceEditor(rule, opts).OnChange(func() {
		if datetime.RecurrenceProblem(rule.Peek(), start) == "" {
			fmt.Println(datetime.RecurrenceSummary(rule.Peek()))
		}
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func RecurrenceEditor(rule *ui.Signal[Recurrence], opts RecurrenceEditorOptions) ui.Element

type RecurrenceEditorOptions struct {
	// Start follows and is the first occurrence; Until must not precede it.
	Start     func() core.Date
	WeekStart WeekStart
	Label     string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Start` | `func() core.Date` | 零值 | 首次发生日期；结束日期不能早于它，每周规则默认取其星期。 |
| `WeekStart` | `WeekStart` | `WeekStartLocale` | 周起始日：跟随语言或周日、周一、周六。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、自定义（显示间隔与单位）、每周（星期按钮）、结束条件、问题提示（无星期、次数小于 1、结束日期过早）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 在重复选择、间隔、星期与结束条件之间移动，各控件保留自身按键。

## 限制

- 只描述规则，不展开具体日期。
