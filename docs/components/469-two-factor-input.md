# 469 TwoFactorInput

两步验证码。

## 用途

六位验证码输入（基于 PinInput），支持整段粘贴；重新发送带倒计时；显示调用方错误。

## 最小示例

```go
code := ui.NewSignal("")
var resendAt time.Time
render(func() {
	if resendAt.IsZero() {
		resendAt = ui.Current().Now().Add(30 * time.Second)
	}
	account.TwoFactorInput(code, account.TwoFactorInputOptions{
		ResendAt:   func() time.Time { return resendAt },
		OnComplete: func() { fmt.Println("verify the code") },
	})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TwoFactorInput(code *ui.Signal[string], opts TwoFactorInputOptions) ui.Element

type TwoFactorInputOptions struct {
	// ResendAt follows: when resending becomes available.
	ResendAt func() time.Time
	// Error follows: the caller-provided verification failure.
	Error func() string
	// OnComplete runs as the user fills the sixth digit.
	OnComplete func()
	// OnResend runs as the user asks for a new code.
	OnResend func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `ResendAt` | `func() time.Time` | 零值 | 此时间前重新发送按钮倒计时并禁用。 |
| `Error` | `func() string` | "" | 调用方错误，如过期。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

输入中、完成、错误、倒计时、可重发、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnComplete`、`OnResend`。

## 键盘操作

数字键填格，Backspace 删除，Cmd/Ctrl+V 粘贴；Tab 到重新发送按钮。

## 限制

- 验证码与密钥通过调用方状态接入；组件事件与日志仅包含完成或失败标记。
- 倒计时每秒刷新一次，结束后不再重绘。
