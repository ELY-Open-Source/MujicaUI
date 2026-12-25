# 293 CountUp 数字过渡

## 用途

数值变化时从旧值过渡到新值。

## 最小示例

```go
view := func() {
	feedback.CountUp(12840, feedback.CountUpOptions{Duration: 800 * time.Millisecond})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CountUp[V ui.FloatValue](value V, opts CountUpOptions) ui.Element

type CountUpOptions struct {
	// Duration of a change; zero means StateDuration.
	Duration time.Duration
	// Decimals shown; Format overrides it.
	Decimals int
	// Format writes the shown value; nil uses Decimals.
	Format func(v float64) string
}
```

`CountUpOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Duration | time.Duration | 0（即 120 ms） | 过渡时长；为负 panic。 |
| Decimals | int | 0 | 小数位；为负 panic。 |
| Format | func(float64) string | nil | 自定义显示，优先于 Decimals。 |

value 须为有限值。首次显示直接为目标值。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 缓出过渡，过渡中途再变化时从当前显示值继续。
- 等宽数字防止抖动；朗读最终值。
- 减少动画：直接显示新值。过渡结束或屏外隐藏后停止重绘；恢复动画设置时保持已显示的最终值。

## 事件

- 无。

## 键盘操作

- 无。

## 限制

- 无。
