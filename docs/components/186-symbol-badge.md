# 186 SymbolBadge

## 用途

代码徽标。

## 最小示例

```go
symbol := finance.MarketSymbol{Code: "AAPL", Name: "Apple", Market: "NASDAQ", Type: "Stock"}
view := func() {
	finance.SymbolBadge(symbol, finance.SymbolBadgeOptions{OnClick: func() { fmt.Println(symbol.Code) }})
}
ui.Render(func() { core.Use(nil, view) }, 960, 440, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SymbolBadge(sym MarketSymbol, opts SymbolBadgeOptions) ui.Element

type SymbolBadgeOptions struct {
	// OnClick makes the badge a button; nil shows it as text.
	OnClick func()
}
```

`MarketSymbol.Code` 必填，Name、Market、Type 为调用方标签。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认；交互区域支持聚焦与选中，Disabled 参数控制禁用。

## 事件

交互动作由选项中的回调处理：`OnClick`。

## 键盘操作

Clickable 开启时 Tab 聚焦，Enter/Space 激活。

## 限制

市场和类型属于业务标签，由调用方本地化。
