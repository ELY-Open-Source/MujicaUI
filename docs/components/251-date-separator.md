# 251 DateSeparator · 日期分隔

## 用途

在消息流中标出新的一天：今天、昨天，其余显示本地化的完整日期。

## 最小示例

```go
view := func() {
	chat.DateSeparator(core.DateOf(time.Now()), chat.DateSeparatorOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DateSeparator(day core.Date, opts DateSeparatorOptions) ui.Element

type DateSeparatorOptions struct {
	// Today decides "Today" and "Yesterday"; zero uses the window clock.
	Today core.Date
}
```

`day` 必须是有效日期。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Today` | `core.Date` | 零值（窗口时钟） | 判断“今天/昨天”的当天。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

细线 + 旧金色菱形 + 说明文字；无交互状态。

## 事件

无。

## 键盘操作

不获取焦点；辅助技术读出日期文字。

## 限制

- 日期格式沿用 Calendar 的文案（`calendar.day_label`），en-US 为“Tuesday, September 1, 2026”，zh-CN 为“2026年9月1日 星期二”。
