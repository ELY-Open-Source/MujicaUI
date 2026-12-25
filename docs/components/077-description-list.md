# 077 DescriptionList · 描述列表

## 用途

以名称与值的形式展示详情，支持多列、跨列与复制值。容器宽度不足时自动减少列数，最窄时为单列。

## 最小示例

```go
view := func() {
	data.DescriptionList([]data.DescriptionItem{
		{ID: "archivist", Label: "Archivist", Value: "Sister Agnès", Copyable: true},
		{ID: "shelf", Label: "Shelf", Value: "North vault, row 7"},
		{ID: "seal", Label: "Seal", Value: "Wine-red wax", Span: -1},
	}, data.DescriptionListOptions{})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func DescriptionList[V ui.ListValue[DescriptionItem]](items V, opts DescriptionListOptions) ui.Element

type DescriptionListOptions struct {
	// Columns is the most columns shown; 0 means 2.
	Columns int
	// MinColumnWidth drops columns when narrower; 0 means 220 DIPs.
	MinColumnWidth float32
	// OnCopy runs with the ID of the item whose value the user copied.
	OnCopy func(id string)
}
```

`DescriptionItem` 字段：`Label`、`Value`、`Span`（跨列数，负数跨整行）、`Copyable`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Columns` | `int` | 2 | 最多列数。 |
| `MinColumnWidth` | `float32` | 220 | 每列最小宽度（DIP）；容器放不下时减少列数。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、复制按钮悬停与聚焦、已复制（勾选图标 1.5 秒，并向读屏软件播报“已复制”）。

## 事件

交互动作由选项中的回调处理：`OnCopy`。

## 键盘操作

- Tab 到达每个复制按钮（名称为“复制 + 标签”），Enter/Space 复制。

## 限制

- 列数根据上一帧的宽度计算，宽度变化后在下一帧重新排列（组件会立即请求该帧）。
- 复制使用 MyGo 剪贴板接口，只写入纯文本。
