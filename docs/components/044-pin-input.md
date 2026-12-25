# 044 PinInput

验证码输入。

## 用途

输入固定位数的数字验证码。值是字符串，保留前导零。

## 最小示例

```go
code := ui.NewSignal("")
view := func() {
	input.PinInput(code, input.PinInputOptions{Length: 6, OnComplete: func() { fmt.Println("verify", code.Peek()) }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PinInput(value *ui.Signal[string], opts PinInputOptions) ui.Element

type PinInputOptions struct {
	Length int
	// Label names the input; empty uses the built-in "Verification code".
	Label string
	// Invalid follows and draws the cells in the danger color.
	Invalid func() bool
	// OnComplete runs as the user fills the last cell.
	OnComplete func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Length` | `int` | 6 | 位数。 |
| `Label` | `string` | 内置“Verification code/验证码” | 无障碍名称。 |
| `Invalid` | `func() bool` | false | 格子边框显示危险色。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦（当前格强调边框、焦点环与光标）、输入法组合中（当前格显示带下划线的组合文字）、禁用、错误。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnComplete`。

## 键盘操作

数字键依次填格；非数字被忽略；Backspace 清除最后一位；Cmd/Ctrl+V 或编辑菜单粘贴整段，取其中的数字填满各格。

## 限制

- 只支持数字。编辑按顺序进行：只能在末尾追加或删除，不能单独改中间某一格。
- 输入法组合期间不提交、不跳格；组合结束后才写入值。
- 整个组件是一个焦点停靠点，屏幕阅读器以文本框读出名称与“已输入 n / N 位”的说明。
