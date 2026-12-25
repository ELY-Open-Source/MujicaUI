# 218 ThinkingBlock 思考过程

## 用途

可折叠的思考过程：思考中显示加载标记与实时秒数，结束后显示“思考了 n 秒”。默认折叠或展开由调用方传入的 `open` 初值决定。基于 Collapsible。

## 最小示例

```go
open := ui.NewSignal(false)
view := func() {
	chat.ThinkingBlock(open, chat.ThinkingBlockOptions{Elapsed: func() time.Duration { return 12 * time.Second }}, func() {
		ui.Text("Weigh the guest list.")
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ThinkingBlock(open *ui.Signal[bool], opts ThinkingBlockOptions, content func()) ui.Element

type ThinkingBlockOptions struct {
	// Thinking shows the spinner and a running timer from Started.
	Thinking func() bool
	Started  func() time.Time
	// Elapsed is the final thinking time, shown once Thinking is false.
	Elapsed func() time.Duration
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Thinking` | `func() bool` | false | 思考中：显示加载标记与从 Started 起的秒数。 |
| `Started` | `func() time.Time` | 零值 | 思考开始时间；Thinking 时必填，否则 panic。 |
| `Elapsed` | `func() time.Duration` | 0 | 思考结束后的总耗时；负数 panic。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

思考中 / 已完成；展开时内容带左侧细线、TextMuted 色。减少动画时加载标记静止，秒数仍每秒更新。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦标题，Enter 或 Space 展开与折叠。

## 限制

- 思考中每秒重绘一次以更新秒数；折叠且完成后不再重绘。
