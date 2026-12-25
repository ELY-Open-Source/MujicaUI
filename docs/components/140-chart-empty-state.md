# 140 ChartEmptyState 图表占位

## 用途

在图表无数据、加载或失败时保持图表尺寸，并在失败时提供重试。

## 最小示例

```go
view := func() {
	chart.ChartEmptyState(func() data.DataStatus { return data.DataFailed }, chart.ChartEmptyStateOptions{Height: 180, Error: func() string { return "The archive did not answer" }})
}
ui.Render(func() { core.Use(nil, view) }, 400, 240, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChartEmptyState(status func() data.DataStatus, opts ChartEmptyStateOptions) ui.Element

type ChartEmptyStateOptions struct {
	// Height keeps the chart's size; 0 means 240.
	Height float32
	// Error describes a DataFailed status; empty uses the built-in text.
	Error func() string
	// Empty replaces the built-in "No data" text.
	Empty func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}
```

`status DataStatus`：DataReady 显示空数据，DataLoading 显示加载，DataFailed 显示错误和重试；其他有效加载状态同样显示加载。`Height` 默认 240 DIP，负值 panic；`Error`、`Empty` 默认内置本地化文案。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

空数据、加载、错误；祖先禁用保持展示并阻止重试；减少动画显示静态加载说明。

## 事件

交互动作由选项中的回调处理：`OnRetry`。

## 键盘操作

Tab 聚焦重试；Enter 或 Space 触发一次重试。

## 限制

只管理占位展示和事件；数据和异步状态由调用方维护。
