# 081 Dialog 对话框

## 用途

在窗口上方显示模态对话框：标题、说明、内容与操作区。打开时限制焦点并屏蔽背景，关闭后把焦点还给打开它的控件。视觉回归基准组件之一。

## 最小示例

```go
open, name := ui.NewSignal(true), ui.NewSignal("Ophelia")
view := func() {
	input.Button("Rename…", func() { open.Set(true) }, input.ButtonOptions{})
	overlay.Dialog(open, overlay.DialogOptions{
		Title:       func() string { return "Rename the chamber" },
		Description: func() string { return "The new name shows in every hall." },
		Decorated:   true,
		Actions: func() {
			input.Button("Cancel", func() { open.Set(false) }, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			input.Button("Rename", func() { open.Set(false) }, input.ButtonOptions{})
		},
	}, func() {
		ui.TextInput(name).Label("Name")
	})
}
ui.Render(func() { core.Use(nil, view) }, 400, 300, 1)
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Dialog(open *ui.Signal[bool], opts DialogOptions, content func())

type DialogOptions struct {
	// Title and Description follow.
	Title       func() string
	Description func() string
	// Width is 440 DIPs when zero; the window always bounds it.
	Width float32
	// Decorated draws the double border, corner ornaments and title rule.
	Decorated bool
	// Actions builds the footer, usually buttons, aligned to the end.
	Actions func()
	// KeepOnBackdrop follows and ignores clicks on the backdrop.
	KeepOnBackdrop func() bool
	// KeepOnEscape follows and ignores Escape.
	KeepOnEscape func() bool
	// HideClose follows and removes the close button from the header.
	HideClose func() bool
	// OnClose runs as the user closes the dialog; setting open again keeps it.
	OnClose func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `func() string` | 必填 | 衬线标题，也是对话框的无障碍名称；为空时 panic。 |
| `Description` | `func() string` | `""` | 标题下的说明文字，同时作为无障碍描述。 |
| `Width` | `float32` | `440` | 面板宽度（DIP），始终不超过窗口宽度减 32。 |
| `Decorated` | `bool` | `false` | 开启双线边框、四角菱形角饰和标题下的装饰线。 |
| `Actions` | `func()` | `nil` | 页脚操作区，靠右排列，可换行。 |
| `KeepOnBackdrop` | `func() bool` | `false` | 点击遮罩不关闭。 |
| `KeepOnEscape` | `func() bool` | `false` | Escape 不关闭。 |
| `HideClose` | `func() bool` | `false` | 不显示右上角关闭按钮。 |

`open` 为 false 时不构建任何元素。`content` 可为 nil；说明与内容一起滚动，标题与操作区始终留在窗口内（含 200% 文字缩放）。

## 状态

- 打开：遮罩渐入，面板 160 ms 淡入并上移 8 DIP；减少动画时直接显示。
- 关闭按钮：悬停、按下、键盘焦点环（2 DIP，留 2 DIP 间隔）。
- 装饰：只出现在边缘与标题区，不占焦点，不影响点击区域。

## 事件

交互动作由选项中的回调处理：`OnClose`。

- 业务事件由 `Actions` 和 `content` 中的控件自己报告。

## 键盘操作

| 按键 | 行为 |
| --- | --- |
| Tab / Shift+Tab | 在对话框内循环，不会离开。 |
| Escape | 先交给输入法与正在编辑的控件，再关闭最上层浮层；嵌套 Popover 或菜单先关。 |
| Enter / Space | 触发聚焦的按钮。 |

## 限制

- 没有关闭过渡：`open` 变为 false 的下一帧浮层元素即被移除。
