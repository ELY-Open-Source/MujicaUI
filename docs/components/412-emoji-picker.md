# 412 EmojiPicker 表情选择器

## 用途

按分类、搜索与最近使用选择表情，并给支持肤色的表情添加肤色修饰符。

## 最小示例

```go
recent := ui.NewSignalFunc([]string(nil), func(_, _ []string) bool { return false })
tone := ui.NewSignal(0)
view := func() {
	core.Use(nil, func() {
		messaging.EmojiPicker(func(emoji string) {}, // insert it
			messaging.EmojiPickerOptions{Recent: recent, Tone: tone})
	})
}
ui.Render(view, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func EmojiPicker(onPick func(emoji string), opts EmojiPickerOptions) ui.Element

type EmojiPickerOptions struct {
	// Recent stores up to 24 emoji, newest first.
	Recent *ui.Signal[[]string]
	// Tone stores the selected skin tone, from 0 through 5.
	Tone *ui.Signal[int]
}
```

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、聚焦和悬停状态沿用主题、密度与文字缩放；适用操作在自身或祖先禁用时停止处理。

## 事件

无。

## 键盘操作

Tab 访问搜索、肤色、分类、表情；方向键在组内移动；Enter / Space 选择。

## 限制

内置常用表情子集；对支持肤色的条目应用修饰符。
