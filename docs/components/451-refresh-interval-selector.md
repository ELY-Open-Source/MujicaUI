# 451 RefreshIntervalSelector · 刷新间隔选择

## 用途

选择自动刷新间隔，报告手动与定时刷新请求。

## 最小示例

```go
interval := ui.NewSignal(30 * time.Second)
view := func() {
	core.Use(nil, func() {
		devtools.RefreshIntervalSelector(interval, func() { fmt.Println("refresh") }, devtools.RefreshIntervalSelectorOptions{}).
			OnChange(func() { fmt.Println("interval", interval.Peek()) })
	})
}
ui.Render(view, 720, 480, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func RefreshIntervalSelector(interval *ui.Signal[time.Duration], onRefresh func(), opts RefreshIntervalSelectorOptions) ui.Element

type RefreshIntervalSelectorOptions struct {
	// Intervals defaults to 5s, 10s, 30s, 1m and 5m.
	Intervals []time.Duration
	// Refreshing follows: it shows the refresh in progress and holds the timer.
	Refreshing func() bool
}
```

Intervals 默认提供 5、10、30 秒、1、5 分钟；0 表示关闭；选项须为正整数秒；Refreshing 暂停计时，Disabled 禁用。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

关闭自动刷新、自动刷新、刷新中、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 到选择器与按钮；方向键选择间隔；Enter 激活。

## 限制

调用方收到 Refresh 后执行加载并设置 Refreshing。
