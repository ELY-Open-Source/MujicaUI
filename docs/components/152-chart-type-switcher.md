# 152 ChartTypeSwitcher

## 用途

K 线、美国线、折线、面积、平均 K 线切换。

## 最小示例

```go
	value := ui.NewSignal(chart.ChartCandles)
	view := func() {
		chart.ChartTypeSwitcher(value)
	}
	ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChartTypeSwitcher(value *ui.Signal[ChartType]) ui.Element
```

ChartType 默认 ChartCandles；支持 ChartOHLC、ChartLine、ChartArea、ChartHeikinAshi；Disabled 禁用操作。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浅深主题沿用窗口设置；交互组件遵循祖先 Disabled；调用方持有选择及展开状态。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入分组，左右方向键移动焦点，Space 选择。

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
