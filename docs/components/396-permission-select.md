# PermissionSelect

## 用途

选择可查看、可评论、可编辑。

## 最小示例

```go
value := ui.NewSignal(files.PermissionView)
view := func() {
	core.Use(nil, func() {
		files.PermissionSelect(value, files.PermissionSelectOptions{})
	})
}
ui.Render(view, 300, 100, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func PermissionSelect(value *ui.Signal[Permission], opts PermissionSelectOptions) ui.Element

type PermissionSelectOptions struct {
	// Label names the select, as the person it is for.
	Label string
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、焦点、禁用；空数据按组件内容展示。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Enter 打开；上下移动；Enter 确认；Escape 关闭。

## 限制

权限枚举越界会 panic；授权操作由调用方处理。
