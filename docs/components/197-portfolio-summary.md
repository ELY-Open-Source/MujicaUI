# 197 PortfolioSummary

## 用途

资产总览。

## 最小示例

```go
account := ui.NewSignal("")
accounts := []finance.PortfolioAccount{{ID: "a", Name: "Brokerage", Total: 120000, DayPnL: 1250, TotalReturn: 20000, Cost: 100000}, {ID: "b", Name: "Retirement", Total: 80000, DayPnL: -300, TotalReturn: 5000, Cost: 75000}}
view := func() {
	core.Use(nil, func() {
		finance.PortfolioSummary(account, accounts, finance.PortfolioSummaryOptions{}).OnChange(func() {
			fmt.Println(account.Peek())
		})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PortfolioSummary[V ui.ListValue[PortfolioAccount]](account *ui.Signal[string], accounts V, opts PortfolioSummaryOptions) ui.Element

type PortfolioSummaryOptions struct {
	// Currency prefixes amounts; empty is "$".
	Currency string
	// Decimals of amounts; zero means 2.
	Decimals int
}
```

`account` 空值汇总全部账户；`accounts` 使用稳定 ID。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认；交互区域支持聚焦与选中，Disabled 参数控制禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦账户组；方向键切换账户。

## 限制

收益、成本与资产数值由调用方计算；基数为 0 时隐藏比例。
