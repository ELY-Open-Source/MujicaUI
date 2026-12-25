# 336 BreakpointList · 断点列表

## 用途

列出断点：启用开关、跳到源码位置、行内编辑条件断点。

## 最小示例

```go
bps := ui.NewSignalFunc([]code.Breakpoint{{ID: "a", File: "court/seal.go", Line: 12, Enabled: true}, {ID: "b", File: "main.go", Line: 9, Condition: "n > 3"}}, nil)
view := func() {
	sync := func(string) { fmt.Println("sync breakpoints with the debugger") }
	code.BreakpointList(bps, code.BreakpointListOptions{OnToggle: sync, OnEdit: sync}).Style(s.Height(200))
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func BreakpointList(bps *ui.Signal[[]Breakpoint], opts BreakpointListOptions) ui.Element

type BreakpointListOptions struct {
	// OnToggle, OnEdit and OnOpen get the breakpoint's ID.
	OnToggle, OnEdit, OnOpen func(id string)
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Breakpoint.ID` | `string` | 必填 | 稳定标识。 |
| `Breakpoint.File`, `Line` | `int` | — | 位置。 |
| `Breakpoint.Enabled` | `bool` | false | 是否启用。 |
| `Breakpoint.Condition` | `string` | "" | 条件表达式，非空时显示“当 …”。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

启用为实心圆点，停用为空心圆点并降低文字色；条件以 Warning 等宽文字显示；编辑中的输入框；无断点；禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnToggle`、`OnEdit`、`OnOpen`。

## 键盘操作

- Tab 依次到达复选框、位置按钮与编辑条件按钮；Space 切换启用；Enter 打开位置。
- 条件输入框：Enter 确认，Escape 取消。

## 限制

- 不提供删除与新增；由调用方修改 `bps`。
