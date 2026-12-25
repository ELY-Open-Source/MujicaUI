# 263 ToolApprovalDialog 工具审批对话框

## 用途

工具执行前请求批准：显示工具名、执行理由和参数预览，允许或拒绝。遵循 Dialog 与 AlertDialog 规则。

## 最小示例

```go
open := ui.NewSignal(true)
view := func() {
	agent.ToolApprovalDialog(open, agent.ToolApprovalOptions{
		Tool: "delete_files", Args: "{\"glob\":\"*.tmp\"}", Reason: "Clean the build folder.",
		OnAction: func(id string) {
			if id == agent.ToolAllow {
				fmt.Println("run the tool")
			}
		},
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ToolApprovalDialog(open *ui.Signal[bool], opts ToolApprovalOptions)

type ToolApprovalOptions struct {
	Tool string
	// Args is the call's arguments, JSON when valid.
	Args string
	// Reason says why the agent wants to run the tool.
	Reason string
	// OnAction runs with the choice made; Escape is ToolDeny.
	OnAction func(id string)
	// OnClose runs as the user closes the dialog by Escape.
	OnClose func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Tool` | `string` | 必填 | 工具名。 |
| `Args` | `string` | `""` | 参数，合法 JSON 会格式化高亮。 |
| `Reason` | `string` | `""` | Agent 给出的理由，作为对话框说明。 |

## 状态

- 打开时焦点在“拒绝”；点击遮罩不做任何事。
- 参数过长时在预览区内滚动，按钮始终可见。

## 事件

交互动作由选项中的回调处理：`OnAction`、`OnClose`。

- `Allowed`：点击允许，或焦点在允许上按 Enter / Space。
- `Denied`：点击拒绝、焦点在拒绝上按 Enter、或按 Escape。

## 键盘操作

- 打开时焦点在拒绝，Enter 只触发聚焦按钮，必须 Tab 到“允许”才能批准。
- Escape 等同拒绝；Tab 在对话框内循环；关闭后焦点回到打开者。

## 限制

- 输入法组合期间按 Escape 仍会拒绝（MyGo 不公开组合状态，`ui/editor.go:73`）。
