# 211 AudioMessage 语音消息

## 用途

语音条：播放/暂停按钮、波形、播放进度与时长。播放由调用方驱动：组件只报告播放切换与跳转请求，调用方更新 Position 与 Playing。波形基于 MyGo `ui.SliderBase`，可拖动与键盘跳转。

## 最小示例

```go
pos := ui.NewSignal(5 * time.Second)
view := func() {
	chat.AudioMessage(pos, chat.AudioMessageOptions{Duration: time.Minute}).OnChange(func() {
		fmt.Println("seek", pos.Peek())
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AudioMessage(position *ui.Signal[time.Duration], opts AudioMessageOptions) ui.Element

type AudioMessageOptions struct {
	// Duration is the length; required.
	Duration time.Duration
	// Playing follows; nil is paused.
	Playing func() bool
	// Waveform holds loudness samples from 0 to 1; empty draws a flat line.
	Waveform []float32
	// OnToggle runs on a press of play or pause.
	OnToggle func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Duration` | `time.Duration` | 必填 | 时长，必须大于 0。 |
| `Playing` | `func() bool` | false | 按钮显示暂停（播放中）或播放。 |
| `Waveform` | `[]float32` | nil | 0 到 1 的响度采样，按宽度重采样为竖条；为空画平线；越界 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

已播放的竖条为 AccentText，未播放为半透明 TextMuted，当前位置另有一条竖线，进度不只靠颜色表达；右侧显示 `m:ss / m:ss`。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnToggle`。

## 键盘操作

Tab 到播放按钮（Enter 或 Space）与波形；波形上 Left/Right（Up/Down）按时长的 1% 移动，Home、End 到开头与结尾。

## 限制

- 不解码音频、不生成波形：采样由调用方提供。
