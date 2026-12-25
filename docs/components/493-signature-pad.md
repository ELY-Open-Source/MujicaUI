# 493 SignaturePad 签名板

## 用途

用指针书写签名，可清除，并可用 `SignaturePath` 导出 SVG 路径数据。

## 最小示例

```go
strokes := ui.NewSignalFunc([][]input.SignaturePoint{}, nil)
view := func() {
	input.SignaturePad(strokes, input.SignaturePadOptions{}).OnChange(func() {
		fmt.Println(input.SignaturePath(strokes.Peek())) // SVG path data to store
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SignaturePad(strokes *ui.Signal[[][]SignaturePoint], opts SignaturePadOptions) ui.Element

type SignaturePadOptions struct {
	// Height is the drawing area's height; zero is 160. The pad fills its parent's width.
	Height float32
	// Label names the pad; empty uses "Signature".
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Height` | `float32` | 160 | 画板高度；宽度填满。 |
| `Label` | `string` | “Signature” | 名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

空白时显示“请在此签名”；有签名基线；清除按钮在无笔画时禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 聚焦画板，Delete/Backspace 清除；Tab 到“清除”按钮。

## 限制

书写只能用指针，键盘无法替代手写。
