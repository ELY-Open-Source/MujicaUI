# 354 Playlist 播放列表

## 用途

播放列表：标出当前项，可拖动排序、移除，只构建可见行。

## 最小示例

```go
items := ui.NewSignalFunc([]media.PlaylistItem{{ID: "a", Title: "Overture"}, {ID: "b", Title: "Masquerade"}}, nil)
current := ui.NewSignal("a")
view := func() {
	media.Playlist(items, media.PlaylistOptions{Current: current.Get, OnPlay: current.Set})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Playlist(items *ui.Signal[[]PlaylistItem], opts PlaylistOptions) ui.Element

type PlaylistOptions struct {
	// Current follows the playing item's ID; empty is none.
	Current func() string
	// Height caps the list; zero means 320.
	Height float32
	// OnPlay runs for the item chosen by Enter or double click.
	OnPlay func(id string)
	// OnRemove runs after the user takes an item out of items.
	OnRemove func(id string)
	// OnMove runs after the user reorders items.
	OnMove func()
}
```

`PlaylistItem`：`ID`（唯一且非空，否则 panic）、`Title`、`Subtitle`、`Duration`。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Current` | `func() string` | "" | 正在播放项的 ID，显示播放标记和强调文字。 |
| `Height` | `float32` | 0（即 320） | 列表高度。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

基于 List：选中行使用 Selection 底色加勾选标记；空列表显示提示。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnPlay`、`OnRemove`、`OnMove`。

## 键盘操作

| 按键 | 作用 |
| --- | --- |
| ↑ / ↓ | 移动选择 |
| Enter | 播放选中项 |
| Alt+↑ / Alt+↓ | 上移 / 下移选中项 |
| Delete / Backspace | 移除选中项 |

## 限制

- 拖动排序由 MyGo List 的 Reorder 提供，拖动时显示插入线。
