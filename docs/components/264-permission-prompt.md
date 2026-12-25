# 264 PermissionPrompt 权限请求

## 用途

请求权限：允许一次、始终允许或拒绝，并说明“始终允许”覆盖的范围。

## 最小示例

```go
open := ui.NewSignal(true)
view := func() {
	agent.PermissionPrompt(open, agent.PermissionPromptOptions{
		Title: "Write to the ledger?", Scope: "Write access to ~/court/ledger",
		OnAction: func(id string) {
			if id == agent.PermissionAllowAlways {
				fmt.Println("remember the grant")
			}
		},
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PermissionPrompt(open *ui.Signal[bool], opts PermissionPromptOptions)

type PermissionPromptOptions struct {
	Title       string
	Description string
	// Scope says what "always" covers, as "Write access to ~/court".
	Scope string
	// OnAction runs with the choice made; Escape is PermissionDeny.
	OnAction func(id string)
	// OnClose runs as the user closes the prompt by Escape.
	OnClose func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `string` | 必填 | 问题。 |
| `Description` | `string` | `""` | 补充说明。 |
| `Scope` | `string` | 必填 | “始终允许”覆盖的范围。 |

## 状态

- 范围说明放在带锁形图标的框内。
- 打开时焦点在“拒绝”，点击遮罩无效。

## 事件

交互动作由选项中的回调处理：`OnAction`、`OnClose`。

## 键盘操作

- 打开时焦点在拒绝；Tab 依次到“始终允许”“允许一次”；Enter 触发聚焦按钮；Escape 拒绝。

## 限制

- 组件不保存授权，记住“始终允许”由调用方负责。
