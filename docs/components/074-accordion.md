# 074 Accordion · 手风琴

## 用途

多个可展开的区段放在一个带边框的盒子中。支持单项或多项展开、是否允许全部关闭，展开状态由调用方持有（受控）。

## 最小示例

```go
open := ui.NewSignalFunc([]string{"choir"}, slices.Equal[[]string])
view := func() {
	data.Accordion(open, []data.AccordionItem{
		{ID: "choir", Title: "Choir", Content: func() { ui.Text("Twelve voices.") }},
		{ID: "nave", Title: "Nave", Content: func() { ui.Text("Black oak pews.") }},
	}, data.AccordionOptions{})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Accordion[V ui.ListValue[AccordionItem]](open *ui.Signal[[]string], items V, opts AccordionOptions) ui.Element

type AccordionOptions struct {
	// Multiple lets several sections stay open; otherwise opening one closes the rest.
	Multiple bool
	// KeepOne stops the last open section from closing.
	KeepOne bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Multiple` | `bool` | false | 允许同时展开多项；否则展开一项会关闭其他项。 |
| `KeepOne` | `bool` | false | 最后一个展开项不能被关闭。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、展开（箭头翻转，内容 120 ms 展开；减少动画时直接切换）、禁用（不展开，退出 Tab 序列）。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab：到达标题；标题打开时 Tab 进入其内容。
- ↑/↓：上/下一个标题（跳过禁用项）；Home/End：第一个/最后一个。
- Enter/Space：展开或关闭。

## 限制

- 关闭动画进行的 120 ms 内内容仍在界面树中，但已禁用：不接收点击，也不进入 Tab 序列。
