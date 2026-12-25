# 438 RelativeTime · 相对时间

## 用途

把时间显示为“3 分钟前”“2 天后”，并在提示与标签中给出精确时间。

## 最小示例

```go
posted := ui.NewSignal(time.Date(2026, time.October, 5, 9, 0, 0, 0, time.Local))
view := func() {
	datetime.RelativeTime(posted.Get, datetime.RelativeTimeOptions{Location: time.Local})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func RelativeTime(t func() time.Time, opts RelativeTimeOptions) ui.Element

type RelativeTimeOptions struct {
	// Location is the tooltip's zone; required.
	Location *time.Location
	// Now follows and stops the updates; nil is the window's clock.
	Now    func() time.Time
	Hour12 bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Location` | `*time.Location` | 必填 | 切分日期与显示时间所用的时区；为 nil 时 panic，不做隐式 UTC 转换。 |
| `Now` | `func() time.Time` | 零值（系统时钟） | 固定当前时间并停止刷新。 |
| `Hour12` | `bool` | false | 12 小时制显示时间。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

刚刚、分钟、小时、天、月、年。

## 事件

无事件。

## 键盘操作

- 不可聚焦；精确时间写在标签与提示中。

## 限制

- 刷新频率随距离变化：2 分钟内每秒、2 小时内每分钟、更远每小时；仅在可见时用 `c.After` 预约，隐藏即停止。
