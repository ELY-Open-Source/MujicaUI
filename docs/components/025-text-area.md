# 025 TextArea 多行文本框

## 用途

多行文本编辑，可设最小与最大高度，超出最大高度后在框内滚动；可显示字数；提交快捷键可配置。编辑核心是 MyGo `ui.TextAreaBase`，只排版可见段落，适合长文本。

## 最小示例

```go
notes := ui.NewSignal("")
view := func() {
	input.TextArea(notes, input.TextAreaOptions{Label: "Notes", MaxHeight: 160, MaxLength: func() int { return 200 },
		OnSubmit: func() { fmt.Println("send", notes.Peek()) }})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func TextArea(value *ui.Signal[string], opts TextAreaOptions) (root, in ui.Element)

type TextAreaOptions struct {
	Placeholder string
	// Label names the field for assistive technology.
	Label string
	// MinHeight is the least height in DIPs; zero fits three lines.
	MinHeight float32
	// MaxHeight caps the height in DIPs, then the text scrolls; zero grows freely.
	MaxHeight float32
	// MaxLength follows and shows a character count against it; nil or zero hides the count.
	MaxLength func() int
	// SubmitKey with SubmitMods submits; a zero key means Cmd+Enter.
	SubmitKey  ui.Key
	SubmitMods ui.Modifiers
	// ReadOnly follows and keeps the text selectable and copyable but not editable.
	ReadOnly func() bool
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
	// Keys sees keys that type no text before the editor, for PromptComposer's menus.
	Keys func(ui.TextKey) bool
	// OnSubmit runs on the submit shortcut.
	OnSubmit func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Placeholder` | `string` | `""` | 占位文字。 |
| `Label` | `string` | `""` | 无障碍名称。 |
| `MinHeight` | `float32` | `0`（三行） | 编辑区最小高度，DIP。 |
| `MaxHeight` | `float32` | `0`（随内容增长） | 编辑区最大高度，超出后滚动；小于 `MinHeight` 时 panic。 |
| `MaxLength` | `func() int` | `0`（不显示） | 显示“当前 / 上限”字数（按 Unicode 字符计）；超出时变红并提示超出数量。 |
| `SubmitKey` / `SubmitMods` | `ui.Key, ui.Modifiers` | Cmd+Enter（非 macOS 为 Ctrl+Enter） | 提交快捷键；`SubmitKey` 为零时使用默认值。可设为不带修饰键的 Enter，此时 Shift+Enter 换行。 |
| `ReadOnly` | `func() bool` | `false` | 只读，可选择复制。 |
| `Error` | `func() string` | `""` | 错误文字；为空且超出 `MaxLength` 时自动显示超出提示。 |

## 状态

默认、悬停、聚焦、只读、错误、禁用，表现同 TextInput；聚焦时被禁用会放弃焦点，之后的输入与提交都不生效。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`。

## 键盘操作

未配置为提交键时 Enter 与 Shift+Enter 换行；提交快捷键在编辑器处理前被截获并提交，不插入换行；方向键、PageUp/PageDown 移动光标并滚动；撤销、剪贴板与输入法同 TextInput。

## 限制

- `MaxLength` 只提示，不截断输入，以免打断输入法组合与粘贴。
- 输入法组合期间无法阻止提交快捷键：MyGo 不公开组合状态，组合文本存在未导出的 `editor.compose`（`ui/editor.go:73`），带编辑器的元素收不到 `InputCompose` 事件（`ui/input.go:689`）。各平台输入法在组合时通常自己消费 Enter；只有未被输入法消费的按键会触发提交。公开接口也无法间接得知：`Element.TextCaret`（`ui/handler.go:82`）只是自绘控件声明输入位置的设置方法，`Tester.TextCaret` 返回的 `Active`（`ui/headless.go:370-373`）只表示可编辑元素持有键盘，不表示正在组合。
- 只读实现方式同 TextInput。
