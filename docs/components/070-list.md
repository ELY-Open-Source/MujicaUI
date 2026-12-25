# 070 List · 列表

## 用途

展示任意数量的条目，只构建可见行（加预取两行），10 万条记录也能流畅滚动、选择。支持列表与网格两种模式、单选与多选、稳定条目键、按标签输入定位，以及首次加载、追加加载、失败与空状态。

## 最小示例

```go
names := []string{"Matins", "Lauds", "Prime", "Terce"}
selected := ui.NewSignal("")
view := func() {
	data.List(selected, names, data.ListOptions[string, string]{
		Key:   func(name string) string { return name },
		Label: func(name string) string { return name },
	}, func(name string) { ui.Text(name) }).
		Style(s.Size(240, 200)).
		OnChange(func() { fmt.Println("chose", selected.Peek()) })
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func List[T any, K comparable, V ui.ListValue[T]](selected *ui.Signal[K], items V, opts ListOptions[T, K], item func(item T)) ui.Element

type ListOptions[T any, K comparable] struct {
	// Key returns an item's stable identity; required.
	Key func(item T) K
	// Label returns an item's text, read out and matched by typing; required.
	Label func(item T) string
	// Selection holds the chosen keys of a list choosing several; nil chooses one.
	Selection *ui.Set[K]
	// Grid lays items out in columns at least ItemWidth wide, ItemHeight high.
	Grid                  bool
	ItemWidth, ItemHeight float32
	// Empty follows and replaces the built-in "No items" text.
	Empty func() string
	// Status follows; nil is DataReady.
	Status func() DataStatus
	// Error follows and describes a DataFailed status; empty uses the built-in text.
	Error func() string
	// OnSubmit runs on Enter or a double click on an item.
	OnSubmit func(item T)
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Key` | `func(item T) K` | 必填 | 条目的稳定键；选择与行状态跟随键，而不是下标。 |
| `Label` | `func(item T) string` | 必填 | 条目文字：无障碍名称与输入定位。 |
| `Grid` | `bool` | false | 网格模式：按 `ItemWidth` 自动分列。 |
| `ItemWidth`, `ItemHeight` | `float32` | 160, 120 | 网格条目最小宽度与高度（DIP）。 |
| `Status` | `func() DataStatus` | `DataReady` | 加载状态：`DataLoading` 首次加载（无行时显示加载标记）、`DataLoadingMore` 追加加载（行下方显示“正在加载更多”）、`DataFailed` 失败（显示错误与“重试”）。 |
| `Error` | `func() string` | 内置“加载失败” | `DataFailed` 时显示的具体错误。 |
| `Empty` | `func() string` | 内置“暂无数据” | 无数据时的说明文字。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停（SurfaceHover）、选中（Selection 背景 + Text 文字 + AccentText 勾选标记）、聚焦（列表外 2 DIP 焦点环）、网格选中（Selection 背景 + AccentText 边框与勾选）、加载、追加加载、失败、空。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`、`OnRetry`。

## 键盘操作

- ↑/↓、Home/End，Linux 与 Windows 上 PageUp/PageDown：移动选择；网格模式下方向键二维移动。
- 输入字母：按 `Label` 定位。
- Enter：提交。
- 多选：Shift+方向键连选；Cmd/Ctrl+A 全选；Linux/Windows 上 Ctrl+方向键只移动、Ctrl+Space 切换。
