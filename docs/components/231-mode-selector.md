# 231 ModeSelector 模式选择器

## 用途

对话、搜索、深度研究、Agent 模式切换。

## 最小示例

```go
mode := ui.NewSignal(chat.ModeChat)
view := func() {
	chat.ModeSelector(mode, chat.ModeSelectorOptions{}).OnChange(func() {
		fmt.Println("mode", mode.Peek())
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ModeSelector(mode *ui.Signal[ChatMode], opts ModeSelectorOptions) ui.Element

type ModeSelectorOptions struct {
	// IconsOnly hides the labels, which then name the icons.
	IconsOnly bool
}
```

`mode` 指向 ModeChat、ModeSearch、ModeResearch 或 ModeAgent；`IconsOnly=false` 保留文字；`Disabled=false`。

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、键盘焦点与祖先禁用；业务状态由调用方提供。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Tab 进入模式组；Left/Right 切换模式。

## 限制

模式执行逻辑由调用方实现。
