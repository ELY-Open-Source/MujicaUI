# 046 Rating

评分。

## 用途

以星形显示和设置评分，支持半星等步长、只读展示和数值说明。

## 最小示例

```go
stars := ui.NewSignal(3.5)
view := func() {
	input.Rating(stars, input.RatingOptions{Step: 0.5, ShowValue: true})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Rating(value *ui.Signal[float64], opts RatingOptions) ui.Element

type RatingOptions struct {
	Max int
	// Step is the smallest change, such as 0.5 for half stars; it must divide 1.
	Step float64
	// ReadOnly follows.
	ReadOnly func() bool
	// Label names the rating; empty uses the built-in "Rating".
	Label string
	// ShowValue prints "3.5 / 5" beside the stars.
	ShowValue bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Max` | `int` | 5 | 星数；负数 panic。 |
| `Step` | `float64` | 1 | 最小变化量，须整除 1（如 0.5、0.25）；否则 panic。 |
| `ReadOnly` | `func() bool` | false | 只显示，可聚焦以便读出数值。 |
| `Label` | `string` | 内置“Rating/评分” | 无障碍名称。 |
| `ShowValue` | `bool` | false | 在星形右侧显示“3.5 / 5”。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停（预览指针处的数值）、按下拖动、聚焦（焦点环）、只读、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

→/↑ 增加一个步长，←/↓ 减少，Home 清零，End 满分。

## 限制

- 屏幕阅读器以滑块角色读出名称，数值通过说明“3.5 of 5”提供；MyGo 未公开为自定义元素设置数值范围的接口。
