# 295 ShimmerText 文字扫光

## 用途

处理中的状态文字（如“思考中”）上有光扫过。

## 最小示例

```go
thinking := ui.NewSignal(true)
view := func() {
	feedback.ShimmerText("Thinking…", feedback.ShimmerTextOptions{Active: thinking.Get})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ShimmerText[V ui.StringValue](text V, opts ShimmerTextOptions) ui.Element

type ShimmerTextOptions struct {
	// Active follows: it sweeps the light; false shows plain muted text.
	Active func() bool
}
```

`ShimmerTextOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| Active | bool | false | 扫光；否则为静态 TextMuted 文字。 |

text 为空时 panic。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 逐字由 TextMuted 渐亮到 Text，再回落；只在绘制时动画。
- 以状态角色朗读文字。
- 减少动画或未激活：静态文字。

## 事件

- 无。

## 键盘操作

- 无。

## 限制

- 扫光时文字保持单行。
