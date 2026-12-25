# 418 RecipientInput 收件人输入

## 用途

通过标签输入收件人，校验邮箱格式并提供联系人建议。

## 最小示例

```go
to := ui.NewSignalFunc[[]string](nil, nil)
contacts := []messaging.Contact{{Name: "Uika Misumi", Email: "uika@example.com"}}
view := func() {
	messaging.RecipientInput(to, messaging.RecipientInputOptions{Contacts: func() []messaging.Contact { return contacts }, Label: "To"})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func RecipientInput(list *ui.Signal[[]string], opts RecipientInputOptions) (root, in ui.Element)

type RecipientInputOptions struct {
	// Contacts follows and supplies suggestions matched by name or address; nil is none.
	Contacts    func() []Contact
	Placeholder string
	// Label names the field, as "To".
	Label string
}
```

`Contacts []Contact` 提供 Name、Email；联系人数据变化时替换切片。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Enter 或分隔符提交标签；空输入 Backspace 删除末项；上下方向键移动联系人建议，Enter 选择，Escape 收起建议；Tab 可聚焦建议并显示焦点环。

## 限制

联系人姓名中的逗号和引号按邮件地址语法转义。建议最多显示 6 项；联系人匹配在查询或联系人、收件人数据变化时计算；业务邮箱可达性由调用方验证。
