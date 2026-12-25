# 497 ResizablePanelGroup 可调面板组

## 用途

多个面板以分隔条相连，拖动或键盘调整尺寸；可折叠面板拖到最小值一半以下即折叠。尺寸以比例保存在调用方的切片中。

## 最小示例

```go
sizes := ui.NewSignalFunc(nil, slices.Equal[[]float32])
view := func() {
	core.Use(nil, func() {
		input.ResizablePanelGroup(sizes, []input.ResizablePanel{
			{ID: "files", Label: "Files", Collapsible: true, Build: func() { ui.Text("Files") }},
			{ID: "editor", Label: "Editor", Build: func() { ui.Text("Editor") }},
		}, input.ResizablePanelGroupOptions{
			OnCommit: func() { log.Println("save", sizes.Peek()) },
		})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ResizablePanelGroup[V ui.ListValue[ResizablePanel]](sizes *ui.Signal[[]float32], panels V, opts ResizablePanelGroupOptions) ui.Element

type ResizablePanelGroupOptions struct {
	// Vertical stacks the panels top to bottom; it is read once.
	Vertical bool
	// OnCommit runs when a change is done, to save: on a release, a key or a collapse. OnChange hears each move of a drag too.
	OnCommit func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Vertical` | `bool` | `false` | 上下排列。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

分隔条悬停或拖动时变为强调色；折叠后分隔条报告“已折叠”。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnCommit`。

`Resized`：拖动中尺寸变化；`Committed`：一次调整完成（松开、按键、折叠），用于保存。

## 键盘操作

Tab 聚焦分隔条；方向键每次 4 个间距单位；Home/End 到最小与最大；Enter 折叠或恢复相邻的可折叠面板。

## 限制

无。
