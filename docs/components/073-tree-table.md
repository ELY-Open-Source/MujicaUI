# 073 TreeTable · 树形表格

## 用途

把树形层级与表格列结合：首列显示展开箭头与缩进，其余列显示属性。支持展开、选择、列宽与列顺序、排序状态（同级节点在本地排序，结果按父节点缓存，只在子项或排序变化时重新计算），以及外部加载子项。只构建可见行。

## 最小示例

```go
kids := map[string][]string{"Vestry": {"Stole", "Alb"}}
size := map[string]int{"Vestry": 9, "Stole": 2, "Alb": 5, "Organ": 7}
selected := ui.NewSignal("")
view := func() {
	data.TreeTable(selected, data.TreeTableOptions[string]{
		Roots:    func() []string { return []string{"Vestry", "Organ"} },
		Children: func(n string) []string { return kids[n] },
		Label:    func(n string) string { return n },
		Columns: []data.TreeColumn[string]{
			{ID: "name", Title: "Name", Cell: func(n string) { ui.Text(n) },
				Compare: cmp.Compare[string]},
			{ID: "size", Title: "Size", Width: 80, Align: s.End,
				Cell: func(n string) { ui.Text(strconv.Itoa(size[n])) }},
		},
	}).Style(s.Size(360, 240))
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TreeTable[K comparable](selected *ui.Signal[K], opts TreeTableOptions[K]) ui.Element

type TreeTableOptions[K comparable] struct {
	Columns []TreeColumn[K]
	// Roots follows.
	Roots func() []K
	// Children follows and returns kids (nil leaf, empty unloaded); required; return a new slice on change.
	Children func(item K) []K
	// Label returns an item's text, read out and matched by typing; required.
	Label func(item K) string
	// ItemStatus follows and returns the load state of an item's children; nil means loaded.
	ItemStatus func(item K) DataStatus
	// Load asks for an item's children when it opens DataUnloaded, and on retry.
	Load func(item K)
	// Open holds the items that show their children.
	Open *ui.Set[K]
	// Selection holds the chosen items of a table choosing several; nil chooses one.
	Selection *ui.Set[K]
	// Sort orders siblings by a column; the header shows it.
	Sort *ui.Signal[ui.SortOrder]
	// Layout is the column order and widths the user set; make it with ui.TableLayout.Equal.
	Layout *ui.Signal[ui.TableLayout]
	// Empty, Status and Error follow, as a List's.
	Empty  func() string
	Status func() DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item K)
	// OnSort runs as a header click or menu choice changes Sort.
	OnSort func(order ui.SortOrder)
	// OnRetry runs on the retry action of a failed first load.
	OnRetry func()
}
```

表格上方的“列”按钮弹层提供每列的排序、左移/右移与列宽调整，是这些操作的键盘入口。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Columns` | `[]TreeColumn[K]` | 必填 | 列：`ID`（必填、唯一）、`Title`、`Width`、`MinWidth`、`Align`、`Compare`（设置后可点击排序同级节点）、`Cell`（必填）。首列在箭头后显示 `Cell`。 |
| `Roots` | `func() []K` | 空 | 顶层节点。 |
| `Children` | `func(item K) []K` | 必填 | 子节点：nil 为叶子，空切片为未加载。子项变化时请返回新切片（排序缓存按切片识别）。 |
| `Label` | `func(item K) string` | 必填 | 无障碍名称与输入定位。 |
| `ItemStatus`, `Load` | `func(item K) DataStatus, func(item K)` | 与 Tree 相同的外部加载协议。 |
| `Status` | `func() DataStatus` | `DataReady` | 加载状态：`DataLoading` 首次加载（无行时显示加载标记）、`DataLoadingMore` 追加加载（行下方显示“正在加载更多”）、`DataFailed` 失败（显示错误与“重试”）。 |
| `Error` | `func() string` | 内置“加载失败” | `DataFailed` 时显示的具体错误。 |
| `Empty` | `func() string` | 内置“暂无数据” | 无数据时的说明文字。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、选中（Selection 背景 + AccentText 勾选标记）、聚焦、展开/折叠、排序箭头、子项加载中/失败、空。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`、`OnSort`、`OnRetry`。

## 键盘操作

- 与 Tree 相同的方向键与展开键；点击表头排序同级节点，再次点击反向；拖动表头边缘或表头调整列宽与顺序。
- 列菜单：Tab 到“列”按钮，Enter 打开，Tab 到排序、移动与列宽按钮，Enter 执行，Escape 关闭。

## 限制

- 基于 MyGo `ui.OutlineTable`；表头只能显示文字。
- 排序只作用于同级节点，层级关系保持不变。
