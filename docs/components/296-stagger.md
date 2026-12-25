# 296 Stagger 依次进场

## 用途

子项按间隔依次进场，只在首次出现时执行一次。

## 最小示例

```go
guests := []string{"Sakiko", "Uika", "Mutsumi"}
view := func() {
	feedback.Stagger(guests, func(name string) string { return name }, feedback.StaggerOptions{}, func(name string) {
		ui.Text(name)
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Stagger[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, opts StaggerOptions, item func(item T)) ui.Element

type StaggerOptions struct {
	// Interval between items; zero means 60 ms.
	Interval time.Duration
	// Duration of each item's entry; zero means PopupDuration.
	Duration time.Duration
	// Horizontal lays items in a row.
	Horizontal bool
}
```

`StaggerOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Interval | time.Duration | 0（即 60 ms） | 相邻子项间隔。 |
| Duration | time.Duration | 0（即 PopupDuration） | 每项进场时长。 |
| Horizontal | bool | false | 横向排列。 |

n、Interval、Duration 为负时 panic。基于 MyGo `Transition` 的 Enter。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 每项从 8 DIP 外淡入。
- 序列结束后新增的项照常进场，不再等待。
- 减少动画：一次全部显示。按定时请求帧。

## 事件

- 无。

## 键盘操作

- 无。

## 限制

- 尚未出现的项不占位，容器随之增长。
