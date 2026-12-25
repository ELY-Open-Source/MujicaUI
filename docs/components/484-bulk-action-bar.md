# 484 BulkActionBar 批量操作条

## 用途

多选后出现的操作条：显示选中数、调用方提供的批量操作和“清除选择”。

## 最小示例

```go
selected := ui.NewSignal(3)
view := func() {
	core.Use(nil, func() {
		input.BulkActionBar(selected.Get, func() {
			input.Button("Archive", func() { log.Println("archive", selected.Peek()) }, input.ButtonOptions{
				Variant: func() input.ButtonVariant { return input.Secondary },
			})
		}).OnChange(func() { selected.Set(0) })
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func BulkActionBar(selected func() int, actions func()) ui.Element
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

浮层样式，160 ms 淡入；选中数变化时播报。

## 事件

无。

## 键盘操作

Tab 进入操作按钮与“清除选择”；焦点在条内时 Escape 清除选择。

## 限制

位置由调用方放置，不自动悬浮在窗口底部。
