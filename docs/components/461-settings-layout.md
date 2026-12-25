# 461 SettingsLayout

设置布局。

## 用途

设置页框架：左侧分区导航（Sidebar），右侧显示当前分区；配套 `SettingsSection` 分节与 `SettingsRow` 设置行（标签、说明、控件）。

## 最小示例

```go
page, sound := ui.NewSignal(""), ui.NewSignal(true)
pages := []account.SettingsPage{{ID: "general", Label: "General"}, {ID: "privacy", Label: "Privacy"}}
render(func() {
	account.SettingsLayout(page, pages, account.SettingsLayoutOptions{}, func(id string) {
		account.SettingsSection("Notifications", func() {
			account.SettingsRow("Sound", account.SettingsRowOptions{ID: "sound"}, func() ui.Element {
				return input.Switch(sound, "", input.SwitchOptions{})
			})
		})
	})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func SettingsLayout(page *ui.Signal[string], pages []SettingsPage, opts SettingsLayoutOptions, content func(id string)) ui.Element

type SettingsLayoutOptions struct {
	// Title heads the navigation; empty uses the built-in "Settings".
	Title string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Title` | `string` | 内置“Settings” | 导航标题。 |
| `SettingsRow control` | `func() ui.Element` | 必填 | 返回控件；行标签与说明关联到它。 |
| `SettingsRowOptions.ID` | `string` | "" | 供 SettingsSearch 跳转定位。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

导航选中、行悬停、被搜索定位的行短暂高亮（减少动画时不高亮）。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

导航沿用 Sidebar 键盘操作；Tab 进入内容区各控件；点击行文字聚焦其控件。

## 限制

- 内容区独立滚动，最大宽度 720 DIP。
