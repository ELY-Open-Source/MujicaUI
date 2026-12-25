# 439 Countdown · 倒计时

## 用途

显示距截止时间的剩余时间，归零时报告一次并朗读提示。

## 最小示例

```go
deadline := ui.NewSignal(time.Date(2026, time.December, 31, 23, 59, 59, 0, time.Local))
view := func() {
	datetime.Countdown(deadline.Get, datetime.CountdownOptions{OnFinish: func() { fmt.Println("happy new year") }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Countdown(deadline func() time.Time, opts CountdownOptions) ui.Element

type CountdownOptions struct {
	// Format follows; nil is CountdownClock.
	Format func() CountdownFormat
	// Now follows and stops the ticking; nil is the window's clock.
	Now   func() time.Time
	Label string
	// OnFinish runs as the time reaches zero, once per deadline.
	OnFinish func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Format` | `func() CountdownFormat` | `CountdownClock` | 时钟格式 01:02:03 或文字格式“1 小时 2 分 3 秒”。 |
| `Now` | `func() time.Time` | 零值（系统时钟） | 固定当前时间并停止刷新。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

计时中、归零（强调色）。

## 事件

交互动作由选项中的回调处理：`OnFinish`。

## 键盘操作

- 不可聚焦；归零时通过 `Announce` 通知读屏。

## 限制

- 仅在可见时每秒用 `c.After` 预约重绘，隐藏或归零后停止。
