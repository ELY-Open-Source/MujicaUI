# 483 HoldToConfirm 按住确认

## 用途

危险操作必须按住指针或空格键一段时间才执行，按住期间填充进度；减少动画时改为显示剩余秒数。

## 最小示例

```go
view := func() {
	input.HoldToConfirm("Delete project", func() {
		// delete the project
	}, input.HoldToConfirmOptions{})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func HoldToConfirm(label string, onConfirm func(), opts HoldToConfirmOptions) ui.Element

type HoldToConfirmOptions struct {
	// Duration follows and is how long to hold; nil or zero is 1.5 s.
	Duration func() time.Duration
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Duration` | `func() time.Duration` | 1.5 秒 | 需按住的时长；负数 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

危险配色；按住时从左向右填充；减少动画时文字变为“继续按住… 1.2 秒”，宽度预留。松开或失去焦点即重置。完成后播报“已确认”。

## 事件

无。

## 键盘操作

Tab 聚焦后按住空格；单击、Enter 或短按空格都不会执行。

## 限制

按住空格依赖系统送来的按键抬起；窗口失去焦点时按住状态即重置。
