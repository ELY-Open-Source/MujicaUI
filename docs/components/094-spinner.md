# 094 Spinner 加载标记

## 用途

表示未知长度的加载：四个菱形绕中心旋转。可调尺寸，可显示说明文字。Button 的加载状态也使用它。标记基于 MyGo `ui.Spinner` 元素重绘，读屏视为不确定进度。

## 最小示例

```go
core.Spinner(core.SpinnerOptions{Size: 20, Label: func() string { return "Syncing" }, ShowLabel: true})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Spinner(opts SpinnerOptions) ui.Element

type SpinnerOptions struct {
	Size float32
	// Label is read out and shown beside the mark, and followed; nil or empty uses "Loading".
	Label     func() string
	ShowLabel bool
	// Color paints the mark; unset or transparent uses AccentText.
	Color s.Color
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Size` | `float32` | 16 | 标记边长（DIP）；负数、NaN 或无穷 panic。 |
| `ShowLabel` | `bool` | `false` | 在标记旁显示说明。 |
| `Color` | `s.Color` | `AccentText` | 标记颜色。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 只在被绘制时请求重绘：不再构建（隐藏或停止加载）或滚出视口后动画立即停止，不留定时器。
- 减少动画模式下静止显示，保留名称与说明。

## 事件

无。

## 键盘操作

不可聚焦。

## 限制

- 标记在显示期间持续重绘，隐藏后没有开销。
