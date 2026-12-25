# 471 AccountSwitcher

账户切换。

## 用途

显示当前账户，菜单中切换已登录账户或添加账户。

## 最小示例

```go
current := ui.NewSignal("a")
accounts := []account.Account{{ID: "a", Name: "Sakiko Togawa", Email: "sakiko@court"}, {ID: "b", Name: "Oblivionis"}}
render(func() {
	account.AccountSwitcher(current, accounts, account.AccountSwitcherOptions{OnAdd: func() { fmt.Println("sign in another account") }})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func AccountSwitcher[V ui.ListValue[Account]](current *ui.Signal[string], accounts V, opts AccountSwitcherOptions) ui.Element

type AccountSwitcherOptions struct {
	// OnAdd runs as the user asks to sign in another account.
	OnAdd func()
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

关闭、展开、当前账户勾选、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnAdd`。

## 键盘操作

Enter/Space/↓ 打开菜单，方向键移动，Enter 选择，Escape 关闭。

## 限制

大集合使用虚拟列表，仅构建当前可见行。

- 菜单项只显示文字，头像只在按钮上。
