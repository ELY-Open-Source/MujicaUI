# 098 StatusIndicator 状态标记

## 用途

以图形加文字标出状态：成功、警告、错误、离线、处理中。每种状态有独立形状（对勾圆、三角、叉圆、断开的 Wi-Fi、旋转菱形），并总是显示文字，不只靠颜色。

## 最小示例

```go
ui.Row().Style(s.Gap(16)).Children(func() {
	feedback.StatusIndicator(func() feedback.Status { return feedback.StatusSuccess }, feedback.StatusIndicatorOptions{Label: func() string { return "API online" }})
	feedback.StatusIndicator(func() feedback.Status { return feedback.StatusOffline }, feedback.StatusIndicatorOptions{})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func StatusIndicator(status func() Status, opts StatusIndicatorOptions) ui.Element

type StatusIndicatorOptions struct {
	// Label follows and replaces the status's built-in word, as "Database online".
	Label func() string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `func() string` | 内置词（Healthy、Degraded、Failing、Offline、Working） | 替换显示的文字。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

处理中使用 Spinner，减少动画时静止。整体为 `RoleStatus`，名称为文字。

## 事件

无。

## 键盘操作

不可聚焦。

## 限制

- 无 Badge 式的纯圆点模式；PRD 要求不能只靠颜色。
