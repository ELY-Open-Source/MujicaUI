# 433 ReminderPicker · 提醒选择

## 用途

多选事件前的提醒时间，按选项顺序保存。

## 最小示例

```go
reminders := ui.NewSignalFunc([]time.Duration{15 * time.Minute}, nil)
view := func() {
	datetime.ReminderPicker(reminders, datetime.ReminderPickerOptions{Max: 3}).
		OnChange(func() { fmt.Println("reminders", reminders.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ReminderPicker(value *ui.Signal[[]time.Duration], opts ReminderPickerOptions) ui.Element

type ReminderPickerOptions struct {
	// Choices are the lead times offered; empty uses defaults.
	Choices []time.Duration
	// Max limits how many are set; zero means any.
	Max   int
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Choices` | `[]time.Duration` | 0、5 分、15 分、30 分、1 时、1 天、1 周 | 可选的提前量，须为整分钟且不重复。 |
| `Max` | `int` | 0（不限） | 最多选择的数量，达到后其余选项禁用。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、选中（选中底色 + 下划线标记）、达到上限的禁用项、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 进入列表，↑/↓ 移动，Space 切换。

## 限制

- 只支持事件开始前的提醒；提前量须为整分钟，否则 panic。
