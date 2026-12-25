# 282 TokenUsageChart Token 用量图

## 用途

按会话或步骤显示输入与输出 token 用量：默认堆叠柱状图，也可切换为折线。

## 最小示例

```go
usage := []feedback.TokenUsage{{Label: "Plan", Input: 1200, Output: 300}, {Label: "Write", Input: 2100, Output: 2900}}
view := func() {
	feedback.TokenUsageChart(usage, feedback.TokenUsageChartOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TokenUsageChart[V ui.ListValue[TokenUsage]](usage V, opts TokenUsageChartOptions) ui.Element

type TokenUsageChartOptions struct {
	// Frame names, sizes and states the chart.
	Frame chart.ChartFrame
	// Line draws lines instead of stacked bars.
	Line bool
	// Version follows and changes when usage is edited in place.
	Version func() int
}
```

`TokenUsage`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Label | string | "" | 会话或步骤名，作为柱的类别。 |
| Input, Output | int | 0 | 输入、输出 token 数；为负 panic。 |

`TokenUsageChartOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Frame | ChartFrame | 零值 | 图表名称、高度、加载/失败/空状态；Label 为空时用内置“Token 用量”。 |
| Line | bool | false | 折线代替堆叠柱。 |
| Version | int | 0 | 原地修改数据时递增；新切片或长度变化自动刷新。 |

序列在 usage 切片、长度或 Version 变化时重建。超过 256 项时，相邻项目汇总为最多 256 组，保留输入输出总数；柱类别显示首尾名称。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 输入、输出分色（取自图表调色板，对 Surface 至少 3:1），图例同时用形状区分。
- 加载、失败、无数据状态与图表同尺寸。

## 事件

无。

## 键盘操作

- Tab 聚焦图表，←/→ 在柱或点之间移动，读数显示并朗读。

## 限制

- 折线模式的横轴为序号，类别名只在柱状模式显示。
