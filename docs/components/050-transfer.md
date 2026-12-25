# 050 Transfer

穿梭框。

## 用途

在左右两个列表间移动条目，选出一个子集。两侧各有搜索、复选与全选，中间按钮批量移动。以稳定 ID 保存状态。

## 最小示例

```go
chosen := ui.NewSignalFunc([]string{"uika"}, slices.Equal)
items := []input.TransferItem{{ID: "uika", Label: "Uika"}, {ID: "mutsumi", Label: "Mutsumi"}, {ID: "nyamu", Label: "Nyamu", Disabled: true}}
view := func() {
	input.Transfer(chosen, items, input.TransferOptions{})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Transfer[V ui.ListValue[TransferItem]](target *ui.Signal[[]string], items V, opts TransferOptions) ui.Element

type TransferOptions struct {
	// SourceTitle and TargetTitle replace the built-in "Available" and "Chosen".
	SourceTitle, TargetTitle string
	// Height of each list in DIPs; 240 when zero.
	Height float32
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `SourceTitle / TargetTitle` | `string` | 内置“Available/可选”“Chosen/已选” | 两侧标题。 |
| `Height` | `float32` | 240 | 列表高度（DIP）。 |
| `Disabled` | `bool` | false | 禁用整个组件。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、勾选（底色加勾选标记）、半选（全选框显示减号）、禁用条目（不可勾选、不随全选移动）、空列表、无搜索结果、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入列表，↑/↓ 在条目间移动，Space 勾选；Tab 到达全选框、搜索框与移动按钮。

## 限制

- 条目逐项创建，适合数百条以内；大数据量请使用虚拟化列表组合。
- 全选只作用于当前搜索结果中的可用条目。
