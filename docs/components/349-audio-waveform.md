# 349 AudioWaveform 音频波形

## 用途

绘制调用方提供的采样波形，覆盖播放进度，可拖动选择区间。

## 最小示例

```go
samples := make([]float32, 48000) // from your decoder, -1 to 1
pos, sel := ui.NewSignal(time.Duration(0)), ui.NewSignal(media.MediaRange{})
view := func() {
	media.AudioWaveform(samples, media.AudioWaveformOptions{
		Duration: func() time.Duration { return time.Second }, Position: pos.Get, Selection: sel,
		OnSeek: pos.Set,
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AudioWaveform[V ui.ListValue[float32]](samples V, opts AudioWaveformOptions) ui.Element

type AudioWaveformOptions struct {
	// Duration is the audio's length, followed; required when data is ready.
	Duration func() time.Duration
	// Position draws the played part; OnSeek reports clicks and arrows.
	Position func() time.Duration
	OnSeek   func(time.Duration)
	// Selection, when set, is chosen by dragging or Shift+arrows.
	Selection *ui.Signal[MediaRange]
	// Height is the chart's height; zero means 96.
	Height float32
	Status func() data.DataStatus
	Error  func() string
	Label  string
}
```

`samples` 取值 -1 到 1。数据就绪时 `Duration` 须大于 0，`OnSeek` 必填。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Duration` | `func() time.Duration` | — | 音频长度。 |
| `Position` | `func() time.Duration` | 0 | 已播放部分。 |
| `OnSeek` | `func(time.Duration)` | — | 点击或方向键跳转。 |
| `Selection` | `*ui.Signal[MediaRange]` | nil | 非 nil 时可拖动或 Shift+方向键选择区间。 |
| `Height` | `float32` | 0（即 96） | 高度。 |
| `Status / Error` | `DataStatus / string` | DataReady | 加载中、失败（须给 Error）与无数据时显示同尺寸占位。 |
| `Label` | `string` | "Waveform" | 无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 已播放部分用强调色，其余用说明色，并有播放线和菱形标记，不只靠颜色区分。
- 选区用 Selection 底色加两条边线。

## 事件

交互动作由选项中的回调处理：`OnSeek`。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| ← / → | 跳转 ±5 秒 |
| Shift+← / → | 从播放位置开始或调整选区终点 |
| Escape | 清除选区 |

## 限制

- 峰值按像素列计算，只在数据或宽度变化时重算，不会每帧计算。
- 数据以首元素地址和长度识别；原地修改采样请换一个切片。
