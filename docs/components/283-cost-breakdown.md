# 283 CostBreakdown 费用分解

## 用途

按模型、工具或步骤汇总调用次数、token 与费用，表格可排序，底部显示合计。

## 最小示例

```go
selected := ui.NewSignal("")
items := []feedback.CostItem{
	{Model: "opus", Tool: "search", InputTokens: 1000, OutputTokens: 200, Cost: 0.30},
	{Model: "haiku", Tool: "search", InputTokens: 4000, OutputTokens: 500, Cost: 0.05},
}
view := func() {
	feedback.CostBreakdown(selected, items, feedback.CostBreakdownOptions{GroupBy: func() feedback.CostGroup { return feedback.CostByModel }}).Style(s.Height(260))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CostBreakdown[V ui.ListValue[CostItem]](selected *ui.Signal[string], items V, opts CostBreakdownOptions) ui.Element

type CostBreakdownOptions struct {
	// GroupBy follows; nil is CostByModel.
	GroupBy func() CostGroup
	// Version follows and changes when items are edited in place.
	Version func() int
	// Currency precedes amounts; empty means "$".
	Currency string
	// Decimals of amounts; zero means 2.
	Decimals int
	// Sort is the table's order; nil is the table's own.
	Sort *ui.Signal[ui.SortOrder]
	// OnSubmit runs on Enter or a double click on a group.
	OnSubmit func(name string)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
}
```

`CostItem`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Model, Tool, Step | string | "" | 分组依据；为空归入“（未命名）”。 |
| InputTokens, OutputTokens | int | 0 | token 数；为负 panic。 |
| Cost | float64 | 0 | 费用；为负或非有限值 panic。 |

`CostBreakdownOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| GroupBy | CostGroup | CostByModel | CostByModel、CostByTool、CostByStep。 |
| Currency | string | "$" | 金额前缀。 |
| Decimals | int | 0（即 2） | 金额小数位；为负 panic。 |
| Version | int | 0 | 原地修改数据时递增；新切片或长度变化自动刷新。 |

汇总只在 items 或分组方式变化时计算。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 费用列含占比条与百分比，数字为等宽数字。
- 合计行为衬线“合计”、token 总数与加粗金额，朗读完整合计。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`、`OnSort`。

## 键盘操作

- 同 DataTable：↑/↓ 选择行，列标题可用键盘排序。

## 限制

- 金额以浮点汇总并按小数位显示，不做货币舍入规则。
