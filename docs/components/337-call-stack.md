# 337 CallStack · 调用栈

## 用途

按线程分组显示调用栈帧，标出当前帧；选择帧即切换当前帧。

## 最小示例

```go
threads := []code.DebugThread{{ID: "t1", Name: "main", Frames: []code.StackFrame{
	{ID: "f1", Name: "court.Seal", File: "court/seal.go", Line: 14},
	{ID: "f2", Name: "main.main", File: "main.go", Line: 9},
}}}
current, collapsed := ui.NewSignal("f1"), ui.NewSet[string]()
view := func() {
	code.CallStack(threads, current, collapsed).Style(s.Height(200)).OnChange(func() {
		fmt.Println("show frame", current.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func CallStack[V ui.ListValue[DebugThread]](threads V, current *ui.Signal[string], collapsed *ui.Set[string]) ui.Element
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `DebugThread.ID`, `Name` | `string` | — | 线程标识与名称。 |
| `StackFrame.ID`, `Name`, `File`, `Line` | `string, int` | — | 帧标识、函数名与位置，最内层在前。 |
| `CallStackState.Current` | `string` | "" | 当前帧 ID。 |
| `CallStackState.Collapsed` | `ui.Selection[string]` | 空 | 折叠的线程 ID。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

线程标题（折叠箭头与栈深度）、当前帧（Selection 背景与菱形）、未暂停空状态、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

- Tab 到达列表；↑/↓ 移动，到达帧即切换当前帧；线程行上 Enter 折叠/展开，← 折叠、→ 展开。

## 限制

- 不区分线程的运行状态；需要时写入线程名。
