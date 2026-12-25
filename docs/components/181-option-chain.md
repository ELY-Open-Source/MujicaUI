# 181 OptionChain

## 用途

期权链。

## 最小示例

```go
state := ui.NewSignal(finance.OptionChainState{})
rows := []finance.OptionStrike{{Strike: 100, Call: finance.OptionQuote{Bid: 3, Ask: 3.2, Last: 3.1}, Put: finance.OptionQuote{Bid: 2, Ask: 2.2, Last: 2.1}}}
view := func() {
	core.Use(nil, func() {
		finance.OptionChain(state, []string{"Oct 17", "Nov 21"}, rows, finance.OptionChainOptions{Spot: func() float64 { return 100.4 },
			OnSubmit: func() { fmt.Println(state.Peek()) }})
	})
}
ui.Render(view, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func OptionChain[E ui.ListValue[string], V ui.ListValue[OptionStrike]](state *ui.Signal[OptionChainState], expiries E, strikes V, opts OptionChainOptions) ui.Element

type OptionChainOptions struct {
	// Spot follows; zero marks none.
	Spot     func() float64
	Decimals int
	// OnExpiry asks the caller for the strikes of the chosen expiry.
	OnExpiry func(expiry string)
	// OnSubmit runs on Enter or a double click on a contract.
	OnSubmit func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认；交互区域支持聚焦与选中，Disabled 参数控制禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnExpiry`、`OnSubmit`。

## 键盘操作

Tab 切换到期日或列表；上下、Home/End 选择行；左右切换认购认沽；Enter 确认。

## 限制

到期日切换后，由调用方更换对应报价；排序与稳定合约标识由调用方保证。
