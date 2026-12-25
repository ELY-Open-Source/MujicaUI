# 121 ChartLegend 图例

## 用途

展示序列名称与形状；点击或键盘切换序列显隐，支持横纵布局和折叠。

## 最小示例

```go
hidden := ui.NewSignalFunc(map[string]bool{}, func(a, b map[string]bool) bool { return false })
view := func() {
	k := core.Tokens()
	items := []chart.ChartLegendItem{{Name: "Pews", Color: k.Info}, {Name: "Candles", Color: k.Success, Shape: 1}}
	chart.ChartLegend(hidden, items, chart.ChartLegendOptions{MaxItems: 1})
}
ui.Render(func() { core.Use(nil, view) }, 400, 200, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChartLegend[V ui.ListValue[ChartLegendItem]](hidden *ui.Signal[map[string]bool], items V, opts ChartLegendOptions) ui.Element

type ChartLegendOptions struct {
	Vertical bool
	// MaxItems folds overflow; zero shows all items.
	MaxItems int
	// OnToggle runs as a key switches a series.
	OnToggle func(name string)
	// OnExpand runs as the overflow opens or folds.
	OnExpand func(open bool)
}
```

`hidden *map[string]bool`：名称映射到隐藏状态，nil 为静态图例。`items []ChartLegendItem`：唯一非空 `Name`、`Color`、`Shape`（0–4）。`Vertical` 默认 false；`MaxItems` 默认 0，显示全部，负值 panic。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

可见项显示形状，隐藏项显示空框与删除线；支持祖先禁用。折叠后显示展开按钮。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnToggle`、`OnExpand`。

## 键盘操作

Tab 进入图例；方向键在项之间移动；Space 切换显隐；展开按钮支持 Enter 和 Space。

## 限制

调用方依据 hidden 控制数据序列。图例颜色来自调用方，应使用主题色；形状提供颜色之外的识别。
