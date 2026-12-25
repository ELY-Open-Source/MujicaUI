# 284 TraceViewer 调用链查看器

## 用途

以树显示调用链跨度，每行带耗时与时间轴条；选中跨度在下方查看属性。

## 最小示例

```go
selected := ui.NewSignal("")
spans := []feedback.TraceSpan{
	{ID: "run", Name: "agent.run", End: 900 * time.Millisecond},
	{ID: "plan", Parent: "run", Name: "llm.plan", Start: 10 * time.Millisecond, End: 210 * time.Millisecond,
		Attrs: []feedback.TraceAttr{{Key: "model", Value: "opus"}}},
}
view := func() {
	feedback.TraceViewer(selected, spans, feedback.TraceViewerOptions{}).Style(s.Height(260))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TraceViewer[V ui.ListValue[TraceSpan]](selected *ui.Signal[string], spans V, opts TraceViewerOptions) ui.Element

type TraceViewerOptions struct {
	// Status and Error follow, as a TreeTable's.
	Status func() data.DataStatus
	Error  func() string
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
	// Version follows and changes when spans are edited in place.
	Version func() int
	// Open holds the spans that show their children; nil is the viewer's own. New roots open.
	Open *ui.Set[string]
	// Sort orders siblings; nil is the viewer's own.
	Sort *ui.Signal[ui.SortOrder]
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item string)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}
```

`TraceSpan`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| ID | string | 必填 | 唯一标识；重复 panic。 |
| Parent | string | "" | 父跨度；不存在时作为根。 |
| Name | string | "" | 名称。 |
| Start, End | time.Duration | 0 | 相对调用链开始的偏移；需 0 ≤ Start ≤ End。 |
| Failed | bool | false | 失败。 |
| Attrs | []TraceAttr | nil | 属性键值。 |

`TraceViewerOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Status | DataStatus | DataReady | 加载、失败状态。 |
| Error | string | "" | 失败说明。 |
| Version | int | 0 | 原地修改数据时递增；新切片或长度变化自动刷新。 |

索引只在 spans 变化时重建；父链成环时 panic。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 时间轴条按整条调用链的跨度缩放，位置吸附像素。
- 失败跨度：叉号图标、Danger 文字与空心时间条，不只靠颜色。
- 属性面板显示开始、耗时与全部属性。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRetry`、`OnSubmit`、`OnSort`。

## 键盘操作

- ↑/↓ 选择，→ 展开，← 收起；输入名称开头字母跳转。

## 限制

- 只构建可见行（TreeTable 虚拟化）；属性面板也按可见行虚拟化，独立滚动。
