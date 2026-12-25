# 360 ImageCompare 前后对比

## 用途

前后两张图片叠放，用滑块分隔对比。

## 最小示例

```go
before, after := ui.NewBitmap(examplePhoto), ui.NewBitmap(examplePhoto)
split := ui.NewSignal(0.5)
view := func() {
	media.ImageCompare(before, after, split, media.ImageCompareOptions{})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ImageCompare(before, after ui.ImageSource, split *ui.Signal[float64], opts ImageCompareOptions) ui.Element

type ImageCompareOptions struct {
	// BeforeLabel and AfterLabel caption the sides; empty uses defaults.
	BeforeLabel, AfterLabel string
}
```

两张图都须为 `*ui.Bitmap` 或 `*ui.SVG`，盒子按 `before` 的宽高比。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `BeforeLabel / AfterLabel` | `string` | "Before" / "After" | 两侧标签，也组成无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

分隔线与菱形手柄；两侧标签始终显示，不只靠画面区分。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| ← / → | 移动 1% |
| Home / End | 最左 / 最右 |
| 拖动 | 任意位置拖动分隔线 |

## 限制

- 两张图都按 Cover 铺满盒子，尺寸不同时会裁切。
