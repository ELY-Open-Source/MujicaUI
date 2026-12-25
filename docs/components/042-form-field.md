# 042 FormField

表单字段。

## 用途

为单个控件提供标签、必填标记、说明与错误文字。标签、说明与错误显式关联到 control 返回的元素：屏幕阅读器以标签命名该元素并读出说明、必填与错误；点击标签聚焦该元素。

## 最小示例

```go
email := ui.NewSignal("")
view := func() {
	input.FormField("Email", input.FormFieldOptions{Required: true, Description: func() string { return "For receipts." }}, func() ui.Element {
		_, in := input.InputGroup(email, input.InputGroupOptions{})
		return in
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func FormField(label string, opts FormFieldOptions, control func() ui.Element) ui.Element

type FormFieldOptions struct {
	// Required marks the label; the check itself belongs to the caller or Form.
	Required bool
	// Description follows and shows below the control.
	Description func() string
	// Error follows, shows below the control and marks it invalid for assistive technology.
	Error func() string
	// Horizontal puts the label beside the control instead of above it.
	Horizontal bool
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `FormFieldOptions.Required` | `bool` | false | 在标签后显示危险色“*”，并向辅助技术说明“必填”。 |
| `FormFieldOptions.Description` | `string` | "" | 控件下方的说明。 |
| `FormFieldOptions.Error` | `string` | "" | 控件下方的错误，并把控件标记为无效。 |
| `FormFieldOptions.Horizontal` | `bool` | false | 标签在左、控件在右。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、必填、带说明、错误；禁用由控件自身决定，标签随之变淡。

## 事件

无自身事件；事件来自内部控件。

## 键盘操作

Tab 直接到达控件；点击标签聚焦控件，或切换复选框、开关。

## 限制

- control 返回的元素的 Label 会被字段标签覆盖。
- Error 只把元素标记为无效；InputGroup 等的红色边框需同时传入 `Invalid: true`。
- 左右布局时多个字段需放在 MujicaUI `Form(Horizontal)` 中才能对齐标签宽度；单独使用时只按自身标签宽度排列。
