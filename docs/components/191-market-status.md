# 191 MarketStatus

## 用途

市场状态。

## 最小示例

```go
now := time.Date(2026, 10, 5, 14, 30, 0, 0, time.UTC)
view := func() {
	core.Use(nil, func() {
		finance.MarketStatus(func() finance.MarketPhase { return finance.MarketOpen }, finance.MarketStatusOptions{Market: "NYSE",
			Now:       func() time.Time { return now },
			Next:      func() time.Time { return now.Add(5 * time.Hour) },
			NextPhase: func() finance.MarketPhase { return finance.MarketAfterHours }})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MarketStatus(phase func() MarketPhase, opts MarketStatusOptions) ui.Element

type MarketStatusOptions struct {
	// Market names the venue, such as "NYSE".
	Market    string
	Next      func() time.Time
	NextPhase func() MarketPhase
	// Now counts down to Next; nil or zero uses the window clock.
	Now func() time.Time
}
```

`phase` 支持五个 MarketPhase；`Market` 默认空；`Next` 零值隐藏；`NextPhase` 默认 Closed；`Now` 零值使用窗口时间。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认与数据边界。

## 事件

展示组件；数据由调用方更新。

## 键盘操作

展示组件。

## 限制

使用窗口时间时每分钟刷新；传入 Now 时由调用方推进时间。
