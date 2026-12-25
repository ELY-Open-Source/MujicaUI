# 468 OAuthButtons

第三方登录按钮。

## 用途

按调用方提供的名称显示“使用 X 继续”按钮组；不使用商标图形。

## 最小示例

```go
providers := []account.OAuthProvider{{ID: "sso", Name: "Company SSO"}}
render(func() {
	account.OAuthButtons(providers, func(id string) { fmt.Println("start sign-in with", id) }, account.OAuthButtonsOptions{})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func OAuthButtons[V ui.ListValue[OAuthProvider]](providers V, onChoose func(id string), opts OAuthButtonsOptions) ui.Element

type OAuthButtonsOptions struct {
	// Pending follows: the provider signing in; the others are blocked.
	Pending func() string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Pending` | `func() string` | "" | 正在进行的提供方：显示加载，其余禁用。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、进行中、禁用。

## 事件

无。

## 键盘操作

Tab 在按钮间移动，Enter/Space 选择。

## 限制

- 登录流程由调用方完成。
