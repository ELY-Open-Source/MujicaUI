# 012 Heading 标题

## 用途

页面与区块的三级衬线标题，可带副标题与旧金色装饰分隔线（对称细线加中央菱形）。

## 最小示例

```go
view := func() {
	core.Use(nil, func() {
		subtitle := func() string { return "Winter ceremonies" }
		ui.Column().Children(func() {
			display.Heading("The Grand Hall", display.HeadingOptions{Subtitle: subtitle, Divider: true})
			display.Heading("Guest Ledger", display.HeadingOptions{Level: 2})
		})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Heading[T ui.StringValue](title T, opts HeadingOptions) ui.Element

type HeadingOptions struct {
	// Level is 1, 2 or 3; zero means 1. It is read once.
	Level int
	// Subtitle follows and shows below the title in muted text; nil or empty shows none.
	Subtitle func() string
	// Divider draws an ornament rule with a center diamond below. It is read once.
	Divider bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Level` | `int` | `0`（即 1） | 1、2、3 级，对应 28、22、18 DIP。其他值 panic。 |
| `Subtitle` | `func() string` | `""` | 标题下方的说明文字，使用 `TextMuted`。 |
| `Divider` | `bool` | `false` | 在下方绘制装饰分隔线，颜色为 `Ornament`。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

纯展示，仅默认状态。字号按系统文本缩放（`Preferences().TextScale`）放大。

## 事件

无。

## 键盘操作

不获取焦点。装饰线不进入无障碍树。

## 限制

- 标题字体为 `theme.SerifFont`（Georgia、宋体类回退）；系统缺字时由系统回退字体显示。
- MyGo v0.2.10 没有 Heading 角色（`ui/access.go` 的 Role 列表中没有），辅助技术把标题读作普通文本，无法按标题层级导航。
- 分隔线只在 Heading 内绘制，不依赖 Divider 组件。
