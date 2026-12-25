# 054 TimePicker · 时间选择器

## 用途

分段编辑时、分、秒的时间输入，可在弹层列表中选择；支持 12/24 小时制、步长和范围。

## 最小示例

```go
alarm := ui.NewSignal(datetime.TimeOfDay{Hour: 7, Minute: 30})
view := func() {
	opts := datetime.TimePickerOptions{Label: "Alarm", Hour12: true, MinuteStep: 5}
	datetime.TimePicker(alarm, opts).OnChange(func() { fmt.Println("alarm", alarm.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TimePicker(value *ui.Signal[TimeOfDay], opts TimePickerOptions) ui.Element

type TimePickerOptions struct {
	// Seconds shows and edits the seconds.
	Seconds bool
	// Hour12 shows a 12-hour clock with AM and PM.
	Hour12 bool
	// MinuteStep and SecondStep must divide 60; zero means 1.
	MinuteStep, SecondStep int
	// Min and Max bound the time; a zero Max means 23:59:59.
	Min, Max TimeOfDay
	// ReadOnly follows and keeps the segments focusable and copyable but blocks edits and the popup.
	ReadOnly func() bool
	// Label names the field for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Seconds` | `bool` | false | 显示并编辑秒。 |
| `Hour12` | `bool` | false | 12 小时制，附加上午/下午段。 |
| `MinuteStep` | `int` | 0（即 1） | 分钟步长，必须整除 60。 |
| `SecondStep` | `int` | 0（即 1） | 秒步长，必须整除 60。 |
| `Min` | `TimeOfDay` | 00:00:00 | 最早时间。 |
| `Max` | `TimeOfDay` | 零值（即 23:59:59） | 最晚时间。 |
| `ReadOnly` | `func() bool` | false | 只读：可聚焦、可复制（Cmd/Ctrl+C），不能修改，不打开弹层。 |
| `Label` | `string` | 空 | 组名；各段名称为“Label: 时/分/秒”。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦段（酒红填充 + 键盘焦点环）、只读、错误（危险色边框 + 说明，草稿保留）、禁用。弹层列表中超出范围的项禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

不合法时不写入，显示错误。

## 键盘操作

- Tab：进入时间段（整组一个 Tab 停靠点）。
- ←/→：切换时、分、秒、上午/下午。
- ↑/↓：按步长增减，整圈循环。
- 数字键：直接键入，时完成后自动跳到分。
- A/P：设置上午/下午。
- Alt+↓ 或时钟按钮：打开列表弹层；Escape 关闭。

## 限制

- 超出范围或不符合步长的时间会提示，不会被自动夹取或取整；键入超出段范围的数字（如小时 29）会保留显示并报错。
- 段顺序固定为“时:分:秒 上午/下午”，zh-CN 下上午/下午也位于末尾。
- 日期与时间值不带时区：`Date`、`YearMonth`、`TimeOfDay` 只保存日历字段，组件内部计算不做 UTC 转换。
