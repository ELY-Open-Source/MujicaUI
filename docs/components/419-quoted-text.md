# 419 QuotedText 引用文字

## 用途

折叠或展开引用文字，并去掉一层引用前缀。

## 最小示例

```go
open := ui.NewSignal(false)
view := func() {
	messaging.QuotedText("> Can you send the score?", open)
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func QuotedText[V ui.StringValue](text V, open *ui.Signal[bool]) ui.Element
```

`QuoteStrip` 去掉每行一个 `>` 及其后一个空格。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦开关；Enter / Space 展开或折叠；展开内容支持选择复制。

## 限制

文本按一层引用规则处理，嵌套引用继续保留标记。
