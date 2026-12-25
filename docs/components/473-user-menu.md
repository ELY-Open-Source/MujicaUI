# 473 UserMenu

用户菜单。

## 用途

头像按钮打开菜单：在线状态、设置与退出登录。头像角标以形状与颜色共同表示状态。

## 最小示例

```go
status := ui.NewSignal(account.UserStatusOnline)
render(func() {
	account.UserMenu(status, account.UserMenuOptions{Name: "Sakiko Togawa", OnSignOut: func() { fmt.Println("sign out") }})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func UserMenu(status *ui.Signal[UserStatus], opts UserMenuOptions) ui.Element

type UserMenuOptions struct {
	Name, Email string
	// Avatar follows; nil shows initials.
	Avatar func() *ui.Bitmap
	// OnSettings runs as the user asks for the settings.
	OnSettings func()
	// OnSignOut runs as the user asks to sign out.
	OnSignOut func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Name` | `string` | 必填 | 用户名。 |
| `Email` | `string` | "" | 邮箱。 |
| `Avatar` | `func() *ui.Bitmap` | nil | 头像。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

关闭、展开、四种状态、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSettings`、`OnSignOut`。

## 键盘操作

Enter/Space/↓ 打开，方向键移动，Enter 选择，Escape 关闭。

## 限制

- 按钮名称包含用户名与状态。
