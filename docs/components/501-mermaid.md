# 501 Mermaid Mermaid 图

## 用途

把 Mermaid 源码画成图：流程图、时序图、饼图等 33 种。颜色取自窗口主题，文字用绘制它的字体量宽。

## 最小示例

```go
source := "flowchart LR\n  Score[Write score] --> Rehearse[Rehearse]\n  Rehearse --> Stage([Take the stage])"
view := func() {
	core.Use(nil, func() {
		diagram.Mermaid(source, diagram.MermaidOptions{Label: "Concert plan"})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Mermaid[S ui.StringValue](source S, opts MermaidOptions) ui.Element

type MermaidOptions struct {
	// Label names the diagram; empty takes the source's accTitle.
	Label string
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

图按自身尺寸显示，容器窄时等比缩小，不放大。源码有错时显示错误提示：Pele 的原文消息，前面带行号与列号。

## 事件

无。

## 键盘操作

无；图是一张静态图片，角色为 image。

## 限制

引擎是 pele-go v0.2.0（Pele 1.10.0 的 Go 移植）。链接、远程图片与数学公式不绘制：`click` 不产生链接，`$$…$$` 按原文显示。只有导入 `diagram` 的程序才链接引擎，体积增加约 6 MB。场景在源码、主题色或字号变化时才重算。
