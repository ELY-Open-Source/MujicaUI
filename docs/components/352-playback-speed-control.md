# 352 PlaybackSpeedControl 倍速选择

## 用途

在 0.5× 到 2× 之间选择播放速度。

## 最小示例

```go
rate := ui.NewSignal(1.0)
view := func() {
	media.PlaybackSpeedControl(rate, media.PlaybackSpeedControlOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PlaybackSpeedControl(rate *ui.Signal[float64], opts PlaybackSpeedControlOptions) ui.Element

type PlaybackSpeedControlOptions struct {
	// Rates are the ascending choices; nil means 0.5× to 2×.
	Rates []float64
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Rates` | `[]float64` | 0.5, 0.75, 1, 1.25, 1.5, 2 | 升序的正数。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

基于 Select，状态与键盘同 Select。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| Enter / Space | 打开列表 |
| ↑ / ↓ | 移动 |
| Enter | 确认 |
| Escape | 关闭 |

## 限制

- 无。
