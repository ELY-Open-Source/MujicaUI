# 226 VoiceWaveform 输入波形

## 用途

输入电平波形；静音提示。

## 最小示例

```go
levels := []float32{0.2, 0.6, 0.9, 0.4, 0.1}
view := func() {
	chat.VoiceWaveform(levels, chat.VoiceWaveformOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func VoiceWaveform[V ui.ListValue[float32]](levels V, opts VoiceWaveformOptions) ui.Element

type VoiceWaveformOptions struct {
	// Silence sets the quiet threshold; zero means 0.05.
	Silence float32
	// SilentFor sets consecutive quiet samples; zero means 20.
	SilentFor int
	// Width sets waveform width; zero means 200 DIPs.
	Width float32
}
```

`levels` 为 0–1 的电平样本，最新样本放在末尾。`Silence=0` 使用 0.05；`SilentFor=0` 使用 20 个样本；`Width=0` 使用 200 DIP。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

展示由输入数据驱动；边界值与警告状态带文字说明。

## 事件

展示组件，样本变化由调用方更新。

## 键盘操作

展示组件，沿用外层 Tab 顺序。

## 限制

电平采集由调用方提供；只绘制适合宽度的最新样本。
