# 350 AudioSpectrum 音频频谱

## 用途

把调用方提供的频带数值画成柱状频谱；组件自己不做动画，隐藏时不重绘。

## 最小示例

```go
bands := ui.NewSignalFunc([]float32{0.2, 0.6, 0.9, 0.4, 0.1}, nil) // set by your analyser
view := func() {
	media.AudioSpectrum(bands, media.AudioSpectrumOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AudioSpectrum[V ui.ListValue[float32]](bands V, opts AudioSpectrumOptions) ui.Element

type AudioSpectrumOptions struct {
	// Height is the chart's height; zero means 120.
	Height float32
	// BandLabel names band i in the readout; nil numbers them.
	BandLabel func(i int) string
	// Status and Error follow and show loading and failure at one size.
	Status func() data.DataStatus
	Error  func() string
	// Label names the chart for assistive technology.
	Label string
}
```

每个频带取 0 到 1，超出范围 panic。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Height` | `float32` | 0（即 120） | 高度。 |
| `BandLabel` | `func(i int) string` | nil | 读数中频带的名称，如“1 kHz”；nil 时编号。 |
| `Status / Error` | `DataStatus / string` | DataReady | 加载、失败与无数据占位，尺寸相同。 |
| `Label` | `string` | "Spectrum" | 无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

聚焦后用方向键选中的频带以正文色显示，带虚线框和读数，不只靠颜色。

## 事件

无事件；方向键读数会通过 `Announce` 朗读。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Tab | 聚焦频谱 |
| ← / → | 上一个 / 下一个频带 |
| Home / End | 第一个 / 最后一个频带 |

## 限制

- 刷新节奏由调用方决定：更新数据后调用 `c.Invalidate()`。
