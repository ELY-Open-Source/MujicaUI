# 038 Combobox · 组合框

## 用途

输入文字筛选选项并选择，覆盖 MyGo 的 Autocomplete（自由输入）与 Combobox（选项选择）。可允许自定义值；选项可由调用方异步提供。

## 最小示例

```go
font := ui.NewSignal("")
fonts := []string{"Garamond", "Georgia", "Didot"}
view := func() {
	core.Use(nil, func() {
		input.Combobox(font, fonts, input.ComboboxOptions{
			AllowCustom: true,
			Label:       "Font",
			OnQuery:     func(query string) { log.Println("search:", query) },
		})
	})
}
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func Combobox[V ui.ListValue[string]](value *ui.Signal[string], options V, opts ComboboxOptions) ui.Element

type ComboboxOptions struct {
	Placeholder string
	// AllowCustom lets typed text that matches no option become the value.
	AllowCustom bool
	// ExternalFilter shows options as given: the caller already filtered them for the query.
	ExternalFilter bool
	// Loading follows and shows that the caller is fetching options for the query.
	Loading func() bool
	// OnQuery hears the text in the field as the user types: fetch new options then.
	OnQuery func(query string)
	// Label names the field for assistive technology.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Placeholder` | `string` | "" | 空输入时的提示。 |
| `AllowCustom` | `bool` | false | 允许不在选项中的文字成为值：列表首项为“使用“xxx””，Enter 或离开字段时保留输入。 |
| `ExternalFilter` | `bool` | false | 选项已由调用方按 `Query` 过滤，组件不再筛选。 |
| `Loading` | `func() bool` | false | 调用方正在获取选项：字段内显示旋转标记，无选项时弹层显示“加载中…”。 |
| `Label` | `string` | "" | 无障碍名称。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

默认、悬停、聚焦（酒红边框 + 光标）、展开、加载、无匹配（“无匹配项”）、禁用；列表高亮项、当前值（勾号）。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

交互动作由选项中的回调处理：`OnQuery`。

## 键盘操作

- 输入：筛选（前缀匹配优先）并打开列表，高亮第一项。
- ↓ / ↑：打开或移动高亮；Enter 选择；Escape 关闭。
- Tab 离开：不允许自定义时输入恢复为当前值；允许时提交输入。

## 限制

- 基于 `ui.ComboboxBase`。它在没有选项时隐藏弹层（ui/combobox.go:191），所以“加载中”“无匹配”用一个不接收输入的独立浮层显示。
- 异步结果在打字后才到达时 MyGo 不会自动高亮首项，组件让 Enter 选择首个结果。
- MyGo 替换输入框文字时保留原光标位置（ui/editor.go:117），且不公开光标设置；组件在选择后重建输入框，使光标落在新文字末尾并保持焦点。
