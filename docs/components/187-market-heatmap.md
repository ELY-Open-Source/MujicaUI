# 187 MarketHeatmap

## 用途

市场热力图。

## 最小示例

```go
path := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
root := chart.HeatNode{Name: "Market", Children: []chart.HeatNode{{Name: "Technology", Children: []chart.HeatNode{{Name: "AAPL", Cap: 3000, Change: 1.2}, {Name: "MSFT", Cap: 2800, Change: -0.6}}}, {Name: "Energy", Cap: 450, Change: -2.1}}}
view := func() {
	heat := chart.MarketHeatmap(path, func() chart.HeatNode { return root }, chart.MarketHeatmapOptions{Frame: chart.ChartFrame{Label: "Market"}})
	heat.OnChange(func() { fmt.Println(path.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MarketHeatmap(path *ui.Signal[[]string], root func() HeatNode, opts MarketHeatmapOptions) ui.Element

type MarketHeatmapOptions struct {
	Frame ChartFrame
	// Version follows; raise it when nodes change in place.
	Version func() int
	Scale   float64
}
```

`Version` 在原地修改数据时递增。小于 4 DIP 的瓦片按屏幕网格汇总绘制，键盘仍逐项读取原始数据。

`path` 保存下钻路径；`root` 名称必填，子项名称唯一；`Cap` 为面积，`Change` 为百分比。`Frame.Label` 必填；`Scale` 默认 3。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认与数据边界；图表的 Frame 支持加载、空、失败占位。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦图；方向键逐块读数；Enter 下钻；Backspace 返回；路径按钮可用 Tab。

## 限制

市场数据由调用方提供；原地修改数据后更换 Children 切片或递增 Version。
