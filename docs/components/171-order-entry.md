# 171 OrderEntry

下单面板。

## 用途

限价、市价、止损与条件限价单的录入：方向、类型、数量、价格、触发价与有效期；同步与调用方异步校验；预估金额；提交防重入。建立在 Form 之上。

## 最小示例

```go
var state finance.OrderEntryState
draft := ui.NewSignal(finance.OrderDraft{})
view := func() {
	core.Use(nil, func() {
		finance.OrderEntry(draft, &state, func(order finance.OrderDraft) {
			fmt.Println("place", order.Quantity)
			state.EndSubmit("")
		}, finance.OrderEntryOptions{Symbol: "MUJC", Last: func() float64 { return 100.2 }})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func OrderEntry(draft *ui.Signal[OrderDraft], state *OrderEntryState, onSubmit func(OrderDraft), opts OrderEntryOptions) ui.Element

type OrderEntryOptions struct {
	Symbol string
	// Last follows: the last price; zero means unknown.
	Last func() float64
	// TickSize and LotSize step prices and quantities; zero: 0.01, 1.
	TickSize, LotSize float64
	// MaxQuantity caps the quantity; zero means no cap.
	MaxQuantity float64
	// Initial is what Reset restores; a zero Side means buy.
	Initial OrderDraft
	// Validate adds the caller's rules, returning a message or "".
	Validate func(o OrderDraft) string
	// Check starts an async check, finished with OrderEntryState.Resolve.
	Check func(o OrderDraft, version uint64)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Symbol` | `string` | 必填 | 代码，空值 panic。 |
| `Last` | `func() float64` | 0 | 最新价，用于市价预估和止损方向检查。 |
| `TickSize / LotSize` | `float64` | 0.01 / 1 | 价格与数量步长。 |
| `MaxQuantity` | `float64` | 0 | 数量上限，0 不限。 |
| `Initial` | `OrderDraft` | 买入限价 | 重置恢复的订单。 |
| `Validate` | `func(o OrderDraft) string` | nil | 调用方同步规则。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、字段错误（失焦或提交后）、异步检查中、提交中（按钮加载）、表单错误、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 依次经过方向、类型、各字段与按钮；数量与价格字段 ↑/↓ 按步长调整；提交失败聚焦第一个错误字段。

## 限制

- 止损单检查：买入触发价须高于最新价，卖出须低于。
- 数量字段的异步检查覆盖整张订单：任一字段变化都会让旧结果失效。
