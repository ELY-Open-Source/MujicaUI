# 463 ThemeSelector

主题选择。

## 用途

以三张预览卡选择跟随系统、浅色或深色；预览用对应主题的设计变量绘制。

## 最小示例

```go
mode := ui.NewSignal(core.System)
ui.Render(func() {
	core.Use(func() core.Settings { return core.Settings{Mode: mode.Get()} }, func() {
		account.ThemeSelector(mode)
	})
}, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ThemeSelector(mode *ui.Signal[core.Mode]) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦、选中（选中底色、边框与勾选）、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入单选组，←/→ 移动，Space 选择。

## 限制

- 无。
