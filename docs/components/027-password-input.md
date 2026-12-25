# 027 PasswordInput 密码输入框

## 用途

遮蔽显示的密码输入，带显示/隐藏切换。允许粘贴；遮蔽时不允许复制与剪切。基于 `ui.TextInputBase(...).Password()`，辅助技术读不到遮蔽中的值。组件从不记录密码内容。

## 最小示例

```go
password := ui.NewSignal("")
view := func() {
	input.PasswordInput(password, input.PasswordInputOptions{Label: "Password", OnSubmit: func() { fmt.Println("signing in") }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PasswordInput(value *ui.Signal[string], opts PasswordInputOptions) (root, in ui.Element)

type PasswordInputOptions struct {
	Placeholder string
	// Label names the field for assistive technology.
	Label string
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
	// OnSubmit runs on Enter.
	OnSubmit func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Placeholder` | `string` | `""` | 占位文字。 |
| `Label` | `string` | `""` | 无障碍名称。 |
| `Error` | `func() string` | `""` | 错误文字。 |

## 状态

默认、悬停、聚焦、错误、禁用；遮蔽 / 显示两种模式，切换按钮的图标与名称（“显示密码”“隐藏密码”）随之变化。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`。

日志只写切换事件（`mujica: password_input reveal`，含是否显示），不写内容。

## 键盘操作

Tab 依次到输入框、切换按钮；切换按钮上 Space 或 Enter 切换；输入框中 Enter 提交，Cmd/Ctrl+V 粘贴。

## 限制

- 显示模式下内容是普通文本，可复制，辅助技术可朗读——这是用户主动选择的结果。
