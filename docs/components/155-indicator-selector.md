# 155 IndicatorSelector

## 用途

指标搜索、添加、移除、参数编辑。

## 最小示例

```go
	overlays := ui.NewSignalFunc[[]chart.IndicatorOverlay](nil, nil)
	panes := ui.NewSignalFunc(chart.IndicatorPanes{}, nil)
	view := func() {
		chart.IndicatorSelector(overlays, panes)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func IndicatorSelector(overlays *ui.Signal[[]IndicatorOverlay], panes *ui.Signal[IndicatorPanes]) ui.Element
```

overlays 与 panes 均由调用方持有；添加默认参数，可搜索、移除和编辑。Disabled 关闭面板并阻止编辑。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浅深主题沿用窗口设置；交互组件遵循祖先 Disabled；调用方持有选择及展开状态。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦按钮，Enter 打开；Tab 到搜索和参数字段；方向键步进参数；Escape 关闭。

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
