# 322 TerminalTabs · 终端标签

## 用途

管理多个终端的标签：切换、重命名、关闭；仍有进程运行（`Busy`）的终端关闭前弹出确认。

## 最小示例

```go
tabs := ui.NewSignalFunc([]code.TerminalTab{{ID: "a", Title: "zsh"}, {ID: "b", Title: "build", Busy: true}}, nil)
active := ui.NewSignal("a")
view := func() {
	code.TerminalTabs(tabs, active, code.TerminalTabsOptions{OnClose: func(id string) { fmt.Println("close pty", id) }},
		func(id string) { ui.Text("terminal " + id) })
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TerminalTabs(tabs *ui.Signal[[]TerminalTab], active *ui.Signal[string], opts TerminalTabsOptions, content func(id string)) ui.Element

type TerminalTabsOptions struct {
	// OnRename and OnClose run with the ID of the tab the user renamed or closed.
	OnRename func(id string)
	OnClose  func(id string)
}
```

`active` 不是任何标签 ID 时 panic。

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `TerminalTab.ID` | `string` | 必填 | 稳定标识，也是事件值。 |
| `TerminalTab.Title` | `string` | 必填 | 标签文字。 |
| `TerminalTab.Busy` | `bool` | false | 进程仍在运行：显示小圆点并在关闭前确认。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

当前标签（Selection 背景、粗体与底部 AccentText 线）、悬停、键盘焦点环、正在运行（圆点与无障碍描述“进程运行中”）、重命名输入框、关闭确认对话框、无标签时的空状态、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnRename`、`OnClose`。

## 键盘操作

- ←/→、Home/End：在标签间移动并切换。
- F2 或双击：重命名；Enter 确认，Escape 取消。
- Delete：关闭焦点所在标签；运行中的标签先确认，确认框默认聚焦“取消”。

## 限制

- 不提供新建按钮与拖动排序；新建由调用方向 `tabs` 追加。
