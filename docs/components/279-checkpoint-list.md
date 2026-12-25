# 279 CheckpointList 检查点列表

## 用途

列出 Agent 运行的检查点，标出当前点，回滚到其它检查点前要求确认。

## 最小示例

```go
current := ui.NewSignal("c2")
points := []agent.Checkpoint{{ID: "c2", Label: "Menu drafted"}, {ID: "c1", Label: "Start"}}
view := func() {
	list := agent.CheckpointList(current, points, agent.CheckpointListOptions{})
	list.OnChange(func() { fmt.Println("restore", current.Peek()) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CheckpointList[V ui.ListValue[Checkpoint]](current *ui.Signal[string], points V, opts CheckpointListOptions) ui.Element

type CheckpointListOptions struct {
	// MaxHeight caps the scrolling list; zero means 360.
	MaxHeight float32
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `MaxHeight` | `float32` | 360 | 列表最大高度。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

- 当前点用实心菱形、选中底色和“当前”文字标出；其它点为空心菱形。
- 回滚用 AlertDialog 确认：默认聚焦取消，Enter 不会直接回滚。
- 超过 200 个检查点时虚拟化。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 到各“回滚”，Enter 打开确认；确认框内 Tab 到“回滚”再按 Enter。

## 限制

- 恢复文件与状态由调用方完成。
