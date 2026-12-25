# 346 VideoScrubber 视频时间轴

## 用途

可拖动的时间轴：显示已缓冲区间，悬停显示时间和缩略图插槽。

## 最小示例

```go
pos := ui.NewSignal(30 * time.Second)
view := func() {
	media.VideoScrubber(pos, media.VideoScrubberOptions{
		Duration: func() time.Duration { return 2 * time.Minute },
		Buffered: func() []media.MediaRange { return []media.MediaRange{{Start: 0, End: time.Minute}} },
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func VideoScrubber(pos *ui.Signal[time.Duration], opts VideoScrubberOptions) ui.Element

type VideoScrubberOptions struct {
	// Duration is the timeline's length; required and followed.
	Duration func() time.Duration
	// Buffered spans show as a lighter fill; followed.
	Buffered func() []MediaRange
	// Preview builds the hover slot's content for a time.
	Preview func(at time.Duration)
	// PreviewWidth, PreviewHeight size the slot; zero means 160×90.
	PreviewWidth, PreviewHeight float32
	// Step is one arrow press; zero means 5 seconds.
	Step time.Duration
	// Label names the timeline for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Duration` | `func() time.Duration` | 必填 | 时间轴长度，须大于 0。 |
| `Buffered` | `func() []MediaRange` | nil | 已缓冲区间，以浅色填充。 |
| `Preview` | `func(at time.Duration)` | nil | 悬停时在插槽里构建该时间的缩略图。 |
| `PreviewWidth / PreviewHeight` | `float32` | 160×90 | 插槽尺寸。 |
| `Step` | `time.Duration` | 5 秒 | 方向键每次移动的时长。 |
| `Label` | `string` | "Timeline" | 无障碍名称；以滑块角色报告范围与数值。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停（显示时间气泡）、拖动、聚焦（菱形手柄外圈）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| ← / ↓ | 后退一个 Step |
| → / ↑ | 前进一个 Step |
| Home / End | 开头 / 结尾 |

## 限制

- 位置按毫秒取整。
- 悬停插槽只在指针位于时间轴上时显示，键盘操作时不显示。
