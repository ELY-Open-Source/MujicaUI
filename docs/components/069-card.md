# 069 Card · 卡片

## 用途

把一组相关内容放在带描边的表面上：标题、内容与页脚三个插槽。默认不增加点击行为；可选 `Decorated` 绘制宫廷风格的双线边框与四角菱形角饰。Card 是视觉回归基准之一，快照覆盖浅深主题与三种密度。

## 最小示例

```go
view := func() {
	data.Card(data.CardOptions{Title: "Archive", Decorated: true, Footer: func() {
		input.Button("Open", func() { fmt.Println("opened") }, input.ButtonOptions{})
	}}, func() {
		ui.Text("Letters of the court, sealed in wax.")
	}).Style(s.Width(280))
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Card(opts CardOptions, body func()) ui.Element

type CardOptions struct {
	// Title heads the card in the serif face; empty shows no header.
	Title string
	// Footer builds the bottom slot, below a divider; nil shows none.
	Footer func()
	// Decorated draws a double border and corner ornaments in Ornament.
	Decorated bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `string` | 空 | 衬线标题；为空时不显示标题区。同时作为分组的无障碍名称。 |
| `Footer` | `func()` | nil | 页脚插槽，位于分隔线下方并右对齐，常放操作按钮。 |
| `Decorated` | `bool` | false | 外框与内框双线、四角菱形与标题下菱形分隔线，均使用 Ornament 色。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认（Surface 表面 + Border 描边，4 DIP 圆角）、装饰（Ornament 双线与角饰）。卡片本身无悬停、按下、选中或禁用状态；内部控件保留各自状态。

## 事件

无。卡片不产生事件，交互来自内部控件。

## 键盘操作

卡片不获取焦点；Tab 按顺序进入内部控件。装饰只做绘制，不占焦点、不遮挡内容、不缩小点击区域。

## 限制

- 卡片不提供整卡点击；需要时由调用方在内容中放置按钮或链接。
- 角饰为矢量绘制，位于 4 DIP 内框的四角；装饰模式会额外增加 6 DIP 内边距。
