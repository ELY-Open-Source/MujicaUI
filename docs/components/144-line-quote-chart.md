# 144 LineQuoteChart

## 用途

分时图；昨收基线；均价线；盘前盘后分段。

## 最小示例

```go
at := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
points := []chart.QuotePoint{{Time: at, Price: 101, Volume: 100}, {Time: at.Add(time.Hour), Price: 103, Volume: 200}}
view := func() {
	chart.LineQuoteChart(points, chart.LineQuoteChartOptions{Frame: chart.ChartFrame{Label: "BTC", Height: 200}, PrevClose: 100, RegularOpen: at.Add(30 * time.Minute), RegularClose: at.Add(45 * time.Minute)})
}
ui.Render(func() { core.Use(nil, view) }, 640, 400, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func LineQuoteChart[V ui.ListValue[QuotePoint]](points V, opts LineQuoteChartOptions) ui.Element

type LineQuoteChartOptions struct {
	Frame ChartFrame
	// PrevClose is the required positive baseline price.
	PrevClose float64
	// RegularOpen and RegularClose optionally delimit extended trading sessions.
	RegularOpen, RegularClose time.Time
	Decimals                  int
}
```

`PrevClose` 为必填正数；RegularOpen、RegularClose 成对提供，零值展示同一时段。均价使用 Price × Volume 累计。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

图表通过 Frame 显示默认、加载、空数据、错误和重试；祖先 Disabled 阻止输入；浅深主题沿用窗口设置。

## 事件

无。

## 键盘操作

Tab 聚焦图表；方向键移动数据读数并朗读；Home/End 到首尾；Escape 清除读数。行情主图通过 +/- 缩放、Shift+左右方向键平移。 

## 限制

数据由调用方提供；更新数据时替换切片，缓存按切片身份失效。行情读取、交易及持久化由调用方负责。
