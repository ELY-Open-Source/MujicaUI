# 470 ProfileEditor

个人资料编辑。

## 用途

头像、名称与简介；与已保存版本不同时显示未保存标记；保存、放弃与更换头像由调用方处理。

## 最小示例

```go
saved := ui.NewSignal(account.Profile{Name: "Sakiko", Bio: "Keyboard."})
profile := ui.NewSignal(saved.Peek())
render(func() {
	account.ProfileEditor(profile, account.ProfileEditorOptions{Saved: saved.Get, OnSave: func() { saved.Set(profile.Peek()) }})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ProfileEditor(p *ui.Signal[Profile], opts ProfileEditorOptions) ui.Element

type ProfileEditorOptions struct {
	// Saved follows: the baseline for detecting unsaved edits.
	Saved func() Profile
	// Avatar follows: the current picture; nil shows initials.
	Avatar func() *ui.Bitmap
	// BioLimit bounds the saved biography; zero means 160.
	BioLimit int
	// Saving follows: it shows the save in progress and blocks edits.
	Saving func() bool
	// OnSave runs as the user asks to store the edited profile.
	OnSave func()
	// OnChangeAvatar runs as the user asks to pick a new picture.
	OnChangeAvatar func()
	// OnDiscard runs after the edits went back to Saved.
	OnDiscard func()
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Saved` | `func() Profile` | 零值 | 已保存的资料。 |
| `Avatar` | `func() *ui.Bitmap` | nil | 头像；nil 显示首字母。 |
| `BioLimit` | `int` | 160 | 可保存的简介字数上限；超限保留输入并阻止保存。 |
| `Saving` | `func() bool` | false | 保存中，阻止编辑。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

已保存、未保存（菱形与文字）、名称为空、简介超限、保存中、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnSave`、`OnChangeAvatar`、`OnDiscard`。

## 键盘操作

Tab 依次经过更换头像、名称、简介、放弃、保存。

## 限制

- 头像选择与上传由调用方完成，可配合 FilePicker。
