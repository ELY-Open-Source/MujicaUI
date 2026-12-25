# 440 Stopwatch · 秒表

## 用途

秒表：开始、暂停、继续、计次与复位，计次列表显示单圈与累计时间。

## 最小示例

```go
sw := ui.NewSignalFunc(datetime.StopwatchState{}, nil)
view := func() {
	datetime.Stopwatch(sw, datetime.StopwatchOptions{}).OnChange(func() { fmt.Println("laps", len(sw.Peek().Laps)) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Stopwatch(state *ui.Signal[StopwatchState], opts StopwatchOptions) ui.Element

type StopwatchOptions struct {
	// Now follows and stops ticking; nil is the window's clock.
	Now   func() time.Time
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Now` | `func() time.Time` | 零值（系统时钟） | 固定当前时间并停止刷新。 |
| `Label` | `string` | 内置文案 | 辅助技术读出的名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

未开始、运行中、暂停（显示“继续”）、有计次、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 到达开始/暂停、计次与复位，Enter 或 Space 按下。

## 限制

- 运行且可见时每 100 ms 用 `c.After` 预约重绘；暂停或隐藏后停止。
