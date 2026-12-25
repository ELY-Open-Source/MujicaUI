# 426 EventChip · 事件块

## 用途

显示单个事件：左侧色条、标题与时间，超出时截断为省略号。

## 最小示例

```go
loc := time.Local
ev := ui.NewSignalFunc(exampleEvents(loc)[0], nil)
view := func() {
	datetime.EventChip(ev.Get, func() { fmt.Println("open", ev.Peek().ID) }, datetime.EventChipOptions{Location: loc})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func EventChip(ev func() CalendarEvent, onClick func(), opts EventChipOptions) ui.Element

type EventChipOptions struct {
	// Location is the zone the time shows in; required.
	Location *time.Location
	Hour12   bool
	// Inline puts the start time and title on one line.
	Inline bool
	// Selected follows; nil is false.
	Selected func() bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 切分日期与显示时间所用的时区；为 nil 时 panic，不做隐式 UTC 转换。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |
| `Inline` | `bool` | false | 开始时间与标题放在一行。 |
| `Selected` | `func() bool` | false | 选中：选中底色 + 内嵌框。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停与按下（色调加深）、聚焦、选中、禁用。

## 事件

无。

## 键盘操作

- Tab 聚焦，Enter 或 Space 激活。

## 限制

- 事件颜色来自主题：AccentText、Info、Success、Warning、Danger、TextMuted，均在两套主题下对 Surface 达到 3:1；Ornament 在浅色主题下仅 2.8:1，不纳入。
