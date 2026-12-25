# 072 Tree · 树

## 用途

展示层级数据：节点展开、选择、键盘导航、外部加载子项与空状态。只构建可见行，10 万节点同样流畅；折叠的子树不创建任何界面元素。

## 最小示例

```go
kids := map[string][]string{"Nave": {"Pulpit", "Pews"}}
selected := ui.NewSignal("")
view := func() {
	data.Tree(selected, data.TreeOptions[string]{
		Roots:    func() []string { return []string{"Nave", "Sacristy"} },
		Children: func(n string) []string { return kids[n] },
		Label:    func(n string) string { return n },
	}).Style(s.Size(280, 240))
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Tree[K comparable](selected *ui.Signal[K], opts TreeOptions[K]) ui.Element

type TreeOptions[K comparable] struct {
	// Roots follows.
	Roots func() []K
	// Children follows and returns an item's children: nil for a leaf, empty while unloaded; required.
	Children func(item K) []K
	// Label returns an item's text, read out and matched by typing; required.
	Label func(item K) string
	// ItemStatus follows and returns the load state of an item's children; nil means loaded.
	ItemStatus func(item K) DataStatus
	// Load asks for an item's children when it opens DataUnloaded, and on retry.
	Load func(item K)
	// Open holds the items that show their children; nil keeps them in the tree.
	Open *ui.Set[K]
	// Selection holds the chosen items of a tree choosing several; nil chooses one.
	Selection *ui.Set[K]
	// Empty follows and replaces the built-in "No items" text.
	Empty func() string
	// Status and Error follow, as a List's.
	Status func() DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item K)
	// OnRetry runs on the retry action of a failed first load.
	OnRetry func()
}
```

节点值本身即稳定键。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Roots` | `func() []K` | 空 | 顶层节点；为空时显示空状态。 |
| `Children` | `func(item K) []K` | 必填 | 子节点：nil 表示叶子；未加载的节点返回空的非 nil 切片。 |
| `Label` | `func(item K) string` | 必填 | 节点文字。 |
| `ItemStatus` | `func(item K) DataStatus` | nil | 子项加载状态：`DataUnloaded`、`DataLoading`（行尾加载标记）、`DataFailed`（行尾错误与重试）；nil 表示全部已加载。 |
| `Load` | `func(item K)` | nil | 节点以 `DataUnloaded` 状态展开时调用一次，点击重试时再次调用。 |
| `Status` | `func() DataStatus` | `DataReady` | 加载状态：`DataLoading` 首次加载（无行时显示加载标记）、`DataLoadingMore` 追加加载（行下方显示“正在加载更多”）、`DataFailed` 失败（显示错误与“重试”）。 |
| `Error` | `func() string` | 内置“加载失败” | `DataFailed` 时显示的具体错误。 |
| `Empty` | `func() string` | 内置“暂无数据” | 无数据时的说明文字。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、选中（Selection 背景 + AccentText 勾选标记）、聚焦、展开/折叠（箭头旋转）、子项加载中、子项加载失败、空、首次加载与失败。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`、`OnRetry`。

子项重试直接调用 `Load`。

## 键盘操作

- ↑/↓：移动；→：展开或进入第一个子节点；←：折叠或回到父节点；macOS 上 Option、其他平台 Shift 配合 ←/→ 展开或折叠全部子孙。
- 输入字母按 `Label` 定位；Enter 提交。

## 限制

- 基于 MyGo `ui.Outline` 而不是 `ui.Tree`：`ui.Tree` 会构建全部已展开节点（docs/ui/tree.md “A tree builds every item it shows”），不满足大量节点虚拟化要求。
- 异步加载由调用方在后台完成并通过 `Window.Update` 回到界面线程。
