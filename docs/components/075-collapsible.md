# 075 Collapsible · 折叠面板

## 用途

一个触发区控制下方内容的显示。展开状态由调用方的 `*ui.Signal[bool]` 控制，可在外部打开或关闭；关闭后的内容不构建，因此退出焦点序列。

## 最小示例

```go
open := ui.NewSignal(false)
view := func() {
	data.Collapsible(open, data.CollapsibleOptions{Title: func() string { return "Details" }}, func() {
		ui.Text("Candles are lit at the seventh bell.")
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Collapsible(open *ui.Signal[bool], opts CollapsibleOptions, content func()) ui.Element

type CollapsibleOptions struct {
	// Title follows and is the trigger's text; required unless Trigger is set, which it then names.
	Title func() string
	// Trigger builds custom trigger content after the arrow.
	Trigger func()
	// Disabled follows and turns off the trigger, not the content.
	Disabled func() bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `func() string` | 空 | 触发区文字；与 `Trigger` 至少设置一个。 |
| `Trigger` | `func()` | nil | 自定义触发区内容（箭头之后）。 |
| `Disabled` | `func() bool` | false | 禁止展开或关闭，退出 Tab 序列。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、按下、聚焦、展开（箭头旋转 90°，120 ms）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Enter/Space：展开或关闭。
- 关闭（包括关闭动画期间）的内容不在 Tab 序列中。

## 限制

- MyGo `CollapsibleBase` 自带 200 ms 动画计时（ui/collapsible.go），组件使用自己的 120 ms 进度绘制，但 MyGo 的计时仍会在 200 ms 内请求帧。
