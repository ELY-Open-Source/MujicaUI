# 465 ShortcutRecorder

快捷键录制。

## 用途

点击后录制下一次按下的组合键；与已占用的快捷键冲突时提示并保留原值；按平台显示修饰键。

## 最小示例

```go
palette := ui.NewSignal(account.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyP})
taken := []account.ShortcutBinding{{ID: "save", Action: "Save", Shortcut: account.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}}}
render(func() {
	account.ShortcutRecorder(palette, account.ShortcutRecorderOptions{
		Label: "Command palette",
		Taken: func() []account.ShortcutBinding { return taken },
	})
})
```

## 参数

以下为源码中的签名与选项结构体；函数类型的选项为 nil 时取零值。

```go
func ShortcutRecorder(value *ui.Signal[Shortcut], opts ShortcutRecorderOptions) ui.Element

type ShortcutRecorderOptions struct {
	// Taken follows: occupied shortcuts; conflicts preserve the previous value.
	Taken func() []ShortcutBinding
	// Label names the recorder, as the action it sets.
	Label string
}
```

| 字段 | 类型 | 默认值 | 含义 |
| --- | --- | --- | --- |
| `Label` | `string` | 必填 | 动作名称。 |
| `Taken` | `func() []ShortcutBinding` | nil | 已占用的快捷键。 |

禁用整个组件：对返回的元素调用 `.Disabled(v)`。

## 状态

显示、录制中、冲突提示、缺少修饰键提示、禁用。

## 事件

用户的编辑由返回元素的 `.OnChange` 报告，程序直接设置 signal 不触发。

## 键盘操作

Enter/Space 开始录制；Escape 取消；Tab 离开。字母、数字等须带 Ctrl、Alt 或 Command，F1–F12 可单独使用。

## 限制

- 系统或应用菜单先拦截的组合键（如 Cmd+Q）无法录制。
