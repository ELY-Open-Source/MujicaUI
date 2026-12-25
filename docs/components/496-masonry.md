# 496 Masonry 瀑布流

## 用途

按可用宽度决定列数，把每一项放进当前最短的列；只构建可见范围内的项，以稳定键记住测得的高度。

## 最小示例

```go
titles := []string{"Sea", "Forest", "Desert", "Glacier"}
key := func(title string) string { return title }
view := func() {
	input.Masonry(titles, key, input.MasonryOptions{}, func(title string) {
		ui.Text(title)
	}).Style(s.Size(380, 280))
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Masonry[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, opts MasonryOptions, item func(T)) ui.Element

type MasonryOptions struct {
	// ColumnWidth follows and is the narrowest column; nil or zero is 220. Columns fill the width.
	ColumnWidth func() float32
	// Gap is between items; zero is 3 spacing units.
	Gap float32
	// Estimate is the height assumed until an item is measured; zero is 160.
	Estimate float32
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `ColumnWidth` | `func() float32` | 220 | 最窄列宽。 |
| `Gap` | `float32` | 3 个间距单位 | 间隔。 |
| `Estimate` | `float32` | 160 | 测量前的估计高度。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

自身是滚动容器，需由调用方给定尺寸。

## 事件

无。

## 键盘操作

滚动容器按 MyGo 规则滚动；项内控件按各自规则聚焦。

## 限制

排布只在项数、列数、宽度、测得高度或可见项的键变化时重算。
