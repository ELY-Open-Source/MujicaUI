# 131 ChordDiagram 弦图

## 用途

以组弧和弦带展示关系矩阵，悬停或键盘读数组时高亮相关连线。

## 最小示例

```go
names := []string{"Nave", "Choir", "Crypt"}
matrix := [][]float64{{0, 5, 2}, {4, 0, 1}, {1, 2, 0}}
view := func() {
	core.Use(nil, func() {
		chart.ChordDiagram(names, matrix, chart.ChordDiagramOptions{Frame: chart.ChartFrame{Label: "Paths"}})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChordDiagram[N ui.ListValue[string], M ui.ListValue[[]float64]](names N, matrix M, opts ChordDiagramOptions) ui.Element

type ChordDiagramOptions struct {
	Frame  ChartFrame
	Format func(v float64) string
}
```

`names []string` 为唯一非空组名；`matrix [][]float64` 为同阶方阵，数值须有限且非负。`Frame` 控制名称、尺寸和加载状态。`Format` 自定义关系数值。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、组高亮、弦高亮、加载、错误、空矩阵、祖先禁用；对角线值形成自身关系。

## 事件

无。

## 键盘操作

Tab 聚焦；方向键依次读取组的流入流出与关系值；Home/End 首尾；Escape 清除。

## 限制

高密度矩阵按绘图区半径抽样绘制弦带，当前键盘关系保留；布局仅在外层 matrix 切片身份变化时计算。更新数据需替换外层切片。组弧标签在有足够空间时展示，完整名称始终包含在键盘读数中。
