# 080 Carousel · 走马灯

## 用途

逐张展示内容，提供上一项、下一项与位置指示。默认不自动播放；开启自动播放后提供暂停按钮，并在指针悬停或焦点位于组件内时暂停。

## 最小示例

```go
windows := []string{"Rose window", "Lancet window", "Oculus"}
index := ui.NewSignal(0)
view := func() {
	data.Carousel(index, windows, func(name string) string { return name }, data.CarouselOptions{Label: "Windows", Autoplay: true}, func(name string) {
		ui.Text(name).Style(s.Padding(24))
	}).Style(s.Size(360, 220))
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Carousel[T any, K comparable, V ui.ListValue[T]](index *ui.Signal[int], slides V, key func(item T) K, opts CarouselOptions, slide func(item T)) ui.Element

type CarouselOptions struct {
	// Label names the carousel for assistive technology.
	Label string
	// Autoplay advances slides every Interval; it pauses on hover, focus or the pause button.
	Autoplay bool
	// Interval defaults to 5 seconds.
	Interval time.Duration
	// Loop wraps from the last slide to the first and back; Autoplay always wraps.
	Loop bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `string` | 空 | 无障碍名称。 |
| `Autoplay` | `bool` | false | 每隔 `Interval` 前进一项（循环）。 |
| `Interval` | `time.Duration` | 5s | 自动播放间隔；负数 panic。 |
| `Loop` | `bool` | false | 首尾相接；自动播放总是循环。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、按钮悬停/按下/聚焦、首尾禁用（未循环时）、当前位置（实心菱形）、自动播放中、已暂停（显示继续按钮）。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- 焦点位于组件内时：←/→ 上一项、下一项；Home/End 第一项、最后一项。
- 位置指示为一个焦点组：方向键在指示点间移动，当前项随焦点切换；此时方向键不再由整个组件处理。
- Tab 依次到达上一项、下一项、位置指示与暂停按钮。

## 限制

- 切换不做滑动动画，直接显示新的一项。
- 不自动播放时没有计时器；自动播放只在可见帧中通过 `Context.After` 预约下一帧。
- `index` 超出范围时会被夹到有效范围（记录 debug 日志），例如条目数减少后。
