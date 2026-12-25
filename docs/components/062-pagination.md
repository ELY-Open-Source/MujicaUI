# 062 Pagination 分页

## 用途

在分页数据之间移动：页码、上一页、下一页、页容量选择与跳页。总数变化后，超出范围的页码自动修正到最后一页并报告变化。

## 最小示例

```go
page, size := ui.NewSignal(1), ui.NewSignal(20)
view := func() {
	navigation.Pagination(page, size, navigation.PaginationOptions{
		Total: func() int { return 420 }, PageSizes: []int{10, 20, 50}, Jump: true,
	}).OnChange(func() { fmt.Println("load page", page.Peek(), "of size", size.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Pagination(page, pageSize *ui.Signal[int], opts PaginationOptions) ui.Element

type PaginationOptions struct {
	// Total is the number of records and follows; nil is none, and it must not be negative.
	Total func() int
	// PageSizes lists the page sizes offered; nil hides the choice.
	PageSizes []int
	// Jump shows a field going to a typed page.
	Jump bool
	// Siblings is how many pages show each side of the current; zero means 1.
	Siblings int
}
```

`pageSize`：每页条数，必须为正，否则 panic。

`PaginationOptions`

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Total` | `func() int` | 0 | 记录总数；为负 panic。为 0 时仍显示 1 页。 |
| `Jump` | `bool` | false | 显示跳页输入框。 |
| `Siblings` | `int` | 0（即 1） | 当前页两侧显示的页码数；为负 panic。 |
| `Disabled` | `bool` | false | 整体禁用。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 当前页：Accent 填充、OnAccent 文字、600 字重，名称附“当前”。
- 页码按钮：Border 细边框，悬停 SurfaceHover 与 ControlBorder 边框；首页时“上一页”禁用，末页时“下一页”禁用。
- 页码多时首尾保留，中间以“…”省略，按钮数固定为 `2×Siblings+5`，位置稳定。
- 跳页错误：输入非数字或超出范围时边框变为 Danger，并在旁显示有效范围；输入保留，可直接修改。
- 修改页容量时，保持原页第一条记录可见。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- 页码按钮组是一个 Tab 停靠点：←/→ 移动，Home / End 到两端，Enter 或 Space 跳到该页。
- 页容量：↑/↓ 打开并移动，Enter 选择，Escape 关闭。
- 跳页框：输入页码后按 Enter。

## 限制

- 页容量选择基于 MyGo `SelectBase`，弹层由 MujicaUI 绘制。
- 弹层打开时在 160 ms 内淡入，减少动画时直接显示。关闭时立即消失：弹层关闭后 MyGo 不再构建其元素，公开接口无法为已移除的浮层做淡出。
