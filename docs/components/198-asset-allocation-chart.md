# 198 AssetAllocationChart

## 用途

资产配置图。

## 最小示例

```go
items := []finance.AllocationItem{{ID: "stocks", Name: "Stocks", Value: 60, Target: 50}, {ID: "bonds", Name: "Bonds", Value: 40, Target: 50}}
view := func() {
	core.Use(nil, func() {
		finance.AssetAllocationChart(items, finance.AssetAllocationChartOptions{Frame: chart.ChartFrame{Label: "Allocation"}})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AssetAllocationChart[V ui.ListValue[AllocationItem]](items V, opts AssetAllocationChartOptions) ui.Element

type AssetAllocationChartOptions struct {
	Frame     chart.ChartFrame
	Version   func() int
	Tolerance float64
	Format    func(v float64) string
}
```

`Version` 在原地修改数据时递增。环形图合并小于 1 度的多个扇区；列表虚拟化保留每项的占比、目标与偏离。

`items` 包含 Name、Value、Target；目标总和为 100 或全部 0。`Frame.Label` 必填；`Tolerance` 默认 5 个百分点；`Format` 可覆盖数值。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认与数据边界；图表的 Frame 支持加载、空、失败占位。

## 事件

无。

## 键盘操作

Tab 聚焦环形图；方向键逐项读数；Home/End 到首尾。

## 限制

列表同时提供占比、目标、偏离；负资产值触发 panic。
