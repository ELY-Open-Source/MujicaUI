# 487 MaskedInput 掩码输入

## 用途

按格式掩码输入电话、卡号等：`9` 数字、`a` 字母、`*` 二者皆可，其余字符原样显示。值只保存填入的字符。

## 最小示例

```go
phone := ui.NewSignal("")
mask := func() string { return "(999) 999-9999" }
view := func() {
	input.MaskedInput(phone, input.MaskedInputOptions{Mask: mask, Label: "Phone"})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func MaskedInput(value *ui.Signal[string], opts MaskedInputOptions) (root, in ui.Element)

type MaskedInputOptions struct {
	// Mask is required and follows: 9 takes a digit, a a letter, * either; anything else shows as is.
	Mask  func() string
	Label string
	// Error follows, marks the value invalid and shows the message below.
	Error func() string
	// OnSubmit runs on Enter.
	OnSubmit func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Mask` | `func() string` | 必填 | 掩码；没有可填位 panic。 |
| `Label` | `string` | `""` | 无障碍名称。 |
| `Error` | `func() string` | `""` | 错误信息。 |

## 状态

未填位置显示下划线；输入法组合期间显示带下划线的组合文字，不提交、不跳格，只有提交的文字进入掩码。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSubmit`。

另有 `MaskFormat(mask, raw)` 生成带格式文字。

## 键盘操作

左右方向键、Home/End 移动光标；Backspace/Delete 删除；粘贴只取符合掩码的字符；Enter 提交。

## 限制

自绘编辑器：没有文字选择与撤销，复制得到未格式化的值。
