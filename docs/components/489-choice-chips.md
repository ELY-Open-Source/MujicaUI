# 489 ChoiceChips 筛选芯片

## 用途

单选或多选的筛选芯片，自动换行。选中芯片用选中底色、强调边框和对勾表示。

## 最小示例

```go
status := ui.NewSignalFunc(nil, slices.Equal[[]string])
view := func() {
	core.Use(nil, func() {
		input.ChoiceChips(status, []input.ToggleItem[string]{
			{Value: "open", Label: "Open"}, {Value: "closed", Label: "Closed"},
		}, input.ChoiceChipsOptions{Multiple: true, Label: "Status"})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ChoiceChips[T comparable, V ui.ListValue[ToggleItem[T]]](value *ui.Signal[[]T], items V, opts ChoiceChipsOptions) ui.Element

type ChoiceChipsOptions struct {
	// Multiple lets several chips be on; otherwise one or none. It is read once.
	Multiple bool
	// Label names the chip set for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Multiple` | `bool` | `false` | 允许多选；单选时可再次点击取消。 |
| `Disabled` | `bool` | `false` | 整组禁用。 |
| `Label` | `string` | `""` | 组名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、按下、焦点、选中、禁用；颜色过渡 120 ms。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

整组是一个 Tab 停靠点；左右方向键移动并跳过禁用芯片；Space/Enter 切换。

## 限制

无。
